import { computed } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'

import { listProspects, prospectKeys } from '../api'
import {
  PROSPECT_SOURCES,
  PROSPECT_STATUSES,
  type ProspectListFilters,
  type ProspectSource,
  type ProspectStatus,
} from '../types'

const first = (value: unknown) => (Array.isArray(value) ? value[0] : value)
const oneOf = <T extends string>(values: readonly T[], value: unknown): value is T =>
  (values as readonly unknown[]).includes(value)

/** Read the filters from the URL; anything invalid falls back to the default. */
export function filtersFromQuery(query: Record<string, unknown>): ProspectListFilters {
  const page = Number(first(query.page))
  const status = first(query.status)
  const source = first(query.source)
  const q = first(query.q)
  return {
    page: Number.isInteger(page) && page > 0 ? page : 1,
    ...(typeof q === 'string' && q.trim() ? { search: q.trim() } : {}),
    ...(oneOf(PROSPECT_STATUSES, status) ? { status } : {}),
    ...(oneOf(PROSPECT_SOURCES, source) ? { source } : {}),
  }
}

/**
 * The prospects list: filters live in the URL query (shareable, survive
 * reload, back button), the page comes from TanStack Query. A filter change
 * starts again from page 1.
 */
export function useProspectList() {
  const route = useRoute()
  const router = useRouter()
  const filters = computed(() => filtersFromQuery(route.query))

  const query = useQuery({
    queryKey: computed(() => prospectKeys.list(filters.value)),
    queryFn: ({ signal }) => listProspects(filters.value, signal),
    placeholderData: keepPreviousData,
  })

  function setQuery(changes: LocationQueryRaw) {
    void router.replace({ query: { ...route.query, ...changes, page: undefined } })
  }

  return {
    filters,
    query,
    setStatus: (status: ProspectStatus | null) => setQuery({ status: status ?? undefined }),
    setSource: (source: ProspectSource | null) => setQuery({ source: source ?? undefined }),
    setSearch: (search: string) => setQuery({ q: search || undefined }),
    setPage: (page: number) =>
      void router.replace({ query: { ...route.query, page: page > 1 ? page : undefined } }),
  }
}
