/**
 * Owner API shapes, snake_case as the backend sends them.
 *
 * From the Go DTO (internal/modules/owner/application/services/owner_dto.go,
 * OwnerResponse); only the fields the app uses. The list endpoint returns
 * identity numbers masked, and this app never reads them from the list.
 */

/** Allowed by the backend's Owner.Validate (owner/domain/owner.go). */
export const OWNER_TYPES = [
  'individual',
  'company',
  'trust',
  'partnership',
  'joint_tenancy',
] as const
export type OwnerType = (typeof OWNER_TYPES)[number]

/** Values accepted by POST /owners; the list hides `deleted`. */
export const OWNER_STATUSES = ['active', 'inactive', 'pending'] as const
export type OwnerStatus = (typeof OWNER_STATUSES)[number]

export interface ApiOwner {
  id: string
  created_at: string
  updated_at?: string
  first_name: string
  last_name: string
  company_name?: string
  manager_name?: string
  email: string
  phone: string
  secondary_phone?: string
  owner_type: OwnerType | string
  /** Human-readable id, e.g. P-EHND6. */
  owner_code?: string | null
  status: OwnerStatus | string
  verification_status: string
  id_verification_status: string
  properties_count: number
  address?: OwnerAddress | null
}

/** The backend stores street, city, postal code and country (it ignores region). */
export interface OwnerAddress {
  street: string
  city: string
  postal_code: string
  country: string
}

/** GET /owners filters the list screen uses (the handler also takes verification filters). */
export interface OwnerListFilters {
  page: number
  status?: OwnerStatus
  search?: string
}

/**
 * POST /owners body (CreateOwnerRequest in owner_dto.go). The handler binds
 * with gin, which ignores the DTO's `validate` tags: the backend does not check
 * the email format, and a missing status would replace the default "active"
 * with an empty one. The form validates and always sends a status.
 */
export interface CreateOwnerPayload {
  owner_type: OwnerType
  status: OwnerStatus
  email: string
  first_name?: string
  last_name?: string
  /** Company, trust, partnership or joint tenancy name. */
  company_name?: string
  /** Contact person; required for a joint tenancy (its representative). */
  manager_name?: string
  phone?: string
  secondary_phone?: string
  address?: OwnerAddress
  /** Encrypted at rest by the backend. */
  national_id?: string
  passport_number?: string
  tax_id?: string
  /** Email the owner an invitation to the owner portal. */
  send_invitation: boolean
}

/**
 * PUT /owners/{id} body (UpdateOwnerRequest in owner_dto.go): every field is
 * optional and only the ones sent change. It cannot change the owner type or
 * the identity documents. Status: only active and inactive are applied.
 */
export interface UpdateOwnerPayload {
  email: string
  first_name?: string
  last_name?: string
  company_name?: string
  manager_name?: string
  /** An empty string clears the number. */
  phone: string
  secondary_phone: string
  address?: OwnerAddress
  status?: 'active' | 'inactive'
}

/* ------------------------------------------------------------------ */
/* Owner details page                                                  */
/* ------------------------------------------------------------------ */

/** Tax block of the owner response (TaxInfoResponse in owner_dto.go). */
export interface OwnerTaxInfo {
  tax_id: string
  tax_type: string
  tax_rate?: number
}

/**
 * GET /owners/{id} and GET /owners/{id}/full (OwnerResponse in owner_dto.go).
 * On /owners/{id} the three identity numbers come back MASKED; on /full they
 * are in clear text (needs elevated permission, and the access is audited).
 * `region` is part of the response address even though create/update ignore it.
 */
export interface ApiOwnerDetail extends Omit<ApiOwner, 'address'> {
  version: number
  /** none | pending | accepted | expired */
  invitation_status: string
  has_linked_user: boolean
  address?: (OwnerAddress & { region?: string }) | null
  tax_info?: OwnerTaxInfo | null
  passport_number?: string
  national_id?: string
  tax_id?: string
  has_identity_docs: boolean
}

/**
 * The lifecycle actions of PATCH /owners/{id} (needs owners:approve).
 * Anything else is a 400 from the backend.
 */
export const OWNER_ACTIONS = ['verify', 'reject', 'verify_identity', 'reject_identity'] as const
export type OwnerAction = (typeof OWNER_ACTIONS)[number]

/** GET /owners/{id}/analytics (OwnerAnalytics in owner/domain/portal_repository.go). */
export interface OwnerMonthlyPoint {
  /** "2025-01" */
  month: string
  value: number
}
export interface OwnerAnalytics {
  revenue_trend: OwnerMonthlyPoint[] | null
  occupancy_trend: OwnerMonthlyPoint[] | null
  total_properties: number
  total_units: number
  occupied_units: number
  available_units: number
  /** Percent, 0-100 (to confirm against real data). */
  occupancy_rate: number
  /** The backend sends it as a float; format it with src/lib/format.ts. */
  monthly_revenue: number
  collection_rate: number
  active_properties: number
  total_value: number
  for_rent_count: number
  for_sale_count: number
  /** ISO 4217, e.g. XOF. */
  currency: string
}

/* Properties tab ---------------------------------------------------- */

/** Only the fields the owner's Properties tab reads (the Go Property aggregate has many more). */
export interface ApiOwnerProperty {
  id: string
  title: string
  property_type: string
  property_status: string
  property_code?: string | null
  city: string
  region: string
  country: string
  owner_id: string
}

/** GET /owners/{id}/properties/stats: a free-form map in the backend (GetPropertyOwnerStats). */
export interface OwnerPropertyStats {
  owner_id: string
  total_properties: number
  active_properties: number
  occupied_properties: number
  total_units: number
  rented_units: number
  available_units: number
  occupancy_rate: number
  for_sale_count: number
  for_rent_count: number
  total_value: number
  monthly_revenue: number
  currency: string
}

/* Bank accounts tab ------------------------------------------------- */

/**
 * GET /owners/{id}/bank-accounts: numbers masked, only the last digits
 * (OwnerFinancialAccountResponse in sensitive_data_dto.go).
 */
export interface OwnerBankAccountMasked {
  id: string
  owner_id: string
  account_name: string
  account_type: string
  bank_name?: string
  account_number_last4?: string
  iban_last4?: string
  swift_code_partial?: string
  routing_number_last4?: string
  is_primary: boolean
  is_active: boolean
  currency: string
  notes?: string
  is_encrypted: boolean
  created_at: string
  updated_at: string
}

/** GET /owners/{id}/bank-accounts/full: clear-text numbers (FullBankAccountResponse). */
export interface OwnerBankAccountFull {
  id: string
  owner_id: string
  bank_name: string
  bank_code?: string
  account_number: string
  account_holder_name: string
  account_type: string
  iban?: string
  swift_code?: string
  routing_number?: string
  is_active: boolean
  is_primary: boolean
  is_verified: boolean
  currency: string
  notes?: string
  created_at: string
  updated_at: string
}

/** POST /owners/{id}/bank-accounts body (CreateBankAccountRequest). */
export interface CreateOwnerBankAccountPayload {
  account_holder_name: string
  bank_name: string
  account_number: string
  bank_code?: string
  iban?: string
  swift?: string
  account_type?: string
  currency?: string
  is_primary: boolean
  notes?: string
}

/**
 * PATCH /owners/{id}/bank-accounts/{account_id} body (UpdateBankAccountRequest).
 * Only the keys sent change. NOTE the swift key: the Go DTO reads `swift`,
 * while the published spec says `swift_code`; the code wins (§7 of the guide).
 */
export type UpdateOwnerBankAccountPayload = Partial<
  Omit<CreateOwnerBankAccountPayload, 'is_primary'> & { is_primary: boolean }
>

/** What create and update return (BankAccountResponse). */
export interface OwnerBankAccount {
  id: string
  owner_id: string
  bank_name: string
  bank_code?: string
  account_number: string
  account_holder_name: string
  account_type: string
  iban?: string
  swift?: string
  is_active: boolean
  is_primary: boolean
  is_verified: boolean
  currency: string
  notes?: string
  created_at: string
  updated_at: string
}

/* Documents tab ----------------------------------------------------- */

/** The `document_type` values of the spec (Owner Documents). */
export const OWNER_DOCUMENT_TYPES = [
  'identity_card',
  'passport',
  'title_deed',
  'land_certificate',
  'tax_document',
  'contract',
  'invoice',
  'receipt',
  'bank_statement',
  'proof_of_address',
  'other',
] as const
export type OwnerDocumentType = (typeof OWNER_DOCUMENT_TYPES)[number]

/** One row of GET /owners/{id}/documents. */
export interface OwnerDocument {
  id: string
  document_type: string
  title: string
  file_name: string
  file_size: number
  mime_type: string
  /** Where the row comes from (the list also merges lease and payment documents). */
  source: string
  created_at: string
}

/** The 201 body of POST /owners/{id}/documents. */
export interface UploadedOwnerDocument {
  id: string
  file_name: string
  document_type: string
  title: string
  file_size: number
  mime_type: string
  storage_url: string
  owner_id: string
}

export interface OwnerDocumentFilters {
  page: number
  documentType?: OwnerDocumentType
}

/* Statements (shared /statements endpoint) -------------------------- */

/** Normalised status; the source-specific one is `raw_status` (internal/shared/statements). */
export const OWNER_STATEMENT_STATUSES = ['draft', 'issued', 'sent', 'superseded', 'void'] as const
export type OwnerStatementStatus = (typeof OWNER_STATEMENT_STATUSES)[number]

/** One row of GET /statements (the Go Statement read model). */
export interface OwnerStatement {
  id: string
  statement_number: string
  party_type: 'owner' | 'renter'
  party_id: string
  party_name: string
  party_code?: string
  /** ISO date-time, absent when unknown. */
  period_start?: string | null
  period_end?: string | null
  /** One of OWNER_STATEMENT_STATUSES (kept a string: show unknown values as they are). */
  status: string
  raw_status?: string
  /** Minor units (cents). */
  amount_due: number
  currency: string
  document_id?: string
  has_pdf: boolean
}

/** The `data` of GET /statements. */
export interface OwnerStatementsPage {
  statements: OwnerStatement[] | null
  total_count: number
}
