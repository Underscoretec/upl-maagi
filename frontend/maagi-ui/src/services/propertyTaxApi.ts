import { createApiClient, handleApiResponse, buildQueryParams } from './apiClient'
import { uploadFile } from './fileUploadService'
import { getDefaultCurrency } from '@/utils/currency'
import type { AxiosInstance } from 'axios'
import type { DeclarationFeesReport, TaxRate, TaxpayerCategory } from '@/features/property-tax/utils/fiscal'
import type {
  DgiNotice,
  FiscalYear,
  Instalment,
  NoticeLineInput,
  OpenFiscalYearResult,
  Paged,
  RecordNoticeInput,
  RecordNoticeResult,
  TaxFile,
  TaxFileDetail
} from '@/features/property-tax/utils/taxFiles'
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
  owner_salutation?: string | null
  ownerSalutation?: string | null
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
  declaration_number?: string
  payment_status?: DeclarationPaymentStatus
  owner_declaration_count?: number
  has_legal_proceeding?: boolean
  legal_proceeding_type?: string
}

/** Payment status of a declaration, worked out by the API from its installments. */
export type DeclarationPaymentStatus = 'paid' | 'partial' | 'due' | 'overdue'

/** Filters and page of the Declarations screen (GET /tax/declarations). Empty values are not sent. */
export interface DeclarationListQuery {
  year: number
  page: number
  pageSize: number
  search?: string
  status?: string
  quarter?: string | number
  taxCenter?: string
  legalStatus?: string
  ownerCode?: string
}

/** Declarations per payment status over every filter except status. */
export interface DeclarationStatusCounts {
  paid: number
  partial: number
  due: number
  overdue: number
}

export interface DeclarationListPage {
  declarations: TaxDeclaration[]
  total: number
  page: number
  pageSize: number
  statusCounts: DeclarationStatusCounts
  taxCenters: string[]
}

export interface TaxDeclarationListResponse {
  declarations: TaxDeclarationWithInstallments[]
  total: number
  limit: number
  offset: number
}

// Request interface for creating a tax declaration
/** A tax centre or accounting post of the tax authority (country pack). */
export interface TaxAuthorityOffice {
  code: string
  name: string
  city?: string
}

/** The tax authority of the tenant's country (country pack); labels are per language. */
export interface TaxAuthority {
  country_code: string
  name: Record<string, string>
  short_name: Record<string, string>
  identifier_label: Record<string, string>
  identifier_example?: string
  tax_centres: TaxAuthorityOffice[]
  /** Each post carries the agency's payee id for Payment Center payments to it. */
  accounting_posts: TaxAuthorityPost[]
  /** The payee of a payment to the authority that names no accounting post. */
  payee_id?: string
}

/** An accounting post of the tax authority, with the agency's payee id for payments to it. */
export interface TaxAuthorityPost extends TaxAuthorityOffice {
  payee_id?: string
}

export interface CreateTaxDeclarationRequest {
  taxAccountId: string
  taxYear: number
  /** The tax centre the declaration is filed with (a name from the authority's list). */
  taxCenter?: string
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
  ownerSalutation?: string | null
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
  paymentStatus?: DeclarationPaymentStatus
  declarationNumber?: string
  ownerDeclarationCount?: number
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
  owner_salutation?: string | null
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
  owner_salutation?: string | null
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

export type { DeclarationFeesReport } from '@/features/property-tax/utils/fiscal'

export interface TaxRuleSetSummary {
  id: string
  fiscal_year: number
  effective_from?: string
  effective_to?: string
  verification_status?: string
  /** The country's taxpayer categories that year (country pack). */
  taxpayer_categories?: TaxpayerCategory[] | null
}

export interface TaxRuleSet extends TaxRuleSetSummary {
  unverified_rates?: boolean
  rates?: TaxRate[] | null
  calendar?: TaxRuleCalendar | null
  /** The taxes of the year (rate categories), in the pack's order. */
  categories?: Array<{ code: string; label?: string; labels?: Record<string, string> | null }> | null
  /** The changes that call for a supplementary declaration (CGI article 177), from the country pack. */
  supplementary_triggers?: Array<{ code: string; label?: string; labels?: Record<string, string> | null }> | null
}

export interface TaxRuleCalendar {
  declaration_windows?: Array<{ taxpayer_category: string; start: string; end: string; annual_required?: boolean }> | null
  instalment_splits?: Array<{ taxpayer_category: string; percentages?: number[] | null; dates?: string[] | null }> | null
}

/** Body of GET /tax/declarations: the pagination envelope plus the summary numbers. */
interface DeclarationListEnvelope {
  items?: TaxDeclarationWithInstallments[]
  declarations?: TaxDeclarationWithInstallments[]
  total: number
  page?: number
  page_size?: number
  status_counts?: Partial<DeclarationStatusCounts>
  tax_centers?: string[]
}

/** Query string of GET /tax/declarations for the Declarations screen (empty filters left out). */
export function declarationListParams(query: DeclarationListQuery): Record<string, string | number | undefined> {
  return {
    year: query.year,
    page: query.page,
    page_size: query.pageSize,
    search: query.search?.trim() || undefined,
    status: query.status || undefined,
    quarter: query.quarter ? String(query.quarter) : undefined,
    tax_center: query.taxCenter || undefined,
    legal_status: query.legalStatus || undefined,
    owner_code: query.ownerCode || undefined
  }
}

/** Turns one API declaration (snake_case) into the list views' TaxDeclaration. */
export function mapTaxDeclaration(d: TaxDeclarationWithInstallments): TaxDeclaration {
  const declaredAmount = d.declared_amount || d.declaredAmount
  const previousArrears = d.previous_arrears || d.previousArrears
  const ownerCode = d.owner_code || d.ownerCode || ''
  return {
    id: d.id,
    taxAccountId: d.tax_account_id || d.taxAccountId || '',
    accountNumber: d.account_number || d.accountNumber || '', // Masked account number (****1234)
    hasAccountNumber: d.has_account_number || d.hasAccountNumber || false,
    accountNumberLast4: d.account_number_last4 || d.accountNumberLast4 || '',
    taxYear: d.tax_year || d.taxYear || 0,
    ownerName: d.owner_name || d.ownerName || '',
    ownerSalutation: d.owner_salutation || d.ownerSalutation || '',
    ownerCode,
    ownerNcc: ownerCode?.slice(-4),
    ownerDeclarationCount: d.owner_declaration_count ?? 0,
    propertyId: d.property_id || d.propertyId || '',
    propertyName: d.property_name || d.propertyName || '',
    propertyCode: d.property_code || d.propertyCode || '',
    taxCenter: d.tax_center || d.taxCenter || '',
    declarationNumber: d.declaration_number || '',
    annualTax: declaredAmount,
    previousArrears: previousArrears?.amount || 0,
    penalties: d.penalties?.amount || 0,
    quarterlyAmount: declaredAmount ? { amount: Math.round(declaredAmount.amount / 4), currency: declaredAmount.currency } : undefined,
    totalDue: d.total_due || d.totalDue,
    totalPaid: d.total_paid || d.totalPaid,
    balance: d.balance,
    status: d.status,
    paymentStatus: d.payment_status,
    hasLegalProceeding: !!d.has_legal_proceeding,
    legalProceedingType: d.legal_proceeding_type || undefined,
    installments: (d.installments || []).map((inst: TaxInstallmentDetail, idx: number) => ({
      id: inst.id,
      quarter: idx + 1,
      due_date: inst.dueDate || inst.due_date,
      amount: inst.amount,
      paid_amount: inst.paidAmount || inst.paid_amount,
      penalty_amount: inst.penaltyAmount || inst.penalty_amount,
      status: inst.status
    }))
  }
}


/** A renter withholding proof request (GET /tax/withholding-proofs). */
export type WithholdingProofStatus = 'expected' | 'partial' | 'received' | 'verified' | 'requested' | 'credited'

export interface WithholdingProofDocument {
  id: string
  proof_code: string
  file_id: string
  reference: string
  amount?: number
  document_date?: string
  uploaded_by: string
  created_at: string
}

export interface WithholdingProof {
  id: string
  lease_id: string
  lease_number?: string
  owner_id: string
  owner_name?: string
  renter_id?: string
  renter_name?: string
  /** The renter's fiscal number; empty when unknown. */
  renter_tax_number?: string
  /**
   * Set when a recorded DGI account statement of the owner lists, in Part 3, withholding by this renter for the proof's
   * year. Information only: verifying still needs the renter's documents.
   */
  dgi_statement?: { statement_id: string; statement_at: string; fiscal_year: number; applied_amount: number; receipt_numbers: string[] } | null
  property_id?: string
  property_name?: string
  due_date: string
  period_from: string
  period_to: string
  /** Minor units. */
  amount: number
  currency: string
  invoice_count: number
  status: WithholdingProofStatus
  overdue: boolean
  verified_at?: string
  requested_at?: string
  required_proofs: string[]
  documents: WithholdingProofDocument[]
  invoices?: { invoice_id: string; invoice_number: string; period_start: string; period_end: string; amount: number }[]
  credits?: { fiscal_year: number; amount: number; currency: string }[]
  requests?: { channel: 'email' | 'sms' | 'whatsapp'; sent_to: string; status: 'sent' | 'failed'; manual: boolean; created_at: string }[]
}

export interface WithholdingProofPage {
  items: WithholdingProof[]
  total: number
  unresolved: number
}

class PropertyTaxApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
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
    // The API answers with the standard pagination envelope (items, page_size); older shapes kept for safety.
    const response = await this.client.get<ApiResponse<{ declarations?: TaxDeclarationWithInstallments[]; items?: TaxDeclarationWithInstallments[]; total: number; limit?: number; offset?: number; page_size?: number }>>(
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
  async listDeclarations(params: { year?: number; limit?: number; offset?: number; ownerCode?: string }): Promise<{ data: { declarations: TaxDeclaration[] }; total: number }> {
    const pageSize = Math.min(Math.max(params.limit || 20, 1), 100)
    const page = Math.floor((params.offset || 0) / pageSize) + 1
    const result = await this.listDeclarationsPage({
      year: params.year || new Date().getFullYear(),
      page,
      pageSize,
      ownerCode: params.ownerCode
    })
    return { data: { declarations: result.declarations }, total: result.total }
  }

  /**
   * One page of the Declarations screen: the server filters, searches, counts and pages.
   */
  async listDeclarationsPage(query: DeclarationListQuery): Promise<DeclarationListPage> {
    const queryParams = buildQueryParams(declarationListParams(query))
    const response = await this.client.get<ApiResponse<DeclarationListEnvelope>>(`/tax/declarations?${queryParams}`)
    const data: DeclarationListEnvelope = handleApiResponse(response) || { total: 0 }
    const counts: Partial<DeclarationStatusCounts> = data.status_counts || {}
    return {
      declarations: (data.items ?? data.declarations ?? []).map(mapTaxDeclaration),
      total: data.total ?? 0,
      page: data.page ?? query.page,
      pageSize: data.page_size ?? query.pageSize,
      statusCounts: {
        paid: counts.paid ?? 0,
        partial: counts.partial ?? 0,
        due: counts.due ?? 0,
        overdue: counts.overdue ?? 0
      },
      taxCenters: data.tax_centers ?? []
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
        tax_center: request.taxCenter || undefined,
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
   * Declaration fees report: what the agency charges each owner for declaring
   * their property taxes, against the legal scale (estimates).
   */
  async getDeclarationFeesReport(
    fiscalYear?: number,
    options: {
      page?: number
      pageSize?: number
      onlyForgone?: boolean
      search?: string
      ownerStatus?: 'active' | 'inactive' | 'all'
    } = {}
  ): Promise<DeclarationFeesReport> {
    const response = await this.client.get<ApiResponse<DeclarationFeesReport>>(
      '/tax/reports/declaration-fees',
      {
        params: {
          fiscal_year: fiscalYear || new Date().getFullYear(),
          page: options.page,
          page_size: options.pageSize,
          only_forgone: options.onlyForgone || undefined,
          search: options.search?.trim() || undefined,
          owner_status: options.ownerStatus
        }
      }
    )
    return handleApiResponse(response)
  }

  // --- Yearly tax files (fiscal years, tax files, DGI notices, instalments) --------------------

  /** Fiscal years of the agency's country, newest first. */
  async listFiscalYears(): Promise<FiscalYear[]> {
    const response = await this.client.get<ApiResponse<FiscalYear[] | null>>('/tax/fiscal-years')
    return handleApiResponse(response) ?? []
  }

  /** Opens a fiscal year, or adds the tax files an open year is missing. */
  /** Renter withholding proof requests, refreshed from the rent invoices (P1.1 WH-c). */
  async listWithholdingProofs(options: { status?: string; leaseId?: string; ownerId?: string; dueBefore?: string; page?: number; pageSize?: number } = {}): Promise<WithholdingProofPage> {
    const response = await this.client.get<ApiResponse<WithholdingProofPage>>('/tax/withholding-proofs', {
      params: {
        status: options.status || undefined,
        lease_id: options.leaseId || undefined,
        owner_id: options.ownerId || undefined,
        due_before: options.dueBefore || undefined,
        page: options.page,
        page_size: options.pageSize
      }
    })
    const data = handleApiResponse(response)
    return { items: data?.items ?? [], total: data?.total ?? 0, unresolved: data?.unresolved ?? 0 }
  }

  async getWithholdingProof(id: string): Promise<WithholdingProof> {
    const response = await this.client.get<ApiResponse<WithholdingProof>>(`/tax/withholding-proofs/${id}`)
    return handleApiResponse(response)
  }

  /** Uploads the file (files module) and attaches it to the proof request under its proof code. */
  async addWithholdingProofDocument(
    id: string,
    file: File,
    details: { proofCode: string; reference?: string; amount?: number; documentDate?: string }
  ): Promise<WithholdingProof> {
    const { id: fileId } = await uploadFile(file, { entityType: 'tax_withholding_proof', entityId: id, category: 'financial_document' })
    const response = await this.client.post<ApiResponse<WithholdingProof>>(`/tax/withholding-proofs/${id}/documents`, {
      proof_code: details.proofCode,
      file_id: fileId,
      reference: details.reference || '',
      amount: details.amount,
      document_date: details.documentDate ? `${details.documentDate}T00:00:00Z` : undefined
    })
    return handleApiResponse(response)
  }

  async removeWithholdingProofDocument(id: string, documentId: string): Promise<WithholdingProof> {
    const response = await this.client.delete<ApiResponse<WithholdingProof>>(`/tax/withholding-proofs/${id}/documents/${documentId}`)
    return handleApiResponse(response)
  }

  /** Sends the renter the official request for the missing documents now. */
  async requestWithholdingProof(id: string): Promise<WithholdingProof> {
    const response = await this.client.patch<ApiResponse<WithholdingProof>>(`/tax/withholding-proofs/${id}`, { action: 'request' })
    return handleApiResponse(response)
  }

  async verifyWithholdingProof(id: string): Promise<WithholdingProof> {
    const response = await this.client.patch<ApiResponse<WithholdingProof>>(`/tax/withholding-proofs/${id}`, { action: 'verify' })
    return handleApiResponse(response)
  }

  /** A display URL for a stored file. */
  async fileUrl(fileId: string): Promise<string> {
    const response = await this.client.get<ApiResponse<{ url?: string } | string>>(`/files/${fileId}/url`)
    const data = handleApiResponse(response)
    return typeof data === 'string' ? data : data?.url || ''
  }

  async openFiscalYear(fiscalYear: number): Promise<OpenFiscalYearResult> {
    const response = await this.client.post<ApiResponse<OpenFiscalYearResult>>('/tax/fiscal-years', { fiscal_year: fiscalYear })
    return handleApiResponse(response)
  }

  /** One page of the tax files of a fiscal year. */
  async listTaxFiles(
    fiscalYear: number,
    options: { page?: number; pageSize?: number; search?: string; noticeState?: 'missing' | 'recorded' | ''; ownerId?: string } = {}
  ): Promise<Paged<TaxFile>> {
    const response = await this.client.get<ApiResponse<Paged<TaxFile>>>('/tax/dossiers', {
      params: {
        fiscal_year: fiscalYear,
        page: options.page,
        page_size: options.pageSize,
        search: options.search?.trim() || undefined,
        notice_state: options.noticeState || undefined,
        owner_id: options.ownerId || undefined
      }
    })
    const data = handleApiResponse(response)
    return { ...data, items: data?.items ?? [] }
  }

  /** A tax file with its DGI notices and instalments. */
  async getTaxFile(id: string): Promise<TaxFileDetail> {
    const response = await this.client.get<ApiResponse<TaxFileDetail>>(`/tax/dossiers/${id}`)
    const data = handleApiResponse(response)
    return {
      ...data,
      properties: data.properties ?? [],
      notices: (data.notices ?? []).map((n) => ({ ...n, lines: n.lines ?? [] })),
      obligations: data.obligations ?? [],
      nature_codes: data.nature_codes ?? [],
      payments: data.payments ?? [],
      outside_payments: data.outside_payments ?? []
    }
  }

  /** Records a DGI notice on a tax file; the instalments come from the country calendar. */
  async recordNotice(input: RecordNoticeInput): Promise<RecordNoticeResult> {
    const response = await this.client.post<ApiResponse<RecordNoticeResult>>('/tax/notices', input)
    const data = handleApiResponse(response)
    return { ...data, obligations: data.obligations ?? [], warnings: data.warnings ?? [] }
  }

  /** Enters the lines of a notice recorded by its total; they must add up to that total. */
  async completeNoticeLines(id: string, input: { lines: NoticeLineInput[]; article_number?: string }): Promise<DgiNotice> {
    const response = await this.client.patch<ApiResponse<DgiNotice>>(`/tax/notices/${id}`, { action: 'complete_lines', ...input })
    const data = handleApiResponse(response)
    return { ...data, lines: data.lines ?? [] }
  }

  /** Cancels a DGI notice with its unpaid instalments. */
  async cancelNotice(id: string): Promise<{ cancelled_instalments: number }> {
    const response = await this.client.patch<ApiResponse<{ cancelled_instalments: number }>>(`/tax/notices/${id}`, { action: 'cancel' })
    return handleApiResponse(response)
  }

  /** One page of instalments of a fiscal year, earliest due first. */
  async listInstalments(
    fiscalYear: number,
    options: { page?: number; pageSize?: number; status?: string; dueBefore?: string } = {}
  ): Promise<Paged<Instalment>> {
    const response = await this.client.get<ApiResponse<Paged<Instalment>>>('/tax/obligations', {
      params: {
        fiscal_year: fiscalYear,
        page: options.page,
        page_size: options.pageSize,
        status: options.status || undefined,
        due_before: options.dueBefore || undefined
      }
    })
    const data = handleApiResponse(response)
    return { ...data, items: data?.items ?? [] }
  }

  /** Tax rate sets, one per fiscal year (newest first). */
  async listTaxRuleSets(): Promise<TaxRuleSetSummary[]> {
    const response = await this.client.get<ApiResponse<TaxRuleSetSummary[] | null>>('/tax/rule-sets')
    return handleApiResponse(response) ?? []
  }

  /** The tax authority of the tenant's country: name, identifier label, tax centres (country pack). */
  async getTaxAuthority(): Promise<TaxAuthority> {
    const response = await this.client.get<ApiResponse<TaxAuthority>>('/tax/authority')
    return handleApiResponse(response)
  }

  /** One rate set with its rates, calendar and fee scale. */
  async getTaxRuleSet(id: string): Promise<TaxRuleSet> {
    const response = await this.client.get<ApiResponse<TaxRuleSet>>(`/tax/rule-sets/${encodeURIComponent(id)}`)
    return handleApiResponse(response)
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

}

export const propertyTaxApi = new PropertyTaxApiService()

// Legacy compatibility - keep static interface for backward compatibility
export const PropertyTaxService = {
  // New dashboard and declarations methods
  getTaxDashboardSummary: (year?: number) => propertyTaxApi.getTaxDashboardSummary(year),
  getTaxDeclarations: (year?: number, limit?: number, offset?: number) =>
    propertyTaxApi.getTaxDeclarations(year, limit, offset),
  getTaxDeclaration: (id: string) => propertyTaxApi.getTaxDeclaration(id),
  listDeclarations: (params: { year?: number; limit?: number; offset?: number; ownerCode?: string }) =>
    propertyTaxApi.listDeclarations(params),
  listDeclarationsPage: (query: DeclarationListQuery) => propertyTaxApi.listDeclarationsPage(query),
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