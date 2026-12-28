import { z } from 'zod'

/** Starting a renter's settlement: the day it is due (old app: the date asked for). */
export const initiateSchema = z.object({
  dueDate: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, { error: 'ledger.validation.dueDateRequired' }),
})
export type InitiateValues = z.infer<typeof initiateSchema>

/** Sending a renter to collections: why, required as in the old app. */
export const escalateSchema = z.object({
  reason: z
    .string()
    .trim()
    .min(1, { error: 'ledger.validation.reasonRequired' })
    .max(500, { error: 'ledger.validation.reasonTooLong' }),
})
export type EscalateValues = z.infer<typeof escalateSchema>
