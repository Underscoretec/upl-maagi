/** Calendar API shapes, and the one item shape the calendar draws. */

export const EVENT_TYPES = [
  'viewing',
  'interview',
  'inspection',
  'deadline',
  'meeting',
  'follow_up',
  'contract_signing',
  'delivery',
] as const
export type EventType = (typeof EVENT_TYPES)[number]

export interface ApiCalendarEvent {
  id: string
  calendar_event_type?: string
  name: string
  event_title?: string
  event_description?: string
  event_location?: string
  event_start_time?: string | null
  event_end_time?: string | null
  is_all_day?: boolean
  next_run_at?: string | null
  status: string
}

export interface ApiMaintenanceActivity {
  id: string
  type: string
  title: string
  description?: string
  start_date: string
  end_date?: string | null
  property_name?: string
  status?: string
}

export interface ApiExpiringLease {
  id: string
  end_date?: string | null
  renter_name?: string
  property_name?: string
  unit_number?: string
  lease_number?: string
}

export interface CreateEventPayload {
  definition_id: string
  calendar_event_type: EventType
  event_title: string
  event_start_time: string
  event_end_time: string
  is_all_day: boolean
  event_location?: string
  event_description?: string
  timezone: string
}

export type CalendarSource = 'event' | 'maintenance' | 'lease'

export interface CalendarItem {
  /** Unique across the three sources. */
  key: string
  source: CalendarSource
  id: string
  title: string
  /** A moment (ISO), or a plain day "YYYY-MM-DD" when all day. */
  start: string
  /** The last day or moment covered; absent for a single one. */
  end?: string
  allDay: boolean
  type?: string
  status?: string
  location?: string
  description?: string
  property?: string
  renter?: string
}

export interface CalendarRange {
  /** First day shown, "YYYY-MM-DD". */
  from: string
  /** Day after the last one shown. */
  to: string
}
