// Property Type Enum
export enum PropertyType {
  RESIDENTIAL = 'residential',
  APARTMENT = 'apartment',
  HOUSE = 'house',
  COMMERCIAL = 'commercial',
  LAND = 'land',
  OFFICE = 'office',
  WAREHOUSE = 'warehouse',
  RETAIL = 'retail',
  BUILDING = 'building',
}

// Property Status Enum
export enum PropertyStatus {
  AVAILABLE = 'available',
  RENTED = 'rented',
  PARTIALLY_RENTED = 'partially_rented',
  FULLY_RENTED = 'fully_rented',
  LEASED = 'leased',
  SOLD = 'sold',
  UNDER_CONSTRUCTION = 'under_construction',
  MAINTENANCE = 'maintenance',
}

export interface PropertyAddress {
  street: string
  city: string
  district: string
  country: string
  postal_code?: string
}

export interface GPSLocation {
  latitude: number
  longitude: number
}

export interface Money {
  amount: number
  currency: string
}

export interface PropertyFeatures {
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
  additional_features?: string[] | null
}

export interface PropertyUtilities {
  electricity: boolean
  water: boolean
  gas: boolean
  internet: boolean
  cable_tv: boolean
  waste_collection: boolean
}

export interface PropertyCharacteristics {
  total_area: number
  living_area: number
  land_area: number
  bedrooms: number
  bathrooms: number
  floors: number
  parking_spaces: number
  year_built?: number
  condition: 'excellent' | 'good' | 'fair' | 'poor' | 'needs_renovation'
  furnishing: 'fully_furnished' | 'semi_furnished' | 'unfurnished'
  features: PropertyFeatures
  utilities: PropertyUtilities
}

export interface PropertyDocument {
  id: string
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
  tenant_id: string
  property_id: string
  document_type: string
  title: string
  file_name: string
  file_size: number
  mime_type: string
  file_url: string
  uploaded_by: string
  uploaded_at: string
  is_verified: boolean
}

export interface PropertyImage {
  id: string
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
  tenant_id: string
  property_id: string
  image_type: string
  title: string
  description: string
  file_name: string
  file_size: number
  image_url: string
  thumbnail_url: string
  width: number
  height: number
  is_primary: boolean
  sort_order: number
  uploaded_by: string
  uploaded_at: string
}

export interface Property {
  id: string
  created_at: string
  updated_at: string
  updated_by: string
  tenant_id: string
  version: number
  title: string
  description: string
  property_type: PropertyType
  property_status: PropertyStatus
  address: PropertyAddress
  neighborhood: string
  city: string
  region: string
  country: string
  gps: GPSLocation
  location_data?: Record<string, unknown>
  import_metadata?: Record<string, unknown>
  characteristics: PropertyCharacteristics
  property_code: string
  property_code_version: number
  owner_id: string
  manager_id: string
  is_multi_unit?: boolean
  total_units?: number
  ownership_model?: string
  purchase_price: Money
  current_value: Money
  documents: PropertyDocument[]
  images: PropertyImage[]
  legal_info: Record<string, unknown>
  created_by: string
}

/** Unit (rentable unit within a property) for lease assignment */
export interface Unit {
  id: string
  property_id: string
  tenant_id: string
  unit_number: string
  unit_type: string
  status: string
  floor_number?: number
  total_area?: number
  bedrooms?: number
  bathrooms?: number
  market_rent?: { amount: number; currency: string }
  description?: string
  created_at?: string
  updated_at?: string
}

/** Payload for creating a single unit (POST /properties/:id/units) */
export interface CreateUnitInput {
  unit_number: string
  unit_type: string
  floor_number?: number
  total_area?: number
  bedrooms?: number
  bathrooms?: number
  furnishing?: string
  description?: string
  market_rent?: { amount: number; currency: string }
}

/** Payload for updating a unit (PUT /units/:unitId) - all fields optional */
export interface UpdateUnitInput {
  unit_number?: string
  unit_type?: string
  floor_number?: number
  total_area?: number
  bedrooms?: number
  bathrooms?: number
  furnishing?: string
  description?: string
  market_rent?: { amount: number; currency: string }
}

/** Payload for bulk creating units (POST /properties/:id/units/bulk) */
export interface BulkCreateUnitsPayload {
  units: CreateUnitInput[]
}

export interface PropertyListResponse {
  success: boolean
  message: string
  data: {
    properties: Property[]
    total: number
    page: number
    page_size: number
  }
}

export interface CreatePropertyInput {
  title: string
  description: string
  property_type:
    | 'residential'
    | 'apartment'
    | 'house'
    | 'commercial'
    | 'land'
    | 'office'
    | 'warehouse'
    | 'retail'
  property_status: 'available' | 'rented' | 'sold' | 'maintenance' | 'under_construction'
  address: PropertyAddress
  neighborhood: string
  city: string
  region: string
  country: string
  gps: GPSLocation
  characteristics: Omit<PropertyCharacteristics, 'year_built'>
  owner_id: string
  manager_id?: string
  purchase_price: Money
  current_value: Money
}

export interface UpdatePropertyInput {
  title?: string
  description?: string
  property_type?:
    | 'residential'
    | 'apartment'
    | 'house'
    | 'commercial'
    | 'land'
    | 'office'
    | 'warehouse'
    | 'retail'
  property_status?: 'available' | 'rented' | 'sold' | 'under_construction' | 'maintenance' | 'draft'
  address?: PropertyAddress
  neighborhood?: string
  city?: string
  region?: string
  country?: string
  gps?: GPSLocation
  characteristics?: Partial<PropertyCharacteristics>
  owner_id?: string
  manager_id?: string
  purchase_price?: Money
  current_value?: Money
  legal_info?: Record<string, unknown>
}

/**
 * Property filters matching backend API parameters
 * Note: Frontend uses friendly names, service layer maps to backend parameter names
 */
export interface PropertyFilters {
  // Backend: status
  status?:
    | 'available'
    | 'partially_rented'
    | 'rented'
    | 'sold'
    | 'under_construction'
    | 'maintenance'
    | 'draft'
    | 'inactive'

  // Backend: type (mapped from property_type in service)
  property_type?:
    | 'apartment'
    | 'house'
    | 'office'
    | 'retail'
    | 'warehouse'
    | 'land'
    | 'villa'
    | 'building'
    | 'commercial'
    | 'residential'

  // Backend: owner_id
  owner_id?: string

  // Backend: city
  city?: string

  // Backend: min_rent (mapped from min_price in service)
  min_price?: number

  // Backend: max_rent (mapped from max_price in service)
  max_price?: number

  // Backend: search
  search?: string

  // Backend: page
  page?: number

  // Backend: limit (mapped from page_size in service)
  page_size?: number

  // Legacy support - these map to page_size
  limit?: number
  offset?: number

  // Backend: filter to properties under an active engagement of the given
  // kind (e.g. "rental"). Used by the lease-creation property picker.
  has_active_engagement?: 'rental' | 'sale' | 'management'

  // Backend: filter to properties that have at least one rentable unit.
  // Used by the lease-creation property picker.
  has_available_unit?: boolean

  // Additional frontend-only filters (not sent to backend)
  region?: string
  manager_id?: string
  min_area?: number
  max_area?: number
  bedrooms?: number
}

export interface BulkPropertyImportRow {
  property_type:
    | 'residential'
    | 'apartment'
    | 'house'
    | 'commercial'
    | 'land'
    | 'office'
    | 'warehouse'
    | 'retail'
  property_status: 'available' | 'rented' | 'maintenance' | 'unavailable' | 'draft'
  title: string
  description?: string
  owner_id: string
  // Listing type and rental pricing
  listing_type?: 'rent' | 'sale'
  monthly_rent?: number
  rental_currency?: string
  security_deposit?: number
  additional_monthly_charges?: number
  charges_description?: string
  // Address fields
  address_street: string
  address_city: string
  address_district?: string
  address_region?: string
  address_country: string
  neighborhood?: string
  total_area: number
  living_area?: number
  land_area?: number
  bedrooms?: number
  bathrooms?: number
  floors?: number
  parking_spaces?: number
  year_built?: number
  condition?: 'excellent' | 'good' | 'fair' | 'poor'
  furnishing?: 'furnished' | 'semi_furnished' | 'unfurnished' | 'fully_furnished'
  purchase_price?: number
  currency?: string
  // Document flags
  has_title_deed?: 'yes' | 'no'
  has_survey_plan?: 'yes' | 'no'
  has_building_permit?: 'yes' | 'no'
  has_occupancy_certificate?: 'yes' | 'no'
  has_property_tax_receipt?: 'yes' | 'no'
  has_insurance_policy?: 'yes' | 'no'
  // Amenities and utilities (pipe-separated)
  amenities?: string
  utilities?: string
  notes?: string
  // Computed fields
  row_number?: number
  validation_errors?: string[]
  is_draft?: boolean
}

export interface BulkPropertyImportResult {
  total: number
  successful: number
  failed: number
  errors: Array<{
    row: number
    title: string
    error: string
  }>
  created_properties: Property[]
}
