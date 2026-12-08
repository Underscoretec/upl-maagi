/**
 * Property API shapes, snake_case as the backend sends them.
 *
 * GET /properties returns the domain Property as JSON
 * (internal/modules/property/domain/property.go); only the fields the app uses.
 */
import type { Money } from '@/lib/format'

/** PropertyType in property/domain/property.go. */
export const PROPERTY_TYPES = [
  'residential',
  'apartment',
  'house',
  'villa',
  'studio',
  'building',
  'concession',
  'commercial',
  'land',
  'office',
  'warehouse',
  'retail',
  'venue',
  'unknown',
] as const
export type PropertyType = (typeof PROPERTY_TYPES)[number]

/** Every status the backend accepts (handlers/property_handler.go, getValidPropertyStatusList). */
export const PROPERTY_STATUSES = [
  'available',
  'partially_rented',
  'fully_rented',
  'rented',
  'sold',
  'under_construction',
  'maintenance',
  'terminated',
  'inactive',
] as const
export type PropertyStatus = (typeof PROPERTY_STATUSES)[number]

/** Offered in the status filter: `rented` is a legacy value, `inactive` means deleted. */
export const FILTER_STATUSES = [
  'available',
  'partially_rented',
  'fully_rented',
  'under_construction',
  'maintenance',
  'sold',
  'terminated',
] as const satisfies readonly PropertyStatus[]
export type FilterStatus = (typeof FILTER_STATUSES)[number]

/** UnitStatus in property/domain/unit.go. */
export const UNIT_STATUSES = [
  'available',
  'rented',
  'owner_occupied',
  'maintenance',
  'renovation',
  'reserved',
  'inactive',
] as const
export type UnitStatus = (typeof UNIT_STATUSES)[number]

export interface ApiUnit {
  id: string
  unit_number: string
  unit_type: string
  bedrooms: number
  bathrooms: number
  /** m². */
  total_area?: number | null
  status: UnitStatus | string
  market_rent?: Money | null
}

export interface ApiProperty {
  id: string
  title: string
  property_type: PropertyType | string
  property_status: PropertyStatus | string
  address: { street: string; city: string; district?: string; country: string }
  neighborhood: string
  city: string
  characteristics: {
    /** m². */
    total_area: number
    bedrooms: number
    bathrooms: number
  }
  /** Human-readable id, e.g. VF3W4-7VLKA-E. */
  property_code?: string | null
  owner_id: string
  is_multi_unit: boolean
  total_units?: number | null
  last_inspection_at?: string | null
  /** With include=units. The search path of the backend never sends them. */
  units?: ApiUnit[] | null
}

/** GET /properties filters the list screen uses. */
export interface PropertyListFilters {
  page: number
  status?: FilterStatus
  ownerId?: string
  search?: string
}
