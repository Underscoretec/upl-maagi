/**
 * GET and PUT /users/profile → data: the signed-in user
 * (internal/modules/auth/interfaces/http/handlers/auth_handler.go GetProfile /
 * UpdateProfile, which return userDomain.User as JSON). Only the fields the
 * account dialog shows are typed.
 */
export interface ApiAccountProfile {
  id: string
  email: string
  first_name: string
  last_name: string
  /** Digits, with a leading + when given one; '' or absent when none. */
  phone?: string
  status: string
  last_login_at?: string | null
  created_at?: string
  /** 'en' | 'fr' (domain/user.go SetPreferredLanguage). */
  preferred_language?: string
}

/**
 * PUT /users/profile body: a partial update. An empty value is ignored by the
 * backend (auth_service.go UpdateUserProfile), so a phone number can be
 * changed but not removed.
 */
export interface AccountProfileUpdate {
  first_name?: string
  last_name?: string
  phone?: string
  preferred_language?: string
}
