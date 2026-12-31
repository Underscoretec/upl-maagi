import { isApiError } from '@/lib/api'
import type { ActivityItem, EngagementMatrix, Portfolio, Trend } from './types'

export interface Change {
  /** Percent, or percentage points for a rate. Signed. */
  value: number
  direction: Trend['direction']
}

/**
 * The API gives the change as a count. `points` shows it as it is (a rate);
 * otherwise it becomes a percentage of the value it started from, and nothing
 * when that was zero.
 */
export function changeOf(
  trend: Trend | undefined,
  current: number,
  points = false,
): Change | undefined {
  if (!trend || !Number.isFinite(trend.delta)) return undefined
  if (trend.direction === 'flat') return { value: 0, direction: 'flat' }
  const delta = trend.direction === 'down' ? -Math.abs(trend.delta) : Math.abs(trend.delta)
  if (points) return { value: delta, direction: trend.direction }
  const base = current - delta
  if (base <= 0) return undefined
  return { value: (delta / base) * 100, direction: trend.direction }
}

export const clampRate = (rate: number) => Math.max(0, Math.min(100, rate))

export interface PortfolioPart {
  id: 'rented' | 'vacant' | 'reserved' | 'maintenance' | 'other'
  count: number
}

/** Occupied and vacant always; the rest only when above 0, so the rows add up. */
export function portfolioParts(portfolio: Portfolio) {
  const rented = Math.max(0, portfolio.rented)
  const vacant = Math.max(0, portfolio.vacant)
  const reserved = Math.max(0, portfolio.reserved)
  const maintenance = Math.max(0, portfolio.maintenance)
  const listed = rented + vacant + reserved + maintenance
  const total = Math.max(portfolio.total, listed)
  const parts: PortfolioPart[] = [
    { id: 'rented', count: rented },
    { id: 'vacant', count: vacant },
    { id: 'reserved', count: reserved },
    { id: 'maintenance', count: maintenance },
    { id: 'other', count: total - listed },
  ]
  return {
    total,
    parts: parts.filter((p) => p.id === 'rented' || p.id === 'vacant' || p.count > 0),
  }
}

export const ENGAGEMENT_BUCKETS = ['active', 'setup', 'closed'] as const
export type EngagementBucket = (typeof ENGAGEMENT_BUCKETS)[number]

const BUCKET: Record<string, EngagementBucket> = {
  active: 'active',
  draft: 'setup',
  paused: 'setup',
}

export interface EngagementRow {
  type: string
  total: number
  buckets: Record<EngagementBucket, number>
}

/** Biggest first. Without the status split, the per-type counts show as active. */
export function engagementRows(
  matrix: EngagementMatrix | undefined,
  byType: Record<string, number>,
): EngagementRow[] {
  const source: EngagementMatrix =
    matrix && Object.keys(matrix).length
      ? matrix
      : Object.fromEntries(Object.entries(byType).map(([type, n]) => [type, { active: n }]))
  return Object.entries(source)
    .map(([type, statuses]) => {
      const buckets = { active: 0, setup: 0, closed: 0 }
      for (const [status, n] of Object.entries(statuses ?? {})) {
        buckets[BUCKET[status] ?? 'closed'] += n || 0
      }
      return { type, buckets, total: buckets.active + buckets.setup + buckets.closed }
    })
    .filter((row) => row.total > 0)
    .sort((a, b) => b.total - a.total)
}

/** A round top for the scale: 5 equal steps of 1, 2, 5, 10, 20, 50… */
export function axisMax(value: number): number {
  const raw = Math.max(1, value) / 5
  const power = 10 ** Math.floor(Math.log10(raw))
  const step = [1, 2, 5, 10].map((m) => m * power).find((s) => s >= raw) ?? 10 * power
  return Math.max(1, Math.ceil(step)) * 5
}

export const ACTIVITY_TABS = ['all', 'maintenance', 'finance', 'properties'] as const
export type ActivityTab = (typeof ACTIVITY_TABS)[number]

const TAB_OF: Record<string, Exclude<ActivityTab, 'all'>> = {
  maintenance: 'maintenance',
  payment: 'finance',
  property: 'properties',
  lease: 'properties',
  move_in: 'properties',
  move_out: 'properties',
  owner: 'properties',
}

/** The tab a type belongs to; an unknown type shows under All only. */
export const tabOf = (type: string) => TAB_OF[type]

export const inTab = (items: ActivityItem[], tab: ActivityTab) =>
  tab === 'all' ? items : items.filter((item) => tabOf(item.type) === tab)

/** The reader's calendar day of a moment, '' when it is not one. */
export function dayOf(iso: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  const two = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${two(date.getMonth() + 1)}-${two(date.getDate())}`
}

/** Consecutive items of the same day, in the API's order. */
export function byDay(items: ActivityItem[]) {
  const groups: { day: string; items: ActivityItem[] }[] = []
  for (const item of items) {
    const day = dayOf(item.at)
    const last = groups[groups.length - 1]
    if (last && last.day === day) last.items.push(item)
    else groups.push({ day, items: [item] })
  }
  return groups
}

/** Whole days since a moment; undefined when there is none. */
export function daysSince(iso: string | null | undefined, now = Date.now()) {
  const at = iso ? new Date(iso).getTime() : Number.NaN
  return Number.isNaN(at) ? undefined : Math.max(0, Math.floor((now - at) / 86_400_000))
}

export const isForbidden = (error: unknown) => isApiError(error) && error.status === 403

export function homeErrorKey(error: unknown, area = 'dashboard'): string {
  if (isForbidden(error)) return `${area}.errors.forbidden`
  if (isApiError(error) && error.code === 'network_error') return `${area}.errors.network`
  return `${area}.errors.load`
}
