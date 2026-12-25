import { z } from 'zod'

import { browserTimeZone, joinMoment } from '@/features/schedules/dates'
import { EVENT_TYPES, type CreateEventPayload } from './types'

export const eventSchema = z
  .object({
    type: z.enum(EVENT_TYPES),
    title: z.string(),
    all_day: z.boolean(),
    day: z.string(),
    end_day: z.string(),
    start_time: z.string(),
    end_time: z.string(),
    location: z.string(),
    description: z.string(),
  })
  .superRefine((v, ctx) => {
    const fail = (path: string, key: string) =>
      ctx.addIssue({ code: 'custom', path: [path], message: `calendar.validation.${key}` })
    if (!v.title.trim()) fail('title', 'required')
    else if (v.title.trim().length > 200) fail('title', 'tooLong')
    if (v.location.length > 200) fail('location', 'tooLong')
    if (v.description.length > 1000) fail('description', 'tooLong')
    if (!v.day) fail('day', 'required')
    if (v.all_day) {
      if (v.end_day && v.end_day < v.day) fail('end_day', 'endBeforeStart')
    } else {
      if (!v.start_time) fail('start_time', 'required')
      if (!v.end_time) fail('end_time', 'required')
      else if (v.end_time <= v.start_time) fail('end_time', 'endBeforeStart')
    }
  })

export type EventFormValues = z.input<typeof eventSchema>

export const emptyEventForm = (day = ''): EventFormValues => ({
  type: 'viewing',
  title: '',
  all_day: false,
  day,
  end_day: '',
  start_time: '09:00',
  end_time: '10:00',
  location: '',
  description: '',
})

/** An all-day event is sent as midnight UTC, so its day is the same everywhere. */
export function toEventPayload(v: EventFormValues, definitionId: string): CreateEventPayload {
  return {
    definition_id: definitionId,
    calendar_event_type: v.type,
    event_title: v.title.trim(),
    event_start_time: v.all_day ? `${v.day}T00:00:00Z` : joinMoment(v.day, v.start_time),
    event_end_time: v.all_day ? `${v.end_day || v.day}T00:00:00Z` : joinMoment(v.day, v.end_time),
    is_all_day: v.all_day,
    event_location: v.location.trim() || undefined,
    event_description: v.description.trim() || undefined,
    timezone: browserTimeZone(),
  }
}
