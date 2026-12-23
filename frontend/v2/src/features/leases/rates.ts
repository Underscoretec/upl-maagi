import { z } from 'zod'

import { isApiError } from '@/lib/api'
import { parseAmount, toMinor, toTimestamp } from './create/schema'
import type { CommissionRulePayload } from './types'

// Rent withholding and the lease's commission rate. Messages are i18n keys.

const V = 'leases.form.validation'

export function withholdingSchema(leaseEnd: string) {
  return z
    .object({
      from: z.string().min(1, { error: 'leases.detail.withholding.fromRequired' }),
      to: z.string(),
    })
    .superRefine((v, ctx) => {
      if (v.from && v.from > leaseEnd)
        ctx.addIssue({
          code: 'custom',
          path: ['from'],
          message: 'leases.detail.withholding.afterEnd',
        })
      if (v.to && v.to < v.from)
        ctx.addIssue({
          code: 'custom',
          path: ['to'],
          message: 'leases.detail.withholding.endBeforeStart',
        })
    })
}

export const withholdingPayload = (v: { from: string; to: string }) => ({
  from: toTimestamp(v.from),
  ...(v.to ? { to: toTimestamp(v.to) } : {}),
})

export function withholdingErrorKey(error: unknown) {
  const E = 'leases.detail.withholding.errors'
  if (!isApiError(error)) return `${E}.generic`
  if (error.code === 'rental.lease.withholding_not_allowed') return `${E}.notAllowed`
  if (error.code === 'rental.lease.withholding_dates_invalid') return `${E}.dates`
  if (error.status === 403) return `${E}.forbidden`
  if (error.code === 'network_error') return `${E}.network`
  return `${E}.generic`
}

/** `startRequired`: a later rate needs a start day; the first may cover every period. */
export function commissionSchema(currency: string, startRequired: boolean) {
  return z
    .object({
      calc_type: z.enum(['percentage', 'fixed']),
      value: z.string(),
      from: z.string(),
    })
    .superRefine((v, ctx) => {
      const n = parseAmount(v.value)
      // 0 % is a real rate (no commission); a fixed amount must be above 0.
      const bad =
        v.calc_type === 'percentage' ? !(n >= 0 && n <= 100) : !(toMinor(v.value, currency) > 0)
      if (bad)
        ctx.addIssue({
          code: 'custom',
          path: ['value'],
          message: v.calc_type === 'percentage' ? `${V}.percent` : `${V}.amountInvalid`,
        })
      if (startRequired && !v.from)
        ctx.addIssue({
          code: 'custom',
          path: ['from'],
          message: 'leases.detail.commission.fromRequired',
        })
    })
}

export function commissionPayload(
  leaseId: string,
  currency: string,
  v: { calc_type: 'percentage' | 'fixed'; value: string; from: string },
): CommissionRulePayload {
  const target = {
    scope: 'lease' as const,
    scope_id: leaseId,
    kind: 'management' as const,
    ...(v.from ? { effective_from: toTimestamp(v.from) } : {}),
  }
  return v.calc_type === 'percentage'
    ? { ...target, calc_type: 'percentage', rate_percent: parseAmount(v.value) }
    : { ...target, calc_type: 'fixed', amount: { amount: toMinor(v.value, currency), currency } }
}

export function commissionErrorKey(error: unknown) {
  const E = 'leases.detail.commission.errors'
  if (!isApiError(error)) return `${E}.generic`
  if (error.code === 'COMMISSION_RULE_WINDOW_INVERTED') return `${E}.window`
  if (error.code === 'COMMISSION_RULE_NOT_FOUND') return `${E}.gone`
  if (error.status === 403) return `${E}.forbidden`
  if (error.code === 'network_error') return `${E}.network`
  return `${E}.generic`
}
