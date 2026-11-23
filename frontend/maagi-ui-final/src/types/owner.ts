export interface OwnerAddress {
  street: string
  city: string
  region: string
  postal_code: string
  country: string
}

export interface TaxInfo {
  tax_id: string
  tax_type: string
  tax_rate?: number
}

export interface OwnerDocument {
  id?: string
  owner_id?: string
  document_type:
    | 'identity_card'
    | 'title_deed'
    | 'bank_statement'
    | 'tax_assessment'
    | 'electricity_bill'
    | 'water_bill'
    | 'insurance_policy'
    | 'other'
  title: string
  file_path?: string
  file_size?: number
  mime_type?: string
  is_verified?: boolean
  verified_at?: string
  verified_by?: string
  expiry_date?: string
  metadata?: Record<string, any>
  created_at?: string
  updated_at?: string
}

export interface BankAccount {
  id?: string
  owner_id?: string
  account_holder_name: string
  bank_name: string
  account_number: string
  bank_code?: string
  iban?: string
  swift?: string
  account_type?: string
  currency?: string
  is_primary: boolean
  is_active?: boolean
  is_verified?: boolean
  notes?: string
  created_at?: string
  updated_at?: string
}

export interface Owner {
  id: string
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
  tenant_id: string
  version: number
  first_name: string
  last_name: string
  company_name?: string
  manager_name?: string
  email: string
  phone: string
  owner_type: 'individual' | 'company' | 'trust' | 'partnership'
  status: 'active' | 'inactive' | 'suspended'
  verification_status: 'pending' | 'verified' | 'rejected' | 'expired'
  invitation_status?: string // none, pending, accepted, expired
  has_linked_user?: boolean
  owner_code?: string
  has_identity_docs?: boolean
  properties_count: number
  address?: OwnerAddress
  tax_info?: TaxInfo
  bank_accounts?: BankAccount[]
  documents?: OwnerDocument[]
  metadata?: Record<string, any>
  // Commission settings used by owner statement generation.
  // `default_commission_type` is currently 'percentage' (the only value the
  // backend defaults to); `default_commission_value` is the rate.
  default_commission_type?: string
  default_commission_value?: number
}

export interface OwnerListResponse {
  success: boolean
  message: string
  data: {
    owners: Owner[]
    total: number
    page: number
    page_size: number
  }
}

export interface PropertyOwner {
  id: string
  name: string
  email: string
  phone: string
  owner_type: 'individual' | 'company' | 'trust' | 'partnership'
  status: 'active' | 'inactive' | 'suspended'
  properties_count?: number
  total_rental_income?: number
  currency?: string
}

export interface CreateOwnerInput {
  first_name: string
  last_name: string
  company_name?: string
  manager_name?: string
  email: string
  phone: string
  owner_type: 'individual' | 'company' | 'trust' | 'partnership'
  status: 'active' | 'inactive' | 'suspended'
  verification_status?: 'pending' | 'verified'
  address?: OwnerAddress
  tax_info?: TaxInfo
  documents?: OwnerDocument[]
  metadata?: Record<string, any>
}

export interface UpdateOwnerInput {
  first_name?: string
  last_name?: string
  company_name?: string
  manager_name?: string
  email?: string
  phone?: string
  status?: 'active' | 'inactive' | 'suspended'
  verification_status?: 'pending' | 'verified' | 'rejected' | 'expired'
  address?: OwnerAddress
  tax_info?: TaxInfo
  metadata?: Record<string, any>
}

export interface CreateBankAccountInput {
  account_holder_name: string
  bank_name: string
  account_number: string
  bank_code?: string
  iban?: string
  swift?: string
  account_type?: string
  currency?: string
  is_primary: boolean
  notes?: string
}

/** Partial update for PATCH; only send fields that changed. */
export interface UpdateBankAccountInput {
  account_holder_name?: string
  bank_name?: string
  account_number?: string
  bank_code?: string
  iban?: string
  swift?: string
  account_type?: string
  currency?: string
  is_primary?: boolean
  notes?: string
}

export interface OwnerFilters {
  page?: number
  page_size?: number
  owner_type?: 'individual' | 'company' | 'trust' | 'partnership'
  status?: 'active' | 'inactive' | 'suspended'
  verification_status?: 'pending' | 'verified' | 'rejected' | 'expired'
  search?: string
}

/** Request for PATCH /owners/bulk-status (set active/inactive for multiple owners) */
export interface BulkStatusUpdateRequest {
  owner_ids: string[]
  status: 'active' | 'inactive'
  reason?: string
}

export interface BulkStatusUpdateResult {
  owner_id: string
  status: 'success' | 'failed'
  error?: string
}

export interface BulkStatusUpdateResponse {
  processed: number
  failed: number
  results: BulkStatusUpdateResult[]
}

export interface BulkOwnerImportRow {
  owner_type: 'individual' | 'company' | 'trust' | 'partnership'
  first_name: string
  last_name: string
  company_name?: string
  manager_name?: string
  email: string
  phone: string
  status: 'active' | 'inactive' | 'suspended'
  address_street?: string
  address_city?: string
  address_region?: string
  address_postal_code?: string
  address_country?: string
  tax_id?: string
  tax_type?: string
  tax_rate?: number
  has_identity_card?: 'yes' | 'no'
  has_title_deed?: 'yes' | 'no'
  has_bank_statement?: 'yes' | 'no'
  has_tax_assessment?: 'yes' | 'no'
  has_electricity_bill?: 'yes' | 'no'
  has_water_bill?: 'yes' | 'no'
  has_insurance_policy?: 'yes' | 'no'
  notes?: string
  // Computed fields
  row_number?: number
  validation_errors?: string[]
  verification_status?: 'pending' | 'verified'
}

export interface BulkOwnerImportResult {
  total: number
  successful: number
  failed: number
  errors: Array<{
    row: number
    email: string
    error: string
  }>
  created_owners: Owner[]
}

// Financial Types
// Money interface - use the one from property.ts to avoid conflicts
import type { Money } from './property'
export type { Money }

export interface StatementPeriod {
  start_date: string
  end_date: string
  month?: number
  year?: number
  quarter?: number
}

export interface FinancialStatement {
  id: string
  statement_number: string
  statement_type: 'monthly' | 'quarterly' | 'annual'
  period: StatementPeriod
  owner_id: string
  owner_name: string
  owner_email?: string
  gross_rental_income: Money
  total_expenses: Money
  agency_commission: Money
  net_amount: Money
  tax_withheld: Money
  amount_due: Money
  status: 'draft' | 'generated' | 'sent' | 'acknowledged' | 'paid' | 'disputed'
  issued_date: string
  due_date: string
  sent_date?: string
  paid_date?: string
  payment_id?: string
  payment_method?: string
  payment_reference?: string
  document_path?: string
  notes?: string
  metadata?: Record<string, unknown>
  created_at: string
  updated_at: string
  // Line-item arrays returned by the backend assembler. These were missing
  // from the type until OwnerStatementDetailPage started rendering them.
  rental_incomes?: RentalIncome[]
  expenses?: StatementExpense[]
  adjustments?: StatementAdjustment[]
}

export interface OwnerBalance {
  owner_id: string
  total_balance: Money
  pending_statements: Money
  paid_statements: Money
  outstanding_amount: Money
  currency: string
  last_updated: string
}

export interface FinancialSummary {
  period: StatementPeriod
  income: {
    rental_income: Money
    other_income: Money
    total: Money
  }
  expenses: {
    maintenance: Money
    management_fees: Money
    taxes: Money
    other: Money
    total: Money
  }
  net_income: Money
  properties_count: number
}

export interface PaymentSchedule {
  id: string
  owner_id: string
  schedule_type: 'monthly' | 'quarterly' | 'annual'
  start_date: string
  end_date?: string
  payment_day: number
  amount: Money
  is_active: boolean
  last_payment_date?: string
  next_payment_date?: string
  created_at: string
  updated_at: string
}

export interface UpdatePaymentScheduleInput {
  schedule_type?: 'monthly' | 'quarterly' | 'annual'
  start_date?: string
  end_date?: string
  payment_day?: number
  amount?: Money
  is_active?: boolean
}

export interface RentalIncome {
  id: string
  statement_id: string
  property_id: string
  amount: Money
  description: string
  payment_date?: string
  reference?: string
  created_at: string
  updated_at: string
}

export interface StatementExpense {
  id: string
  statement_id: string
  category: string
  amount: Money
  description: string
  expense_date?: string
  invoice_number?: string
  vendor?: string
  requires_approval: boolean
  approval_status?: 'pending' | 'approved' | 'rejected'
  approved_by?: string
  approved_at?: string
  created_at: string
  updated_at: string
}

export interface StatementAdjustment {
  id: string
  statement_id: string
  adjustment_type: 'credit' | 'debit'
  amount: Money
  description: string
  adjustment_date?: string
  reference?: string
  requires_approval: boolean
  approval_status?: 'pending' | 'approved' | 'rejected'
  approved_by?: string
  approved_at?: string
  created_at: string
  updated_at: string
}

// Payment wave and transfer order types (owner payout processing)

export interface ProcessPaymentWavePayload {
  wave_number: 1 | 2
  month: number
  year: number
  owner_ids?: string[]
  dry_run?: boolean
  require_approval?: boolean
}

export interface PayoutError {
  owner_id: string
  statement_id?: string
  error: string
}

export interface PaymentWaveResponse {
  wave_number: number
  payment_date: string
  total_owners: number
  total_amount: Money
  successful_payouts: number
  failed_payouts: number
  statements?: unknown[]
  errors?: PayoutError[]
  payment_batch?: unknown
}

export interface WaveInfo {
  date: string
  owner_count: number
  total_amount: Money
  status: string
}

export interface PaymentWaveSchedule {
  month: number
  year: number
  wave1: WaveInfo
  wave2: WaveInfo
}

export interface CreateTransferOrderPayload {
  statement_ids: string[]
  grouping_method: 'by-bank' | 'single'
  export_formats?: string[]
  require_approval?: boolean
}

export interface TransferOrder {
  id: string
  bank_name: string
  bank_code?: string
  owner_ids: string[]
  statement_ids: string[]
  total_amount: Money
  transfer_count: number
  status: string
  created_at: string
  approved_at?: string
  processed_at?: string
  file_urls?: Record<string, string>
}

export interface GeneratedFile {
  format: string
  url?: string
  filename?: string
}

export interface TransferOrderResponse {
  total_orders: number
  total_amount: Money
  transfer_orders: TransferOrder[]
  generated_files?: GeneratedFile[]
}

// Owner portal /me endpoints (GET /owners/me/...)
export interface OwnerPortalProfileSummary {
  id: string
  name: string
  email: string
  total_properties: number
  status: string
}

export interface OwnerPortalMoneyAmount {
  amount: number
  currency: string
}

export interface OwnerPortalFinancialSummary {
  current_balance: OwnerPortalMoneyAmount
  pending_payments: OwnerPortalMoneyAmount
  last_payment_date?: string
  next_payment_date?: string
}

export interface OwnerPortalDashboardAlerts {
  unread_messages: number
  overdue_payments: number
  expiring_agreements: number
  pending_documents: number
}

export interface OwnerHomeDashboard {
  owner_profile: OwnerPortalProfileSummary
  financial_summary: OwnerPortalFinancialSummary
  recent_activities?: unknown[]
  alerts: OwnerPortalDashboardAlerts
}

export interface OwnerPortalPropertyAddress {
  street?: string
  city?: string
  region?: string
  postal_code?: string
  country?: string
}

export interface OwnerPortalProperty {
  property_id: string
  title: string
  address?: OwnerPortalPropertyAddress
  property_type?: string
  status: string
  current_lease?: unknown
  management_agreement?: unknown
}

export interface OwnerPortalPropertiesResponse {
  properties: OwnerPortalProperty[]
  total: number
  page: number
  limit: number
  total_pages?: number
}

export interface OwnerPortalStatementsResponse {
  statements: FinancialStatement[]
  total?: number
  page?: number
  limit?: number
}

export interface OwnerPortalDocument {
  id: string
  document_type: string
  title?: string
  uploaded_at?: string
  [key: string]: unknown
}

export interface OwnerPortalDocumentsResponse {
  documents: OwnerPortalDocument[]
  total?: number
}

// Owner groups (backend: GET/POST /owners/groups, GET/PUT/DELETE /owners/groups/:id, members)
export type OwnerGroupType = 'manual' | 'rule_based' | 'hybrid'
export type OwnerGroupStatus = 'active' | 'archived'

export interface OwnerGroupMember {
  id: string
  group_id: string
  owner_id: string
  tenant_id: string
  membership_type: 'manual' | 'auto' | 'excluded'
  added_by?: string
  added_at: string
  owner_name?: string
  owner_email?: string
  owner_type?: string
}

export interface OwnerGroup {
  id: string
  tenant_id: string
  name: string
  description: string
  group_type: OwnerGroupType
  status: OwnerGroupStatus
  rules?: Record<string, unknown>
  is_system: boolean
  created_by?: string
  updated_by?: string
  created_at: string
  updated_at: string
  version?: number
  members?: OwnerGroupMember[]
  member_count?: number
}

export interface PaginatedOwnerGroups {
  groups: OwnerGroup[]
  total: number
  page: number
  limit: number
  total_pages: number
  has_next: boolean
  has_previous: boolean
}

export interface CreateOwnerGroupInput {
  name: string
  description?: string
  group_type: OwnerGroupType
  rules?: Record<string, unknown>
}

export interface UpdateOwnerGroupInput {
  name: string
  description?: string
}

export interface OwnerGroupFilters {
  search?: string
  group_type?: OwnerGroupType
  status?: OwnerGroupStatus
  sort_by?: string
  sort_order?: string
  page?: number
  limit?: number
}
