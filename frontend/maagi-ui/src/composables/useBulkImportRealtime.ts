import { ref } from 'vue'
import { useAuthStore } from '@/stores/auth'

interface BulkImportStatusUpdate {
  job_id: string
  old_status: string
  new_status: string
  message?: string
  tenant_id: string
  type?: string // Entity type: owners, properties, renters, etc.
  success_count?: number
  failed_count?: number
}

interface WebSocketMessage {
  id: string
  type: 'event'
  topic: string
  timestamp: number
  data: BulkImportStatusUpdate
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

// Map of job IDs to their current status
const jobStatuses = ref<Map<string, BulkImportStatusUpdate>>(new Map())

// Listeners for job status changes
const listeners = new Map<string, Set<(update: BulkImportStatusUpdate) => void>>()

// Generic topic handlers: topic prefix → handler set
// Allows other features to register WebSocket message handlers for any NATS topic
const topicHandlers = new Map<string, Set<(topic: string, data: any) => void>>()

/**
 * Composable for handling bulk import real-time status updates via WebSocket
 *
 * Listens to the topic: "import.job.status_changed" (NATS-based)
 * Provides reactive state and callbacks for job status updates
 *
 * Updated to work as a singleton service (2025-11-02)
 */
export function useBulkImportRealtime() {
  const authStore = useAuthStore()

  /**
   * Subscribe to import-related topics after WebSocket connection
   * The backend hub requires explicit subscription to receive messages
   */
  const subscribeToImportTopics = () => {
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      console.warn('[BulkImportRealtime] Cannot subscribe - WebSocket not open')
      return
    }

    const topics = [
      'import.>',  // Subscribe to all import.* events using wildcard
    ]

    // Also include any registered topic handler prefixes
    for (const prefix of topicHandlers.keys()) {
      const topicWildcard = `${prefix}.>`
      if (!topics.includes(topicWildcard)) {
        topics.push(topicWildcard)
      }
    }

    topics.forEach(topic => {
      const subscribeMessage = {
        type: 'subscribe',
        topic: topic
      }

      ws.send(JSON.stringify(subscribeMessage))
      console.log(`[BulkImportRealtime] ✅ Subscribed to topic: ${topic}`)
    })
  }

  /**
   * Connect to WebSocket server
   */
  const connect = () => {
    const token = authStore.token
    if (!token) {
      console.warn('[BulkImportRealtime] No auth token available, cannot connect to WebSocket')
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

    console.log('[BulkImportRealtime] Connecting to WebSocket:', wsUrl.replace(/token=[^&]+/, 'token=***'))

    // Prevent duplicate connections
    if (ws) {
      console.log('[BulkImportRealtime] WebSocket already connected')
      return
    }

    try {
      ws = new WebSocket(wsUrl)

      ws.onopen = () => {
        console.log('✅ [BulkImportRealtime] WebSocket connected successfully')
        console.log(`[BulkImportRealtime] Connected to: ${wsUrl}`)
        console.log(`[BulkImportRealtime] ReadyState: ${ws?.readyState} (OPEN)`)
        isConnected.value = true
        reconnectAttempts.value = 0

        // ✅ FIX: Subscribe to import topics immediately after connection
        // The backend WebSocket hub requires explicit subscription to receive messages
        subscribeToImportTopics()
      }

      ws.onmessage = (event) => {
        console.log('[BulkImportRealtime] Raw WebSocket message received:', event.data)
        try {
          const message: WebSocketMessage = JSON.parse(event.data)
          console.log('[BulkImportRealtime] Parsed message:', message)

          // Filter for import job events (NATS topics)
          // New system uses: "import.job.status_changed", "import.job.completed"
          // Also support legacy topic for backward compatibility: "shared.bulk_import.status_changed"
          if (message.type === 'event' &&
              (message.topic === 'import.job.status_changed' ||
               message.topic === 'import.job.completed' ||
               message.topic === 'shared.bulk_import.status_changed')) {
            console.log('✅ [BulkImportRealtime] Received import status update:', message)
            handleStatusUpdate(message.data)
          } else if (message.type === 'event') {
            // Dispatch to generic topic handlers
            let handled = false
            for (const [prefix, handlers] of topicHandlers) {
              if (message.topic.startsWith(prefix)) {
                const data = message.data?.payload || message.data
                handlers.forEach(handler => {
                  try { handler(message.topic, data) } catch (e) { console.error('[Realtime] Topic handler error:', e) }
                })
                handled = true
              }
            }
            if (!handled) {
              console.log(`[BulkImportRealtime] Ignored message (type: ${message.type}, topic: ${message.topic})`)
            }
          }
        } catch (error) {
          console.error('[BulkImportRealtime] Error parsing WebSocket message:', error)
          console.error('[BulkImportRealtime] Raw message data:', event.data)
        }
      }

      ws.onerror = (error) => {
        console.error('❌ [BulkImportRealtime] WebSocket error occurred:', error)
        console.error('[BulkImportRealtime] WebSocket URL:', wsUrl)
        console.error('[BulkImportRealtime] ReadyState:', ws?.readyState)
        console.error('[BulkImportRealtime] ReadyState meanings: CONNECTING=0, OPEN=1, CLOSING=2, CLOSED=3')
      }

      ws.onclose = (event) => {
        console.log('⚠️  [BulkImportRealtime] WebSocket disconnected')
        console.log('[BulkImportRealtime] Close code:', event.code)
        console.log('[BulkImportRealtime] Close reason:', event.reason || 'No reason provided')
        console.log('[BulkImportRealtime] Clean close:', event.wasClean)
        isConnected.value = false
        ws = null

        // Attempt to reconnect
        if (reconnectAttempts.value < maxReconnectAttempts) {
          reconnectAttempts.value++
          console.log(`[BulkImportRealtime] Reconnecting... (attempt ${reconnectAttempts.value}/${maxReconnectAttempts})`)
          setTimeout(connect, reconnectDelay)
        } else {
          console.error('[BulkImportRealtime] Max reconnect attempts reached')
        }
      }
    } catch (error) {
      console.error('[BulkImportRealtime] Failed to create WebSocket connection:', error)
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
   * Handle incoming bulk import status update
   */
  const handleStatusUpdate = (update: any) => {
    console.log('[BulkImportRealtime] Received status update:', update)

    // ✅ FIX: Extract data from payload if it exists (NATS event structure)
    // NATS events have structure: { event_type, payload: { actual_data } }
    const data = update.payload || update

    // Normalize the update to ensure consistency
    // Backend may send "status" or "new_status" depending on event type
    const normalizedUpdate: BulkImportStatusUpdate = {
      job_id: data.job_id,
      old_status: data.old_status || '',
      new_status: data.new_status || data.status || '', // Support both field names
      message: data.message,
      tenant_id: data.tenant_id,
      success_count: data.success_count,
      failed_count: data.failed_count
    }

    console.log('[BulkImportRealtime] Normalized update:', normalizedUpdate)

    // Update job status map
    jobStatuses.value.set(normalizedUpdate.job_id, normalizedUpdate)

    // Notify job-specific listeners
    const jobListeners = listeners.get(normalizedUpdate.job_id)
    if (jobListeners) {
      jobListeners.forEach(callback => {
        try {
          callback(normalizedUpdate)
        } catch (error) {
          console.error('[BulkImportRealtime] Error in job listener callback:', error)
        }
      })
    }

    // Notify global listeners (subscribed to '*')
    const globalListeners = listeners.get('*')
    if (globalListeners) {
      globalListeners.forEach(callback => {
        try {
          callback(normalizedUpdate)
        } catch (error) {
          console.error('[BulkImportRealtime] Error in global listener callback:', error)
        }
      })
    }
  }

  /**
   * Subscribe to status updates for a specific job
   * @param jobId - Job ID to listen for, or '*' for all jobs
   * @param callback - Function to call when status updates are received
   * @returns Unsubscribe function
   */
  const subscribe = (jobId: string, callback: (update: BulkImportStatusUpdate) => void) => {
    if (!listeners.has(jobId)) {
      listeners.set(jobId, new Set())
    }
    listeners.get(jobId)!.add(callback)

    // Return unsubscribe function
    return () => {
      const callbacks = listeners.get(jobId)
      if (callbacks) {
        callbacks.delete(callback)
        if (callbacks.size === 0) {
          listeners.delete(jobId)
        }
      }
    }
  }

  /**
   * Get the current status of a job
   */
  const getJobStatus = (jobId: string): BulkImportStatusUpdate | null => {
    return jobStatuses.value.get(jobId) || null
  }

  /**
   * Subscribe to WebSocket messages matching a NATS topic prefix.
   * Automatically sends a subscribe message to the hub if the WebSocket is open.
   * @param topicPrefix - NATS topic prefix (e.g., "rental.invitation")
   * @param handler - Callback receiving (topic, data)
   * @returns Unsubscribe function
   */
  const subscribeToTopic = (topicPrefix: string, handler: (topic: string, data: any) => void) => {
    if (!topicHandlers.has(topicPrefix)) {
      topicHandlers.set(topicPrefix, new Set())
    }
    topicHandlers.get(topicPrefix)!.add(handler)

    // If already connected, send subscribe message immediately
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({ type: 'subscribe', topic: `${topicPrefix}.>` }))
    }

    return () => {
      const handlers = topicHandlers.get(topicPrefix)
      if (handlers) {
        handlers.delete(handler)
        if (handlers.size === 0) {
          topicHandlers.delete(topicPrefix)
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
    subscribeToTopic,
    getJobStatus,

    // Reactive state
    jobStatuses
  }
}

export type { BulkImportStatusUpdate, WebSocketMessage }
