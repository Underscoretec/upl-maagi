/** Pure helpers behind the by-property rows and the status pills. */
import { STATUS_ORDER } from './engagementStatusStyles'
import { toDay } from './engagementCommission'
import type { Engagement, EngagementStatistics, EngagementStatus, EngagementType } from '@/types/engagement'

export const SERVICE_ORDER: EngagementType[] = ['rental', 'sales', 'tax']

export interface ServiceChip {
  service: EngagementType
  /** Status of the current engagement of the service (active > scheduled > paused > draft > closed). */
  status: EngagementStatus
  /** Start day of a scheduled engagement that follows an active one. */
  scheduledStart?: string
}

/** One chip per service the property has, so every row names its services. */
export function serviceChips(engagements: Engagement[]): ServiceChip[] {
  const chips: ServiceChip[] = []
  for (const service of SERVICE_ORDER) {
    const own = engagements.filter(e => e.engagement_type === service)
    if (own.length === 0) continue
    const status = STATUS_ORDER.find(s => own.some(e => e.status === s)) as EngagementStatus
    const chip: ServiceChip = { service, status }
    if (status === 'active') {
      const next = own.find(e => e.status === 'scheduled' && e.start_date)
      if (next) chip.scheduledStart = next.start_date
    }
    chips.push(chip)
  }
  return chips
}

/** True when the property's engagements do not all share the same status. */
export function hasMixedStatuses(engagements: Engagement[]): boolean {
  return new Set(engagements.map(e => e.status)).size > 1
}

/** Active engagement ending within `days` days (same rule as the statistics' "expiring soon"). */
export function isExpiring(e: Pick<Engagement, 'status' | 'end_date'>, today: string, days = 30): boolean {
  if (e.status !== 'active' || !e.end_date) return false
  const end = toDay(e.end_date)
  const limit = new Date(`${today}T00:00:00Z`)
  limit.setUTCDate(limit.getUTCDate() + days)
  return end >= today && end <= limit.toISOString().slice(0, 10)
}

/**
 * The API narrows the PROPERTIES by service/status/expiring but returns each property's whole
 * engagement list. Narrow the engagements shown the same way, so a service filter visibly filters.
 */
export function filterRowEngagements(
  engagements: Engagement[],
  filters: { type?: EngagementType | ''; status?: EngagementStatus | ''; expiring?: boolean },
  today: string
): Engagement[] {
  return engagements.filter(
    e =>
      (!filters.type || e.engagement_type === filters.type) &&
      (!filters.status || e.status === filters.status) &&
      (!filters.expiring || isExpiring(e, today))
  )
}

/** Counts for the status pills: global, or for one service when a service is selected. */
export function statusPillCounts(
  stats: Pick<EngagementStatistics, 'total' | 'by_status' | 'by_type' | 'by_type_and_status'>,
  type?: EngagementType | ''
): { all: number; byStatus: Record<EngagementStatus, number> } {
  const source = type ? stats.by_type_and_status?.[type] ?? {} : stats.by_status ?? {}
  const byStatus = {} as Record<EngagementStatus, number>
  for (const s of STATUS_ORDER) byStatus[s] = source[s] || 0
  const all = type ? stats.by_type?.[type] ?? STATUS_ORDER.reduce((n, s) => n + byStatus[s], 0) : stats.total || 0
  return { all, byStatus }
}
