<script setup lang="ts">
import { computed } from 'vue'
import { BellRing, CheckCheck, CircleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { notificationErrorKey } from '../errors'
import type { Notification } from '../types'
import NotificationItem from './NotificationItem.vue'

/** Loading, error, empty and the rows: the popover (compact) and the page share it. */
const props = defineProps<{
  items: Notification[] | undefined
  error: unknown
  unreadOnly?: boolean
  compact?: boolean
}>()
const emit = defineEmits<{ read: [notification: Notification]; retry: []; showAll: [] }>()

const { t } = useI18n()
const padding = computed(() => (props.compact ? 'py-8' : 'py-16'))
</script>

<template>
  <ul v-if="items?.length" class="divide-y">
    <NotificationItem
      v-for="notification in items"
      :key="notification.id"
      :notification="notification"
      :compact="compact"
      @read="emit('read', $event)"
    />
  </ul>
  <Empty v-else-if="items" :class="padding" data-testid="notifications-empty">
    <EmptyHeader>
      <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
        <component :is="unreadOnly ? CheckCheck : BellRing" class="size-6" aria-hidden="true" />
      </EmptyMedia>
      <EmptyTitle class="text-base">
        {{ t(unreadOnly ? 'notifications.empty.unreadTitle' : 'notifications.empty.title') }}
      </EmptyTitle>
      <EmptyDescription>
        {{
          t(
            unreadOnly
              ? 'notifications.empty.unreadDescription'
              : 'notifications.empty.description',
          )
        }}
      </EmptyDescription>
    </EmptyHeader>
    <EmptyContent v-if="unreadOnly">
      <Button variant="outline" shape="pill" @click="emit('showAll')">
        {{ t('notifications.viewAll') }}
      </Button>
    </EmptyContent>
  </Empty>
  <Empty v-else-if="error" :class="padding" role="alert">
    <EmptyHeader>
      <EmptyMedia class="size-12 rounded-full bg-destructive/10 text-destructive">
        <CircleAlert class="size-6" aria-hidden="true" />
      </EmptyMedia>
      <EmptyDescription class="text-foreground">
        {{ t(notificationErrorKey(error)) }}
      </EmptyDescription>
    </EmptyHeader>
    <EmptyContent>
      <Button
        variant="outline"
        shape="pill"
        data-testid="notifications-retry"
        @click="emit('retry')"
      >
        {{ t('common.retry') }}
      </Button>
    </EmptyContent>
  </Empty>
  <div v-else class="divide-y" aria-busy="true">
    <span class="sr-only">{{ t('notifications.loading') }}</span>
    <div v-for="n in 3" :key="n" class="flex items-start gap-3 px-4 py-4">
      <Skeleton class="size-9 shrink-0 rounded-full" />
      <div class="grid flex-1 gap-2">
        <Skeleton class="h-4 w-2/5" />
        <Skeleton class="h-3 w-3/4" />
      </div>
    </div>
  </div>
</template>
