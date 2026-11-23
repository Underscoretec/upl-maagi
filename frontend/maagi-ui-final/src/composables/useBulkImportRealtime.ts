import { ref } from 'vue'
import { useAuthStore } from '@/stores/auth'

interface BulkImportStatusUpdate {
  job_id: string
  old_status: string
  new_status: string
  message?: string
  tenant_id: string
  success_count?: number
  failed_count?: number
  processed_records?: number
  total_rows?: number
  successful_records?: number
  failed_records?: number
}

interface WebSocketMessage {
  id: string
  type: 'event'
  topic: string
  timestamp: number
  data: BulkImportStatusUpdate
  metadata?: {
    source: string
    priority: string
  }
}

let ws: WebSocket | null = null
const isConnected = ref(false)
const reconnectAttempts = ref(0)
const maxReconnectAttempts = 5
const reconnectDelay = 3000

const jobStatuses = ref<Map<string, BulkImportStatusUpdate>>(new Map())
const listeners = new Map<string, Set<(update: BulkImportStatusUpdate) => void>>()

/**
 * Composable for handling bulk import real-time status updates via WebSocket
 *
 * Listens to the topic: "import.job.status_changed" (NATS-based)
 * Provides reactive state and callbacks for job status updates
 */
export function useBulkImportRealtime() {
  const authStore = useAuthStore()

  const subscribeToImportTopics = () => {
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      console.warn('[BulkImportRealtime] Cannot subscribe - WebSocket not open')
      return
    }

    const topics = [
      'import.>',
    ]

    topics.forEach(topic => {
      const subscribeMessage = {
        type: 'subscribe',
        topic: topic
      }

      ws!.send(JSON.stringify(subscribeMessage))
    })
  }

  const connect = () => {
    const token = authStore.accessToken
    if (!token) {
      console.warn('[BulkImportRealtime] No auth token available, cannot connect to WebSocket')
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


    if (ws) {
      return
    }

    try {
      ws = new WebSocket(wsUrl)

      ws.onopen = () => {
        isConnected.value = true
        reconnectAttempts.value = 0

        subscribeToImportTopics()
      }

      ws.onmessage = (event) => {
        try {
          const message: WebSocketMessage = JSON.parse(event.data)

          if (message.type === 'event' &&
              (message.topic === 'import.job.status_changed' ||
               message.topic === 'import.job.completed' ||
               message.topic === 'shared.bulk_import.status_changed')) {
            handleStatusUpdate(message.data, message.topic)
          } else {
          }
        } catch (error) {
          console.error('[BulkImportRealtime] Error parsing WebSocket message:', error)
          console.error('[BulkImportRealtime] Raw message data:', event.data)
        }
      }

      ws.onerror = (error) => {
        console.error('[BulkImportRealtime] WebSocket error occurred:', error)
        console.error('[BulkImportRealtime] WebSocket URL:', wsUrl)
        console.error('[BulkImportRealtime] ReadyState:', ws?.readyState)
      }

      ws.onclose = (event) => {
        isConnected.value = false
        ws = null

        // Attempt to reconnect
        if (reconnectAttempts.value < maxReconnectAttempts) {
          reconnectAttempts.value++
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
   * @param update The update data from WebSocket message
   * @param topic The WebSocket topic (e.g., 'import.job.status_changed' or 'import.job.completed')
   */
  const handleStatusUpdate = (update: any, topic?: string) => {

    // Extract data from payload if it exists (NATS event structure)
    const data = update.payload || update

    // Handle different event types
    // 'import.job.completed' uses 'status' field, 'import.job.status_changed' uses 'new_status'
    const status = topic === 'import.job.completed' 
      ? (data.status || 'completed')
      : (data.new_status || data.status || '')

    // Normalize the update to ensure consistency
    // Backend sends: processed_rows, total_rows, success_count, failed_count
    // We map to both names for compatibility
    const normalizedUpdate: BulkImportStatusUpdate = {
      job_id: data.job_id || data.id,
      old_status: data.old_status || '',
      new_status: status,
      message: data.message || data.error_message,
      tenant_id: data.tenant_id,
      success_count: data.success_count || 0,
      failed_count: data.failed_count || 0,
      processed_records: data.processed_rows || data.processed_records || data.processedRecords || 0,
      total_rows: data.total_rows || data.totalRows || data.total_records || 0,
      successful_records: data.success_count || data.successful_records || 0,
      failed_records: data.failed_count || data.failed_records || 0,
    }


    jobStatuses.value.set(normalizedUpdate.job_id, normalizedUpdate)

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
    if (!isConnected.value && !ws) {
      console.warn('[BulkImportRealtime] WebSocket not connected, attempting to connect...')
      connect()
    }

    if (!listeners.has(jobId)) {
      listeners.set(jobId, new Set())
    }
    listeners.get(jobId)!.add(callback)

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

  if (!ws && !isConnected.value && authStore.accessToken) {
    setTimeout(() => {
      if (!isConnected.value && authStore.accessToken) {
        connect()
      }
    }, 100)
  }

  return {
    isConnected,
    reconnectAttempts,
    connect,
    disconnect,
    subscribe,
    getJobStatus,
    jobStatuses
  }
}

export type { BulkImportStatusUpdate, WebSocketMessage }

