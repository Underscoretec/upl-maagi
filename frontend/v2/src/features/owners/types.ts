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
