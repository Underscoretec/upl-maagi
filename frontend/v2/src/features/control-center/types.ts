/**
 * The Control center (GET /reporting/control-center[?month=YYYY-MM]): one
 * read for the month's collection-to-payout cycle. Money is in minor units.
 * The month picks the period figures (expected income, reconciled receipts,
 * statements, month-end close, deadlines); the queues (funds in transit,
 * amount to pay, receivables, payables, exceptions) are always as of now.
 */

export interface CountedMoney {
  amount: number
  count: number
  currency: string
}

export interface ReconciledReceipts extends CountedMoney {
  /** 0 to 100, not a 0 to 1 ratio. */
  rate_percent: number
}

export interface ExpectedIncome {
  amount: number
  currency: string
}

export interface Receivables {
  to_match: CountedMoney
  to_reconcile: number
  to_process: number
  awaiting_reconciliation: number
}

export interface Payables {
  ready: CountedMoney
  blocked: CountedMoney
  owners_ready: number
  suppliers_ready: number
  batches_awaiting_approval: number
}

/** The six steps, in the cycle's order; recomputed on each read. */
export const CYCLE_STEPS = [
  'invoices_issued',
  'receipts_received',
  'funds_cleared',
  'receipts_matched',
  'payables_prepared',
  'payables_paid',
] as const

export interface CycleStep {
  key: string
  /** English only: the step is named from its key. */
  label: string
  done: boolean
  count: number
}

export interface ControlCenterException {
  /** receipt | fund_transfer | owner_payment | supplier_invoice */
  type: string
  /** English, derived from the type: shown only for a type the page does not know. */
  description: string
  amount: { amount: number; currency: string }
  /** The payer or the payee, as stored. */
  responsible: string
  /** "Pending" or "N day(s) overdue", in English. */
  sla: string
  /** process | match | resolve | approve | view */
  action: string
  /** An old-app path and query, e.g. "collections?tab=exceptions". */
  link_target: string
}

export interface Deadline {
  key: string
  /** The schedule's title, as typed. */
  label: string
  due_date: string
  /** A calendar event type, else recurring | one_time. */
  kind: string
}

export interface StatementCounts {
  owner_verified: number
  owner_to_correct: number
  owner_errors: number
  renter_total: number
  renter_delivered: number
  renter_errors: number
}

export interface CloseTask {
  /** receipts_reconciled | statements_sent | payouts_prepared | exceptions_cleared | invoices_issued */
  key: string
  label_key: string
  done: boolean
  /** Worked out by the backend: shown, never ticked by hand. */
  auto: boolean
  done_by?: string
  done_at?: string
}

export interface MonthEndClose {
  /** Off for the agency: the card is not shown. */
  enabled: boolean
  period_month: string
  /** 0 to 100. */
  percent_complete: number
  tasks: CloseTask[]
}

export interface ControlCenter {
  expected_income: ExpectedIncome
  reconciled_receipts: ReconciledReceipts
  funds_in_transit: CountedMoney
  amount_to_pay: CountedMoney
  receivables: Receivables
  payables: Payables
  cycle_stepper: CycleStep[]
  exceptions: ControlCenterException[]
  exceptions_count: number
  upcoming_deadlines: Deadline[]
  statements: StatementCounts
  month_end_close: MonthEndClose
  is_current_month: boolean
  last_updated: string
}
