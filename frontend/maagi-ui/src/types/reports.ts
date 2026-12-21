/**
 * Types for the Agency Financial Roll-Up Reports feature.
 *
 * All fields are in snake_case to match the backend JSON contract.
 * See: docs/proposals/agency/reporting/agency-financial-rollup-reports.md
 */

// ---------------------------------------------------------------------------
// Enums / string unions
// ---------------------------------------------------------------------------

export type ReportType = 'renter_balances' | 'owner_disbursements' | 'expenses_by_bearer'

export type ReportGranularity = 'rollup' | 'detail'

export type ReportFormat = 'json' | 'csv'

export type ReportStatus = 'pending' | 'queued' | 'running' | 'completed' | 'failed'

// ---------------------------------------------------------------------------
// Catalogue
// ---------------------------------------------------------------------------

export interface CatalogueEntry {
  id: ReportType
  display_name_key: string
  description_key: string
  supported_granularities: ReportGranularity[]
  supported_formats: ReportFormat[]
  params_schema_ref?: string
}

export interface ReportCatalogue {
  report_types: CatalogueEntry[]
}

// ---------------------------------------------------------------------------
// Submission params (per report type)
// ---------------------------------------------------------------------------

export interface RenterBalancesParams {
  start_date?: string
  end_date?: string
  import_job_id?: string
  source?: string
  status?: string[]
  renter_id?: string
  min_outstanding?: number
  // detail-mode pagination
  page?: number
  page_size?: number
}

export interface OwnerDisbursementsParams {
  start_date?: string
  end_date?: string
  mode?: 'advances_only' | 'ledger_only' | 'all'
  import_job_id?: string
  owner_id?: string
  page?: number
  page_size?: number
}

export interface ExpensesByBearerParams {
  start_date?: string
  end_date?: string
  bearer_type?: string
  source_type?: string
  import_job_id?: string
  category?: string[]
  page?: number
  page_size?: number
}

export type ReportParams = RenterBalancesParams | OwnerDisbursementsParams | ExpensesByBearerParams

// ---------------------------------------------------------------------------
// Submission request
// ---------------------------------------------------------------------------

export interface SubmitReportRequest {
  report_type: ReportType
  granularity?: ReportGranularity
  format: ReportFormat
  params: ReportParams
}

// ---------------------------------------------------------------------------
// Job / status
// ---------------------------------------------------------------------------

export interface ReportLinks {
  self?: string
  result?: string
  renter?: string
  leases?: string
  payments?: string
  owner?: string
  ledger?: string
  advances?: string
  bearer?: string
  expenses?: string
}

export interface ReportJob {
  job_id: string
  report_type: ReportType
  granularity?: ReportGranularity
  format: ReportFormat
  status: ReportStatus
  submitted_at: string
  submitted_by?: string
  started_at?: string
  completed_at?: string
  duration_ms?: number
  row_count?: number
  params?: ReportParams
  result_url?: string
  result_expires_at?: string
  first_downloaded_at?: string
  error_message?: string
  // Present on the submit response: true when the result was computed inline
  // (fast path). The submit endpoint is always 202; this flags the fast path.
  inlined?: boolean
  _links?: ReportLinks
}

// ---------------------------------------------------------------------------
// Result payload shapes
// ---------------------------------------------------------------------------

export interface MoneyAmount {
  amount: number
  currency: string
}

// renter_balances rollup
export interface RenterYearRow {
  year: number
  due: number
  paid: number
  outstanding: number
}

// LeaseRollupEntry is the per-lease breakdown nested inside a renter row.
// Renter-level totals (total_due/paid/outstanding/by_year) are sums across
// this slice — the per-lease grain powers the "expand-within-expand" UX and
// the (renter, lease, year) CSV grain.
export interface LeaseRollupEntry {
  lease_id: string
  lease_number: string
  total_due: number
  total_paid: number
  total_outstanding: number
  by_year: RenterYearRow[]
}

export interface RenterRollupEntry {
  renter_id: string
  renter_code: string
  renter_name: string
  renter_salutation?: string | null
  lease_count: number
  leases: LeaseRollupEntry[]
  total_due: number
  total_paid: number
  total_outstanding: number
  by_year: RenterYearRow[]
  _links?: ReportLinks
}

export interface RenterBalancesTotals {
  total_due: number
  total_paid: number
  total_outstanding: number
  renter_count: number
}

export interface RenterBalancesResult {
  period: { start_date: string; end_date: string }
  currency: string
  totals: RenterBalancesTotals
  renters: RenterRollupEntry[]
}

// owner_disbursements rollup
export interface OwnerYearRow {
  year: number
  disbursed: number
  advance_count: number
  ledger_debit_count: number
}

export interface OwnerRollupEntry {
  owner_id: string
  owner_code: string
  owner_name: string
  owner_salutation?: string | null
  property_count: number
  total_disbursed: number
  by_year: OwnerYearRow[]
  _links?: ReportLinks
}

export interface OwnerDisbursementsTotals {
  total_disbursed: number
  owner_count: number
}

export interface OwnerDisbursementsResult {
  period: { start_date: string; end_date: string }
  currency: string
  totals: OwnerDisbursementsTotals
  owners: OwnerRollupEntry[]
}

// expenses_by_bearer rollup
export interface BearerYearCategoryRow {
  year: number
  category: string
  amount: number
}

export interface BearerRollupEntry {
  bearer_type: string
  bearer_id: string
  bearer_name: string
  total: number
  by_year_and_category: BearerYearCategoryRow[]
  _links?: ReportLinks
}

export interface BearerTypeTotal {
  amount: number
  count: number
}

export interface ExpensesBearerTotals {
  total_expenses: number
  by_bearer_type: Record<string, BearerTypeTotal>
}

export interface ExpensesByBearerResult {
  period: { start_date: string; end_date: string }
  currency: string
  totals: ExpensesBearerTotals
  bearers: BearerRollupEntry[]
}

export type RollupResult = RenterBalancesResult | OwnerDisbursementsResult | ExpensesByBearerResult

export interface ReportResult {
  job_id: string
  report_type: ReportType
  format: ReportFormat
  granularity: ReportGranularity
  data?: RollupResult
  /** For CSV jobs, the backend may return a direct URL rather than inline data */
  download_url?: string
}

// ---------------------------------------------------------------------------
// SSE event payload
// ---------------------------------------------------------------------------

export interface ReportSSEEvent {
  type: 'report_completed' | 'report_failed'
  job_id: string
  report_type: ReportType
  status: ReportStatus
  completed_at?: string
  duration_ms?: number
  row_count?: number
  format?: ReportFormat
  result_url?: string
  result_expires_at?: string
  error_message?: string | null
}

// ---------------------------------------------------------------------------
// List / pagination
// ---------------------------------------------------------------------------

/**
 * Paginated response shape from `GET /api/v1/analytics/agency/reports`.
 *
 * Matches the project-wide envelope produced by `presentation.SendPaginatedResponse`
 * — see `internal/shared/presentation/pagination.go`. The list is named `items`
 * (not `jobs`) to stay consistent with every other paginated endpoint in MAAGI.
 */
export interface ReportJobsPage {
  items: ReportJob[]
  total: number
  page: number
  page_size: number
  total_pages?: number
  has_next?: boolean
  has_previous?: boolean
}
