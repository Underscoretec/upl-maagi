/**
 * Property tax types aligned with backend /api/v1/tax (property tax accounts + assessments).
 * See internal/modules/tax (property_tax_account_dto, consolidated_tax_service).
 */

export type PropertyTaxAccountStatus = 'active' | 'suspended' | 'closed'
export type ManagementType = 'agency' | 'self' | 'other'

export type TaxPeriod = 'annual' | 'semi_annual' | 'quarterly' | 'monthly'
export type TaxPaymentStatus = 'pending' | 'partial' | 'paid' | 'overdue'
export type AppealStatus = 'pending' | 'approved' | 'rejected'

/** Re-use Money from property (same shape as backend shared/domain Money). */
import type { Money } from './property'

export type { Money }

export interface PropertyTaxAccount {
  id: string
  tenant_id: string
  owner_id: string
  owner_code?: string
  has_account_number: boolean
  account_number_last4?: string
  jurisdiction_code: string
  jurisdiction_name: string
  status: PropertyTaxAccountStatus
  current_management_type: ManagementType
  registration_date?: string
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
}

export interface PropertyTaxAccountListResponse {
  accounts: PropertyTaxAccount[]
  total: number
  offset: number
  limit: number
  has_more: boolean
}

export interface CreatePropertyTaxAccountRequest {
  owner_id: string
  owner_code?: string
  jurisdiction_code?: string
  account_number?: string
  registration_date?: string
  current_management_type?: ManagementType
}

export interface UpdatePropertyTaxAccountRequest {
  jurisdiction_code?: string
  registration_date?: string
  current_management_type?: ManagementType
}

export interface PropertyTaxAssessment {
  id: string
  tax_account_id: string
  property_id: string
  assessment_number: string
  tax_year: number
  tax_period: TaxPeriod
  assessed_value: Money
  tax_rate: number
  tax_amount: Money
  tax_authority: string
  tax_authority_reference?: string
  tax_jurisdiction?: string
  property_tax_id?: string
  assessment_date: string
  issued_date: string
  due_date: string
  delinquent_date?: string
  exemption_amount: Money
  adjustment_amount: Money
  final_tax_amount: Money
  payment_status: TaxPaymentStatus
  total_paid: Money
  balance_due: Money
  owner_id?: string
  owner_share_percentage?: number
  appeal_status?: AppealStatus
  appeal_date?: string
  appeal_reference?: string
  notes?: string
  created_at: string
  updated_at: string
}

export interface TaxAssessmentsPaginatedResponse {
  data: PropertyTaxAssessment[]
  total: number
  limit: number
  offset: number
}

/** Request payload for POST /api/v1/tax/assessments (create assessment). Backend: CreatePropertyTaxAssessmentRequest. */
export interface CreatePropertyTaxAssessmentRequest {
  tax_account_id: string
  property_id: string
  assessment_number: string
  tax_year: number
  tax_period: TaxPeriod
  assessed_value: Money
  tax_rate: number
  tax_authority: string
  assessment_date: string
  issued_date: string
  due_date: string
  tax_authority_reference?: string
  tax_jurisdiction?: string
  property_tax_id?: string
  delinquent_date?: string
  owner_id?: string
  property_type?: string
  property_use?: string
  land_area?: number
  building_area?: number
  notes?: string
}

/** Payment schedule for property-level tax accounts. Backend: domain.PaymentScheduleType (quarterly, biannual, annual, monthly). */
export type PropertyLevelPaymentSchedule = 'quarterly' | 'biannual' | 'annual' | 'monthly'

/**
 * Request for creating a property-level tax account (tax.tax_accounts).
 * Backend: POST /api/v1/tax/property-accounts — ConsolidatedTaxHandler.CreateTaxAccount (CreateTaxAccountRequest).
 * Backend must expose this route for the flow to work.
 */
export interface CreatePropertyLevelTaxAccountRequest {
  property_id: string
  owner_id: string
  tax_identifier: string
  country: string
  tax_jurisdiction?: string
  local_tax_code?: string
  payment_schedule: PropertyLevelPaymentSchedule
  yearly_tax_amount: Money
  current_tax_year: number
  property_manager_id?: string
}

// —— Agency Tax Center (GET /api/v1/tax/dashboard, /declarations, /payments) ——

export interface QuarterlyStatusSummary {
  quarter: number
  paid: number
  partial: number
  overdue: number
  pending: number
  collection_rate: number
  due_date: string
}

export interface TaxDashboardSummary {
  total_assessed: number
  total_collected: number
  outstanding: number
  penalties_applied: number
  properties_tracked: number
  quarterly_status: QuarterlyStatusSummary[]
  year: number
}

export interface TaxInstallmentResponse {
  id: string
  quarter: number
  due_date: string
  amount: Money
  paid_amount: Money
  status: string
  paid_at?: string
}

export type DeclarationStatus = 'draft' | 'filed' | 'paid' | 'partial' | 'overdue'

export interface TaxDeclarationWithInstallments {
  id: string
  tax_account_id: string
  account_number?: string
  account_number_last4?: string
  has_account_number: boolean
  filing_reference: string
  tax_year: number
  declared_amount: Money
  previous_arrears: Money
  penalties: Money
  total_due: Money
  total_paid: Money
  balance: Money
  status: DeclarationStatus
  owner_code?: string
  owner_name?: string
  tax_center?: string
  property_id?: string
  property_code?: string
  property_name?: string
  installments: TaxInstallmentResponse[]
  created_at: string
}

export interface TaxDeclarationListResponse {
  declarations: TaxDeclarationWithInstallments[]
  total: number
  limit: number
  offset: number
}

export interface TaxPaymentResponse {
  id: string
  tax_account_id: string
  property_id?: string
  payment_reference?: string
  receipt_number?: string
  tax_year: number
  amount: Money
  payment_date: string
  payment_month?: number
  payment_method?: string
  payment_status?: string
  penalty_amount?: Money
  notes?: string
  created_at: string
}

export interface TaxPaymentListResponse {
  payments: TaxPaymentResponse[]
  total: number
}

/** Single declaration from GET /api/v1/tax/declarations/:id */
export interface TaxDeclarationDetail {
  id: string
  tax_account_id: string
  property_id?: string
  property_code?: string
  property_name?: string
  filing_reference: string
  tax_year: number
  status: DeclarationStatus
  declared_amount: Money
  previous_arrears: Money
  penalties: Money
  assessed_amount: Money
  total_due: Money
  total_paid: Money
  balance: Money
  owner_code?: string
  owner_name?: string
  tax_center?: string
  notes?: string
  filing_deadline?: string
  submitted_date?: string
  created_at: string
  updated_at: string
}

/** Request for POST /api/v1/tax/payments (RecordTaxPayment) */
export interface CreateTaxPaymentRequest {
  tax_account_id: string
  property_id?: string
  tax_year: number
  amount: Money
  payment_date: string
  payment_month?: number
  payment_method?: string
  reference?: string
  notes?: string
}

// —— Legal proceedings ——

export interface LegalProceedingResponse {
  id: string
  tax_account_id: string
  case_number: string
  proceeding_type: string
  status: string
  initiated_date: string
  closed_date?: string
  amount: Money
  description: string
  court_name: string
  judge_name?: string
  lawyer_name?: string
  outcome?: string
  next_hearing_date?: string
  notes?: string
  created_at: string
  updated_at: string
}

export interface LegalProceedingListResponse {
  proceedings: LegalProceedingResponse[]
  total: number
  limit: number
  offset: number
}

export interface LegalProceedingStats {
  active_proceedings: number
  resolved_proceedings: number
  total_outstanding: Money
  average_duration_days: number
  resolution_rate: number
}

// —— Tax reports ——

export interface CollectionSummaryReport {
  year: number
  total_assessed: Money
  total_collected: Money
  total_outstanding: Money
  collection_rate: number
  property_count: number
  owner_count: number
  quarterly_summary: Array<{
    quarter: number
    quarter_name: string
    due_date: string
    assessed: Money
    collected: Money
    outstanding: Money
    rate: number
    paid_count: number
    partial_count: number
    overdue_count: number
    pending_count: number
  }>
  generated_at: string
}

export interface DelinquentAccount {
  owner_code: string
  owner_name: string
  property_code?: string
  property_name?: string
  tax_center?: string
  amount_due: Money
  amount_paid: Money
  balance: Money
  days_past_due: number
  has_legal_proceeding: boolean
  tax_account_id: string
  declaration_id: string
}

export interface DelinquencyReport {
  generated_at: string
  year: number
  total_overdue: Money
  account_count: number
  accounts: DelinquentAccount[]
}

export interface PaymentTrendsReport {
  year: number
  total_payments: Money
  payment_count: number
  monthly_totals: Array<{ month: number; month_name: string; amount: Money; count: number }>
  quarterly_totals: Array<{ quarter: number; quarter_name: string; amount: Money; count: number }>
  generated_at: string
}

export interface OwnerStatusReport {
  year: number
  total_owners: number
  owners: Array<{
    owner_id: string
    owner_code: string
    owner_name: string
    property_count: number
    total_assessed: Money
    total_paid: Money
    balance: Money
    status: string
  }>
  generated_at: string
}
