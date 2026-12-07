import { onMounted } from 'vue'

import { getCurrentAgency } from '@/features/agency/api'
import { useAuthStore } from '@/features/auth/store'
import { useAgencyBrand } from '@/features/branding/useAgencyBrand'

/**
 * What the agency workspace needs about the agency once mounted: its brand
 * colour, and its name when the session was restored (the refresh response
 * does not carry it).
 */
export function useAgencyContext() {
  const auth = useAuthStore()
  useAgencyBrand()

  onMounted(async () => {
    if (auth.user?.agencyName) return
    try {
      auth.setAgencyName((await getCurrentAgency()).name)
    } catch {
      // Keep the fallback name (MAAGI).
    }
  })
}
