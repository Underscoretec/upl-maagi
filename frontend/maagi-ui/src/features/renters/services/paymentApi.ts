import { apiClient } from '@/services/apiClient'
import { getDefaultCurrency } from '@/utils/currency'
import type {
  Payment,
  RentPayment,
  RentPaymentEvent,
  PaymentMethodDetails,
  PaymentBalance,
  UpcomingPayment,
  PaymentReceipt,
  PaymentStats,
  ScheduledPayment,
  CreatePaymentRequest,
  PaymentMethodRequest,
  PaymentListResponse,
  RentPaymentListResponse,
  PaymentHistoryFilters,
  PaymentFormData,
  PaymentValidation,
  InitiateMyPaymentInput,
  RenterLeasePaymentSummary,
  PaymentResponse
} from '@/types/payments'

// ---------------------------------------------------------------------------
// PATCH dispatcher input types — Wave 4
// ---------------------------------------------------------------------------

export interface ProcessPaymentInput {
  amount?: number
  currency?: string
  payment_method?: string
  reference?: string
  description?: string
  processed_at?: string
}

export interface RefundPaymentInput {
  amount?: number
  currency?: string
  reason?: string
}

export interface ApplyLateFeeInput {
  amount?: number
  currency?: string
  reason?: string
}

// Phase 5.3 — overpayment policy types.
//
// When the operator records an amount > the target row's remaining balance,
// the modal MUST pick a policy: apply the overflow to the next scheduled
// period (default), or hold it as credit on the lease.
export type OverpaymentPolicy = 'apply-to-next' | 'hold-as-credit'

export interface ProcessPaymentWithPolicyInput {
  amount_paid: { amount: number; currency: string }
  payment_method: string
  transaction_id: string
  notes?: string
  cheque_bank?: string
  cheque_number?: string
  cheque_scan_id?: string
  overpayment_policy: OverpaymentPolicy
}

// Wire shape returned by the backend's ProcessPaymentWithOverpayment when
// overpayment_policy is set. Mirrors rentalServices.ProcessPaymentSplitResponse.
// `policy` reflects the ACTUAL outcome, not the requested policy — when
// apply-to-next is requested but no next period can be obtained, the backend
// falls back to hold-as-credit and reports that here.
export interface ProcessPaymentSplitResponse {
  bound_payment: RentPayment
  overflow_payment?: RentPayment
  overflow_amount?: { amount: number; currency: string }
  credit_balance_after?: { amount: number; currency: string }
  policy: OverpaymentPolicy
}

// ---------------------------------------------------------------------------
// Extended RentPayment with clearance fields — Wave 4
// ---------------------------------------------------------------------------

export type ClearanceStatus = 'pending' | 'cleared' | 'reversed'

export interface RentPaymentClearance {
  clearance_status?: ClearanceStatus
  cleared_at?: string | null
  cleared_by?: string | null
  clearance_reference?: string
  reversed_at?: string | null
  reversed_by?: string | null
  reversal_reason?: string
  unapplied_amount?: {
    amount: number
    currency: string
  }
}

class PaymentApiService {
  private readonly baseUrl = ''

  // ===== PAYMENT OPERATIONS =====
  
  /**
   * Get renter's payment balance and summary.
   * Derives balance from the renter portal payments endpoint (accessible to renters).
   */
  async getPaymentBalance(leaseId?: string): Promise<PaymentBalance> {
    try {
      const params: Record<string, any> = { limit: 50 }
      if (leaseId) params.lease_id = leaseId
      const response = await apiClient.get('/renters/me/payments', { params })
      const body = response.data
      const inner = body?.data ?? {}
      const payments = Array.isArray(inner) ? inner : (Array.isArray(inner.data) ? inner.data : [])

      // Derive balance from actual payment records
      const currency = getDefaultCurrency()
      let totalBalance = 0
      let overdueAmount = 0
      const breakdown: PaymentBalance['breakdown'] = []

      for (const p of payments) {
        const due = p.amount_due?.amount ?? 0
        const paid = p.amount_paid?.amount ?? 0
        const remaining = due - paid
        if (remaining > 0) {
          totalBalance += remaining
          const isOverdue = p.status === 'overdue' || (p.due_date && new Date(p.due_date) < new Date())
          if (isOverdue) overdueAmount += remaining
          breakdown.push({
            description: p.payment_notes || 'Rent',
            amount: { amount: remaining, currency },
            due_date: p.due_date,
            payment_type: 'rent',
            is_overdue: isOverdue
          })
        }
      }

      // Find next upcoming payment
      const upcoming = breakdown
        .filter(b => !b.is_overdue)
        .sort((a, b) => new Date(a.due_date).getTime() - new Date(b.due_date).getTime())

      return {
        total_balance: { amount: totalBalance, currency },
        overdue_amount: { amount: overdueAmount, currency },
        current_amount: upcoming[0]?.amount ?? { amount: 0, currency },
        upcoming_amount: upcoming.reduce((sum, b) => sum + b.amount.amount, 0) > 0
          ? { amount: upcoming.reduce((sum, b) => sum + b.amount.amount, 0), currency }
          : { amount: 0, currency },
        next_payment_date: upcoming[0]?.due_date ?? null,
        breakdown
      }
    } catch (error) {
      console.warn('Payment balance: renter payments endpoint not available, using defaults')
      const currency = getDefaultCurrency()
      return {
        total_balance: { amount: 0, currency },
        overdue_amount: { amount: 0, currency },
        current_amount: { amount: 0, currency },
        upcoming_amount: { amount: 0, currency },
        next_payment_date: null,
        breakdown: []
      }
    }
  }

  /**
   * Get upcoming payments for renter
   */
  async getUpcomingPayments(leaseId?: string): Promise<UpcomingPayment[]> {
    try {
      // Try rental payments endpoint for due payments in range
      const response = await apiClient.get(`${this.baseUrl}/rent-payments/due-in-range`, {
        params: {
          start_date: new Date().toISOString().split('T')[0],
          end_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString().split('T')[0] // 30 days from now
        }
      })
      
      // Transform rental payment data to upcoming payment format
      return (response.data || []).map((payment: any) => ({
        id: payment.id,
        lease_id: payment.lease_id || leaseId || 'lease-1',
        amount: payment.amount_due || { amount: 1500, currency: getDefaultCurrency() },
        due_date: payment.due_date,
        payment_type: 'rent',
        description: payment.payment_notes || 'Monthly Rent',
        is_overdue: payment.status === 'overdue',
        days_until_due: Math.ceil((new Date(payment.due_date).getTime() - Date.now()) / (24 * 60 * 60 * 1000)),
        property_address: payment.property_address || '123 Demo Street',
        unit_number: payment.unit_number || 'Apt 101',
        can_pay_early: true,
        late_fee_after: payment.due_date
      }))
    } catch (error) {
      console.warn('Upcoming payments endpoint not available, using mock data')
      return [
        {
          id: 'upcoming-1',
          lease_id: leaseId || 'lease-1',
          amount: { amount: 1500, currency: getDefaultCurrency() },
          due_date: '2025-10-01',
          payment_type: 'rent',
          description: 'October 2025 Rent',
          is_overdue: false,
          days_until_due: 19,
          property_address: '123 Demo Street',
          unit_number: 'Apt 101',
          can_pay_early: true,
          late_fee_after: '2025-10-05'
        }
      ]
    }
  }

  /**
   * Get renter's payment history with filtering.
   * Uses the renter portal endpoint (no financial:read permission needed).
   */
  async getPaymentHistory(filters: PaymentHistoryFilters = {}): Promise<PaymentListResponse> {
    try {
      const params: Record<string, any> = {
        ...filters,
        page: filters.page || 1,
        limit: filters.limit || 20
      }
      const response = await apiClient.get('/renters/me/payments', { params })
      const body = response.data
      // New format: body.data = { items: [...], total, page, page_size, total_pages }
      // Legacy format: body.data = { data: [...], pagination: {...} }
      const inner = body?.data ?? {}
      const payments = Array.isArray(inner)
        ? inner
        : (Array.isArray(inner.items) ? inner.items : (Array.isArray(inner.data) ? inner.data : []))
      const legacyPagination = inner.pagination ?? body?.pagination ?? {}
      const pagination = {
        page: inner.page ?? legacyPagination.page ?? params.page,
        limit: inner.page_size ?? legacyPagination.limit ?? params.limit,
        total: inner.total ?? legacyPagination.total ?? payments.length,
        total_pages: inner.total_pages ?? legacyPagination.total_pages ?? 1
      }
      return { payments, pagination }
    } catch (error) {
      console.warn('Payment history endpoint not available')
      return {
        payments: [],
        pagination: { page: 1, limit: 20, total: 0, total_pages: 0 }
      }
    }
  }

  /**
   * Get rent-specific payment history.
   * Supports ?clearance_status=pending|cleared|reversed filter — Wave 4.
   */
  async getRentPaymentHistory(
    leaseId?: string,
    filters: PaymentHistoryFilters & { clearance_status?: ClearanceStatus } = {}
  ): Promise<RentPaymentListResponse> {
    const params: Record<string, unknown> = {
      ...filters,
      lease_id: leaseId,
      page: filters.page || 1,
      limit: filters.limit || 20,
    }
    // Include clearance_status filter if explicitly provided
    if (!filters.clearance_status) {
      delete params.clearance_status
    }

    try {
      const response = await apiClient.get(`${this.baseUrl}/rent-payments`, { params })
      const body = response.data
      const d = body?.data ?? {}
      // New format: d.items; legacy: d.payments or body.payments
      const payments = Array.isArray(d.items) ? d.items
        : (Array.isArray(d.payments) ? d.payments
        : (Array.isArray(body?.payments) ? body.payments
        : (Array.isArray(body) ? body : [])))
      return {
        payments,
        pagination: {
          page: d.page ?? 1,
          limit: d.page_size ?? 20,
          total: d.total ?? payments.length,
          total_pages: d.total_pages ?? Math.ceil((d.total ?? payments.length) / 20)
        }
      }
    } catch (error) {
      console.warn('Rent payment history endpoint not available, using mock data')
      return {
        payments: [],
        pagination: {
          page: 1,
          limit: 20,
          total: 0,
          total_pages: 0
        }
      }
    }
  }

  /**
   * Lease obligations (invoice-backed payment rows) for a lease, from the
   * lease-scoped endpoint. Unlike getRentPaymentHistory (which reads the
   * deprecated, now-empty rent_payments projection), this surfaces invoice-first
   * obligations — each row carries invoice_id + amount_due = the invoice total —
   * so a caller can settle the exact invoice. No mock fallback: on error returns
   * [] so callers degrade to their own prefill rather than a fabricated amount.
   */
  async getLeaseObligations(leaseId: string): Promise<RentPayment[]> {
    try {
      const response = await apiClient.get(`${this.baseUrl}/leases/${leaseId}/payments`)
      const data = response.data?.data ?? response.data
      const rows = Array.isArray(data) ? data : (data?.payments ?? data?.items ?? [])
      return Array.isArray(rows) ? (rows as RentPayment[]) : []
    } catch {
      return []
    }
  }

  /**
   * Create a new payment
   */
  async createPayment(paymentData: CreatePaymentRequest): Promise<Payment> {
    const response = await apiClient.post(`${this.baseUrl}/payments`, paymentData)
    return response.data
  }

  /**
   * Make a rent payment
   */
  async makeRentPayment(formData: PaymentFormData): Promise<Payment> {
    const paymentRequest: CreatePaymentRequest = {
      amount: formData.amount,
      currency: getDefaultCurrency(),
      payment_method: 'card', // Will be determined from payment_method_id
      payment_method_id: formData.payment_method_id,
      payment_type: 'rent',
      description: formData.description || 'Rent payment',
      schedule_date: formData.schedule_date,
      auto_pay: formData.auto_pay
    }

    try {
      // Use financial payments endpoint for creating payments
      return this.createPayment(paymentRequest)
    } catch (error) {
      console.error('Failed to create rent payment:', error)
      throw error
    }
  }

  /**
   * Validate payment before processing
   */
  async validatePayment(paymentData: PaymentFormData): Promise<PaymentValidation> {
    try {
      const response = await apiClient.post(`${this.baseUrl}/renter/payments/validate`, paymentData)
      return response.data
    } catch (error) {
      // Mock validation for now
      return {
        is_valid: true,
        errors: [],
        warnings: [],
        estimated_fee: { amount: 2.9, currency: getDefaultCurrency() },
        processing_time: '1-2 business days'
      }
    }
  }

  /**
   * Get payment details by ID
   */
  async getPayment(paymentId: string): Promise<Payment> {
    const response = await apiClient.get(`${this.baseUrl}/payments/${paymentId}`)
    return response.data
  }

  /**
   * Get payment receipt (renter-safe, own-scoped — GET /renters/me/payments/:id/receipt).
   * The PDF is generated on demand (idempotently cached), so `download_url`
   * may take a moment to appear on the very first call after a payment settles.
   */
  async getPaymentReceipt(paymentId: string): Promise<PaymentReceipt> {
    const response = await apiClient.get(`${this.baseUrl}/renters/me/payments/${paymentId}/receipt`)
    const data = response.data?.data
    return {
      payment_id: data.payment_id,
      receipt_number: data.receipt_number,
      payment_reference: data.payment_id,
      amount: { amount: data.amount, currency: data.currency },
      payment_date: data.issued_at,
      payment_method: data.payment_method,
      provider: data.provider,
      property_address: '',
      description: '',
      payer_name: '',
      payer_email: '',
      download_url: data.download_url
    }
  }

  /**
   * Download receipt as PDF (renter-safe, own-scoped —
   * GET /renters/me/payments/:id/receipt/download). Returns raw PDF bytes.
   */
  async downloadReceipt(paymentId: string): Promise<Blob> {
    const response = await apiClient.get(
      `${this.baseUrl}/renters/me/payments/${paymentId}/receipt/download`,
      { responseType: 'blob' }
    )
    return response.data
  }

  /**
   * Create a new rent payment entry (pending)
   * Calls POST /api/v1/rent-payments
   */
  async createRentPayment(data: {
    lease_id: string;
    amount_due: { amount: number; currency: string };
    due_date: string;
  }): Promise<RentPayment> {
    const response = await apiClient.post('/rent-payments', data)
    return response.data?.data?.payment ?? response.data?.payment ?? response.data
  }

  /**
   * Process/record a rent payment (agency staff action).
   * Migrated to PATCH dispatcher — Wave 4.
   */
  async processRentPayment(paymentId: string, data: {
    amount_paid: { amount: number; currency: string };
    payment_method: string;
    transaction_id: string;
    notes?: string;
    cheque_bank?: string;
    cheque_number?: string;
    cheque_scan_id?: string;
  }): Promise<RentPayment> {
    const response = await apiClient.patch(`/rent-payments/${paymentId}`, {
      action: 'process',
      ...data,
    })
    return response.data?.data?.payment ?? response.data?.payment ?? response.data
  }

  /**
   * Agency-side settlement of a renter's open invoices (invoice-first mode) — e.g.
   * recording the initial obligation payment on an invoice-mode lease, where there
   * is no rent_payments row to process. Settles by client_id (= renter profile id).
   * POST /api/v1/payments/invoice-settlement.
   */
  async recordInvoiceSettlement(data: {
    client_id: string;
    invoice_id?: string;
    amount: { amount: number; currency: string };
    method: string;
    receipt_ref?: string;
    description?: string;
  }): Promise<any> {
    const response = await apiClient.post('/payments/invoice-settlement', data)
    return response.data?.data ?? response.data
  }

  /**
   * Clear a staged (pending-clearance) invoice-mode cheque/bank payment once the
   * funds clear — the invoice-mode counterpart of clearPayment (schedule-mode).
   * paymentId is the financial payment id carried on the invoice row (payment_id).
   */
  async clearInvoiceSettlement(paymentId: string): Promise<any> {
    const response = await apiClient.patch(`/payments/invoice-settlement/${paymentId}`, {
      action: 'clear',
    })
    return response.data?.data ?? response.data
  }

  /**
   * Reverse a staged invoice-mode payment — cancels a still-pending cheque that
   * won't clear or was recorded in error (the invoice was never settled).
   * paymentId is the staged financial payment id carried on the invoice row.
   */
  async reverseInvoiceSettlement(paymentId: string, reason?: string): Promise<any> {
    const response = await apiClient.patch(`/payments/invoice-settlement/${paymentId}`, {
      action: 'reverse',
      ...(reason ? { reason } : {}),
    })
    return response.data?.data ?? response.data
  }

  /**
   * Process a rent payment with an explicit overpayment policy. Use this when
   * the operator's amount > target row's remaining balance — the backend will
   * apply the overflow per the policy (next period or lease credit) and
   * return the split summary. See ProcessPaymentSplitResponse.
   */
  async processRentPaymentWithPolicy(
    paymentId: string,
    data: ProcessPaymentWithPolicyInput,
  ): Promise<ProcessPaymentSplitResponse> {
    const response = await apiClient.patch(`/rent-payments/${paymentId}`, {
      action: 'process',
      ...data,
    })
    return response.data?.data ?? response.data
  }

  // ---------------------------------------------------------------------------
  // PATCH dispatcher methods — Wave 4
  // ---------------------------------------------------------------------------

  /**
   * Process a payment via PATCH dispatcher.
   */
  async processPayment(paymentId: string, data: ProcessPaymentInput): Promise<RentPayment> {
    const response = await apiClient.patch(`/rent-payments/${paymentId}`, {
      action: 'process',
      ...data,
    })
    return response.data?.data?.payment ?? response.data?.payment ?? response.data
  }

  /**
   * Refund a payment via PATCH dispatcher.
   */
  async refundPayment(paymentId: string, data: RefundPaymentInput): Promise<RentPayment> {
    const response = await apiClient.patch(`/rent-payments/${paymentId}`, {
      action: 'refund',
      ...data,
    })
    return response.data?.data?.payment ?? response.data?.payment ?? response.data
  }

  /**
   * Apply a late fee via PATCH dispatcher.
   */
  async applyLateFee(paymentId: string, data: ApplyLateFeeInput): Promise<RentPayment> {
    const response = await apiClient.patch(`/rent-payments/${paymentId}`, {
      action: 'apply_late_fee',
      ...data,
    })
    return response.data?.data?.payment ?? response.data?.payment ?? response.data
  }

  /**
   * Mark an async payment as cleared (bank confirmed funds).
   */
  async clearPayment(
    paymentId: string,
    clearanceReference: string,
    notes?: string,
    eventId?: string | null,
  ): Promise<RentPayment> {
    const response = await apiClient.patch(`/rent-payments/${paymentId}`, {
      action: 'clear',
      clearance_reference: clearanceReference,
      ...(notes !== undefined ? { notes } : {}),
      ...(eventId ? { event_id: eventId } : {}),
    })
    return response.data?.data?.payment ?? response.data?.payment ?? response.data
  }

  /**
   * Reverse a payment (bounced cheque, post-clearance bounce, operator error).
   */
  async reversePayment(
    paymentId: string,
    reason: string,
    notes?: string
  ): Promise<RentPayment> {
    const response = await apiClient.patch(`/rent-payments/${paymentId}`, {
      action: 'reverse',
      reason,
      ...(notes !== undefined ? { notes } : {}),
    })
    return response.data?.data?.payment ?? response.data?.payment ?? response.data
  }

  /**
   * Fetch the per-transition audit log for a payment. Drives the timeline
   * drawer — server-composed, chronologically ordered, one entry per real
   * state change (record, pending stage, clear, reverse, refund, late fee).
   */
  async getPaymentEvents(paymentId: string): Promise<RentPaymentEvent[]> {
    const response = await apiClient.get(`/rent-payments/${paymentId}/events`)
    return response.data?.data?.events ?? response.data?.events ?? []
  }

  // ===== MOBILE MONEY — RENTER SELF-SERVICE (PR #971) =====

  /**
   * List the tenant's enabled mobile-money providers. Renter-reachable.
   * Returns machine names (e.g. 'wave', 'orange_money', 'mtn_momo',
   * 'mock_momo') — may be empty when the tenant hasn't enabled any. There is
   * no separate feature flag: the "Pay with mobile money" action is gated
   * purely on this list being non-empty.
   */
  async getEnabledGateways(): Promise<string[]> {
    const response = await apiClient.get(`${this.baseUrl}/renters/me/payment-gateways`)
    const data = response.data?.data ?? {}
    return Array.isArray(data.providers) ? data.providers : []
  }

  /**
   * Initiate a mobile money payment for one of the renter's own invoices.
   * Deliberately does NOT send an amount — the server derives it from the
   * invoice. On success, `redirect_url` (when present) points to the
   * provider's hosted checkout page for redirect-model providers (Wave,
   * Orange Money); push-model providers instead return `instructions` /
   * `qr_code` for the renter to complete on their phone.
   */
  async initiateMyPayment(input: InitiateMyPaymentInput): Promise<PaymentResponse> {
    const body: Record<string, unknown> = { provider: input.provider }
    if (input.payerAlias) body.payer_alias = input.payerAlias
    else body.phone = input.phone
    if (input.leaseId) {
      // Pay-toward-account: settle FIFO across the lease; amount is optional
      // (omit → full balance). The server validates + persists the real amount.
      body.lease_id = input.leaseId
      if (typeof input.amount === 'number' && input.amount > 0) body.amount = input.amount
    } else {
      body.invoice_id = input.invoiceId
    }
    const response = await apiClient.post(`${this.baseUrl}/renters/me/payments`, body)
    return response.data?.data
  }

  /**
   * Get a lease's statement balance (arrears + current + penalties = sum of its
   * open invoices) + breakdown, for the pay-toward-account flow.
   */
  async getLeasePaymentSummary(leaseId: string): Promise<RenterLeasePaymentSummary> {
    const response = await apiClient.get(`${this.baseUrl}/renters/me/payment-summary`, {
      params: { lease_id: leaseId },
    })
    return response.data?.data
  }

  /**
   * Poll target for a renter's own payment status. NOTE: distinct from
   * getPayment() above (GET /payments/:id) — that endpoint is agency-only
   * and renters cannot reach it. Always use this for the renter portal.
   */
  async getMyPayment(paymentId: string): Promise<PaymentResponse> {
    const response = await apiClient.get(`${this.baseUrl}/renters/me/payments/${paymentId}`)
    return response.data?.data
  }

  // ===== PAYMENT METHODS =====

  /**
   * Get saved payment methods
   */
  async getPaymentMethods(): Promise<PaymentMethodDetails[]> {
    try {
      // Payment methods would typically be user-specific, not available in the current backend
      // For now, return mock data until user-specific payment method management is implemented
      console.warn('Payment methods endpoint not implemented yet, using mock data')
      return [
        {
          id: 'pm-1',
          name: 'Visa ending in 4242',
          method: 'card',
          provider: 'stripe',
          is_default: true,
          last_four: '4242',
          expiry_month: 12,
          expiry_year: 2026,
          is_verified: true,
          created_at: '2025-01-01T00:00:00Z',
          updated_at: '2025-01-01T00:00:00Z'
        }
      ]
    } catch (error) {
      console.warn('Payment methods endpoint not available, using mock data')
      return [
        {
          id: 'pm-1',
          name: 'Visa ending in 4242',
          method: 'card',
          provider: 'stripe',
          is_default: true,
          last_four: '4242',
          expiry_month: 12,
          expiry_year: 2026,
          is_verified: true,
          created_at: '2025-01-01T00:00:00Z',
          updated_at: '2025-01-01T00:00:00Z'
        }
      ]
    }
  }

  /**
   * Add new payment method
   */
  async addPaymentMethod(methodData: PaymentMethodRequest): Promise<PaymentMethodDetails> {
    const response = await apiClient.post(`${this.baseUrl}/renter/payment-methods`, methodData)
    return response.data
  }

  /**
   * Update payment method
   */
  async updatePaymentMethod(methodId: string, methodData: Partial<PaymentMethodRequest>): Promise<PaymentMethodDetails> {
    const response = await apiClient.put(`${this.baseUrl}/renter/payment-methods/${methodId}`, methodData)
    return response.data
  }

  /**
   * Delete payment method
   */
  async deletePaymentMethod(methodId: string): Promise<void> {
    await apiClient.delete(`${this.baseUrl}/renter/payment-methods/${methodId}`)
  }

  /**
   * Set default payment method
   */
  async setDefaultPaymentMethod(methodId: string): Promise<void> {
    await apiClient.put(`${this.baseUrl}/renter/payment-methods/${methodId}/default`)
  }

  // ===== SCHEDULED PAYMENTS =====

  /**
   * Get scheduled payments
   */
  async getScheduledPayments(): Promise<ScheduledPayment[]> {
    try {
      const response = await apiClient.get(`${this.baseUrl}/renter/payments/scheduled`)
      return response.data || []
    } catch (error) {
      console.warn('Scheduled payments endpoint not available')
      return []
    }
  }

  /**
   * Create scheduled payment
   */
  async createScheduledPayment(scheduleData: {
    lease_id: string
    payment_method_id: string
    amount: number
    frequency: 'monthly' | 'quarterly' | 'annually'
    start_date: string
  }): Promise<ScheduledPayment> {
    const response = await apiClient.post(`${this.baseUrl}/renter/payments/schedule`, scheduleData)
    return response.data
  }

  /**
   * Update scheduled payment
   */
  async updateScheduledPayment(scheduleId: string, updateData: Partial<ScheduledPayment>): Promise<ScheduledPayment> {
    const response = await apiClient.put(`${this.baseUrl}/renter/payments/scheduled/${scheduleId}`, updateData)
    return response.data
  }

  /**
   * Cancel scheduled payment
   */
  async cancelScheduledPayment(scheduleId: string): Promise<void> {
    await apiClient.delete(`${this.baseUrl}/renter/payments/scheduled/${scheduleId}`)
  }

  // ===== STATISTICS & ANALYTICS =====

  /**
   * Get payment statistics.
   * Derives stats from the renter portal payments endpoint (no financial:read needed).
   */
  async getPaymentStats(timeRange: '12m' | '24m' | 'all' = '12m'): Promise<PaymentStats> {
    try {
      const response = await apiClient.get('/renters/me/payments', {
        params: { limit: 100 }
      })
      const inner = response.data?.data ?? {}
      const payments = Array.isArray(inner) ? inner : (Array.isArray(inner.data) ? inner.data : [])
      const currency = getDefaultCurrency()

      let totalAmount = 0
      let latePayments = 0
      let failedPayments = 0
      const completedPayments = payments.filter((p: any) => p.status === 'paid' || p.status === 'completed')

      for (const p of completedPayments) {
        totalAmount += p.amount_paid?.amount ?? 0
      }
      for (const p of payments) {
        if (p.status === 'overdue') latePayments++
        if (p.status === 'failed') failedPayments++
      }

      const totalCount = completedPayments.length
      const avg = totalCount > 0 ? Math.round(totalAmount / totalCount) : 0
      const onTime = payments.length > 0
        ? Math.round(((payments.length - latePayments - failedPayments) / payments.length) * 100)
        : 100

      return {
        total_payments: totalCount,
        total_amount: { amount: totalAmount, currency },
        average_payment: { amount: avg, currency },
        on_time_percentage: onTime,
        late_payments: latePayments,
        failed_payments: failedPayments,
        last_12_months: [],
        payment_methods_usage: []
      }
    } catch (error) {
      console.warn('Payment stats derivation failed')
      const currency = getDefaultCurrency()
      return {
        total_payments: 0,
        total_amount: { amount: 0, currency },
        average_payment: { amount: 0, currency },
        on_time_percentage: 100,
        late_payments: 0,
        failed_payments: 0,
        last_12_months: [],
        payment_methods_usage: []
      }
    }
  }

  // ===== UTILITY METHODS =====

  /**
   * Format currency amount
   */
  formatCurrency(amount: number, currency: string = getDefaultCurrency()): string {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency
    }).format(amount)
  }

  /**
   * Format payment method display name
   */
  formatPaymentMethodName(method: PaymentMethodDetails): string {
    switch (method.method) {
      case 'card':
        return `${method.name} ending in ${method.last_four}`
      case 'bank_transfer':
        return `${method.account_name} - Bank Transfer`
      case 'orange_money':
      case 'wave':
      case 'mtn_momo':
        return `${method.method.toUpperCase()} - ${method.phone_number}`
      default:
        return method.name
    }
  }

  /**
   * Get payment status display info
   */
  getPaymentStatusInfo(status: string): { color: string; label: string } {
    switch (status) {
      case 'completed':
        return { color: 'green', label: 'Completed' }
      case 'pending':
        return { color: 'yellow', label: 'Pending' }
      case 'processing':
        return { color: 'blue', label: 'Processing' }
      case 'failed':
        return { color: 'red', label: 'Failed' }
      case 'cancelled':
        return { color: 'gray', label: 'Cancelled' }
      case 'refunded':
        return { color: 'purple', label: 'Refunded' }
      case 'disputed':
        return { color: 'orange', label: 'Disputed' }
      case 'expired':
        return { color: 'red', label: 'Expired' }
      case 'on_hold':
        return { color: 'orange', label: 'On Hold' }
      default:
        return { color: 'gray', label: 'Unknown' }
    }
  }
}

export const paymentApi = new PaymentApiService()
export default paymentApi