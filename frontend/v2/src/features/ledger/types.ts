import type { Money } from '@/lib/format'

/**
 * The ledger (old app: Finance → General ledger): what each renter owes, what
 * the agency holds for each owner, and the agency's own money. Read only, but
 * for a renter account's settlement. Money is in minor units.
 */

export const LEDGER_TABS = ['renter', 'owner', 'agency'] as const
export type LedgerTab = (typeof LEDGER_TABS)[number]
export type AccountType = 'renter' | 'owner'

export const RENTER_STATUSES = [
  'current',
  'in_arrears',
  'settling',
  'awaiting_payment',
  'awaiting_refund',
  'in_collections',
  'settled',
  'written_off',
] as const
export const OWNER_STATUSES = [
  'active',
  'pending_payout',
  'payout_processing',
  'overpaid',
  'suspended',
  'closed',
] as const
/** The categories the backend filters on (the old filter's list). */
export const CATEGORIES = [
  'rent_collection',
  'owner_period_payout',
  'owner_advance_disbursement',
  'owner_advance_recoupment',
  'agency_commission_earned',
  'agency_fee',
  'vendor_payment',
  'sales_commission',
  'renter_refund',
  'manual_adjustment',
] as const
export const ENTRY_TYPES = ['charge', 'payment', 'credit', 'debit', 'refund', 'write_off'] as const
export const SOURCE_TYPES = ['import_job', 'expense', 'rent_payment', 'manual', 'system'] as const

export interface RenterAccount {
  id: string
  renter_id: string
  renter_name?: string
  renter_salutation?: string
  renter_email?: string
  lease_id: string
  property_id: string
  owner_id: string
  status: string
  balance: Money
  currency: string
  security_deposit_held: Money
  settlement_due_date?: string
  opened_at: string
}

export interface OwnerAccount {
  id: string
  owner_id: string
  owner_name?: string
  owner_salutation?: string
  owner_email?: string
  status: string
  account_state?: string
  balance: Money
  currency: string
  commission_type?: string
  commission_rate: number
  tax_management?: string
  last_payout_date?: string
  opened_at: string
  /** On the list only. */
  has_no_managed_properties?: boolean
  /** On the list only: draft | active | dormant | inactive. */
  lifecycle?: string
}

export interface AccountsPage<T> {
  accounts: T[]
  total_count: number
  page: number
  page_size: number
  total_pages: number
}

export interface AccountStats {
  counts_by_status: Record<string, number>
  total_count: number
  total_outstanding?: Money
  total_owed?: Money
}

export interface TrustBreakdown {
  collected: Money
  paid_to_owners: Money
  other_paid_out: Money
  owners_in_credit: Money
  owners_owing: Money
  agency_earnings: Money
  renter_credit: Money
  deposits_held: Money
  other_held: Money
  owner_opening_balances: Money
  lent_to_owners: Money
  under_review: Money
  unexplained: Money
}

export interface AgencyStats {
  net_balance: Money
  trust_cash?: Money
  trust_breakdown?: TrustBreakdown
}

export interface CashFlowLine {
  category: string
  amount: Money
}

export interface PeriodSummary {
  commission_earned: Money
  fees_earned: Money
  operating_outflow: Money
  net_position: Money
  period_start: string
  period_end: string
  cash_flow?: {
    opening_cash: Money
    money_in: Money
    money_out: Money
    closing_cash: Money
    in_lines: CashFlowLine[]
    out_lines: CashFlowLine[]
  }
}

export interface LedgerEntry {
  id: string
  account_id: string
  account_type: string
  entry_type: string
  category?: string
  description: string
  amount: Money
  /** The account's balance after this entry. */
  balance: Money
  counterparty_account_id?: string
  counterparty_account_type?: string
  source_type?: string
  source_id?: string
  transaction_id?: string
  occurred_at: string
  posted_at?: string
  notes?: string
  metadata?: Record<string, unknown> | null
}

export interface CreditEntry {
  id: string
  amount: Money
  reason?: string
  created_at: string
}

export interface EntriesPage {
  entries: LedgerEntry[]
  total_count: number
  page: number
  page_size: number
  total_pages: number
  /** Renter accounts only. */
  credit_balance?: Money
  credit_entries?: CreditEntry[]
}

export interface TransactionLeg {
  id: string
  leg_index?: number
  account_type: string
  entry_type: string
  amount: Money
  description: string
  occurred_at: string
}

/** Filters on an account list (renters or owners). */
export interface AccountFilters {
  search: string
  status: string
  propertyCode: string
  renterCode: string
  from: string
  to: string
  amountMin?: number
  amountMax?: number
  page: number
  pageSize: number
}

/** Filters on ledger entries (the agency's, or one account's). */
export interface EntryFilters {
  from: string
  to: string
  category: string
  entryType: string
  sourceType: string
  search: string
  propertyCode: string
  counterparty: string
  amountMin?: number
  amountMax?: number
  page: number
  pageSize: number
}

export type SettlementAction =
  | { action: 'initiate-settlement'; settlement_due_date: string }
  | { action: 'complete-settlement' }
  | { action: 'escalate'; reason: string }
