import { api } from '@/lib/api'
import type {
  AcceptInvitationInput,
  ApiAcceptInvitationResponse,
  ApiAuthResponse,
  ApiDiscoverResponse,
  ApiInvitationDetails,
  ApiResetTokenStatus,
  LoginCredentials,
} from './types'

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

// --- Invitations (staff, and owners/vendors/renters later): public, the token is the proof.

/** Who invited whom, to which agency and role. 404 unknown token; 422 expired, used or revoked. */
export const validateInvitation = (token: string, signal?: AbortSignal) =>
  api.get<ApiInvitationDetails>('/invitations/validate', { query: { token }, auth: false, signal })

/**
 * Creates the account (or adds the agency to an existing one) and returns
 * tokens. Password: 8 characters or more (TeamInvitationService.AcceptInvitation).
 */
export const acceptInvitation = (input: AcceptInvitationInput) =>
  api.post<ApiAcceptInvitationResponse>('/invitations/accept', input, { auth: false })

// --- Password reset

/** Always the same answer, whether or not the email has an account. */
export const forgotPassword = (email: string) =>
  api.post<{ message: string }>('/auth/forgot-password', { email }, { auth: false })

export const validateResetToken = (token: string, signal?: AbortSignal) =>
  api.get<ApiResetTokenStatus>('/auth/reset-password/validate', {
    query: { token },
    auth: false,
    signal,
  })

/** 400 when the link is invalid, expired or already used. */
export const resetPassword = (token: string, newPassword: string) =>
  api.post<{ success: boolean; message: string }>(
    '/auth/reset-password',
    { token, new_password: newPassword },
    { auth: false },
  )

export const logout = (refreshToken: string) =>
  api.post<void>('/auth/logout', { refresh_token: refreshToken })
