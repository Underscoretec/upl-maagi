export interface RenterAddress {
  street: string
  city: string
  district?: string
  region?: string
  country: string
  postal_code?: string
}

export interface Renter {
  id: string
  created_at: string
  updated_at: string
  renter_code?: string
  created_by: string
  updated_by: string
  tenant_id: string
  user_id?: string // Link to user account
  version: number
  first_name: string
  last_name: string
  /** From API when present */
  full_name?: string
  email: string
  phone: string
  renter_type: 'individual' | 'corporate'
  status: 'active' | 'inactive' | 'pending' | 'suspended' | 'blacklisted' | 'former'
  /** Profile-level verification (POST .../verify). Backend also uses "incomplete". */
  verification_status: 'pending' | 'verified' | 'rejected' | 'expired' | 'incomplete'
  /** Portal invitation: none, pending, accepted, expired, cancelled (from API when present). */
  invitation_status?: string
  /** True when renter has a linked user account; derive from user_id if not sent. */
  has_linked_user?: boolean
  /** Identity document verification (from backend list/detail). Backend also uses "incomplete". */
  id_verification_status?: 'pending' | 'verified' | 'rejected' | 'expired' | 'incomplete' | string
  company_name?: string
  tax_id?: string
  address?: RenterAddress
  date_of_birth?: string
  nationality?: string
  id_type?: string
  id_number?: string
  id_expiry?: string
  id_image_url?: string
  profile_image_url?: string

  // Employment/Income info
  employment_status?: 'employed' | 'self_employed' | 'unemployed' | 'student' | 'retired'
  employer_name?: string
  employer_phone?: string
  monthly_income?: number
  income_currency?: string

  // Emergency contact
  emergency_contact?: {
    name: string
    relationship: string
    phone: string
    email?: string
  }

  // References
  references?: Array<{
    name: string
    relationship: string
    phone: string
    email?: string
  }>

  // Rental preferences
  preferences?: {
    property_types?: string[]
    max_budget?: number
    budget_currency?: string
    preferred_locations?: string[]
    move_in_date?: string
    lease_duration?: number // in months
    number_of_occupants?: number
    has_pets?: boolean
    pet_details?: string
  }

  // Current lease info (if applicable)
  current_lease?: {
    id?: string
    property_id?: string
    lease_start_date?: string
    lease_end_date?: string
    monthly_rent?: number
    rent_currency?: string
    lease_status?: 'active' | 'ending' | 'ended'
  }

  // Credit/background check
  credit_score?: number
  background_check_status?: 'pending' | 'passed' | 'failed' | 'not_required'
  background_check_date?: string

  // Documents
  documents?: Array<{
    id: string
    type: string
    name: string
    url: string
    uploaded_at: string
  }>

  // Rental history (from POST /rental/renters/:id/rental-history)
  rental_history?: RentalHistoryEntry[]

  metadata?: Record<string, unknown>
}

export interface RentalHistoryEntry {
  property_address: string
  landlord_name: string
  landlord_contact: string
  start_date: string
  end_date: string
  monthly_rent: number
  currency: string
  reason_for_leaving: string
  can_contact?: boolean
}

export interface RenterListResponse {
  success: boolean
  message: string
  data: {
    renters: Renter[]
    total: number
    page: number
    page_size: number
  }
}

export interface CreateRenterInput {
  first_name: string
  last_name: string
  email: string
  phone: string
  renter_type: 'individual' | 'corporate'
  /** UI-only: selected draft lease to attach renter to after create (via AddLeaseParty). Not sent to API. */
  lease_id?: string
  company_name?: string
  tax_id?: string
  address?: RenterAddress
  date_of_birth?: string
  nationality?: string
  id_type?: string
  id_number?: string
  id_expiry?: string
  employment_status?: string
  employer_name?: string
  employer_phone?: string
  monthly_income?: number
  income_currency?: string
  emergency_contact?: {
    name: string
    relationship: string
    phone: string
    email?: string
  }
  preferences?: {
    property_types?: string[]
    max_budget?: number
    budget_currency?: string
    preferred_locations?: string[]
    move_in_date?: string
    lease_duration?: number
    number_of_occupants?: number
    has_pets?: boolean
    pet_details?: string
  }
}

export interface UpdateRenterInput extends Partial<CreateRenterInput> {
  status?: 'active' | 'inactive' | 'pending' | 'suspended' | 'blacklisted' | 'former'
  verification_status?: 'pending' | 'verified' | 'rejected' | 'expired' | 'incomplete'
}

export interface RenterFilters {
  status?: string
  renter_type?: string
  verification_status?: string
  search?: string
  page?: number
  page_size?: number
}

export interface BulkRenterImportRow {
  renter_type: 'individual' | 'corporate'
  status: 'active' | 'inactive' | 'pending' | 'suspended' | 'prospect' | 'former'
  first_name: string
  last_name: string
  email: string
  phone: string
  date_of_birth?: string
  nationality?: string
  company_name?: string
  tax_id?: string
  address_street?: string
  address_city?: string
  address_district?: string
  address_region?: string
  address_country?: string
  address_postal_code?: string
  employment_status?: 'employed' | 'self_employed' | 'unemployed' | 'student' | 'retired'
  employer_name?: string
  employer_phone?: string
  monthly_income?: number
  currency?: string
  emergency_contact_name?: string
  emergency_contact_relationship?: string
  emergency_contact_phone?: string
  emergency_contact_email?: string
  property_id?: string
  property_address?: string
  move_in_date?: string
  lease_duration_months?: number
  max_budget?: number
  preferred_locations?: string
  number_of_occupants?: number
  has_pets?: 'yes' | 'no'
  pet_details?: string
  notes?: string
  // Computed fields
  row_number?: number
  validation_errors?: string[]
  is_prospect?: boolean
}

export interface BulkRenterImportResult {
  total: number
  successful: number
  failed: number
  errors: Array<{
    row: number
    email: string
    error: string
  }>
  created_renters: Renter[]
}
