import { computed, watch } from 'vue'
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useRoute, useRouter } from 'vue-router'

import { countSchedules, listSchedules, scheduleKeys, SEARCH_MAX_LENGTH } from '../api'
import { SCHEDULE_STATUSES, type ScheduleListFilters, type ScheduleStatusFilter } from '../types'

const first = (value: unknown) => (Array.isArray(value) ? value[0] : value)

export function filtersFromQuery(query: Record<string, unknown>): ScheduleListFilters {
  const page = Number(first(query.page))
  const status = first(query.status) as ScheduleStatusFilter
  const q = first(query.q)
  const search = typeof q === 'string' ? q.trim().slice(0, SEARCH_MAX_LENGTH) : ''
  return {
    page: Number.isInteger(page) && page > 0 ? page : 1,
    ...(SCHEDULE_STATUSES.includes(status) ? { status } : {}),
    ...(search ? { search } : {}),
  }
}

/** The list: search, status and page live in the URL, all applied by the server. */
export function useScheduleList() {
  const route = useRoute()
  const router = useRouter()
  const filters = computed(() => filtersFromQuery(route.query))

  const queryClient = useQueryClient()
  const query = useQuery({
    queryKey: computed(() => scheduleKeys.list(filters.value)),
    queryFn: async ({ signal }) => {
      const requested = filters.value
      const page = await listSchedules(requested, signal)
      // The list already carries the count of its own filter; a search narrows it.
      if (!requested.search) {
        queryClient.setQueryData(scheduleKeys.count(requested.status ?? ''), page.total)
      }
      return page
    },
    placeholderData: keepPreviousData,
  })

  const count = (status: string) =>
    useQuery({
      queryKey: scheduleKeys.count(status),
      queryFn: ({ signal }) => countSchedules(status, signal),
      enabled: computed(() => !!filters.value.search || status !== (filters.value.status ?? '')),
    })
  const counts = { total: count(''), active: count('active'), paused: count('paused') }

  const setPage = (page: number) =>
    void router.replace({ query: { ...route.query, page: page > 1 ? page : undefined } })

  // Past the end (after a delete, or an old link): go to the last page.
  watch(query.data, (data) => {
    if (data && !query.isPlaceholderData.value && data.page > 1 && data.page > data.totalPages) {
      setPage(Math.max(data.totalPages, 1))
    }
  })

  return {
    filters,
    query,
    counts,
    setPage,
    setSearch: (search: string) =>
      void router.replace({
        query: { ...route.query, q: search || undefined, page: undefined },
      }),
    setStatus: (status: ScheduleStatusFilter | null) =>
      void router.replace({
        query: { ...route.query, status: status ?? undefined, page: undefined },
      }),
  }
}
