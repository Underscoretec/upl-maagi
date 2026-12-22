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

/**
 * GET /invitations/validate?token= → data
 * (internal/modules/user/application/services/team_invitation_service.go,
 * ValidateInvitationTokenResponse). 404 when the token is unknown; 422 when the
 * invitation expired, was already accepted or was revoked (no error code, only
 * an English message).
 */
export interface ApiInvitationDetails {
  id: string
  email: string
  /** Role slug, and its display name. */
  role: string
  role_name: string
  organization_name: string
  inviter_name: string
  expires_at: string
  status: string
  /** Pre-filled from the invited owner, when there is one. */
  first_name?: string
  last_name?: string
  /** The email already has an active account (in another agency): accept without a new password. */
  existing_user: boolean
  /** That account has no usable password and must sign in another way first. */
  requires_auth: boolean
  /** staff | owner | vendor | renter */
  party_type: string
}

/** POST /invitations/accept: a new account needs the names and a password; an existing one only the token. */
export interface AcceptInvitationInput {
  token: string
  first_name?: string
  last_name?: string
  password?: string
}

/** POST /invitations/accept → data (no role or profile: the session is completed by a refresh). */
export interface ApiAcceptInvitationResponse {
  user: { id: string; email: string; tenant_id: string }
  access_token: string
  refresh_token: string
}

/** GET /auth/reset-password/validate?token= → data (always 200; `valid` says whether it can be used). */
export interface ApiResetTokenStatus {
  valid: boolean
  masked_email?: string
  expires_in_seconds?: number
  message?: string
}
