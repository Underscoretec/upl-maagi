import { z } from 'zod'

import { currencyDigits, fromMinorUnits } from '@/features/properties/create/units'
import { isApiError } from '@/lib/api'
import { parseAmount, toMinor, toTimestamp } from './create/schema'
import { LEASE_TYPES, type ApiLease, type LeaseChanges, type LeaseType } from './types'

const E = 'leases.detail.edit.errors'

/**
 * The API would let a signed or running lease be rewritten; a change to one
 * belongs in an amendment, so only an unsigned lease is editable.
 */
export const isEditable = (lease: Pick<ApiLease, 'status' | 'signed_date'>) =>
  (lease.status === 'draft' || lease.status === 'pending') && !lease.signed_date

/** A deposit that was waived or already settled is not an amount to edit. */
export const depositLocked = (lease: Pick<ApiLease, 'deposit_custody'>) =>
  lease.deposit_custody === 'previously_satisfied' ||
  lease.deposit_custody === 'no_deposit_required'

export function editValues(lease: ApiLease) {
  const major = (m: { amount: number; currency: string }) => fromMinorUnits(m.amount, m.currency)
  return {
    monthly_rent: major(lease.monthly_rent),
    security_deposit: major(lease.security_deposit),
    start_date: lease.start_date.slice(0, 10),
    end_date: lease.end_date.slice(0, 10),
    lease_type: (lease.lease_type ?? '') as string,
  }
}
export type EditValues = ReturnType<typeof editValues>

export function editSchema(currency: string, today: string) {
  const amount = (allowZero: boolean) =>
    z.string().refine(
      (text) => {
        const n = parseAmount(text)
        const scaled = n * 10 ** currencyDigits(currency)
        return (
          Number.isFinite(n) &&
          (allowZero ? n >= 0 : n > 0) &&
          Math.abs(scaled - Math.round(scaled)) < 1e-6
        )
      },
      { error: `${E}.amount` },
    )
  const day = z.string().regex(/^\d{4}-\d{2}-\d{2}$/, { error: `${E}.date` })
  return z
    .object({
      monthly_rent: amount(false),
      security_deposit: amount(true),
      start_date: day,
      end_date: day.refine((end) => end > today, { error: `${E}.endPast` }),
      // Older leases have none: it may stay that way.
      lease_type: z.enum(['', ...LEASE_TYPES], { error: `${E}.type` }),
    })
    .refine((v) => v.end_date > v.start_date, { path: ['end_date'], error: `${E}.endBeforeStart` })
}

/** Only what the user changed, so nothing else is written over. */
export function leaseChanges(before: EditValues, after: EditValues, currency: string) {
  const changes: LeaseChanges = {}
  const money = (text: string) => ({ amount: toMinor(text, currency), currency })
  for (const key of ['monthly_rent', 'security_deposit'] as const) {
    if (toMinor(after[key], currency) !== toMinor(before[key], currency))
      changes[key] = money(after[key])
  }
  for (const key of ['start_date', 'end_date'] as const) {
    if (after[key] !== before[key]) changes[key] = toTimestamp(after[key])
  }
  if (after.lease_type && after.lease_type !== before.lease_type)
    changes.lease_type = after.lease_type as LeaseType
  return changes
}

/** The lease was signed while the form was open. */
export class NotEditableError extends Error {}

export function editErrorKey(error: unknown): string {
  if (error instanceof NotEditableError) return `${E}.locked`
  if (!isApiError(error)) return `${E}.generic`
  if (error.status === 400) return `${E}.rejected`
  if (error.status === 403) return `${E}.forbidden`
  if (error.code === 'network_error') return `${E}.network`
  return `${E}.generic`
}
