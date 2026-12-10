/**
 * Types for the shared, party-agnostic Statements workspace
 * (GET /api/v1/statements, GET /api/v1/statements/:party_type/:id) and the
 * computed Renter Account Statement ledger
 * (GET /api/v1/renters/:id/account-statement,
 * GET /api/v1/renters/me/account-statement).
 *
 * See docs/proposals/agency/renter-statements-and-document-culture.md §4/§6.
 * All money fields are int64 MINOR units — never hardcode ×100; use
 * fromMinorUnits()/formatMoney() from '@/utils/currency'.
 */

// ---------------------------------------------------------------------------
// Unified statements list (owner + renter)
// ---------------------------------------------------------------------------

export type StatementPartyType = 'owner' | 'renter'

export interface Statement {
  id: string
  statement_number: string
  party_type: StatementPartyType
  party_id: string
  party_name: string
  /** The party's title code (mr, mrs, ...) when a person; absent when none. */
  salutation?: string | null
  /**
   * The party's human-facing code (e.g. renter_code). Owners may not have
   * one yet — omit from the UI rather than falling back to the party_type
   * label when empty.
   */
  party_code?: string
  period_start?: string | null
  period_end?: string | null
  status: string
  raw_status?: string
  /** Minor units — use fromMinorUnits(amount_due, currency) before display. */
  amount_due: number
  currency: string
  document_id?: string
  has_pdf: boolean
}

export interface StatementsPage {
  statements: Statement[]
  total_count: number
}

export interface StatementsListFilters {
  party_type?: StatementPartyType
  party_id?: string
  /** Server-side text search across party name/code over the full result set. */
  search?: string
  limit?: number
  offset?: number
}

// ---------------------------------------------------------------------------
// Renter Account Statement ledger (§4 data contract)
// ---------------------------------------------------------------------------

export interface RenterAccountStatementRenter {
  name: string
  /** Name with its salutation in the statement language ("Mme Affoué Kouamé"). Optional on older responses. */
  display_name?: string
  /** Structured salutation code (mr, mrs, miss, dr, me, pr), null when none. */
  salutation?: string | null
  code: string
  phone: string
  email: string
}

export interface RenterAccountStatementLease {
  property_location: string
  property_type: string
  contract_code: string
  /** Minor units. */
  monthly_rent: number
  /** Minor units. */
  charges: number
  start_date: string
}

/**
 * 'credit_applied' is a settlement allocation funded by the renter's
 * standing credit (not a real cash payment) — render it distinctly from
 * 'receipt' so a reader can see the real payments at a glance.
 */
export type LedgerDocType = 'notice' | 'receipt' | 'adjustment' | 'credit' | 'credit_applied'

export interface RenterAccountStatementTxn {
  date: string
  doc_type: LedgerDocType
  reference: string
  label: string
  /** Minor units. */
  debit: number
  /** Minor units. */
  credit: number
  /** Minor units — running balance AFTER this row. */
  balance: number
}

export interface RenterAccountStatementView {
  renter: RenterAccountStatementRenter
  lease: RenterAccountStatementLease
  /** Minor units. */
  opening_balance: number
  transactions: RenterAccountStatementTxn[]
  /** Minor units. */
  total_charged: number
  /** Minor units. */
  total_paid: number
  /** Minor units. */
  closing_balance: number
  /**
   * Minor units. The renter's standing (client-wide, cross-lease) credit
   * balance — INFORMATIONAL only, clamped >= 0, NOT part of the
   * opening/closing-balance arithmetic above. Show it as a separate line,
   * never netted into the balance due.
   */
  credit_available: number
  currency: string
  /** French prose, backend-rendered — PDF only. Do not show on the web header; use the *_iso fields below + i18n instead. */
  period: string
  /** French prose, backend-rendered — PDF only. See `period` note above. */
  statement_date: string
  /**
   * Structured ISO companions to `period`/`statement_date` for the web
   * header (localize + format via src/utils/date.ts instead of consuming
   * the French prose strings above). `period_start_iso` is the lease start
   * when no explicit `from` filter was applied; `period_end_iso` and
   * `as_of_iso` are both the resolved statement date.
   */
  period_start_iso: string
  period_end_iso: string
  as_of_iso: string
  /** Machine-readable code (e.g. "multiple_active_leases"), not localized prose. */
  multi_lease_note?: string
}

export interface RenterAccountStatementQuery {
  lease_id?: string
  /** YYYY-MM-DD */
  from?: string
  /** YYYY-MM-DD */
  to?: string
}
