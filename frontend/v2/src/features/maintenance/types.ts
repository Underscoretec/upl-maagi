/**
 * GET /maintenance/dashboard and /maintenance/analytics/kpis. The API spec calls
 * both only `object`: these are the fields seen on the dev server, all optional
 * here and checked before use.
 */
export interface ApiMaintenanceDashboard {
  /** Not seen with data yet: these are the old app's field names. */
  category_breakdown?: { category?: string; count?: number; percentage?: number }[] | null
}

export interface ApiMaintenanceKpis {
  pending_requests?: number
  emergency_requests?: number
  overdue_items?: number
  /** Only ever seen as 0; read as 0 to 100, like the category percentages. */
  completion_rate?: number
}

export interface MaintenanceCategory {
  category: string
  count: number
  /** 0 to 100. */
  percentage: number
}

export interface MaintenanceDashboard {
  /** Largest first; null when the rows could not be read. */
  categories: MaintenanceCategory[] | null
}

/** The figures on the cards. */
export interface MaintenanceKpis {
  pending: number
  emergency: number
  overdue: number
  /** 0 to 100. */
  completionRate: number
}
