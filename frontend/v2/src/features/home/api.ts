import { api } from '@/lib/api'
import type { EngagementMatrix, Overview } from './types'

export const homeKeys = {
  all: ['home'] as const,
  overview: () => ['home', 'overview'] as const,
  engagements: () => ['home', 'engagements'] as const,
}

const count = (value: unknown) => (typeof value === 'number' && Number.isFinite(value) ? value : 0)

/** Every field of `keys` as a number: a missing or null one is 0. */
function counts<K extends string>(source: unknown, keys: readonly K[]): Record<K, number> {
  const block = (source ?? {}) as Record<string, unknown>
  return Object.fromEntries(keys.map((key) => [key, count(block[key])])) as Record<K, number>
}

interface RawOverview extends Partial<Omit<Overview, 'trends' | 'mandates_by_type'>> {
  mandates?: { by_type?: Record<string, number> | null } | null
  trends?: { metrics?: Overview['trends'] | null } | null
}

/** GET /reporting/agency-overview. An answer without figures is an error, not zeros. */
export async function getOverview(signal?: AbortSignal): Promise<Overview> {
  const data = await api.get<RawOverview | null>('/reporting/agency-overview', { signal })
  if (!data?.kpis || !data.portfolio) throw new Error('invalid overview response')
  return {
    kpis: counts(data.kpis, [
      'active_owners',
      'managed_properties',
      'occupancy_rate',
      'active_leases',
    ]),
    portfolio: counts(data.portfolio, ['total', 'rented', 'vacant', 'maintenance', 'reserved']),
    leasing: counts(data.leasing, [
      'active_prospects',
      'viewings_this_week',
      'applications_under_review',
      'planned_move_ins',
      'leases_expiring_60d',
    ]),
    mandates_by_type: data.mandates?.by_type ?? {},
    to_watch: counts(data.to_watch, [
      'urgent_maintenance',
      'new_maintenance',
      'owner_decisions_pending',
      'leases_expiring',
      'statements_not_distributed',
    ]),
    recent_activity: data.recent_activity ?? [],
    financial_cycle: data.financial_cycle
      ? counts(data.financial_cycle, [
          'rent_collection_rate',
          'overdue_accounts',
          'transactions_to_reconcile',
        ])
      : undefined,
    trends: data.trends?.metrics ?? {},
    last_updated: data.last_updated ?? '',
  }
}

/** GET /reporting/kpi-dashboard: only the engagement type × status counts are used. */
export async function getEngagementMatrix(signal?: AbortSignal): Promise<EngagementMatrix> {
  const data = await api.get<{
    engagement_stats?: { by_type_and_status?: EngagementMatrix | null } | null
  } | null>('/reporting/kpi-dashboard', { signal })
  return data?.engagement_stats?.by_type_and_status ?? {}
}
