import { z } from 'zod'

import { isAmount, toMinor } from '@/features/leases/create/schema'
import { PROMISE_CHANNELS, type CreatePromisePayload } from './types'

const always = { when: () => true }

/**
 * Record a promise: how much, by which day (today or later; the backend takes
 * any day, but a promise for the past makes no sense), how it was obtained and
 * a note.
 */
export function promiseSchema(currency: string, today: string) {
  return z
    .object({
      amount: z.string().trim().min(1, { error: 'arrears.validation.amountRequired' }),
      date: z.string().min(1, { error: 'arrears.validation.dateRequired' }),
      channel: z.enum(PROMISE_CHANNELS),
      notes: z.string().trim().max(500, { error: 'arrears.validation.tooLong' }),
    })
    .superRefine((v, ctx) => {
      const issue = (path: string, message: string) =>
        ctx.addIssue({ code: 'custom', path: [path], message })
      if (v.amount && !isAmount(v.amount, currency))
        issue('amount', 'arrears.validation.amountInvalid')
      if (v.date && v.date < today) issue('date', 'arrears.validation.datePast')
    }, always)
}
export type PromiseValues = z.infer<ReturnType<typeof promiseSchema>>

export function toPromisePayload(
  v: PromiseValues,
  ctx: { renterId: string; currency: string },
): CreatePromisePayload {
  return {
    renter_id: ctx.renterId,
    promised_amount: toMinor(v.amount, ctx.currency),
    currency: ctx.currency,
    promised_date: v.date,
    channel: v.channel,
    ...(v.notes ? { notes: v.notes } : {}),
  }
}
