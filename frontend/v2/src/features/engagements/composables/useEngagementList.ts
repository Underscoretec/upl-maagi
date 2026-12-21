import { computed } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'

import { engagementKeys, listEngagements } from '../api'
import {
  ENGAGEMENT_STATUSES,
  ENGAGEMENT_TYPES,
  type EngagementListFilters,
  type EngagementStatus,
  type EngagementType,
} from '../types'

const first = (value: unknown) => (Array.isArray(value) ? value[0] : value)
const oneOf = <T extends string>(values: readonly T[], value: unknown): value is T =>
  (values as readonly unknown[]).includes(value)

/**
 * "Ending soon" is a kind of active engagement: the API keeps only active ones
 * ending within 30 days. With any other status the list would always be empty,
 * so the two filters never go together.
 */
const goesWithExpiring = (status: EngagementStatus | null | undefined) =>
  !status || status === 'active'

/** Read the filters from the URL; anything invalid falls back to the default. */
export function filtersFromQuery(query: Record<string, unknown>): EngagementListFilters {
  const page = Number(first(query.page))
  const type = first(query.type)
  const rawStatus = first(query.status)
  const status = oneOf(ENGAGEMENT_STATUSES, rawStatus) ? rawStatus : undefined
  const search = first(query.search)
  return {
    page: Number.isInteger(page) && page > 0 ? page : 1,
    ...(oneOf(ENGAGEMENT_TYPES, type) ? { type } : {}),
    ...(status ? { status } : {}),
    ...(first(query.expiring) === '1' && goesWithExpiring(status) ? { expiring: true } : {}),
    ...(typeof search === 'string' && search.trim() ? { search: search.trim() } : {}),
  }
}

/**
 * The engagements list: filters live in the URL query (shareable, survive
 * reload, back button), the page of engagements comes from TanStack Query.
 * Any new filter starts again from page 1.
 */
export function useEngagementList() {
  const route = useRoute()
  const router = useRouter()

  const filters = computed(() => filtersFromQuery(route.query))

  const query = useQuery({
    queryKey: computed(() => engagementKeys.list(filters.value)),
    queryFn: ({ signal }) => listEngagements(filters.value, signal),
    placeholderData: keepPreviousData,
  })

  function setQuery(changes: LocationQueryRaw) {
    void router.replace({ query: { ...route.query, ...changes, page: undefined } })
  }

  return {
    filters,
    query,
    setType: (type: EngagementType | null) => setQuery({ type: type ?? undefined }),
    // The latest choice wins: a status other than active turns "ending soon"
    // off, and "ending soon" clears such a status.
    setStatus: (status: EngagementStatus | null) =>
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
    setPage: (page: number) =>
      void router.replace({ query: { ...route.query, page: page > 1 ? page : undefined } }),
  }
}
