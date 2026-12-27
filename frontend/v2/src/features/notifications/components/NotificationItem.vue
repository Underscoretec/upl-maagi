<script setup lang="ts">
import { computed } from 'vue'
import { Check } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { useAuthStore } from '@/features/auth/store'
import { cn } from '@/lib/utils'
import { formatExactTime, formatTimeAgo } from '../display'
import { notificationIcon } from '../icons'
import { notificationLink } from '../links'
import type { Notification } from '../types'

/** One row. All API text is shown as text, never as HTML. */
const props = defineProps<{ notification: Notification; compact?: boolean }>()
const emit = defineEmits<{ read: [notification: Notification] }>()

const { t, locale } = useI18n()
const router = useRouter()
const auth = useAuthStore()

const link = computed(() => notificationLink(props.notification, auth, router))
const heading = computed(() => props.notification.title || props.notification.message)
const body = computed(() => (props.notification.title ? props.notification.message : ''))
const ago = computed(() => formatTimeAgo(props.notification.created_at, locale.value))
const icon = computed(() => notificationIcon(props.notification.context_type))
const headingClass = computed(() =>
  cn(
    'text-sm break-words',
    props.notification.is_read ? 'font-medium' : 'font-semibold',
    props.compact && 'line-clamp-2',
  ),
)
</script>

<template>
  <li
    class="relative flex items-start gap-3 transition-colors"
    :class="[
      compact ? 'px-3 py-3' : 'px-4 py-4 sm:px-5',
      !notification.is_read && 'bg-primary/5',
      link && 'hover:bg-muted/60',
    ]"
    data-testid="notification-item"
  >
    <span
      class="relative grid size-9 shrink-0 place-items-center rounded-full"
      :class="
        notification.is_read ? 'bg-muted text-muted-foreground' : 'bg-primary/10 text-primary'
      "
      aria-hidden="true"
    >
      <component :is="icon" class="size-4" />
      <span
        v-if="!notification.is_read"
        class="absolute top-0 right-0 size-2.5 rounded-full border-2 border-background bg-primary"
      />
    </span>

    <div class="grid min-w-0 flex-1 gap-1">
      <span v-if="!notification.is_read" class="sr-only">{{ t('notifications.unread') }}</span>
      <!-- The whole row opens it; opening counts as reading and does not wait. -->
      <RouterLink
        v-if="link"
        :to="link"
        :class="cn(headingClass, 'after:absolute after:inset-0')"
        @click="emit('read', notification)"
      >
        {{ heading }}
      </RouterLink>
      <p v-else :class="headingClass">{{ heading }}</p>
      <p
        v-if="body"
        class="max-w-prose text-sm break-words whitespace-pre-line text-muted-foreground"
        :class="compact && 'line-clamp-2'"
      >
        {{ body }}
      </p>
      <div
        v-if="ago || notification.priority === 'high' || notification.priority === 'urgent'"
        class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground"
      >
        <time
          v-if="ago"
          :datetime="notification.created_at"
          :title="formatExactTime(notification.created_at, locale)"
        >
          {{ ago }}
        </time>
        <Badge v-if="notification.priority === 'urgent'" variant="destructive">
          {{ t('notifications.priority.urgent') }}
        </Badge>
        <Badge v-else-if="notification.priority === 'high'" variant="warning">
          {{ t('notifications.priority.high') }}
        </Badge>
      </div>
    </div>

    <!-- The space stays when read, so text lines up down the list. -->
    <div class="size-11 shrink-0 sm:size-9">
      <Button
        v-if="!notification.is_read"
        variant="ghost"
        size="icon"
        class="relative z-10 size-11 rounded-full sm:size-9"
        :aria-label="t('notifications.markOne')"
        :title="t('notifications.markOne')"
        data-testid="notification-mark-read"
        @click="emit('read', notification)"
      >
        <Check />
      </Button>
    </div>
  </li>
</template>
