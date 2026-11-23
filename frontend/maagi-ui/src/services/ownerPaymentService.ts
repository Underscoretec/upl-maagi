/**
 * Owner Payment Service
 * Handles payment wave processing, transfer orders, and payment scheduling
 * for property owner financial automation
 */

import type { AxiosResponse } from 'axios'
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import { formatMoney as currencyFormatMoney } from '@/utils/currency'
import type {
  PaymentScheduleType,
  PaymentSchedule,
  TransferOrder,
  PaymentCenterKPIResponse,
  FinancialDashboardKPIResponse,
  PaymentBatchDetail,
  RetryFailedResponse,
  MarkBatchCompletedResponse,
  GenerateStatementRequest,
  StatementGenerationResponse,
} from '@/types/ownerFinancial'
import type { Money } from '@/types/payments'

// ========== Request/Response Types ==========

export interface PaymentWaveSchedule {
  month: number
  year: number
  wave_11: WaveScheduleInfo
  wave_20: WaveScheduleInfo
}

export interface WaveScheduleInfo {
  date: string // ISO date
  total_owners: number
  estimated_amount: Money
  status: 'pending' | 'scheduled' | 'processing' | 'completed'
  owners: Array<{
    owner_id: string
    owner_name: string
    estimated_payment: Money
  }>
}

export interface CreateTransferOrdersRequest {
  payment_wave_id?: string
  owner_ids?: string[] // Create transfer orders for specific owners
  grouping: 'by_bank' | 'single' // Group by bank or single order
  format: 'csv' | 'pdf' | 'both' // Export format
  require_approval?: boolean
}

export interface TransferOrdersResponse {
  transfer_orders: TransferOrder[]
  total_amount: Money
  file_urls: {
    csv?: string
    pdf?: string
  }
  requires_approval: boolean
}

export interface OwnerPaymentScheduleInfo {
  owner_id: string
  schedule_type: PaymentScheduleType
  payment_day_1: number // 11
  payment_day_2: number // 20
  is_active: boolean
  auto_generate: boolean
  preferred_payment_method?: string
  bank_account_id?: string
  minimum_amount?: Money
  hold_threshold?: Money
  last_executed?: string
  next_execution: string
  configuration?: Record<string, any>
  notes?: string
}

export interface UpdatePaymentScheduleRequest {
  schedule_type?: PaymentScheduleType
  payment_day_1?: number
  payment_day_2?: number
  is_active?: boolean
  auto_generate?: boolean
  preferred_payment_method?: string
  bank_account_id?: string
  minimum_amount_amount?: number
  minimum_amount_currency?: string
  hold_threshold_amount?: number
  hold_threshold_currency?: string
  notes?: string
}

// ========== Service Class ==========

export class OwnerPaymentService {
  private readonly baseUrl = '/owners'

  // ========== Payment Center KPI Operations (P0a) ==========

  /**
   * Get the four Payment Center KPIs from financial.transactions.
   *
   * Period resolution order (mirrors backend):
   *  1. allTime=true → unbounded
   *  2. dateFrom + dateTo provided → use them
   *  3. year + month provided → that calendar month
   *  4. fallback → last completed calendar month
   */
  async getPaymentCenterKPI(params?: {
    year?: number
    month?: number
    dateFrom?: string
    dateTo?: string
    allTime?: boolean
  }): Promise<PaymentCenterKPIResponse> {
    const response = await apiClient.get<ApiResponse<PaymentCenterKPIResponse>>(
      '/payments/center-kpi',
      { params }
    )
    return handleApiResponse(response)
  }

  // ========== Financial Dashboard Operations ==========

  /**
   * Get financial dashboard data aggregated across all owners for the tenant
   * @deprecated Use getFinancialDashboardKPI instead — this endpoint does not exist on the backend.
   */
  async getFinancialDashboard(period?: { month: number; year: number } | string): Promise<any> {
    let month: number
    let year: number

    if (period && typeof period === 'object') {
      month = period.month
      year = period.year
    } else {
      month = new Date().getMonth() + 1
      year = new Date().getFullYear()
    }

    const response = await apiClient.get<ApiResponse<any>>(
      `${this.baseUrl}/financial-dashboard`,
      { params: { month, year } }
    )
    return handleApiResponse(response)
  }

  // ========== Financial Dashboard KPI Operations (P0b) ==========

  /**
   * Get the Aperçu Financier KPI values from financial.transactions (P0b).
   *
   * Period resolution order (mirrors backend / P0a):
   *  1. allTime=true → unbounded
   *  2. year + month provided → that calendar month
   *  3. fallback → last completed calendar month (backend default)
   */
  async getFinancialDashboardKPI(params?: {
    year?: number
    month?: number
    dateFrom?: string
    dateTo?: string
    allTime?: boolean
  }): Promise<FinancialDashboardKPIResponse> {
    // Backend reads snake_case query params (c.Query("all_time"), "date_from",
    // "date_to"). Axios serializes JS keys verbatim, so we map at the wire
    // boundary — JS keeps camelCase, backend keeps snake_case.
    const wire: Record<string, string | number | boolean> = {}
    if (params?.year !== undefined) wire.year = params.year
    if (params?.month !== undefined) wire.month = params.month
    if (params?.dateFrom !== undefined) wire.date_from = params.dateFrom
    if (params?.dateTo !== undefined) wire.date_to = params.dateTo
    if (params?.allTime !== undefined) wire.all_time = params.allTime
    const response = await apiClient.get<ApiResponse<FinancialDashboardKPIResponse>>(
      '/financial/dashboard-kpi',
      { params: wire }
    )
    return handleApiResponse(response)
  }

  /**
   * Process a payment batch
   * Note: This is a placeholder that will be implemented when the API is available
   */
  async processPaymentBatch(_batchId: string): Promise<any> {
    // TODO: Implement when API endpoint is available
    throw new Error('Payment batch processing API not yet implemented')
  }

  // ========== Batch Payout UX (P6) ==========

  /**
   * Get the current status and per-row detail for a running or completed batch.
   * GET /api/v1/payment-batches/{id}
   */
  async getPaymentBatchDetail(batchId: string): Promise<PaymentBatchDetail> {
    const response = await apiClient.get<ApiResponse<PaymentBatchDetail>>(
      `/payment-batches/${batchId}`
    )
    return handleApiResponse(response)
  }

  /**
   * Retry only the failed rows of a batch.
   * POST /api/v1/payment-batches/{id}/retry-failed
   * Idempotent: calling twice on the same batch produces no duplicates.
   */
  async retryFailedBatchRows(batchId: string): Promise<RetryFailedResponse> {
    const response = await apiClient.post<ApiResponse<RetryFailedResponse>>(
      `/payment-batches/${batchId}/retry-failed`
    )
    return handleApiResponse(response)
  }

  /**
   * P7: Mark a batch as completed, recording payment metadata and triggering
   * auto-statement generation for all succeeded owner rows.
   * POST /api/v1/payment-batches/{id}/complete
   * Idempotent: re-calling for an already-completed batch returns stored counts.
   */
  async markBatchCompleted(
    batchId: string,
    opts?: { payment_method?: string; external_reference?: string }
  ): Promise<MarkBatchCompletedResponse> {
    const response = await apiClient.post<ApiResponse<MarkBatchCompletedResponse>>(
      `/payment-batches/${batchId}/complete`,
      opts ?? {}
    )
    return handleApiResponse(response)
  }

  // ========== Payment Wave Operations ==========
  // NOTE: The statement-wave "process" flow (POST /payment-waves/process) is
  // DEPRECATED (HTTP 410, code PAYMENT_WAVE_PROCESS_DEPRECATED). The canonical
  // owner-payout path is the Payment Center "Prepare Wave" drawer, which calls
  // disbursementApi.create() per owner (see PrepareWaveDrawer.vue). Only the
  // read-only schedule lookup below remains.

  /**
   * Get payment wave schedule for a specific month
   * Shows both waves (11th and 20th) with estimated amounts
   */
  async getPaymentWaveSchedule(month: number, year: number): Promise<PaymentWaveSchedule> {
    const response: AxiosResponse<ApiResponse<{ schedule: PaymentWaveSchedule }>> =
      await apiClient.get(`${this.baseUrl}/payment-waves/schedule`, {
        params: { month, year }
      })

    const data = handleApiResponse(response)
    return data.schedule
  }

  // ========== Transfer Order Operations ==========

  /**
   * Create transfer orders for batch processing
   * Groups payments by bank and generates CSV/PDF files
   * for upload to banking systems
   */
  async createTransferOrders(request: CreateTransferOrdersRequest): Promise<TransferOrdersResponse> {
    const response: AxiosResponse<ApiResponse<{ transfer_orders: TransferOrdersResponse }>> =
      await apiClient.post(`${this.baseUrl}/transfer-orders`, request)

    const data = handleApiResponse(response)
    return data.transfer_orders
  }

  // ========== Payment Schedule Management ==========

  /**
   * Get payment schedule configuration for a specific owner
   */
  async getOwnerPaymentSchedule(ownerId: string): Promise<OwnerPaymentScheduleInfo> {
    const response: AxiosResponse<ApiResponse<{ payment_schedule: OwnerPaymentScheduleInfo }>> =
      await apiClient.get(`${this.baseUrl}/${ownerId}/payment-schedule`)

    const data = handleApiResponse(response)
    return data.payment_schedule
  }

  /**
   * Update payment schedule configuration for an owner
   */
  async updateOwnerPaymentSchedule(
    ownerId: string,
    updates: UpdatePaymentScheduleRequest
  ): Promise<OwnerPaymentScheduleInfo> {
    const response: AxiosResponse<
      ApiResponse<{ message: string; schedule: OwnerPaymentScheduleInfo }>
    > = await apiClient.put(`${this.baseUrl}/${ownerId}/payment-schedule`, updates)

    const data = handleApiResponse(response)
    return data.schedule
  }

  // ========== Utility Methods ==========

  /**
   * Get next payment wave dates
   */
  getNextPaymentDates(): {
    wave11: { date: string; type: PaymentScheduleType }
    wave20: { date: string; type: PaymentScheduleType }
  } {
    const now = new Date()
    const currentMonth = now.getMonth()
    const currentYear = now.getFullYear()
    const currentDay = now.getDate()

    let wave11Month = currentMonth
    let wave11Year = currentYear
    let wave20Month = currentMonth
    let wave20Year = currentYear

    // If we're past the 11th, move to next month
    if (currentDay > 11) {
      wave11Month = currentMonth === 11 ? 0 : currentMonth + 1
      wave11Year = currentMonth === 11 ? currentYear + 1 : currentYear
    }

    // If we're past the 20th, move to next month
    if (currentDay > 20) {
      wave20Month = currentMonth === 11 ? 0 : currentMonth + 1
      wave20Year = currentMonth === 11 ? currentYear + 1 : currentYear
    }

    const wave11Date = new Date(wave11Year, wave11Month, 11).toISOString().split('T')[0]
    const wave20Date = new Date(wave20Year, wave20Month, 20).toISOString().split('T')[0]

    return {
      wave11: { date: wave11Date, type: 'PAYMENT_11' },
      wave20: { date: wave20Date, type: 'PAYMENT_20' }
    }
  }

  /**
   * Calculate which payment wave an owner belongs to
   */
  getOwnerPaymentWave(ownerId: string, paymentDay?: number): PaymentScheduleType {
    // If payment day is specified, use it
    if (paymentDay) {
      return paymentDay === 11 ? 'PAYMENT_11' : 'PAYMENT_20'
    }

    // Default logic: distribute evenly
    // In real implementation, this would come from owner preferences
    const hash = ownerId.split('').reduce((acc, char) => acc + char.charCodeAt(0), 0)
    return hash % 2 === 0 ? 'PAYMENT_11' : 'PAYMENT_20'
  }

  /**
   * Format money amount for display
   */
  /**
   * @deprecated Use `formatMoney` from `@/utils/currency` instead.
   */
  formatMoney(money: Money): string {
    return currencyFormatMoney(money)
  }

  /**
   * Get payment wave status badge color
   */
  getWaveStatusColor(status: string): string {
    const colors: Record<string, string> = {
      pending: 'gray',
      scheduled: 'blue',
      processing: 'yellow',
      completed: 'green',
      failed: 'red'
    }
    return colors[status] || 'gray'
  }

  /**
   * Calculate days until next payment wave
   */
  getDaysUntilWave(waveType: PaymentScheduleType): number {
    const now = new Date()
    const targetDay = waveType === 'PAYMENT_11' ? 11 : 20
    const currentDay = now.getDate()

    let daysUntil = targetDay - currentDay

    // If we've passed this month's wave, calculate for next month
    if (daysUntil < 0) {
      const nextMonth = new Date(now.getFullYear(), now.getMonth() + 1, targetDay)
      daysUntil = Math.ceil((nextMonth.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
    }

    return daysUntil
  }

  /**
   * Download transfer order file
   */
  async downloadTransferOrder(url: string, filename: string): Promise<void> {
    try {
      const response = await apiClient.get(url, {
        responseType: 'blob'
      })

      // Create download link
      const blob = new Blob([response.data])
      const downloadUrl = window.URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = downloadUrl
      link.download = filename
      link.click()
      window.URL.revokeObjectURL(downloadUrl)
    } catch (error) {
      console.error('Failed to download transfer order:', error)
      throw error
    }
  }

  /**
   * Check if a payment wave can be processed
   */
  canProcessWave(waveDate: string): boolean {
    const now = new Date()
    const waveDateTime = new Date(waveDate)

    // Can process up to 2 days before the wave date
    const twoDaysBeforeWave = new Date(waveDateTime)
    twoDaysBeforeWave.setDate(twoDaysBeforeWave.getDate() - 2)

    return now >= twoDaysBeforeWave
  }

  /**
   * Get payment schedule type label
   */
  getScheduleTypeLabel(type: PaymentScheduleType): string {
    return type === 'PAYMENT_11' ? 'Wave 1 (11th)' : 'Wave 2 (20th)'
  }

  /**
   * P9: Generate an owner statement for a specific period.
   *
   * Forwards include_empty to the backend:
   *   include_empty=true  (default) → active-lease properties appear even with no recovered rent.
   *   include_empty=false           → only properties with collected rent appear.
   */
  async generateStatement(request: GenerateStatementRequest): Promise<StatementGenerationResponse> {
    const { ownerId, month, year, includeProperties, format, include_empty } = request

    // Build period dates from month/year
    const periodStart = new Date(year, month - 1, 1).toISOString().split('T')[0]
    const lastDay = new Date(year, month, 0).getDate()
    const periodEnd = new Date(year, month - 1, lastDay).toISOString().split('T')[0]

    const body: Record<string, unknown> = {
      period_start: periodStart,
      period_end: periodEnd,
      statement_type: 'monthly',
      include_empty: include_empty !== false, // default true
    }
    if (includeProperties?.length) {
      body['include_properties'] = includeProperties
    }
    if (format) {
      body['format'] = format
    }

    const response = await apiClient.post<ApiResponse<StatementGenerationResponse>>(
      `/owners/${ownerId}/statements`,
      body,
    )
    return handleApiResponse(response)
  }
}

// Export singleton instance
export const ownerPaymentService = new OwnerPaymentService()

// Export default for backward compatibility
export default ownerPaymentService
