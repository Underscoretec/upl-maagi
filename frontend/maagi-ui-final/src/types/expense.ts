/**
 * Expense module types — mirrors the Go DTOs exactly (snake_case on wire).
 *
 * IMPORTANT – Money amounts:
 *   • Requests: send `amount` in **major units** (e.g. 500 000 XOF).
 *   • Responses: read `amount_major` for display (the backend also returns
 *     `amount` in minor units, but XOF exponent = 0 so they're equal).
 *   • Never multiply XOF by 100 — that bug existed before and was fixed by
 *     migration 20260412000001.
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

export type ExpenseSourceType = 'manual' | 'work_order' | 'recurring' | 'tax' | 'import'

/**
 * Closed enum — MUST match backend `internal/modules/financial/domain/expense_category.go`.
 * Any new value here must first be added server-side, otherwise the API returns
 * `{ error: "Bad Request", code: "invalid_category" }`.
 */
export type ExpenseCategory =
  // Property operations — default bearer: owner
  | 'maintenance'
  | 'repair'
  | 'insurance'
  | 'utilities'
  | 'hoa_fees'
  | 'property_tax'
  | 'land_tax'
  | 'cleaning'
  | 'security'
  | 'gardening'
  // Agency management — default bearer: agency
  | 'office_rent'
  | 'software_subscription'
  | 'marketing'
  | 'professional_legal'
  | 'professional_accounting'
  | 'bank_fees'
  | 'office_supplies'
  | 'travel'
  // Renter-attributable — default bearer: renter
  | 'damage'
  | 'late_penalty'
  // Catch-all
  | 'other'

// ---------------------------------------------------------------------------
// Money DTOs (ISO 4217 aware)
// ---------------------------------------------------------------------------

/** Wire shape for requests — amount in major units (e.g. francs, dollars). */
export interface MoneyRequestDTO {
  amount: number
  currency: string
}

/** Wire shape for responses — backend returns both minor + major units. */
export interface MoneyResponseDTO {
  amount: number // minor units (centimes); for XOF this equals major
  amount_major: number // major units (francs) — USE THIS for display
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

export interface CreateExpenseRequest {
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

export interface UpdateExpenseRequest {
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
}

export interface VoidExpenseRequest {
  reason: string
}

export interface AttachReceiptRequest {
  file_id: string
}

// ---------------------------------------------------------------------------
// Statistics (Phase 11)
// ---------------------------------------------------------------------------

export interface ExpenseMonthlyPoint {
  month: string // "YYYY-MM"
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
  total_amount_by_category: Record<ExpenseCategory, MoneyResponseDTO>
  total_amount_by_status: Record<ExpenseStatus, MoneyResponseDTO>
  total_amount_by_bearer: Record<ExpenseBearerType, MoneyResponseDTO>
  monthly_trend: ExpenseMonthlyPoint[]
  top_vendors_by_amount: VendorAmountEntry[]
  pending_approval_count: number
  pending_approval_amount: MoneyResponseDTO
}

// ---------------------------------------------------------------------------
// Vendor payables aging (Phase 11)
// ---------------------------------------------------------------------------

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

// ---------------------------------------------------------------------------
// Advance exposure (Phase 11)
// ---------------------------------------------------------------------------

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
  amount_min?: number
  amount_max?: number
  search?: string
  page?: number
  limit?: number
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

// ---------------------------------------------------------------------------
// Paginated list response wrapper
// ---------------------------------------------------------------------------

export interface ExpenseListResponse {
  expenses: Expense[]
  total: number
  page: number
  limit: number
  has_more: boolean
}
