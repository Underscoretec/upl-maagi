import { ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { eventBus } from '@/utils/event-bus'
import type { Prospect } from '@/services/prospectApi'

interface ProspectStatusUpdate {
  prospect_id: string
  old_status: string
  new_status: string
  message?: string
  timestamp: string
}

interface ProspectEvent {
  id: string
  type: 'event'
  topic: string
  timestamp: number
  data: ProspectStatusUpdate | Prospect | any
  metadata?: {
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

// Map of prospect IDs to their current status
const prospectStatuses = ref<Map<string, ProspectStatusUpdate>>(new Map())

// Listeners for prospect status changes
const listeners = new Map<string, Set<(update: ProspectStatusUpdate | Prospect) => void>>()

/**
 * Composable for handling prospect real-time status updates via WebSocket
 *
 * Listens to the topics:
 * - "rental.prospect.created"
 * - "rental.prospect.approved"
 * - "rental.prospect.rejected"
 * - "rental.application.submitted"
 * - "rental.renter.activated"
 * - "rental.lease.created"
 * - "rental.payment.received"
 *
 * Provides reactive state and callbacks for prospect status updates
 */
export function useProspectRealtime() {
  const authStore = useAuthStore()

  /**
   * Subscribe to prospect-related topics after WebSocket connection
   * The backend hub requires explicit subscription to receive messages
   */
  const subscribeToProspectTopics = () => {
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      console.warn('[ProspectRealtime] Cannot subscribe - WebSocket not open')
      return
    }

    const topics = [
      'rental.prospect.>',  // Subscribe to all rental.prospect.* events using wildcard
      'rental.application.>',  // Subscribe to application events
      'rental.renter.>',  // Subscribe to renter activation events
      'rental.lease.>',  // Subscribe to lease events
      'rental.payment.>',  // Subscribe to payment events
    ]

    topics.forEach(topic => {
      const subscribeMessage = {
        type: 'subscribe',
        topic: topic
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
      console.warn('[ProspectRealtime] No auth token available, cannot connect to WebSocket')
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

        // Subscribe to prospect topics immediately after connection
        subscribeToProspectTopics()
      }

      ws.onmessage = (event) => {
        try {
          // Handle multiple JSON objects in a single message (split by newlines)
          const rawData = event.data.toString()
          const messages = rawData.split('\n').filter((line: string) => line.trim().length > 0)
          
          for (const messageStr of messages) {
            try {
              const message: ProspectEvent | any = JSON.parse(messageStr)
              
              // Handle ACK messages (subscription confirmations)
              if (message.type === 'ack') {
                continue
              }

              // Handle CONNECTED messages
              if (message.type === 'connected') {
                continue
              }

              // Only process actual event messages
              if (message.type === 'event' &&
                  (message.topic.startsWith('rental.prospect.') ||
                   message.topic.startsWith('rental.application.') ||
                   message.topic.startsWith('rental.renter.') ||
                   message.topic.startsWith('rental.lease.') ||
                   message.topic.startsWith('rental.payment.'))) {
                handleProspectEvent(message as ProspectEvent)
              } else if (message.type !== 'ack' && message.type !== 'connected') {
                // Only log non-ACK, non-CONNECTED messages that we're ignoring
              }
            } catch (parseError) {
              // If individual message parsing fails, log it but continue with other messages
              console.warn('[ProspectRealtime] Failed to parse individual message:', parseError)
              console.warn('[ProspectRealtime] Message string:', messageStr)
            }
          }
        } catch (error) {
          console.error('[ProspectRealtime] Error processing WebSocket message:', error)
          console.error('[ProspectRealtime] Raw message data:', event.data)
        }
      }

      ws.onerror = (error) => {
        console.error('[ProspectRealtime] WebSocket error occurred:', error)
        console.error('[ProspectRealtime] WebSocket URL:', wsUrl)
        console.error('[ProspectRealtime] ReadyState:', ws?.readyState)
      }

      ws.onclose = (event) => {
        isConnected.value = false
        ws = null

        // Attempt to reconnect
        if (reconnectAttempts.value < maxReconnectAttempts) {
          reconnectAttempts.value++
          setTimeout(connect, reconnectDelay)
        } else {
          console.error('[ProspectRealtime] Max reconnect attempts reached')
        }
      }
    } catch (error) {
      console.error('[ProspectRealtime] Failed to create WebSocket connection:', error)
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
   * Handle incoming prospect event
   */
  const handleProspectEvent = (message: ProspectEvent) => {

    // Extract data from payload if it exists (NATS event structure)
    const data = message.data?.payload || message.data

    // Map event topics to event bus events
    const topic = message.topic

    if (topic === 'rental.prospect.created') {
      // Prospect created
      const prospect = data as Prospect
      eventBus.emit('prospect:created', { prospectId: prospect.id, prospect })
      eventBus.emit('data:refresh:prospects', {})
      
      // Notify listeners
      notifyListeners('*', prospect)
      notifyListeners(prospect.id, prospect)
    } else if (topic === 'rental.prospect.approved') {
      // Prospect approved
      const prospectId = data.prospect_id || data.ProspectID || message.data?.aggregate_id
      eventBus.emit('prospect:approved', { prospectId })
      eventBus.emit('data:refresh:prospects', {})
      
      const update: ProspectStatusUpdate = {
        prospect_id: prospectId,
        old_status: 'applicant',
        new_status: 'approved',
        timestamp: new Date().toISOString(),
        message: data.message || 'Prospect approved'
      }
      prospectStatuses.value.set(prospectId, update)
      notifyListeners('*', update)
      notifyListeners(prospectId, update)
    } else if (topic === 'rental.prospect.rejected') {
      // Prospect rejected
      const prospectId = data.prospect_id || data.ProspectID || message.data?.aggregate_id
      eventBus.emit('prospect:rejected', { prospectId })
      eventBus.emit('data:refresh:prospects', {})
      
      const update: ProspectStatusUpdate = {
        prospect_id: prospectId,
        old_status: 'applicant',
        new_status: 'rejected',
        timestamp: new Date().toISOString(),
        message: data.rejection_reason || 'Prospect rejected'
      }
      prospectStatuses.value.set(prospectId, update)
      notifyListeners('*', update)
      notifyListeners(prospectId, update)
    } else if (topic === 'rental.application.submitted') {
      // Application submitted
      const prospectId = data.prospect_id || data.ProspectID || message.data?.aggregate_id
      eventBus.emit('prospect:application:submitted', { prospectId })
      eventBus.emit('data:refresh:prospects', {})
      
      const update: ProspectStatusUpdate = {
        prospect_id: prospectId,
        old_status: 'prospect',
        new_status: 'applicant',
        timestamp: new Date().toISOString(),
        message: 'Application submitted'
      }
      prospectStatuses.value.set(prospectId, update)
      notifyListeners('*', update)
      notifyListeners(prospectId, update)
    } else if (topic === 'rental.renter.activated') {
      // Renter activated (prospect converted to renter)
      const prospectId = data.prospect_id || data.ProspectID || message.data?.aggregate_id
      eventBus.emit('prospect:converted:renter', { prospectId, renterId: data.renter_profile_id })
      eventBus.emit('data:refresh:prospects', {})
      
      const update: ProspectStatusUpdate = {
        prospect_id: prospectId,
        old_status: 'approved',
        new_status: 'renter',
        timestamp: new Date().toISOString(),
        message: 'Prospect converted to renter'
      }
      prospectStatuses.value.set(prospectId, update)
      notifyListeners('*', update)
      notifyListeners(prospectId, update)
    } else if (topic.startsWith('rental.lease.')) {
      // Lease created/activated
      const prospectId = data.prospect_id || data.ProspectID
      if (prospectId) {
        eventBus.emit('prospect:lease:created', { prospectId, leaseId: data.lease_id })
        eventBus.emit('data:refresh:prospects', {})
        notifyListeners('*', { prospect_id: prospectId, lease_id: data.lease_id })
        notifyListeners(prospectId, { prospect_id: prospectId, lease_id: data.lease_id })
      }
    } else if (topic.startsWith('rental.payment.')) {
      // Payment received
      const prospectId = data.prospect_id || data.ProspectID
      if (prospectId) {
        eventBus.emit('prospect:payment:received', { prospectId, paymentId: data.payment_id })
        eventBus.emit('data:refresh:prospects', {})
        notifyListeners('*', { prospect_id: prospectId, payment_id: data.payment_id })
        notifyListeners(prospectId, { prospect_id: prospectId, payment_id: data.payment_id })
      }
    }
  }

  /**
   * Notify listeners for a specific prospect or all prospects
   */
  const notifyListeners = (prospectId: string, update: ProspectStatusUpdate | Prospect | any) => {
    const prospectListeners = listeners.get(prospectId)
    if (prospectListeners) {
      prospectListeners.forEach(callback => {
        try {
          callback(update)
        } catch (error) {
          console.error('[ProspectRealtime] Error in prospect listener callback:', error)
        }
      })
    }
  }

  /**
   * Subscribe to status updates for a specific prospect
   * @param prospectId - Prospect ID to listen for, or '*' for all prospects
   * @param callback - Function to call when status updates are received
   * @returns Unsubscribe function
   */
  const subscribe = (prospectId: string, callback: (update: ProspectStatusUpdate | Prospect) => void) => {
    if (!listeners.has(prospectId)) {
      listeners.set(prospectId, new Set())
    }
    listeners.get(prospectId)!.add(callback)

    // Return unsubscribe function
    return () => {
      const callbacks = listeners.get(prospectId)
      if (callbacks) {
        callbacks.delete(callback)
        if (callbacks.size === 0) {
          listeners.delete(prospectId)
        }
      }
    }
  }

  /**
   * Get the current status of a prospect
   */
  const getProspectStatus = (prospectId: string): ProspectStatusUpdate | null => {
    return prospectStatuses.value.get(prospectId) || null
  }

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
    getProspectStatus,

    // Reactive state
    prospectStatuses
  }
}

export type { ProspectStatusUpdate, ProspectEvent }

