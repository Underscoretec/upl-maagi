import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { isApiError } from '@/lib/api'
import { getUnreadCount, notificationKeys } from '../api'

/** How often the count is asked for while there is no live stream. */
export const UNREAD_POLL_MS = 60_000
/** With one, only a safety net: a proxy can hold events back without closing. */
export const UNREAD_SAFETY_POLL_MS = 5 * 60_000

/** `pollMs`: only the bell passes it, so there is one timer. */
export function useUnreadCount(pollMs: MaybeRefOrGetter<number | false> = false) {
  const query = useQuery({
    queryKey: notificationKeys.unreadCount(),
    queryFn: ({ signal }) => getUnreadCount(signal),
    refetchInterval: () => toValue(pollMs),
    refetchOnWindowFocus: true,
  })

  return {
    /** The last known count; 0 until there is one. A failure stays silent. */
    unread: computed(() => query.data.value ?? 0),
    forbidden: computed(() => isApiError(query.error.value) && query.error.value.status === 403),
  }
}
