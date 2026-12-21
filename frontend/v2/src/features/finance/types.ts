import type { ApiExpense } from '@/features/owners/types'

/**
 * Who bears an expense, as the Finance form offers it. The backend also knows
 * `renter`, left out until the app can pick a renter (no renters list yet).
 */
export const FINANCE_BEARER_TYPES = ['owner', 'agency', 'passthrough'] as const
export type FinanceBearerType = (typeof FINANCE_BEARER_TYPES)[number]

/** LinePurpose (financial/domain/statement_line_attributes.go), by whose share it is. */
export const OWNER_SHARE_PURPOSES = [
  'owner_cost',
  'paid_on_owner_behalf',
  'renter_refund',
  'reserve_held',
  'rent_received_by_owner',
] as const
export const AGENCY_PURPOSES = ['agency_cost'] as const

/** FundedBy: only owner-share expenses (owner, passthrough) have one. */
export const FUNDING_SOURCES = ['owner_funds', 'agency_advance', 'agency_loan'] as const

/** Owner-share bearers take owner-share purposes and a funding source. */
export const isOwnerShare = (bearer: string) => bearer === 'owner' || bearer === 'passthrough'

/** POST /expenses as the form builds it: money in MAJOR units (1200.5). */
export interface CreateExpensePayload {
  bearerType: FinanceBearerType
  /** Required for owner and passthrough, never sent for agency. */
  bearerId?: string
  category: string
  subcategory?: string
  description: string
  reference?: string
  amount: number
  currency: string
  taxAmount?: number
  /** YYYY-MM-DD */
  incurredDate: string
  dueDate?: string
  propertyId?: string
  purpose?: string
  fundedBy?: string
}

export type CreatedExpense = ApiExpense
