// Arrears (Impayés) case queue — read-only per-lease aggregation of overdue,
// still-outstanding invoices. Backend: GET /api/v1/arrears
// (internal/modules/financial/presentation/handlers/arrears_handler.go).

export interface ArrearsCase {
  /** Renter id (string). The case is grouped per renter. */
  renter_id: string
  renter_name: string
  /** The renter's title code; none for a company. */
  renter_salutation?: string
  /** Representative property; property_count > 1 means more are in arrears. */
  property_title: string
  property_count: number
  /** Minor units. */
  outstanding_amount: number
  currency: string
  overdue_invoice_count: number
  /** ISO timestamp of the oldest overdue invoice's due date. */
  oldest_due_date: string
  days_overdue: number
  /** Newest open (pending/partially_kept) payment promise, when one exists. */
  active_promise?: ArrearsCasePromise
}

// ── Payment promises (arrears case management) ───────────────────────────────
// Backend: /api/v1/arrears/promises
// (internal/modules/financial/presentation/handlers/payment_promise_handler.go).

export type PromiseStatus = 'pending' | 'partially_kept' | 'kept' | 'broken' | 'cancelled'
export type PromiseChannel = 'phone' | 'email' | 'in_person' | 'sms' | 'other' | ''

/** Compact active-promise summary carried on an arrears row. */
export interface ArrearsCasePromise {
  id: string
  /** Minor units. */
  promised_amount: number
  currency: string
  /** "YYYY-MM-DD". */
  promised_date: string
  status: PromiseStatus
}

export interface PaymentPromise {
  id: string
  renter_id: string
  lease_id?: string
  invoice_id?: string
  /** Minor units. */
  promised_amount: number
  currency: string
  /** "YYYY-MM-DD". */
  promised_date: string
  status: PromiseStatus
  /** Minor units snapshot of the scope's overdue balance when recorded. */
  outstanding_at_creation?: number
  channel: PromiseChannel
  notes: string
  resolved_at?: string
  created_at: string
  updated_at: string
  created_by: string
}

export interface CreatePromiseRequest {
  renter_id: string
  lease_id?: string
  invoice_id?: string
  /** Minor units. */
  promised_amount: number
  currency?: string
  /** "YYYY-MM-DD". */
  promised_date: string
  channel?: PromiseChannel
  notes?: string
}

export interface ListPromisesResponse {
  promises: PaymentPromise[]
  total: number
  page: number
  page_size: number
}

export interface ArrearsAgingBuckets {
  d1_7: number
  d8_30: number
  d31_60: number
  d60_plus: number
}

export interface ArrearsSummary {
  /** Minor units. */
  total_outstanding: number
  currency: string
  tenants_concerned: number
  /** Minor units, per concerned tenant. */
  avg_outstanding: number
  avg_days_overdue: number
  aging: ArrearsAgingBuckets
}

export const EMPTY_ARREARS_SUMMARY: ArrearsSummary = {
  total_outstanding: 0,
  currency: 'XOF',
  tenants_concerned: 0,
  avg_outstanding: 0,
  avg_days_overdue: 0,
  aging: { d1_7: 0, d8_30: 0, d31_60: 0, d60_plus: 0 },
}

export interface ArrearsResponse {
  summary: ArrearsSummary
  cases: ArrearsCase[]
  total: number
  page: number
  page_size: number
  /** Month the view is scoped to ("YYYY-MM"). */
  month: string
}
