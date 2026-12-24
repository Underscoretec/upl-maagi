import { isApiError } from '@/lib/api'
import {
  keepSavedTerms,
  toCreateLeasePayload,
  type FirstPaymentDefaults,
  type LeaseFormValues,
} from './create/schema'
import type { ApiLease, LeaseChanges } from './types'

const E = 'leases.detail.edit.errors'

/** A deposit that was waived or already settled is not an amount to edit. */
export const depositLocked = (lease: Pick<ApiLease, 'deposit_custody'>) =>
  lease.deposit_custody === 'previously_satisfied' ||
  lease.deposit_custody === 'no_deposit_required'

/** What PATCH /leases/:id takes of the form. Place and renter are fixed. */
const EDITABLE = [
  'monthly_rent',
  'security_deposit',
  'deposit_custody',
  'start_date',
  'end_date',
  'lease_type',
  'composition_choice',
  'lease_terms',
  'rental_conditions',
  'settings',
] as const

/**
 * Only what the user changed, so nothing else is written over: the form as it
 * opened and as it is now are built into bodies the same way and compared.
 */
export function leaseChanges(
  before: LeaseFormValues,
  after: LeaseFormValues,
  lease: ApiLease,
  currency: string,
  defaults: FirstPaymentDefaults,
): LeaseChanges {
  const body = (v: LeaseFormValues) =>
    keepSavedTerms(toCreateLeasePayload(v, currency, defaults, false), v, currency, lease)
  const was = body(before)
  const now = body(after)
  const changes: Record<string, unknown> = {}
  for (const key of EDITABLE) {
    if (JSON.stringify(now[key]) !== JSON.stringify(was[key]) && now[key] !== undefined)
      changes[key] = now[key]
  }
  // Left out of a new lease's body, but an edit back to it must be said.
  if (was.composition_choice && !now.composition_choice)
    changes.composition_choice = 'enregistrement'
  if (depositLocked(lease)) {
    delete changes.security_deposit
    delete changes.deposit_custody
  }
  return changes as LeaseChanges
}

export function editErrorKey(error: unknown): string {
  if (!isApiError(error)) return `${E}.generic`
  if (error.status === 400) return `${E}.rejected`
  if (error.status === 403) return `${E}.forbidden`
  if (error.code === 'network_error') return `${E}.network`
  return `${E}.generic`
}
