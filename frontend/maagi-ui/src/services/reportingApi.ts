/**
 * Reporting API Service
 *
 * Handles all reporting and KPI dashboard-related API calls
 *
 * Created: 2025-11-07
 */

import { apiClient } from './apiClient'

export interface LeaseStatsResponse {
  total_leases: number
  active_leases: number
  draft_leases: number
  expiring_leases: number
  expired_leases: number
  terminated_leases: number
  total_monthly_rent: number
  average_rent: number
  occupancy_rate: number
  renewal_rate: number
}

export interface UnitStatisticsResponse {
  total_units: number
  occupied_units: number
  vacant_units: number
  maintenance_units: number
  occupancy_rate: number
}

export interface EngagementKPIStatsResponse {
  total: number
  by_status: Record<string, number>
  by_type: Record<string, number>
  by_type_and_status: Record<string, Record<string, number>>
  expiring_soon: number
  drafts_count: number
}

export interface AgencyFinancialStatsResponse {
  net_balance: { amount: number; currency: string }
  mtd_income: { amount: number; currency: string }
  mtd_expenses: { amount: number; currency: string }
}

export interface KPIDashboardResponse {
  owner_count: number
  active_owner_count: number
  inactive_owner_count: number
  property_count: number
  properties_with_leases: number
  properties_vacant: number
  renter_count: number
  maintenance_count: {
    submitted: number
    in_progress: number
    completed: number
  }
  revenue: {
    amount: number
    currency: string
  }
  unit_stats?: UnitStatisticsResponse
  lease_stats?: LeaseStatsResponse
  engagement_stats?: EngagementKPIStatsResponse
  agency_financials?: AgencyFinancialStatsResponse
  arrears_count?: number
  lease_count?: number
  last_updated: string
}

/**
 * Get KPI dashboard metrics
 */
export const getKPIDashboard = async (): Promise<KPIDashboardResponse> => {
  const response = await apiClient.get<{
    success: boolean
    message: string
    data: KPIDashboardResponse
  }>('/reporting/kpi-dashboard')

  return response.data.data
}

// ---------------------------------------------------------------------------
// Agency Home/Overview — GET /api/v1/reporting/agency-overview
// Mirrors services.AgencyOverviewResponse (internal/modules/reporting/application/
// services/agency_overview_service.go) field-for-field.
// ---------------------------------------------------------------------------

/** Mirrors services.OverviewKPIs — the Overview's top KPI strip. */
export interface OverviewKPIs {
  active_owners: number
  managed_properties: number
  occupancy_rate: number
  active_leases: number
}

/**
 * Mirrors services.OverviewPortfolio. total/rented/vacant/maintenance form the
 * unit-status partition behind occupancy_rate (occupancy_rate === rented/total);
 * available_soon is a separate forward-looking proxy (leases ending ≤30d) that
 * overlaps with rented and must NOT be summed into the occupancy donut.
 */
export interface OverviewPortfolio {
  total: number
  rented: number
  vacant: number
  maintenance: number
  reserved: number
  available_soon: number
}

/** Mirrors services.OverviewLeasing — the "Leasing & commitments" block. */
export interface OverviewLeasing {
  active_prospects: number
  viewings_this_week: number
  applications_under_review: number
  planned_move_ins: number
  leases_expiring_60d: number
}

/**
 * Mirrors services.OverviewMandates. by_type is keyed by engagement type
 * ("rental"/"sales"/"tax"); missing keys default to 0.
 */
export interface OverviewMandates {
  by_type: Record<string, number>
  expiring_soon: number
}

/** Mirrors services.OverviewToWatch — the operational "to watch" block. */
export interface OverviewToWatch {
  urgent_maintenance: number
  new_maintenance: number
  owner_decisions_pending: number
  leases_expiring: number
  statements_not_distributed: number
}

/** Mirrors services.ActivityFeedItem — one entry in the recent-activity feed. */
export interface ActivityFeedItem {
  type: string
  /** English fallback; items with a `code` are localized from code + params. */
  summary: string
  at: string
  code?: string
  params?: Record<string, string>
}

/**
 * Mirrors services.OverviewFinancialCycle. Only present on the response when
 * the caller holds financial:view (backend omits the field otherwise).
 */
export interface OverviewFinancialCycle {
  rent_collection_rate: number
  overdue_accounts: number
  transactions_to_reconcile: number
}

/**
 * Mirrors services.OverviewKPITrend — one KPI's movement vs the baseline
 * snapshot. delta is current − baseline in the KPI's own units (whole counts;
 * percentage points for occupancy_rate).
 */
export interface OverviewKPITrend {
  direction: 'up' | 'down' | 'flat'
  delta: number
}

/**
 * Mirrors services.OverviewKPITrends. Present only once a baseline snapshot
 * exists (~30 days of history). metrics is keyed by KPI name, so new KPIs
 * surface automatically without a frontend type change.
 */
export interface OverviewKPITrends {
  baseline_date: string
  metrics: Record<string, OverviewKPITrend>
}

/** Mirrors services.AgencyOverviewResponse. financial_cycle is omitted (not zeroed) for callers without financial:view. trends is omitted until a baseline snapshot exists. */
export interface AgencyOverviewResponse {
  kpis: OverviewKPIs
  portfolio: OverviewPortfolio
  leasing: OverviewLeasing
  mandates: OverviewMandates
  to_watch: OverviewToWatch
  recent_activity: ActivityFeedItem[]
  financial_cycle?: OverviewFinancialCycle
  trends?: OverviewKPITrends
  last_updated: string
}

export interface AgencyOverviewParams {
  /** Reserved for future period selection (e.g. "2026-09"); not yet read by the backend. */
  month?: string
}

/**
 * Get the agency-wide Home/Overview aggregation: KPIs, portfolio, leasing
 * pipeline, mandates (engagements), operational "to watch" counts, and
 * recent activity. The financial_cycle block is included only for callers
 * holding financial:view.
 */
export const getAgencyOverview = async (
  params?: AgencyOverviewParams
): Promise<AgencyOverviewResponse> => {
  const response = await apiClient.get<{
    success: boolean
    message: string
    data: AgencyOverviewResponse
  }>('/reporting/agency-overview', { params })

  return response.data.data
}

// ---------------------------------------------------------------------------
// My Work — GET /api/v1/reporting/my-work
// Mirrors services.MyWorkResponse (internal/modules/reporting/application/
// services/my_work_service.go) field-for-field. Accessible to any authenticated
// tenant user (no extra permission gate).
// ---------------------------------------------------------------------------

/** Mirrors services.AgendaEvent — one entry in "My agenda". start/end omitempty. */
export interface AgendaEvent {
  title: string
  location: string
  start_time?: string
  end_time?: string
  all_day: boolean
  event_type: string
}

/** Mirrors services.MyFilesMaintenance — assigned maintenance rolled up by status. */
export interface MyFilesMaintenance {
  by_status: Record<string, number>
  total: number
}

/**
 * Mirrors services.MyFiles — the operator's open files across sources.
 * owner_decisions/collection/move_in_out/disputes are tasks-derived and read 0
 * until the tasks reader port is wired; notes carries any such caveats.
 */
export interface MyFiles {
  maintenance: MyFilesMaintenance
  work_orders: number
  owner_decisions: number
  collection: number
  move_in_out: number
  disputes: number
  notes: string[]
}

/** Mirrors services.MyWorkKPICounts — the My Work KPI strip. */
export interface MyWorkKPICounts {
  overdue: number
  awaiting_third_party: number
  to_do_today: number
  this_week: number
}

/** Mirrors services.MyWorkResponse. */
export interface MyWorkResponse {
  my_agenda: AgendaEvent[]
  portfolio_activity: ActivityFeedItem[]
  my_files: MyFiles
  kpi_counts: MyWorkKPICounts
  last_updated: string
}

/**
 * Get the current user's "My Work" aggregation: agenda, portfolio activity,
 * open files by source, and the personal KPI counts.
 */
export const getMyWork = async (): Promise<MyWorkResponse> => {
  const response = await apiClient.get<{
    success: boolean
    message: string
    data: MyWorkResponse
  }>('/reporting/my-work')

  return response.data.data
}

// ---------------------------------------------------------------------------
// My Work — unified work queue (GET /reporting/my-work/items). Open tasks +
// non-terminal maintenance cases as one normalized list with per-scope counts
// (the P1 quick win of the unified-work-queue design).
// ---------------------------------------------------------------------------

export type WorkItemScope = 'mine' | 'all' | 'unassigned'

/** Mirrors services.WorkItem — one normalized row (task or maintenance case). */
export interface WorkItem {
  id: string
  source: 'task' | 'maintenance' | 'approval'
  work_type: string
  title: string
  subtitle?: string
  status: string
  priority: 'low' | 'medium' | 'high' | 'critical'
  due_at?: string
  assignee_user_id?: string
  is_unassigned: boolean
  /** Task rows act inline; module rows (maintenance) link out. */
  editable: boolean
  link_entity_type?: string
  link_entity_id?: string
  /** Unit number (e.g. "B-204") when the row carries a unit. */
  unit_label?: string
}

/** Mirrors services.WorkItemCounts — per-scope totals over the same union. */
export interface WorkItemCounts {
  mine: number
  agency: number
  unassigned: number
}

/** Mirrors services.WorkItemsResponse. */
export interface WorkItemsResponse {
  items: WorkItem[]
  total: number
  counts: WorkItemCounts
  scope: string
}

/**
 * Get the current user's unified work queue for a scope. Counts always reflect
 * the full union, so the scope tabs reconcile regardless of the items returned.
 */
export const getMyWorkItems = async (
  scope: WorkItemScope = 'mine',
  limit = 100
): Promise<WorkItemsResponse> => {
  const response = await apiClient.get<{
    success: boolean
    message: string
    data: WorkItemsResponse
  }>('/reporting/my-work/items', { params: { scope, limit } })

  return response.data.data
}

export const reportingApi = {
  getKPIDashboard,
  getAgencyOverview,
  getMyWork,
  getMyWorkItems
}
