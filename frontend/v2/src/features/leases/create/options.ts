/** Choices of the New Lease form that the API takes as plain strings. */
/** shared/domain/salutation.go. */
export const TITLES = ['mr', 'mrs', 'miss', 'dr', 'me', 'pr'] as const
export const ID_KINDS = [
  'national_id',
  'passport',
  'drivers_license',
  'residence_permit',
  'other',
] as const
/** lease_party.go: every role but the primary renter. */
export const PARTY_ROLES = [
  'co_renter',
  'occupant',
  'guarantor',
  'cosigner',
  'authorized_agent',
] as const
export const NOTICE_DAYS = ['7', '14', '30', '60', '90'] as const
export const UTILITIES = [
  'water',
  'electricity',
  'gas',
  'internet',
  'trash',
  'sewage',
  'heating',
  'cooling',
] as const

/**
 * The roles of the old app's "Add party" form. No endpoint lists them, so they
 * are kept here; the server answers 400 for one it does not know.
 */
export const ADD_PARTY_ROLES = [
  'primary_renter',
  'co_renter',
  'occupant',
  'guarantor',
  'cosigner',
  'authorized_agent',
  'legal_representative',
  'authorized_signatory',
  'third_party_payer',
  'billing_contact',
] as const
