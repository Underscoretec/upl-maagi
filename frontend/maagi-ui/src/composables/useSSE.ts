import { ref, onMounted, onUnmounted } from 'vue'

export interface SSEEvent {
  type: string
  data: any
  timestamp?: string
}

export interface UseSSEOptions {
  /** SSE endpoint path (appended to /api/v1/realtime/sse/) */
  endpoint: string
  /** Event types to listen for. Each triggers the onEvent callback. */
  events: string[]
  /** Called when a matching event is received */
  onEvent: (event: SSEEvent) => void
  /** Whether to connect automatically on mount (default: true) */
  autoConnect?: boolean
}

/**
 * Generic composable for Server-Sent Events (SSE) connections.
 *
 * Handles authentication via query-param token (required because EventSource
 * API cannot send custom headers), automatic reconnection with exponential
 * backoff, and clean lifecycle management.
 *
 * Usage examples:
 *
 *   // Owner maintenance view
 *   useSSE({
 *     endpoint: 'owner-dashboard',
 *     events: ['maintenance-update'],
 *     onEvent: () => loadMaintenance()
 *   })
 *
 *   // Owner dashboard (multiple event types)
 *   useSSE({
 *     endpoint: 'owner-dashboard',
 *     events: ['dashboard-update', 'payment-received', 'maintenance-update', 'message-received'],
 *     onEvent: (event) => handleDashboardEvent(event)
 *   })
 *
 *   // Renter portal notifications
 *   useSSE({
 *     endpoint: 'notifications',
 *     events: ['notification'],
 *     onEvent: (event) => addNotification(event.data)
 *   })
 */
export function useSSE(options: UseSSEOptions) {
  const { endpoint, events, onEvent, autoConnect = true } = options

  const eventSource = ref<EventSource | null>(null)
  const isConnected = ref(false)
  const MAX_RETRIES = 5
  let retryCount = 0
  let retryTimer: ReturnType<typeof setTimeout> | null = null
  let unmounted = false

  function connect() {
    if (unmounted) return
    if (retryCount >= MAX_RETRIES) return

    const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
    if (!token) return

    const url = `/api/v1/realtime/sse/${endpoint}?token=${encodeURIComponent(token)}`

    try {
      const es = new EventSource(url)
      eventSource.value = es

      for (const eventType of events) {
        es.addEventListener(eventType, (e: Event) => {
          try {
            onEvent({ type: eventType, data: JSON.parse((e as MessageEvent).data) })
          } catch {
            // Ignore malformed JSON frames
          }
        })
      }

      es.onopen = () => {
        isConnected.value = true
        retryCount = 0 // Reset on successful connection
      }

      es.onerror = () => {
        isConnected.value = false
        es.close()
        eventSource.value = null
        // Reconnect with exponential backoff: 5s, 10s, 20s, 40s, 60s
        if (!unmounted && retryCount < MAX_RETRIES) {
          const delay = Math.min(5000 * Math.pow(2, retryCount), 60000)
          retryCount++
          retryTimer = setTimeout(connect, delay)
        }
      }
    } catch {
      isConnected.value = false
    }
  }

  function disconnect() {
    unmounted = true
    if (retryTimer) {
      clearTimeout(retryTimer)
      retryTimer = null
    }
    eventSource.value?.close()
    eventSource.value = null
    isConnected.value = false
  }

  if (autoConnect) {
    onMounted(connect)
  }
  onUnmounted(disconnect)

  return { isConnected, connect, disconnect }
}
