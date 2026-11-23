/**
 * Rental payment API – rent payments for leases (create, process, list, etc.).
 * Uses backend: /api/v1/rental/payments (see docs/PAYMENT_ENDPOINTS_AND_FLOWS.md).
 * For document/invoice pay use paymentApi.payDocument(); for owner payouts use ownerApi (payment-waves, transfer-orders).
 */

import { apiClient } from './apiClient'
import { eventBus } from '@/utils/event-bus'

// ============================================================================
// Types
// ============================================================================

export interface RentPayment {
  id: string
  lease_id: string
  property_id?: string
  tenant_user_id?: string
  amount_due: {
    amount: number // main units (e.g. 500000 XOF)
    currency: string
  }
  amount_paid: {
    amount: number // main units (e.g. 500000 XOF)
    currency: string
  }
  late_fee_amount?: {
    amount: number // main units
    currency: string
  }
  /**
   * Refund tracking (bug #379). Backend now preserves amount_paid at the
   * original value and records the refund separately so UIs can show
   * "Paid: X — Refunded: Y" instead of zeroing the payment record.
   */
  refund_amount?: {
    amount: number
    currency: string
  }
  refund_reason?: string
  refunded_at?: string
  due_date: string
  paid_date?: string
  status: 'pending' | 'partial' | 'paid' | 'overpaid' | 'overdue' | 'cancelled' | 'refunded' | 'failed'
  payment_method?: string
  external_transaction_id?: string
  payment_notes?: string
  created_at: string
  updated_at: string
  created_by?: string
  updated_by?: string
  // ── Cheque-clearance workflow (parity with PoC `maagi-ui`, wave 4) ──
  // A cheque payment starts with clearance_status='pending'; the recorded
  // amount is held in `pending_amount` and is NOT included in `amount_paid`
  // until the operator clears it via PATCH /rental/payments/:id {action:'clear'}.
  // Cleared payments behave like normal payments. `reversed` is the bounce
  // path (post-clearance bounce or pre-clearance cancel).
  clearance_status?: 'pending' | 'cleared' | 'reversed'
  cleared_at?: string | null
  cleared_by?: string | null
  clearance_reference?: string
  reversed_at?: string | null
  reversed_by?: string | null
  reversal_reason?: string
  /** Staged cheque amount awaiting clearance. Populated only when
   *  clearance_status === 'pending'; zeroed on clear/reverse. */
  pending_amount?: number
  pending_payment_method?: string
  pending_transaction_id?: string
}

export interface CreateRentPaymentRequest {
  lease_id: string
  amount_due: {
    amount: number // main units (e.g. 500000 XOF). Backend expects main units, not cents.
    currency: string
  }
  due_date: string
  payment_type?: string
  description?: string
}

/**
 * Canonical payment method list, matching the original POC and what the
 * backend domain accepts. `mtn_momo` is the POC's slug for MTN Mobile Money;
 * the older `mtn_money` alias is still accepted for backwards compatibility
 * with previously-recorded payments.
 */
export type PaymentMethod =
  | 'cash'
  | 'bank_transfer'
  | 'bank_deposit'
  | 'orange_money'
  | 'moov_money'
  | 'wave'
  | 'mtn_momo'
  | 'mtn_money'
  | 'check'
  | 'card'
  | 'other'

export interface ProcessPaymentRequest {
  amount_paid: {
    amount: number // main units (e.g. 500000 XOF). Backend expects main units, not cents.
    currency: string
  }
  payment_method: PaymentMethod
  transaction_id?: string
  payment_notes?: string
  /** Cheque-only fields. Backend persists these in payment metadata when
   *  payment_method === 'check'. Ignored for other methods. */
  cheque_bank?: string
  cheque_number?: string
  cheque_scan_id?: string
}

export interface ApplyLateFeeRequest {
  late_fee_amount: {
    amount: number // main units
    currency: string
  }
}

export interface RefundPaymentRequest {
  refund_amount: {
    amount: number // main units
    currency: string
  }
  reason: string
}

export interface RentPaymentListResponse {
  payments: RentPayment[]
  total: number
  page: number
  page_size: number
}

// ============================================================================
// Rental Payment API Service
// ============================================================================

class RentalPaymentApiService {
  private client = apiClient

  /**
   * Create a payment record for a lease/renter (schedule a rent payment).
   * Uses: POST /api/v1/rental/payments
   * Backend expects: lease_id, amount_due: { amount, currency }, due_date (RFC3339).
   */
  async createPayment(request: CreateRentPaymentRequest): Promise<RentPayment> {
    try {
      const response = await this.client.post('/rental/payments', {
        lease_id: request.lease_id,
        amount_due: request.amount_due,
        due_date: request.due_date,
      })

      const raw = response.data?.data || response.data
      const paymentData = raw?.payment ?? raw
      const payment = this.mapBackendPayment(paymentData)

      eventBus.emit('rental:payment:created', {
        paymentId: payment.id,
        leaseId: payment.lease_id,
      })

      return payment
    } catch (error: unknown) {
      console.error('Failed to create rental payment:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to create payment'
          : 'Failed to create payment',
      )
    }
  }

  /**
   * Process a payment (record payment received from renter)
   * Uses: POST /api/v1/rental/payments/:id/process
   */
  async processPayment(paymentId: string, request: ProcessPaymentRequest): Promise<RentPayment> {
    try {
      // Forward cheque fields only when the method is 'check' so we don't
      // accidentally pollute non-cheque payments with empty cheque metadata.
      const isCheque = request.payment_method === 'check'
      const response = await this.client.post(`/rental/payments/${paymentId}/process`, {
        amount_paid: request.amount_paid,
        payment_method: request.payment_method,
        transaction_id: request.transaction_id,
        payment_notes: request.payment_notes,
        ...(isCheque && request.cheque_bank ? { cheque_bank: request.cheque_bank } : {}),
        ...(isCheque && request.cheque_number ? { cheque_number: request.cheque_number } : {}),
        ...(isCheque && request.cheque_scan_id ? { cheque_scan_id: request.cheque_scan_id } : {}),
      })

      const paymentData = response.data?.data || response.data
      const payment = this.mapBackendPayment(paymentData)

      eventBus.emit('rental:payment:processed', {
        paymentId: payment.id,
        status: payment.status,
      })
      eventBus.emit('data:refresh:rental-payments', {})

      return payment
    } catch (error: unknown) {
      console.error('Failed to process payment:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to process payment'
          : 'Failed to process payment',
      )
    }
  }

  /**
   * Get payments for a specific lease.
   * Uses: GET /api/v1/rental/leases/:leaseId/payments
   */
  async getPaymentsByLease(leaseId: string): Promise<RentPaymentListResponse> {
    try {
      const response = await this.client.get(`/rental/leases/${leaseId}/payments`, {
        timeout: 15000,
      })
      const responseData = response.data?.data || response.data
      return {
        payments: (responseData.items || responseData.payments || []).map((p: Record<string, unknown>) =>
          this.mapBackendPayment(p),
        ),
        total: responseData.total_count ?? responseData.total ?? 0,
        page: 1,
        page_size: responseData.page_size ?? responseData.payments?.length ?? 50,
      }
    } catch (error: unknown) {
      console.error('Failed to load lease payments:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to load payments for this lease'
          : 'Failed to load payments for this lease',
      )
    }
  }

  /**
   * List rental payments (all tenant payments; does not filter by lease).
   * Uses: GET /api/v1/rental/payments
   */
  async listPayments(filters?: {
    lease_id?: string
    status?: string
    page?: number
    page_size?: number
    limit?: number
  }): Promise<RentPaymentListResponse> {
    try {
      const params: Record<string, unknown> = {}
      if (filters?.lease_id) params.lease_id = filters.lease_id
      if (filters?.status) params.status = filters.status
      if (filters?.page) params.page = filters.page
      if (filters?.page_size) params.page_size = filters.page_size
      if (filters?.limit) params.limit = filters.limit
      // Backward/endpoint compatibility: some handlers expect "limit" instead of "page_size".
      if (!filters?.limit && filters?.page_size) params.limit = filters.page_size

      const response = await this.client.get('/rental/payments', {
        params,
        timeout: 15000, // 15 second timeout for this specific endpoint
      })

      const responseData = response.data?.data || response.data

      return {
        payments: (responseData.items || responseData.payments || []).map((p: any) => this.mapBackendPayment(p)),
        total: responseData.total_count || responseData.total || 0,
        page: responseData.page || filters?.page || 1,
        page_size: responseData.page_size || responseData.limit || filters?.page_size || filters?.limit || 10,
      }
    } catch (error: unknown) {
      console.error('Failed to list rental payments:', error)

      // Check if it's an Axios error
      if (error && typeof error === 'object' && 'isAxiosError' in error) {
        const axiosError = error as {
          isAxiosError?: boolean
          code?: string
          message?: string
          response?: { status?: number; data?: { message?: string; error?: string } }
          request?: unknown
        }

        // Handle timeout errors
        if (axiosError.code === 'ECONNABORTED' || axiosError.message?.includes('timeout')) {
          throw new Error(
            'Request timed out. The server may be slow or unavailable. Please try again or contact support.',
          )
        }

        // Handle network errors (no response)
        if (axiosError.request && !axiosError.response) {
          throw new Error(
            'Network error: Unable to connect to the server. Please check your internet connection and try again.',
          )
        }

        // Check if it's a 500 error (likely backend issue with tenant_id)
        if (axiosError.response?.status === 500) {
          const errorMessage =
            axiosError.response.data?.message ||
            axiosError.response.data?.error ||
            'Internal server error'
          console.error('500 Error details:', {
            status: axiosError.response.status,
            data: axiosError.response.data,
            message: errorMessage,
          })
          throw new Error(
            `Unable to load payments. Server error: ${errorMessage}. This may be due to missing tenant context. Please contact support if this issue persists.`,
          )
        }

        // Handle other HTTP errors
        if (axiosError.response?.status) {
          const errorMessage =
            axiosError.response.data?.message ||
            axiosError.response.data?.error ||
            'Failed to load payments'
          throw new Error(`Server error (${axiosError.response.status}): ${errorMessage}`)
        }
      }

      // Fallback for non-Axios errors
      throw new Error(error instanceof Error ? error.message : 'Failed to list payments')
    }
  }

  /**
   * Get payment details
   * Uses: GET /api/v1/rental/payments/:id
   */
  async getPaymentById(paymentId: string): Promise<RentPayment> {
    try {
      const response = await this.client.get(`/rental/payments/${paymentId}`)
      const paymentData = response.data?.data || response.data
      return this.mapBackendPayment(paymentData)
    } catch (error: unknown) {
      console.error('Failed to fetch rental payment:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to fetch payment'
          : 'Failed to fetch payment',
      )
    }
  }

  /**
   * Apply late fee to a payment
   * Uses: POST /api/v1/rental/payments/:id/late-fee
   */
  async applyLateFee(paymentId: string, request: ApplyLateFeeRequest): Promise<RentPayment> {
    try {
      const response = await this.client.post(`/rental/payments/${paymentId}/late-fee`, {
        late_fee_amount: request.late_fee_amount,
      })

      const paymentData = response.data?.data || response.data
      const payment = this.mapBackendPayment(paymentData)

      eventBus.emit('rental:payment:late-fee-applied', {
        paymentId: payment.id,
        lateFeeAmount: request.late_fee_amount.amount,
      })
      eventBus.emit('data:refresh:rental-payments', {})

      return payment
    } catch (error: unknown) {
      console.error('Failed to apply late fee:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to apply late fee'
          : 'Failed to apply late fee',
      )
    }
  }

  /**
   * Get overdue payments
   * Uses: GET /api/v1/rental/payments/overdue
   */
  async getOverduePayments(filters?: {
    page?: number
    page_size?: number
  }): Promise<RentPaymentListResponse> {
    try {
      const params: Record<string, unknown> = {}
      if (filters?.page) params.page = filters.page
      if (filters?.page_size) params.page_size = filters.page_size

      const response = await this.client.get('/rental/payments/overdue', { params })
      const responseData = response.data?.data || response.data

      return {
        payments: (responseData.items || responseData.payments || []).map((p: any) => this.mapBackendPayment(p)),
        total: responseData.total_count || responseData.total || 0,
        page: responseData.page || filters?.page || 1,
        page_size: responseData.page_size || filters?.page_size || 10,
      }
    } catch (error: unknown) {
      console.error('Failed to fetch overdue payments:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to fetch overdue payments'
          : 'Failed to fetch overdue payments',
      )
    }
  }

  /**
   * Get pending payments
   * Uses: GET /api/v1/rental/payments/pending
   */
  async getPendingPayments(filters?: {
    page?: number
    page_size?: number
  }): Promise<RentPaymentListResponse> {
    try {
      const params: Record<string, unknown> = {}
      if (filters?.page) params.page = filters.page
      if (filters?.page_size) params.page_size = filters.page_size

      const response = await this.client.get('/rental/payments/pending', { params })
      const responseData = response.data?.data || response.data

      return {
        payments: (responseData.items || responseData.payments || []).map((p: any) => this.mapBackendPayment(p)),
        total: responseData.total_count || responseData.total || 0,
        page: responseData.page || filters?.page || 1,
        page_size: responseData.page_size || filters?.page_size || 10,
      }
    } catch (error: unknown) {
      console.error('Failed to fetch pending payments:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to fetch pending payments'
          : 'Failed to fetch pending payments',
      )
    }
  }

  /**
   * Refund a payment
   * Uses: POST /api/v1/rental/payments/:id/refund
   */
  /**
   * Mark a pending cheque payment as cleared by the bank. PoC parity with
   * `paymentApi.clearPayment` — backend PATCHes with `action: 'clear'`.
   * Until this fires the cheque's amount stays in `pending_amount` and is
   * excluded from `amount_paid` / lease totals.
   */
  async clearPayment(
    paymentId: string,
    clearanceReference: string,
    notes?: string,
  ): Promise<RentPayment> {
    try {
      const response = await this.client.patch(`/rental/payments/${paymentId}`, {
        action: 'clear',
        clearance_reference: clearanceReference,
        ...(notes !== undefined ? { notes } : {}),
      })
      const paymentData = response.data?.data?.payment || response.data?.data || response.data
      const payment = this.mapBackendPayment(paymentData)
      eventBus.emit('rental:payment:cleared', { paymentId: payment.id })
      eventBus.emit('data:refresh:rental-payments', {})
      return payment
    } catch (error: unknown) {
      console.error('Failed to clear payment:', error)
      const msg =
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string; details?: string } } }).response
              ?.data?.details ||
            (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to clear payment'
          : 'Failed to clear payment'
      throw new Error(msg)
    }
  }

  /**
   * Reverse a payment — used for bounced cheques (post-clearance) or to undo
   * a pending cheque entry pre-clearance. PoC parity.
   */
  async reversePayment(paymentId: string, reason: string, notes?: string): Promise<RentPayment> {
    try {
      const response = await this.client.patch(`/rental/payments/${paymentId}`, {
        action: 'reverse',
        reason,
        ...(notes !== undefined ? { notes } : {}),
      })
      const paymentData = response.data?.data?.payment || response.data?.data || response.data
      const payment = this.mapBackendPayment(paymentData)
      eventBus.emit('rental:payment:reversed', { paymentId: payment.id })
      eventBus.emit('data:refresh:rental-payments', {})
      return payment
    } catch (error: unknown) {
      console.error('Failed to reverse payment:', error)
      const msg =
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string; details?: string } } }).response
              ?.data?.details ||
            (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to reverse payment'
          : 'Failed to reverse payment'
      throw new Error(msg)
    }
  }

  async refundPayment(paymentId: string, request: RefundPaymentRequest): Promise<RentPayment> {
    try {
      const response = await this.client.post(`/rental/payments/${paymentId}/refund`, {
        refund_amount: request.refund_amount,
        reason: request.reason,
      })

      const paymentData = response.data?.data || response.data
      const payment = this.mapBackendPayment(paymentData)

      eventBus.emit('rental:payment:refunded', {
        paymentId: payment.id,
        refundAmount: request.refund_amount.amount,
      })
      eventBus.emit('data:refresh:rental-payments', {})

      return payment
    } catch (error: unknown) {
      console.error('Failed to refund payment:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to refund payment'
          : 'Failed to refund payment',
      )
    }
  }

  /**
   * Mark a payment as overdue.
   * Uses: POST /api/v1/rental/payments/:id/mark-overdue
   */
  async markOverdue(paymentId: string): Promise<RentPayment> {
    try {
      const response = await this.client.post(`/rental/payments/${paymentId}/mark-overdue`, {})
      const paymentData = response.data?.data || response.data
      const payment = this.mapBackendPayment(paymentData)
      eventBus.emit('data:refresh:rental-payments', {})
      return payment
    } catch (error: unknown) {
      console.error('Failed to mark payment overdue:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to mark payment overdue'
          : 'Failed to mark payment overdue',
      )
    }
  }

  /**
   * Cancel a payment.
   * Uses: POST /api/v1/rental/payments/:id/cancel
   */
  async cancelPayment(paymentId: string, reason?: string): Promise<RentPayment> {
    try {
      const response = await this.client.post(`/rental/payments/${paymentId}/cancel`, {
        ...(reason && { reason }),
      })
      const paymentData = response.data?.data || response.data
      const payment = this.mapBackendPayment(paymentData)
      eventBus.emit('rental:payment:cancelled', { paymentId: payment.id })
      eventBus.emit('data:refresh:rental-payments', {})
      return payment
    } catch (error: unknown) {
      console.error('Failed to cancel payment:', error)
      throw new Error(
        error instanceof Error && 'response' in error
          ? (error as { response?: { data?: { message?: string } } }).response?.data?.message ||
            'Failed to cancel payment'
          : 'Failed to cancel payment',
      )
    }
  }

  /**
   * Get payments due within a date range (rent payments only).
   * Uses: GET /api/v1/rental/payments/due-in-range?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD
   */
  async getPaymentsDueInRange(
    startDate: string,
    endDate: string,
  ): Promise<{ payments: RentPayment[]; total: number }> {
    const response = await this.client.get('/rental/payments/due-in-range', {
      params: { start_date: startDate, end_date: endDate },
    })
    const data = response.data?.data || response.data
    const payments = (data?.items ?? data?.payments ?? data ?? []).map((p: unknown) =>
      this.mapBackendPayment(p as Record<string, unknown>),
    )
    return { payments, total: data?.total ?? payments.length }
  }

  /**
   * Search rent payments by criteria (lease_id, status, date range, etc.).
   * Uses: POST /api/v1/rental/payments/search
   */
  async searchPayments(criteria: {
    lease_id?: string
    status?: RentPayment['status']
    due_date_from?: string
    due_date_to?: string
    offset?: number
    limit?: number
    sort_by?: string
    sort_order?: 'asc' | 'desc'
  }): Promise<{ payments: RentPayment[]; total: number }> {
    const body: Record<string, unknown> = {
      offset: criteria.offset ?? 0,
      limit: criteria.limit ?? 20,
    }
    if (criteria.lease_id) body.lease_id = criteria.lease_id
    if (criteria.status) body.status = criteria.status
    if (criteria.due_date_from) body.due_date_from = criteria.due_date_from
    if (criteria.due_date_to) body.due_date_to = criteria.due_date_to
    if (criteria.sort_by) body.sort_by = criteria.sort_by
    if (criteria.sort_order) body.sort_order = criteria.sort_order
    const response = await this.client.post('/rental/payments/search', body)
    const data = response.data?.data || response.data
    const payments = (data?.items ?? data?.payments ?? data ?? []).map((p: unknown) =>
      this.mapBackendPayment(p as Record<string, unknown>),
    )
    return { payments, total: data?.total ?? payments.length }
  }

  /**
   * Get financial summary for rent payments in a date range.
   * Uses: GET /api/v1/rental/payments/financial-summary?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD
   */
  async getFinancialSummary(startDate: string, endDate: string): Promise<Record<string, unknown>> {
    const response = await this.client.get('/rental/payments/financial-summary', {
      params: { start_date: startDate, end_date: endDate },
    })
    return (response.data?.data ?? response.data) as Record<string, unknown>
  }

  /**
   * Process all overdue rent payments (batch): apply late fees.
   * Uses: POST /api/v1/rental/payments/process-overdue
   * @param lateFeePercentageBasisPoints 0–10000 (e.g. 500 = 5%)
   */
  async processOverduePayments(
    lateFeePercentageBasisPoints: number,
  ): Promise<{ processed_count: number }> {
    const response = await this.client.post('/rental/payments/process-overdue', {
      late_fee_percentage: lateFeePercentageBasisPoints,
    })
    const data = response.data?.data || response.data
    return {
      processed_count: typeof data?.processed_count === 'number' ? data.processed_count : 0,
    }
  }

  /**
   * Normalize backend money (object or flat keys) to display units.
   * Backend may send { amount, currency }, { Amount, Currency }, or amount_due_amount / amount_due_currency.
   * Rental payment endpoints return amounts already in main units.
   */
  private parseMoney(
    obj: Record<string, unknown> | undefined,
    flatAmountKey: string,
    flatCurrencyKey: string,
  ): { amount: number; currency: string } {
    const currency = (obj && (obj[flatCurrencyKey] as string)) || (obj?.currency as string) || (obj?.Currency as string) || 'XOF'
    let raw =
      (obj && typeof obj[flatAmountKey] === 'number' ? obj[flatAmountKey] : null) ??
      (obj?.amount as number) ??
      (obj?.Amount as number) ??
      0
    if (typeof raw !== 'number') raw = Number(raw) || 0
    return { amount: raw, currency }
  }

  /**
   * Map backend payment response to frontend format.
   * Handles amount_due/amount_paid as objects or flat keys and normalizes from minor units when needed.
   */
  private mapBackendPayment(payment: any): RentPayment {
    const amountDueObj = payment?.amount_due && typeof payment.amount_due === 'object'
      ? payment.amount_due
      : payment
    const amountPaidObj = payment?.amount_paid && typeof payment.amount_paid === 'object'
      ? payment.amount_paid
      : payment
    const amountDue = this.parseMoney(amountDueObj, 'amount_due_amount', 'amount_due_currency')
    const amountPaid = this.parseMoney(amountPaidObj, 'amount_paid_amount', 'amount_paid_currency')

    // Refund tracking (Issue #379) — backend now preserves the original
    // amount_paid after a refund and tracks the refunded amount, reason, and
    // timestamp on separate columns. Surface them so refund details can be
    // shown in the UI (lease detail accordion, renter portal modal, etc.).
    const refundAmountSrc = payment?.refund_amount
    const refundAmount =
      refundAmountSrc && typeof refundAmountSrc === 'object'
        ? {
            amount: Number(refundAmountSrc.amount ?? refundAmountSrc.Amount ?? 0),
            currency: String(refundAmountSrc.currency ?? refundAmountSrc.Currency ?? amountPaid.currency ?? 'XOF'),
          }
        : payment?.refund_amount_amount != null
          ? {
              amount: Number(payment.refund_amount_amount),
              currency: String(payment.refund_amount_currency ?? amountPaid.currency ?? 'XOF'),
            }
          : undefined

    return {
      id: payment.id || payment.ID || '',
      lease_id: payment.lease_id || payment.leaseId || '',
      property_id: payment.property_id || payment.propertyId,
      tenant_user_id: payment.tenant_user_id || payment.tenantUserId,
      amount_due: amountDue,
      amount_paid: amountPaid,
      late_fee_amount: payment.late_fee_amount
        ? {
            amount: payment.late_fee_amount.amount || payment.late_fee_amount_amount || 0,
            currency: payment.late_fee_amount.currency || payment.late_fee_amount_currency || 'XOF',
          }
        : undefined,
      due_date: payment.due_date || payment.dueDate || '',
      paid_date: payment.paid_date || payment.paidDate,
      status: this.mapPaymentStatus(payment.status),
      payment_method: payment.payment_method || payment.paymentMethod,
      external_transaction_id: payment.external_transaction_id || payment.externalTransactionId,
      payment_notes: payment.payment_notes || payment.paymentNotes,
      refund_amount: refundAmount,
      refund_reason: payment.refund_reason ?? payment.refundReason,
      refunded_at: payment.refunded_at ?? payment.refundedAt,
      created_at: payment.created_at || payment.createdAt || new Date().toISOString(),
      updated_at: payment.updated_at || payment.updatedAt || new Date().toISOString(),
      created_by: payment.created_by || payment.createdBy,
      updated_by: payment.updated_by || payment.updatedBy,
      // Cheque-clearance workflow (PoC parity).
      clearance_status: payment.clearance_status ?? payment.clearanceStatus,
      cleared_at: payment.cleared_at ?? payment.clearedAt,
      cleared_by: payment.cleared_by ?? payment.clearedBy,
      clearance_reference: payment.clearance_reference ?? payment.clearanceReference,
      reversed_at: payment.reversed_at ?? payment.reversedAt,
      reversed_by: payment.reversed_by ?? payment.reversedBy,
      reversal_reason: payment.reversal_reason ?? payment.reversalReason,
      pending_amount:
        payment.pending_amount != null
          ? Number(payment.pending_amount)
          : payment.pendingAmount != null
            ? Number(payment.pendingAmount)
            : undefined,
      pending_payment_method: payment.pending_payment_method ?? payment.pendingPaymentMethod,
      pending_transaction_id: payment.pending_transaction_id ?? payment.pendingTransactionId,
    }
  }

  /**
   * Map backend payment status to frontend status.
   * IMPORTANT: do not use `includes('paid')` first — e.g. "unpaid" contains "paid" and would wrongly map to paid,
   * dropping open balances from outstanding (e.g. −200,000).
   */
  private mapPaymentStatus(status: string): RentPayment['status'] {
    const s = (status || '').toLowerCase().trim()
    switch (s) {
      case 'pending':
        return 'pending'
      case 'paid':
        return 'paid'
      case 'overpaid':
        return 'overpaid'
      case 'overdue':
        return 'overdue'
      case 'partial':
        return 'partial'
      case 'cancelled':
      case 'canceled':
        return 'cancelled'
      case 'refunded':
        return 'refunded'
      case 'failed':
        return 'failed'
      default:
        break
    }
    if (s.includes('refund')) return 'refunded'
    if (s.includes('cancel')) return 'cancelled'
    if (s.includes('fail')) return 'failed'
    if (s.includes('partial')) return 'partial'
    if (s.includes('overpaid') || s.includes('over_paid')) return 'overpaid'
    if (s.includes('overdue')) return 'overdue'
    if (s.includes('unpaid') || s === 'open' || s === 'due') return 'pending'
    if (s === 'paid' || (s.endsWith('_paid') && !s.includes('unpaid') && !s.includes('partial') && !s.includes('overpaid'))) return 'paid'
    if (s.includes('pending')) return 'pending'
    return 'pending'
  }
}

export const rentalPaymentApi = new RentalPaymentApiService()
