/**
 * Auth API shapes, snake_case as the backend sends them.
 *
 * Taken from the Go handlers (internal/modules/auth/…), not the OpenAPI spec,
 * which is out of date for login (it documents token/expires_at).
 */

export interface ApiPermission {
  slug: string
  resource?: string
  action?: string
}

export interface ApiRole {
  id?: string
  name: string
  slug: string
  category?: 'system' | 'agency' | 'external' | 'service' | string
  ui_profile?: string
  permissions?: ApiPermission[] | null
}

/**
 * The user in auth responses. Login sends an enriched object (with ui_profile
 * and tenant_name); refresh sends the plain domain user (profile only inside
 * primary_role). Optional fields cover both.
 */
export interface ApiAuthUser {
  id?: string
  email: string
  first_name: string
  last_name: string
  phone?: string
  status?: string
  tenant_id?: string
  tenant_name?: string
  roles?: ApiRole[] | null
  primary_role?: ApiRole | null
  ui_profile?: string
  preferred_language?: string
}

/** POST /auth/login and POST /auth/refresh → data */
export interface ApiAuthResponse {
  user: ApiAuthUser
  access_token: string
  refresh_token: string
  /** Access token lifetime, in seconds. */
  expires_in: number
}

/** One agency a person belongs to (409 tenant_selection_required, discover). */
export interface ApiTenantOption {
  tenant_id: string
  tenant_name: string
  user_role?: string
  user_role_slug?: string
}

export type AuthMethodId = 'password' | 'sms_otp' | 'magic_link' | 'passkey'

/** POST /auth/discover → data */
export interface ApiDiscoverResponse {
  identifier_type: 'email' | 'phone'
  display_name: string
  available_methods: { method: AuthMethodId | string; enabled: boolean; display_name: string }[]
  recommended_method: string
  user_hint?: string
  tenants?: ApiTenantOption[]
}

export interface LoginCredentials {
  email: string
  password: string
  tenant_id?: string
}
