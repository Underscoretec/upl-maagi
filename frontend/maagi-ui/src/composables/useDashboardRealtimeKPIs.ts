import { ref } from 'vue'
import { getDefaultCurrency } from '@/utils/currency'
import { useAuthStore } from '@/stores/auth'

// ===== KPI Event Interfaces =====

interface Money {
  amount: number
  currency: string
}

interface OwnerCountUpdate {
  tenant_id: string
  old_count: number
  new_count: number
  properties_count: number
  change_reason: string
  created_at: string
}

interface PropertyCountUpdate {
  tenant_id: string
  old_count: number
  new_count: number
  owner_id?: string
  change_reason: string
  created_at: string
}

interface RenterCountUpdate {
  tenant_id: string
  old_count: number
  new_count: number
  property_id?: string
  change_reason: string
  created_at: string
}

interface MaintenanceCountUpdate {
  tenant_id: string
  old_count: number
  new_count: number
  status: string  // "submitted", "in_progress", "completed"
  change_reason: string
  created_at: string
}

interface RevenueUpdate {
  tenant_id: string
  old_revenue: Money
  new_revenue: Money
  month: string  // "2025-03"
  invoice_id?: string
  change_reason: string
  created_at: string
}

type KPIUpdate =
  | OwnerCountUpdate
  | PropertyCountUpdate
  | RenterCountUpdate
  | MaintenanceCountUpdate
  | RevenueUpdate

interface WebSocketMessage {
  id: string
  type: 'event'
  topic: string
  timestamp: number
  data: any
  metadata: {
    source: string
    priority: string
  }
}

// ===== SINGLETON WEBSOCKET SERVICE =====
// This ensures WebSocket stays connected globally, independent of component lifecycle

let ws: WebSocket | null = null
const isConnected = ref(false)
const reconnectAttempts = ref(0)
const maxReconnectAttempts = 5
const reconnectDelay = 3000

// Reactive KPI state
const ownerCount = ref<number>(0)
const propertyCount = ref<number>(0)
const renterCount = ref<number>(0)
const maintenanceCounts = ref<{
  submitted: number
  in_progress: number
  completed: number
}>({
  submitted: 0,
  in_progress: 0,
  completed: 0
})
const monthlyRevenue = ref<Money>({ amount: 0, currency: getDefaultCurrency() })

// Listeners for KPI changes
const listeners = new Map<string, Set<(update: KPIUpdate) => void>>()

/**
 * Composable for handling dashboard KPI real-time updates via WebSocket
 *
 * Listens to KPI topics:
 *   - "kpi.owner.count_changed"
 *   - "kpi.property.count_changed"
 *   - "kpi.renter.count_changed"
 *   - "kpi.maintenance.count_changed"
 *   - "kpi.revenue.changed"
 *
 * Provides reactive state and callbacks for KPI updates
 *
 * Created: 2025-11-03
 */
export function useDashboardRealtimeKPIs() {
  const authStore = useAuthStore()

  /**
   * Subscribe to KPI-related topics after WebSocket connection
   * The backend hub requires explicit subscription to receive messages
   */
  const subscribeToKPITopics = () => {
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      console.warn('[DashboardRealtimeKPIs] Cannot subscribe - WebSocket not open')
      return
    }

    const topics = [
      'kpi.>',  // Subscribe to all kpi.* events using wildcard
    ]

    topics.forEach(topic => {
      const subscribeMessage = {
        type: 'subscribe',
        topic: topic
      }

      ws.send(JSON.stringify(subscribeMessage))
      console.log(`[DashboardRealtimeKPIs] ✅ Subscribed to topic: ${topic}`)
    })
  }

  /**
   * Connect to WebSocket server
   */
  const connect = () => {
    const token = authStore.token
    if (!token) {
      console.warn('[DashboardRealtimeKPIs] No auth token available, cannot connect to WebSocket')
      return
    }

    // Construct WebSocket URL with auth token
    // In development, Vite runs on :5173 but backend API runs on :8080
    // In production, they'll be on the same host
    const isDevelopment = import.meta.env.DEV
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'

    let wsUrl: string
    if (isDevelopment) {
      // Development: explicitly connect to backend API server
      wsUrl = `ws://localhost:8080/api/v1/realtime/ws?token=${encodeURIComponent(token)}`
    } else {
      // Production: use same host as current page
      wsUrl = `${protocol}//${window.location.host}/api/v1/realtime/ws?token=${encodeURIComponent(token)}`
    }

    console.log('[DashboardRealtimeKPIs] Connecting to WebSocket:', wsUrl.replace(/token=[^&]+/, 'token=***'))

    // Prevent duplicate connections
    if (ws) {
      console.log('[DashboardRealtimeKPIs] WebSocket already connected')
      return
    }

    try {
      ws = new WebSocket(wsUrl)

      ws.onopen = () => {
        console.log('✅ [DashboardRealtimeKPIs] WebSocket connected successfully')
        isConnected.value = true
        reconnectAttempts.value = 0

        // Subscribe to KPI topics immediately after connection
        subscribeToKPITopics()
      }

      ws.onmessage = (event) => {
        try {
          const message: WebSocketMessage = JSON.parse(event.data)

          // Filter for KPI events (NATS topics)
          if (message.type === 'event' && message.topic.startsWith('kpi.')) {
            console.log('✅ [DashboardRealtimeKPIs] Received KPI update:', message)
            handleKPIUpdate(message.topic, message.data)
          }
        } catch (error) {
          console.error('[DashboardRealtimeKPIs] Error parsing WebSocket message:', error)
        }
      }

      ws.onerror = (error) => {
        console.error('❌ [DashboardRealtimeKPIs] WebSocket error occurred:', error)
      }

      ws.onclose = (event) => {
        console.log('⚠️  [DashboardRealtimeKPIs] WebSocket disconnected')
        console.log('[DashboardRealtimeKPIs] Close code:', event.code)
        isConnected.value = false
        ws = null

        // Attempt to reconnect
        if (reconnectAttempts.value < maxReconnectAttempts) {
          reconnectAttempts.value++
          console.log(`[DashboardRealtimeKPIs] Reconnecting... (attempt ${reconnectAttempts.value}/${maxReconnectAttempts})`)
          setTimeout(connect, reconnectDelay)
        } else {
          console.error('[DashboardRealtimeKPIs] Max reconnect attempts reached')
        }
      }
    } catch (error) {
      console.error('[DashboardRealtimeKPIs] Failed to create WebSocket connection:', error)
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
   * Handle incoming KPI update based on topic
   */
  const handleKPIUpdate = (topic: string, data: any) => {
    console.log('[DashboardRealtimeKPIs] Handling KPI update:', { topic, data })

    // Extract data from payload if it exists (NATS event structure)
    const eventData = data.payload || data

    switch (topic) {
      case 'kpi.owner.count_changed':
        handleOwnerCountUpdate(eventData)
        break
      case 'kpi.property.count_changed':
        handlePropertyCountUpdate(eventData)
        break
      case 'kpi.renter.count_changed':
        handleRenterCountUpdate(eventData)
        break
      case 'kpi.maintenance.count_changed':
        handleMaintenanceCountUpdate(eventData)
        break
      case 'kpi.revenue.changed':
        handleRevenueUpdate(eventData)
        break
      default:
        console.warn('[DashboardRealtimeKPIs] Unknown KPI topic:', topic)
    }
  }

  /**
   * Handle owner count update
   */
  const handleOwnerCountUpdate = (data: OwnerCountUpdate) => {
    console.log('[DashboardRealtimeKPIs] Owner count changed:', data)
    ownerCount.value = data.new_count

    // Notify listeners
    notifyListeners('owner_count', data)
  }

  /**
   * Handle property count update
   */
  const handlePropertyCountUpdate = (data: PropertyCountUpdate) => {
    console.log('[DashboardRealtimeKPIs] Property count changed:', data)
    propertyCount.value = data.new_count

    // Notify listeners
    notifyListeners('property_count', data)
  }

  /**
   * Handle renter count update
   */
  const handleRenterCountUpdate = (data: RenterCountUpdate) => {
    console.log('[DashboardRealtimeKPIs] Renter count changed:', data)
    renterCount.value = data.new_count

    // Notify listeners
    notifyListeners('renter_count', data)
  }

  /**
   * Handle maintenance count update
   */
  const handleMaintenanceCountUpdate = (data: MaintenanceCountUpdate) => {
    console.log('[DashboardRealtimeKPIs] Maintenance count changed:', data)

    // Update the specific status count
    if (data.status in maintenanceCounts.value) {
      maintenanceCounts.value[data.status as keyof typeof maintenanceCounts.value] = data.new_count
    }

    // Notify listeners
    notifyListeners('maintenance_count', data)
  }

  /**
   * Handle revenue update
   */
  const handleRevenueUpdate = (data: RevenueUpdate) => {
    console.log('[DashboardRealtimeKPIs] Revenue changed:', data)
    monthlyRevenue.value = data.new_revenue

    // Notify listeners
    notifyListeners('revenue', data)
  }

  /**
   * Notify all listeners for a specific KPI type
   */
  const notifyListeners = (kpiType: string, update: KPIUpdate) => {
    const kpiListeners = listeners.get(kpiType)
    if (kpiListeners) {
      kpiListeners.forEach(callback => {
        try {
          callback(update)
        } catch (error) {
          console.error('[DashboardRealtimeKPIs] Error in listener callback:', error)
        }
      })
    }

    // Notify global listeners (subscribed to '*')
    const globalListeners = listeners.get('*')
    if (globalListeners) {
      globalListeners.forEach(callback => {
        try {
          callback(update)
        } catch (error) {
          console.error('[DashboardRealtimeKPIs] Error in global listener callback:', error)
        }
      })
    }
  }

  /**
   * Subscribe to KPI updates
   * @param kpiType - KPI type to listen for: 'owner_count', 'property_count', 'renter_count', 'maintenance_count', 'revenue', or '*' for all
   * @param callback - Function to call when updates are received
   * @returns Unsubscribe function
   */
  const subscribe = (kpiType: string, callback: (update: KPIUpdate) => void) => {
    if (!listeners.has(kpiType)) {
      listeners.set(kpiType, new Set())
    }
    listeners.get(kpiType)!.add(callback)

    // Return unsubscribe function
    return () => {
      const callbacks = listeners.get(kpiType)
      if (callbacks) {
        callbacks.delete(callback)
        if (callbacks.size === 0) {
          listeners.delete(kpiType)
        }
      }
    }
  }

  // Auto-connect on first use if not already connected
  if (!ws && !isConnected.value && authStore.token) {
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

    // Reactive KPI state
    ownerCount,
    propertyCount,
    renterCount,
    maintenanceCounts,
    monthlyRevenue
  }
}

export type {
  OwnerCountUpdate,
  PropertyCountUpdate,
  RenterCountUpdate,
  MaintenanceCountUpdate,
  RevenueUpdate,
  KPIUpdate,
  Money,
  WebSocketMessage
}
