/**
 * useReportNotifications
 *
 * Opens a Server-Sent Events connection to `/api/v1/realtime/sse/reports`
 * and pipes completion / failure events into the reports Pinia store.
 *
 * The browser's native EventSource handles automatic reconnection.
 * On each (re-)connect we do a single snapshot fetch (`listJobs`) to reconcile
 * any jobs that completed while the connection was down — this is not polling.
 *
 * Usage: call this composable once from App.vue (or a layout that is
 * mounted for the full authenticated session).  The SSE channel is torn
 * down when the component unmounts (i.e. on logout).
 */

import { onMounted, onUnmounted, watch } from 'vue'
import { useReportsStore } from '@/stores/reports'
import type { ReportSSEEvent } from '@/types/reports'

export function useReportNotifications(options?: { enabled?: boolean }) {
  const reportsStore = useReportsStore()
  const enabled = options?.enabled ?? true

  let es: EventSource | null = null
  let unmounted = false

  function getToken(): string | null {
    return (
      localStorage.getItem('maagi_access_token') ||
      localStorage.getItem('token') ||
      null
    )
  }

  function connect(): void {
    if (unmounted || !enabled) return

    const token = getToken()
    if (!token) return // Not authenticated; EventSource would fail with 401

    disconnect() // Clean up any previous connection

    const url = `/api/v1/realtime/sse/reports?token=${encodeURIComponent(token)}`
    es = new EventSource(url)

    es.onopen = () => {
      // Snapshot fetch on (re-)connect to reconcile jobs completed offline.
      // Preserve the user's current page + page_size — hardcoding (1, 50)
      // here would override the list view's pagination state and silently
      // collapse multi-page lists into a single oversized page (the user
      // sees "Page 1 of 1" with 40 rows even though the table is paginated
      // at 20 per page).
      // Fire-and-forget — the store handles merging.
      reportsStore
        .fetchJobs(reportsStore.currentPage || 1, reportsStore.pageSize || 20)
        .catch(() => {
          // Ignore errors — SSE events will still update the store
        })
    }

    es.onmessage = (event: MessageEvent) => {
      try {
        const payload: ReportSSEEvent = JSON.parse(event.data)
        if (
          payload.type === 'report_completed' ||
          payload.type === 'report_failed'
        ) {
          reportsStore.applyReportEvent(payload)
        }
      } catch {
        // Ignore malformed frames
      }
    }

    es.onerror = () => {
      // EventSource reconnects automatically; nothing to do here.
      // The `onopen` handler will fire again and trigger the snapshot fetch.
    }
  }

  function disconnect(): void {
    if (es) {
      es.close()
      es = null
    }
  }

  onMounted(() => {
    if (enabled) connect()
  })

  onUnmounted(() => {
    unmounted = true
    disconnect()
  })

  return { connect, disconnect }
}
