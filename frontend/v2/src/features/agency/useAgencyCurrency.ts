import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { getCurrentAgency } from './api'

export const currentAgencyKey = ['agency', 'current'] as const

/**
 * The agency's currency (GET /tenants/current). Amounts that carry their own
 * currency (a lease's rent) use that; this is for totals sent without one.
 * null until known, or when it could not be loaded: show "—", never a guess.
 */
export function useAgencyCurrency() {
  const query = useQuery({
    queryKey: currentAgencyKey,
    queryFn: () => getCurrentAgency(),
    // The agency's currency does not change during a session.
    staleTime: Infinity,
  })
  return computed(() => query.data.value?.currency || null)
}
