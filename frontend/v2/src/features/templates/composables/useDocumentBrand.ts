import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { brandKeys, getBrand } from '@/features/branding/api'
import { sampleAgency } from '../design/specs/agency'
import type { BrandingValues } from '../render/runtime'

/**
 * The agency's brand as documents get it (branding.*), for previews: the
 * same settings the backend reads at generation. Previews still work, in the
 * default look, while it loads or if it cannot be read.
 */
export function useDocumentBrand() {
  const query = useQuery({
    queryKey: brandKeys.current(),
    queryFn: ({ signal }) => getBrand(signal),
    staleTime: 5 * 60_000,
  })
  const brand = computed(() => query.data.value ?? null)
  const branding = computed<BrandingValues>(() => ({ ...brand.value }))
  const agency = computed(() => sampleAgency(brand.value?.company_name))
  const colours = computed(() => ({
    primary: brand.value?.primary_color ?? undefined,
    secondary: brand.value?.secondary_color ?? undefined,
    accent: brand.value?.accent_color ?? undefined,
  }))
  return { query, brand, branding, agency, colours }
}
