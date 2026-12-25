<script setup lang="ts">
import { computed, useTemplateRef, watch } from 'vue'
import type { CalendarOptions, EventInput } from '@fullcalendar/core'
import frLocale from '@fullcalendar/core/locales/fr'
import dayGridPlugin from '@fullcalendar/daygrid'
import interactionPlugin from '@fullcalendar/interaction'
import listPlugin from '@fullcalendar/list'
import timeGridPlugin from '@fullcalendar/timegrid'
import FullCalendar from '@fullcalendar/vue3'
import { useI18n } from 'vue-i18n'

import { addDays } from '../events'
import { localDay } from '@/features/schedules/dates'
import type { CalendarItem, CalendarRange } from '../types'
import type { CalendarViewName } from '../views'

/**
 * The FullCalendar grid. Its own toolbar is off: the page draws one and drives
 * this through `view` and `date`. Event text is rendered as text, never HTML.
 */
const props = defineProps<{ items: CalendarItem[]; view: CalendarViewName; date: string }>()
const emit = defineEmits<{
  range: [range: CalendarRange, title: string]
  pickDay: [day: string]
  pickItem: [item: CalendarItem]
}>()

const { t, locale } = useI18n()
const calendar = useTemplateRef('calendar')

const events = computed<EventInput[]>(() =>
  props.items.map((item) => ({
    id: item.key,
    title: item.title,
    start: item.start,
    // An all-day end is exclusive in FullCalendar.
    end: item.end && item.allDay ? addDays(item.end, 1) : item.end,
    allDay: item.allDay,
    classNames: [`maagi-cal-${item.source}`],
  })),
)

const options = computed<CalendarOptions>(() => ({
  plugins: [dayGridPlugin, timeGridPlugin, listPlugin, interactionPlugin],
  initialView: props.view,
  initialDate: props.date,
  headerToolbar: false,
  locales: [frLocale],
  locale: locale.value,
  firstDay: locale.value === 'fr' ? 1 : 0,
  // Week and day fit the window and scroll inside, without a bar. Month and
  // list grow with their content, so no title is cut.
  height: props.view.startsWith('timeGrid') ? 'max(24rem, calc(100dvh - 15.5rem))' : 'auto',
  expandRows: true,
  views: {
    // The hours down the side already say am or pm, and columns are narrow.
    timeGrid: {
      dayHeaderFormat: { weekday: 'short', day: 'numeric' },
      eventTimeFormat: { hour: 'numeric', minute: '2-digit', meridiem: false },
    },
  },
  scrollTime: '08:00:00',
  slotEventOverlap: false,
  fixedWeekCount: false,
  dayMaxEvents: 3,
  eventTimeFormat: { hour: 'numeric', minute: '2-digit', meridiem: 'short' },
  nowIndicator: true,
  eventInteractive: true,
  eventDisplay: 'block',
  allDayText: t('calendar.allDay'),
  noEventsText: t('calendar.noEvents'),
  moreLinkText: (count: number) => t('calendar.more', { count }),
  events: events.value,
  datesSet: (info) =>
    emit('range', { from: localDay(info.start), to: localDay(info.end) }, info.view.title),
  dateClick: (info) => emit('pickDay', info.dateStr.slice(0, 10)),
  // The source in words, on hover and for screen readers. Set as text, never HTML.
  eventDidMount: ({ el, event }) => {
    const source = props.items.find((i) => i.key === event.id)?.source
    if (source) el.title = `${t(`calendar.legend.${source}`)}: ${event.title}`
  },
  eventClick: (info) => {
    const item = props.items.find((i) => i.key === info.event.id)
    if (item) emit('pickItem', item)
  },
}))

watch(
  () => [props.view, props.date] as const,
  ([view, date]) => calendar.value?.getApi().changeView(view, date),
)
</script>

<template>
  <div class="maagi-calendar min-w-0" data-testid="calendar-board">
    <FullCalendar ref="calendar" :options="options" />
  </div>
</template>

<!-- Not scoped: FullCalendar draws its own elements. Everything sits under .maagi-calendar. -->
<style>
.maagi-calendar {
  --fc-border-color: var(--border);
  --fc-page-bg-color: var(--card);
  --fc-neutral-bg-color: var(--muted);
  --fc-list-event-hover-bg-color: var(--muted);
  --fc-today-bg-color: transparent;
  --fc-now-indicator-color: var(--primary);
  --fc-event-text-color: var(--foreground);
  font-size: 0.8125rem;
}
/* The card draws the outer edge. */
.maagi-calendar .fc-scrollgrid,
.maagi-calendar .fc-list {
  border: 0;
}
.maagi-calendar .fc-scrollgrid td:last-child,
.maagi-calendar .fc-scrollgrid th:last-child {
  border-right: 0;
}
.maagi-calendar .fc-scrollgrid-section > * {
  border-right: 0;
  border-bottom-width: 0;
}

/* Headings */
.maagi-calendar .fc-col-header-cell {
  background: color-mix(in oklab, var(--muted) 50%, transparent);
}
.maagi-calendar .fc-col-header-cell-cushion {
  padding: 0.625rem 0.5rem;
  color: var(--muted-foreground);
  font-weight: 500;
}

/* Days: today is a filled circle on its number, not a wash over the cell. */
/* The hours and long months scroll by wheel, touch and keys, with no bar shown. */
.maagi-calendar .fc-scroller {
  scrollbar-width: none;
}
.maagi-calendar .fc-scroller::-webkit-scrollbar {
  display: none;
}
.maagi-calendar .fc-daygrid-day-events {
  padding-inline: 0.25rem;
}
/* A month day is at least this tall, and taller when its titles need it. */
.maagi-calendar .fc-dayGridMonth-view .fc-daygrid-day-frame {
  min-height: 5.75rem;
}
/* Titles wrap instead of being cut. */
.maagi-calendar .fc-daygrid-event {
  white-space: normal;
}
.maagi-calendar .fc-daygrid-event .fc-event-main-frame {
  flex-wrap: wrap;
  column-gap: 0.25rem;
}
.maagi-calendar .fc-daygrid-event .fc-event-title-container {
  flex-basis: 100%;
}
.maagi-calendar .fc-daygrid-event .fc-event-title {
  overflow: visible;
  overflow-wrap: anywhere;
}
/* The all-day strip of week and day: one line high until it has events. */
.maagi-calendar .fc-timegrid .fc-daygrid-day-frame {
  min-height: 2rem;
  padding-block: 0.25rem;
}
.maagi-calendar .fc-timegrid .fc-daygrid-day-frame::after {
  content: none;
}
.maagi-calendar .fc-daygrid-day-top {
  flex-direction: row;
  padding: 0.25rem 0.25rem 0;
}
.maagi-calendar .fc-daygrid-day-number {
  display: grid;
  place-items: center;
  min-width: 1.75rem;
  height: 1.75rem;
  border-radius: 999px;
  font-variant-numeric: tabular-nums;
}
.maagi-calendar .fc-day-today .fc-daygrid-day-number {
  background: var(--primary);
  color: var(--primary-foreground);
  font-weight: 600;
}
.maagi-calendar .fc-timegrid-col.fc-day-today {
  background: color-mix(in oklab, var(--primary) 4%, transparent);
}
.maagi-calendar .fc-day-other {
  background: color-mix(in oklab, var(--muted) 40%, transparent);
}

/* A day can be clicked to add an event: show it. */
.maagi-calendar .fc-daygrid-day {
  cursor: pointer;
  transition: background-color 120ms;
}
.maagi-calendar .fc-daygrid-day:hover {
  background: color-mix(in oklab, var(--primary) 5%, transparent);
}
.maagi-calendar .fc-daygrid-day-frame::after {
  content: '+';
  position: absolute;
  top: 0.5rem;
  right: 0.625rem;
  color: var(--muted-foreground);
  font-size: 1rem;
  line-height: 1;
  opacity: 0;
}
.maagi-calendar .fc-daygrid-day:hover .fc-daygrid-day-frame::after {
  opacity: 1;
}
.maagi-calendar .fc-timegrid-slot {
  cursor: pointer;
  height: 3.5rem;
}
.maagi-calendar .fc-timegrid-slot-label-cushion {
  padding-inline: 0.625rem;
}
.maagi-calendar .fc-timegrid-slot-label-cushion,
.maagi-calendar .fc-timegrid-axis-cushion {
  color: var(--muted-foreground);
  font-size: 0.75rem;
}

/* Events: a tinted chip with the source's line. Past ones step back. */
.maagi-calendar .maagi-cal-event {
  --source: var(--info);
}
.maagi-calendar .maagi-cal-maintenance {
  --source: var(--warning);
  --source-line: dashed;
}
.maagi-calendar .maagi-cal-lease {
  --source: var(--violet);
  --source-line: double;
}
.maagi-calendar .fc-event {
  cursor: pointer;
}
.maagi-calendar .fc-h-event,
.maagi-calendar .fc-v-event {
  overflow: hidden;
  border: 0;
  border-inline-start: 4px var(--source-line, solid) var(--source);
  border-radius: var(--radius-sm);
  background-color: color-mix(in oklab, var(--source) 16%, var(--card));
  padding: 0.1875rem 0.375rem;
  line-height: 1.35;
}
.maagi-calendar .fc-v-event .fc-event-main {
  padding: 0;
}
.maagi-calendar .fc-daygrid-event {
  margin-bottom: 0.125rem;
}
.maagi-calendar .fc-h-event:hover,
.maagi-calendar .fc-v-event:hover {
  background-color: color-mix(in oklab, var(--source) 26%, var(--card));
}
.maagi-calendar .fc-h-event .fc-event-main,
.maagi-calendar .fc-v-event .fc-event-main {
  color: var(--foreground);
}
.maagi-calendar .fc-event-time {
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
/* Past events are paler, with the text still at full strength. */
.maagi-calendar .fc-daygrid-event.fc-event-past {
  background-color: color-mix(in oklab, var(--source) 9%, var(--card));
}
.maagi-calendar .fc-list-event-dot {
  border-color: var(--source);
}
.maagi-calendar .fc-list-day-cushion {
  background: var(--muted);
}
.maagi-calendar .fc-list-table td {
  padding-block: 0.625rem;
}
.maagi-calendar .fc-list-empty {
  background: var(--card);
  color: var(--muted-foreground);
  padding-block: 4rem;
}
.maagi-calendar :focus-visible {
  outline: 2px solid var(--ring);
  outline-offset: 1px;
}
.maagi-calendar .fc-more-popover {
  overflow: hidden;
  border-radius: var(--radius-lg);
  background: var(--popover);
  color: var(--popover-foreground);
  box-shadow: 0 8px 24px color-mix(in oklab, var(--foreground) 14%, transparent);
}
</style>
