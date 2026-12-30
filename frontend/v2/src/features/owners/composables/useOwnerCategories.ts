import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { getUiSchema, visibleOptions } from '@/features/renters/countryForms'
import { OFFERED_OWNER_TYPES, OWNER_TYPES, type OwnerType } from '../types'

const isOwnerType = (value: string): value is OwnerType =>
  (OWNER_TYPES as readonly string[]).includes(value)

/**
 * The owner categories to choose from: what the agency's country offers (UI schema
 * `owner_category`; Côte d'Ivoire has no trust or partnership), else the shared party
 * categories. `current` (an owner's stored category) is always kept: the backend keeps
 * it even when the country no longer offers it.
 */
export function useOwnerCategories(current?: MaybeRefOrGetter<string | undefined>) {
  const schema = useQuery({
    queryKey: ['ui-schemas', 'owner_category'],
    queryFn: ({ signal }) => getUiSchema('owner_category', signal),
    staleTime: Infinity,
    retry: false,
  })
  return computed<OwnerType[]>(() => {
    const listed = visibleOptions(schema.data.value, 'category')
      .map((option) => option.value)
      .filter(isOwnerType)
    const offered = listed.length ? listed : [...OFFERED_OWNER_TYPES]
    const kept = toValue(current)
    return kept && isOwnerType(kept) && !offered.includes(kept) ? [...offered, kept] : offered
  })
}
