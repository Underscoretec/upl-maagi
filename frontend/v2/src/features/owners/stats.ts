import type { OwnerStatCount, OwnerStatistics } from './api'
import { isPersonOwner } from './types'

export interface OwnerKpi {
  id: 'total' | 'active' | 'individual' | 'corporate'
  value: number
  /** Change vs last month, in percent; null when last month had none to compare with. */
  change: number | null
}

const percent = (now: number, before: number): number | null =>
  before > 0 ? ((now - before) / before) * 100 : null

const fromCount = (count: OwnerStatCount | undefined): Pick<OwnerKpi, 'value' | 'change'> => ({
  value: count?.count ?? 0,
  change: count && typeof count.change_percent === 'number' ? count.change_percent : null,
})

/**
 * The four cards of the owners list from GET /owners/stats. "Corporate" is
 * every organisation (every category but the people: individuals and sole
 * proprietors): the server counts each type apart, so they are added up here.
 */
export function ownerKpis(stats: OwnerStatistics): Record<OwnerKpi['id'], OwnerKpi> {
  const others = Object.entries(stats.by_owner_type)
    .filter(([type]) => !isPersonOwner(type))
    .map(([, count]) => count)
  const now = others.reduce((sum, c) => sum + (c?.count ?? 0), 0)
  const before = others.reduce((sum, c) => sum + (c?.previous_month ?? 0), 0)
  return {
    total: { id: 'total', ...fromCount(stats.total) },
    active: { id: 'active', ...fromCount(stats.by_status.active) },
    individual: { id: 'individual', ...fromCount(stats.by_owner_type.individual) },
    corporate: { id: 'corporate', value: now, change: percent(now, before) },
  }
}
