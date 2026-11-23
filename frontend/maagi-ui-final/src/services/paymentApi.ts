import { apiClient } from './apiClient'
import { eventBus } from '@/utils/event-bus'
import { fromMinorUnits, toMinorUnits } from '@/utils/currency'

// ============================================================================
// Types
// ============================================================================

export interface PayerInfo {
  name: string
  email: string
  phone: string
  address?: string
  country_code?: string
}

// Financial Payment Request (matches backend DTO from Postman collection)
export interface FinancialInitiatePaymentRequest {
  amount: number // Amount in cents (int64)
  currency: 'XOF' | 'EUR' | 'USD'
  description: string
  payment_method: 'orange_money' | 'mtn_money' | 'wave' | 'card' | 'bank_transfer' | 'cash'
  provider: string // e.g., 'stripe', 'orange_money', 'mtn_money', 'wave'
  payment_type: 'rent' | 'sale' | 'commission' | 'deposit' | 'fee' | 'other'
  payer: PayerInfo
  property_id?: string
  transaction_id?: string
  invoice_id?: string
  callback_url?: string
  return_url?: string
  metadata?: Record<string, unknown>
}

// Document Payment Request (for POST /api/v1/documents/:id/pay)
export interface DocumentPaymentRequest {
  amount: number // Amount in cents
  currency: 'XOF' | 'EUR' | 'USD'
  provider: string
  payment_method: 'orange_money' | 'mtn_money' | 'wave' | 'card' | 'bank_transfer' | 'cash'
  payer_email: string
  payer_phone: string
  return_url: string // Required: Backend needs this to redirect user after payment
}

export interface RefundPaymentRequest {
  amount: number
  reason: string
}

export interface FinancialPayment {
  id: string
  payment_reference?: string // Backend uses payment_reference
  reference?: string // Legacy field
  external_reference?: string
  amount: number // Amount in cents
  currency: 'XOF' | 'EUR' | 'USD'
  description: string
  status: 'pending' | 'completed' | 'failed' | 'cancelled' | 'refunded' | 'processing' | 'expired'
  payment_method: 'orange_money' | 'mtn_money' | 'wave' | 'card' | 'bank_transfer' | 'cash'
  provider: string
  payment_type: 'rent' | 'sale' | 'commission' | 'deposit' | 'fee' | 'other'
  payer_email?: string
  payer_phone?: string
  payer_id?: string
  payee_id?: string
  processing_fee?: number
  property_id?: string
  invoice_id?: string
  contract_id?: string
  transaction_id?: string
  redirect_url?: string // For payment gateway redirects
  payment_data?: Record<string, unknown> // Additional payment gateway data
  initiated_at?: string
  processed_at?: string
  completed_at?: string
  expires_at?: string
  error_code?: string
  error_message?: string
  failure_reason?: string
  metadata?: Record<string, unknown>
  created_at: string
  updated_at: string
}

// Document Payment Response (from POST /api/v1/documents/:id/pay)
export interface DocumentPaymentResponse {
  success: boolean
  message: string
  data: {
    payment_id: string
    redirect_url?: string // For payment gateway redirects
    external_reference?: string
    payment_data?: Record<string, unknown>
    payment?: FinancialPayment
  }
}

export interface PaymentListResponse {
  success: boolean
  message: string
  data: {
    payments: FinancialPayment[]
    total: number
    page: number
    page_size: number
  }
}

export interface PaymentResponse {
  success: boolean
  message: string
  data: FinancialPayment
}

// ============================================================================
// Payment API Service
// ============================================================================

class PaymentApiService {
  private client = apiClient

  /**
   * Pay for a document (invoice)
   * Uses: POST /api/v1/documents/:id/pay
   * From Postman collection: Documents: Pay
   * This is the PRIMARY payment method for invoices/documents
   */
  async payDocument(
    documentId: string,
    request: DocumentPaymentRequest,
  ): Promise<DocumentPaymentResponse> {
    try {
      // Convert display amount to backend minor units using ISO 4217 currency exponents
      const amountInCents = toMinorUnits(request.amount, request.currency)

      // Validate amount is positive
      if (amountInCents <= 0) {
        throw new Error('Payment amount must be greater than zero')
      }

      // Ensure return_url is always provided (backend requires it for payment gateway redirect)
      const returnUrl =
        request.return_url || `${window.location.origin}/payment/return?invoiceId=${documentId}`

      const response = await this.client.post(`/documents/${documentId}/pay`, {
        amount: amountInCents,
        currency: request.currency,
        provider: request.provider,
        payment_method: request.payment_method,
        payer_email: request.payer_email,
        payer_phone: request.payer_phone,
        return_url: returnUrl, // Always include return_url - backend needs it for gateway redirect
      })

      // Extract response data - Postman collection shows structure:
      // { success: true, message: "...", data: { payment_id, redirect_url, external_reference, payment_data, payment } }
      const responseData = response.data?.data || response.data

      // Extract payment_id - can be in data.payment_id or data.id
      const extractedPaymentId = responseData.payment_id || responseData.id || ''

      // Emit payment events
      if (extractedPaymentId) {
        eventBus.emit('payment:initiated', {
          paymentId: extractedPaymentId,
          documentId: documentId,
          amount: request.amount,
          currency: request.currency,
        })
      }

      // If redirect_url is provided, the payment gateway will handle the redirect
      if (responseData.redirect_url) {
      }

      // Return response matching Postman collection format
      return {
        success: response.data?.success !== false, // Default to true if not specified
        message: response.data?.message || 'Payment initiated successfully',
        data: {
          payment_id: extractedPaymentId,
          redirect_url: responseData.redirect_url || undefined,
          external_reference: responseData.external_reference || undefined,
          payment_data: responseData.payment_data || undefined,
          payment: responseData.payment
            ? this.mapBackendPaymentToFinancialPayment(responseData.payment)
            : undefined,
        },
      }
    } catch (error: unknown) {
      console.error('Failed to pay document:', error)

      // Extract error information
      const axiosError = error as {
        response?: { status?: number; data?: { message?: string; error?: string } }
        message?: string
      }
      const statusCode = axiosError?.response?.status
      const errorMessage =
        axiosError?.response?.data?.message ||
        axiosError?.response?.data?.error ||
        axiosError?.message

      // Handle specific HTTP status codes
      let userFriendlyMessage = 'Payment failed. Please try again.'

      if (statusCode === 400) {
        userFriendlyMessage =
          errorMessage || 'Invalid payment request. Please check your payment details.'
      } else if (statusCode === 401) {
        userFriendlyMessage = 'Authentication required. Please log in and try again.'
      } else if (statusCode === 403) {
        userFriendlyMessage = 'You do not have permission to process this payment.'
      } else if (statusCode === 404) {
        userFriendlyMessage = 'Invoice not found. Please contact your property manager.'
      } else if (statusCode === 422) {
        userFriendlyMessage = errorMessage || 'Invalid payment data. Please check all fields.'
      } else if (statusCode === 500) {
        userFriendlyMessage = 'Server error. Please try again later or contact support.'
      } else if (errorMessage) {
        userFriendlyMessage = errorMessage
      }

      eventBus.emit('payment:failed', {
        paymentId: 'unknown',
        reason: userFriendlyMessage,
      })

      throw new Error(userFriendlyMessage)
    }
  }

  /**
   * Initiate a financial payment
   * Uses: POST /api/v1/payments
   * From Postman collection: Initiate Payment
   */
  async initiateFinancialPayment(
    request: FinancialInitiatePaymentRequest,
  ): Promise<FinancialPayment> {
    try {
      // Convert display amount to backend minor units using ISO 4217 currency exponents
      const amountInCents = toMinorUnits(request.amount, request.currency)

      // Validate amount is positive
      if (amountInCents <= 0) {
        throw new Error('Payment amount must be greater than zero')
      }

      const response = await this.client.post('/payments', {
        amount: amountInCents,
        currency: request.currency,
        description: request.description,
        payment_method: request.payment_method,
        provider: request.provider,
        payment_type: request.payment_type,
        payer: {
          name: request.payer.name,
          email: request.payer.email,
          phone: request.payer.phone,
          address: request.payer.address,
          country_code: request.payer.country_code,
        },
        property_id: request.property_id,
        transaction_id: request.transaction_id,
        invoice_id: request.invoice_id,
        callback_url: request.callback_url,
        return_url: request.return_url || `${window.location.origin}/payment/return`,
        metadata: request.metadata,
      })

      const paymentData = response.data?.data || response.data
      const payment = this.mapBackendPaymentToFinancialPayment(paymentData)

      // Emit payment events
      eventBus.emit('payment:initiated', {
        paymentId: payment.id,
        amount: request.amount,
        currency: request.currency,
      })

      // If redirect_url is provided, the payment gateway will handle the redirect
      if (payment.redirect_url) {
      }

      return payment
    } catch (error: unknown) {
      console.error('Failed to initiate financial payment:', error)

      // Extract error information
      const axiosError = error as {
        response?: { status?: number; data?: { message?: string; error?: string } }
        message?: string
      }
      const statusCode = axiosError?.response?.status
      const errorMessage =
        axiosError?.response?.data?.message ||
        axiosError?.response?.data?.error ||
        axiosError?.message

      // Handle specific HTTP status codes
      let userFriendlyMessage = 'Payment initiation failed. Please try again.'

      if (statusCode === 400) {
        userFriendlyMessage =
          errorMessage || 'Invalid payment request. Please check your payment details.'
      } else if (statusCode === 401) {
        userFriendlyMessage = 'Authentication required. Please log in and try again.'
      } else if (statusCode === 403) {
        userFriendlyMessage = 'You do not have permission to initiate this payment.'
      } else if (statusCode === 404) {
        userFriendlyMessage = 'Resource not found. Please verify the payment details.'
      } else if (statusCode === 422) {
        userFriendlyMessage = errorMessage || 'Invalid payment data. Please check all fields.'
      } else if (statusCode === 500) {
        userFriendlyMessage = 'Server error. Please try again later or contact support.'
      } else if (errorMessage) {
        userFriendlyMessage = errorMessage
      }

      eventBus.emit('payment:failed', {
        paymentId: 'unknown',
        reason: userFriendlyMessage,
      })

      throw new Error(userFriendlyMessage)
    }
  }

  /**
   * Get financial payment by ID
   * Uses: GET /api/v1/payments/:id
   * From Postman collection: Get Payment
   */
  async getFinancialPaymentById(paymentId: string): Promise<FinancialPayment> {
    try {
      const response = await this.client.get(`/payments/${paymentId}`)
      const paymentData = response.data?.data || response.data
      return this.mapBackendPaymentToFinancialPayment(paymentData)
    } catch (error: unknown) {
      console.error('Failed to fetch financial payment:', error)

      // Extract error information
      const axiosError = error as {
        response?: { status?: number; data?: { message?: string; error?: string } }
        message?: string
      }
      const statusCode = axiosError?.response?.status
      const errorMessage =
        axiosError?.response?.data?.message ||
        axiosError?.response?.data?.error ||
        axiosError?.message

      // Handle specific HTTP status codes
      let userFriendlyMessage = 'Failed to fetch payment details.'

      if (statusCode === 400) {
        userFriendlyMessage = errorMessage || 'Invalid payment ID.'
      } else if (statusCode === 401) {
        userFriendlyMessage = 'Authentication required. Please log in and try again.'
      } else if (statusCode === 403) {
        userFriendlyMessage = 'You do not have permission to view this payment.'
      } else if (statusCode === 404) {
        userFriendlyMessage = 'Payment not found.'
      } else if (statusCode === 500) {
        userFriendlyMessage = 'Server error. Please try again later.'
      } else if (errorMessage) {
        userFriendlyMessage = errorMessage
      }

      throw new Error(userFriendlyMessage)
    }
  }

  /**
   * List financial payments
   * Uses: GET /api/v1/payments
   * From Postman collection: List Payments
   * Supports query params: status, provider, page, page_size
   */
  async listFinancialPayments(
    filters: {
      status?:
        | 'pending'
        | 'completed'
        | 'failed'
        | 'cancelled'
        | 'refunded'
        | 'processing'
        | 'expired'
      provider?: string
      page?: number
      page_size?: number
    } = {},
  ): Promise<PaymentListResponse> {
    try {
      const params: Record<string, unknown> = {}

      if (filters.status) params.status = filters.status
      if (filters.provider) params.provider = filters.provider
      if (filters.page) params.page = filters.page
      if (filters.page_size) params.page_size = filters.page_size

      const response = await this.client.get('/payments', { params })
      const responseData = response.data?.data || response.data

      return {
        success: true,
        message: response.data?.message || 'Payments retrieved successfully',
        data: {
          payments: (responseData.items || responseData.payments || []).map((p: any) =>
            this.mapBackendPaymentToFinancialPayment(p),
          ),
          total: responseData.total_count || responseData.total || 0,
          page: responseData.page || filters.page || 1,
          page_size: responseData.page_size || filters.page_size || 10,
        },
      }
    } catch (error: unknown) {
      console.error('Failed to list financial payments:', error)

      // Extract error information
      const axiosError = error as {
        response?: { status?: number; data?: { message?: string; error?: string } }
        message?: string
      }
      const statusCode = axiosError?.response?.status
      const errorMessage =
        axiosError?.response?.data?.message ||
        axiosError?.response?.data?.error ||
        axiosError?.message

      // Handle specific HTTP status codes
      let userFriendlyMessage = 'Failed to retrieve payments.'

      if (statusCode === 400) {
        userFriendlyMessage = errorMessage || 'Invalid filter parameters.'
      } else if (statusCode === 401) {
        userFriendlyMessage = 'Authentication required. Please log in and try again.'
      } else if (statusCode === 403) {
        userFriendlyMessage = 'You do not have permission to view payments.'
      } else if (statusCode === 500) {
        userFriendlyMessage = 'Server error. Please try again later.'
      } else if (errorMessage) {
        userFriendlyMessage = errorMessage
      }

      throw new Error(userFriendlyMessage)
    }
  }

  /**
   * Refund a payment (full or partial)
   * Uses: POST /api/v1/payments/:id/refund
   */
  async refundPayment(paymentId: string, request: RefundPaymentRequest): Promise<FinancialPayment> {
    try {
      const amountInCents = toMinorUnits(request.amount, 'XOF')

      const response = await this.client.post(`/payments/${paymentId}/refund`, {
        amount: amountInCents,
        reason: request.reason,
      })

      const paymentData = response.data?.data || response.data
      const payment = this.mapBackendPaymentToFinancialPayment(paymentData)

      eventBus.emit('payment:refunded', {
        paymentId: paymentId,
        refundAmount: request.amount,
      })

      eventBus.emit('data:refresh:payments', {})

      return payment
    } catch (error: unknown) {
      console.error('Failed to refund payment:', error)

      // Extract error information
      const axiosError = error as {
        response?: { status?: number; data?: { message?: string; error?: string } }
        message?: string
      }
      const statusCode = axiosError?.response?.status
      const errorMessage =
        axiosError?.response?.data?.message ||
        axiosError?.response?.data?.error ||
        axiosError?.message

      // Handle specific HTTP status codes
      let userFriendlyMessage = 'Failed to refund payment.'

      if (statusCode === 400) {
        userFriendlyMessage =
          errorMessage || 'Invalid refund request. Please check the refund amount.'
      } else if (statusCode === 401) {
        userFriendlyMessage = 'Authentication required. Please log in and try again.'
      } else if (statusCode === 403) {
        userFriendlyMessage = 'You do not have permission to refund this payment.'
      } else if (statusCode === 404) {
        userFriendlyMessage = 'Payment not found.'
      } else if (statusCode === 422) {
        userFriendlyMessage =
          errorMessage ||
          'Cannot refund this payment. It may already be refunded or not eligible for refund.'
      } else if (statusCode === 500) {
        userFriendlyMessage = 'Server error. Please try again later or contact support.'
      } else if (errorMessage) {
        userFriendlyMessage = errorMessage
      }

      throw new Error(userFriendlyMessage)
    }
  }

  /**
   * Map backend PaymentResponse to frontend FinancialPayment format
   * Handles financial module payment responses from Postman collection
   */
  private mapBackendPaymentToFinancialPayment(payment: any): FinancialPayment {
    // Convert backend minor units to display amount using ISO 4217 currency exponents
    const currency = (payment.currency || 'XOF') as 'XOF' | 'EUR' | 'USD'
    const amount = payment.amount ? fromMinorUnits(payment.amount, currency) : 0

    return {
      id: payment.id || payment.ID || '',
      payment_reference: payment.payment_reference,
      reference: payment.payment_reference || payment.external_reference || payment.id || '',
      external_reference: payment.external_reference,
      amount: amount,
      currency,
      description: payment.description || '',
      status: this.mapPaymentStatus(payment.status),
      payment_method: (payment.payment_method || 'cash') as any,
      provider: payment.provider || 'internal',
      payment_type: (payment.payment_type || 'other') as any,
      payer_email: payment.payer_email,
      payer_phone: payment.payer_phone,
      payer_id: payment.payer_id,
      payee_id: payment.payee_id,
      property_id: payment.property_id,
      invoice_id: payment.invoice_id,
      contract_id: payment.contract_id,
      transaction_id: payment.transaction_id,
      redirect_url: payment.redirect_url,
      payment_data: payment.payment_data,
      initiated_at: payment.initiated_at,
      processed_at: payment.processed_at,
      completed_at: payment.completed_at,
      expires_at: payment.expires_at,
      error_code: payment.error_code,
      error_message: payment.error_message,
      failure_reason: payment.failure_reason,
      metadata: payment.metadata,
      created_at: payment.created_at || new Date().toISOString(),
      updated_at: payment.updated_at || new Date().toISOString(),
    }
  }

  /**
   * Map backend payment status to frontend status
   */
  private mapPaymentStatus(
    status: string,
  ): 'pending' | 'completed' | 'failed' | 'cancelled' | 'refunded' | 'processing' | 'expired' {
    const statusLower = (status || '').toLowerCase()
    if (
      statusLower.includes('paid') ||
      statusLower.includes('completed') ||
      statusLower === 'completed'
    )
      return 'completed'
    if (statusLower.includes('processing') || statusLower === 'processing') return 'processing'
    if (statusLower.includes('failed') || statusLower === 'failed') return 'failed'
    if (
      statusLower.includes('cancelled') ||
      statusLower.includes('canceled') ||
      statusLower === 'cancelled'
    )
      return 'cancelled'
    if (statusLower.includes('refunded') || statusLower === 'refunded') return 'refunded'
    if (statusLower.includes('expired') || statusLower === 'expired') return 'expired'
    return 'pending'
  }
}

export const paymentApi = new PaymentApiService()
