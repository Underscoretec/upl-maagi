import { computed, shallowRef } from 'vue'
import { keepPreviousData, useQuery, type QueryKey } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'

/** A picker's matches: asked only while it is open, a moment after the typing stops. */
export function useServerSearch<T>(
  key: (term: string) => QueryKey,
  fetch: (term: string, signal: AbortSignal) => Promise<T[]>,
) {
  const term = shallowRef('')
  const open = shallowRef(false)
  const debounced = refDebounced(term, 300)
  const search = computed(() => debounced.value.trim())
  const query = useQuery({
    queryKey: computed(() => key(search.value)),
    queryFn: ({ signal }) => fetch(search.value, signal),
    placeholderData: keepPreviousData,
    enabled: open,
  })
  return { term, open, query, items: computed(() => query.data.value ?? []) }
}
