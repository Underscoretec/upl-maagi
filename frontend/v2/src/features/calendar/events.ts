import { localDay } from '@/features/schedules/dates'
import type {
  ApiCalendarEvent,
  ApiExpiringLease,
  ApiMaintenanceActivity,
  CalendarItem,
  CalendarRange,
} from './types'

/** Turns the three sources into calendar items. */

export function addDays(day: string, days: number): string {
  const date = new Date(`${day}T00:00:00Z`)
  date.setUTCDate(date.getUTCDate() + days)
  return date.toISOString().slice(0, 10)
}

export const daysBetween = (from: string, to: string) =>
  Math.round((Date.parse(to) - Date.parse(from)) / 86_400_000)

/** An all-day value is stored as midnight UTC: its date part is the day, wherever the viewer is. */
const dayOf = (iso: string) => iso.slice(0, 10)

const valid = (iso: string | null | undefined): iso is string =>
  !!iso && !Number.isNaN(Date.parse(iso)) && !iso.startsWith('0001')

export function fromEvent(e: ApiCalendarEvent): CalendarItem | null {
  const start = valid(e.event_start_time) ? e.event_start_time : e.next_run_at
  if (!valid(start)) return null
  const allDay = !!e.is_all_day
  const end = valid(e.event_end_time) ? e.event_end_time : undefined
  return {
    key: `event:${e.id}:${start}`,
    source: 'event',
    id: e.id,
    title: e.event_title || e.name,
    start: allDay ? dayOf(start) : start,
    end: end && (allDay ? dayOf(end) : end),
    allDay,
    type: e.calendar_event_type,
    status: e.status,
    location: e.event_location,
    description: e.event_description,
  }
}

export function fromActivity(a: ApiMaintenanceActivity): CalendarItem | null {
  if (a.type !== 'preventive' || !valid(a.start_date)) return null
  // A visit at midnight has a day but no time.
  const allDay = a.start_date.length === 10 || a.start_date.slice(11, 19) === '00:00:00'
  const end = valid(a.end_date) ? a.end_date : undefined
  return {
    key: `maintenance:${a.id}:${a.start_date}`,
    source: 'maintenance',
    id: a.id,
    title: a.title,
    start: allDay ? dayOf(a.start_date) : a.start_date,
    end: end && (allDay ? dayOf(end) : end),
    allDay,
    status: a.status,
    property: a.property_name,
    description: a.description,
  }
}

export function fromLease(
  l: ApiExpiringLease,
  title: (name: string) => string,
): CalendarItem | null {
  if (!valid(l.end_date)) return null
  const property = [l.property_name, l.unit_number].filter(Boolean).join(' · ')
  return {
    key: `lease:${l.id}`,
    source: 'lease',
    id: l.id,
    title: title(l.renter_name || property || l.lease_number || ''),
    start: dayOf(l.end_date),
    allDay: true,
    property,
    renter: l.renter_name,
  }
}

/** The local day an item starts on. */
export const itemDay = (item: CalendarItem) =>
  item.allDay ? item.start : localDay(new Date(item.start))

export const inRange = (item: CalendarItem, range: CalendarRange) => {
  const first = itemDay(item)
  const last = item.end ? (item.allDay ? item.end : localDay(new Date(item.end))) : first
  return first < range.to && last >= range.from
}

export const byStart = (a: CalendarItem, b: CalendarItem) =>
  itemDay(a).localeCompare(itemDay(b)) ||
  Number(b.allDay) - Number(a.allDay) ||
  Date.parse(a.start) - Date.parse(b.start)

export function formatWhen(item: CalendarItem, locale: string, allDayLabel: string): string {
  const day = (value: string) =>
    new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeZone: 'UTC' }).format(
      new Date(`${value}T00:00:00Z`),
    )
  if (item.allDay) {
    const last = item.end && item.end > item.start ? ` – ${day(item.end)}` : ''
    return `${day(item.start)}${last} · ${allDayLabel}`
  }
  const format = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' })
  const start = format.format(new Date(item.start))
  if (!item.end) return start
  // The same day: only the end time is added.
  const sameDay = itemDay(item) === localDay(new Date(item.end))
  const end = sameDay
    ? new Intl.DateTimeFormat(locale, { timeStyle: 'short' }).format(new Date(item.end))
    : format.format(new Date(item.end))
  return `${start} – ${end}`
}

/**
 * How long a timed item lasts, in words: "30 min", "60 min", "2 hours".
 * Empty when all day, without an end, ending before it starts, or a day or more.
 */
export function durationLabel(item: CalendarItem, locale: string): string {
  if (item.allDay || !item.end) return ''
  const minutes = Math.round((Date.parse(item.end) - Date.parse(item.start)) / 60_000)
  if (!(minutes > 0 && minutes < 1440)) return ''
  const unit = (value: number, name: 'hour' | 'minute') =>
    new Intl.NumberFormat(locale, {
      style: 'unit',
      unit: name,
      unitDisplay: name === 'hour' ? 'long' : 'short',
    }).format(value)
  if (minutes < 120) return unit(minutes, 'minute')
  const rest = minutes % 60
  const hours = unit(Math.floor(minutes / 60), 'hour')
  return rest ? `${hours} ${unit(rest, 'minute')}` : hours
}
