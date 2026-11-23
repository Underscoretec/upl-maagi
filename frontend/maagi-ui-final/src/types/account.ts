/**
 * Account Ledger module types.
 * Aligned with backend /api/v1/accounts (financial.renter_accounts, financial.owner_accounts, financial.ledger_entries).
 * Backend Money.amount is always in minor units (int64): e.g. XOF whole units, USD cents.
 */

export interface Money {
  /** Amount in minor units (e.g. cents for USD, whole for XOF). */
  amount: number
  currency: string
}

/** Renter account status (state machine). */
export type RenterAccountStatus =
  | 'current'
  | 'in_arrears'
  | 'settling'
  | 'awaiting_payment'
  | 'awaiting_refund'
  | 'in_collections'
  | 'settled'
  | 'written_off'

/** Owner account status. */
export type OwnerAccountStatus =
  | 'active'
  | 'pending_payout'
  | 'payout_processing'
  | 'overpaid'
  | 'suspended'
  | 'closed'

/** Ledger account type. */
export type AccountType = 'renter' | 'owner' | 'agency'

/** Ledger entry type. */
export type LedgerEntryType =
  | 'charge'
  | 'payment'
  | 'credit'
  | 'debit'
  | 'refund'
  | 'write_off'

export interface RenterAccount {
  id: string
  tenant_id: string
  created_at: string
  updated_at: string
  renter_id: string
  renter_name?: string
  renter_email?: string
  renter_phone?: string
  lease_id: string
  property_id: string
  unit_id?: string
  owner_id: string
  engagement_id?: string
  status: RenterAccountStatus
  balance: Money
  currency: string
  security_deposit_held: Money
  settlement_due_date?: string
  settlement_invoice_id?: string
  opened_at: string
  closed_at?: string
  notes?: string
  version: number
}

export interface OwnerAccount {
  id: string
  tenant_id: string
  created_at: string
  updated_at: string
  owner_id: string
  owner_name?: string
  owner_email?: string
  owner_phone?: string
  status: OwnerAccountStatus
  balance: Money
  currency: string
  commission_type?: string
  commission_rate?: number
  payment_schedule_id?: string
  primary_bank_account_id?: string
  tax_management?: string
  last_statement_id?: string
  last_payout_date?: string
  opened_at: string
  closed_at?: string
  notes?: string
  version: number
}

export interface LedgerEntry {
  id: string
  tenant_id: string
  created_at: string
  updated_at: string
  account_id: string
  account_type: AccountType
  entry_type: LedgerEntryType
  category?: string
  description: string
  amount: Money
  balance: Money
  counterparty_account_id?: string
  counterparty_account_type?: AccountType
  source_type?: string
  source_id?: string
  transaction_id: string
  property_id?: string
  engagement_id?: string
  occurred_at: string
  posted_at: string
  posted_by?: string
  notes?: string
  version: number
}

/** List response for renter accounts. */
export interface RenterAccountsListResponse {
  accounts: RenterAccount[]
  total_count: number
  page: number
  page_size: number
  total_pages: number
}

/** List response for owner accounts. */
export interface OwnerAccountsListResponse {
  accounts: OwnerAccount[]
  total_count: number
  page: number
  page_size: number
  total_pages: number
}

/** Renter account stats. Backend: GET /api/v1/accounts/renters/stats */
export interface RenterAccountStats {
  counts_by_status: Record<RenterAccountStatus, number>
  total_outstanding: Money
  total_count?: number
}

/** Owner account stats. Backend: GET /api/v1/accounts/owners/stats */
export interface OwnerAccountStats {
  counts_by_status: Record<OwnerAccountStatus, number>
  total_owed: Money
  total_count?: number
}

/** Agency account (one per tenant). Backend: GET /api/v1/accounts/agency */
export type AgencyAccountStatus = 'active' | 'suspended' | 'closed'

export interface AgencyAccount {
  id: string
  tenant_id: string
  name: string
  status: AgencyAccountStatus
  balance: Money
  currency: string
  fiscal_year_start?: number
  opened_at: string
  closed_at?: string
  notes?: string
  created_at: string
  updated_at: string
}

/** Agency ledger list. Backend: GET /api/v1/accounts/agency/ledger (returns entries, total, page, limit) */
export interface AgencyLedgerListResponse {
  entries: LedgerEntry[]
  total: number
  page: number
  limit: number
}

/** Agency stats. Backend: GET /api/v1/accounts/agency/stats */
export interface AgencyStats {
  balance: Money
  total_income?: Money
  total_expense?: Money
  entry_count?: number
}

/** Post agency income request. Backend: POST /api/v1/accounts/agency/ledger/income */
export interface PostAgencyIncomeRequest {
  amount: number
  currency?: string
  category?: string
  description: string
  occurred_at?: string
  property_id?: string
  notes?: string
}

/** Post agency expense request. Backend: POST /api/v1/accounts/agency/ledger/expense */
export type PostAgencyExpenseRequest = PostAgencyIncomeRequest

/** Ledger entries list response. */
export interface LedgerEntriesListResponse {
  entries: LedgerEntry[]
  total_count: number
  page: number
  page_size: number
  total_pages: number
}

/** Create renter account request. Backend expects security_deposit in minor units (int64). */
export interface CreateRenterAccountRequest {
  renter_id: string
  lease_id: string
  property_id: string
  owner_id: string
  unit_id?: string
  /** Security deposit in minor units (e.g. cents for USD, whole for XOF). */
  security_deposit?: number
  currency?: string
  renter_name?: string
  renter_email?: string
  renter_phone?: string
}

/** Create owner account request. */
export interface CreateOwnerAccountRequest {
  owner_id: string
  currency?: string
  commission_type?: string
  commission_rate?: number
  owner_name?: string
  owner_email?: string
  owner_phone?: string
}

/** Initiate settlement request. */
export interface InitiateSettlementRequest {
  settlement_due_date: string
}

/** Write-off request. */
export interface WriteOffRequest {
  reason: string
}

/** Escalate request. */
export interface EscalateRequest {
  reason: string
}

/** Post charge/payment request. Backend expects amount in minor units (int64), occurred_at in RFC3339. */
export interface PostChargeRequest {
  /** Amount in minor units (e.g. cents for USD, whole for XOF). */
  amount: number
  currency: string
  category: string
  description: string
  /** ISO 8601 / RFC3339 (e.g. 2026-02-10T14:30:00Z). */
  occurred_at: string
  source_type?: string
  source_id?: string
  property_id?: string
  notes?: string
}

export type PostPaymentRequest = PostChargeRequest
