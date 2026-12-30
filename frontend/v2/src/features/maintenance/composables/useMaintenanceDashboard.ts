import {
  computed,
  reactive,
  ref,
  shallowRef,
  toValue,
  watch,
  watchEffect,
  type MaybeRefOrGetter,
} from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter } from 'vue-router'

import { isApiError } from '@/lib/api'
import { getDashboard, getKpis, maintenanceKeys, RECENT_MOST, RECENT_SHOWN } from '../api'
import { CATEGORIES } from '../display'
import { countRequestsByTab, listRequests, requestKeys } from '../requests/api'

export const REFRESH_EVERY = 60_000

/** A refusal stays a refusal: only the person asks again (Refresh). */
const refused = (query: { state: { error: unknown } }) =>
  isApiError(query.state.error) && query.state.error.status === 403

/**
 * One part of the page: it loads and fails on its own, and refreshes every
 * minute while the tab is in view and when the person comes back to it.
 */
function usePart<T>(
  queryKey: MaybeRefOrGetter<readonly unknown[]>,
  queryFn: (signal: AbortSignal) => Promise<T>,
) {
  const query = useQuery({
    queryKey: computed(() => toValue(queryKey)),
    // While another choice loads, the rows on screen stay.
    placeholderData: keepPreviousData,
    queryFn: ({ signal }) => queryFn(signal),
    refetchInterval: (current) => (refused(current) ? false : REFRESH_EVERY),
    refetchOnWindowFocus: (current) => (refused(current) ? false : 'always'),
  })

  // Asking again for a part that never loaded clears the query's error. Keep it
  // until something loads, so the message does not blink every minute.
  const failure = shallowRef<unknown>(null)
  watchEffect(() => {
    if (query.isError.value) failure.value = query.error.value
    else if (query.isSuccess.value) failure.value = null
  })

  // Another choice starts clean.
  watch(
    () => JSON.stringify(toValue(queryKey)),
    () => (failure.value = null),
  )

  return reactive({
    data: query.data,
    error: failure,
    isError: computed(() => failure.value !== null),
    isPending: computed(() => query.isPending.value && failure.value === null),
    isFetching: query.isFetching,
    isPlaceholder: query.isPlaceholderData,
    refetch: () => query.refetch(),
  })
}

/** The page's data. */
export function useMaintenanceDashboard() {
  const kpis = usePart(maintenanceKeys.kpis(), getKpis)
  const dashboard = usePart(maintenanceKeys.dashboard(), getDashboard)

  /** The category tab lives in the URL; an unknown one is ignored. */
  const route = useRoute()
  const router = useRouter()
  const category = computed(() => CATEGORIES.find((value) => value === route.query.activity))
  const limit = ref(RECENT_SHOWN)
  function showCategory(value?: string) {
    limit.value = RECENT_SHOWN
    void router.replace({ query: { ...route.query, activity: value } })
  }
  const more = () => (limit.value = Math.min(limit.value + RECENT_SHOWN, RECENT_MOST))

  // The newest requests, as the request list reads them: they carry a category.
  const filters = computed(() => ({ page: 1, pageSize: limit.value, category: category.value }))
  const recent = usePart(
    () => requestKeys.list(filters.value),
    (signal) => listRequests(filters.value, signal),
  )

  // The same figures, under the same key, as the request list's tabs.
  const statuses = usePart(requestKeys.counts(), countRequestsByTab)

  const parts = [kpis, dashboard, recent, statuses]
  const refreshing = computed(() => parts.some((part) => part.isFetching))
  const refresh = () => Promise.all(parts.map((part) => part.refetch()))

  return { kpis, dashboard, recent, statuses, category, showCategory, more, refreshing, refresh }
}
