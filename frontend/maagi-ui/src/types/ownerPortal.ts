/**
 * Owner Portal types
 * Types for owner-facing portal features using /me pattern
 */

import type { BaseFilters, PaginatedResponse } from './api'

// ========== Payment Status Types ==========

export interface TenantPaymentStatus {
  id: string
  owner_id: string
  tenant_id: string       // Organization tenant ID
  renter_id: string       // Renter (person renting)
  property_id: string
  property_address?: string
  renter_display_name: string  // Privacy: "First L." format
  renter_salutation?: string | null  // the renter's title code; none for a company
  unit_number?: string
  lease_start_date: string
  lease_end_date: string
  monthly_rent_amount: number  // In cents (e.g. 5000000 = 50,000 XOF)
  monthly_rent_currency: string
  payment_status: PaymentStatus
  payment_date?: string
  days_overdue?: number
  month_year: string
  created_at: string
  updated_at: string
}

export type PaymentStatus = 'paid' | 'pending' | 'overdue' | 'partial'

export interface MoneyAmount {
  amount: number
  currency: string
}

export interface PaymentStatusFilters extends BaseFilters {
  status?: PaymentStatus
  property_id?: string
  month_year?: string
}

// ========== Legal Document Types ==========

export interface LegalDocument {
  id: string
  owner_id: string
  document_title: string
  document_description?: string
  document_type: LegalDocumentType
  file_url: string
  upload_date: string
  created_at: string
  updated_at: string
}

export type LegalDocumentType =
  | 'agreement'
  | 'lease'
  | 'inspection'
  | 'court_ruling'
  | 'tax_document'
  | 'other'

export interface LegalDocumentFilters extends BaseFilters {
  document_type?: LegalDocumentType
  search_query?: string
}

// ========== Message Types ==========

export interface OwnerMessage {
  id: string
  tenant_id?: string
  owner_id: string
  sender_id: string
  sender_name?: string  // Display name of sender
  recipient_id: string
  // Support both API field names
  topic?: string       // Owner portal API field
  subject?: string     // Conversations API field (alias for topic)
  message_text?: string  // Owner portal API field
  message_body?: string  // Conversations API field (alias for message_text)
  message_type?: 'sent' | 'received' | 'general'  // Direction indicator for UI
  priority?: string
  related_property_id?: string
  property_id?: string  // Alias for related_property_id
  property_address?: string  // Display address of related property
  parent_message_id?: string
  thread_id?: string  // For conversation threading
  reply_count?: number  // Number of replies in thread
  is_read: boolean
  read_at?: string
  delivery_method?: DeliveryMethod
  created_at: string
  updated_at: string
}

export type DeliveryMethod = 'email' | 'whatsapp' | 'sms' | 'internal'

export interface SendMessageRequest {
  topic: string
  message_text: string
  related_property_id?: string
  parent_message_id?: string
}

export interface MessageFilters extends BaseFilters {
  is_read?: boolean
  related_property_id?: string
  createdAfter?: string
  page?: number
  limit?: number
}

export interface MessageThread {
  parent_message: OwnerMessage
  replies: OwnerMessage[]
}

export interface UnreadMessageCount {
  count: number
}

// ========== Activity Types ==========

export interface OwnerActivity {
  id: string
  owner_id: string
  activity_type: ActivityType
  activity_title: string
  activity_description: string
  severity: ActivitySeverity
  related_entity_type?: string
  related_entity_id?: string
  created_at: string
}

export type ActivityType =
  | 'payment'
  | 'document'
  | 'message'
  | 'maintenance'
  | 'lease'
  | 'property'
  | 'tax'
  | 'alert'

export type ActivitySeverity = 'info' | 'warning' | 'error' | 'success'

export interface ActivityFilters extends BaseFilters {
  activity_type?: ActivityType
  severity?: ActivitySeverity
  start_date?: string
  end_date?: string
}

// ========== Home Dashboard Types ==========

export interface HomeDashboard {
  owner_profile: OwnerProfileSummary
  financial_summary: FinancialSummary
  recent_activities: OwnerActivity[]
  alerts: DashboardAlerts
}

export interface OwnerProfileSummary {
  id: string
  name: string
  email: string
  total_properties: number
  status: string
}

export interface FinancialSummary {
  current_balance: MoneyAmount
  pending_payments: MoneyAmount
  last_payment_date?: string
  next_payment_date?: string
}

export interface DashboardAlerts {
  unread_messages: number
  overdue_payments: number
  expiring_agreements: number
  pending_documents: number
}

// ========== Property Types ==========

export interface OwnerProperty {
  property_id: string
  property_code?: string
  title: string
  description?: string
  address: PropertyAddress
  property_type: string
  ownership_percentage: number
  status: string
  bedrooms?: number
  bathrooms?: number
  area?: number
  image_url?: string
  total_units?: number
  estimated_value?: number
  current_lease?: CurrentLease
  management_agreement?: AgreementSummary
}

export interface PropertyAddress {
  street: string
  neighborhood?: string
  city: string
  region: string
  postal_code: string
  country: string
}

export interface CurrentLease {
  tenant_display_name: string
  tenant_salutation?: string | null
  lease_start_date: string
  lease_end_date: string
  monthly_rent: MoneyAmount
  payment_status: string
}

export interface AgreementSummary {
  id: string
  status: string
  commission_type: string
  commission_value: number
}

export interface PropertyFilters extends BaseFilters {
  status?: string
}

// ========== Agreement Types ==========

export interface ManagementAgreement {
  id: string
  agreement_type: string
  status: string
  start_date: string
  end_date?: string
  signed_date?: string
  management_fee_type: string
  management_fee_value: number
  properties: AgreementProperty[]
  terms: AgreementTerms
  renewal_info?: RenewalInfo
  document_url?: string
  created_at: string
  updated_at: string
}

export interface AgreementProperty {
  property_id: string
  title: string
  address: string
}

export interface AgreementTerms {
  payment_terms: string
  notice_period_days: number
  auto_renewal: boolean
  responsibilities_owner: string[]
  responsibilities_agency: string[]
}

export interface RenewalInfo {
  can_renew: boolean
  renewal_deadline?: string
  proposed_new_end_date?: string
  expires_in_days: number
}

export interface AgreementFilters extends BaseFilters {
  status?: string
  property_id?: string
}

// ========== Maintenance Types ==========

export type MaintenanceStatus = 'pending' | 'submitted' | 'reviewing' | 'assessing' | 'approved' | 'rejected' | 'in_progress' | 'completed' | 'cancelled'
export type MaintenancePriority = 'low' | 'medium' | 'high' | 'urgent'

export interface MaintenanceRequest {
  id: string
  property_id: string
  property_name: string
  property_address: string
  unit?: string
  title: string
  description: string
  status: MaintenanceStatus
  priority: MaintenancePriority
  created_at: string
  updated_at: string
  scheduled_date?: string
  completed_date?: string
  vendor_name?: string
}

export interface MaintenanceFilters extends BaseFilters {
  status?: MaintenanceStatus | ''
  property_id?: string
  start_date?: string
  end_date?: string
  page?: number
  limit?: number
}

// ========== Response Types ==========

export interface PaymentStatusListResponse extends PaginatedResponse<TenantPaymentStatus> {
  summary?: PaymentSummary
}

export interface PaymentSummary {
  total_paid_amount: number
  total_overdue_amount: number
  total_pending_amount: number
  paid_count: number
  overdue_count: number
  pending_count: number
}

export interface LegalDocumentListResponse extends PaginatedResponse<LegalDocument> {}

export interface MessageListResponse extends PaginatedResponse<OwnerMessage> {}

export interface ActivityListResponse extends PaginatedResponse<OwnerActivity> {}

export interface PropertyListResponse extends PaginatedResponse<OwnerProperty> {}

export interface AgreementListResponse extends PaginatedResponse<ManagementAgreement> {}

export interface MaintenanceListResponse extends PaginatedResponse<MaintenanceRequest> {}

// ========== Annual Statement Types ==========

export interface AnnualOwnerStatement {
  year: number
  generatedAt: string
  currency: string

  owner: {
    code: string
    name: string
    salutation?: string | null  // the owner's title code; none for a company
    city: string
    commune: string
    quarter: string
  }

  properties: PropertyStatement[]

  arrearsRecovered: {
    tenantName: string
    tenantSalutation?: string | null
    originPeriod: string       // e.g., "2024"
    recoveredMonth: number     // 1-12
    amount: number
  }[]

  collections: MonthlyTotals
  expenses: ExpenseCategory[]
  expenseTotals: MonthlyTotals

  balanceToRemit: MonthlyTotals
  cumulativeRemitted: number
  outstandingBalance: number

  kpis: StatementKPIs
}

export interface PropertyStatement {
  propertyId: string
  propertyName: string         // e.g., "Résidence Les Palmiers — Riviera Palmeraie"
  tenants: TenantRow[]
  subtotal: MonthlyTotals
}

export interface TenantRow {
  tenantName: string
  tenantSalutation?: string | null  // the renter's title code; none for a company
  monthlyRent: number
  deposit: number
  arrears: number              // carried from previous year
  months: (number | null)[]   // 12 entries: amount collected or null if no payment due
  total: number
  isVacant: boolean            // greyed-out display
  lateMonths?: number[]        // month indices (0-based) where payment was late
}

export interface MonthlyTotals {
  months: number[]             // 12 entries
  total: number
}

export interface ExpenseCategory {
  label: string                // "Commission agence", "Travaux", "Impôts", etc.
  months: number[]             // 12 entries
  total: number
  details?: ExpenseDetail[]    // expandable sub-items
}

export interface ExpenseDetail {
  date: string
  description: string
  amount: number
}

export interface StatementKPIs {
  recoveryRate: number         // % of expected rent actually collected
  netYield: number             // (collections - expenses) / expected rent
  bestMonth: number            // month index (1-12) with highest collection
  delinquentTenants: number    // tenants with > 1 month arrears
  totalTenants: number
  occupancyRate: number        // occupied units / total units
}

// ========== Portal Monthly Statements (GET /owners/me/statements) ==========

export interface OwnerPortalStatementFilters {
  page?: number
  limit?: number
  period_start?: string
  period_end?: string
  payment_status?: string
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

export interface OwnerPortalStatement {
  id: string
  statement_number?: string
  period?: {
    start_date?: string
    end_date?: string
    month?: number
    year?: number
  }
  statement_type?: string
  status: string
  gross_rental_income?: MoneyAmount
  net_amount?: MoneyAmount
  revision_number?: number
  supersedes_statement_id?: string | null
  superseded_at?: string | null
  supersede_reason?: string
  created_at: string
  updated_at: string
}

export interface OwnerPortalStatementsResponse {
  statements: OwnerPortalStatement[]
  total: number
  page: number
  limit: number
}

// ========== Portal Statement Preview (GET /owners/me/statements/preview) ==========

export interface PreviewPeriod {
  start: string
  end: string
  label: string
}

export interface PreviewTotals {
  gross_rental_income: MoneyAmount
  agency_commission: MoneyAmount
  total_expenses: MoneyAmount
  net_amount: MoneyAmount
}

export interface PreviewTenant {
  tenant_id: string
  name: string
  monthly_rent: MoneyAmount
  amount_recovered: MoneyAmount
  arrears: MoneyAmount
}

export interface PreviewProperty {
  property_id: string
  name: string
  tenants: PreviewTenant[]
  /** Per-property totals (staff and portal previews from 2026-11). */
  rent_collected?: MoneyAmount
  commission?: MoneyAmount
  expenses?: MoneyAmount
  net?: MoneyAmount
}

export interface PreviewExpense {
  id: string
  /** The property the expense was for; absent for an owner-level expense. */
  property_id?: string
  vendor_name: string
  description: string
  category: string
  incurred_date: string
  amount: MoneyAmount
}

export interface PreviewScheduledRecovery {
  label: string
  amount: MoneyAmount
}

export interface OwnerStatementPreview {
  period: PreviewPeriod
  currency: string
  is_preview: true
  totals: PreviewTotals
  properties: PreviewProperty[]
  expenses: PreviewExpense[]
  scheduled_recovery: PreviewScheduledRecovery[]
}
