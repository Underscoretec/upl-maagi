import { watch } from 'vue'

import { useCurrentAgency } from '@/features/agency/useAgencyCurrency'
import { useAuthStore } from '@/features/auth/store'
import { useAgencyBrand } from '@/features/branding/useAgencyBrand'

/**
 * What the agency workspace needs about the agency once mounted: its brand
 * colour, and its name when the session was restored (the refresh response
 * does not carry it). The agency comes from one shared query that also holds
 * its currency and country (features/agency/useAgencyCurrency.ts).
 */
export function useAgencyContext() {
  const auth = useAuthStore()
  useAgencyBrand()

  // A failure keeps the fallback name (MAAGI) and the fallback currency.
  const { data } = useCurrentAgency()
  watch(
    data,
    (agency) => {
      if (agency?.name && !auth.user?.agencyName) auth.setAgencyName(agency.name)
    },
    { immediate: true },
  )
}
