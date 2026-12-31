import { computed } from 'vue'
import { useQueryClient, type QueryKey } from '@tanstack/vue-query'
import { useDebounceFn, useDocumentVisibility, useIntervalFn } from '@vueuse/core'

import { useEventStream } from '@/composables/useEventStream'

/** How often to ask while no event stream is open, and as a safety net while one is. */
export const REFRESH_EVERY = 60_000
export const SAFETY_REFRESH_EVERY = 5 * 60_000

export interface LiveStream {
  path: string
  signals: readonly string[]
}

/**
 * Keeps a Home page current: asks again for `keys` when one of the streams says
 * something changed, and on a timer in case an event was missed. A burst of
 * events asks once. What failed with nothing to show is left to its own Retry.
 */
export function useHomeLive(keys: readonly QueryKey[], streams: readonly LiveStream[]) {
  const client = useQueryClient()
  const visibility = useDocumentVisibility()

  const refresh = useDebounceFn(
    () => {
      for (const queryKey of keys) {
        void client.invalidateQueries({
          queryKey,
          predicate: (query) => query.state.status !== 'error' || query.state.data !== undefined,
        })
      }
    },
    800,
    { maxWait: 5_000 },
  )
  const signal = () => void refresh()

  const open = streams.map((stream) => useEventStream(stream.path, stream.signals, signal))
  const connected = computed(() => open.some((stream) => stream.connected.value))

  useIntervalFn(
    () => {
      if (visibility.value !== 'hidden') signal()
    },
    computed(() => (connected.value ? SAFETY_REFRESH_EVERY : REFRESH_EVERY)),
  )

  return { connected, signal }
}
