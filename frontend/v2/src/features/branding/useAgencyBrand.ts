import { onMounted, onUnmounted } from 'vue'

import { applyBrand } from '@/lib/brand'
import { getBrand } from './api'

/**
 * The colour the backend returns when an agency never chose one. It is not
 * the agency's brand, so MAAGI's own colour is used instead. (Asked the
 * backend to return no colour in that case; remove this then.)
 */
const BACKEND_DEFAULT_COLOR = '#1a73e8'

/**
 * Paint the workspace in the signed-in agency's colour while it is mounted,
 * and go back to MAAGI's colour when it unmounts (sign-out).
 */
export function useAgencyBrand() {
  let active = true

  onMounted(async () => {
    try {
      const brand = await getBrand()
      const color = brand.primary_color?.trim().toLowerCase()
      if (active) applyBrand(color && color !== BACKEND_DEFAULT_COLOR ? color : null)
    } catch {
      // No brand (missing permission, offline…): keep the current colour.
    }
  })

  onUnmounted(() => {
    active = false
    applyBrand(null)
  })
}
