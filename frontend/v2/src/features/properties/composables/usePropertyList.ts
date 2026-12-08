import { computed } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'

import { listProperties, propertyKeys } from '../api'
import { FILTER_STATUSES, type FilterStatus, type PropertyListFilters } from '../types'

const first = (value: unknown) => (Array.isArray(value) ? value[0] : value)
const text = (value: unknown) =>
  typeof value === 'string' && value.trim() ? value.trim() : undefined

/**
 * Read the filters from the URL; anything invalid falls back to the default.
 * Owner and status never apply together: the backend ignores status when it
 * filters by owner (api.ts), so the owner wins rather than show wrong rows.
 */
export function filtersFromQuery(query: Record<string, unknown>): PropertyListFilters {
  const page = Number(first(query.page))
  const status = first(query.status)
  const ownerId = text(first(query.owner))
  const search = text(first(query.search))
  return {
    page: Number.isInteger(page) && page > 0 ? page : 1,
    ...(ownerId ? { ownerId } : {}),
    ...(!ownerId && (FILTER_STATUSES as readonly unknown[]).includes(status)
      ? { status: status as FilterStatus }
      : {}),
    ...(search ? { search } : {}),
  }
}

/**
 * The properties list: filters live in the URL query (shareable, survive
 * reload, back button), the page of properties comes from TanStack Query.
 */
export function usePropertyList() {
  const route = useRoute()
  const router = useRouter()

  const filters = computed(() => filtersFromQuery(route.query))

  const query = useQuery({
    queryKey: computed(() => propertyKeys.list(filters.value)),
    queryFn: ({ signal }) => listProperties(filters.value, signal),
    // Keep showing the current page while the next one loads.
    placeholderData: keepPreviousData,
  })

  function setQuery(changes: LocationQueryRaw) {
    void router.replace({ query: { ...route.query, ...changes } })
  }

  return {
    filters,
    query,
    /** null shows every status. A new filter starts again from page 1; status replaces owner. */
    setStatus: (status: FilterStatus | null) =>
      setQuery({ status: status ?? undefined, owner: undefined, page: undefined }),
    /** null shows every owner; an owner replaces the status filter. */
    setOwner: (ownerId: string | null) =>
      setQuery({ owner: ownerId ?? undefined, status: undefined, page: undefined }),
    setPage: (page: number) => setQuery({ page: page > 1 ? page : undefined }),
  }
}
