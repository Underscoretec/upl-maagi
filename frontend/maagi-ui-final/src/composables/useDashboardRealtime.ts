import { ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { eventBus } from '@/utils/event-bus'
import { dashboardApi, type DashboardKPI } from '@/services/dashboardApi'

// ===== SINGLETON WEBSOCKET SERVICE =====
// This ensures WebSocket stays connected globally, independent of component lifecycle

let ws: WebSocket | null = null
const isConnected = ref(false)
const reconnectAttempts = ref(0)
const maxReconnectAttempts = 5
const reconnectDelay = 3000

// Reactive KPI state (updated immediately on events)
const reactiveKPIs = ref<DashboardKPI>({
  propertyOwners: 0,
  managedProperties: 0,
  rentedProperties: 0,
  availableProperties: 0,
  maintenanceRequests: 0,
  prospects: 0,
  activeLeases: 0,
})

// Track if we have initial values loaded
const hasInitialValues = ref(false)

// Listeners for dashboard updates
const listeners = new Set<(kpis: DashboardKPI) => void>()

/**
 * Composable for handling dashboard real-time KPI updates via WebSocket
 *
 * Listens to:
 * - Property events (property.created, property.updated, property.deleted)
 * - Owner events (owner.created, owner.updated, owner.deleted)
 * - Maintenance events (maintenance.created, maintenance.completed)
 * - Payment events (payment.received)
 *
 * Also listens to event bus events for immediate updates
 */
export function useDashboardRealtime() {
  const authStore = useAuthStore()

  /**
   * Subscribe to dashboard-related topics after WebSocket connection
   */
  const subscribeToDashboardTopics = () => {
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      console.warn('[DashboardRealtime] Cannot subscribe - WebSocket not open')
      return
    }

    const topics = [
      'property.>', // Subscribe to all property.* events
      'owner.>', // Subscribe to all owner.* events
      'maintenance.>', // Subscribe to all maintenance.* events
      'payment.>', // Subscribe to all payment.* events
      'rental.prospect.>', // Subscribe to all prospect.* events
      'kpi.>', // Subscribe to all KPI update events (kpi.property.count_changed, etc.)
    ]

    topics.forEach((topic) => {
      const subscribeMessage = {
        type: 'subscribe',
        topic: topic,
      }

      ws!.send(JSON.stringify(subscribeMessage))
    })
  }

  /**
   * Connect to WebSocket server
   */
  const connect = () => {
    const token = authStore.accessToken
    if (!token) {
      console.warn('[DashboardRealtime] No auth token available, cannot connect to WebSocket')
      return
    }

    // Construct WebSocket URL with auth token
    const isDevelopment = import.meta.env.DEV
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'

    let wsUrl: string
    if (isDevelopment) {
      // Development: explicitly connect to backend API server
      wsUrl = `ws://localhost:8080/ws?token=${encodeURIComponent(token)}`
    } else {
      // Production: use same host as current page
      wsUrl = `${protocol}//${window.location.host}/ws?token=${encodeURIComponent(token)}`
    }

    // Prevent duplicate connections
    if (ws) {
      return
    }

    try {
      ws = new WebSocket(wsUrl)

      ws.onopen = () => {
        isConnected.value = true
        reconnectAttempts.value = 0

        // Subscribe to dashboard topics immediately after connection
        subscribeToDashboardTopics()
      }

      ws.onmessage = (event) => {
        try {
          // Handle multiple JSON objects in a single message (split by newlines)
          const rawData = event.data.toString()
          const messages = rawData.split('\n').filter((line: string) => line.trim().length > 0)

          for (const messageStr of messages) {
            try {
              interface WebSocketMessage {
                type: string
                topic?: string
                data?: {
                  payload?: {
                    new_count?: number
                    old_count?: number
                    status?: string
                    [key: string]: unknown
                  }
                  new_count?: number
                  status?: string
                  [key: string]: unknown
                }
                [key: string]: unknown
              }
              const message = JSON.parse(messageStr) as WebSocketMessage

              // Handle ACK messages (subscription confirmations)
              if (message.type === 'ack') {
                continue
              }

              // Handle CONNECTED messages
              if (message.type === 'connected') {
                continue
              }

              // Handle badge_update messages (from badge service pattern)
              if (
                message.type === 'badge_update' &&
                message.section === 'dashboard' &&
                message.counts
              ) {
                // Trigger refresh of dashboard KPIs
                refreshKPIs()
                continue
              }

              // Process actual event messages
              if (message.type === 'event') {
                const topic = message.topic

                // Handle KPI-specific events (from backend KPI service)
                if (topic === 'kpi.property.count_changed') {
                  const data = (message.data?.payload || message.data) as { new_count?: number }
                  if (data?.new_count !== undefined) {
                    reactiveKPIs.value.managedProperties = data.new_count
                    listeners.forEach((callback) => {
                      try {
                        callback({ ...reactiveKPIs.value })
                      } catch (error) {
                        console.error('[DashboardRealtime] Error in listener callback:', error)
                      }
                    })
                  }
                } else if (topic === 'kpi.owner.count_changed') {
                  const data = (message.data?.payload || message.data) as { new_count?: number }
                  if (data?.new_count !== undefined) {
                    reactiveKPIs.value.propertyOwners = data.new_count
                    listeners.forEach((callback) => {
                      try {
                        callback({ ...reactiveKPIs.value })
                      } catch (error) {
                        console.error('[DashboardRealtime] Error in listener callback:', error)
                      }
                    })
                  }
                } else if (topic === 'kpi.renter.count_changed') {
                  // Could update prospects or rented properties
                  refreshKPIs()
                } else if (topic === 'kpi.maintenance.count_changed') {
                  const data = (message.data?.payload || message.data) as {
                    new_count?: number
                    status?: string
                  }
                  if (data?.new_count !== undefined && data?.status) {
                    // Update maintenance count based on status
                    refreshKPIs()
                  }
                } else if (
                  topic &&
                  (topic.startsWith('property.') ||
                    topic.startsWith('owner.') ||
                    topic.startsWith('maintenance.') ||
                    topic.startsWith('payment.') ||
                    topic.startsWith('rental.prospect.'))
                ) {
                  // Trigger refresh of dashboard KPIs
                  refreshKPIs()
                }
              }
            } catch (parseError) {
              console.warn('[DashboardRealtime] Failed to parse individual message:', parseError)
            }
          }
        } catch (error) {
          console.error('[DashboardRealtime] Error processing WebSocket message:', error)
        }
      }

      ws.onerror = (error) => {
        console.error('[DashboardRealtime] WebSocket error occurred:', error)
      }

      ws.onclose = () => {
        isConnected.value = false
        ws = null

        // Attempt to reconnect
        if (reconnectAttempts.value < maxReconnectAttempts) {
          reconnectAttempts.value++
          setTimeout(connect, reconnectDelay)
        } else {
          console.error('[DashboardRealtime] Max reconnect attempts reached')
        }
      }
    } catch (error) {
      console.error('[DashboardRealtime] Failed to create WebSocket connection:', error)
    }
  }

  /**
   * Disconnect from WebSocket server
   */
  const disconnect = () => {
    if (ws) {
      ws.close()
      ws = null
    }
    isConnected.value = false
  }

  /**
   * Refresh dashboard KPIs from API
   */
  const refreshKPIs = async () => {
    try {
      const kpis = await dashboardApi.getKPIs()
      // Update reactive state
      reactiveKPIs.value = kpis
      hasInitialValues.value = true

      // Notify all listeners
      listeners.forEach((callback) => {
        try {
          callback(kpis)
        } catch (error) {
          console.error('[DashboardRealtime] Error in listener callback:', error)
        }
      })
    } catch (error) {
      console.error('[DashboardRealtime] Failed to refresh KPIs:', error)
    }
  }

  /**
   * Optimistically update KPIs immediately on events (before API refresh)
   */
  const updateKPI = (key: keyof DashboardKPI, delta: number) => {
    if (hasInitialValues.value) {
      const current = reactiveKPIs.value[key]
      if (typeof current === 'number') {
        ;(reactiveKPIs.value as Record<string, number | boolean>)[key] = Math.max(0, current + delta)
      }

      // Notify listeners immediately
      listeners.forEach((callback) => {
        try {
          callback({ ...reactiveKPIs.value })
        } catch (error) {
          console.error('[DashboardRealtime] Error in listener callback:', error)
        }
      })
    }
  }

  /**
   * Subscribe to dashboard KPI updates
   * @param callback - Function to call when KPIs are updated
   * @returns Unsubscribe function
   */
  const subscribe = (callback: (kpis: DashboardKPI) => void) => {
    listeners.add(callback)

    // Return unsubscribe function
    return () => {
      listeners.delete(callback)
    }
  }

  // Setup event bus listeners for immediate updates
  const setupEventBusListeners = () => {
    // Listen to property events - optimistic update + API refresh
    eventBus.on('property:created', () => {
      updateKPI('managedProperties', 1)
      // Also refresh from API to get accurate counts
      refreshKPIs()
    })
    eventBus.on('property:updated', () => {
      // Property update might change status (rented/available), refresh from API
      refreshKPIs()
    })
    eventBus.on('property:deleted', () => {
      updateKPI('managedProperties', -1)
      refreshKPIs()
    })

    // Listen to owner events - optimistic update + API refresh
    eventBus.on('owner:created', () => {
      updateKPI('propertyOwners', 1)
      refreshKPIs()
    })
    eventBus.on('owner:updated', () => {
      refreshKPIs()
    })
    eventBus.on('owner:deleted', () => {
      updateKPI('propertyOwners', -1)
      refreshKPIs()
    })
    eventBus.on('owner:deactivated', () => {
      refreshKPIs()
    })
    eventBus.on('owner:activated', () => {
      refreshKPIs()
    })

    // Listen to maintenance events
    eventBus.on('maintenance:created', () => {
      updateKPI('maintenanceRequests', 1)
      refreshKPIs()
    })
    eventBus.on('maintenance:completed', () => {
      updateKPI('maintenanceRequests', -1)
      refreshKPIs()
    })

    // Listen to payment events
    eventBus.on('payment:received', () => {
      refreshKPIs()
    })

    // Listen to data refresh events
    eventBus.on('data:refresh:properties', () => refreshKPIs())
    eventBus.on('data:refresh:owners', () => refreshKPIs())
    eventBus.on('data:refresh:all', () => refreshKPIs())
  }

  // Setup event bus listeners immediately (they're idempotent)
  setupEventBusListeners()

  // Auto-connect on first use if not already connected
  if (!ws && !isConnected.value && authStore.accessToken) {
    connect()
  }

  return {
    // Connection state
    isConnected,
    reconnectAttempts,

    // Methods
    connect,
    disconnect,
    subscribe,
    refreshKPIs,

    // Reactive KPI state (updated immediately on events)
    reactiveKPIs,
  }
}
