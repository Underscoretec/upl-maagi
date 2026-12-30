<script setup lang="ts">
import { computed, useTemplateRef, watch } from 'vue'
import { useElementBounding, useResizeObserver, useWindowScroll } from '@vueuse/core'
import type { CalendarOptions, EventInput } from '@fullcalendar/core'
import frLocale from '@fullcalendar/core/locales/fr'
import dayGridPlugin from '@fullcalendar/daygrid'
import interactionPlugin from '@fullcalendar/interaction'
import listPlugin from '@fullcalendar/list'
import timeGridPlugin from '@fullcalendar/timegrid'
import FullCalendar from '@fullcalendar/vue3'
import { useI18n } from 'vue-i18n'

import { addDays, durationLabel } from '../events'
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

// Where the grid starts on the page, so it can end at the bottom of the window.
// Anything that appears above it changes the body's height: measure again.
const root = useTemplateRef<HTMLElement>('root')
const { top, update } = useElementBounding(root)
const { y } = useWindowScroll()
useResizeObserver(document.body, update)
/** 3.75rem: the legend, and the same 1rem under the card as at its sides. */
const fitted = computed(
  () => `max(24rem, calc(100dvh - ${Math.round(top.value + y.value)}px - 3.75rem))`,
)

const find = (key: string) => props.items.find((item) => item.key === key)

/** 24-hour, as in the design. */
const clock = (iso: string) =>
  new Intl.DateTimeFormat(locale.value, {
    hour: 'numeric',
    minute: '2-digit',
    hourCycle: 'h23',
  }).format(new Date(iso))

/**
 * A month chip: "13:00 (60 min)", or "13:00 (title)" with no known length; an
 * all-day item, or a later week of a long one, shows its title. Built from text
 * nodes, never HTML. The title is always there for screen readers.
 */
function monthChip(key: string, isStart: boolean) {
  const item = find(key)
  if (!item) return true
  const span = (className: string, text: string) => {
    const el = document.createElement('span')
    el.className = className
    el.textContent = text
    return el
  }
  const title = item.title || t(`calendar.legend.${item.source}`)
  if (item.allDay || !isStart) return { domNodes: [span('maagi-chip-text', title)] }
  const duration = durationLabel(item, locale.value)
  return {
    domNodes: [
      span('maagi-chip-time', clock(item.start)),
      span('maagi-chip-text', ` (${duration || title})`),
      ...(duration ? [span('sr-only', ` ${title}`)] : []),
    ],
  }
}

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
  firstDay: 1,
  // The grids end at the bottom of the window; what does not fit is behind
  // "more" or scrolls inside, without a bar. The list grows with its content.
  height: props.view === 'listMonth' ? 'auto' : fitted.value,
  expandRows: true,
  views: {
    dayGridMonth: {
      dayHeaderFormat: { weekday: 'short' },
      // As many chips as the row has room for.
      dayMaxEvents: true,
      eventContent: (arg) => monthChip(arg.event.id, arg.isStart),
    },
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
    const item = find(event.id)
    if (!item) return
    const when = item.allDay ? t('calendar.allDay') : clock(item.start)
    el.title = `${t(`calendar.legend.${item.source}`)}: ${when} · ${item.title}`
  },
  eventClick: (info) => {
    const item = find(info.event.id)
    if (item) emit('pickItem', item)
  },
}))

watch(
  () => [props.view, props.date] as const,
  ([view, date]) => calendar.value?.getApi().changeView(view, date),
)
</script>

<template>
  <div ref="root" class="maagi-calendar min-w-0" data-testid="calendar-board">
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
  --fc-event-text-color: var(--primary-foreground);
  container-type: inline-size;
  font-size: 0.8125rem;
}
/* No border of its own: the card around it has one. */
.maagi-calendar .fc-scrollgrid,
.maagi-calendar .fc-list {
  border: 0;
}

/* Headings: small capitals at the left, on a tinted row. */
.maagi-calendar .fc-col-header-cell {
  background: color-mix(in oklab, var(--muted) 60%, transparent);
  text-align: start;
}
.maagi-calendar .fc-col-header-cell-cushion {
  display: block;
  padding: 0.375rem 0.5rem;
  color: var(--muted-foreground);
  font-size: 0.75rem;
  font-weight: 500;
  text-transform: uppercase;
}

/* The hours and long months scroll by wheel, touch and keys, with no bar shown. */
.maagi-calendar .fc-scroller {
  scrollbar-width: none;
}
.maagi-calendar .fc-scroller::-webkit-scrollbar {
  display: none;
}
.maagi-calendar .fc-daygrid-day-events {
  padding: 0.125rem 0.375rem;
}
/* One line per chip; the full text is in its tooltip and details. */
.maagi-calendar .fc-daygrid-event .fc-event-main {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.maagi-calendar .maagi-chip-time {
  font-variant-numeric: tabular-nums;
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
}
.maagi-calendar .fc-daygrid-day-number {
  padding: 0.375rem 0.5rem 0;
  font-size: 0.875rem;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}
/* Today: an outlined, lightly tinted day. */
.maagi-calendar .fc-daygrid-day.fc-day-today {
  background: color-mix(in oklab, var(--primary) 8%, transparent);
  box-shadow: inset 0 0 0 2px var(--primary);
}
.maagi-calendar .fc-timegrid-col.fc-day-today {
  background: color-mix(in oklab, var(--primary) 4%, transparent);
}
.maagi-calendar .fc-day-other .fc-daygrid-day-number {
  color: var(--muted-foreground);
  opacity: 1;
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
  top: 0.375rem;
  right: 0.5rem;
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

/* Events: a solid chip in a shade of the brand, one shade a source. Past ones
   are pale. */
.maagi-calendar .maagi-cal-event {
  --source: var(--primary);
}
.maagi-calendar .maagi-cal-maintenance {
  --source: color-mix(in oklab, var(--primary) 65%, var(--foreground));
}
.maagi-calendar .maagi-cal-lease {
  --source: color-mix(in oklab, var(--primary) 88%, white);
}
.maagi-calendar .fc-event {
  cursor: pointer;
}
.maagi-calendar .fc-h-event,
.maagi-calendar .fc-v-event {
  overflow: hidden;
  border: 0;
  border-radius: var(--radius-md);
  background-color: var(--source);
  padding: 0.3125rem 0.5rem;
  line-height: 1.35;
}
.maagi-calendar .fc-v-event .fc-event-main {
  padding: 0;
}
.maagi-calendar .fc-daygrid-event {
  margin: 0 0 0.25rem;
}
.maagi-calendar .fc-h-event:hover,
.maagi-calendar .fc-v-event:hover {
  filter: brightness(1.08);
}
.maagi-calendar .fc-h-event .fc-event-main,
.maagi-calendar .fc-v-event .fc-event-main {
  color: var(--primary-foreground);
}
.maagi-calendar .fc-event-time {
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
/* Past events are pale, with the text still at full strength. */
.maagi-calendar .fc-daygrid-event.fc-event-past {
  background-color: color-mix(in oklab, var(--source) 20%, var(--card));
}
.maagi-calendar .fc-daygrid-event.fc-event-past .fc-event-main {
  color: var(--foreground);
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
.maagi-calendar .fc-daygrid-more-link {
  color: var(--primary);
  font-weight: 600;
}

/* Narrower boards (tablets, a phone on its side): tighter days and chips. */
@container (max-width: 56rem) {
  .maagi-calendar .fc-col-header-cell-cushion,
  .maagi-calendar .fc-daygrid-day-number {
    padding-inline: 0.375rem;
  }
  .maagi-calendar .fc-daygrid-day-number {
    font-size: 0.8125rem;
  }
  .maagi-calendar .fc-daygrid-day-events {
    padding-inline: 0.1875rem;
  }
  .maagi-calendar .fc-daygrid-event {
    padding: 0.1875rem 0.25rem;
    font-size: 0.75rem;
  }
}
/* Phones: a chip has room for its time only. */
@container (max-width: 36rem) {
  .maagi-calendar .fc-col-header-cell-cushion {
    padding-inline: 0.125rem;
    font-size: 0.625rem;
    text-align: center;
  }
  .maagi-calendar .fc-daygrid-day-number {
    padding-inline: 0.25rem;
    font-size: 0.75rem;
  }
  .maagi-calendar .fc-daygrid-event {
    padding-inline: 0.125rem;
    font-size: 0.625rem;
  }
  .maagi-calendar .fc-daygrid-event .fc-event-main {
    text-overflow: clip;
  }
  .maagi-calendar .fc-daygrid-event .maagi-chip-time ~ .maagi-chip-text {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
  .maagi-calendar .fc-daygrid-more-link {
    font-size: 0.625rem;
  }
  .maagi-calendar .fc-daygrid-day-frame::after {
    content: none;
  }
}
</style>
