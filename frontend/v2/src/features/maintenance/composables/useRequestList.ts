import { computed, watch } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter } from 'vue-router'

import {
  countRequestsByTab,
  listRequests,
  REQUEST_PAGE_SIZES,
  REQUESTS_PAGE_SIZE,
  requestKeys,
} from '../requests/api'
import {
  REQUEST_GROUPS,
  REQUEST_PRIORITIES,
  REQUEST_SORTS,
  REQUEST_STATUSES,
  REQUEST_TABS,
  type RequestFilters,
  type RequestGroup,
} from '../requests/types'
import { CATEGORIES } from '../display'
import { REFRESH_EVERY, SAFETY_REFRESH_EVERY, useMaintenanceLive } from './useMaintenanceLive'

export type RequestFilterName =
  'q' | 'status' | 'priority' | 'category' | 'emergency' | 'overdue' | 'unassigned'

const first = (value: unknown) => String((Array.isArray(value) ? value[0] : value) ?? '')

function oneOf(value: string, allowed: readonly string[]) {
  return allowed.includes(value) ? value : undefined
}

/**
 * The requests list: tab, search, filters, order, grouping and page live in the URL (unknown
 * values are ignored) and the server applies them.
 */
export function useRequestList() {
  const route = useRoute()
  const router = useRouter()

  const filters = computed<RequestFilters>(() => {
    const q = route.query
    const page = Math.floor(Number(first(q.page)))
    const size = Number(first(q.size))
    // Always in the same order, so the same choice is the same tab and the same query.
    const asked = first(q.status).split(',')
    const statuses = REQUEST_STATUSES.filter((status) => asked.includes(status))
    return {
      page: Number.isSafeInteger(page) && page > 1 ? page : 1,
      pageSize: REQUEST_PAGE_SIZES.find((n) => n === size) ?? REQUESTS_PAGE_SIZE,
      status: statuses.join(',') || undefined,
      priority: oneOf(first(q.priority), REQUEST_PRIORITIES),
      category: oneOf(first(q.category), CATEGORIES),
      search: first(q.q).trim().slice(0, 100) || undefined,
      emergency: first(q.emergency) === 'true' || undefined,
      overdue: first(q.overdue) === 'true' || undefined,
      unassigned: first(q.unassigned) === 'true' || undefined,
      sortBy: REQUEST_SORTS.find((field) => field === first(q.sort)),
      ascending: first(q.order) === 'asc' || undefined,
    }
  })
  const narrowed = computed(() => {
    const { search, status, priority, category, emergency, overdue, unassigned } = filters.value
    return !!(search || status || priority || category || emergency || overdue || unassigned)
  })
  /** The tab that matches the status filter, if one does. */
  const tab = computed(() => REQUEST_TABS.find((t) => t.status === filters.value.status)?.id)

  /** Grouping only rearranges the rows on screen: it is not sent to the server. */
  const groupBy = computed<RequestGroup>(
    () => REQUEST_GROUPS.find((group) => group === first(route.query.group)) ?? 'none',
  )

  function replaceQuery(
    patch: Partial<
      Record<RequestFilterName | 'page' | 'size' | 'sort' | 'order' | 'group', string | undefined>
    >,
  ) {
    void router.replace({ query: { ...route.query, ...patch } })
  }
  /** A new filter starts again from page 1. */
  function setFilter(name: RequestFilterName, value: string | null) {
    replaceQuery({ [name]: value || undefined, page: undefined })
  }
  function setPage(page: number) {
    replaceQuery({ page: page > 1 ? String(page) : undefined })
  }
  function setPageSize(size: number) {
    replaceQuery({ size: size === REQUESTS_PAGE_SIZE ? undefined : String(size), page: undefined })
  }
  const setSort = (sort: string | null) =>
    replaceQuery({ sort: sort ?? undefined, page: undefined })
  const setAscending = (ascending: boolean) =>
    replaceQuery({ order: ascending ? 'asc' : undefined, page: undefined })
  const setGroup = (group: string | null) => replaceQuery({ group: group ?? undefined })
  const clearFilters = () =>
    replaceQuery({
      q: undefined,
      status: undefined,
      priority: undefined,
      category: undefined,
      emergency: undefined,
      overdue: undefined,
      unassigned: undefined,
      page: undefined,
    })

  // New requests arrive from renters: ask again when an event says so, every
  // minute without events, and on return. Not after a failure, which keeps its
  // message until someone presses Retry.
  const { connected } = useMaintenanceLive()
  const live = {
    refetchInterval: computed(() => {
      const every = connected.value ? SAFETY_REFRESH_EVERY : REFRESH_EVERY
      return (query: { state: { error: unknown } }) => (query.state.error ? false : every)
    }),
    refetchOnWindowFocus: (query: { state: { error: unknown } }) =>
      query.state.error ? false : ('always' as const),
  }
  const list = useQuery({
    queryKey: computed(() => requestKeys.list(filters.value)),
    queryFn: ({ signal }) => listRequests(filters.value, signal),
    // The old rows stay, dimmed, while the next ones load.
    placeholderData: keepPreviousData,
    ...live,
  })
  const counts = useQuery({
    queryKey: requestKeys.counts(),
    queryFn: ({ signal }) => countRequestsByTab(signal),
    ...live,
  })

  // A page past the end (an old link): go to the last one.
  watch(
    () => list.data.value,
    (data) => {
      if (!list.isPlaceholderData.value && data && data.total > 0) {
        if (filters.value.page > data.totalPages) setPage(data.totalPages)
      }
    },
  )

  return {
    filters,
    groupBy,
    narrowed,
    tab,
    list,
    counts,
    setFilter,
    setSort,
    setAscending,
    setGroup,
    setPage,
    setPageSize,
    clearFilters,
  }
}
