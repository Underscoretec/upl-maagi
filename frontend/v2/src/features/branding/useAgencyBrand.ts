import { onUnmounted, watch } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { useAuthStore } from '@/features/auth/store'
import { applyBrand, hideBrand, showCachedBrand } from '@/lib/brand'
import { getBrand } from './api'

export const brandKeys = {
  current: () => ['agency', 'brand'] as const,
}

/**
 * Paint the agency workspace in the signed-in agency's colour while it is
 * mounted. Only the workspace: MAAGI's own pages keep MAAGI's colour (the
 * router hides it outside, index.html paints the cache only on agency URLs).
 *
 * The backend decides the colour, including any default for an agency that
 * never chose one: it is used as sent (adjusted only to stay readable).
 * MAAGI's colour applies when the API sends no valid colour.
 *
 * A failed request is not shown to the user, as nothing they do depends on it:
 * network and server errors are retried (lib/query.ts), and until one succeeds
 * the last known colour stays, or MAAGI's when there is none.
 */
export function useAgencyBrand() {
  const auth = useAuthStore()
  // Back into the workspace: the last known colour at once, no flash of MAAGI's.
  showCachedBrand()

  const { data } = useQuery({
    queryKey: brandKeys.current(),
    // null, not undefined, for an empty body: a query may not resolve to undefined.
    queryFn: async () => (await getBrand()) ?? null,
  })
  watch(
    data,
    (brand) => {
      // Not loaded, or signed out meanwhile: the next user must not get this colour.
      if (brand === undefined || !auth.isAuthenticated) return
      applyBrand(brand?.primary_color)
    },
    { immediate: true },
  )

  // Leaving the workspace keeps the cache; signing out forgets it (session.ts).
  onUnmounted(hideBrand)
}
