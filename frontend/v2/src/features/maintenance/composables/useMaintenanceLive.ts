import { useQueryClient } from '@tanstack/vue-query'
import { useDebounceFn } from '@vueuse/core'

import { useEventStream } from '@/composables/useEventStream'
import { maintenanceKeys } from '../api'

/** How often to ask while no event stream is open, and as a safety net while one is. */
export const REFRESH_EVERY = 60_000
export const SAFETY_REFRESH_EVERY = 5 * 60_000

/**
 * Asks again for the maintenance figures and lists on screen when a request
 * changes. A burst of events asks once; what failed or was refused is left to
 * its own Retry.
 */
export function useMaintenanceLive() {
  const client = useQueryClient()
  const refresh = useDebounceFn(
    () =>
      client.invalidateQueries({
        queryKey: maintenanceKeys.all,
        predicate: (query) => query.state.status !== 'error',
      }),
    800,
    { maxWait: 5_000 },
  )
  return useEventStream('/realtime/sse/maintenance', ['maintenance_update'], () => void refresh())
}
