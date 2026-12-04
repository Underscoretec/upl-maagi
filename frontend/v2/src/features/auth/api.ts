import { api } from '@/lib/api'
import type { ApiAuthResponse, ApiDiscoverResponse, LoginCredentials } from './types'

// Public endpoints use auth: false: no token is sent and a 401 means
// "wrong credentials", not "refresh the session".

/** Which sign-in methods an email or phone number has. */
export const discover = (identifier: string) =>
  api.post<ApiDiscoverResponse>('/auth/discover', { identifier }, { auth: false })

/**
 * 409 tenant_selection_required (details.tenants) when the person belongs to
 * several agencies and no tenant_id was sent.
 */
export const login = (credentials: LoginCredentials) =>
  api.post<ApiAuthResponse>('/auth/login', credentials, { auth: false })

/** The refresh token rotates: always store the one returned. */
export const refresh = (refreshToken: string) =>
  api.post<ApiAuthResponse>('/auth/refresh', { refresh_token: refreshToken }, { auth: false })

export const logout = (refreshToken: string) =>
  api.post<void>('/auth/logout', { refresh_token: refreshToken })
