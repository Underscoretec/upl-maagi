import { computed, watch } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter } from 'vue-router'

import { getMoveSummary, listMoves, moveKeys, MOVES_PAGE_SIZE, MOVES_PAGE_SIZES } from '../api'
import { MOVE_DIRECTIONS, MOVE_STATUSES, type MoveFilters } from '../types'

const REFRESH_EVERY = 60_000

const first = (value: unknown) => String((Array.isArray(value) ? value[0] : value) ?? '')

/** Direction, status and page live in the URL; unknown values are ignored. */
export function useMoveList() {
  const route = useRoute()
  const router = useRouter()

  const filters = computed<MoveFilters>(() => {
    const q = route.query
    const page = Math.floor(Number(first(q.page)))
    const size = Number(first(q.size))
    return {
      direction: MOVE_DIRECTIONS.find((value) => value === first(q.direction)),
      status: MOVE_STATUSES.find((value) => value === first(q.status)),
      page: Number.isSafeInteger(page) && page > 1 ? page : 1,
      pageSize: MOVES_PAGE_SIZES.find((value) => value === size) ?? MOVES_PAGE_SIZE,
    }
  })
  const narrowed = computed(() => !!(filters.value.direction || filters.value.status))

  function replaceQuery(patch: Record<string, string | undefined>) {
    void router.replace({ query: { ...route.query, ...patch } })
  }
  /** A new filter starts again from page 1. */
  const show = (next: { direction?: string | null; status?: string | null }) =>
    replaceQuery({
      ...('direction' in next && { direction: next.direction ?? undefined }),
      ...('status' in next && { status: next.status ?? undefined }),
      page: undefined,
    })
  const setPage = (page: number) => replaceQuery({ page: page > 1 ? String(page) : undefined })
  const setPageSize = (size: number) =>
    replaceQuery({ size: size === MOVES_PAGE_SIZE ? undefined : String(size), page: undefined })
  const clearFilters = () => show({ direction: null, status: null })

  // Ask again every minute and on return, but not after a failure.
  const live = {
    refetchInterval: (query: { state: { error: unknown } }) =>
      query.state.error ? false : REFRESH_EVERY,
    refetchOnWindowFocus: (query: { state: { error: unknown } }) =>
      query.state.error ? false : ('always' as const),
  }
  const list = useQuery({
    queryKey: computed(() => moveKeys.list(filters.value)),
    queryFn: ({ signal }) => listMoves(filters.value, signal),
    placeholderData: keepPreviousData,
    ...live,
  })
  const summary = useQuery({
    queryKey: moveKeys.summary(),
    queryFn: ({ signal }) => getMoveSummary(signal),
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

  return { filters, narrowed, list, summary, show, setPage, setPageSize, clearFilters }
}
