import type { BadgeVariants } from '@/components/ui/badge'
import type { ApiProperty, ApiUnit } from './types'

/** "Angré Bessikoi, Cocody, Abidjan": street, neighbourhood and city, without repeats. */
export function propertyAddress(property: ApiProperty): string {
  const parts = [
    property.address?.street,
    property.neighborhood || property.address?.district,
    property.city || property.address?.city,
  ]
    .map((part) => part?.trim())
    .filter((part): part is string => !!part)
  return [...new Set(parts)].join(', ')
}

export interface UnitSummary {
  total: number
  occupied: number
  available: number
  reserved: number
  renovation: number
  maintenance: number
}

const UNIT_BUCKET: Record<string, Exclude<keyof UnitSummary, 'total'>> = {
  rented: 'occupied',
  owner_occupied: 'occupied',
  available: 'available',
  reserved: 'reserved',
  renovation: 'renovation',
  maintenance: 'maintenance',
}

/** Unit counts by what matters on the list; inactive (removed) units are not counted. */
export function unitSummary(units: readonly ApiUnit[]): UnitSummary {
  const summary: UnitSummary = {
    total: 0,
    occupied: 0,
    available: 0,
    reserved: 0,
    renovation: 0,
    maintenance: 0,
  }
  for (const unit of units) {
    if (unit.status === 'inactive') continue
    summary.total++
    const bucket = UNIT_BUCKET[unit.status]
    if (bucket) summary[bucket]++
  }
  return summary
}

const STATUS_VARIANT: Record<string, BadgeVariants['variant']> = {
  available: 'success',
  partially_rented: 'info',
  fully_rented: 'violet',
  rented: 'violet',
  under_construction: 'warning',
  maintenance: 'warning',
}

/** Sold, terminated, inactive and unknown values are muted. */
export const statusVariant = (status: string) => STATUS_VARIANT[status] ?? 'muted'

const UNIT_STATUS_VARIANT: Record<string, BadgeVariants['variant']> = {
  available: 'success',
  rented: 'violet',
  owner_occupied: 'violet',
  reserved: 'info',
  maintenance: 'warning',
  renovation: 'warning',
}

export const unitStatusVariant = (status: string) => UNIT_STATUS_VARIANT[status] ?? 'muted'

const COMMERCIAL = new Set(['commercial', 'office', 'warehouse', 'retail', 'venue'])
const LAND = new Set(['land', 'concession'])

/** Homes green, business premises blue, land violet. */
export function typeVariant(type: string): BadgeVariants['variant'] {
  if (COMMERCIAL.has(type)) return 'info'
  if (LAND.has(type)) return 'violet'
  return type === 'unknown' ? 'muted' : 'success'
}

/**
 * A link the page may open: only https://, so an API value such as
 * "javascript:…" or "data:…" can never become a clickable link. null otherwise.
 */
export function safeExternalUrl(value: string | null | undefined): string | null {
  const text = value?.trim()
  if (!text) return null
  try {
    const url = new URL(text)
    return url.protocol === 'https:' && url.hostname ? url.href : null
  } catch {
    return null
  }
}
