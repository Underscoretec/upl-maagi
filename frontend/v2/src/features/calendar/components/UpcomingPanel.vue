<script setup lang="ts">
import { computed } from 'vue'
import { CircleCheck, Plus } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { localDay } from '@/features/schedules/dates'
import { useCalendarItems } from '../composables/useCalendarItems'
import { SOURCE_MARK } from '../display'
import { addDays, itemDay } from '../events'
import type { CalendarItem } from '../types'

/** What starts in the next 30 days, whatever month or type the calendar shows. */
const props = defineProps<{
  /** The Leasing tab: no maintenance. */
  leasing?: boolean
}>()
const emit = defineEmits<{ pick: [item: CalendarItem]; create: [] }>()

const MAX = 12
const { t, te, locale } = useI18n()

const today = localDay(new Date())
const { items, events, leases } = useCalendarItems(
  { from: today, to: addDays(today, 31) },
  { maintenance: () => !props.leasing },
)

const upcoming = computed(() => items.value.filter((item) => itemDay(item) >= today).slice(0, MAX))
/** One entry per day, so the date is written once. */
const days = computed(() => {
  const byDay = new Map<string, CalendarItem[]>()
  for (const item of upcoming.value) {
    const day = itemDay(item)
    byDay.set(day, [...(byDay.get(day) ?? []), item])
  }
  return [...byDay].map(([day, entries]) => {
    const date = new Date(`${day}T00:00:00Z`)
    const part = (options: Intl.DateTimeFormatOptions) =>
      new Intl.DateTimeFormat(locale.value, { ...options, timeZone: 'UTC' }).format(date)
    return {
      day,
      entries,
      number: part({ day: 'numeric' }),
      weekday: part({ weekday: 'short' }),
      full: part({ dateStyle: 'full' }),
    }
  })
})
const time = (item: CalendarItem) =>
  item.allDay
    ? t('calendar.allDay')
    : new Intl.DateTimeFormat(locale.value, { timeStyle: 'short' }).format(new Date(item.start))

/** "09:00 · Viewing · Block A": when, what, where. */
const summary = (item: CalendarItem) =>
  [
    time(item),
    item.type && te(`calendar.types.${item.type}`)
      ? t(`calendar.types.${item.type}`)
      : t(`calendar.legend.${item.source}`),
    item.property || item.location,
  ]
    .filter(Boolean)
    .join(' · ')

const loading = computed(() => events.isPending.value || leases.isLoading.value)
// Never "all caught up" when a source could not be read.
const failed = computed(
  () =>
    (events.isError.value && !events.data.value) || (leases.isError.value && !leases.data.value),
)
</script>

<template>
  <Card data-testid="upcoming-panel">
    <CardHeader>
      <CardTitle>{{ t('calendar.upcoming.title') }}</CardTitle>
    </CardHeader>
    <CardContent>
      <div v-if="loading" class="grid gap-2" aria-busy="true">
        <Skeleton v-for="n in 3" :key="n" class="h-12 w-full" />
      </div>
      <template v-else>
        <p v-if="failed" class="mb-3 text-destructive" role="alert">
          {{ t('calendar.upcoming.incomplete') }}
        </p>
        <div
          v-if="!days.length && !failed"
          class="grid justify-items-center gap-2 py-4 text-center"
        >
          <CircleCheck class="size-8 text-success" aria-hidden="true" />
          <p class="font-medium">{{ t('calendar.upcoming.allClear') }}</p>
          <p class="text-muted-foreground">{{ t('calendar.upcoming.empty') }}</p>
          <Button variant="outline" size="sm" shape="pill" @click="emit('create')">
            <Plus />
            {{ t('calendar.new') }}
          </Button>
        </div>
        <ol v-else-if="days.length" class="grid gap-3">
          <li v-for="entry in days" :key="entry.day" class="flex items-start gap-3">
            <time
              :datetime="entry.day"
              :title="entry.full"
              class="grid w-11 shrink-0 justify-items-center rounded-lg bg-muted py-1.5 leading-tight"
            >
              <span class="text-lg font-semibold tabular-nums">{{ entry.number }}</span>
              <span class="text-[0.6875rem] text-muted-foreground">{{ entry.weekday }}</span>
              <span class="sr-only">{{ entry.full }}</span>
            </time>
            <ul class="grid min-w-0 flex-1 gap-1">
              <li v-for="item in entry.entries" :key="item.key">
                <Button
                  variant="ghost"
                  class="h-auto w-full justify-start gap-2.5 px-2 py-1.5 text-left whitespace-normal"
                  :title="`${t(`calendar.legend.${item.source}`)}: ${item.title}`"
                  data-testid="upcoming-item"
                  @click="emit('pick', item)"
                >
                  <span
                    class="h-8 shrink-0 border-l-4"
                    :class="SOURCE_MARK[item.source]"
                    aria-hidden="true"
                  />
                  <span class="grid min-w-0">
                    <span class="truncate">{{ item.title }}</span>
                    <span class="truncate text-xs font-normal text-muted-foreground">
                      {{ summary(item) }}
                    </span>
                  </span>
                </Button>
              </li>
            </ul>
          </li>
        </ol>
      </template>
    </CardContent>
  </Card>
</template>
