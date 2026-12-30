<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { ChevronLeft, ChevronRight, CircleAlert, Plus } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Spinner } from '@/components/ui/spinner'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { localDay } from '@/features/schedules/dates'
import FilterPill from '@/components/FilterPill.vue'
import LeasingTabs from '@/features/leases/components/LeasingTabs.vue'
import { calendarErrorKey } from '../api'
import CalendarBoard from '../components/CalendarBoard.vue'
import EventDetailDialog from '../components/EventDetailDialog.vue'
import EventFormDialog from '../components/EventFormDialog.vue'
import UpcomingPanel from '../components/UpcomingPanel.vue'
import { useCalendarItems } from '../composables/useCalendarItems'
import { SOURCE_MARK, SOURCES } from '../display'
import { EVENT_TYPES, type CalendarItem, type CalendarRange, type EventType } from '../types'
import { CALENDAR_VIEWS, shiftDate, type CalendarViewName } from '../views'

/**
 * Operations → Calendar, and the Leasing → Calendar tab (events and lease
 * expiries only). The view, date and type shown live in the URL.
 */
const { t } = useI18n()
const route = useRoute()
const router = useRouter()

// A month grid is unreadable on a phone: it opens as a list there.
const narrow = useMediaQuery('(max-width: 640px)')
const view = computed<CalendarViewName>(() => {
  const asked = route.query.view as CalendarViewName
  if (CALENDAR_VIEWS.includes(asked)) return asked
  return narrow.value ? 'listMonth' : 'dayGridMonth'
})
const date = computed(() => {
  const asked = String(route.query.date ?? '')
  const time = Date.parse(`${asked}T00:00:00Z`)
  const real = /^\d{4}-\d{2}-\d{2}$/.test(asked) && !Number.isNaN(time)
  return real && new Date(time).toISOString().startsWith(asked) ? asked : localDay(new Date())
})
const leasing = computed(() => route.name === 'agency.leasing.calendar')
const type = computed<EventType | null>(
  () => EVENT_TYPES.find((value) => value === route.query.type) ?? null,
)
const typeOptions = computed(() =>
  EVENT_TYPES.map((value) => ({ value, label: t(`calendar.types.${value}`) })),
)
const sources = computed(() =>
  SOURCES.filter((source) => !leasing.value || source !== 'maintenance'),
)
const show = (query: { view?: string; date?: string; type?: string }) =>
  void router.replace({ query: { ...route.query, ...query } })

const range = shallowRef<CalendarRange | null>(null)
const title = ref('')
function onRange(next: CalendarRange, label: string) {
  title.value = label
  if (range.value?.from !== next.from || range.value.to !== next.to) range.value = next
}

const { items, events, maintenance, leases } = useCalendarItems(range, {
  type,
  maintenance: () => !leasing.value,
})
const fetching = computed(
  () => events.isFetching.value || maintenance.isFetching.value || leases.isFetching.value,
)

/** Maintenance and leases failing leaves the rest working, with a note each. */
const notices = computed(() =>
  [
    { id: 'events', query: events, key: 'calendar.errors.load' },
    { id: 'maintenance', query: maintenance, key: 'calendar.errors.maintenance' },
    { id: 'leases', query: leases, key: 'calendar.errors.leases' },
  ]
    .filter((source) => source.query.isError.value)
    .map(({ id, query, key }) => ({
      id,
      text:
        query.error.value && calendarErrorKey(query.error.value, key) !== key
          ? `${t(key)} ${t(calendarErrorKey(query.error.value, key))}`
          : t(key),
      retry: () => void query.refetch(),
    })),
)

/** The new-event dialog (with the clicked day) or an item's details. */
const creating = shallowRef<{ day?: string } | null>(null)
const picked = shallowRef<CalendarItem | null>(null)
</script>

<template>
  <div class="grid grid-cols-1 gap-4 py-2">
    <h1 class="sr-only">
      {{ t(leasing ? 'calendar.tabs.title' : 'agency.nav.pages.calendar') }}
    </h1>

    <LeasingTabs v-if="leasing" />

    <div class="flex flex-wrap items-center justify-between gap-3">
      <FilterPill
        :model-value="type"
        :label="t('calendar.filter.type')"
        :options="typeOptions"
        data-testid="calendar-type"
        @update:model-value="show({ type: $event ?? undefined })"
      />
      <Button shape="pill" data-testid="new-event" @click="creating = {}">
        <Plus />
        {{ t('calendar.new') }}
      </Button>
    </div>

    <Alert
      v-for="notice in notices"
      :key="notice.id"
      variant="destructive"
      role="alert"
      :data-testid="`calendar-error-${notice.id}`"
    >
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ notice.text }}
        <Button variant="outline" size="sm" @click="notice.retry">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>

    <p v-if="leases.data.value?.truncated" class="text-sm text-warning" role="status">
      {{ t('calendar.leasesTruncated') }}
    </p>

    <div class="grid items-start gap-4 xl:grid-cols-[minmax(0,1fr)_20rem]">
      <Card class="min-w-0 gap-0 overflow-hidden py-0">
        <div class="flex flex-wrap items-center justify-between gap-3 border-b p-3 sm:p-4">
          <div class="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-2 max-sm:w-full">
            <h2
              class="min-w-40 text-lg font-semibold tracking-tight first-letter:uppercase max-sm:flex-1 sm:text-xl"
              aria-live="polite"
            >
              {{ title }}
            </h2>
            <div class="flex items-center gap-1">
              <Button
                variant="outline"
                size="icon"
                shape="pill"
                :aria-label="t('calendar.toolbar.previous')"
                data-testid="calendar-previous"
                @click="show({ date: shiftDate(date, view, -1) })"
              >
                <ChevronLeft />
              </Button>
              <Button variant="outline" shape="pill" @click="show({ date: localDay(new Date()) })">
                {{ t('calendar.toolbar.today') }}
              </Button>
              <Button
                variant="outline"
                size="icon"
                shape="pill"
                :aria-label="t('calendar.toolbar.next')"
                data-testid="calendar-next"
                @click="show({ date: shiftDate(date, view, 1) })"
              >
                <ChevronRight />
              </Button>
            </div>
            <Spinner v-if="fetching" />
          </div>
          <ToggleGroup
            type="single"
            :spacing="1"
            class="rounded-(--radius-button) bg-tab-bar p-1 max-sm:w-full"
            :model-value="view"
            :aria-label="t('calendar.toolbar.view')"
            @update:model-value="$event && show({ view: String($event) })"
          >
            <ToggleGroupItem
              v-for="name in CALENDAR_VIEWS"
              :key="name"
              :value="name"
              class="h-9 rounded-(--radius-button) px-4 text-muted-foreground data-[state=on]:bg-background data-[state=on]:text-foreground data-[state=on]:shadow-sm max-sm:flex-1 max-sm:px-2"
              :data-testid="`calendar-view-${name}`"
            >
              {{ t(`calendar.views.${name}`) }}
            </ToggleGroupItem>
          </ToggleGroup>
        </div>
        <!-- The list runs edge to edge; the grids sit inside a margin. -->
        <div :class="view === 'listMonth' ? '' : 'p-1.5 sm:p-4'">
          <CalendarBoard
            :items="items"
            :view="view"
            :date="date"
            @range="onRange"
            @pick-day="(day) => (creating = { day })"
            @pick-item="(item) => (picked = item)"
          />
        </div>
        <ul
          class="flex flex-wrap items-center gap-x-4 gap-y-1 border-t px-4 py-2.5 text-xs text-muted-foreground"
        >
          <li v-for="source in sources" :key="source" class="flex items-center gap-1.5">
            <span class="h-3.5 border-l-4" :class="SOURCE_MARK[source]" aria-hidden="true" />
            {{ t(`calendar.legend.${source}`) }}
          </li>
        </ul>
      </Card>
      <UpcomingPanel :leasing="leasing" @pick="(item) => (picked = item)" @create="creating = {}" />
    </div>

    <EventFormDialog v-if="creating" :day="creating.day" @close="creating = null" />
    <EventDetailDialog v-if="picked" :item="picked" @close="picked = null" />
  </div>
</template>
