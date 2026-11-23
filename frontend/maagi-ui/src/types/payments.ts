// Payment types and interfaces for the renter portal
// Based on backend API analysis and MAAGI payment infrastructure

// ---------------------------------------------------------------------------
// Payment Method Catalog — Phase 1E
// ---------------------------------------------------------------------------

export interface PaymentMethodRequiredField {
  name: string
  type: string
  required: boolean
}

export interface PaymentMethodDescriptor {
  code: string
  label_en: string
  label_fr: string
  sort_order: number
  /** True when funds are not immediately available (e.g. bank transfer, cheque). */
  settles_async: boolean
  requires_fields: PaymentMethodRequiredField[]
}

// ---------------------------------------------------------------------------

export type PaymentStatus =
  | 'pending'
  | 'processing'
  | 'completed'
  | 'failed'
  | 'cancelled'
  | 'refunded'
  | 'disputed'
  | 'expired'
  | 'on_hold'

export type PaymentMethod = 
  | 'card'
  | 'orange_money'
  | 'bank_transfer'
  | 'wave'
  | 'crypto'
  | 'cash'
  | 'check'

export type PaymentProvider =
  | 'stripe'
  | 'orange_money'
  | 'paypal'
  | 'flutterwave'
  | 'mtn_momo'
  | 'wave'
  | 'mock_momo'
  | 'manual'

export type PaymentType =
  | 'rent'
  | 'deposit'
  | 'fee'
  | 'maintenance'
  | 'utility'
  | 'opening_balance'
  | 'other'

export interface Money {
  amount: number
  currency: string
}

/**
 * Account summary returned by GET /api/v1/renters/me/home
 * Contains aggregated balance, arrears and penalty information.
 */
export interface AccountSummary {
  current_month_due: number
  current_month_paid: number
  total_arrears: number
  arrears_count: number
  oldest_arrears_date: string | null
  total_penalties: number
  penalties_count: number
  total_outstanding: number
  currency: string
}

/**
 * Payment history item returned by GET /api/v1/renters/me/payments
 * Flat structure matching the renter portal API response.
 */
export interface RenterPaymentHistoryItem {
  payment_id: string
  lease_id: string
  property_name: string
  period_start: string | null
  period_end: string | null
  due_date: string
  amount: number
  currency: string
  paid_amount: number
  balance: number
  status: string
  payment_date: string | null
  payment_method: string | null
  reference_number: string | null
  late_fee_amount: number
  late_fee_applied: boolean
  total_with_fees: number
  payment_type: PaymentType
}

export interface PaymentMethodDetails {
  id: string
  name: string
  method: PaymentMethod
  provider: PaymentProvider
  is_default: boolean
  last_four?: string // For cards
  expiry_month?: number
  expiry_year?: number
  account_name?: string // For bank accounts
  phone_number?: string // For mobile payments
  is_verified: boolean
  created_at: string
  updated_at: string
}

export interface Payment {
  id: string
  payment_reference: string
  external_reference?: string
  amount: Money
  description: string
  payer_id: string
  payee_id: string
  payer_email?: string
  payer_phone?: string
  payment_method: PaymentMethod
  provider: PaymentProvider
  status: PaymentStatus
  payment_type: PaymentType
  property_id?: string
  contract_id?: string
  lease_id?: string
  invoice_id?: string
  initiated_at: string
  processed_at?: string
  completed_at?: string
  expires_at?: string
  failure_reason?: string
  metadata?: Record<string, any>
}

export interface RentPayment {
  id: string
  lease_id: string
  amount_due: Money
  amount_paid: Money
  due_date: string
  paid_date?: string
  status: PaymentStatus
  payment_method?: PaymentMethod
  late_fee_amount: Money
  late_fee_applied: boolean
  financial_transaction_id?: string
  external_transaction_id?: string
  processor_response?: string
  failure_reason?: string
  payment_notes?: string
  property_address?: string
  unit_number?: string
  created_by?: string
  updated_by?: string
  created_by_name?: string
  updated_by_name?: string
  created_at?: string
  // Clearance fields — Wave 4 (async payment workflow)
  clearance_status?: 'pending' | 'cleared' | 'reversed'
  cleared_at?: string | null
  cleared_by?: string | null
  clearance_reference?: string
  reversed_at?: string | null
  reversed_by?: string | null
  reversal_reason?: string
  unapplied_amount?: Money
  // Pending intent (Option B) — staged cheque amount + method awaiting clearance.
  // Populated only when clearance_status === 'pending'. Zeroed on Clear()/Reverse().
  pending_amount?: number
  pending_payment_method?: string
  pending_transaction_id?: string
  // Design A — Première facture support.
  // payment_kind tags the row's role: 'recurring' (default) or 'first_payment'.
  // line_items is populated only for first_payment rows; carries the breakdown
  // (security deposit + one row per prepaid month + one row per fee).
  payment_kind?: 'recurring' | 'first_payment'
  // Present when this row is backed by a financial invoice (invoice-first mode,
  // surfaced via GET /payments). Settled via /payments/invoice-settlement.
  invoice_id?: string
  line_items?: Array<{
    code: string
    label: string
    quantity: number
    unit_price: number
    amount: number
    kind: 'deposit' | 'prepaid_rent' | 'fee' | 'rent' | string
  }>
  // Phase 3 enrichment — populated for recurring rows by the backend
  // PaymentService.enrichPeriodAndLateAfter. period.label is locale-aware
  // (Accept-Language header drives it). late_after is the cutoff date the
  // matcher uses to flag the row as overdue (due_day + grace_days).
  period?: PaymentPeriodDTO
  late_after?: string
  // Append-only receipt journal — one entry per money application.
  // Drives the expandable row drawer (Phase 5.2.2).
  applications?: PaymentApplication[]
  // Invoice-native fields — present only for invoice-mode leases, where each
  // row IS an invoice (there are no rent_payments). The billed period comes
  // from the invoice itself, not a lease-relative index.
  invoice_number?: string
  period_start?: string
  period_end?: string
}

// ---------------------------------------------------------------------------
// Renter self-service mobile money payments — backend contract (PR #971).
//
// GET  /tenants/current/payment-gateways/enabled  -> { providers: string[] }
// POST /payments/me  { provider, phone, invoice_id }  -> 201 PaymentResponse
//   (NO amount in the request — the server derives it from the invoice)
// GET  /payments/me/:id -> PaymentResponse (renter-safe poll target; the
//   agency-only GET /payments/:id is NOT reachable by renters)
// ---------------------------------------------------------------------------

/** Machine names returned by GET /tenants/current/payment-gateways/enabled. */
export type MobileMoneyProviderCode = 'wave' | 'orange_money' | 'mtn_momo' | 'mock_momo' | 'pispi'

export interface InitiateMyPaymentInput {
  provider: MobileMoneyProviderCode | string
  /** Mobile-money providers: the payer's phone number. */
  phone?: string
  /** PI-SPI: the payer's alias (the request to pay is sent there). */
  payerAlias?: string
  /** Per-invoice mode. Mutually exclusive with leaseId. */
  invoiceId?: string
  /** Pay-toward-account mode: the lease to pay toward. */
  leaseId?: string
  /** Account mode: amount in minor units. Omit for the full lease balance. */
  amount?: number
}

/** One open invoice in a lease's statement-balance breakdown. */
export interface RenterLeasePaymentLineItem {
  invoice_id: string
  invoice_number: string
  outstanding: number
  currency: string
  due_date: string
  is_penalty: boolean
}

/** Per-lease statement balance (arrears + current + penalties) for pay-toward-account. */
export interface RenterLeasePaymentSummary {
  lease_id: string
  balance: number
  currency: string
  breakdown: RenterLeasePaymentLineItem[]
}

/**
 * Shape returned by POST /payments/me and GET /payments/me/:id.
 * `amount` is in MINOR units — always format via src/utils/currency.ts
 * (fromMinorUnits + formatMoney), never hardcode ÷100.
 */
export interface PaymentResponse {
  id: string
  payment_reference: string
  status: PaymentStatus
  amount: number
  currency: string
  provider: string
  /** Present for redirect-model providers (Wave, Orange Money hosted checkout). */
  redirect_url?: string
  /** Present for push-model providers — human-readable instructions (e.g. a USSD prompt). */
  instructions?: string
  /** Present for push-model providers that support a scannable code (data URI or raw payload). */
  qr_code?: string
  payment_data?: Record<string, unknown>
}

/** Terminal statuses — polling stops once one of these is reached. */
export const TERMINAL_PAYMENT_STATUSES: readonly PaymentStatus[] = [
  'completed',
  'failed',
  'cancelled',
  'expired',
]

export interface PaymentPeriodDTO {
  index: number
  label: string
}

export interface PaymentApplication {
  receipt_id: string
  received_at: string
  amount: Money
  method?: string
  transaction_ref?: string
  cheque_bank?: string
  cheque_number?: string
  cheque_scan_url?: string
  notes?: string
  recorded_by: string
  recorded_at: string
  late?: boolean
  applied_period_index_chosen_by?: 'matcher' | 'operator' | 'system' | 'import' | string
}

// Per-transition audit event captured for a rent payment. Returned by
// GET /rent-payments/:id/events. Drives the timeline drawer.
export interface RentPaymentEvent {
  id: string
  tenant_id: string
  rent_payment_id: string
  event_type: 'payment_recorded' | 'pending_recorded' | 'cleared' | 'reversed' | 'refunded' | 'late_fee_applied'
  amount: number
  currency: string
  payment_method: string
  transaction_id: string
  cheque_bank: string
  cheque_number: string
  clearance_reference: string
  reversal_reason: string
  notes: string
  actor_id: string
  occurred_at: string
  // Per-event selective clearance link. On pending_recorded events, populated
  // when the operator clears the cheque this event represents.
  cleared_at?: string | null
  cleared_by_event_id?: string | null
}

export interface UpcomingPayment {
  id: string
  lease_id: string
  amount: Money
  due_date: string
  payment_type: PaymentType
  description: string
  is_overdue: boolean
  days_until_due: number
  property_address: string
  unit_number?: string
  can_pay_early: boolean
  late_fee_after?: string
}

export interface PaymentBalance {
  total_balance: Money
  overdue_amount: Money
  current_amount: Money
  upcoming_amount: Money
  last_payment_date?: string
  next_payment_date?: string
  breakdown: PaymentBalanceItem[]
}

export interface PaymentBalanceItem {
  description: string
  amount: Money
  due_date: string
  payment_type: PaymentType
  is_overdue: boolean
}

export interface PaymentReceipt {
  payment_id: string
  receipt_number: string
  payment_reference: string
  amount: Money
  payment_date: string
  payment_method: PaymentMethod
  provider: PaymentProvider
  property_address: string
  unit_number?: string
  description: string
  payer_name: string
  payer_email: string
  download_url?: string
}

export interface PaymentFormData {
  amount: number
  payment_method_id: string
  payment_type: PaymentType
  description?: string
  schedule_date?: string
  save_payment_method?: boolean
  auto_pay?: boolean
}

export interface PaymentValidation {
  is_valid: boolean
  errors: string[]
  warnings: string[]
  estimated_fee?: Money
  processing_time?: string
  confirmation_required?: boolean
}

export interface PaymentStats {
  total_payments: number
  total_amount: Money
  average_payment: Money
  on_time_percentage: number
  late_payments: number
  failed_payments: number
  last_12_months: MonthlyPaymentSummary[]
  payment_methods_usage: PaymentMethodUsage[]
}

export interface MonthlyPaymentSummary {
  month: string
  year: number
  payments_count: number
  total_amount: Money
  on_time_count: number
  late_count: number
  failed_count: number
}

export interface PaymentMethodUsage {
  method: PaymentMethod
  count: number
  percentage: number
  total_amount: Money
}

export interface ScheduledPayment {
  id: string
  lease_id: string
  payment_method_id: string
  amount: Money
  frequency: 'monthly' | 'quarterly' | 'annually'
  next_payment_date: string
  is_active: boolean
  created_at: string
  last_payment_date?: string
  last_payment_status?: PaymentStatus
  failure_count: number
}

// API Response types
export interface PaymentListResponse {
  payments: Payment[]
  pagination: {
    page: number
    limit: number
    total: number
    total_pages: number
  }
  filters?: {
    status?: PaymentStatus[]
    payment_type?: PaymentType[]
    date_from?: string
    date_to?: string
  }
}

export interface RentPaymentListResponse {
  payments: RentPayment[]
  pagination: {
    page: number
    limit: number
    total: number
    total_pages: number
  }
}

// API Request types
export interface CreatePaymentRequest {
  amount: number
  currency: string
  payment_method_id?: string
  payment_method: PaymentMethod
  provider?: PaymentProvider
  payment_type: PaymentType
  description: string
  lease_id?: string
  property_id?: string
  schedule_date?: string
  auto_pay?: boolean
  metadata?: Record<string, any>
}

export interface PaymentMethodRequest {
  name: string
  method: PaymentMethod
  provider: PaymentProvider
  is_default?: boolean
  // Card details (encrypted/tokenized)
  card_token?: string
  // Bank account details
  account_name?: string
  account_number?: string
  routing_number?: string
  // Mobile payment details
  phone_number?: string
  // Additional metadata
  metadata?: Record<string, any>
}

export interface PaymentHistoryFilters {
  status?: PaymentStatus[]
  payment_type?: PaymentType[]
  payment_method?: PaymentMethod[]
  date_from?: string
  date_to?: string
  lease_id?: string
  property_id?: string
  page?: number
  limit?: number
  sort_by?: 'date' | 'amount' | 'status'
  sort_order?: 'asc' | 'desc'
}

// Error types
export interface PaymentError {
  code: string
  message: string
  details?: Record<string, any>
  retry_after?: number
  contact_support?: boolean
}

// Component prop types
export interface PaymentComponentProps {
  loading?: boolean
  disabled?: boolean
  error?: PaymentError | null
  onSuccess?: (payment: Payment) => void
  onError?: (error: PaymentError) => void
  onCancel?: () => void
}

// Store state types
export interface PaymentState {
  // Current user payments
  payments: Payment[]
  rent_payments: RentPayment[]
  payment_methods: PaymentMethodDetails[]
  balance: PaymentBalance | null
  upcoming_payments: UpcomingPayment[]
  scheduled_payments: ScheduledPayment[]
  payment_stats: PaymentStats | null
  payments_pagination: {
    page: number
    limit: number
    total: number
    total_pages: number
  }
  
  // UI state
  loading: boolean
  error: PaymentError | null
  selected_payment_method: string | null
  payment_form_visible: boolean
  
  // Metadata
  last_updated: string | null
  has_loaded_initial_data: boolean
}

export default {}