import { z } from 'zod'

import { isAmount } from '@/features/leases/create/schema'

/** Approve a request: everything is optional, as in the old app. */
export function approveSchema(currency: string) {
  return z.object({
    notes: z.string().trim().max(1000, { error: 'maintenance.requests.approve.notesTooLong' }),
    estimated_cost: z
      .string()
      .trim()
      .refine((value) => !value || isAmount(value, currency, true), {
        error: 'maintenance.requests.approve.costInvalid',
      }),
    /** '' keeps the priority the request has. */
    priority: z.string(),
  })
}
export type ApproveValues = z.infer<ReturnType<typeof approveSchema>>

/** Why a request is held, rejected or cancelled; the other changes take nothing. */
export function actionSchema(needsReason: boolean) {
  return z.object({
    reason: z
      .string()
      .trim()
      .min(needsReason ? 1 : 0, { error: 'maintenance.requests.action.reasonRequired' })
      .max(500, { error: 'maintenance.requests.action.reasonTooLong' }),
  })
}
export type ActionValues = z.infer<ReturnType<typeof actionSchema>>

export function completeSchema(currency: string) {
  return z.object({
    notes: z
      .string()
      .trim()
      .min(1, { error: 'maintenance.requests.complete.notesRequired' })
      .max(2000, { error: 'maintenance.requests.create.tooLong' }),
    actual_cost: z
      .string()
      .trim()
      .refine((value) => !value || isAmount(value, currency, true), {
        error: 'maintenance.requests.approve.costInvalid',
      }),
  })
}
export type CompleteValues = z.infer<ReturnType<typeof completeSchema>>

export const assignSchema = z.object({
  contractor_id: z.string().min(1, { error: 'maintenance.requests.assign.required' }),
  notes: z.string().trim().max(1000, { error: 'maintenance.requests.create.tooLong' }),
})
export type AssignValues = z.infer<typeof assignSchema>
