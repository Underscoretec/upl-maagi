<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { Bell } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useThrottleFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'

import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { formatNumber } from '@/lib/format'
import { notificationKeys } from '../api'
import { useNotificationStream } from '../composables/useNotificationStream'
import {
  UNREAD_POLL_MS,
  UNREAD_SAFETY_POLL_MS,
  useUnreadCount,
} from '../composables/useUnreadCount'
import NotificationPopoverList from './NotificationPopoverList.vue'

/** The topbar bell: unread count and the latest notifications. One per layout. */
const { t, locale } = useI18n()
const route = useRoute()
const client = useQueryClient()

// A burst of events asks once now and once at the end of the second.
const refresh = useThrottleFn(
  () => {
    void client.invalidateQueries({ queryKey: notificationKeys.lists() })
    void client.invalidateQueries({ queryKey: notificationKeys.unreadCount() })
  },
  1000,
  true,
)
const { connected } = useNotificationStream(refresh)
const { unread, forbidden } = useUnreadCount(() =>
  connected.value ? UNREAD_SAFETY_POLL_MS : UNREAD_POLL_MS,
)

const open = shallowRef(false)
// Following a link in the list leaves the popover behind.
watch(
  () => route.fullPath,
  () => (open.value = false),
)

const label = computed(() =>
  unread.value > 0 ? t('notifications.bell.unread', unread.value) : t('notifications.bell.label'),
)
const badge = computed(() => (unread.value > 9 ? '9+' : formatNumber(unread.value, locale.value)))
</script>

<template>
  <template v-if="!forbidden">
    <Popover v-model:open="open">
      <PopoverTrigger as-child>
        <Button
          variant="ghost"
          size="icon"
          class="relative rounded-full"
          :aria-label="label"
          data-testid="notification-bell"
        >
          <Bell />
          <span
            v-if="unread > 0"
            class="absolute -top-0.5 -right-0.5 grid h-4 min-w-4 place-items-center rounded-full bg-primary px-1 text-[0.625rem] leading-none font-semibold text-primary-foreground"
            aria-hidden="true"
            data-testid="notification-badge"
          >
            {{ badge }}
          </span>
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" class="w-88 gap-0 p-0">
        <NotificationPopoverList :unread="unread" />
      </PopoverContent>
    </Popover>
    <!-- Says the new count without moving focus. -->
    <span role="status" aria-atomic="true" class="sr-only">
      {{ unread > 0 ? t('notifications.bell.announce', unread) : '' }}
    </span>
  </template>
</template>
