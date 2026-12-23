import { computed } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'

import { listRenters, renterKeys, RENTERS_PAGE_SIZE } from '../api'
import { useRenterCategories } from './useCountryForms'
import {
  RENTER_PAGE_SIZES,
  RENTER_STATUSES,
  isTypeCode,
  RENTER_TYPES,
  type RenterListFilters,
  type RenterPageSize,
  type RenterStatus,
} from '../types'

const first = (value: unknown) => (Array.isArray(value) ? value[0] : value)
const SEARCH_MAX = 100

/** Read the filters from the URL; anything invalid falls back to the default. */
export function filtersFromQuery(
  query: Record<string, unknown>,
  categories: readonly string[] = RENTER_TYPES,
): RenterListFilters {
  const page = Number(first(query.page))
  const size = Number(first(query.size))
  const status = first(query.status)
  const type = first(query.type)
  const search = first(query.search)
  return {
    page: Number.isSafeInteger(page) && page > 0 ? page : 1,
    pageSize: (RENTER_PAGE_SIZES as readonly number[]).includes(size)
      ? (size as RenterPageSize)
      : RENTERS_PAGE_SIZE,
    ...((RENTER_STATUSES as readonly unknown[]).includes(status)
      ? { status: status as RenterStatus }
      : {}),
    ...(isTypeCode(type) && categories.includes(type) ? { type } : {}),
    ...(typeof search === 'string' && search.trim()
      ? { search: search.trim().slice(0, SEARCH_MAX) }
      : {}),
  }
}

/** The renters list: filters live in the URL, the page comes from TanStack Query. */
export function useRenterList() {
  const route = useRoute()
  const router = useRouter()
  const categories = useRenterCategories()
  const filters = computed(() => filtersFromQuery(route.query, categories.value))

  const query = useQuery({
    queryKey: computed(() => renterKeys.list(filters.value)),
    queryFn: ({ signal }) => listRenters(filters.value, signal),
    placeholderData: keepPreviousData,
  })

  /** A new filter starts again from page 1. */
  function setQuery(changes: LocationQueryRaw) {
    void router.replace({ query: { ...route.query, page: undefined, ...changes } })
  }

  return {
    filters,
    query,
    setSearch: (search: string) =>
      setQuery({ search: search.trim().slice(0, SEARCH_MAX) || undefined }),
    setStatus: (status: string | null) => setQuery({ status: status ?? undefined }),
    setType: (type: string | null) => setQuery({ type: type ?? undefined }),
    setPageSize: (size: number) =>
      setQuery({ size: size === RENTERS_PAGE_SIZE ? undefined : size }),
    setPage: (page: number) => setQuery({ page: page > 1 ? page : undefined }),
    clear: () => void router.replace({ query: {} }),
  }
}
