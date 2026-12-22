import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { api } from '@/lib/api'

/** GET /settings/dial-code → the agency's country pack phone defaults. */
export interface PhoneDefaults {
  /** "+225", or "" when the pack sets none (the picker starts at International). */
  dial_code: string
  country?: string
  /** ISO 3166 codes listed first in the picker. */
  preferred_countries?: string[] | null
}

export const phoneDefaultsKey = ['settings', 'dial-code'] as const

/**
 * Where phone fields start: the agency's dial code and its frequent
 * countries. Loaded once and shared; a failed read leaves fields without a
 * default (people then pick a country or type "+…").
 */
export function usePhoneDefaults() {
  const query = useQuery({
    queryKey: phoneDefaultsKey,
    queryFn: ({ signal }) => api.get<PhoneDefaults>('/settings/dial-code', { signal }),
    staleTime: Infinity,
    retry: false,
  })
  return {
    dialCode: computed(() => query.data.value?.dial_code ?? ''),
    country: computed(() => query.data.value?.country ?? ''),
    preferred: computed(() => query.data.value?.preferred_countries ?? []),
    ready: computed(() => !query.isPending.value),
  }
}
