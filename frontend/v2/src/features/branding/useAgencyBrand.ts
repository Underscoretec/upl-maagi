import { onMounted, onUnmounted } from 'vue'

import { applyBrand, hideBrand, showCachedBrand } from '@/lib/brand'
import { getBrand } from './api'

/**
 * Paint the agency workspace in the signed-in agency's colour while it is
 * mounted. Only the workspace: MAAGI's own pages keep MAAGI's colour (the
 * router hides it outside, index.html paints the cache only on agency URLs).
 *
 * The backend decides the colour, including any default for an agency that
 * never chose one: it is used as sent. MAAGI's colour applies only when there
 * is no valid colour (none sent, not a hex colour, request failed).
 */
export function useAgencyBrand() {
  let active = true
  // Back into the workspace: the last known colour at once, no flash of MAAGI's.
  showCachedBrand()

  onMounted(async () => {
    try {
      const brand = await getBrand()
      if (active) applyBrand(brand.primary_color?.trim() || null)
    } catch {
      // No brand (missing permission, offline…): keep the current colour.
    }
  })

  onUnmounted(() => {
    active = false
    // Leaving the workspace keeps the cache; signing out forgets it (session.ts).
    hideBrand()
  })
}
