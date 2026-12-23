import { watch } from 'vue'
import type { Router } from 'vue-router'

import { useToast } from '@/composables/useToast'
import { configureApiAuth } from '@/lib/api'
import { applyBrand } from '@/lib/brand'
import { queryClient } from '@/lib/query'
import { REFRESH_TOKEN_KEY, useAuthStore } from './store'

/**
 * Wire the auth store to the API client and the router. Call once at startup,
 * after Pinia is installed. Returns a teardown (used by tests).
 */
export function setupAuth(router: Router): () => void {
  const auth = useAuthStore()
  const toast = useToast()

  configureApiAuth({
    getAccessToken: () => auth.accessToken,
    refresh: () => auth.refresh(),
    onSessionExpired: () => auth.endSession('expired'),
  })

  // One place decides where a user goes when their session ends.
  const stopWatch = watch(
    () => auth.isAuthenticated,
    (signedIn, wasSignedIn) => {
      if (signedIn || !wasSignedIn) return
      // The next person on this device must not see the last one's data.
      queryClient.clear()
      toast.clear()
      applyBrand(null)
      const current = router.currentRoute.value
      const locale = current.params.locale
      if (auth.signOutReason === 'expired' && current.meta.requiresAuth) {
        void router.replace({
          name: 'login',
          params: { locale },
          query: { redirect: current.fullPath, reason: 'expired' },
        })
      } else if (current.meta.requiresAuth) {
        void router.replace({ name: 'login', params: { locale } })
      }
    },
  )

  // Signing out in one tab signs out the others.
  const onStorage = (event: StorageEvent) => {
    if (event.key === REFRESH_TOKEN_KEY && event.newValue === null && auth.isAuthenticated) {
      auth.endSession('logout')
    }
  }
  window.addEventListener('storage', onStorage)

  return () => {
    stopWatch()
    window.removeEventListener('storage', onStorage)
    configureApiAuth(null)
  }
}
