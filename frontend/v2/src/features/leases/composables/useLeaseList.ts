import { computed } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'

import { leaseKeys, listLeases } from '../api'
import {
  FILTERABLE_LEASE_STATUSES,
  LEASE_SORT_FIELDS,
  type FilterableLeaseStatus,
  type LeaseListFilters,
  type LeaseSort,
  type LeaseSortField,
} from '../types'

const first = (value: unknown) => (Array.isArray(value) ? value[0] : value)
const oneOf = <T extends string>(values: readonly T[], value: unknown): value is T =>
  (values as readonly unknown[]).includes(value)

/**
 * "Ending soon" is a kind of active lease: the API keeps only active leases
 * ending within the window. With any other status the list would always be
 * empty, so the two filters never go together.
 */
const goesWithExpiring = (status: FilterableLeaseStatus | null | undefined) =>
  !status || status === 'active'

/** "end_date:asc" → { field, direction }; anything else → undefined. */
export function parseSort(value: unknown): LeaseSort | undefined {
  if (typeof value !== 'string') return undefined
  const [field, direction] = value.split(':')
  if (!oneOf(LEASE_SORT_FIELDS, field)) return undefined
  if (direction !== 'asc' && direction !== 'desc') return undefined
  return { field, direction }
}

const sortParam = (sort: LeaseSort | undefined) =>
  sort ? `${sort.field}:${sort.direction}` : undefined

/** Read the filters from the URL; anything invalid falls back to the default. */
export function filtersFromQuery(query: Record<string, unknown>): LeaseListFilters {
  const page = Number(first(query.page))
  const rawStatus = first(query.status)
  const status = oneOf(FILTERABLE_LEASE_STATUSES, rawStatus) ? rawStatus : undefined
  const search = first(query.search)
  const sort = parseSort(first(query.sort))
  return {
    page: Number.isInteger(page) && page > 0 ? page : 1,
    ...(status ? { status } : {}),
    ...(first(query.expiring) === '1' && goesWithExpiring(status) ? { expiring: true } : {}),
    ...(typeof search === 'string' && search.trim() ? { search: search.trim() } : {}),
    ...(sort ? { sort } : {}),
  }
}

/**
 * Clicking a column header: first ascending, then descending, then back to
 * the default order (newest first).
 */
export function nextSort(current: LeaseSort | undefined, field: LeaseSortField) {
  if (current?.field !== field) return { field, direction: 'asc' } satisfies LeaseSort
  if (current.direction === 'asc') return { field, direction: 'desc' } satisfies LeaseSort
  return undefined
}

/**
 * The leases list: filters and sort live in the URL query (shareable, survive
 * reload, back button), the page comes from TanStack Query. Any change of
 * filter or sort starts again from page 1.
 */
export function useLeaseList() {
  const route = useRoute()
  const router = useRouter()

  const filters = computed(() => filtersFromQuery(route.query))

  const query = useQuery({
    queryKey: computed(() => leaseKeys.list(filters.value)),
    queryFn: ({ signal }) => listLeases(filters.value, signal),
    placeholderData: keepPreviousData,
  })

  function setQuery(changes: LocationQueryRaw) {
    void router.replace({ query: { ...route.query, ...changes, page: undefined } })
  }

  return {
    filters,
    query,
    // The latest choice wins: a status other than active turns "ending soon"
    // off, and "ending soon" clears such a status.
    setStatus: (status: FilterableLeaseStatus | null) =>
      setQuery({
        status: status ?? undefined,
        ...(goesWithExpiring(status) ? {} : { expiring: undefined }),
      }),
    setExpiring: (expiring: boolean) =>
      setQuery({
        expiring: expiring ? '1' : undefined,
        ...(expiring && !goesWithExpiring(filters.value.status) ? { status: undefined } : {}),
      }),
    setSearch: (search: string) => setQuery({ search: search.trim() || undefined }),
    sortBy: (field: LeaseSortField) =>
      setQuery({ sort: sortParam(nextSort(filters.value.sort, field)) }),
    setPage: (page: number) =>
      void router.replace({ query: { ...route.query, page: page > 1 ? page : undefined } }),
  }
}
