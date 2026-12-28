import type { ExpenseBearerType, ExpenseCategory, ExpenseStatus } from '@/features/owners/types'

import type { ApiExpense } from '@/features/owners/types'

/** Who bears an expense. A renter is picked through their lease. */
export const FINANCE_BEARER_TYPES = ['owner', 'renter', 'agency', 'passthrough'] as const
export type FinanceBearerType = (typeof FINANCE_BEARER_TYPES)[number]

/** What the Finance list asks the SERVER to filter by. */
export interface ExpenseListFilters {
  page: number
  pageSize: number
  status?: ExpenseStatus
  category?: ExpenseCategory
  bearerType?: ExpenseBearerType
  /** YYYY-MM-DD */
  incurredFrom?: string
  incurredTo?: string
  search?: string
}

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

/** Who was paid (statement-line attributes). */
export const RECIPIENT_TYPES = ['owner', 'third_party', 'vendor', 'renter'] as const
export type RecipientType = (typeof RECIPIENT_TYPES)[number]

/** Owner-share bearers take owner-share purposes and a funding source. */
export const isOwnerShare = (bearer: string) => bearer === 'owner' || bearer === 'passthrough'

/** POST /expenses as the form builds it: money in MAJOR units (1200.5). */
export interface CreateExpensePayload {
  bearerType: FinanceBearerType
  /** The owner (owner, passthrough) or the renter; never sent for agency. */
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
  unitId?: string
  /** A renter's expense is booked on their lease. */
  leaseId?: string
  vendorId?: string
  purpose?: string
  fundedBy?: string
  channel?: string
  channelDetail?: string
  paymentReference?: string
  recipientType?: string
  recipientName?: string
}

export type CreatedExpense = ApiExpense

/** GET /expenses/{id}: with the vendor payment under way that pays the bill, if any. */
export interface ExpenseDetail extends ApiExpense {
  payment_in_progress?: { disbursement_id: string; disbursement_status: string } | null
}

/** A state change asked for on the detail page (PATCH /expenses/{id}). */
export type ExpenseChange =
  | { action: 'submit' | 'approve' }
  | { action: 'reject' | 'void'; reason: string }
  | {
      action: 'mark-paid'
      paidAt: string
      channel: string
      channelDetail: string
      reference: string
    }
