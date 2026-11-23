/**
 * Owner Financial Service
 * Handles all financial operations for property owners including:
 * - Statement generation and management
 * - Rental income recording
 * - Expense tracking and approval
 * - Adjustment management
 * - Balance calculations
 * - Financial summaries
 */

import type { AxiosResponse } from 'axios'
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import { formatMoney as currencyFormatMoney } from '@/utils/currency'
import type {
  MonthlyStatement,
  RentalIncome,
  PropertyExpense,
  Adjustment,
  OwnerBalance,
  FinancialSummary
} from '@/types/ownerFinancial'

// ========== Request/Response Types ==========

export interface GenerateStatementRequest {
  period_start: string // ISO 8601 date
  period_end: string
  statement_type: 'monthly' | 'quarterly' | 'annual'
  currency: string // e.g., 'XOF'
}

export interface StatementListFilters {
  page?: number
  limit?: number
  statement_type?: string
  payment_status?: string
  period_start?: string
  period_end?: string
  min_amount?: number
  max_amount?: number
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

export interface StatementListResponse {
  statements: MonthlyStatement[]
  total: number
  page: number
  limit: number
  total_pages: number
  has_next: boolean
  has_previous: boolean
}

export interface RecordRentalIncomeRequest {
  property_id: string
  property_address: string
  property_reference?: string
  monthly_rent_amount: number
  monthly_rent_currency: string
  rent_period: string
  days_in_period: number
  rent_received_amount: number
  rent_received_currency: string
  paid_date?: string
  payment_reference?: string
  outstanding_amount_amount?: number
  outstanding_amount_currency?: string
  tenant_user_id?: string
  tenant_name?: string
  commission_type: 'PERCENTAGE' | 'FIXED'
  commission_rate: number
  commission_amount_amount?: number
  commission_amount_currency?: string
  notes?: string
}

export interface RecordExpenseRequest {
  property_id?: string
  property_address?: string
  expense_type: string
  category: string
  description: string
  amount_amount: number
  amount_currency: string
  invoice_reference?: string
  invoice_date?: string
  vendor_name?: string
  vendor_id?: string
  is_approved?: boolean
  notes?: string
  metadata?: Record<string, any>
}

export interface RecordAdjustmentRequest {
  adjustment_type: string
  description: string
  amount_amount: number
  amount_currency: string
  is_credit: boolean
  reference_id?: string
  reference_type?: string
  is_approved?: boolean
  reason: string
  notes?: string
}

export interface SendStatementRequest {
  delivery_method: 'email' | 'whatsapp' | 'sms'
  format: 'pdf' | 'html'
  recipient_email?: string
  recipient_phone?: string
}

export interface FinancialSummaryFilters {
  period_start?: string
  period_end?: string
}

// ========== Service Class ==========

export class OwnerFinancialService {
  private readonly baseUrl = '/owners'

  // ========== Statement Operations ==========

  /**
   * Generate a new owner statement for a specified period
   */
  async generateStatement(
    ownerId: string,
    request: GenerateStatementRequest
  ): Promise<MonthlyStatement> {
    const response: AxiosResponse<ApiResponse<MonthlyStatement>> =
      await apiClient.post(`${this.baseUrl}/${ownerId}/statements`, request)

    return handleApiResponse(response)
  }

  /**
   * Get a specific statement by ID
   */
  async getStatement(ownerId: string, statementId: string): Promise<MonthlyStatement> {
    const response: AxiosResponse<ApiResponse<MonthlyStatement>> =
      await apiClient.get(`${this.baseUrl}/${ownerId}/statements/${statementId}`)

    return handleApiResponse(response)
  }

  /**
   * List all statements for an owner with pagination and filters
   */
  async listStatements(
    ownerId: string,
    filters?: StatementListFilters
  ): Promise<StatementListResponse> {
    const response: AxiosResponse<ApiResponse<StatementListResponse>> =
      await apiClient.get(`${this.baseUrl}/${ownerId}/statements`, {
        params: filters
      })

    return handleApiResponse(response)
  }

  /**
   * Send a statement to the owner via email, WhatsApp, or SMS
   */
  async sendStatement(
    ownerId: string,
    statementId: string,
    request: SendStatementRequest
  ): Promise<{ message: string; delivery_status: any }> {
    const response: AxiosResponse<ApiResponse<{ message: string; delivery_status: any }>> =
      await apiClient.post(
        `${this.baseUrl}/${ownerId}/statements/${statementId}/send`,
        request
      )

    return handleApiResponse(response)
  }

  /**
   * Get all pending statements for the tenant (admin/finance manager view)
   */
  async getPendingStatements(): Promise<MonthlyStatement[]> {
    const response: AxiosResponse<ApiResponse<{ statements: MonthlyStatement[]; count: number }>> =
      await apiClient.get(`${this.baseUrl}/pending-statements`)

    const data = handleApiResponse(response)
    return data.statements
  }

  // ========== Financial Operations ==========

  /**
   * Record rental income for a statement
   */
  async recordRentalIncome(
    ownerId: string,
    statementId: string,
    request: RecordRentalIncomeRequest
  ): Promise<RentalIncome> {
    const response: AxiosResponse<ApiResponse<{ rental_income: RentalIncome }>> =
      await apiClient.post(
        `${this.baseUrl}/${ownerId}/statements/${statementId}/rental-income`,
        request
      )

    const data = handleApiResponse(response)
    return data.rental_income
  }

  /**
   * Record an expense for a statement
   */
  async recordExpense(
    ownerId: string,
    statementId: string,
    request: RecordExpenseRequest
  ): Promise<PropertyExpense> {
    const response: AxiosResponse<ApiResponse<{ expense: PropertyExpense }>> =
      await apiClient.post(
        `${this.baseUrl}/${ownerId}/statements/${statementId}/expenses`,
        request
      )

    const data = handleApiResponse(response)
    return data.expense
  }

  /**
   * Record an adjustment (credit/debit) for a statement
   */
  async recordAdjustment(
    ownerId: string,
    statementId: string,
    request: RecordAdjustmentRequest
  ): Promise<Adjustment> {
    const response: AxiosResponse<ApiResponse<{ adjustment: Adjustment }>> =
      await apiClient.post(
        `${this.baseUrl}/${ownerId}/statements/${statementId}/adjustments`,
        request
      )

    const data = handleApiResponse(response)
    return data.adjustment
  }

  // ========== Approval Operations ==========

  /**
   * Approve an adjustment
   */
  async approveAdjustment(adjustmentId: string): Promise<{ message: string }> {
    const response: AxiosResponse<ApiResponse<{ message: string }>> =
      await apiClient.put(`${this.baseUrl}/adjustments/${adjustmentId}/approve`)

    return handleApiResponse(response)
  }

  // ========== Reporting Operations ==========

  /**
   * Get the current balance for an owner
   */
  async getOwnerBalance(ownerId: string): Promise<OwnerBalance> {
    const response: AxiosResponse<ApiResponse<{ balance: OwnerBalance }>> =
      await apiClient.get(`${this.baseUrl}/${ownerId}/balance`)

    const data = handleApiResponse(response)
    return data.balance
  }

  /**
   * Get comprehensive financial summary for an owner
   */
  async getFinancialSummary(
    ownerId: string,
    filters?: FinancialSummaryFilters
  ): Promise<FinancialSummary> {
    const response: AxiosResponse<ApiResponse<FinancialSummary>> =
      await apiClient.get(`${this.baseUrl}/${ownerId}/financial-summary`, {
        params: filters
      })

    return handleApiResponse(response)
  }

  // ========== Utility Methods ==========

  /**
   * Format money amount for display.
   * @deprecated Use `formatMoney` from `@/utils/currency` instead.
   */
  formatMoney(amount: number, currency: string): string {
    return currencyFormatMoney(amount, currency)
  }

  /**
   * Parse money amount for API — amounts are whole units for XOF.
   * @deprecated Use `toMinorUnits` from `@/utils/currency` instead.
   */
  parseMoney(amount: number): number {
    return Math.round(amount)
  }

  /**
   * Format statement number for display
   */
  formatStatementNumber(statementNumber: string): string {
    return statementNumber.toUpperCase()
  }

  /**
   * Get statement status badge color
   */
  getStatusColor(status: string): string {
    const statusColors: Record<string, string> = {
      draft: 'gray',
      finalized: 'blue',
      sent: 'yellow',
      paid: 'green'
    }
    return statusColors[status] || 'gray'
  }

  /**
   * Calculate net amount from gross and deductions
   */
  calculateNetAmount(
    grossAmount: number,
    expenses: number,
    commission: number,
    tax: number
  ): number {
    return grossAmount - expenses - commission - tax
  }

  /**
   * Validate statement period
   */
  validateStatementPeriod(startDate: Date, endDate: Date): boolean {
    return endDate > startDate
  }

  /**
   * Generate statement number based on period
   */
  generateStatementNumber(year: number, month: number, sequence: number): string {
    return `${year}-${month.toString().padStart(2, '0')}-${sequence.toString().padStart(3, '0')}`
  }
}

// Export singleton instance
export const ownerFinancialService = new OwnerFinancialService()

// Export type guards for runtime type checking
export const isMonthlyStatement = (obj: any): obj is MonthlyStatement => {
  return obj && typeof obj === 'object' && 'statement_number' in obj && 'owner_id' in obj
}

export const isRentalIncome = (obj: any): obj is RentalIncome => {
  return obj && typeof obj === 'object' && 'property_id' in obj && 'rent_received_amount' in obj
}

export const isPropertyExpense = (obj: any): obj is PropertyExpense => {
  return obj && typeof obj === 'object' && 'expense_type' in obj && 'category' in obj
}

export const isAdjustment = (obj: any): obj is Adjustment => {
  return obj && typeof obj === 'object' && 'adjustment_type' in obj && 'is_credit' in obj
}
