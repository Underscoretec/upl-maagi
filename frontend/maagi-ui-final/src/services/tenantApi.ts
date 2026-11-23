import { apiClient } from './apiClient'

/** Address shape used by backend PUT /tenants/current/basics (map keys) */
export interface AgencyAddress {
  street?: string
  city?: string
  district?: string
  postal_code?: string
  country?: string
}

/** Payload for PUT /api/v1/tenants/current/basics (UpdateAgencyBasics) */
export interface AgencyBasicsPayload {
  agency_name: string
  legal_name?: string
  business_license?: string
  tax_id?: string
  address?: AgencyAddress
  phone?: string
  email?: string
  website?: string
  agency_type?: string
}

/** Company info as returned by GET /tenants/current (TenantDTO.company_info) */
export interface TenantCompanyInfo {
  legal_name?: string
  business_license?: string
  tax_id?: string
  registration_num?: string
  address?: {
    street?: string
    city?: string
    district?: string
    postal_code?: string
    country?: string
  }
  phone?: string
  email?: string
  website?: string
  description?: string
}

/** Current tenant (agency) as returned by GET /api/v1/tenants/current */
export interface CurrentTenant {
  id: string
  name: string
  slug: string
  domain: string
  agency_type: string
  status: string
  company_info?: TenantCompanyInfo
  /**
   * Agency-wide settings. Backend writes an IANA timezone string here
   * (TenantSettings.Timezone). Use `getTenantTimezone()` instead of reading
   * this field directly — it handles the settings/localization fallback.
   */
  settings?: Record<string, unknown> & { timezone?: string }
  /**
   * Localization preferences (primary_language, timezone, currency, etc.).
   * Backend default: `Africa/Dakar`. Prefer this over `settings.timezone`
   * for display/scheduling — it is the agency-operator-facing value.
   */
  localization?: {
    primary_language?: string
    timezone?: string
    [key: string]: unknown
  }
  created_at?: string
  updated_at?: string
}

/**
 * Resolve the effective IANA timezone for the agency.
 * Order: localization.timezone → settings.timezone → undefined.
 * Callers should fall back to `Intl.DateTimeFormat().resolvedOptions().timeZone`
 * or a safe hardcoded default when this returns undefined.
 */
export function getTenantTimezone(tenant: CurrentTenant | null | undefined): string | undefined {
  if (!tenant) return undefined
  const tz = tenant.localization?.timezone || (tenant.settings?.timezone as string | undefined)
  return typeof tz === 'string' && tz.trim().length > 0 ? tz : undefined
}

interface ApiResponse<T> {
  success?: boolean
  data?: T
  message?: string
}

/**
 * Get the authenticated user's current tenant (agency) info.
 * GET /api/v1/tenants/current
 */
export async function getCurrentTenant(): Promise<CurrentTenant> {
  const response = await apiClient.get<ApiResponse<CurrentTenant>>('/tenants/current')
  const data = response.data?.data ?? response.data
  if (!data || typeof data !== 'object') {
    throw new Error(response.data?.message ?? 'Failed to load agency')
  }
  return data as CurrentTenant
}

/**
 * Update agency basics (name, legal info, contact, address, type).
 * PUT /api/v1/tenants/current/basics
 */
export async function updateAgencyBasics(payload: AgencyBasicsPayload): Promise<void> {
  const response = await apiClient.put<ApiResponse<unknown>>('/tenants/current/basics', payload)
  if (response.data?.success === false && response.data?.message) {
    throw new Error(response.data.message)
  }
}

/** Organization (tenant) list item – system admin only. GET /api/v1/tenants */
export interface OrganizationListItem {
  id: string
  name: string
  slug?: string
  domain?: string
  agency_type?: string
  status?: string
  subscription?: {
    plan_id?: string
    plan_name?: string
    status?: string
    start_date?: string
    auto_renew?: boolean
    max_users?: number
    max_properties?: number
  }
  settings?: Record<string, unknown>
  created_at?: string
  updated_at?: string
}

export interface OrganizationListResponse {
  organizations: OrganizationListItem[]
  total: number
  page: number
  limit: number
}

/** Full tenant DTO as returned by GET /api/v1/tenants/:id */
export interface OrganizationDetail extends OrganizationListItem {
  onboarding_state?: { stage?: string; completed_steps?: string[]; pending_steps?: string[]; started_at?: string }
  company_info?: TenantCompanyInfo & { address?: { street?: string; city?: string; country?: string }; business_hours?: Record<string, unknown> }
  billing_info?: Record<string, unknown>
  payment_methods?: unknown[]
  localization?: Record<string, unknown>
  integrations?: unknown[]
}

/** Payload for PUT /api/v1/tenants/:id (system admin) */
export interface UpdateOrganizationPayload {
  name?: string
  company_info?: TenantCompanyInfo
  billing_info?: Record<string, unknown>
  settings?: Record<string, unknown>
}

/** Payload for POST /api/v1/tenants/express (system admin or authenticated) */
export interface CreateOrganizationExpressPayload {
  organization_name: string
  admin_email: string
  admin_first_name?: string
  admin_last_name?: string
  plan_type: 'starter' | 'pro' | 'enterprise'
  template?: 'real-estate' | 'property-owner' | 'management' | 'custom'
  domain?: string
  agency_type?: 'independent_agency' | 'franchise' | 'network' | 'brokerage'
  timezone?: string
  currency?: string
  language?: 'fr' | 'en'
}

/**
 * List all organizations (tenants). System / platform admin only.
 * GET /api/v1/tenants?page=1&limit=20
 */
export async function listOrganizations(params: {
  page?: number
  limit?: number
}): Promise<OrganizationListResponse> {
  const { page = 1, limit = 20 } = params
  const response = await apiClient.get<ApiResponse<{ tenants: OrganizationListItem[]; total: number; page: number; limit: number }>>(
    '/tenants',
    { params: { page, limit } },
  )
  const raw = response.data?.data ?? response.data
  if (!raw || typeof raw !== 'object') {
    throw new Error((response.data as { message?: string })?.message ?? 'Failed to load organizations')
  }
  const data = raw as { tenants: OrganizationListItem[]; total: number; page: number; limit: number }
  return {
    organizations: data.tenants ?? [],
    total: data.total ?? 0,
    page: data.page ?? page,
    limit: data.limit ?? limit,
  }
}

/**
 * Get a single organization (tenant) by ID. System admin only.
 * GET /api/v1/tenants/:id
 */
export async function getOrganization(id: string): Promise<OrganizationDetail> {
  const response = await apiClient.get<ApiResponse<OrganizationDetail>>(`/tenants/${id}`)
  const data = response.data?.data ?? response.data
  if (!data || typeof data !== 'object') {
    throw new Error((response.data as { message?: string })?.message ?? 'Failed to load organization')
  }
  return data as OrganizationDetail
}

/**
 * Create a new organization (express flow). System admin or authenticated.
 * POST /api/v1/tenants/express
 */
export async function createOrganizationExpress(payload: CreateOrganizationExpressPayload): Promise<{ tenant_id: string; organization_name: string; domain?: string; status?: string; created_at?: string }> {
  const response = await apiClient.post<ApiResponse<{ tenant_id: string; organization_name: string; domain?: string; status?: string; created_at?: string }>>('/tenants/express', payload)
  const data = response.data?.data ?? response.data
  if (!data || typeof data !== 'object') {
    throw new Error((response.data as { message?: string })?.message ?? 'Failed to create organization')
  }
  return data as { tenant_id: string; organization_name: string; domain?: string; status?: string; created_at?: string }
}

/**
 * Update an organization. System admin only.
 * PUT /api/v1/tenants/:id
 */
export async function updateOrganization(id: string, payload: UpdateOrganizationPayload): Promise<OrganizationDetail> {
  const response = await apiClient.put<ApiResponse<OrganizationDetail>>(`/tenants/${id}`, payload)
  const data = response.data?.data ?? response.data
  if (!data || typeof data !== 'object') {
    throw new Error((response.data as { message?: string })?.message ?? 'Failed to update organization')
  }
  return data as OrganizationDetail
}

/**
 * Delete an organization. System admin only. Requires reason.
 * DELETE /api/v1/tenants/:id with body { reason: string }
 */
export async function deleteOrganization(id: string, reason: string): Promise<void> {
  const response = await apiClient.delete(`/tenants/${id}`, { data: { reason } })
  if (response.data && typeof response.data === 'object' && (response.data as { success?: boolean }).success === false) {
    const msg = (response.data as { message?: string }).message
    throw new Error(msg ?? 'Failed to delete organization')
  }
}
