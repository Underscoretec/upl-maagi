/**
 * GET /maintenance/dashboard and /maintenance/analytics/kpis. The API spec calls
 * both only `object`: these are the fields seen on the dev server, all optional
 * here and checked before use.
 */
export interface ApiMaintenanceDashboard {
  /** Not seen with data yet: these are the old app's field names. */
  category_breakdown?: { category?: string; count?: number; percentage?: number }[] | null
  quick_stats?: {
    pending_requests?: number
    in_progress_requests?: number
    completed_this_month?: number
  } | null
  current_month?: { metrics?: { average_rating?: number } | null } | null
  year_to_date?: { metrics?: { average_rating?: number } | null } | null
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
  /** Null when the figures could not be read. */
  statuses: StatusFigures | null
  /** Average satisfaction, up to 5; null when nobody has rated yet. */
  rating: number | null
}

/**
 * Pending and in progress do not overlap (`open_requests` repeats pending). The
 * server counts an approved request as in progress.
 */
export interface StatusFigures {
  pending: number
  inProgress: number
  completedThisMonth: number
}

/** The figures on the cards. */
export interface MaintenanceKpis {
  pending: number
  emergency: number
  overdue: number
  /** 0 to 100. */
  completionRate: number
}
