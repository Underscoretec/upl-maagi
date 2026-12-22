import { computed } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'

import { listOwners, ownerKeys } from '../api'
import {
  OWNER_STATUSES,
  OWNER_TYPES,
  type OwnerListFilters,
  type OwnerStatus,
  type OwnerType,
} from '../types'

const first = (value: unknown) => (Array.isArray(value) ? value[0] : value)

/** The longest search sent to the API (the box allows as much). */
export const SEARCH_MAX = 100

/** Read the filters from the URL; anything invalid falls back to the default. */
export function filtersFromQuery(query: Record<string, unknown>): OwnerListFilters {
  const page = Number(first(query.page))
  const status = first(query.status)
  const ownerType = first(query.type)
  const search = first(query.search)
  return {
    page: Number.isInteger(page) && page > 0 ? page : 1,
    ...((OWNER_STATUSES as readonly unknown[]).includes(status)
      ? { status: status as OwnerStatus }
      : {}),
    ...((OWNER_TYPES as readonly unknown[]).includes(ownerType)
      ? { ownerType: ownerType as OwnerType }
      : {}),
    ...(typeof search === 'string' && search.trim()
      ? { search: search.trim().slice(0, SEARCH_MAX) }
      : {}),
  }
}

/**
 * The owners list: filters live in the URL query (shareable, survive reload,
 * back button), and the page of owners comes from TanStack Query.
 */
export function useOwnerList() {
  const route = useRoute()
  const router = useRouter()

  const filters = computed(() => filtersFromQuery(route.query))

  const query = useQuery({
    queryKey: computed(() => ownerKeys.list(filters.value)),
    queryFn: ({ signal }) => listOwners(filters.value, signal),
    // Keep showing the current page while the next one loads.
    placeholderData: keepPreviousData,
  })

  function setQuery(changes: LocationQueryRaw) {
    void router.replace({ query: { ...route.query, ...changes } })
  }

  return {
    filters,
    query,
    /** null shows every status. A new filter starts again from page 1. */
    setStatus: (status: OwnerStatus | null) =>
      setQuery({ status: status ?? undefined, page: undefined }),
    /** null shows every type. A new filter starts again from page 1. */
    setOwnerType: (ownerType: OwnerType | null) =>
      setQuery({ type: ownerType ?? undefined, page: undefined }),
    /** '' shows every owner. A new search starts again from page 1. */
    setSearch: (search: string) =>
      setQuery({ search: search.trim().slice(0, SEARCH_MAX) || undefined, page: undefined }),
    setPage: (page: number) => setQuery({ page: page > 1 ? page : undefined }),
  }
}
