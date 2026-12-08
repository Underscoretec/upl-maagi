/**
 * PLACEHOLDER DATA: everything on the properties list the API cannot give yet.
 * Replace each part when its endpoint exists, then delete this file.
 *
 * - KPI cards: no property statistics endpoint (counts by status, change vs last month).
 * - Rent collected and open repairs: not in GET /properties (they live in the
 *   financial and maintenance modules, with no per-property summary).
 */
import type { Money } from '@/lib/format'

export interface PropertyKpi {
  id: 'total' | 'fullyRented' | 'partiallyRented' | 'available' | 'maintenance'
  value: number
  /** Change vs last month, in percent. */
  change: number
}

export const PLACEHOLDER_KPIS: PropertyKpi[] = [
  { id: 'total', value: 24, change: 8.3 },
  { id: 'fullyRented', value: 11, change: 4.5 },
  { id: 'partiallyRented', value: 6, change: 0 },
  { id: 'available', value: 5, change: -1.6 },
  { id: 'maintenance', value: 2, change: 2.1 },
]

/** Stable invented figures per property, so they do not change between renders. */
export function placeholderActivity(propertyId: string): {
  rentCollected: Money
  openRepairs: number
} {
  let hash = 0
  for (const char of propertyId) hash = (hash * 31 + char.charCodeAt(0)) >>> 0
  return {
    rentCollected: { amount: (hash % 40) * 25_000, currency: 'XOF' },
    openRepairs: hash % 4,
  }
}
