import { createApiClient, handleApiResponse, buildQueryParams } from './apiClient'
import { getDefaultCurrency } from '@/utils/currency'
import type { AxiosInstance } from 'axios'
import type { ApiResponse, PaginatedResponse } from '@/types/api'
import type {
  PropertyTax,
  PropertyTaxStatus,
  TaxExemption,
  TaxInstallment,
  TaxNotice,
  TaxAppeal,
  TaxPaymentHistory,
  CreatePropertyTaxRequest,
  UpdatePropertyTaxRequest,
  PropertyTaxFilters,
  PropertyTaxStatistics,
  PaymentMethod
} from '@/types/financial'

export interface PropertyTaxListResponse {
  propertyTaxes: PropertyTax[]
  total: number
  page: number
  limit: number
  hasMore: boolean
}

export interface TaxNoticeListResponse {
  notices: TaxNotice[]
  total: number
  page: number
  limit: number
  hasMore: boolean
}

export interface TaxPaymentRequest {
  propertyTaxId: string
  installmentIds: string[]
  amount: number
  paymentMethod: PaymentMethod
  transactionReference: string
  paymentDate?: string
}

export interface TaxAssessmentAppeal {
  propertyTaxId: string
  reason: string
  requestedValue: number
  supportingDocuments?: File[]
  hearingPreference?: 'in_person' | 'virtual' | 'written'
}

// Tax Dashboard Types for quarterly tracking
export interface QuarterlyStatusSummary {
  quarter: number
  paid: number
  partial: number
  overdue: number
  pending: number
  collectionRate: number
  dueDate: string
}

export interface TaxDashboardSummary {
  totalAssessed: number
  totalCollected: number
  outstanding: number
  penaltiesApplied: number
  propertiesTracked: number
  quarterlyStatus: QuarterlyStatusSummary[]
  year: number
}

export interface TaxInstallmentDetail {
  id: string
  // Support both snake_case (API) and camelCase (mock data) field names
  tax_account_id?: string
  taxAccountId?: string
  installment_number?: number
  installmentNumber?: number
  tax_year?: number
  taxYear?: number
  due_date?: string
  dueDate?: string
  amount: { amount: number; currency: string }
  paid_amount?: { amount: number; currency: string }
  paidAmount?: { amount: number; currency: string }
  status: 'pending' | 'paid' | 'partial' | 'overdue'
  payment_date?: string
  paymentDate?: string
  payment_reference?: string
  paymentReference?: string
  penalty_amount?: { amount: number; currency: string }
  penaltyAmount?: { amount: number; currency: string }
  notes?: string
}

export interface TaxDeclarationWithInstallments {
  id: string
  // API returns snake_case, support both for compatibility
  tax_account_id?: string
  taxAccountId?: string
  account_number?: string // NCC/Tax account number (masked: ****1234)
  accountNumber?: string
  has_account_number?: boolean // Whether account has a number set
  hasAccountNumber?: boolean
  account_number_last4?: string // Last 4 digits for display
  accountNumberLast4?: string
  filing_reference?: string
  filingReference?: string
  tax_year?: number
  taxYear?: number
  declared_amount?: { amount: number; currency: string }
  declaredAmount?: { amount: number; currency: string }
  previous_arrears?: { amount: number; currency: string }
  previousArrears?: { amount: number; currency: string }
  penalties?: { amount: number; currency: string }
  total_due?: { amount: number; currency: string }
  totalDue?: { amount: number; currency: string }
  total_paid?: { amount: number; currency: string }
  totalPaid?: { amount: number; currency: string }
  balance: { amount: number; currency: string }
  status: string
  owner_code?: string
  ownerCode?: string
  owner_name?: string
  ownerName?: string
  tax_center?: string
  taxCenter?: string
  // Property fields
  property_id?: string
  propertyId?: string
  property_code?: string
  propertyCode?: string
  property_name?: string
  propertyName?: string
  installments: TaxInstallmentDetail[] | null
  created_at?: string
  createdAt?: string
}

export interface TaxDeclarationListResponse {
  declarations: TaxDeclarationWithInstallments[]
  total: number
  limit: number
  offset: number
}

// Request interface for creating a tax declaration
export interface CreateTaxDeclarationRequest {
  taxAccountId: string
  taxYear: number
  declaredAmount: { amount: number; currency: string }
  previousArrears?: { amount: number; currency: string }
  penalties?: { amount: number; currency: string }
  filingDeadline?: string
  notes?: string
}

// Simplified TaxDeclaration interface for list views
export interface TaxDeclaration {
  id: string
  taxAccountId?: string
  accountNumber?: string // NCC/Tax account number (masked: ****1234)
  hasAccountNumber?: boolean // Whether account has a number set
  accountNumberLast4?: string // Last 4 digits for display
  taxYear: number
  ownerName?: string
  ownerCode?: string
  ownerNcc?: string
  propertyId?: string
  propertyName?: string
  propertyCode?: string
  taxCenter?: string
  annualTax?: number | { amount: number; currency: string }
  previousArrears?: number // Previous years' outstanding balance
  penalties?: number // Late payment penalties
  quarterlyAmount?: number | { amount: number; currency: string }
  totalDue?: number | { amount: number; currency: string }
  totalPaid?: number | { amount: number; currency: string }
  balance?: number | { amount: number; currency: string }
  status?: string
  hasLegalProceeding?: boolean
  legalProceedingType?: string
  installments?: Array<{
    id?: string
    quarter?: number
    due_date?: string
    amount?: { amount: number; currency: string }
    paid_amount?: { amount: number; currency: string }
    penalty_amount?: { amount: number; currency: string }
    status?: string
    has_legal_proceeding?: boolean
  }>
}

// Legal Proceedings Types
export interface LegalProceeding {
  id: string
  tax_account_id: string
  case_number: string
  proceeding_type: 'summons' | 'opposition' | 'closure' | 'seizure' | 'appeal'
  status: 'active' | 'pending' | 'resolved' | 'dismissed'
  initiated_date: string
  closed_date?: string
  amount: { amount: number; currency: string }
  description: string
  court_name: string
  judge_name?: string
  lawyer_name?: string
  outcome?: string
  documents_url?: string
  next_hearing_date?: string
  notes?: string
  created_at: string
  updated_at: string
}

export interface LegalProceedingsFilters {
  status?: string
  proceeding_type?: string
  tax_account_id?: string
  limit?: number
  offset?: number
}

export interface LegalProceedingsListResponse {
  proceedings: LegalProceeding[]
  total: number
  limit: number
  offset: number
}

export interface LegalProceedingStats {
  active_proceedings: number
  resolved_proceedings: number
  total_outstanding: { amount: number; currency: string }
  average_duration: number
  resolution_rate: number
}

export interface CreateLegalProceedingRequest {
  tax_account_id: string
  case_number: string
  proceeding_type: 'summons' | 'opposition' | 'closure' | 'seizure' | 'appeal'
  amount: { amount: number; currency: string }
  description?: string
  court_name: string
  judge_name?: string
  lawyer_name?: string
  next_hearing_date?: string
  notes?: string
}

export interface UpdateLegalProceedingRequest {
  status?: 'active' | 'pending' | 'resolved' | 'dismissed'
  amount?: { amount: number; currency: string }
  description?: string
  court_name?: string
  judge_name?: string
  lawyer_name?: string
  outcome?: string
  documents_url?: string
  next_hearing_date?: string
  notes?: string
}

// ============================================================================
// Tax Reports Types
// ============================================================================

export interface QuarterlyCollection {
  quarter: number
  quarter_name: string
  due_date: string
  assessed: { amount: number; currency: string }
  collected: { amount: number; currency: string }
  outstanding: { amount: number; currency: string }
  rate: number
  paid_count: number
  partial_count: number
  overdue_count: number
  pending_count: number
}

export interface CollectionSummaryReport {
  year: number
  total_assessed: { amount: number; currency: string }
  total_collected: { amount: number; currency: string }
  total_outstanding: { amount: number; currency: string }
  collection_rate: number
  property_count: number
  owner_count: number
  quarterly_summary: QuarterlyCollection[]
  generated_at: string
}

export interface DelinquentAccount {
  owner_code: string
  owner_name: string
  property_code?: string
  property_name?: string
  tax_center?: string
  amount_due: { amount: number; currency: string }
  amount_paid: { amount: number; currency: string }
  balance: { amount: number; currency: string }
  days_past_due: number
  oldest_overdue_date?: string
  last_payment_date?: string
  has_legal_proceeding: boolean
  tax_account_id: string
  declaration_id: string
}

export interface DelinquencyReport {
  generated_at: string
  year: number
  total_overdue: { amount: number; currency: string }
  account_count: number
  accounts: DelinquentAccount[]
}

export interface MonthlyPayment {
  month: number
  month_name: string
  amount: { amount: number; currency: string }
  count: number
}

export interface QuarterlyPayment {
  quarter: number
  quarter_name: string
  amount: { amount: number; currency: string }
  count: number
}

export interface PaymentTrendsReport {
  year: number
  total_payments: { amount: number; currency: string }
  payment_count: number
  monthly_totals: MonthlyPayment[]
  quarterly_totals: QuarterlyPayment[]
  generated_at: string
}

export interface OwnerPropertyDetail {
  property_id?: string
  property_code: string
  property_name?: string
  tax_center?: string
  assessed: { amount: number; currency: string }
  paid: { amount: number; currency: string }
  balance: { amount: number; currency: string }
  status: string
  declaration_id: string
}

export interface OwnerPaymentStatus {
  owner_id: string
  owner_code: string
  owner_name: string
  property_count: number
  total_assessed: { amount: number; currency: string }
  total_paid: { amount: number; currency: string }
  balance: { amount: number; currency: string }
  status: 'paid' | 'partial' | 'overdue' | 'pending'
  last_payment_at?: string
  properties?: OwnerPropertyDetail[]
}

export interface OwnerStatusReport {
  year: number
  total_owners: number
  owners: OwnerPaymentStatus[]
  generated_at: string
}

export interface GenerateOwnerStatementRequest {
  owner_id: string
  owner_code: string
  year: number
  language?: 'en' | 'fr'
}

export interface GenerateOwnerStatementResponse {
  document_id: string
  document_number: string
  pdf_path: string
  pdf_download_url?: string
}

export interface GenerateYearlySummaryRequest {
  year: number
  language?: 'en' | 'fr'
}

export interface GenerateYearlySummaryResponse {
  document_id: string
  document_number: string
  pdf_path: string
  pdf_download_url?: string
}

class PropertyTaxApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  /**
   * Get property taxes with filtering and pagination
   */
  async getPropertyTaxes(filters?: PropertyTaxFilters): Promise<PropertyTaxListResponse> {
    const queryParams = buildQueryParams(filters || {})
    const response = await this.client.get<ApiResponse<PaginatedResponse<PropertyTax>>>(
      `/property-taxes?${queryParams}`
    )
    const data = handleApiResponse(response)

    return {
      propertyTaxes: data.data,
      total: data.meta?.total || 0,
      page: data.meta?.page || 1,
      limit: data.meta?.limit || 10,
      hasMore: data.meta?.hasNext || false
    }
  }

  /**
   * Get a single property tax record by ID
   */
  async getPropertyTax(id: string): Promise<PropertyTax> {
    const response = await this.client.get<ApiResponse<PropertyTax>>(`/property-taxes/${id}`)
    return handleApiResponse(response)
  }

  /**
   * Get property tax by property ID and year
   */
  async getPropertyTaxByPropertyAndYear(propertyId: string, taxYear: number): Promise<PropertyTax> {
    const response = await this.client.get<ApiResponse<PropertyTax>>(
      `/property-taxes/property/${propertyId}/year/${taxYear}`
    )
    return handleApiResponse(response)
  }

  /**
   * Create a new property tax record
   */
  async createPropertyTax(taxData: CreatePropertyTaxRequest): Promise<PropertyTax> {
    const response = await this.client.post<ApiResponse<PropertyTax>>('/property-taxes', taxData)
    return handleApiResponse(response)
  }

  /**
   * Update an existing property tax record
   */
  async updatePropertyTax(id: string, updates: UpdatePropertyTaxRequest): Promise<PropertyTax> {
    const response = await this.client.patch<ApiResponse<PropertyTax>>(`/property-taxes/${id}`, updates)
    return handleApiResponse(response)
  }

  /**
   * Delete a property tax record
   */
  async deletePropertyTax(id: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(`/property-taxes/${id}`)
      handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to delete property tax record')
    }
  }

  /**
   * Add tax exemption
   */
  async addTaxExemption(propertyTaxId: string, exemption: Omit<TaxExemption, 'id'>): Promise<TaxExemption> {
    const response = await this.client.post<ApiResponse<TaxExemption>>(
      `/property-taxes/${propertyTaxId}/exemptions`,
      exemption
    )
    return handleApiResponse(response)
  }

  /**
   * Update tax exemption
   */
  async updateTaxExemption(
    propertyTaxId: string,
    exemptionId: string,
    updates: Partial<TaxExemption>
  ): Promise<TaxExemption> {
    const response = await this.client.patch<ApiResponse<TaxExemption>>(
      `/property-taxes/${propertyTaxId}/exemptions/${exemptionId}`,
      updates
    )
    return handleApiResponse(response)
  }

  /**
   * Delete tax exemption
   */
  async deleteTaxExemption(propertyTaxId: string, exemptionId: string): Promise<void> {
    const response = await this.client.delete<ApiResponse<void>>(
      `/property-taxes/${propertyTaxId}/exemptions/${exemptionId}`
    )
    handleApiResponse(response)
  }

  /**
   * Process tax payment
   */
  async processTaxPayment(paymentData: TaxPaymentRequest): Promise<TaxPaymentHistory> {
    const response = await this.client.post<ApiResponse<TaxPaymentHistory>>(
      '/property-taxes/payments',
      paymentData
    )
    return handleApiResponse(response)
  }

  /**
   * Get tax payment history
   */
  async getTaxPaymentHistory(propertyTaxId: string): Promise<TaxPaymentHistory[]> {
    const response = await this.client.get<ApiResponse<TaxPaymentHistory[]>>(
      `/property-taxes/${propertyTaxId}/payments`
    )
    return handleApiResponse(response)
  }

  /**
   * Get tax notices
   */
  async getTaxNotices(propertyTaxId?: string, filters?: any): Promise<TaxNoticeListResponse> {
    const endpoint = propertyTaxId ? `/property-taxes/${propertyTaxId}/notices` : '/property-taxes/notices'
    const queryParams = buildQueryParams(filters || {})
    const response = await this.client.get<ApiResponse<PaginatedResponse<TaxNotice>>>(
      `${endpoint}?${queryParams}`
    )
    const data = handleApiResponse(response)

    return {
      notices: data.data,
      total: data.meta?.total || 0,
      page: data.meta?.page || 1,
      limit: data.meta?.limit || 10,
      hasMore: data.meta?.hasNext || false
    }
  }

  /**
   * Add tax notice
   */
  async addTaxNotice(propertyTaxId: string, notice: Omit<TaxNotice, 'id'>): Promise<TaxNotice> {
    const response = await this.client.post<ApiResponse<TaxNotice>>(
      `/property-taxes/${propertyTaxId}/notices`,
      notice
    )
    return handleApiResponse(response)
  }

  /**
   * Update tax notice status
   */
  async updateTaxNoticeStatus(
    propertyTaxId: string,
    noticeId: string,
    status: TaxNotice['status']
  ): Promise<TaxNotice> {
    const response = await this.client.patch<ApiResponse<TaxNotice>>(
      `/property-taxes/${propertyTaxId}/notices/${noticeId}`,
      { status }
    )
    return handleApiResponse(response)
  }

  /**
   * Submit tax assessment appeal
   */
  async submitTaxAppeal(appealData: TaxAssessmentAppeal): Promise<TaxAppeal> {
    const { supportingDocuments, ...data } = appealData

    if (supportingDocuments && supportingDocuments.length > 0) {
      // Handle file uploads for supporting documents
      const formData = new FormData()
      Object.entries(data).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          formData.append(key, value.toString())
        }
      })

      supportingDocuments.forEach((file, index) => {
        formData.append(`documents[${index}]`, file)
      })

      const response = await this.client.post<ApiResponse<TaxAppeal>>(
        `/property-taxes/${appealData.propertyTaxId}/appeals`,
        formData,
        {
          headers: { 'Content-Type': 'multipart/form-data' },
          timeout: 60000
        }
      )
      return handleApiResponse(response)
    } else {
      const response = await this.client.post<ApiResponse<TaxAppeal>>(
        `/property-taxes/${appealData.propertyTaxId}/appeals`,
        data
      )
      return handleApiResponse(response)
    }
  }

  /**
   * Get tax appeals
   */
  async getTaxAppeals(propertyTaxId: string): Promise<TaxAppeal[]> {
    const response = await this.client.get<ApiResponse<TaxAppeal[]>>(
      `/property-taxes/${propertyTaxId}/appeals`
    )
    return handleApiResponse(response)
  }

  /**
   * Get property tax statistics
   */
  async getPropertyTaxStatistics(taxYear?: number): Promise<PropertyTaxStatistics> {
    const queryParams = buildQueryParams({ taxYear })
    const response = await this.client.get<ApiResponse<PropertyTaxStatistics>>(
      `/property-taxes/statistics?${queryParams}`
    )
    return handleApiResponse(response)
  }

  /**
   * Get overdue property taxes
   */
  async getOverduePropertyTaxes(): Promise<PropertyTax[]> {
    const response = await this.client.get<ApiResponse<PropertyTax[]>>('/property-taxes/overdue')
    return handleApiResponse(response)
  }

  /**
   * Calculate property tax
   */
  async calculatePropertyTax(
    assessedValue: number,
    taxRate: number,
    exemptions?: { type: string; amount: number }[]
  ): Promise<{ taxableValue: number; annualTaxAmount: number; exemptionTotal: number }> {
    const response = await this.client.post<ApiResponse<any>>(
      '/property-taxes/calculate',
      { assessedValue, taxRate, exemptions }
    )
    return handleApiResponse(response)
  }

  /**
   * Generate tax bill PDF
   */
  async generateTaxBillPDF(propertyTaxId: string): Promise<Blob> {
    const response = await this.client.get(`/property-taxes/${propertyTaxId}/bill-pdf`, {
      responseType: 'blob'
    })
    return response.data
  }

  // ============================================================================
  // Tax Dashboard & Declarations API (New endpoints for quarterly tracking)
  // ============================================================================

  /**
   * Get tax dashboard summary with quarterly status
   */
  async getTaxDashboardSummary(year?: number): Promise<TaxDashboardSummary> {
    const queryParams = buildQueryParams({ year: year || new Date().getFullYear() })
    const response = await this.client.get<ApiResponse<any>>(
      `/tax/dashboard?${queryParams}`
    )
    const raw = handleApiResponse(response)
    // API returns snake_case; normalize to camelCase expected by the interface
    return {
      totalAssessed: raw.totalAssessed ?? raw.total_assessed ?? 0,
      totalCollected: raw.totalCollected ?? raw.total_collected ?? 0,
      outstanding: raw.outstanding ?? 0,
      penaltiesApplied: raw.penaltiesApplied ?? raw.penalties_applied ?? 0,
      propertiesTracked: raw.propertiesTracked ?? raw.properties_tracked ?? 0,
      quarterlyStatus: (raw.quarterlyStatus || raw.quarterly_status || []).map((q: any) => ({
        quarter: q.quarter,
        paid: q.paid ?? 0,
        partial: q.partial ?? 0,
        overdue: q.overdue ?? 0,
        pending: q.pending ?? 0,
        collectionRate: q.collectionRate ?? q.collection_rate ?? 0,
        dueDate: q.dueDate ?? q.due_date ?? '',
      })),
      year: raw.year ?? year ?? new Date().getFullYear(),
    }
  }

  /**
   * Get tax declarations with installments for a year
   */
  async getTaxDeclarations(year?: number, limit?: number, offset?: number): Promise<TaxDeclarationListResponse> {
    const queryParams = buildQueryParams({
      year: year || new Date().getFullYear(),
      limit: limit || 20,
      offset: offset || 0
    })
    const response = await this.client.get<ApiResponse<{ declarations: TaxDeclarationWithInstallments[]; total: number; limit: number; offset: number }>>(
      `/tax/declarations?${queryParams}`
    )
    const data = handleApiResponse(response)
    return {
      declarations: data.declarations || data.items || [],
      total: data.total || 0,
      limit: data.limit || data.page_size || limit || 20,
      offset: data.offset || 0
    }
  }

  /**
   * List tax declarations with installments (simplified interface for list views)
   */
  async listDeclarations(params: { year?: number; limit?: number; offset?: number }): Promise<{ data: { declarations: TaxDeclaration[] }; total: number }> {
    const response = await this.getTaxDeclarations(params.year, params.limit, params.offset)

    // Transform to simplified TaxDeclaration format
    // Handle both snake_case (API) and camelCase (mock data) field names
    const declarations: TaxDeclaration[] = response.declarations.map(d => {
      const taxAccountId = d.tax_account_id || d.taxAccountId || ''
      const accountNumber = d.account_number || d.accountNumber || '' // Masked account number (****1234)
      const hasAccountNumber = d.has_account_number || d.hasAccountNumber || false
      const accountNumberLast4 = d.account_number_last4 || d.accountNumberLast4 || ''
      const taxYear = d.tax_year || d.taxYear || 0
      const ownerName = d.owner_name || d.ownerName || ''
      const ownerCode = d.owner_code || d.ownerCode || ''
      const filingReference = d.filing_reference || d.filingReference || ''
      const taxCenter = d.tax_center || d.taxCenter || ''
      const declaredAmount = d.declared_amount || d.declaredAmount
      const totalDue = d.total_due || d.totalDue
      const totalPaid = d.total_paid || d.totalPaid
      const previousArrears = d.previous_arrears || d.previousArrears
      const penalties = d.penalties

      // Get property info from API response (if available)
      const propertyId = d.property_id || d.propertyId || ''
      const propertyCode = d.property_code || d.propertyCode || ''
      const propertyName = d.property_name || d.propertyName || ''

      return {
        id: d.id,
        taxAccountId,
        accountNumber,
        hasAccountNumber,
        accountNumberLast4,
        taxYear,
        ownerName,
        ownerCode,
        ownerNcc: ownerCode?.slice(-4), // Last 4 digits as NCC
        propertyId,
        propertyName,
        propertyCode,
        taxCenter,
        annualTax: declaredAmount,
        previousArrears: previousArrears?.amount || 0,
        penalties: penalties?.amount || 0,
        quarterlyAmount: declaredAmount ? { amount: Math.round(declaredAmount.amount / 4), currency: declaredAmount.currency } : undefined,
        totalDue,
        totalPaid,
        balance: d.balance,
        status: d.status,
        hasLegalProceeding: false, // Not tracked in current data
        installments: (d.installments || []).map((inst, idx) => ({
          id: inst.id,
          quarter: idx + 1,
          due_date: inst.dueDate || inst.due_date,
          amount: inst.amount,
          paid_amount: inst.paidAmount || inst.paid_amount,
          penalty_amount: inst.penaltyAmount || inst.penalty_amount,
          status: inst.status
        }))
      }
    })

    return {
      data: { declarations },
      total: response.total
    }
  }

  /**
   * Record a tax payment
   */
  async recordTaxPayment(payment: {
    taxAccountId: string
    taxYear: number
    amount: number
    paymentDate: string
    paymentMonth: number
    paymentMethod?: string
    reference?: string
  }): Promise<any> {
    try {
      // Convert date-only string (YYYY-MM-DD) to RFC3339 format for backend
      const paymentDateRFC3339 = payment.paymentDate.includes('T')
        ? payment.paymentDate
        : `${payment.paymentDate}T00:00:00Z`

      const response = await this.client.post<ApiResponse<any>>('/tax/payments', {
        tax_account_id: payment.taxAccountId,
        tax_year: payment.taxYear,
        amount: { amount: payment.amount, currency: getDefaultCurrency() },
        payment_date: paymentDateRFC3339,
        payment_month: payment.paymentMonth,
        payment_method: payment.paymentMethod || 'bank_transfer',
        reference: payment.reference
      })
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Record tax payment API call failed:', error.message)
      throw error
    }
  }

  /**
   * List tax payments with optional filters
   */
  async listTaxPayments(filters?: {
    taxYear?: number
    startDate?: string
    endDate?: string
    paymentMethod?: string
    limit?: number
    offset?: number
  }): Promise<{
    payments: TaxPaymentHistory[]
    total: number
    totalPaid: number
    thisMonth: number
    average: number
  }> {
    try {
      const params = new URLSearchParams()
      if (filters?.taxYear) params.append('tax_year', filters.taxYear.toString())
      if (filters?.startDate) params.append('start_date', filters.startDate)
      if (filters?.endDate) params.append('end_date', filters.endDate)
      if (filters?.paymentMethod) params.append('payment_method', filters.paymentMethod)
      if (filters?.limit) params.append('limit', filters.limit.toString())
      if (filters?.offset) params.append('offset', filters.offset.toString())

      const queryString = params.toString()
      const url = queryString ? `/tax/payments?${queryString}` : '/tax/payments'

      const response = await this.client.get<ApiResponse<{
        payments: any[]
        total: number
        total_paid: number
        this_month: number
        average: number
      }>>(url)

      const data = handleApiResponse(response)

      // Map snake_case to camelCase
      return {
        payments: (data.payments || []).map((p: any) => ({
          id: p.id,
          taxAccountId: p.tax_account_id,
          propertyId: p.property_id || '',
          paymentReference: p.payment_reference,
          receiptNumber: p.receipt_number,
          taxYear: p.tax_year,
          amount: p.amount?.amount || 0,
          currency: p.amount?.currency || getDefaultCurrency(),
          paymentDate: p.payment_date,
          paymentMonth: p.payment_month,
          paymentMethod: p.payment_method,
          paymentStatus: p.payment_status,
          penaltyAmount: p.penalty_amount?.amount || 0,
          notes: p.notes,
          createdAt: p.created_at
        })),
        total: data.total || 0,
        totalPaid: data.total_paid || 0,
        thisMonth: data.this_month || 0,
        average: data.average || 0
      }
    } catch (error: any) {
      console.warn('List tax payments API call failed:', error.message)
      // Return empty result on error
      return {
        payments: [],
        total: 0,
        totalPaid: 0,
        thisMonth: 0,
        average: 0
      }
    }
  }

  /**
   * Create a new tax declaration for a tax account
   * This is used when creating a tax record via the form (not import)
   */
  async createTaxDeclaration(request: CreateTaxDeclarationRequest): Promise<TaxDeclarationWithInstallments> {
    try {
      const response = await this.client.post<ApiResponse<TaxDeclarationWithInstallments>>('/tax/declarations', {
        tax_account_id: request.taxAccountId,
        tax_year: request.taxYear,
        declared_amount: request.declaredAmount,
        previous_arrears: request.previousArrears || { amount: 0, currency: request.declaredAmount.currency },
        penalties: request.penalties || { amount: 0, currency: request.declaredAmount.currency },
        filing_deadline: request.filingDeadline,
        notes: request.notes
      })
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Create tax declaration API call failed:', error.message)
      throw error
    }
  }

  /**
   * Get a single tax declaration by ID
   */
  async getTaxDeclaration(id: string): Promise<TaxDeclarationWithInstallments> {
    try {
      const response = await this.client.get<ApiResponse<TaxDeclarationWithInstallments>>(`/tax/declarations/${id}`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get tax declaration API call failed:', error.message)
      throw error
    }
  }

  /**
   * Delete a tax declaration by ID
   */
  async deleteTaxDeclaration(id: string): Promise<void> {
    try {
      await this.client.delete(`/tax/declarations/${id}`)
    } catch (error: any) {
      console.warn('Delete tax declaration API call failed:', error.message)
      throw error
    }
  }

  /**
   * Bulk delete multiple tax declarations
   */
  async bulkDeleteTaxDeclarations(ids: string[]): Promise<{ deleted: number; failed: number; errors: string[] }> {
    try {
      const response = await this.client.post<ApiResponse<{ deleted: number; failed: number; errors: string[] }>>('/tax/declarations/bulk-delete', {
        ids
      })
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Bulk delete tax declarations API call failed:', error.message)
      throw error
    }
  }

  // ============================================================================
  // Legal Proceedings API Methods
  // ============================================================================

  /**
   * List legal proceedings with optional filters
   */
  async listLegalProceedings(filters?: LegalProceedingsFilters): Promise<LegalProceedingsListResponse> {
    try {
      const params = new URLSearchParams()
      if (filters?.status) params.append('status', filters.status)
      if (filters?.proceeding_type) params.append('proceeding_type', filters.proceeding_type)
      if (filters?.tax_account_id) params.append('tax_account_id', filters.tax_account_id)
      if (filters?.limit) params.append('limit', String(filters.limit))
      if (filters?.offset) params.append('offset', String(filters.offset))

      const queryString = params.toString()
      const url = queryString ? `/tax/legal-proceedings?${queryString}` : '/tax/legal-proceedings'
      const response = await this.client.get<ApiResponse<LegalProceedingsListResponse>>(url)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('List legal proceedings API call failed:', error.message)
      throw error
    }
  }

  /**
   * Get a single legal proceeding by ID
   */
  async getLegalProceeding(id: string): Promise<LegalProceeding> {
    try {
      const response = await this.client.get<ApiResponse<LegalProceeding>>(`/tax/legal-proceedings/${id}`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get legal proceeding API call failed:', error.message)
      throw error
    }
  }

  /**
   * Create a new legal proceeding
   */
  async createLegalProceeding(request: CreateLegalProceedingRequest): Promise<LegalProceeding> {
    try {
      const response = await this.client.post<ApiResponse<LegalProceeding>>('/tax/legal-proceedings', request)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Create legal proceeding API call failed:', error.message)
      throw error
    }
  }

  /**
   * Update an existing legal proceeding
   */
  async updateLegalProceeding(id: string, request: UpdateLegalProceedingRequest): Promise<LegalProceeding> {
    try {
      const response = await this.client.patch<ApiResponse<LegalProceeding>>(`/tax/legal-proceedings/${id}`, request)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update legal proceeding API call failed:', error.message)
      throw error
    }
  }

  /**
   * Delete a legal proceeding
   */
  async deleteLegalProceeding(id: string): Promise<void> {
    try {
      await this.client.delete(`/tax/legal-proceedings/${id}`)
    } catch (error: any) {
      console.warn('Delete legal proceeding API call failed:', error.message)
      throw error
    }
  }

  /**
   * Get legal proceedings for a specific tax account
   */
  async getLegalProceedingsByTaxAccount(taxAccountId: string): Promise<LegalProceeding[]> {
    try {
      const response = await this.client.get<ApiResponse<LegalProceeding[]>>(`/tax/accounts/${taxAccountId}/legal-proceedings`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get legal proceedings by tax account API call failed:', error.message)
      throw error
    }
  }

  /**
   * Get legal proceeding statistics
   */
  async getLegalProceedingStats(): Promise<LegalProceedingStats> {
    try {
      const response = await this.client.get<ApiResponse<LegalProceedingStats>>('/tax/legal-proceedings/stats')
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get legal proceeding stats API call failed:', error.message)
      throw error
    }
  }

  // ============================================================================
  // Tax Reports Methods
  // ============================================================================

  /**
   * Get collection summary report for a given year
   */
  async getCollectionSummary(year?: number): Promise<CollectionSummaryReport> {
    const queryYear = year || new Date().getFullYear()
    try {
      const response = await this.client.get<ApiResponse<CollectionSummaryReport>>(
        `/tax/reports/collection-summary?year=${queryYear}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get collection summary API call failed:', error.message)
      throw error
    }
  }

  /**
   * Get delinquency report for overdue accounts
   */
  async getDelinquencyReport(year?: number): Promise<DelinquencyReport> {
    const queryYear = year || new Date().getFullYear()
    try {
      const response = await this.client.get<ApiResponse<DelinquencyReport>>(
        `/tax/reports/delinquency?year=${queryYear}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get delinquency report API call failed:', error.message)
      throw error
    }
  }

  /**
   * Get payment trends report
   */
  async getPaymentTrends(year?: number): Promise<PaymentTrendsReport> {
    const queryYear = year || new Date().getFullYear()
    try {
      const response = await this.client.get<ApiResponse<PaymentTrendsReport>>(
        `/tax/reports/payment-trends?year=${queryYear}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get payment trends API call failed:', error.message)
      throw error
    }
  }

  /**
   * Get owner status report
   */
  async getOwnerStatusReport(year?: number, limit?: number, offset?: number): Promise<OwnerStatusReport> {
    const queryYear = year || new Date().getFullYear()
    const queryLimit = limit || 50
    const queryOffset = offset || 0
    try {
      const response = await this.client.get<ApiResponse<OwnerStatusReport>>(
        `/tax/reports/owner-status?year=${queryYear}&limit=${queryLimit}&offset=${queryOffset}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get owner status report API call failed:', error.message)
      throw error
    }
  }

  /**
   * Generate owner tax statement PDF
   */
  async generateOwnerStatement(request: GenerateOwnerStatementRequest): Promise<GenerateOwnerStatementResponse> {
    try {
      const response = await this.client.post<ApiResponse<GenerateOwnerStatementResponse>>(
        '/tax/statements/owner',
        request
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Generate owner statement API call failed:', error.message)
      throw error
    }
  }

  /**
   * Generate yearly tax summary PDF
   */
  async generateYearlySummary(request: GenerateYearlySummaryRequest): Promise<GenerateYearlySummaryResponse> {
    try {
      const response = await this.client.post<ApiResponse<GenerateYearlySummaryResponse>>(
        '/tax/statements/yearly-summary',
        request
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Generate yearly summary API call failed:', error.message)
      throw error
    }
  }

  /**
   * Export property taxes
   */
  async exportPropertyTaxes(format: 'csv' | 'excel' | 'pdf', filters?: PropertyTaxFilters): Promise<void> {
    const queryParams = buildQueryParams({ format, ...filters })
    const response = await this.client.get(`/property-taxes/export?${queryParams}`, {
      responseType: 'blob'
    })

    const blob = response.data
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `property-taxes-${Date.now()}.${format}`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  }

}

export const propertyTaxApi = new PropertyTaxApiService()

// Legacy compatibility - keep static interface for backward compatibility
export const PropertyTaxService = {
  getPropertyTaxes: (filters?: PropertyTaxFilters) => propertyTaxApi.getPropertyTaxes(filters),
  getPropertyTax: (id: string) => propertyTaxApi.getPropertyTax(id),
  getPropertyTaxByPropertyAndYear: (propertyId: string, taxYear: number) =>
    propertyTaxApi.getPropertyTaxByPropertyAndYear(propertyId, taxYear),
  createPropertyTax: (data: CreatePropertyTaxRequest) => propertyTaxApi.createPropertyTax(data),
  updatePropertyTax: (id: string, updates: UpdatePropertyTaxRequest) =>
    propertyTaxApi.updatePropertyTax(id, updates),
  deletePropertyTax: (id: string) => propertyTaxApi.deletePropertyTax(id),
  addTaxExemption: (propertyTaxId: string, exemption: Omit<TaxExemption, 'id'>) =>
    propertyTaxApi.addTaxExemption(propertyTaxId, exemption),
  updateTaxExemption: (propertyTaxId: string, exemptionId: string, updates: Partial<TaxExemption>) =>
    propertyTaxApi.updateTaxExemption(propertyTaxId, exemptionId, updates),
  processTaxPayment: (paymentData: TaxPaymentRequest) => propertyTaxApi.processTaxPayment(paymentData),
  getTaxPaymentHistory: (propertyTaxId: string) => propertyTaxApi.getTaxPaymentHistory(propertyTaxId),
  getTaxNotices: (propertyTaxId?: string, filters?: any) => propertyTaxApi.getTaxNotices(propertyTaxId, filters),
  addTaxNotice: (propertyTaxId: string, notice: Omit<TaxNotice, 'id'>) =>
    propertyTaxApi.addTaxNotice(propertyTaxId, notice),
  updateTaxNoticeStatus: (propertyTaxId: string, noticeId: string, status: TaxNotice['status']) =>
    propertyTaxApi.updateTaxNoticeStatus(propertyTaxId, noticeId, status),
  submitTaxAppeal: (appealData: TaxAssessmentAppeal) => propertyTaxApi.submitTaxAppeal(appealData),
  getTaxAppeals: (propertyTaxId: string) => propertyTaxApi.getTaxAppeals(propertyTaxId),
  getPropertyTaxStatistics: (taxYear?: number) => propertyTaxApi.getPropertyTaxStatistics(taxYear),
  getOverduePropertyTaxes: () => propertyTaxApi.getOverduePropertyTaxes(),
  calculatePropertyTax: (assessedValue: number, taxRate: number, exemptions?: any[]) =>
    propertyTaxApi.calculatePropertyTax(assessedValue, taxRate, exemptions),
  generateTaxBillPDF: (propertyTaxId: string) => propertyTaxApi.generateTaxBillPDF(propertyTaxId),
  exportPropertyTaxes: (format: 'csv' | 'excel' | 'pdf', filters?: PropertyTaxFilters) =>
    propertyTaxApi.exportPropertyTaxes(format, filters),
  // New dashboard and declarations methods
  getTaxDashboardSummary: (year?: number) => propertyTaxApi.getTaxDashboardSummary(year),
  getTaxDeclarations: (year?: number, limit?: number, offset?: number) =>
    propertyTaxApi.getTaxDeclarations(year, limit, offset),
  getTaxDeclaration: (id: string) => propertyTaxApi.getTaxDeclaration(id),
  listDeclarations: (params: { year?: number; limit?: number; offset?: number }) =>
    propertyTaxApi.listDeclarations(params),
  createTaxDeclaration: (request: CreateTaxDeclarationRequest) =>
    propertyTaxApi.createTaxDeclaration(request),
  deleteTaxDeclaration: (id: string) => propertyTaxApi.deleteTaxDeclaration(id),
  bulkDeleteTaxDeclarations: (ids: string[]) => propertyTaxApi.bulkDeleteTaxDeclarations(ids),
  recordTaxPayment: (payment: { taxAccountId: string; taxYear: number; amount: number; paymentDate: string; paymentMonth: number; paymentMethod?: string; reference?: string }) =>
    propertyTaxApi.recordTaxPayment(payment),
  listTaxPayments: (filters?: { taxYear?: number; startDate?: string; endDate?: string; paymentMethod?: string; limit?: number; offset?: number }) =>
    propertyTaxApi.listTaxPayments(filters),
  // Legal proceedings methods
  listLegalProceedings: (params?: LegalProceedingsFilters) => propertyTaxApi.listLegalProceedings(params),
  getLegalProceeding: (id: string) => propertyTaxApi.getLegalProceeding(id),
  createLegalProceeding: (request: CreateLegalProceedingRequest) => propertyTaxApi.createLegalProceeding(request),
  updateLegalProceeding: (id: string, request: UpdateLegalProceedingRequest) => propertyTaxApi.updateLegalProceeding(id, request),
  deleteLegalProceeding: (id: string) => propertyTaxApi.deleteLegalProceeding(id),
  getLegalProceedingsByTaxAccount: (taxAccountId: string) => propertyTaxApi.getLegalProceedingsByTaxAccount(taxAccountId),
  getLegalProceedingStats: () => propertyTaxApi.getLegalProceedingStats(),
  // Tax Reports methods
  getCollectionSummary: (year?: number) => propertyTaxApi.getCollectionSummary(year),
  getDelinquencyReport: (year?: number) => propertyTaxApi.getDelinquencyReport(year),
  getPaymentTrends: (year?: number) => propertyTaxApi.getPaymentTrends(year),
  getOwnerStatusReport: (year?: number, limit?: number, offset?: number) =>
    propertyTaxApi.getOwnerStatusReport(year, limit, offset),
  generateOwnerStatement: (request: GenerateOwnerStatementRequest) =>
    propertyTaxApi.generateOwnerStatement(request),
  generateYearlySummary: (request: GenerateYearlySummaryRequest) =>
    propertyTaxApi.generateYearlySummary(request)
}

// Default export for convenience
export default propertyTaxApi