import { api, ApiError } from '@/lib/api'

import type {
  ApiMaintenanceDashboard,
  ApiMaintenanceKpis,
  MaintenanceCategory,
  MaintenanceDashboard,
  MaintenanceKpis,
} from './types'

export const maintenanceKeys = {
  all: ['maintenance'] as const,
  dashboard: () => [...maintenanceKeys.all, 'dashboard'] as const,
  kpis: () => [...maintenanceKeys.all, 'kpis'] as const,
}

const isCount = (value: unknown): value is number =>
  typeof value === 'number' && Number.isInteger(value) && value >= 0

/** Null when there are rows but none can be read, so that does not pass for "no data". */
function toCategories(
  rows: ApiMaintenanceDashboard['category_breakdown'],
): MaintenanceCategory[] | null {
  if (rows == null) return []
  if (!Array.isArray(rows)) return null
  const valid = rows.flatMap((row) =>
    typeof row?.category === 'string' && row.category && isCount(row.count)
      ? [{ category: row.category, count: row.count, percentage: row.percentage }]
      : [],
  )
  if (rows.length > 0 && valid.length === 0) return null
  const total = valid.reduce((sum, row) => sum + row.count, 0)
  return valid
    .map((row) => ({
      ...row,
      percentage: Math.min(
        100,
        Math.max(0, row.percentage ?? (total ? (row.count / total) * 100 : 0)),
      ),
    }))
    .sort((a, b) => b.count - a.count)
}

/** Recent requests shown at first, and added by each "Load more", up to the most. */
export const RECENT_SHOWN = 5
export const RECENT_MOST = 100

export async function getDashboard(signal?: AbortSignal): Promise<MaintenanceDashboard> {
  const data = await api.get<ApiMaintenanceDashboard | null>('/maintenance/dashboard', { signal })
  if (!data) {
    throw new ApiError(502, 'invalid_response', 'The maintenance dashboard cannot be read')
  }
  return { categories: toCategories(data.category_breakdown) }
}

/** The four figures. A missing one is an error: zeros would say nothing is waiting. */
export async function getKpis(signal?: AbortSignal): Promise<MaintenanceKpis> {
  const data = await api.get<ApiMaintenanceKpis | null>('/maintenance/analytics/kpis', { signal })
  const pending = data?.pending_requests
  const emergency = data?.emergency_requests
  const overdue = data?.overdue_items
  const rate = data?.completion_rate
  if (
    !isCount(pending) ||
    !isCount(emergency) ||
    !isCount(overdue) ||
    typeof rate !== 'number' ||
    !(rate >= 0 && rate <= 100)
  ) {
    throw new ApiError(502, 'invalid_response', 'The maintenance figures cannot be read')
  }
  return { pending, emergency, overdue, completionRate: rate }
}
