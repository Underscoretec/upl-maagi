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
  first_name: string
  last_name: string
  company_name?: string
  manager_name?: string
  email: string
  phone: string
  owner_type: OwnerType | string
  /** Human-readable id, e.g. P-EHND6. */
  owner_code?: string | null
  status: OwnerStatus | string
  verification_status: string
  id_verification_status: string
  properties_count: number
}

/** GET /owners filters the list screen uses (the handler also takes verification filters). */
export interface OwnerListFilters {
  page: number
  status?: OwnerStatus
  search?: string
}
