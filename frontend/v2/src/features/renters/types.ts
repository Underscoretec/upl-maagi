import type { Money } from '@/lib/format'

/**
 * The renter categories offered when the server's UI schema `renter_category`
 * lists none: only those the backend can store (rental/domain/renter.go has
 * individual, company, association and government; it refuses or downgrades
 * any other value). Non-profit and public body are sent as association and
 * government, see apiRenterType.
 */
export const RENTER_TYPES = ['individual', 'company', 'nonprofit', 'public_body'] as const
export type RenterType = string

const LEGACY_TYPES: Record<string, string> = {
  association: 'nonprofit',
  government: 'public_body',
  corporate: 'company',
}
/** The value the API stores for a category: the reverse of LEGACY_TYPES for the ones it renamed. */
export const apiRenterType = (type: string) =>
  ({ nonprofit: 'association', public_body: 'government' })[type] ?? type
/** The category a stored type stands for today. */
export const partyType = (type?: string | null) => {
  const value = type?.trim() || 'individual'
  return LEGACY_TYPES[value] ?? value
}
/** A person (first and last name) rather than an organisation. */
export const isPersonType = (type?: string | null) =>
  ['individual', 'individual_enterprise'].includes(partyType(type))
/** A type that may go into a query or a body. */
export const isTypeCode = (value: unknown): value is string =>
  typeof value === 'string' && /^[a-z_]{1,40}$/.test(value)
export const RENTER_STATUSES = [
  'upcoming',
  'active',
  'former',
  'inactive',
  'suspended',
  'blacklisted',
] as const
export type RenterStatus = (typeof RENTER_STATUSES)[number]
export const VERIFICATION_STATUSES = [
  'pending',
  'in_progress',
  'verified',
  'rejected',
  'incomplete',
  'expired',
] as const
export type VerificationStatus = (typeof VERIFICATION_STATUSES)[number]
export const INVITATION_STATUSES = ['none', 'pending', 'accepted', 'expired', 'cancelled'] as const
/** The old app's choices for an emergency contact; the API takes free text. */
export const RELATIONSHIPS = [
  'spouse',
  'parent',
  'sibling',
  'child',
  'friend',
  'colleague',
  'other',
] as const
export const SALUTATIONS = ['mr', 'mrs', 'miss', 'dr', 'me', 'pr'] as const
/** PUT /renters/{id}/identity, `government_id_type`. */
export const ID_TYPES = ['national_id', 'passport', 'drivers_license', 'residence_permit'] as const
export const EMPLOYMENT_TYPES = ['full_time', 'part_time', 'contract', 'self_employed'] as const

/**
 * A renter as GET /renters/:id sends it, without `government_id`: the server
 * sends that ID number in clear, and api.ts drops it before it is cached.
 */
export interface ApiRenter {
  id: string
  renter_code?: string | null
  renter_type: RenterType | string
  status: RenterStatus | string
  verification_status: VerificationStatus | string
  id_verification_status?: string
  invitation_status?: string
  user_id?: string | null
  salutation?: string | null
  legal_form?: string | null
  tax_number?: string | null
  postal_address?: { line?: string; fields?: Record<string, string> } | null
  id_type?: string | null
  /** Made at the boundary from the number the server sends in clear. */
  id_number_masked?: string
  first_name?: string | null
  last_name?: string | null
  full_name?: string
  company_name?: string | null
  registration_number?: string | null
  contact_person_name?: string | null
  email: string
  phone: string
  secondary_phone?: string
  date_of_birth?: string | null
  emergency_contact?: { name?: string; relationship?: string; phone?: string; email?: string }
  employment_info?: {
    employer_name?: string
    job_title?: string
    employment_type?: string
    start_date?: string
    employer_contact?: string
    employer_address?: string
    years_employed?: number
    is_current_job?: boolean
  }
  monthly_income?: Money | null
  credit_score?: number | null
  bank_info?: { bank_name?: string; account_type?: string; account_exists?: boolean }
  created_at?: string
  updated_at?: string
}

export interface ApiRenterActiveLease {
  lease_id: string
  property_name: string
  unit_label: string
  start_date: string
  end_date: string
  monthly_rent: Money
  payment_frequency: string
  amount_due_next_cycle: Money
}

export interface ApiRenterListItem extends ApiRenter {
  active_lease: ApiRenterActiveLease | null
  outstanding_balance: Money
}

export interface ApiRenterSummary {
  total_renters: number
  active_renters: number
  former_renters: number
  with_outstanding: number
  total_outstanding: Money
  total_monthly_rent_active: Money
}

export const RENTER_PAGE_SIZES = [10, 25, 50, 100] as const
export type RenterPageSize = (typeof RENTER_PAGE_SIZES)[number]

export interface RenterListFilters {
  page: number
  pageSize: RenterPageSize
  search?: string
  status?: RenterStatus
  type?: RenterType
}

/** `data.identity` of GET /renters/:id/identity (masked) and /identity/full (clear). */
export interface ApiRenterIdentity {
  government_id_type?: string
  government_id?: string
  passport_number?: string
  date_of_birth?: string
  nationality?: string
  place_of_birth?: string
  identity_verified?: boolean
}

/** GET /renters/:id/account-statement; amounts are minor units of `currency`. */
export interface ApiRenterStatement {
  renter: { name: string; display_name: string; code: string; email: string; phone: string }
  lease: {
    property_location: string
    property_type: string
    contract_code: string
    monthly_rent: number
    charges: number
    start_date: string
  }
  opening_balance: number
  transactions: Array<{
    date: string
    doc_type: string
    reference: string
    label: string
    debit: number
    credit: number
    balance: number
  }> | null
  total_charged: number
  total_paid: number
  closing_balance: number
  credit_available: number
  currency: string
  period_start_iso: string
  period_end_iso: string
  multi_lease_note?: string
}

export interface StatementFilters {
  leaseId?: string
  /** YYYY-MM-DD */
  from?: string
  to?: string
}
