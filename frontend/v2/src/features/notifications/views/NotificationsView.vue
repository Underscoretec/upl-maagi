<script setup lang="ts">
import { shallowRef } from 'vue'
import { CheckCheck, Settings2 } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ListPagination from '@/components/ListPagination.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import NotificationList from '../components/NotificationList.vue'
import PreferencesDialog from '../components/PreferencesDialog.vue'
import { useMarkRead } from '../composables/useMarkRead'
import { useNotificationList } from '../composables/useNotificationList'
import { useUnreadCount } from '../composables/useUnreadCount'

/** Every workspace's notifications page. */
defineProps<{ padded?: boolean }>()

const { t } = useI18n()
const { filters, query, setPage, setUnreadOnly } = useNotificationList()
const { unread } = useUnreadCount()
const { mark, markAll, markingAll } = useMarkRead()

const preferencesOpen = shallowRef(false)

const FILTERS = ['all', 'unread'] as const
</script>

<template>
  <!-- Full width like the other list pages; the header-only workspaces centre it. -->
  <div
    class="grid grid-cols-1 gap-5"
    :class="padded ? 'mx-auto w-full max-w-3xl p-4 sm:p-6' : 'py-2'"
  >
    <header class="flex flex-wrap items-center justify-between gap-3">
      <div class="grid gap-1">
        <h1 class="text-2xl font-semibold tracking-tight">{{ t('notifications.title') }}</h1>
        <p class="text-sm text-muted-foreground" data-testid="notifications-subtitle">
          {{ unread > 0 ? t('notifications.bell.announce', unread) : t('notifications.subtitle') }}
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <Button
          v-if="unread > 0"
          variant="outline"
          shape="pill"
          :disabled="markingAll"
          data-testid="notifications-page-mark-all"
          @click="markAll"
        >
          <CheckCheck />
          {{ t('notifications.markAll') }}
        </Button>
        <Button
          variant="outline"
          shape="pill"
          data-testid="notifications-preferences"
          @click="preferencesOpen = true"
        >
          <Settings2 />
          {{ t('notifications.preferences.open') }}
        </Button>
      </div>
    </header>

    <ToggleGroup
      type="single"
      :spacing="1"
      class="rounded-(--radius-button) bg-tab-bar p-1"
      :model-value="filters.unreadOnly ? 'unread' : 'all'"
      :aria-label="t('notifications.filters.label')"
      @update:model-value="$event && setUnreadOnly($event === 'unread')"
    >
      <ToggleGroupItem
        v-for="name in FILTERS"
        :key="name"
        :value="name"
        class="h-8 gap-2 rounded-(--radius-button) px-4 text-muted-foreground data-[state=on]:bg-background data-[state=on]:text-foreground data-[state=on]:shadow-sm"
        :data-testid="`notifications-filter-${name}`"
      >
        {{ t(`notifications.filters.${name}`) }}
        <Badge v-if="name === 'unread' && unread > 0" aria-hidden="true">{{ unread }}</Badge>
      </ToggleGroupItem>
    </ToggleGroup>

    <Card class="gap-0 overflow-hidden py-0">
      <div
        :aria-busy="query.isFetching.value"
        class="transition-opacity"
        :class="query.isPlaceholderData.value && 'opacity-60'"
      >
        <NotificationList
          :items="query.data.value?.items"
          :error="query.error.value"
          :unread-only="filters.unreadOnly"
          @read="mark"
          @retry="query.refetch()"
          @show-all="setUnreadOnly(false)"
        />
      </div>
    </Card>

    <ListPagination
      v-if="query.data.value"
      :page="filters.page"
      :page-size="filters.pageSize"
      :total="query.data.value.total"
      :total-pages="query.data.value.totalPages"
      @update:page="setPage"
    />

    <PreferencesDialog v-model:open="preferencesOpen" />
  </div>
</template>
