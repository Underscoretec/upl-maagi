import { z } from 'zod'

import { MOVE_DIRECTIONS, type CreateMovePayload } from './types'

export const scheduleSchema = z.object({
  lease_id: z.string().min(1, 'moves.schedule.validation.lease'),
  direction: z.enum(MOVE_DIRECTIONS),
  /** "YYYY-MM-DD", or "" for no date yet. */
  scheduled_at: z.union([z.literal(''), z.iso.date()]),
})

export type ScheduleValues = z.infer<typeof scheduleSchema>

export const toMovePayload = (values: ScheduleValues): CreateMovePayload => ({
  lease_id: values.lease_id,
  direction: values.direction,
  ...(values.scheduled_at && { scheduled_at: values.scheduled_at }),
})
