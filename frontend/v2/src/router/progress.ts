import { shallowRef } from 'vue'
import type { RouteLocationNormalized, Router } from 'vue-router'

/** True while a page change is under way: guards (the session check), the page's code loading. */
export const navigating = shallowRef(false)

/**
 * Track page changes for the progress bar (components/RouteProgress.vue).
 * Register before any other guard, so the bar starts before a slow guard runs.
 */
export function trackNavigation(router: Router): void {
  // Only the latest navigation counts: an older one that is cancelled or
  // redirected must not end the bar while the newer one still loads.
  let pending: RouteLocationNormalized | null = null

  router.beforeEach((to) => {
    pending = to
    navigating.value = true
  })

  const settle = (to: RouteLocationNormalized) => {
    if (to !== pending) return
    pending = null
    navigating.value = false
  }
  router.afterEach((to) => settle(to))
  // A page whose code fails to load ends in onError, not afterEach.
  router.onError((_error, to) => settle(to))
}
