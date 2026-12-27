/**
 * Owner statements for agency staff (Finance › Statements): the month's
 * overview of every active owner, generating, reviewing and sending. Backend:
 * internal/modules/owner (owner_statement_*.go); every call needs
 * agency_financials:view. Money is `{amount (minor units), currency}`.
 */

export interface StatementMoney {
  amount: number
  currency: string
}

/** Why a generated statement was held for review (owner_statement_review_rules.go). */
export const REVIEW_REASON_CODES = [
  'owner_owes_agency',
  'net_change',
  'held_lines',
  'advance_or_adjustment',
  'no_rent',
  'review_all',
  'amendment',
] as const
export type ReviewReasonCode = (typeof REVIEW_REASON_CODES)[number]

export interface ReviewReason {
  /** One of REVIEW_REASON_CODES; an unknown code is shown as a generic reason. */
  code: string
  /** net_change: the signed change vs last month, in %. */
  percent?: number
  /** held_lines / advance_or_adjustment. */
  count?: number
  /** amendment: why the sent statement was corrected, and its number. */
  note?: string
  replaces?: string
}

/**
 * Backend statuses: draft → pending_review → finalized → sent; also reopened,
 * discarded and superseded (never listed in the month), and older viewed/paid.
 */
export type StatementStatus =
  'draft' | 'pending_review' | 'reopened' | 'finalized' | 'sent' | 'viewed' | 'paid' | (string & {})

/** The month's statement of one owner (Go OwnerMonthStatement). */
export interface OwnerMonthStatement {
  id: string
  statement_number: string
  status: StatementStatus
  gross_rental_income: StatementMoney
  net_amount: StatementMoney
  review_reasons: ReviewReason[] | null
  sent_at?: string
}

/** One active owner in the month overview (Go OwnerMonthRow). */
export interface OwnerMonthRow {
  owner_id: string
  owner_name: string
  /** The title code of an owner who is a person; absent otherwise. */
  salutation?: string
  /** Empty when the owner has no code. */
  owner_code: string
  has_email: boolean
  statement: OwnerMonthStatement | null
}

/** GET /owners/statements?period=YYYY-MM. */
export interface OwnerMonthOverview {
  period: string
  owners: OwnerMonthRow[] | null
}

/** What an owner's statement for the month would show, computed now. */
export interface OwnerMonthEstimate {
  gross_rental_income: StatementMoney
  net_amount: StatementMoney
}

/** POST /owners/statements: one generation run. */
export interface GenerateMonthRun {
  generated: number
  ready_to_send: number
  needs_review: number
  /** Owners that already had a statement for the month. */
  skipped: number
  failed: number
}

/** POST /owners/statements/deliveries: one "send the ready ones" run. */
export interface SendMonthRun {
  sent: number
  no_email: number
  failed: number
}

/** A period as inclusive days, YYYY-MM-DD. */
export interface DayRange {
  start: string
  end: string
}

/** GET /owners/{id}/statements/preview: what the statement would say (only what is shown). */
export interface StatementPreview {
  currency: string
  totals: {
    gross_rental_income: StatementMoney
    agency_commission: StatementMoney
    total_expenses: StatementMoney
    net_amount: StatementMoney
  }
}

/** Where a row stands for the month: the four cards of the page. */
export const STATEMENT_BUCKETS = ['none', 'review', 'ready', 'sent'] as const
export type StatementBucket = (typeof STATEMENT_BUCKETS)[number]

/** A row action of the month table. */
export type StatementAction =
  | 'preview'
  | 'generate'
  | 'openReview'
  | 'approve'
  | 'send'
  | 'pdf'
  | 'backToReview'
  | 'amend'
  | 'review'

/** An action of the review page (one statement). */
export type ReviewAction =
  | 'openReview'
  | 'refresh'
  | 'approve'
  | 'discard'
  | 'send'
  | 'markSent'
  | 'backToReview'
  | 'amend'
  | 'pdf'

/** The statement's period (Go StatementPeriod), UTC. */
export interface StatementPeriod {
  start_date: string
  end_date: string
}

/** Rent of one renter in the period. Computed when the statement is read: its id changes each time. */
export interface StatementRentLine {
  id: string
  property_id?: string
  property_address: string
  rent_period?: string
  renter_name?: string
  monthly_rent: StatementMoney
  rent_received: StatementMoney
  outstanding_amount: StatementMoney
  commission_amount: StatementMoney
}

/** An expense charged to the owner; only approved ones count in the totals. */
export interface StatementExpenseLine {
  id: string
  property_address?: string
  category?: string
  description: string
  vendor_name?: string
  invoice_reference?: string
  amount: StatementMoney
  is_approved: boolean
}

/** A manual credit or debit; only approved ones count in the totals. */
export interface StatementAdjustmentLine {
  id: string
  adjustment_type?: string
  description: string
  reason?: string
  amount: StatementMoney
  is_credit: boolean
  is_approved: boolean
}

/** One change of status; `details` holds the reason a person gave. */
export interface StatementHistoryEntry {
  status: string
  timestamp: string
  reason?: string
  details?: string
}

/** GET /owners/{id}/statements/{statement_id}: one statement with its lines. */
export interface OwnerStatementDetail {
  id: string
  statement_number: string
  status: StatementStatus
  period?: StatementPeriod | null
  owner_id: string
  owner_name: string
  owner_salutation?: string
  owner_email?: string
  gross_rental_income: StatementMoney
  agency_commission: StatementMoney
  total_expenses: StatementMoney
  net_amount: StatementMoney
  tax_withheld?: StatementMoney | null
  amount_due?: StatementMoney | null
  issued_date?: string | null
  updated_at?: string
  status_history?: StatementHistoryEntry[] | null
  rental_incomes?: StatementRentLine[] | null
  expenses?: StatementExpenseLine[] | null
  adjustments?: StatementAdjustmentLine[] | null
  metadata?: { review_reasons?: ReviewReason[] | null } | null
}

/**
 * GET /statements?party_type=renter: one row per active lease with the
 * renter's balance today (internal/shared/statements). `id` is the lease.
 */
export interface RenterStatementRow {
  id: string
  party_id: string
  party_name: string
  /** The renter's title code when a person; absent otherwise. */
  salutation?: string | null
  party_code?: string
  /** When the lease started: the account statement runs from there. */
  period_start?: string | null
  /** Still owed on the lease today, in minor units. */
  amount_due: number
  currency: string
}

/** The renters tab's filters: renters who owe, or who are up to date. */
export const RENTER_BUCKETS = ['owes', 'upToDate'] as const
export type RenterBucket = (typeof RENTER_BUCKETS)[number]

/** The tabs of Finance › Statements. */
export const STATEMENT_TABS = ['owner', 'renter'] as const
export type StatementTab = (typeof STATEMENT_TABS)[number]
