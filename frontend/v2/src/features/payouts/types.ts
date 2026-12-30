/**
 * Finance → Payouts (the old app's Payment Center). Shapes as the API sends
 * them: every amount is an integer in minor units of its `currency`.
 *
 * Backend: internal/modules/financial/application/services/owner_funds_service.go,
 * presentation/dto/disbursement_dto.go, presentation/dto/party_account_dto.go.
 */

import type { ApiDisbursementDetail } from '@/features/owners/types'

/* ---------------- owner funds (GET /accounts/owners/funds[/{owner_id}]) ---------------- */

export const OWNER_FUNDS_STATUSES = [
  'ready',
  'in_progress',
  'waiting_clearance',
  'owes_agency',
  'nothing_to_pay',
] as const
export type OwnerFundsStatus = (typeof OWNER_FUNDS_STATUSES)[number]

/** One owner's funds: from what was brought forward to what can be paid out now. */
export interface OwnerFundsRow {
  owner_id: string
  account_id: string
  owner_name: string
  /** The owner's title code (mr, mrs…); none for a company. */
  owner_salutation?: string
  owner_code: string
  currency: string
  has_primary_bank: boolean
  period_start: string
  brought_forward: number
  /** Gross: owner share + agency commission, and rent paid from renter credit. */
  collected: number
  commission: number
  /** Taken off in the period: commission, expenses, advances recovered, disbursements. */
  deductions: number
  /** Credits in the period other than rent. */
  adjustments: number
  property_count: number
  balance: number
  /** Disbursements created, not yet sent. */
  in_progress: number
  /** Renter payments waiting to clear; not in the balance. */
  not_cleared: number
  /** Owed under an approved recovery plan, instalments not yet due. */
  deferred: number
  tax_reserved?: number
  available: number
  status: OwnerFundsStatus | string
}

export interface OwnerFundsTotals {
  currency: string
  available: number
  owners_ready: number
  in_progress: number
  owners_in_flight: number
  not_cleared: number
  owed_by_owners: number
  owners_owing: number
}

export interface OwnerFundsList {
  as_of: string
  totals: OwnerFundsTotals
  owners: OwnerFundsRow[] | null
}

export const FUNDS_LINE_KINDS = [
  'collection',
  'expense',
  'advance_recovery',
  'disbursement',
  'adjustment',
] as const

export interface OwnerFundsLine {
  id: string
  kind: string
  occurred_at: string
  category: string
  description: string
  /** Signed effect on the owner's balance. */
  amount: number
  /** Collections: what the renter paid. */
  gross: number
  /** Collections: the agency's commission. */
  commission: number
  rent_period_start?: string | null
  renter_name?: string
  renter_salutation?: string
  property_title?: string
  unit_number?: string
  method?: string
  received_on?: string | null
}

export interface OwnerFundsOpenDisbursement {
  id: string
  created_at: string
  status: string
  method: string
  remaining: number
}

export interface OwnerFundsUnclearedPayment {
  id: string
  payment_date?: string | null
  method: string
  amount: number
  renter_name?: string
  renter_salutation?: string
  property_title?: string
  unit_number?: string
  rent_period_start?: string | null
}

/** GET /accounts/owners/funds/{owner_id}: one owner's sheet. */
export interface OwnerFundsDetail {
  as_of: string
  summary: OwnerFundsRow
  lines: OwnerFundsLine[] | null
  open_disbursements: OwnerFundsOpenDisbursement[] | null
  uncleared_payments: OwnerFundsUnclearedPayment[] | null
  /** Money on the account the listed movements do not explain. */
  unexplained: number
}

/* ---------------- disbursements ---------------- */

export const PAYEE_TYPES = ['owner', 'vendor', 'renter', 'tax_authority', 'other'] as const
export type PayeeType = (typeof PAYEE_TYPES)[number]

/** financial.disbursement.method (the migration's CHECK constraint). */
export const DISBURSEMENT_METHODS = [
  'bank_transfer',
  'mobile_money',
  'cash',
  'check',
  'wire_swift',
  'other',
] as const
export type DisbursementMethod = (typeof DISBURSEMENT_METHODS)[number]

export interface MoneyAmount {
  amount: number
  currency: string
}

/** POST /disbursements → 201: a draft. */
export interface CreateDisbursementPayload {
  payee_type: PayeeType
  payee_id: string
  amount: MoneyAmount
  method: DisbursementMethod
  destination_id?: string | null
  notes?: string
  /** The name of a payee with no record (tax authority, other). */
  payee_name_hint?: string
  /** A vendor payment: the approved bills it pays; the amount is their total. */
  bill_ids?: string[]
}

/** DisbursementResponse: the fields this page reads. */
export interface ApiDisbursement {
  id: string
  payee_type: string
  payee_id: string
  amount: MoneyAmount
  method: string
  status: string
  created_at: string
}

/* ---------------- payment batches (POST /payment-batches) ---------------- */

/** The methods a batch row may use (disbursement_batch_service.go). */
export const BATCH_METHODS = ['bank_transfer', 'mobile_money', 'cash', 'check'] as const
export type BatchMethod = (typeof BATCH_METHODS)[number]

export interface CreateBatchRow {
  owner_id: string
  /** Minor units. */
  amount: number
  /** The part of `amount` above the owner's available funds: an agency advance (minor units). */
  advance: number
  method: BatchMethod
}

export interface CreateBatchPayload {
  notes: string
  rows: CreateBatchRow[]
}

export interface ApiBatchRow {
  id: string
  owner_id: string
  owner_name: string
  owner_salutation?: string
  currency: string
  amount: number
  from_funds: number
  advance: number
  method: string
  state: 'prepared' | 'failed' | string
  error_code?: string
  disbursement_id?: string | null
  disbursement_status?: string
  advance_id?: string | null
  advance_status?: string
  /** The account the payment goes to: a label, never an account number. */
  destination_label?: string
}

/** Worked out by the server from the rows' disbursements and advances. */
export const BATCH_STATUSES = [
  'awaiting_approval',
  'ready',
  'sending',
  'completed',
  'cancelled',
  'failed',
] as const
export type BatchStatus = (typeof BATCH_STATUSES)[number]

/** GET /payment-batches, GET /payment-batches/{id}: amounts in minor units. */
export interface ApiBatch {
  id: string
  /** For example B20261207-01. */
  reference: string
  notes: string
  created_at: string
  created_by_name?: string
  status: BatchStatus | string
  /** A row failed, an advance was rejected or a disbursement was cancelled. */
  has_issues?: boolean
  currency: string
  total: number
  from_funds_total: number
  advance_total: number
  rows_total: number
  rows_failed: number
  rows_awaiting_approval: number
  rows_advance_rejected?: number
  rows_paid?: number
  rows_stopped?: number
  /** Filled on the detail read and on creation. */
  rows?: ApiBatchRow[] | null
}

/** PATCH /payment-batches/{id} on a batch with a funding plan. */
export type BatchAction =
  | { action: 'request_signature'; row_ids?: string[] }
  | { action: 'mark_sent'; reference: string; row_ids?: string[] }

/** A row an action could not move, and why (signature_needed, advance_awaiting_approval…). */
export interface BatchRowIssue {
  row_id: string
  owner_name: string
  owner_salutation?: string | null
  code: string
}

export interface BatchActionResult {
  batch: ApiBatch
  /** How many rows the action moved. */
  done: number
  not_done: BatchRowIssue[] | null
}

/** GET /accounts/agency/funds: what the agency can lend as advances. */
export interface AgencyFunds {
  currency: string
  agency_funds: number
  advances_outstanding: number
  approved_unpaid: number
  available: number
  awaiting_approval: number
}

/* ---------------- payment destinations ---------------- */

export const DESTINATION_KINDS = [
  'bank_transfer',
  'mobile_money',
  'cash_pickup',
  'check_to_payee',
  'wire_swift',
  'other',
] as const
export type DestinationKind = (typeof DESTINATION_KINDS)[number]

export const MOBILE_MONEY_PROVIDERS = ['wave', 'orange', 'mtn', 'moov', 'other'] as const

/** PartyAccountResponse: numbers in `details` come masked ("••••0008"). */
export interface PaymentDestination {
  id: string
  payee_type: string
  payee_id: string
  payee_name?: string
  kind: DestinationKind | string
  label: string
  is_primary: boolean
  verified: boolean
  active: boolean
  details?: Record<string, unknown>
  number_changed_at?: string
}

/** POST /payment-destinations (CreatePartyAccountRequest). */
export interface CreateDestinationPayload {
  payee_type: PayeeType
  payee_id: string
  payee_name: string
  destination_kind: DestinationKind
  display_label: string
  is_primary: boolean
  details: Record<string, string>
}

/* ---------------- payees of the other kinds ---------------- */

/** An approved bill (GET /expenses?status=approved), the fields a vendor payment reads. */
export interface ApprovedBill {
  id: string
  reference?: string
  description: string
  total_amount: MoneyAmount
  vendor_id?: string | null
  vendor_name?: string
  recipient_name?: string
  due_date?: string | null
  bearer_type?: string
  funded_by?: string
  /** The disbursement under way that pays it, if any. */
  payment_in_progress?: { disbursement_id: string; disbursement_status: string } | null
}

export interface ApiVendor {
  id: string
  display_name: string
  status?: string
}

export interface ApiRenterOption {
  id: string
  renter_code?: string | null
  full_name?: string
  first_name?: string | null
  last_name?: string | null
  company_name?: string | null
}

/* ---------------- Payables (GET /disbursements, /disbursements/kpis) ---------------- */

/** The statuses still to be paid (Payables) and the finished ones (History), as the old app splits them. */
export const PAYABLE_STATUSES = ['draft', 'pending_signature', 'deposited'] as const
export type PayableStatus = (typeof PAYABLE_STATUSES)[number]
export const HISTORY_STATUSES = ['confirmed', 'cancelled', 'failed'] as const

/** Where a disbursement's money comes from (DisbursementFunding.source). */
export const FUNDING_SOURCES = ['owner_funds', 'agency_funds', 'deposit', 'tax_withheld'] as const

/** DisbursementResponse, as the Payables list and drawer read it. */
export interface ApiDisbursementRow extends Omit<ApiDisbursementDetail, 'funding'> {
  /** The payee as it was when the disbursement was made: name, display_name, first_name, code. */
  payee_snapshot?: Record<string, unknown> | null
  payee_salutation?: string
  /** Minor units for `advance`. Null batch_id: not part of a batch. */
  funding?: {
    source: string
    advance: number
    advance_status?: string
    batch_id?: string | null
    batch_reference?: string
  } | null
  /** The vendor bills it pays. */
  bills?: DisbursementBillLine[] | null
  updated_at?: string
}

export interface DisbursementBillLine {
  expense_id: string
  reference: string
  description: string
  amount: number
  currency: string
  expense_status: string
  released: boolean
}

/** GET /disbursements: the page, with the total of every matching row. */
export interface DisbursementPage {
  items: ApiDisbursementRow[]
  total: number
  page: number
  page_size: number
  total_pages: number
  has_next: boolean
  has_previous: boolean
  amount_total: number
  currency?: string
}

export interface DisbursementListFilters {
  statuses: readonly string[]
  payeeType?: PayeeType | ''
  q?: string
  /** History: the day the money left or the payment was stopped, YYYY-MM-DD (inclusive). */
  paidFrom?: string
  paidTo?: string
  page: number
  pageSize: number
}

/** GET /disbursements/kpis (DisbursementKPIResponse): totals in minor units. */
export interface DisbursementKpis {
  pending_signature_count: number
  pending_signature_total: number
  pending_deposit_count: number
  pending_deposit_total: number
  pending_confirmation_count: number
  pending_confirmation_total: number
  due_within_7d_count: number
  due_within_7d_total: number
  currency: string
}

/** PATCH /expenses/{id} {action: 'mark-paid'}: a bill paid outside a disbursement. */
export interface MarkBillPaidPayload {
  /** RFC3339. */
  paidAt: string
  channel?: string
  channelDetail?: string
  reference?: string
}

/* ---------------- Approvals and exceptions ---------------- */

/** GET /payment-exceptions: the kinds of item the queue holds (payment_exception_service.go). */
export const EXCEPTION_KINDS = [
  'advance_approval',
  'recovery_plan',
  'signature',
  'missing_bank',
  'failed_payment',
  'statement_line',
  'owes_agency',
  'waiting_clearance',
  // An owner's payouts are held (a succession not cleared yet); entity_id is the owner.
  'payout_held',
] as const
export type ExceptionKind = (typeof EXCEPTION_KINDS)[number]

/** Approvals and exceptions need someone; monitoring items are watched, not worked. */
export const EXCEPTION_GROUPS = ['approval', 'exception', 'monitoring'] as const
export type ExceptionGroup = (typeof EXCEPTION_GROUPS)[number]

/** One item of the queue. Its key is "<kind>:<entity_id>"; amounts in minor units. */
export interface ApiException {
  key: string
  kind: ExceptionKind
  group: ExceptionGroup
  /** The advance, plan, disbursement, statement line… the item is about. */
  entity_id: string
  payee_type: string
  payee_id: string
  payee_name: string
  payee_salutation?: string
  amount: number
  currency: string
  since: string | null
  reference: string
  batch_id: string | null
  /** Why it is here: a failure reason, a plan's instalment count, a statement line's review reason. */
  detail: string
  /** A statement line's text and the cost category the import suggested. */
  description?: string
  category?: string
  assignee_id: string | null
  assignee_name: string
  note: string
  note_by: string
  note_at: string | null
  /** Set on closed items only. */
  resolution?: '' | 'resolved' | 'dismissed'
  resolved_by?: string
  resolved_at?: string | null
}

/** The queue with its counts (every kind, whatever the filter). */
export interface ExceptionList {
  items: ApiException[]
  counts: Partial<Record<ExceptionKind, number>>
  group_counts: Partial<Record<ExceptionGroup, number>>
  total: number
  /** Items that need someone (approvals and exceptions). */
  action_total: number
  /** What owners owe the agency, minor units of `currency`. */
  owed_total: number
  currency: string
  /** Resolved and dismissed items, counted apart. */
  closed_total: number
}

/** PATCH /payment-exceptions/{key}: who handles it, its note, closing and reopening it. */
export type ExceptionAction =
  | { action: 'assign'; assignee_id: string }
  | { action: 'unassign' }
  | { action: 'note'; note: string }
  | { action: 'resolve' }
  | { action: 'dismiss' }
  | { action: 'reopen' }

/** An agency team member, for "assign to". */
export interface TeamMember {
  id: string
  name: string
}

/* ---------------- Statement lines to sort out ---------------- */

/** What an imported statement line was (PATCH /financial/review-items/{id} {action: decide}). */
export const REVIEW_OUTCOMES = [
  'owner_cost',
  'agency_cost',
  'owner_advance',
  'owner_payout',
  'settled_before_go_live',
  'duplicate',
] as const
export type ReviewOutcome = (typeof REVIEW_OUTCOMES)[number]

/** The outcomes that belong to an owner, and those that are an expense. */
export const reviewNeedsOwner = (o: string) =>
  o === 'owner_cost' || o === 'owner_advance' || o === 'owner_payout'
export const reviewIsCost = (o: string) => o === 'owner_cost' || o === 'agency_cost'

/** The property expense categories the old app offers for a sorted-out line (expense_category.go). */
export const REVIEW_CATEGORIES = [
  'repair',
  'maintenance',
  'cleaning',
  'security',
  'gardening',
  'utilities',
  'insurance',
  'property_tax',
  'land_tax',
  'hoa_fees',
  'professional_legal',
  'other',
] as const

/** How the owner was paid, for a line that was a payout (disbursement.go). */
export const REVIEW_PAYOUT_METHODS = [
  'mobile_money',
  'bank_transfer',
  'cash',
  'check',
  'other',
] as const

export interface DecideReviewPayload {
  outcome: ReviewOutcome
  owner_id?: string
  category?: string
  method?: string
  note?: string
}

/* ---------------- History ---------------- */

export type HistoryStatus = (typeof HISTORY_STATUSES)[number]

/** A supplier bill paid outside a disbursement (GET /expenses?status=paid). */
export interface PaidBill extends ApprovedBill {
  paid_date?: string | null
}

/** GET /expenses?status=paid: one page, with the total of every bill paid in the period. */
export interface PaidBillPage {
  items: PaidBill[]
  total: number
  page: number
  page_size: number
  total_pages: number
  amount_total?: number
  currency?: string
}

export interface PaidBillFilters {
  paidFrom?: string
  paidTo?: string
  page: number
  pageSize: number
}
