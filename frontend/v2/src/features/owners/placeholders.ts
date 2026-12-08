/**
 * PLACEHOLDER DATA: everything on the owners list the API cannot give yet.
 * The names are invented. Replace each part when its endpoint exists, then
 * delete this file.
 *
 * - KPI cards: no owner statistics endpoint (counts by status and type, change
 *   vs last month).
 * - Contact person and manager: the agency staff assigned to an owner. Not in
 *   the owner API, and GET /owners cannot filter by them.
 */

export interface OwnerKpi {
  id: 'total' | 'active' | 'individual' | 'corporate'
  value: number
  /** Change vs last month, in percent. */
  change: number
}

export const PLACEHOLDER_KPIS: OwnerKpi[] = [
  { id: 'total', value: 13, change: 10.1 },
  { id: 'active', value: 13, change: 5.2 },
  { id: 'individual', value: 11, change: 2 },
  { id: 'corporate', value: 2, change: -2.2 },
]

export const PLACEHOLDER_STAFF = [
  'Fatou Dosso',
  'Amadou Koné',
  'Aïcha Traoré',
  'Jean Kouassi',
  'Marie Diallo',
  'Ibrahim Touré',
] as const

/** A stable invented contact person and manager per owner, so rows do not reshuffle. */
export function placeholderAssignment(ownerId: string): { contact: string; manager: string } {
  let hash = 0
  for (const char of ownerId) hash = (hash * 31 + char.charCodeAt(0)) >>> 0
  const pick = (offset: number) => PLACEHOLDER_STAFF[(hash + offset) % PLACEHOLDER_STAFF.length]!
  return { contact: pick(0), manager: pick(3) }
}
