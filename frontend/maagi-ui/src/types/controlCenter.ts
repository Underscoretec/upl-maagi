/**
 * Types for the Financial Control Center cockpit
 * (GET /api/v1/reporting/control-center[?month=YYYY-MM] — see
 * internal/modules/reporting/application/services/control_center_service.go
 * and internal/modules/reporting/api/handlers/kpi_handler.go).
 *
 * Unlike GetAgencyOverview (a generic block + one gated sub-block), this
 * endpoint gates the WHOLE response on financial:view — a caller lacking it
 * gets 403, not a zeroed/degraded 200.
 *
 * The cockpit is restricted + monthly + actionable: `?month=` selects which
 * month's cycle to review (defaults to the current month server-side when
 * omitted), and `is_current_month` tells the FE whether the "live queue"
 * fields (funds_in_transit, amount_to_pay, exceptions, upcoming_deadlines)
 * reflect that selected month or just "right now" (they're always
 * as-of-now — only the KPI/cycle/statements blocks are truly scoped to the
 * selected month).
 *
 * All money fields are int64 MINOR units — never hardcode ×100; use
 * fromMinorUnits()/formatMoney() from '@/utils/currency'. `rate_percent` is
 * already a 0-100 float (not a 0-1 ratio) — do not pass it through
 * formatPercentage(), which expects a ratio.
 *
 * `cycle_stepper[].key`, `exceptions[].type`/`action`, `upcoming_deadlines[].kind`
 * and `month_end_close.tasks[].label_key` are the stable, backend-defined
 * identifiers to localize against (controlCenter.json) — the backend's own
 * `label`/`description` text is English-only free text (dynamic, not a
 * categorical code) and must NOT be assumed translatable; render it as-is,
 * mirroring CollectionsView's clearanceLabel()/channelLabel() pattern for
 * the identifier fields (see feedback_backend_error_codes_not_i18n).
 */

export interface ControlCenterMoneyKPI {
  /** Minor units. */
  amount: number
  count: number
  currency: string
}

export interface ControlCenterReconciledReceipts {
  /** Minor units. */
  amount: number
  count: number
  currency: string
  /** 0-100, not a 0-1 ratio. */
  rate_percent: number
}

/** `expected_income` has no `count` — it is a plain Money, not a KPI bucket. */
export interface ControlCenterExpectedIncome {
  /** Minor units. */
  amount: number
  currency: string
}

export interface ControlCenterReceivables {
  to_match: ControlCenterMoneyKPI
  to_reconcile: number
  to_process: number
  awaiting_reconciliation: number
}

export interface ControlCenterPayables {
  ready: ControlCenterMoneyKPI
  blocked: ControlCenterMoneyKPI
  owners_ready: number
  suppliers_ready: number
  batches_awaiting_approval: number
}

/**
 * The 6 fixed, backend-defined stepper keys, in cycle order. Not a stateful
 * checklist — recomputed on every read from live queue sizes, so `done` can
 * move backwards between calls.
 */
export type CycleStepKey =
  | 'invoices_issued'
  | 'receipts_received'
  | 'funds_cleared'
  | 'receipts_matched'
  | 'payables_prepared'
  | 'payables_paid'

export interface ControlCenterCycleStep {
  key: CycleStepKey | string
  /** English-only backend label — do not render; localize by `key` instead. */
  label: string
  done: boolean
  count: number
}

export interface ControlCenterExceptionAmount {
  /** Minor units. */
  amount: number
  currency: string
}

export interface ControlCenterException {
  /** Stable identifier — localize via controlCenter.exceptions.types.<type>. */
  type: string
  /** English-only, backend-composed free text (may embed counts/amounts) — render as-is, do not localize. */
  description: string
  amount: ControlCenterExceptionAmount
  /** Free text (role or person name) — render as-is. */
  responsible: string
  /** Free text SLA deadline/duration — render as-is. */
  sla: string
  /** Stable identifier — localize via controlCenter.exceptions.actions.<action>. */
  action: string
  /** Route path + query string, e.g. "collections?tab=exceptions" — pass straight to router.push. */
  link_target: string
}

export interface ControlCenterDeadline {
  key: string
  /** English-only, backend-composed free text — render as-is, do not localize. */
  label: string
  /** ISO date (calendar semantics — format with formatCalendarDate). */
  due_date: string
  /** Stable identifier — localize via controlCenter.deadlines.kinds.<kind>. */
  kind: string
}

export interface ControlCenterStatements {
  owner_verified: number
  owner_to_correct: number
  owner_errors: number
  renter_total: number
  renter_delivered: number
  renter_errors: number
}

export interface ControlCenterCloseTask {
  /** Bare standard-task key (e.g. "receipts_reconciled") — localize via controlCenter.monthEndClose.tasks.<key>. */
  key: string
  /** Backend's dotted label path (e.g. "control_center.close.receipts_reconciled"); the FE localizes off `key`, not this. */
  label_key: string
  done: boolean
  /** Auto tasks are backend-computed and read-only in the UI; only manual (auto=false) tasks are togglable. */
  auto: boolean
  done_by?: string
  done_at?: string
}

export interface ControlCenterMonthEndClose {
  /** Per-agency override (default true). When false, `tasks` is empty and the FE hides the whole card. */
  enabled: boolean
  /** "YYYY-MM" */
  period_month: string
  /** 0-100, not a 0-1 ratio. */
  percent_complete: number
  tasks: ControlCenterCloseTask[]
}

export interface ControlCenterResponse {
  expected_income: ControlCenterExpectedIncome
  reconciled_receipts: ControlCenterReconciledReceipts
  funds_in_transit: ControlCenterMoneyKPI
  amount_to_pay: ControlCenterMoneyKPI
  receivables: ControlCenterReceivables
  payables: ControlCenterPayables
  cycle_stepper: ControlCenterCycleStep[]
  exceptions: ControlCenterException[]
  exceptions_count: number
  upcoming_deadlines: ControlCenterDeadline[]
  statements: ControlCenterStatements
  month_end_close: ControlCenterMonthEndClose
  /** Whether the selected month is the current calendar month. */
  is_current_month: boolean
  /** ISO timestamp (real instant — format with formatTimestamp/formatDateTime, not formatCalendarDate). */
  last_updated: string
}

/** Zero KPI bucket — used as a safe fallback when the backend omits a block. */
export const EMPTY_CONTROL_CENTER_KPI: ControlCenterMoneyKPI = { amount: 0, count: 0, currency: 'XOF' }

export const EMPTY_RECONCILED_RECEIPTS: ControlCenterReconciledReceipts = {
  amount: 0,
  count: 0,
  currency: 'XOF',
  rate_percent: 0,
}

export const EMPTY_EXPECTED_INCOME: ControlCenterExpectedIncome = { amount: 0, currency: 'XOF' }

export const EMPTY_RECEIVABLES: ControlCenterReceivables = {
  to_match: EMPTY_CONTROL_CENTER_KPI,
  to_reconcile: 0,
  to_process: 0,
  awaiting_reconciliation: 0,
}

export const EMPTY_PAYABLES: ControlCenterPayables = {
  ready: EMPTY_CONTROL_CENTER_KPI,
  blocked: EMPTY_CONTROL_CENTER_KPI,
  owners_ready: 0,
  suppliers_ready: 0,
  batches_awaiting_approval: 0,
}

export const EMPTY_STATEMENTS: ControlCenterStatements = {
  owner_verified: 0,
  owner_to_correct: 0,
  owner_errors: 0,
  renter_total: 0,
  renter_delivered: 0,
  renter_errors: 0,
}

export const EMPTY_MONTH_END_CLOSE: ControlCenterMonthEndClose = {
  enabled: true,
  period_month: '',
  percent_complete: 0,
  tasks: [],
}
