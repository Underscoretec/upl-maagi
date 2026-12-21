import type { BaseFilters } from './api'

export interface Property {
  id: string
  propertyCode?: string        // Human-readable property identifier (e.g., ABC12-XY345-K)
  propertyCodeVersion?: number // Version of property code format (1 or 2)
  title: string
  description: string
  type: PropertyType
  status: PropertyStatus
  price: number
  currency: string
  ownerId?: string
  ownerName?: string           // Owner's full name for display purposes
  ownerSalutation?: string     // Owner's title code; none for a company
  address: string
  city: string
  region: string
  postalCode: string
  country: string
  neighborhood?: string
  bedrooms: number
  bathrooms: number
  area: number
  yearBuilt: number
  images: PropertyImage[]
  documents: PropertyDocument[]
  characteristics: PropertyCharacteristics
  tenantId: string
  createdAt: string
  updatedAt: string
  createdBy: string

  // Multi-unit property fields
  isMultiUnit?: boolean
  ownershipModel?: OwnershipModel
  totalArea?: number
  totalFloors?: number  // Number of floors in the building (multi-unit)

  // Flexible address fields - Administrative hierarchy
  municipality?: string
  department?: string
  district?: string
  estate?: string

  // Flexible address fields - Cadastral data
  lotNumber?: string
  section?: string
  parcel?: string
  block?: string
  cadastralReference?: string
  landRegistryRef?: string

  // Flexible address fields - Alternative identifiers
  addressDescription?: string
  latitude?: number
  longitude?: number
  plusCode?: string
  what3words?: string

  // Import metadata
  importMetadata?: Record<string, unknown>
  locationData?: Record<string, unknown>
}

export interface PropertyImage {
  id: string
  url: string
  filename: string
  caption?: string
  alt?: string
  title?: string
  description?: string
  thumbnailUrl?: string
  size?: number
  uploadedAt?: string
  isPrimary: boolean
  order: number
}

export interface PropertyDocument {
  id: string
  name: string
  filename?: string
  url: string
  mimeType: string
  type: DocumentType
  size: number
  description?: string
  tags?: string[]
  accessLevel?: 'private' | 'team' | 'public'
  expiryDate?: string
  uploadedAt: string
  updatedAt: string
}

export interface PropertyCharacteristics {
  hasParking: boolean
  hasGarden: boolean
  hasBalcony: boolean
  hasPool: boolean
  hasElevator: boolean
  hasAirConditioning: boolean
  hasHeating: boolean
  hasFireplace: boolean
  hasBasement: boolean
  hasAttic: boolean
  floor?: number | null
  totalFloors?: number | null
  energyRating?: string
  furnished: boolean
  [key: string]: boolean | number | string | null | undefined
}

export type PropertyType =
  | 'residential'
  | 'apartment'
  | 'house'
  | 'villa'
  | 'studio'
  | 'building'
  | 'concession'
  | 'commercial'
  | 'land'
  | 'office'
  | 'warehouse'
  | 'retail'
  | 'venue'
  | 'unknown'

export type PropertyStatus =
  | 'available'
  | 'partially_rented'
  | 'fully_rented'
  | 'rented'  // Legacy - maps to fully_rented
  | 'managed'  // Tax-managed property (tax engagement only, no rental)
  | 'sold'
  | 'under_construction'
  | 'maintenance'
  | 'inactive'
  | 'pending'  // Legacy
  | 'draft'    // Legacy

export type DocumentType = 
  | 'legal'
  | 'financial'
  | 'technical'
  | 'photos'
  | 'other'

export interface PropertyFilters extends BaseFilters {
  type?: PropertyType
  status?: PropertyStatus
  minPrice?: number
  maxPrice?: number
  minBedrooms?: number
  maxBedrooms?: number
  minBathrooms?: number
  maxBathrooms?: number
  minArea?: number
  maxArea?: number
  minYearBuilt?: number
  maxYearBuilt?: number
  city?: string
  region?: string
  ownerId?: string
  hasParking?: boolean
  hasGarden?: boolean
  hasPool?: boolean
  furnished?: boolean
  sortBy?: PropertySortField
}

export type PropertySortField = 
  | 'title'
  | 'price'
  | 'area'
  | 'bedrooms'
  | 'bathrooms'
  | 'yearBuilt'
  | 'createdAt'
  | 'updatedAt'

export interface CreatePropertyRequest {
  title: string
  description: string
  type: PropertyType
  status: PropertyStatus
  price: number
  currency: string
  ownerId: string
  address: string
  city: string
  region: string
  postalCode: string
  country: string
  neighborhood?: string
  bedrooms: number
  bathrooms: number
  area: number
  yearBuilt: number
  images: File[]
  characteristics: Partial<PropertyCharacteristics>

  // Multi-unit property fields
  isMultiUnit?: boolean
  ownershipModel?: OwnershipModel
  totalArea?: number
  totalFloors?: number  // Number of floors in the building (multi-unit)

  // Flexible address fields - Administrative hierarchy
  municipality?: string
  department?: string
  district?: string
  estate?: string

  // Flexible address fields - Cadastral data
  lotNumber?: string
  section?: string
  parcel?: string
  block?: string
  cadastralReference?: string
  landRegistryRef?: string

  // Flexible address fields - Alternative identifiers
  addressDescription?: string
  latitude?: number
  longitude?: number
  plusCode?: string
  what3words?: string

  // JSONB bag for pack-declared field keys that don't have a first-class
  // Property slot (e.g. Côte d'Ivoire "landmark"). Framework fallback so
  // packs can add novel concepts without a platform release.
  locationData?: Record<string, unknown>

  // Import metadata
  metadata?: Record<string, unknown>

  // Units for multi-unit properties (created after property creation)
  units?: Partial<CreateUnitRequest>[]
}

export interface UpdatePropertyRequest extends Partial<CreatePropertyRequest> {
  id: string
}

export interface PropertyListResponse {
  properties: Property[]
  total: number
  page: number
  limit: number
}

export interface PropertyCodeValidation {
  code: string
  isValid: boolean
  formatDetected: boolean
  version: number
  details?: PropertyCodeDetails
  errors?: string[]
  warnings?: string[]
}

export interface PropertyCodeDetails {
  tenantPrefix: string
  propertySuffix: string
  checksum?: string
  checksumValid?: boolean
  formatName: string
  formatPattern: string
  length: number
  supportsChecksum: boolean
}

// Unit Management Types
export type UnitType =
  | 'apartment'
  | 'studio'
  | 'penthouse'
  | 'loft'
  | 'duplex'
  | 'retail'
  | 'office'
  | 'warehouse'
  | 'parking'
  | 'storage'
  | 'commercial'

export type UnitStatus =
  | 'available'
  | 'rented'
  | 'owner_occupied'
  | 'maintenance'
  | 'renovation'
  | 'reserved'
  | 'inactive'

export type OwnershipModel =
  | 'single_owner'
  | 'co_ownership'
  | 'unit_ownership'

export type UnitFurnishing =
  | 'unfurnished'
  | 'semi_furnished'
  | 'furnished'

export interface Unit {
  id: string
  propertyId: string
  unitNumber: string
  unitType: UnitType
  status: UnitStatus
  floor?: number
  bedrooms: number
  bathrooms: number
  area: number

  // Market rent (expected/advertised rent for this unit)
  marketRent?: MoneyAmount
  // Legacy field - kept for backward compatibility
  rentAmount?: number          // @deprecated Use marketRent.amount instead
  currency?: string            // @deprecated Use marketRent.currency instead

  description?: string
  furnishing?: UnitFurnishing
  features?: Record<string, any>

  // Current occupancy
  currentLeaseId?: string
  currentRenterId?: string
  currentRenterName?: string   // Display convenience
  currentRenterSalutation?: string

  // Ownership (for unit_ownership model - condo style)
  ownerId?: string
  ownerName?: string           // Display convenience
  ownerSalutation?: string

  createdAt: string
  updatedAt: string
}

// Money amount with currency
export interface MoneyAmount {
  amount: number
  currency: string
}

export interface CreateUnitRequest {
  propertyId: string
  unitNumber: string
  unitType: UnitType
  status: UnitStatus
  floor?: number
  bedrooms: number
  bathrooms: number
  area: number

  // Market rent
  marketRent?: MoneyAmount
  rentAmount?: number          // @deprecated Use marketRent instead
  currency?: string            // @deprecated Use marketRent.currency instead

  description?: string
  furnishing?: UnitFurnishing
  ownerId?: string             // For unit_ownership model (condo)
  features?: Record<string, any>
}

export interface UpdateUnitRequest extends Partial<CreateUnitRequest> {
  id: string
}

export interface UnitStatistics {
  totalUnits: number
  availableUnits: number
  rentedUnits: number
  ownerOccupiedUnits: number
  maintenanceUnits: number
  renovationUnits: number
  reservedUnits: number
  inactiveUnits: number
  occupancyRate: number
  totalMonthlyRent: number
  averageRentPerUnit: number
}

export interface UnitListResponse {
  units: Unit[]
  total: number
  page: number
  limit: number
}