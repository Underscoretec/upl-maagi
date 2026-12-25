<script setup lang="ts">
import { computed } from 'vue'
import { Plus } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { localDay } from '@/features/schedules/dates'
import { useCalendarItems } from '../composables/useCalendarItems'
import { SOURCE_MARK } from '../display'
import { addDays, itemDay } from '../events'
import type { CalendarItem } from '../types'

/** What starts in the next 30 days, whatever month the calendar shows. */
const emit = defineEmits<{ pick: [item: CalendarItem]; create: [] }>()

const MAX = 12
const { t, locale } = useI18n()

const today = localDay(new Date())
const { items, events, leases } = useCalendarItems({ from: today, to: addDays(today, 31) })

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

const loading = computed(() => events.isPending.value || leases.isLoading.value)
const failed = computed(() => events.isError.value && !events.data.value)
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
        <p v-if="failed" class="text-destructive" role="alert">{{ t('calendar.errors.load') }}</p>
        <div v-else-if="!days.length" class="grid justify-items-start gap-3">
          <p class="text-muted-foreground">{{ t('calendar.upcoming.empty') }}</p>
          <Button variant="outline" size="sm" shape="pill" @click="emit('create')">
            <Plus />
            {{ t('calendar.new') }}
          </Button>
        </div>
        <ol v-else class="grid gap-3">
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
                    <span class="text-xs font-normal text-muted-foreground">
                      {{ time(item) }}
                      <span class="sr-only">{{ t(`calendar.legend.${item.source}`) }}</span>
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
