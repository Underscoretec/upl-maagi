/**
 * The agency dashboard's two reads. The API documents only a generic response,
 * so the fields are the backend's as seen on dev (2026-12-31). Money and counts
 * are numbers; missing blocks are handled in api.ts.
 */

export interface OverviewKpis {
  active_owners: number
  managed_properties: number
  occupancy_rate: number
  active_leases: number
}

export interface Portfolio {
  total: number
  rented: number
  vacant: number
  maintenance: number
  reserved: number
}

export interface Leasing {
  active_prospects: number
  viewings_this_week: number
  applications_under_review: number
  planned_move_ins: number
  leases_expiring_60d: number
}

export interface ToWatch {
  urgent_maintenance: number
  new_maintenance: number
  owner_decisions_pending: number
  leases_expiring: number
  statements_not_distributed: number
}

export interface FinancialCycle {
  /** 0 to 100. */
  rent_collection_rate: number
  overdue_accounts: number
  transactions_to_reconcile: number
}

export interface Trend {
  direction: 'up' | 'down' | 'flat'
  delta: number
}

export interface ActivityItem {
  type: string
  /** English; items with a `code` are worded from code and params. */
  summary: string
  at: string
  code?: string
  params?: Record<string, string>
}

export interface Overview {
  kpis: OverviewKpis
  portfolio: Portfolio
  leasing: Leasing
  mandates_by_type: Record<string, number>
  to_watch: ToWatch
  recent_activity: ActivityItem[]
  /** Only for callers with financial:view. */
  financial_cycle?: FinancialCycle
  /** Only once a baseline snapshot exists. */
  trends: Record<string, Trend>
  last_updated: string
}

/** engagement type → status → count. */
export type EngagementMatrix = Record<string, Record<string, number>>
