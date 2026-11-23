import type { BulkOwnerImportRow } from '@/types/owner'
import type { BulkRenterImportRow } from '@/types/renter'
import type { BulkPropertyImportRow } from '@/types/property'
import { mapRowByGuess } from './fieldMapping'

export interface ParsedCSV<T> {
  data: T[]
  errors: Array<{
    row: number
    field?: string
    message: string
  }>
}

export function parseCSV(csvContent: string): ParsedCSV<Record<string, string>> {
  const lines = csvContent.trim().split('\n')
  const errors: ParsedCSV<Record<string, string>>['errors'] = []

  if (lines.length < 2) {
    return {
      data: [],
      errors: [{ row: 0, message: 'CSV file is empty or has no data rows' }],
    }
  }

  // Parse header
  const firstLine = lines[0]
  if (!firstLine) {
    return {
      data: [],
      errors: [{ row: 0, message: 'CSV file has no header row' }],
    }
  }
  const headers = firstLine.split(',').map((h) => h.trim())

  // Parse data rows
  const data: Record<string, string>[] = []

  for (let i = 1; i < lines.length; i++) {
    const currentLine = lines[i]
    if (!currentLine) continue
    const line = currentLine.trim()
    if (!line) continue // Skip empty lines

    const values = parseCSVLine(line)

    if (values.length !== headers.length) {
      errors.push({
        row: i + 1,
        message: `Row has ${values.length} columns, expected ${headers.length}`,
      })
      continue
    }

    const row: Record<string, string> = {}
    headers.forEach((header, index) => {
      row[header] = values[index]?.trim() || ''
    })

    data.push(row)
  }

  return { data, errors }
}

// Handle CSV values that might contain commas within quotes
function parseCSVLine(line: string): string[] {
  const values: string[] = []
  let current = ''
  let inQuotes = false

  for (let i = 0; i < line.length; i++) {
    const char = line[i]

    if (char === '"') {
      inQuotes = !inQuotes
    } else if (char === ',' && !inQuotes) {
      values.push(current)
      current = ''
    } else {
      current += char
    }
  }

  values.push(current)
  return values
}

export function validateOwnerRow(
  row: Record<string, string>,
  rowNumber: number,
): {
  isValid: boolean
  errors: string[]
  data?: BulkOwnerImportRow
} {
  const errors: string[] = []

  // Email is always required (backend requirement)
  if (!row.email) {
    errors.push('email is required')
  } else {
    // Email format validation
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
    if (!emailRegex.test(row.email)) {
      errors.push(`Invalid email format: ${row.email}`)
    }
  }

  // Default owner_type to 'individual' if not provided (backend does this)
  const ownerType = row.owner_type || 'individual'

  // Validate owner_type enum
  if (!['individual', 'company', 'trust', 'partnership'].includes(ownerType)) {
    errors.push(
      `Invalid owner_type: ${ownerType}. Must be: individual, company, trust, or partnership`,
    )
  }

  // Owner type specific validation (matches backend logic)
  if (ownerType === 'individual') {
    if (!row.first_name) errors.push('first_name is required for individual owners')
    if (!row.last_name) errors.push('last_name is required for individual owners')
  } else if (['company', 'trust', 'partnership'].includes(ownerType)) {
    if (!row.company_name) errors.push(`company_name is required for ${ownerType} owners`)
  }

  // Status validation (optional, defaults to 'active' in backend)
  if (row.status && !['active', 'inactive', 'suspended'].includes(row.status)) {
    errors.push(`Invalid status: ${row.status}. Must be: active, inactive, or suspended`)
  }

  // Tax rate validation (must be a valid number if provided)
  if (row.tax_rate && isNaN(parseFloat(row.tax_rate))) {
    errors.push(`Invalid tax_rate: ${row.tax_rate}. Must be a valid number`)
  }

  // Document flags validation (yes/no only) - these are optional
  const documentFields = [
    'has_identity_card',
    'has_title_deed',
    'has_bank_statement',
    'has_tax_assessment',
    'has_electricity_bill',
    'has_water_bill',
    'has_insurance_policy',
  ]

  documentFields.forEach((field) => {
    if (row[field] && !['yes', 'no', ''].includes(row[field].toLowerCase())) {
      errors.push(`${field} must be 'yes' or 'no', got: ${row[field]}`)
    }
  })

  if (errors.length > 0) {
    return { isValid: false, errors }
  }

  // Determine verification status based on required documents
  const hasIdentityCard = row.has_identity_card?.toLowerCase() === 'yes'
  const hasTitleDeed = row.has_title_deed?.toLowerCase() === 'yes'
  const hasBankStatement = row.has_bank_statement?.toLowerCase() === 'yes'

  const verification_status =
    hasIdentityCard && hasTitleDeed && hasBankStatement ? 'verified' : 'pending'

  // Convert to BulkOwnerImportRow
  const data: BulkOwnerImportRow = {
    owner_type: ownerType as BulkOwnerImportRow['owner_type'],
    first_name: row.first_name || '',
    last_name: row.last_name || '',
    company_name: row.company_name || undefined,
    manager_name: row.manager_name || undefined,
    email: row.email || '',
    phone: row.phone || '',
    status: (row.status as BulkOwnerImportRow['status']) || 'active', // Default to 'active'
    address_street: row.address_street || undefined,
    address_city: row.address_city || undefined,
    address_region: row.address_region || undefined,
    address_postal_code: row.address_postal_code || undefined,
    address_country: row.address_country || undefined,
    tax_id: row.tax_id || undefined,
    tax_type: row.tax_type || undefined,
    tax_rate: row.tax_rate ? parseFloat(row.tax_rate) : undefined,
    has_identity_card: (row.has_identity_card?.toLowerCase() as 'yes' | 'no') || undefined,
    has_title_deed: (row.has_title_deed?.toLowerCase() as 'yes' | 'no') || undefined,
    has_bank_statement: (row.has_bank_statement?.toLowerCase() as 'yes' | 'no') || undefined,
    has_tax_assessment: (row.has_tax_assessment?.toLowerCase() as 'yes' | 'no') || undefined,
    has_electricity_bill: (row.has_electricity_bill?.toLowerCase() as 'yes' | 'no') || undefined,
    has_water_bill: (row.has_water_bill?.toLowerCase() as 'yes' | 'no') || undefined,
    has_insurance_policy: (row.has_insurance_policy?.toLowerCase() as 'yes' | 'no') || undefined,
    notes: row.notes || undefined,
    row_number: rowNumber,
    verification_status,
  }

  return { isValid: true, errors: [], data }
}

export function processOwnerImportCSV(csvContent: string): {
  validRows: BulkOwnerImportRow[]
  invalidRows: Array<{
    row: number
    data: Record<string, string>
    errors: string[]
  }>
  parseErrors: ParsedCSV<Record<string, string>>['errors']
} {
  const { data, errors: parseErrors } = parseCSV(csvContent)
  const validRows: BulkOwnerImportRow[] = []
  const invalidRows: Array<{
    row: number
    data: Record<string, string>
    errors: string[]
  }> = []

  data.forEach((row, index) => {
    const rowNumber = index + 2 // +2 because: +1 for 1-based indexing, +1 for header row
    const validation = validateOwnerRow(row, rowNumber)

    if (validation.isValid && validation.data) {
      validRows.push(validation.data)
    } else {
      invalidRows.push({
        row: rowNumber,
        data: row,
        errors: validation.errors,
      })
    }
  })

  return { validRows, invalidRows, parseErrors }
}

// Renter validation
export function validateRenterRow(
  row: Record<string, string>,
  rowNumber: number,
): {
  isValid: boolean
  errors: string[]
  data?: BulkRenterImportRow
} {
  const errors: string[] = []

  // Required fields validation
  if (!row.renter_type) errors.push('renter_type is required')
  if (!row.email) errors.push('email is required')
  if (!row.phone) errors.push('phone is required')

  // Renter type specific validation
  if (row.renter_type === 'individual') {
    if (!row.first_name) errors.push('first_name is required for individual renters')
    if (!row.last_name) errors.push('last_name is required for individual renters')
  } else if (row.renter_type === 'corporate') {
    if (!row.company_name) errors.push('company_name is required for corporate renters')
  } else if (row.renter_type) {
    errors.push(`Invalid renter_type: ${row.renter_type}. Must be: individual or corporate`)
  }

  // Enum validation
  if (
    row.status &&
    !['active', 'inactive', 'pending', 'suspended', 'prospect'].includes(row.status)
  ) {
    errors.push(
      `Invalid status: ${row.status}. Must be: active, inactive, pending, suspended, or prospect`,
    )
  }

  if (
    row.employment_status &&
    !['employed', 'self_employed', 'unemployed', 'student', 'retired'].includes(
      row.employment_status,
    )
  ) {
    errors.push(
      `Invalid employment_status: ${row.employment_status}. Must be: employed, self_employed, unemployed, student, or retired`,
    )
  }

  // Email format validation
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  if (row.email && !emailRegex.test(row.email)) {
    errors.push(`Invalid email format: ${row.email}`)
  }

  // Yes/no validation
  if (row.has_pets && !['yes', 'no', ''].includes(row.has_pets.toLowerCase())) {
    errors.push(`has_pets must be 'yes' or 'no', got: ${row.has_pets}`)
  }

  // Number validations
  if (row.monthly_income && isNaN(parseFloat(row.monthly_income))) {
    errors.push(`Invalid monthly_income: ${row.monthly_income}`)
  }
  if (row.max_budget && isNaN(parseFloat(row.max_budget))) {
    errors.push(`Invalid max_budget: ${row.max_budget}`)
  }
  if (row.lease_duration_months && isNaN(parseInt(row.lease_duration_months))) {
    errors.push(`Invalid lease_duration_months: ${row.lease_duration_months}`)
  }
  if (row.number_of_occupants && isNaN(parseInt(row.number_of_occupants))) {
    errors.push(`Invalid number_of_occupants: ${row.number_of_occupants}`)
  }

  if (errors.length > 0) {
    return { isValid: false, errors }
  }

  // Convert to BulkRenterImportRow
  const data: BulkRenterImportRow = {
    renter_type: row.renter_type as BulkRenterImportRow['renter_type'],
    status: (row.status as BulkRenterImportRow['status']) || 'prospect',
    first_name: row.first_name || '',
    last_name: row.last_name || '',
    email: row.email || '',
    phone: row.phone || '',
    date_of_birth: row.date_of_birth || undefined,
    nationality: row.nationality || undefined,
    company_name: row.company_name || undefined,
    tax_id: row.tax_id || undefined,
    address_street: row.address_street || undefined,
    address_city: row.address_city || undefined,
    address_district: row.address_district || undefined,
    address_region: row.address_region || undefined,
    address_country: row.address_country || undefined,
    address_postal_code: row.address_postal_code || undefined,
    employment_status:
      (row.employment_status as BulkRenterImportRow['employment_status']) || undefined,
    employer_name: row.employer_name || undefined,
    employer_phone: row.employer_phone || undefined,
    monthly_income: row.monthly_income ? parseFloat(row.monthly_income) : undefined,
    currency: row.currency || undefined,
    emergency_contact_name: row.emergency_contact_name || undefined,
    emergency_contact_relationship: row.emergency_contact_relationship || undefined,
    emergency_contact_phone: row.emergency_contact_phone || undefined,
    emergency_contact_email: row.emergency_contact_email || undefined,
    property_id: row.property_id || undefined,
    property_address: row.property_address || undefined,
    move_in_date: row.move_in_date || undefined,
    lease_duration_months: row.lease_duration_months
      ? parseInt(row.lease_duration_months)
      : undefined,
    max_budget: row.max_budget ? parseFloat(row.max_budget) : undefined,
    preferred_locations: row.preferred_locations || undefined,
    number_of_occupants: row.number_of_occupants ? parseInt(row.number_of_occupants) : undefined,
    has_pets: (row.has_pets?.toLowerCase() as 'yes' | 'no') || undefined,
    pet_details: row.pet_details || undefined,
    notes: row.notes || undefined,
    row_number: rowNumber,
    is_prospect: row.status === 'prospect' || !row.property_id,
  }

  return { isValid: true, errors: [], data }
}

export function processRenterImportCSV(csvContent: string): {
  validRows: BulkRenterImportRow[]
  invalidRows: Array<{
    row: number
    data: Record<string, string>
    errors: string[]
  }>
  parseErrors: ParsedCSV<Record<string, string>>['errors']
} {
  const { data, errors: parseErrors } = parseCSV(csvContent)
  const validRows: BulkRenterImportRow[] = []
  const invalidRows: Array<{
    row: number
    data: Record<string, string>
    errors: string[]
  }> = []

  data.forEach((row, index) => {
    const rowNumber = index + 2 // +2 because: +1 for 1-based indexing, +1 for header row
    const validation = validateRenterRow(row, rowNumber)

    if (validation.isValid && validation.data) {
      validRows.push(validation.data)
    } else {
      invalidRows.push({
        row: rowNumber,
        data: row,
        errors: validation.errors,
      })
    }
  })

  return { validRows, invalidRows, parseErrors }
}

// Property validation
export function validatePropertyRow(
  row: Record<string, string>,
  rowNumber: number,
): {
  isValid: boolean
  errors: string[]
  data?: BulkPropertyImportRow
} {
  const errors: string[] = []

  // Required fields validation
  if (!row.property_type) errors.push('property_type is required')
  if (!row.title) errors.push('title is required')
  if (!row.owner_id) errors.push('owner_id is required')
  if (!row.address_street) errors.push('address_street is required')
  if (!row.address_city) errors.push('address_city is required')
  if (!row.address_country) errors.push('address_country is required')
  if (!row.total_area) errors.push('total_area is required')

  // Property type validation
  const validPropertyTypes = [
    'residential',
    'apartment',
    'house',
    'commercial',
    'land',
    'office',
    'warehouse',
    'retail',
  ]
  if (row.property_type && !validPropertyTypes.includes(row.property_type)) {
    errors.push(
      `Invalid property_type: ${row.property_type}. Must be one of: ${validPropertyTypes.join(', ')}`,
    )
  }

  // Property status validation
  const validStatuses = ['available', 'rented', 'maintenance', 'unavailable', 'draft']
  if (row.property_status && !validStatuses.includes(row.property_status)) {
    errors.push(
      `Invalid property_status: ${row.property_status}. Must be one of: ${validStatuses.join(', ')}`,
    )
  }

  // Condition validation
  if (row.condition && !['excellent', 'good', 'fair', 'poor'].includes(row.condition)) {
    errors.push(`Invalid condition: ${row.condition}. Must be: excellent, good, fair, or poor`)
  }

  // Furnishing validation
  if (
    row.furnishing &&
    !['furnished', 'semi_furnished', 'unfurnished', 'fully_furnished'].includes(row.furnishing)
  ) {
    errors.push(
      `Invalid furnishing: ${row.furnishing}. Must be: furnished, semi_furnished, unfurnished, or fully_furnished`,
    )
  }

  // Listing type validation
  if (row.listing_type && !['rent', 'sale'].includes(row.listing_type)) {
    errors.push(`Invalid listing_type: ${row.listing_type}. Must be: rent or sale`)
  }

  // Rental price validations
  if (row.monthly_rent && isNaN(parseFloat(row.monthly_rent))) {
    errors.push(`Invalid monthly_rent: ${row.monthly_rent}`)
  }
  if (row.security_deposit && isNaN(parseFloat(row.security_deposit))) {
    errors.push(`Invalid security_deposit: ${row.security_deposit}`)
  }
  if (row.additional_monthly_charges && isNaN(parseFloat(row.additional_monthly_charges))) {
    errors.push(`Invalid additional_monthly_charges: ${row.additional_monthly_charges}`)
  }

  // Number validations
  if (row.total_area && isNaN(parseFloat(row.total_area))) {
    errors.push(`Invalid total_area: ${row.total_area}`)
  }
  if (row.living_area && isNaN(parseFloat(row.living_area))) {
    errors.push(`Invalid living_area: ${row.living_area}`)
  }
  if (row.land_area && isNaN(parseFloat(row.land_area))) {
    errors.push(`Invalid land_area: ${row.land_area}`)
  }
  if (row.bedrooms && isNaN(parseInt(row.bedrooms))) {
    errors.push(`Invalid bedrooms: ${row.bedrooms}`)
  }
  if (row.bathrooms && isNaN(parseInt(row.bathrooms))) {
    errors.push(`Invalid bathrooms: ${row.bathrooms}`)
  }
  if (row.purchase_price && isNaN(parseFloat(row.purchase_price))) {
    errors.push(`Invalid purchase_price: ${row.purchase_price}`)
  }

  // Yes/no validation for document flags
  const documentFields = [
    'has_title_deed',
    'has_survey_plan',
    'has_building_permit',
    'has_occupancy_certificate',
    'has_property_tax_receipt',
    'has_insurance_policy',
  ]
  documentFields.forEach((field) => {
    if (row[field] && !['yes', 'no', ''].includes(row[field].toLowerCase())) {
      errors.push(`${field} must be 'yes' or 'no', got: ${row[field]}`)
    }
  })

  if (errors.length > 0) {
    return { isValid: false, errors }
  }

  // Required documents for non-draft status
  const requiredDocs = ['has_title_deed', 'has_survey_plan', 'has_building_permit']
  const hasAllRequiredDocs = requiredDocs.every((doc) => row[doc]?.toLowerCase() === 'yes')
  const isDraft = !hasAllRequiredDocs || row.property_status === 'draft'

  // Convert to BulkPropertyImportRow
  const data: BulkPropertyImportRow = {
    property_type: row.property_type as BulkPropertyImportRow['property_type'],
    property_status: (row.property_status ||
      (isDraft ? 'draft' : 'available')) as BulkPropertyImportRow['property_status'],
    title: row.title || '',
    description: row.description || undefined,
    owner_id: row.owner_id || '',
    // Listing type and rental pricing
    listing_type: (row.listing_type as 'rent' | 'sale') || undefined,
    monthly_rent: row.monthly_rent ? parseFloat(row.monthly_rent) : undefined,
    rental_currency: row.rental_currency || undefined,
    security_deposit: row.security_deposit ? parseFloat(row.security_deposit) : undefined,
    additional_monthly_charges: row.additional_monthly_charges
      ? parseFloat(row.additional_monthly_charges)
      : undefined,
    charges_description: row.charges_description || undefined,
    // Address fields
    address_street: row.address_street || '',
    address_city: row.address_city || '',
    address_district: row.address_district || undefined,
    address_region: row.address_region || undefined,
    address_country: row.address_country || '',
    neighborhood: row.neighborhood || undefined,
    total_area: row.total_area ? parseFloat(row.total_area) : 0,
    living_area: row.living_area ? parseFloat(row.living_area) : undefined,
    land_area: row.land_area ? parseFloat(row.land_area) : undefined,
    bedrooms: row.bedrooms ? parseInt(row.bedrooms) : undefined,
    bathrooms: row.bathrooms ? parseInt(row.bathrooms) : undefined,
    floors: row.floors ? parseInt(row.floors) : undefined,
    parking_spaces: row.parking_spaces ? parseInt(row.parking_spaces) : undefined,
    year_built: row.year_built ? parseInt(row.year_built) : undefined,
    condition: (row.condition as BulkPropertyImportRow['condition']) || undefined,
    furnishing: (row.furnishing as BulkPropertyImportRow['furnishing']) || undefined,
    purchase_price: row.purchase_price ? parseFloat(row.purchase_price) : undefined,
    currency: row.currency || undefined,
    has_title_deed: (row.has_title_deed?.toLowerCase() as 'yes' | 'no') || undefined,
    has_survey_plan: (row.has_survey_plan?.toLowerCase() as 'yes' | 'no') || undefined,
    has_building_permit: (row.has_building_permit?.toLowerCase() as 'yes' | 'no') || undefined,
    has_occupancy_certificate:
      (row.has_occupancy_certificate?.toLowerCase() as 'yes' | 'no') || undefined,
    has_property_tax_receipt:
      (row.has_property_tax_receipt?.toLowerCase() as 'yes' | 'no') || undefined,
    has_insurance_policy: (row.has_insurance_policy?.toLowerCase() as 'yes' | 'no') || undefined,
    amenities: row.amenities || undefined,
    utilities: row.utilities || undefined,
    notes: row.notes || undefined,
    row_number: rowNumber,
    is_draft: isDraft,
  }

  return { isValid: true, errors: [], data }
}

export function processPropertyImportCSV(csvContent: string): {
  validRows: BulkPropertyImportRow[]
  invalidRows: Array<{
    row: number
    data: Record<string, string>
    errors: string[]
  }>
  parseErrors: ParsedCSV<Record<string, string>>['errors']
} {
  const { data, errors: parseErrors } = parseCSV(csvContent)
  const validRows: BulkPropertyImportRow[] = []
  const invalidRows: Array<{
    row: number
    data: Record<string, string>
    errors: string[]
  }> = []

  data.forEach((row, index) => {
    const rowNumber = index + 2 // +2 because: +1 for 1-based indexing, +1 for header row
    const validation = validatePropertyRow(row, rowNumber)

    if (validation.isValid && validation.data) {
      validRows.push(validation.data)
    } else {
      invalidRows.push({
        row: rowNumber,
        data: row,
        errors: validation.errors,
      })
    }
  })

  return { validRows, invalidRows, parseErrors }
}

export interface OwnerPropertyCombinedRow {
  owner: BulkOwnerImportRow
  property: BulkPropertyImportRow
}

export interface OwnerRenterCombinedRow {
  owner: BulkOwnerImportRow
  renter: BulkRenterImportRow
}

function deriveOwnerNames(mapped: Record<string, string>): {
  first_name: string
  last_name: string
} {
  const fullName = mapped.owner_name || mapped.name || ''
  if (fullName.trim()) {
    const parts = fullName.trim().split(' ')
    return { first_name: parts[0] || '', last_name: parts.slice(1).join(' ') || parts[0] || '' }
  }
  return { first_name: mapped.first_name || '', last_name: mapped.last_name || '' }
}

export function validateOwnerPropertyCombinedRow(
  row: Record<string, string>,
  rowNumber: number,
): {
  isValid: boolean
  errors: string[]
  data?: OwnerPropertyCombinedRow
} {
  const mapped = mapRowByGuess(row)
  const errors: string[] = []

  const email = mapped.email || ''
  if (!email.trim()) {
    errors.push('email is required')
  }

  const ownerType = mapped.owner_type || 'individual'
  const names = deriveOwnerNames(mapped)
  if (ownerType === 'individual') {
    if (!names.first_name.trim()) errors.push('first_name is required for individual owners')
    if (!names.last_name.trim()) errors.push('last_name is required for individual owners')
  } else {
    if (!mapped.company_name?.trim())
      errors.push('company_name is required for company/trust/partnership owners')
  }

  const propertyTitle = mapped.property_title || mapped.title || mapped.biens || ''
  const propertyIdentifier =
    mapped.property_identifier || mapped.code || mapped.identifiant_bien || ''
  if (!propertyTitle && !propertyIdentifier) {
    errors.push('property title or identifier is required')
  }

  if (errors.length > 0) {
    return { isValid: false, errors }
  }

  const owner: BulkOwnerImportRow = {
    owner_type: ownerType as BulkOwnerImportRow['owner_type'],
    first_name: names.first_name || '',
    last_name: names.last_name || '',
    company_name: mapped.company_name || undefined,
    manager_name: mapped.manager_name || undefined,
    email,
    phone: mapped.phone || '',
    status: (mapped.status as BulkOwnerImportRow['status']) || 'active',
    address_street: mapped.address_street || undefined,
    address_city: mapped.address_city || mapped.commune || undefined,
    address_region: mapped.address_region || undefined,
    address_postal_code: mapped.address_postal_code || undefined,
    address_country: mapped.address_country || 'CI',
    tax_id: mapped.tax_id || undefined,
    tax_type: mapped.tax_type || undefined,
    notes: mapped.notes || undefined,
    row_number: rowNumber,
    verification_status: 'pending',
  }

  const property: BulkPropertyImportRow = {
    property_type:
      (mapped.property_type as BulkPropertyImportRow['property_type']) || 'residential',
    property_status:
      (mapped.property_status as BulkPropertyImportRow['property_status']) || 'draft',
    title: propertyTitle || propertyIdentifier || `Property ${rowNumber}`,
    description: mapped.description || undefined,
    owner_id: mapped.owner_id || propertyIdentifier || mapped.owner_identifier || '',
    listing_type: (mapped.listing_type as 'rent' | 'sale') || undefined,
    monthly_rent: mapped.monthly_rent ? parseFloat(mapped.monthly_rent) : undefined,
    rental_currency: mapped.rental_currency || undefined,
    security_deposit: mapped.security_deposit ? parseFloat(mapped.security_deposit) : undefined,
    additional_monthly_charges: mapped.additional_monthly_charges
      ? parseFloat(mapped.additional_monthly_charges)
      : undefined,
    charges_description: mapped.charges_description || undefined,
    address_street: mapped.address_street || mapped.street || propertyIdentifier || 'N/A',
    address_city: mapped.address_city || mapped.commune || 'N/A',
    address_district: mapped.address_district || mapped.cité || mapped.neighborhood || undefined,
    address_region: mapped.address_region || undefined,
    address_country: mapped.address_country || 'CI',
    neighborhood: mapped.neighborhood || mapped.quartier || undefined,
    total_area: mapped.total_area ? parseFloat(mapped.total_area) : 0,
    living_area: mapped.living_area ? parseFloat(mapped.living_area) : undefined,
    land_area: mapped.land_area ? parseFloat(mapped.land_area) : undefined,
    bedrooms: mapped.bedrooms ? parseInt(mapped.bedrooms, 10) : undefined,
    bathrooms: mapped.bathrooms ? parseInt(mapped.bathrooms, 10) : undefined,
    floors: mapped.floors ? parseInt(mapped.floors, 10) : undefined,
    parking_spaces: mapped.parking_spaces ? parseInt(mapped.parking_spaces, 10) : undefined,
    year_built: mapped.year_built ? parseInt(mapped.year_built, 10) : undefined,
    condition: (mapped.condition as BulkPropertyImportRow['condition']) || undefined,
    furnishing: (mapped.furnishing as BulkPropertyImportRow['furnishing']) || undefined,
    has_title_deed: (mapped.has_title_deed as 'yes' | 'no') || undefined,
    has_survey_plan: (mapped.has_survey_plan as 'yes' | 'no') || undefined,
    has_building_permit: (mapped.has_building_permit as 'yes' | 'no') || undefined,
    has_occupancy_certificate: (mapped.has_occupancy_certificate as 'yes' | 'no') || undefined,
    has_property_tax_receipt: (mapped.has_property_tax_receipt as 'yes' | 'no') || undefined,
    has_insurance_policy: (mapped.has_insurance_policy as 'yes' | 'no') || undefined,
    amenities: mapped.amenities || undefined,
    utilities: mapped.utilities || undefined,
    notes: mapped.notes || undefined,
    row_number: rowNumber,
    is_draft: true,
  }

  return { isValid: true, errors: [], data: { owner, property } }
}

export function processOwnerPropertyCombinedCSV(csvContent: string): {
  validRows: OwnerPropertyCombinedRow[]
  invalidRows: Array<{
    row: number
    data: Record<string, string>
    errors: string[]
  }>
  parseErrors: ParsedCSV<Record<string, string>>['errors']
} {
  const { data, errors: parseErrors } = parseCSV(csvContent)
  const validRows: OwnerPropertyCombinedRow[] = []
  const invalidRows: Array<{
    row: number
    data: Record<string, string>
    errors: string[]
  }> = []

  data.forEach((row, index) => {
    const rowNumber = index + 2
    const validation = validateOwnerPropertyCombinedRow(row, rowNumber)

    if (validation.isValid && validation.data) {
      validRows.push(validation.data)
    } else {
      invalidRows.push({
        row: rowNumber,
        data: row,
        errors: validation.errors,
      })
    }
  })

  return { validRows, invalidRows, parseErrors }
}

export function validateOwnerRenterCombinedRow(
  row: Record<string, string>,
  rowNumber: number,
): {
  isValid: boolean
  errors: string[]
  data?: OwnerRenterCombinedRow
} {
  const mapped = mapRowByGuess(row)
  const errors: string[] = []

  const email = mapped.email || ''
  if (!email.trim()) {
    errors.push('email is required')
  }

  const names = deriveOwnerNames(mapped)
  if (!names.first_name.trim() && !names.last_name.trim() && !mapped.company_name?.trim()) {
    errors.push('owner name is required')
  }

  const renterEmail = mapped.renter_email || mapped.email || ''
  if (!renterEmail.trim()) {
    errors.push('renter email is required')
  }

  if (errors.length > 0) {
    return { isValid: false, errors }
  }

  const owner: BulkOwnerImportRow = {
    owner_type: (mapped.owner_type as BulkOwnerImportRow['owner_type']) || 'individual',
    first_name: names.first_name || '',
    last_name: names.last_name || '',
    company_name: mapped.company_name || undefined,
    manager_name: mapped.manager_name || undefined,
    email: mapped.owner_email || mapped.email || '',
    phone: mapped.owner_phone || mapped.phone || '',
    status: (mapped.status as BulkOwnerImportRow['status']) || 'active',
    address_city: mapped.address_city || mapped.commune || undefined,
    address_country: mapped.address_country || 'CI',
    row_number: rowNumber,
    verification_status: 'pending',
  }

  const renter: BulkRenterImportRow = {
    renter_type: (mapped.renter_type as BulkRenterImportRow['renter_type']) || 'individual',
    status: (mapped.renter_status as BulkRenterImportRow['status']) || 'prospect',
    first_name: mapped.renter_first_name || names.first_name || '',
    last_name: mapped.renter_last_name || names.last_name || '',
    email: renterEmail,
    phone: mapped.renter_phone || mapped.phone || '',
    address_city: mapped.renter_address_city || mapped.address_city || undefined,
    address_country: mapped.renter_address_country || mapped.address_country || 'CI',
    notes: mapped.notes || undefined,
    property_id:
      mapped.property_id || mapped.property_identifier || mapped.identifiant_bien || undefined,
    property_address: mapped.property_address || undefined,
    row_number: rowNumber,
    is_prospect: true,
  }

  return { isValid: true, errors: [], data: { owner, renter } }
}

export function processOwnerRenterCombinedCSV(csvContent: string): {
  validRows: OwnerRenterCombinedRow[]
  invalidRows: Array<{
    row: number
    data: Record<string, string>
    errors: string[]
  }>
  parseErrors: ParsedCSV<Record<string, string>>['errors']
} {
  const { data, errors: parseErrors } = parseCSV(csvContent)
  const validRows: OwnerRenterCombinedRow[] = []
  const invalidRows: Array<{
    row: number
    data: Record<string, string>
    errors: string[]
  }> = []

  data.forEach((row, index) => {
    const rowNumber = index + 2
    const validation = validateOwnerRenterCombinedRow(row, rowNumber)

    if (validation.isValid && validation.data) {
      validRows.push(validation.data)
    } else {
      invalidRows.push({
        row: rowNumber,
        data: row,
        errors: validation.errors,
      })
    }
  })

  return { validRows, invalidRows, parseErrors }
}
