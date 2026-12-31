import { useRouter, type RouteLocationRaw } from 'vue-router'

import { useAuthStore } from '@/features/auth/store'

/**
 * Whether the signed-in person may open a page: it exists in this release and
 * they hold what its route asks for. A link they cannot use is not shown.
 */
export function useCanOpen() {
  const router = useRouter()
  const auth = useAuthStore()
  return (to: RouteLocationRaw) => {
    const route = router.resolve(to)
    if (!route.name || route.name === 'not-found') return false
    const { permissions, agencyAdmin } = route.meta
    return (permissions ?? []).every(auth.can) && (!agencyAdmin || auth.isAgencyAdmin)
  }
}
