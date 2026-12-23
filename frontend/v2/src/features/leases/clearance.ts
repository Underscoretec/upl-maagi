import { z } from 'zod'

import { isApiError } from '@/lib/api'

const E = 'leases.detail.clearance.errors'
const text = (max: number) =>
  z
    .string()
    .trim()
    .max(max, { error: `${E}.tooLong` })

/** A reason is asked for a reversal only; the rest is optional. */
export const clearanceSchema = (action: 'clear' | 'reverse') =>
  z.object({
    reference: text(100),
    notes: text(500),
    reason: action === 'reverse' ? text(500).min(1, { error: `${E}.reasonRequired` }) : z.string(),
  })

const CHANGED = ['payment_not_pending_clearance', 'post_clearance_reversal_unsupported']

export function clearanceErrorKey(error: unknown): string {
  if (!isApiError(error)) return `${E}.generic`
  if (error.status === 404 || CHANGED.includes(error.code)) return `${E}.changed`
  if (error.status === 403) return `${E}.forbidden`
  if (error.code === 'network_error') return `${E}.network`
  return `${E}.generic`
}
