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
  'draft',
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
  'draft',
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
  floor_number?: number | null
  status: UnitStatus | string
  market_rent?: Money | null
  /**
   * The lease occupying the unit (UnitLeaseSummary): sent with the unit only
   * while it has a current lease. Amounts are minor units of `currency`.
   */
  current_lease?: ApiUnitLease | null
}

/** UnitLeaseSummary: what a units table shows without a request per lease. */
export interface ApiUnitLease {
  lease_id: string
  lease_number?: string
  status?: string
  renter_id?: string
  renter_name?: string
  start_date?: string | null
  end_date?: string | null
  move_in_date?: string | null
  /** Minor units. */
  monthly_rent?: number | null
  /** What the renter owes now (invoices due and unpaid), minor units. */
  balance?: number | null
  currency?: string | null
  /** Not sent yet: when the backend adds it, a leaving tenant shows as "Notice". */
  termination_date?: string | null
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
    year_built?: number | null
    furnishing?: Furnishing | string
    /** m², optional. */
    living_area?: number | null
    /** m², optional. */
    land_area?: number | null
    floors?: number
    parking_spaces?: number
    condition?: PropertyCondition | string
    features?: Partial<PropertyFeaturesPayload> | null
    utilities?: Partial<PropertyUtilitiesPayload> | null
    /** Other characteristics the app does not edit; sent back unchanged. */
    [other: string]: unknown
  }
  /** Human-readable id, e.g. VF3W4-7VLKA-E. */
  property_code?: string | null
  owner_id: string
  /** The agency employee who manages the property (GET /users/{id}). */
  manager_id?: string | null
  is_multi_unit: boolean
  /** How a multi-unit property is owned: one owner, co-owners, or each unit its own owner. */
  ownership_model?: 'single_owner' | 'co_ownership' | 'unit_ownership' | string | null
  total_units?: number | null
  last_inspection_at?: string | null
  /** With include=units. The search path of the backend never sends them. */
  units?: ApiUnit[] | null
  // GET /properties/{id} sends these too.
  description?: string
  country?: string
  gps?: { latitude: number; longitude: number } | null
  land_registry_ref?: string
  lot_number?: string
  block?: string
  parcel?: string
  address_description?: string
  /** A well-known place nearby ("behind the Cocody market"). */
  landmark?: string
  /** A link to a 3D or video tour; shown only when it is an https:// link. */
  virtual_tour_url?: string
  images?: ApiPropertyImage[] | null
  /** Uploaded documents (POST /properties/{id}/documents); GET /properties/{id} sends them. */
  documents?: ApiPropertyDocument[] | null
}

/** DocumentType in property/domain/property.go. */
export const PROPERTY_DOCUMENT_TYPES = [
  'title_deed',
  'land_certificate',
  'building_permit',
  'tax_document',
  'inspection_report',
  'insurance',
  'other',
] as const
export type PropertyDocumentType = (typeof PROPERTY_DOCUMENT_TYPES)[number]

/** PropertyDocument in property.go. There is no endpoint to delete one. */
export interface ApiPropertyDocument {
  id: string
  document_type: PropertyDocumentType | string
  title: string
  file_name: string
  file_size?: number
  mime_type?: string
  /** An API path, e.g. /api/v1/files/{file id}/inline: needs the session's token. */
  file_url: string
  uploaded_at?: string
  created_at?: string
  expires_at?: string | null
  is_verified?: boolean
}

/** PropertyImage in property.go. Its `id` is what delete and set-cover take. */
export interface ApiPropertyImage {
  id: string
  /** An API path, e.g. /api/v1/files/{file id}/inline: needs the session's token. */
  image_url: string
  thumbnail_url?: string
  is_primary: boolean
  sort_order?: number
  is_active?: boolean
}

/**
 * How the list can be ordered: the `sortBy` column and `sortOrder` the API
 * takes (its allowed columns include these). "newest" is the API's default.
 */
export const PROPERTY_SORTS = {
  newest: { sortBy: 'created_at', sortOrder: 'desc' },
  oldest: { sortBy: 'created_at', sortOrder: 'asc' },
  title: { sortBy: 'title', sortOrder: 'asc' },
  area: { sortBy: 'total_area', sortOrder: 'desc' },
  value: { sortBy: 'current_value', sortOrder: 'desc' },
} as const
export type PropertySort = keyof typeof PROPERTY_SORTS
export const DEFAULT_PROPERTY_SORT: PropertySort = 'newest'

/**
 * GET /properties filters the list screen uses. Every filter combines with
 * the others, `search` and the owner included.
 */
export interface PropertyListFilters {
  page: number
  status?: FilterStatus
  ownerId?: string
  search?: string
  type?: PropertyType
  /** Current value of the property, in minor units (min_price / max_price). */
  minValue?: number
  maxValue?: number
  minBedrooms?: number
  /** Total area in m². */
  minArea?: number
  maxArea?: number
  city?: string
  /** Absent for the default order (newest first). */
  sort?: PropertySort
}

/** PropertyCondition in property.go. */
export type PropertyCondition = 'excellent' | 'good' | 'fair' | 'poor' | 'renovation_needed'

/** Furnishing levels the backend knows (FurnishingType in property.go). */
export type Furnishing = 'unfurnished' | 'semi_furnished' | 'fully_furnished'

/** PropertyFeatures in property.go; extra features go in additional_features. */
export interface PropertyFeaturesPayload {
  has_garden: boolean
  has_pool: boolean
  has_balcony: boolean
  has_terrace: boolean
  has_elevator: boolean
  has_security: boolean
  has_air_conditioning: boolean
  has_central_heating: boolean
  has_fireplace: boolean
  has_storage: boolean
  pet_friendly: boolean
  accessible_design: boolean
  additional_features: string[]
}

/** PropertyUtilities in property.go. */
export interface PropertyUtilitiesPayload {
  electricity: boolean
  water: boolean
  gas: boolean
  internet: boolean
  cable_tv: boolean
  waste_collection: boolean
}

/**
 * POST /properties body: CreatePropertyRequest in
 * property/application/services/property_service.go (the OpenAPI schema for it
 * is out of date). The backend requires title, property_type, city and
 * country, and an owner unless the ownership model is unit_ownership; a draft
 * needs neither the owner nor the city.
 */
export interface CreatePropertyPayload {
  title: string
  description?: string
  property_type: PropertyType
  owner_id?: string
  /** The agency user who manages the property. */
  manager_id?: string
  is_multi_unit: boolean
  /** Save as draft: the owner and the city can come later. */
  status?: 'draft'
  address: { street: string; city: string; country: string }
  city: string
  country: string
  /** The commune (Cocody, Plateau…); the list shows it. */
  neighborhood?: string
  /** "Near the main market, opposite the school". */
  address_description?: string
  /** Cadastral reference. */
  land_registry_ref?: string
  lot_number?: string
  block?: string
  parcel?: string
  gps?: { latitude: number; longitude: number }
  /** The backend applies them only with a total_area above 0. */
  characteristics?: {
    /** m². */
    total_area: number
    bedrooms: number
    bathrooms: number
    year_built?: number
    furnishing: Furnishing
    features: PropertyFeaturesPayload
    utilities: PropertyUtilitiesPayload
  }
  /** A well-known place nearby. */
  landmark?: string
  /** https:// link to a 3D or video tour. */
  virtual_tour_url?: string
}

/**
 * PUT /properties/{id} body (UpdatePropertyRequest in property_service.go):
 * only the fields sent change, and the address is merged field by field. It cannot change the type, the owner (a
 * transfer is PATCH /properties/{id}/transfer), the units or the status.
 * GPS can be set but not cleared (a missing gps means "unchanged").
 */
export interface UpdatePropertyPayload {
  /** Sent only to assign or change the manager: the API cannot remove one. */
  manager_id?: string
  title: string
  description: string
  address: { street: string; city: string; country: string }
  city: string
  country: string
  neighborhood: string
  address_description: string
  land_registry_ref: string
  lot_number: string
  block: string
  parcel: string
  gps?: { latitude: number; longitude: number }
  characteristics: ApiProperty['characteristics']
  /** An empty string clears it. */
  landmark?: string
  /** An empty string clears it. */
  virtual_tour_url?: string
}

/** One unit for POST /properties/{id}/units/bulk (CreateUnitRequest in unit_service.go). */
export interface CreateUnitPayload {
  unit_number: string
  unit_type: string
  floor_number?: number
  /** m². */
  total_area?: number
  bedrooms: number
  bathrooms: number
  /** Integer minor units (XOF has none). */
  market_rent?: Money
}

/**
 * PUT /units/{id} body (UpdateUnitRequest): only the fields sent change, so
 * the floor, area and rent can be changed but not cleared.
 */
export type UpdateUnitPayload = Partial<CreateUnitPayload>

/** POST /properties/{id}/units/bulk → 201 when all were created, 207 when some failed. */
export interface BulkUnitsResult {
  created: ApiUnit[]
  /** `index` is the unit's position in the request. */
  failed?: { index: number; unit_number: string; error: string }[] | null
  total_count: number
  success_count: number
  failed_count: number
}
