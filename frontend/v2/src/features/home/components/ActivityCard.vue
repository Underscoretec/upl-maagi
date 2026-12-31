<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { formatDate, formatNumber, formatRelativeTime } from '@/lib/format'
import { ACTIVITY_TABS, byDay, dayOf, inTab, tabOf, type ActivityTab } from '../display'
import type { ActivityItem } from '../types'
import DashboardCard from './DashboardCard.vue'

/** Rows shown until "View all" is pressed. */
const SHOWN = 5

const props = defineProps<{ items: ActivityItem[]; loading?: boolean }>()

const { t, locale } = useI18n()

const tab = shallowRef<ActivityTab>('all')
const expanded = shallowRef(false)

const listed = computed(() => inTab(props.items, tab.value))
const groups = computed(() => byDay(expanded.value ? listed.value : listed.value.slice(0, SHOWN)))

function choose(value: string | number) {
  tab.value = value as ActivityTab
  expanded.value = false
}

/** Day against day: from the current time, today would read "yesterday" after noon UTC. */
const ago = (day: string) =>
  formatRelativeTime(day, locale.value, Date.parse(dayOf(new Date().toISOString())))

const TAG = { maintenance: 'warning', finance: 'success', properties: 'info' } as const

function text(item: ActivityItem) {
  if (item.code !== 'maintenance_request_created') return item.summary
  const params = item.params ?? {}
  const values = { ...params, requester: params.requester || t('dashboard.activity.someone') }
  const form = params.unit ? 'reportedUnit' : params.property ? 'reportedProperty' : 'reported'
  return t(`dashboard.activity.${form}`, values)
}

const time = (iso: string) => {
  const date = new Date(iso)
  return Number.isNaN(date.getTime())
    ? ''
    : new Intl.DateTimeFormat(locale.value, { timeStyle: 'short' }).format(date)
}
</script>

<template>
  <DashboardCard
    :title="t('dashboard.activity.title')"
    :loading="loading"
    data-testid="activity-card"
  >
    <template #action>
      <Button
        v-if="listed.length > SHOWN"
        variant="link"
        size="sm"
        class="h-auto p-0"
        :aria-expanded="expanded"
        data-testid="activity-toggle"
        @click="expanded = !expanded"
      >
        {{ t(expanded ? 'dashboard.activity.showLess' : 'dashboard.activity.viewAll') }}
      </Button>
    </template>
    <Tabs :model-value="tab" @update:model-value="choose">
      <!-- The design's one-line bar: all four tabs stay in view, so it is compact. -->
      <TabsList class="h-auto! w-full flex-wrap gap-0.5 p-0.5">
        <TabsTrigger
          v-for="id in ACTIVITY_TABS"
          :key="id"
          :value="id"
          class="h-7 flex-auto gap-0.5 px-1 text-xs"
        >
          {{ t(`dashboard.activity.tabs.${id}`) }}
          <span class="rounded-sm border px-0.5 text-[10px] text-muted-foreground tabular-nums">
            {{ formatNumber(inTab(items, id).length, locale) }}
          </span>
        </TabsTrigger>
      </TabsList>
      <TabsContent :value="tab" class="rounded-md focus-visible:ring-3 focus-visible:ring-ring/50">
        <p v-if="!listed.length" class="py-2 text-sm text-muted-foreground">
          {{ t('dashboard.activity.empty') }}
        </p>
        <div v-for="(group, index) in groups" :key="`${group.day}-${index}`" class="pt-2">
          <p
            v-if="group.day"
            class="flex justify-between gap-2 border-b pb-1 text-xs text-muted-foreground uppercase"
          >
            <span>{{ formatDate(group.day, locale) }}</span>
            <span class="normal-case">{{ ago(group.day) }}</span>
          </p>
          <ul>
            <li
              v-for="(item, i) in group.items"
              :key="i"
              class="flex items-start gap-2 py-2"
              data-testid="activity-item"
            >
              <div class="grid min-w-0 flex-1 justify-items-start gap-1">
                <p class="text-sm break-words">{{ text(item) }}</p>
                <Badge v-if="item.params?.unit" variant="muted">
                  {{ t('dashboard.activity.unit', { unit: item.params.unit }) }}
                </Badge>
                <Badge v-if="tabOf(item.type)" :variant="TAG[tabOf(item.type)!]">
                  {{ t(`dashboard.activity.tabs.${tabOf(item.type)}`) }}
                </Badge>
              </div>
              <span class="shrink-0 text-xs text-muted-foreground tabular-nums">
                {{ time(item.at) }}
              </span>
            </li>
          </ul>
        </div>
      </TabsContent>
    </Tabs>
  </DashboardCard>
</template>
