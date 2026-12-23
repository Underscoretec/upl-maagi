import { z } from 'zod'

import { isApiError } from '@/lib/api'
import { parseAmount, toMinor } from './create/schema'
import { AMENDMENT_TYPES, type ApiLease, type CreateAmendmentPayload } from './types'

const E = 'leases.detail.amendments.errors'
const day = (value: string) => value.slice(0, 10)
const isDay = (value: string) => /^\d{4}-\d{2}-\d{2}$/.test(value)

export const isPending = (status: string) => status === 'draft' || status === 'pending_approval'

export const amendmentSchema = (lease: ApiLease) =>
  z
    .object({
      amendment_type: z.enum(AMENDMENT_TYPES),
      new_rent: z.string(),
      new_end_date: z.string(),
      effective_date: z.string(),
      description: z
        .string()
        .trim()
        .min(1, { error: `${E}.required` })
        .max(500, { error: `${E}.tooLong` }),
    })
    .superRefine((v, ctx) => {
      const fail = (path: string, key: string) =>
        ctx.addIssue({ code: 'custom', path: [path], message: `${E}.${key}` })
      if (v.amendment_type === 'rent_change') {
        const amount = parseAmount(v.new_rent)
        const { currency, amount: current } = lease.monthly_rent
        if (!Number.isFinite(amount) || amount <= 0) fail('new_rent', 'amount')
        else if (toMinor(v.new_rent, currency) === current) fail('new_rent', 'sameRent')
      } else if (!isDay(v.new_end_date)) fail('new_end_date', 'date')
      else if (v.new_end_date <= day(lease.end_date)) fail('new_end_date', 'notLater')
      if (!isDay(v.effective_date)) fail('effective_date', 'date')
      else if (v.effective_date < day(lease.start_date) || v.effective_date > day(lease.end_date))
        fail('effective_date', 'effective')
    })

export type AmendmentValues = z.input<ReturnType<typeof amendmentSchema>>

export function toAmendmentPayload(v: AmendmentValues, currency: string): CreateAmendmentPayload {
  return {
    amendment_type: v.amendment_type,
    effective_date: v.effective_date,
    description: v.description.trim(),
    ...(v.amendment_type === 'rent_change'
      ? { new_rent: { amount: toMinor(v.new_rent, currency), currency } }
      : { new_end_date: v.new_end_date }),
  }
}

export function amendmentErrorKey(error: unknown): string {
  if (!isApiError(error)) return `${E}.generic`
  // 400: the lease is no longer active. 404: gone.
  if (error.status === 400 || error.status === 404) return `${E}.changed`
  if (error.status === 403) return `${E}.forbidden`
  if (error.code === 'network_error') return `${E}.network`
  return `${E}.generic`
}
