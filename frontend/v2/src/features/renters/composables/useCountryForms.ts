import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { getUiSchema, visibleOptions, type UiSchemaName } from '../countryForms'
import { RENTER_TYPES } from '../types'

/** One country form definition, read once per session. A failure means "asks nothing". */
export function useUiSchema(name: UiSchemaName) {
  return useQuery({
    queryKey: ['ui-schemas', name],
    queryFn: ({ signal }) => getUiSchema(name, signal),
    staleTime: Infinity,
    retry: false,
  })
}

/** The renter categories to choose from. */
export function useRenterCategories() {
  const schema = useUiSchema('renter_category')
  return computed(() => {
    const listed = visibleOptions(schema.data.value, 'category').map((option) => option.value)
    return listed.length ? listed : [...RENTER_TYPES]
  })
}
