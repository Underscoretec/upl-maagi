import { api, isApiError } from '@/lib/api'
import { joinMoment } from '@/features/schedules/dates'
import { addDays, daysBetween } from './events'
import type {
  ApiCalendarEvent,
  ApiExpiringLease,
  ApiMaintenanceActivity,
  CalendarRange,
  CreateEventPayload,
  EventType,
} from './types'

export const calendarKeys = {
  all: ['calendar'] as const,
  events: (range: CalendarRange, type: EventType | null = null) =>
    [...calendarKeys.all, 'events', range, type] as const,
  maintenance: (range: CalendarRange) => [...calendarKeys.all, 'maintenance', range] as const,
  leases: (days: number) => [...calendarKeys.all, 'leases', days] as const,
}

export async function listCalendarEvents(
  range: CalendarRange,
  signal?: AbortSignal,
  type?: EventType | null,
) {
  const data = await api.get<ApiCalendarEvent[] | null>('/schedules/calendar', {
    // A day either side, so no time zone cuts the first or last day off.
    query: {
      start_date: joinMoment(addDays(range.from, -1), '00:00'),
      end_date: joinMoment(addDays(range.to, 1), '00:00'),
      // Not in the API yet: the backend team is adding it.
      event_type: type ?? undefined,
    },
    signal,
  })
  return data ?? []
}

export const createCalendarEvent = (payload: CreateEventPayload) =>
  api.post<ApiCalendarEvent>('/schedules/events', payload)

/** The maintenance calendar takes at most 90 days; a month view is 42. */
export async function listMaintenance(range: CalendarRange, signal?: AbortSignal) {
  const to = daysBetween(range.from, range.to) > 90 ? addDays(range.from, 90) : range.to
  const data = await api.get<{ scheduled_activities: ApiMaintenanceActivity[] | null }>(
    '/maintenance/preventive/calendar',
    { query: { start_date: range.from, end_date: to }, signal },
  )
  return data.scheduled_activities ?? []
}

/** Leases ending within `days` from today. */
export async function listExpiringLeases(days: number, signal?: AbortSignal) {
  const data = await api.get<{ items?: ApiExpiringLease[] | null; total?: number }>('/leases', {
    query: { expiring_in_days: days, page_size: 100 },
    signal,
  })
  const items = data.items ?? []
  return { items, truncated: (data.total ?? 0) > items.length }
}

export function calendarErrorKey(error: unknown, fallback: string): string {
  if (isApiError(error) && error.status === 0) return 'calendar.errors.network'
  if (isApiError(error) && error.status === 403) return 'calendar.errors.forbidden'
  return fallback
}
