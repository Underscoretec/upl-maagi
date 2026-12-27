import { computed } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { useToast } from '@/composables/useToast'
import { isApiError, type Paginated } from '@/lib/api'
import { markAllRead, markRead, notificationKeys } from '../api'
import { notificationErrorKey } from '../errors'
import type { Notification } from '../types'

const ONE = ['notifications', 'mark-read']

/** Mark one (shown at once, undone if refused) or all (shown once the server agrees). */
export function useMarkRead() {
  const client = useQueryClient()
  const toast = useToast()
  const { t } = useI18n()
  const refresh = () => client.invalidateQueries({ queryKey: notificationKeys.all })

  const one = useMutation({
    mutationKey: ONE,
    mutationFn: (notification: Notification) => markRead(notification.id),
    onMutate: async ({ id }) => {
      // An answer already on its way would undo what is about to be shown.
      await client.cancelQueries({ queryKey: notificationKeys.lists() })
      await client.cancelQueries({ queryKey: notificationKeys.unreadCount() })
      const lists = client.getQueriesData<Paginated<Notification>>({
        queryKey: notificationKeys.lists(),
      })
      const unread = client.getQueryData<number>(notificationKeys.unreadCount())

      client.setQueriesData<Paginated<Notification>>(
        { queryKey: notificationKeys.lists() },
        (page) =>
          page && {
            ...page,
            items: page.items.map((n) => (n.id === id ? { ...n, is_read: true } : n)),
          },
      )
      if (unread !== undefined) {
        client.setQueryData(notificationKeys.unreadCount(), Math.max(0, unread - 1))
      }
      return { lists, unread }
    },
    onError: (error, _notification, before) => {
      before?.lists.forEach(([key, page]) => client.setQueryData(key, page))
      if (before?.unread !== undefined) {
        client.setQueryData(notificationKeys.unreadCount(), before.unread)
      }
      const gone = isApiError(error) && error.status === 404
      toast.error(t(gone ? 'notifications.errors.gone' : notificationErrorKey(error, 'save')))
    },
    onSettled: refresh,
  })

  const all = useMutation({
    mutationFn: markAllRead,
    onError: (error) => toast.error(t(notificationErrorKey(error, 'save'))),
    onSettled: refresh,
  })

  return {
    /** Does nothing for a read item or one already being marked. */
    mark(notification: Notification) {
      const pending = client.isMutating({
        mutationKey: ONE,
        predicate: (m) => (m.state.variables as Notification | undefined)?.id === notification.id,
      })
      if (!notification.is_read && !pending) one.mutate(notification)
    },
    markAll() {
      if (!all.isPending.value) all.mutate()
    },
    markingAll: computed(() => all.isPending.value),
  }
}
