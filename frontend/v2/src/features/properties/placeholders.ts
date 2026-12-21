/**
 * PLACEHOLDER DATA: everything on the properties list the API cannot give yet.
 * Replace each part when its endpoint exists, then delete this file.
 *
 * - Rent collected and open repairs: not in GET /properties (they live in the
 *   financial and maintenance modules, with no per-property summary).
 */
import type { Money } from '@/lib/format'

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
