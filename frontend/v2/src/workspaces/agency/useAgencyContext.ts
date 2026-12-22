import { onMounted } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'

import { getCurrentAgency } from '@/features/agency/api'
import { currentAgencyKey } from '@/features/agency/useAgencyCurrency'
import { useAuthStore } from '@/features/auth/store'
import { useAgencyBrand } from '@/features/branding/useAgencyBrand'

/**
 * What the agency workspace needs about the agency once mounted: its brand
 * colour, and its name when the session was restored (the refresh response
 * does not carry it). The agency record is cached: useAgencyCurrency reads
 * the same one.
 */
export function useAgencyContext() {
  const auth = useAuthStore()
  const queryClient = useQueryClient()
  useAgencyBrand()

  onMounted(async () => {
    if (auth.user?.agencyName) return
    try {
      const agency = await queryClient.fetchQuery({
        queryKey: currentAgencyKey,
        queryFn: () => getCurrentAgency(),
        staleTime: Infinity,
      })
      auth.setAgencyName(agency.name)
    } catch {
      // Keep the fallback name (MAAGI).
    }
  })
}
