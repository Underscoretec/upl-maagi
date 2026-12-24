import { z } from 'zod'

import { isApiError } from '@/lib/api'
import type { BulkLeaseAction } from './api'
import { toTimestamp } from './create/schema'

const E = 'leases.bulk.errors'

export function bulkSchema(status: BulkLeaseAction['status'], today: string) {
  const reason = z
    .string()
    .trim()
    .max(500, { error: `${E}.tooLong` })
  return z.object({
    reason: status === 'active' ? reason : reason.min(1, { error: `${E}.required` }),
    // The API refuses a termination date that has started already.
    termination_date:
      status === 'terminated'
        ? z.string().refine((day) => day > today, { error: `${E}.future` })
        : z.string(),
    notice_days: z.string().regex(/^\d{1,4}$/, { error: `${E}.days` }),
  })
}

export function toBulkAction(
  status: BulkLeaseAction['status'],
  v: { reason: string; termination_date: string; notice_days: string },
): BulkLeaseAction {
  if (status === 'active') return { status }
  if (status === 'cancelled') return { status, reason: v.reason }
  return {
    status,
    reason: v.reason,
    termination_date: toTimestamp(v.termination_date),
    notice_days: Number(v.notice_days),
  }
}

export function bulkErrorKey(error: unknown): string {
  if (!isApiError(error)) return `${E}.generic`
  if (error.code === 'LEASE_BULK_ALL_FAILED') return 'leases.bulk.none'
  if (error.status === 403) return `${E}.forbidden`
  if (error.code === 'network_error') return `${E}.network`
  return `${E}.generic`
}
