<script setup lang="ts">
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { useAuthStore } from '@/features/auth/store'
import { LATEST_SIZE, listNotifications, notificationKeys } from '../api'
import { useMarkRead } from '../composables/useMarkRead'
import { notificationsRouteName } from '../routes'
import NotificationList from './NotificationList.vue'

/** The latest few. Mounted when the popover opens, so it loads then. */
defineProps<{ unread: number }>()

const { t } = useI18n()
const auth = useAuthStore()
const filters = { page: 1, pageSize: LATEST_SIZE, unreadOnly: false }
const query = useQuery({
  queryKey: notificationKeys.list(filters),
  queryFn: ({ signal }) => listNotifications(filters, signal),
  refetchOnMount: 'always',
})
const { mark, markAll, markingAll } = useMarkRead()
</script>

<template>
  <div class="flex items-center justify-between gap-2 border-b px-3 py-2">
    <h2 class="font-semibold">{{ t('notifications.title') }}</h2>
    <Button
      v-if="unread > 0"
      variant="ghost"
      size="sm"
      :disabled="markingAll"
      data-testid="notifications-mark-all"
      @click="markAll"
    >
      {{ t('notifications.markAll') }}
    </Button>
  </div>
  <div class="max-h-[min(24rem,60svh)] overflow-y-auto">
    <NotificationList
      :items="query.data.value?.items.slice(0, LATEST_SIZE)"
      :error="query.error.value"
      compact
      @read="mark"
      @retry="query.refetch()"
    />
  </div>
  <div v-if="auth.profile" class="border-t p-1">
    <Button variant="ghost" size="sm" class="w-full" as-child>
      <RouterLink
        :to="{ name: notificationsRouteName(auth.profile) }"
        data-testid="notifications-view-all"
      >
        {{ t('notifications.viewAll') }}
      </RouterLink>
    </Button>
  </div>
</template>
