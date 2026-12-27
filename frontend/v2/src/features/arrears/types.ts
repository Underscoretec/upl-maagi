/**
 * Arrears (old app: Finance → Arrears / Impayés): the renters with overdue,
 * unpaid rent for a month, and the payment promises taken from them.
 *
 * - GET /arrears (collections:view; arrears_handler.go, arrears_service.go in
 *   internal/modules/financial): one row per renter, the month's figures
 *   (whatever the search) and the age breakdown.
 * - /arrears/promises (read collections:view, write collections:manage;
 *   payment_promise_service.go). The backend, not openapi.yaml, is followed:
 *   money is a plain integer in minor units with its currency beside it, a day
 *   is YYYY-MM-DD and the statuses are pending, partially_kept, kept, broken,
 *   cancelled.
 */

export const PROMISE_STATUSES = [
  'pending',
  'partially_kept',
  'kept',
  'broken',
  'cancelled',
] as const
export type PromiseStatus = (typeof PROMISE_STATUSES)[number]

/** How the promise was obtained; the backend accepts these or none. */
export const PROMISE_CHANNELS = ['phone', 'email', 'in_person', 'sms', 'other'] as const
export type PromiseChannel = (typeof PROMISE_CHANNELS)[number]

/** The newest open promise, shown on the renter's row. */
export interface ArrearsCasePromise {
  id: string
  promised_amount: number
  currency: string
  /** YYYY-MM-DD */
  promised_date: string
  status: PromiseStatus
}

/** A renter with overdue rent that month. */
export interface ArrearsCase {
  renter_id: string
  renter_name: string
  /** The renter's title code; none for a company. */
  renter_salutation?: string
  /** One of their properties; property_count > 1 means more are overdue. */
  property_title: string
  property_count: number
  outstanding_amount: number
  currency: string
  overdue_invoice_count: number
  /** The oldest overdue invoice's due date (ISO). */
  oldest_due_date: string
  days_overdue: number
  active_promise?: ArrearsCasePromise | null
}

export interface ArrearsAging {
  d1_7: number
  d8_30: number
  d31_60: number
  d60_plus: number
}
export const AGING_BUCKETS = ['d1_7', 'd8_30', 'd31_60', 'd60_plus'] as const
export type AgingBucket = (typeof AGING_BUCKETS)[number]

/** The month's figures, whatever the search or page. */
export interface ArrearsSummary {
  total_outstanding: number
  currency: string
  tenants_concerned: number
  avg_outstanding: number
  avg_days_overdue: number
  aging: ArrearsAging
}

export interface ArrearsPage {
  summary: ArrearsSummary
  cases: ArrearsCase[]
  total: number
  page: number
  page_size: number
  /** The month shown (YYYY-MM); a bad one falls back to this month. */
  month: string
}

export interface ArrearsFilters {
  month: string
  search: string
  page: number
  pageSize: number
}

export interface PaymentPromise {
  id: string
  renter_id: string
  lease_id?: string | null
  invoice_id?: string | null
  promised_amount: number
  currency: string
  /** YYYY-MM-DD */
  promised_date: string
  status: PromiseStatus | string
  /** What the renter owed when the promise was taken. */
  outstanding_at_creation?: number | null
  channel: string
  notes: string
  resolved_at?: string | null
  created_at: string
  updated_at: string
  created_by: string
}

export interface CreatePromisePayload {
  renter_id: string
  promised_amount: number
  currency: string
  promised_date: string
  channel?: PromiseChannel
  notes?: string
}

/** Close a promise by hand: mark it kept (the money came in another way) or cancel it. */
export type PromiseAction = 'mark_kept' | 'cancel'
