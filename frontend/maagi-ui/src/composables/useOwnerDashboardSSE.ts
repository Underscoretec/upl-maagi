import { useSSE, type SSEEvent } from './useSSE'

export type { SSEEvent as DashboardEvent }

/**
 * SSE composable for the owner dashboard stream.
 *
 * Thin wrapper around useSSE that connects to the owner-dashboard endpoint
 * and listens for all owner-relevant event types.
 *
 * @deprecated Prefer useSSE directly for new code — this wrapper exists
 *             for backward compatibility with existing consumers.
 */
export function useOwnerDashboardSSE(onEvent: (event: SSEEvent) => void) {
  return useSSE({
    endpoint: 'owner-dashboard',
    events: ['dashboard-update', 'payment-received', 'maintenance-update', 'message-received'],
    onEvent,
  })
}
