import { computed, watch } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'

import { listNotifications, NOTIFICATIONS_PAGE_SIZE, notificationKeys } from '../api'
import type { NotificationFilters } from '../types'

const first = (value: unknown) => (Array.isArray(value) ? value[0] : value)

/** Read the filters from the URL; anything invalid falls back to the default. */
export function filtersFromQuery(query: Record<string, unknown>): NotificationFilters {
  const page = Number(first(query.page))
  return {
    page: Number.isSafeInteger(page) && page > 0 ? page : 1,
    pageSize: NOTIFICATIONS_PAGE_SIZE,
    unreadOnly: first(query.filter) === 'unread',
  }
}

/** The page's list: filter and page number live in the URL. */
export function useNotificationList() {
  const route = useRoute()
  const router = useRouter()
  const filters = computed(() => filtersFromQuery(route.query))

  const query = useQuery({
    queryKey: computed(() => notificationKeys.list(filters.value)),
    queryFn: ({ signal }) => listNotifications(filters.value, signal),
    placeholderData: keepPreviousData,
  })

  function setQuery(changes: LocationQueryRaw) {
    void router.replace({ query: { ...route.query, ...changes } })
  }
  const setPage = (page: number) => setQuery({ page: page > 1 ? page : undefined })

  // Reading items in the unread list can leave the page past the end.
  watch(
    () => query.data.value,
    (data) => {
      if (!data || query.isPlaceholderData.value) return
      const { page } = filters.value
      if (data.items.length === 0 && page > 1) {
        setPage(Math.min(page - 1, Math.max(data.totalPages, 1)))
      }
    },
  )

  return {
    filters,
    query,
    setPage,
    setUnreadOnly: (unreadOnly: boolean) =>
      setQuery({ filter: unreadOnly ? 'unread' : undefined, page: undefined }),
  }
}
