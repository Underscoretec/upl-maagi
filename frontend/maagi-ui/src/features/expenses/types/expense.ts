/**
 * Expense module types — mirrors the Go DTOs exactly (snake_case on wire).
 */

// ---------------------------------------------------------------------------
// Enumerations
// ---------------------------------------------------------------------------

export type ExpenseStatus =
  | 'draft'
  | 'pending_approval'
  | 'approved'
  | 'rejected'
  | 'paid'
  | 'voided'

export type ExpenseBearerType = 'owner' | 'renter' | 'agency' | 'passthrough'

/** What the expense line represents on the owner statement. */
export type ExpensePurpose =
  | 'owner_cost'
  | 'paid_on_owner_behalf'
  | 'renter_refund'
  | 'reserve_held'
  | 'rent_received_by_owner'
  | 'agency_cost'
  | 'renter_charge'

/** Who put up the money (owner-share lines only). */
export type ExpenseFundedBy = 'owner_funds' | 'agency_advance' | 'agency_loan'

export type ExpenseRecipientType = 'owner' | 'third_party' | 'vendor' | 'renter'

export type ExpenseCostType = 'works' | 'service' | 'utilities' | 'tax' | 'legal' | 'other'

/** Statement-line attributes, flat on the wire for create/update. All optional. */
export interface ExpenseStatementLineFields {
  purpose?: ExpensePurpose
  funded_by?: ExpenseFundedBy
  /** Payment-method code from GET /payments/methods. */
  channel?: string
  channel_detail?: string
  payment_reference?: string
  recipient_type?: ExpenseRecipientType
  recipient_name?: string
}

export type ExpenseSourceType = 'manual' | 'work_order' | 'recurring' | 'tax' | 'import'

export type ExpenseCategory =
  // Property operations
  | 'maintenance'
  | 'repairs'
  | 'cleaning'
  | 'landscaping'
  | 'utilities'
  | 'insurance'
  | 'property_tax'
  | 'security'
  | 'improvements'
  | 'hoa_fees'
  // Agency operations
  | 'management_fees'
  | 'marketing'
  | 'legal'
  | 'accounting'
  | 'office_rent'
  | 'office_supplies'
  | 'software'
  | 'travel'
  | 'financing'
  // Renter-attributable
  | 'renter_damage'
  | 'renter_utilities'
  | 'renter_fees'
  | 'other'

// ---------------------------------------------------------------------------
// Money DTOs
// ---------------------------------------------------------------------------

/** Wire shape for requests (amount in major units, e.g. francs). */
export interface MoneyRequestDTO {
  amount: number
  currency: string
}

/** Wire shape for responses — backend returns both minor + major units. */
export interface MoneyResponseDTO {
  amount: number        // minor units (centimes)
  amount_major: number  // major units (francs)
  currency: string
}

// ---------------------------------------------------------------------------
// Expense response (from API)
// ---------------------------------------------------------------------------

export interface ExpenseResponse {
  id: string
  tenant_id: string
  category: ExpenseCategory
  subcategory: string
  description: string
  reference: string
  amount: MoneyResponseDTO
  tax_amount?: MoneyResponseDTO
  total_amount: MoneyResponseDTO
  /** The vendor payment under way that pays this bill, if any. */
  payment_in_progress?: { disbursement_id: string; disbursement_status: string }
  bearer_type: ExpenseBearerType
  bearer_id?: string
  property_id?: string
  unit_id?: string
  lease_id?: string
  source_type: ExpenseSourceType
  source_id?: string
  vendor_id?: string
  vendor_name?: string
  status: ExpenseStatus
  incurred_date: string
  due_date?: string
  paid_date?: string
  approved_by?: string
  approved_at?: string
  rejected_by?: string
  rejected_at?: string
  rejection_note?: string
  receipts: string[]
  recurring_schedule_id?: string
  purpose?: ExpensePurpose
  funded_by?: ExpenseFundedBy
  channel?: string
  channel_detail?: string
  payment_reference?: string
  recipient_type?: ExpenseRecipientType
  recipient_name?: string
  cost_type?: ExpenseCostType
  metadata?: Record<string, unknown>
  created_at: string
  updated_at: string
  created_by: string
  version: number
}

/** Alias used throughout the module. */
export type Expense = ExpenseResponse

// ---------------------------------------------------------------------------
// Expense request DTOs
// ---------------------------------------------------------------------------

export interface CreateExpenseRequest extends ExpenseStatementLineFields {
  category: ExpenseCategory
  subcategory?: string
  description: string
  reference?: string
  amount: MoneyRequestDTO
  tax_amount?: MoneyRequestDTO
  bearer_type: ExpenseBearerType
  bearer_id?: string
  property_id?: string
  unit_id?: string
  lease_id?: string
  vendor_id?: string
  incurred_date: string
  due_date?: string
  metadata?: Record<string, unknown>
}

/** If any statement-line field is sent the backend replaces all seven; send the full set. */
export interface UpdateExpenseRequest extends ExpenseStatementLineFields {
  description?: string
  reference?: string
  amount?: MoneyRequestDTO
  tax_amount?: MoneyRequestDTO
  due_date?: string
  subcategory?: string
  metadata?: Record<string, unknown>
}

export interface RejectExpenseRequest {
  reason: string
}

export interface MarkExpensePaidRequest {
  paid_at: string
  channel?: string
  channel_detail?: string
  payment_reference?: string
}

export interface VoidExpenseRequest {
  reason: string
}

export interface AttachReceiptRequest {
  file_id: string
}

// ---------------------------------------------------------------------------
// Statistics
// ---------------------------------------------------------------------------

// Phase 11 — enriched statistics types
export interface ExpenseMonthlyPoint {
  month: string             // "YYYY-MM"
  total_amount: MoneyResponseDTO
  count: number
}

export interface VendorAmountEntry {
  vendor_id: string
  vendor_name: string
  total_amount: MoneyResponseDTO
  count: number
}

export interface ExpenseStatisticsResponse {
  total_count: number
  count_by_status: Record<ExpenseStatus, number>
  // Phase 11 enriched fields
  total_amount_by_category: Record<ExpenseCategory, MoneyResponseDTO>
  total_amount_by_status: Record<ExpenseStatus, MoneyResponseDTO>
  total_amount_by_bearer: Record<ExpenseBearerType, MoneyResponseDTO>
  monthly_trend: ExpenseMonthlyPoint[]
  top_vendors_by_amount: VendorAmountEntry[]
  pending_approval_count: number
  pending_approval_amount: MoneyResponseDTO
}

// Phase 11 — vendor payables aging
export interface VendorAgingEntry {
  vendor_id: string
  vendor_name: string
  balance: MoneyResponseDTO
  oldest_entry_age_days: number
}

export interface VendorAgingReport {
  current: MoneyResponseDTO
  days_31_60: MoneyResponseDTO
  days_61_90: MoneyResponseDTO
  days_90_plus: MoneyResponseDTO
  total: MoneyResponseDTO
  by_vendor: VendorAgingEntry[]
}

// Phase 11 — advance exposure
export interface OwnerAdvanceExposureEntry {
  owner_id: string
  total_amount: MoneyResponseDTO
  count: number
}

export interface AdvanceAgingReport {
  bucket_0_30: MoneyResponseDTO
  bucket_31_60: MoneyResponseDTO
  bucket_61_90: MoneyResponseDTO
  bucket_90_plus: MoneyResponseDTO
  total_outstanding: MoneyResponseDTO
}

export interface AdvanceExposureSummary {
  total_outstanding: MoneyResponseDTO
  advance_count: number
  aging_buckets: AdvanceAgingReport
  top_owners_by_balance: OwnerAdvanceExposureEntry[]
}

// ---------------------------------------------------------------------------
// Filters
// ---------------------------------------------------------------------------

export interface ExpenseFilter {
  category?: ExpenseCategory
  bearer_type?: ExpenseBearerType
  status?: ExpenseStatus
  source_type?: ExpenseSourceType
  property_id?: string
  vendor_id?: string
  bearer_id?: string
  date_from?: string
  date_to?: string
  /** YYYY-MM-DD: the day a bill was paid. */
  paid_from?: string
  paid_to?: string
  amount_min?: number
  amount_max?: number
  search?: string
  page?: number
  limit?: number
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

// ---------------------------------------------------------------------------
// Paginated list response wrapper (generic API envelope)
// ---------------------------------------------------------------------------

export interface ExpenseListResponse {
  expenses: Expense[]
  total: number
  page: number
  limit: number
  has_more: boolean
  /** Total of every matching expense (minor units), when the server sends it. */
  amount_total?: number
  currency?: string
}
