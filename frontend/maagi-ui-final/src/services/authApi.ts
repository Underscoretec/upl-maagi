import type { AxiosInstance } from 'axios'
import { createApiClient } from './apiClient'
import type { UserRoleRef, BackendRole, UIProfile } from '@/types/roles'
import { toUIProfile } from '@/types/roles'

export type { UserRoleRef } from '@/types/roles'

export interface LoginCredentials {
  email: string
  password: string
}

export interface User {
  id: string
  email: string
  firstName: string
  lastName: string
  phone?: string
  userType?: string
  status?: string
  tenantId?: string
  preferredLanguage?: string
  /** Display only; never use for authority. */
  roles?: BackendRole[]
  /** Display only; never use for authority. */
  primaryRole?: UserRoleRef
  uiProfile?: UIProfile
  /** Authority: from primary_role.permissions at login only; use auth.permissions / auth.can(). */
  permissionSlugs: string[]
  permissions?: Record<string, string[]>
  metadata?: Record<string, unknown>
}

export interface LoginResponse {
  accessToken: string
  refreshToken?: string
  expiresIn?: number
  user: User
}

export interface RegisterRequest {
  email: string
  password: string
  first_name: string
  last_name: string
  phone?: string
  user_type: 'system_admin' | 'agency_admin' | 'manager' | 'owner' | 'tenant'
  tenant_id?: string
  role_names?: string[]
}

export interface ApiResponse<T> {
  success: boolean
  data: T
  message?: string
}

export interface BeginPasskeyLoginRequest {
  email?: string
  tenant_id?: string
}

export interface BeginPasskeyLoginResponse {
  options: any // WebAuthn CredentialAssertion options
  session_id: string
}

export interface FinishPasskeyLoginRequest {
  session_id: string
  credential_response: string // JSON string of the credential response
}

export interface FinishPasskeyLoginResponse {
  user: User
  access_token: string
  refresh_token: string
  expires_in: number
}

export interface BeginAuthenticatedPasskeyRegistrationResponse {
  options: any
  session_id: string
}

export interface FinishAuthenticatedPasskeyRegistrationRequest {
  session_id: string
  credential_response: string
  credential_name?: string
}

export interface FinishAuthenticatedPasskeyRegistrationResponse {
  credential_id: string
  credential_name: string
  created_at: string
}

export interface PasskeyCredential {
  id: string
  credential_id: string
  name: string
  created_at: string
  last_used_at: string
}

/**
 * Normalize backend login user to frontend User.
 * Authority = permissionSlugs from primary_role AND all user.roles (union), so users with
 * multiple roles get the combined permissions. Store in auth.permissions and use auth.can() for checks.
 */
export function normalizeUser(backendUser: any): User {
  const fromRole = (role: any) => {
    if (!role) return []
    const perms = role.permissions ?? role.permission_list ?? []
    return Array.isArray(perms)
      ? perms.map((p: any) => p?.slug ?? (typeof p === 'string' ? p : null))?.filter(Boolean) ?? []
      : []
  }
  const primary = backendUser?.primary_role ?? backendUser?.primaryRole
  const primarySlugs = fromRole(primary)
  const rolesRaw = backendUser?.roles ?? []
  const roles = Array.isArray(rolesRaw) ? rolesRaw : []
  const roleSlugs = roles.flatMap((r: any) => fromRole(r))
  // Fallback: backend may send a flat list on the user
  const directSlugs = Array.isArray(backendUser?.permission_slugs)
    ? backendUser.permission_slugs
    : Array.isArray(backendUser?.permissionSlugs)
      ? backendUser.permissionSlugs
      : []
  const permissionSlugs = [...new Set([...primarySlugs, ...roleSlugs, ...directSlugs])]

  const primaryUiProfile = toUIProfile(
    typeof primary?.ui_profile === 'string' ? primary.ui_profile : undefined,
  )

  return {
    id: String(backendUser?.id ?? ''),
    email: String(backendUser?.email ?? ''),
    firstName: String(backendUser?.first_name ?? backendUser?.firstName ?? 'User'),
    lastName: String(backendUser?.last_name ?? backendUser?.lastName ?? ''),
    phone: backendUser?.phone != null ? String(backendUser.phone) : undefined,
    userType: String(backendUser?.user_type ?? primary?.slug ?? primary?.name ?? 'user'),
    status: String(backendUser?.status ?? 'active'),
    tenantId: String(backendUser?.tenant_id ?? backendUser?.tenantId ?? 'default'),
    preferredLanguage: String(
      backendUser?.preferred_language ?? backendUser?.preferredLanguage ?? 'en',
    ),
    roles: (backendUser?.roles as BackendRole[] | undefined) ?? [],
    primaryRole: primary
      ? { slug: primary.slug, name: primary.name, uiProfile: primaryUiProfile }
      : undefined,
    uiProfile: toUIProfile(String(backendUser?.ui_profile ?? '')) ?? primaryUiProfile ?? undefined,
    permissionSlugs,
    permissions: {},
    metadata: (backendUser?.metadata as Record<string, unknown>) ?? {},
  }
}

class AuthApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({ timeout: 15000 })
  }

  /**
   * Set authentication token
   */
  setAuthToken(token: string): void {
    this.client.defaults.headers.common.Authorization = `Bearer ${token}`
    localStorage.setItem('maagi_access_token', token)
    localStorage.setItem('token', token)
  }

  /**
   * Clear authentication token
   */
  clearAuthToken(): void {
    delete this.client.defaults.headers.common.Authorization
    localStorage.removeItem('maagi_access_token')
    localStorage.removeItem('maagi_refresh_token')
    localStorage.removeItem('maagi_user_data')
    localStorage.removeItem('token')
    localStorage.removeItem('refreshToken')
  }

  /**
   * Login user
   */
  async login(credentials: LoginCredentials): Promise<LoginResponse> {
    try {
      const response = await this.client.post<ApiResponse<LoginResponse>>(
        '/auth/login',
        credentials,
        {
          skipAuth: true,
          skipAuthRedirect: true,
        } as any,
      )

      // Support both wrapped { success, message, data: { user, access_token, ... } } and unwrapped payload
      const raw = response.data as unknown as { data?: Record<string, unknown>; [k: string]: unknown }
      const loginData = (raw?.data ?? raw) as Record<string, unknown>
      const backendUser = (loginData?.user ?? loginData) as unknown

      const normalizedData = {
        accessToken: (loginData.access_token ?? loginData.accessToken) as string,
        refreshToken: (loginData.refresh_token ?? loginData.refreshToken) as string | undefined,
        expiresIn: (loginData.expires_in ?? loginData.expiresIn) as number | undefined,
        user: backendUser,
      }

      if (!normalizedData.accessToken) {
        throw new Error('Invalid login response from server')
      }

      const user = normalizeUser(normalizedData.user)

      if (import.meta.env.DEV && user.permissionSlugs) {
        const hasPropertiesRead = user.permissionSlugs.includes('properties:read')
        console.debug('[auth] Login normalized permissions:', {
          count: user.permissionSlugs.length,
          hasPropertiesRead,
          sample: user.permissionSlugs.slice(0, 8),
        })
      }

      this.setAuthToken(normalizedData.accessToken)
      if (normalizedData.refreshToken) {
        localStorage.setItem('maagi_refresh_token', normalizedData.refreshToken)
      }
      localStorage.setItem('maagi_user_data', JSON.stringify(user))

      return {
        accessToken: normalizedData.accessToken,
        refreshToken: normalizedData.refreshToken,
        expiresIn: normalizedData.expiresIn,
        user,
      }
    } catch (error: any) {
      console.error('Login error:', error.response?.data || error)
      const message = error.response?.data?.message || error.message || 'Login failed'
      throw new Error(message)
    }
  }

  /**
   * Logout user
   */
  async logout(): Promise<void> {
    try {
      const refreshToken = localStorage.getItem('maagi_refresh_token')
      if (refreshToken) {
        await this.client.post('/auth/logout', {
          refresh_token: refreshToken,
        })
      }
    } catch (error: any) {
      console.warn('Logout request failed:', error)
    } finally {
      this.clearAuthToken()
    }
  }

  /** Sync read of stored user (for merging profile updates without losing permissionSlugs). */
  private getStoredUser(): User | null {
    const userData = localStorage.getItem('maagi_user_data')
    if (!userData) return null
    try {
      return JSON.parse(userData) as User
    } catch {
      return null
    }
  }

  /**
   * Get current user from stored data
   * Note: /auth/me endpoint is not available, so we use stored user data
   */
  async getCurrentUser(): Promise<User | null> {
    return Promise.resolve(this.getStoredUser())
  }

  /**
   * Request magic link
   */
  async requestMagicLink(email: string): Promise<{ message: string }> {
    try {
      // Clear expired tokens
      const token = localStorage.getItem('maagi_access_token')
      if (token && token.includes('.')) {
        try {
          const tokenParts = token.split('.')
          const tokenPayload = tokenParts[1]
          if (tokenPayload) {
            const payload = JSON.parse(atob(tokenPayload))
            if (Date.now() >= payload.exp * 1000) {
              this.clearAuthToken()
            }
          }
        } catch {
          // Ignore parsing errors
        }
      }

      const tempAuthHeader = this.client.defaults.headers.common.Authorization
      delete this.client.defaults.headers.common.Authorization

      try {
        const response = await this.client.post<ApiResponse<{ message: string }>>(
          '/auth/magic-link/request',
          { email, purpose: 'login' },
          {
            skipAuth: true,
            skipAuthRedirect: true,
          } as any,
        )
        return response.data.data
      } finally {
        if (tempAuthHeader) {
          this.client.defaults.headers.common.Authorization = tempAuthHeader
        }
      }
    } catch (error: any) {
      console.error('Magic link request error:', error.response?.data || error)
      const message = error.response?.data?.message || error.message || 'Failed to send magic link'
      throw new Error(message)
    }
  }

  /**
   * Verify magic link
   */
  async verifyMagicLink(token: string): Promise<LoginResponse> {
    try {
      const response = await this.client.post<ApiResponse<LoginResponse>>(
        '/auth/magic-link/verify',
        { token },
        {
          skipAuth: true,
          skipAuthRedirect: true,
        } as any,
      )
      const loginData = response.data.data
      const backendUser = (loginData as any).user
      const user = normalizeUser(backendUser)
      this.setAuthToken(loginData.accessToken)
      if (loginData.refreshToken) {
        localStorage.setItem('maagi_refresh_token', loginData.refreshToken)
      }
      localStorage.setItem('maagi_user_data', JSON.stringify(user))
      return { ...loginData, user }
    } catch (error: any) {
      console.error('Magic link verify error:', error.response?.data || error)
      const message =
        error.response?.data?.message || error.message || 'Failed to verify magic link'
      throw new Error(message)
    }
  }

  /**
   * Check if an active user account exists for the given email.
   * Backend: POST /api/v1/auth/check-email
   */
  async checkEmailExists(email: string): Promise<{ exists: boolean }> {
    try {
      const response = await this.client.post<ApiResponse<{ exists: boolean }>>(
        '/auth/check-email',
        { email },
        { skipAuth: true, skipAuthRedirect: true } as any,
      )
      return response.data.data ?? { exists: false }
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Failed to check email'
      throw new Error(message)
    }
  }

  /**
   * Request password reset (forgot password). Sends reset link to email.
   * Backend: POST /api/v1/auth/forgot-password
   */
  async forgotPassword(email: string): Promise<{ message: string }> {
    try {
      const response = await this.client.post<ApiResponse<{ message: string }>>(
        '/auth/forgot-password',
        { email },
        { skipAuth: true, skipAuthRedirect: true } as any,
      )
      return response.data.data
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Failed to send reset link'
      throw new Error(message)
    }
  }

  /**
   * Validate reset token (e.g. when user lands on reset-password?token=...).
   * Backend: GET /api/v1/auth/reset-password/validate?token=...
   */
  async validateResetToken(token: string): Promise<{
    valid: boolean
    masked_email?: string
    expires_in_seconds?: number
    message?: string
  }> {
    try {
      const response = await this.client.get<ApiResponse<{
        valid: boolean
        masked_email?: string
        expires_in_seconds?: number
        message?: string
      }>>('/auth/reset-password/validate', {
        params: { token },
        skipAuth: true,
        skipAuthRedirect: true,
      } as any)
      return response.data.data
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Invalid or expired link'
      throw new Error(message)
    }
  }

  /**
   * Reset password with token from email link.
   * Backend: POST /api/v1/auth/reset-password { token, new_password }
   */
  async resetPassword(token: string, newPassword: string): Promise<{ message: string }> {
    try {
      const response = await this.client.post<ApiResponse<{ message: string }>>(
        '/auth/reset-password',
        { token, new_password: newPassword },
        { skipAuth: true, skipAuthRedirect: true } as any,
      )
      return response.data.data
    } catch (error: any) {
      const message =
        error.response?.data?.message || error.message || 'Failed to reset password'
      throw new Error(message)
    }
  }

  /**
   * Complete signup with magic link
   */
  async completeSignup(data: {
    correlationId: string
    firstName: string
    lastName: string
    password: string
  }): Promise<User> {
    try {
      const response = await this.client.post<ApiResponse<User>>(
        '/auth/magic-link/complete-signup',
        data,
        {
          skipAuth: true,
          skipAuthRedirect: true,
        } as any,
      )
      return response.data.data
    } catch (error: any) {
      console.error('Complete signup error:', error.response?.data || error)
      const message = error.response?.data?.message || error.message || 'Failed to complete signup'
      throw new Error(message)
    }
  }

  /**
   * Get wizard status
   */
  async getWizardStatus(correlationId: string): Promise<any> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `/auth/wizard-status/${correlationId}`,
        {
          skipAuth: true,
          skipAuthRedirect: true,
        } as any,
      )
      return response.data.data
    } catch (error: any) {
      console.error('Get wizard status error:', error.response?.data || error)
      const message =
        error.response?.data?.message || error.message || 'Failed to get wizard status'
      throw new Error(message)
    }
  }

  /**
   * Check if user is authenticated
   */
  isAuthenticated(): boolean {
    const token = localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
    return !!token
  }

  /**
   * Check if token is expired
   */
  private isTokenExpired(token?: string): boolean {
    if (!token || !token.includes('.')) return true
    try {
      const tokenParts = token.split('.')
      const tokenPayload = tokenParts[1]
      if (!tokenPayload) return true
      const payload = JSON.parse(atob(tokenPayload))
      return Date.now() >= payload.exp * 1000
    } catch {
      return false
    }
  }

  /**
   * Get stored session
   */
  getSession(): { accessToken: string; user: User } | null {
    const token = localStorage.getItem('maagi_access_token')
    const userData = localStorage.getItem('maagi_user_data')

    if (token && userData) {
      try {
        return {
          accessToken: token,
          user: JSON.parse(userData),
        }
      } catch {
        return null
      }
    }

    return null
  }

  /**
   * Register new user
   */
  async register(data: RegisterRequest): Promise<User> {
    try {
      const response = await this.client.post<ApiResponse<User>>('/auth/register', data, {
        skipAuth: true,
        skipAuthRedirect: true,
      } as any)

      const backendUser = response.data.data as any
      const user: User = {
        id: backendUser.user_id || backendUser.id,
        email: backendUser.email,
        firstName: backendUser.first_name || backendUser.firstName || 'User',
        lastName: backendUser.last_name || backendUser.lastName || '',
        phone: backendUser.phone || '',
        userType: backendUser.user_type || backendUser.userType || 'user',
        status: backendUser.status || 'active',
        tenantId: backendUser.tenant_id || backendUser.tenantId || '',
        preferredLanguage: backendUser.preferred_language || backendUser.preferredLanguage || 'en',
        roles: backendUser.roles || [],
        permissionSlugs: [],
        permissions: {},
        metadata: backendUser.metadata || {},
      }

      return user
    } catch (error: any) {
      console.error('Registration error:', error.response?.data || error)
      const message = error.response?.data?.message || error.message || 'Registration failed'
      throw new Error(message)
    }
  }

  /**
   * Refresh authentication token
   */
  async refreshToken(refreshToken: string): Promise<LoginResponse> {
    try {
      const response = await this.client.post<ApiResponse<LoginResponse>>(
        '/auth/refresh',
        { refresh_token: refreshToken },
        {
          skipAuth: true,
          skipAuthRedirect: true,
        } as any,
      )
      const loginData = response.data.data
      const user = normalizeUser((loginData as any).user)
      this.setAuthToken(loginData.accessToken)
      if (loginData.refreshToken) {
        localStorage.setItem('maagi_refresh_token', loginData.refreshToken)
      }
      localStorage.setItem('maagi_user_data', JSON.stringify(user))
      return { ...loginData, user }
    } catch (error: any) {
      console.error('Refresh token error:', error.response?.data || error)
      const message = error.response?.data?.message || error.message || 'Failed to refresh token'
      throw new Error(message)
    }
  }

  /**
   * Activate user account
   */
  async activateUser(email: string, activationCode: string, password: string): Promise<User> {
    try {
      const response = await this.client.post<ApiResponse<User>>(
        '/auth/activate',
        { email, activation_code: activationCode, password },
        {
          skipAuth: true,
          skipAuthRedirect: true,
        } as any,
      )
      return response.data.data
    } catch (error: any) {
      console.error('Activation error:', error.response?.data || error)
      const message = error.response?.data?.message || error.message || 'Failed to activate user'
      throw new Error(message)
    }
  }

  /**
   * Resend activation code
   */
  async resendActivationCode(email: string): Promise<{ message: string }> {
    try {
      const response = await this.client.post<ApiResponse<{ message: string }>>(
        '/auth/resend-activation',
        { email },
        {
          skipAuth: true,
          skipAuthRedirect: true,
        } as any,
      )
      return response.data.data
    } catch (error: any) {
      console.error('Resend activation error:', error.response?.data || error)
      const message =
        error.response?.data?.message || error.message || 'Failed to resend activation code'
      throw new Error(message)
    }
  }

  /**
   * Get user profile
   */
  async getProfile(): Promise<User> {
    try {
      const response = await this.client.get<ApiResponse<User>>('/users/profile')
      const userData = response.data.data as any
      const normalized = normalizeUser(userData)
      const stored = this.getStoredUser()
      const permissionSlugs =
        normalized.permissionSlugs?.length > 0
          ? normalized.permissionSlugs
          : (stored?.permissionSlugs ?? [])
      const user: User = { ...normalized, permissionSlugs }
      localStorage.setItem('maagi_user_data', JSON.stringify(user))
      return user
    } catch (error: any) {
      console.error('Get profile error:', error.response?.data || error)
      const message = error.response?.data?.message || error.message || 'Failed to fetch profile'
      throw new Error(message)
    }
  }

  /**
   * Update user profile.
   *
   * The frontend uses camelCase (firstName/lastName/preferredLanguage), the
   * backend expects snake_case (first_name/last_name/preferred_language) and
   * silently ignores unknown fields — which previously caused empty-name
   * validation errors. Map the known editable fields explicitly here so the
   * caller can keep using the canonical camelCase shape.
   */
  async updateProfile(updates: Partial<User>): Promise<User> {
    try {
      const payload: Record<string, unknown> = {}
      if (updates.firstName !== undefined) payload.first_name = updates.firstName
      if (updates.lastName !== undefined) payload.last_name = updates.lastName
      if (updates.phone !== undefined) payload.phone = updates.phone
      if (updates.preferredLanguage !== undefined) payload.preferred_language = updates.preferredLanguage

      const response = await this.client.put<ApiResponse<User>>('/users/profile', payload)
      const userData = response.data.data as any
      const stored = this.getStoredUser()
      const permissionSlugs =
        userData?.primary_role?.permissions != null
          ? (normalizeUser(userData).permissionSlugs ?? [])
          : (stored?.permissionSlugs ?? [])
      const user: User = {
        ...normalizeUser(userData),
        permissionSlugs,
      }
      localStorage.setItem('maagi_user_data', JSON.stringify(user))
      return user
    } catch (error: any) {
      console.error('Update profile error:', error.response?.data || error)
      const message = error.response?.data?.message || error.message || 'Failed to update profile'
      throw new Error(message)
    }
  }

  /**
   * Switch tenant
   */
  async switchTenant(tenantId: string): Promise<LoginResponse> {
    try {
      const response = await this.client.post<ApiResponse<LoginResponse>>('/auth/switch-tenant', {
        tenant_id: tenantId,
      })
      const loginData = response.data.data
      const user = normalizeUser((loginData as any).user)
      this.setAuthToken(loginData.accessToken)
      localStorage.setItem('maagi_user_data', JSON.stringify(user))
      return { ...loginData, user }
    } catch (error: any) {
      console.error('Switch tenant error:', error.response?.data || error)
      const message = error.response?.data?.message || error.message || 'Failed to switch tenant'
      throw new Error(message)
    }
  }

  /**
   * Get available tenants
   */
  async getAvailableTenants(): Promise<string[]> {
    try {
      const response = await this.client.get<ApiResponse<string[]>>('/auth/available-tenants')
      return response.data.data
    } catch (error: any) {
      console.error('Get available tenants error:', error.response?.data || error)
      const message =
        error.response?.data?.message || error.message || 'Failed to fetch available tenants'
      throw new Error(message)
    }
  }

  /**
   * Begin passkey login flow
   * Starts the WebAuthn authentication process
   */
  async beginPasskeyLogin(
    email?: string,
    tenantId?: string,
  ): Promise<BeginPasskeyLoginResponse> {
    try {
      const request: BeginPasskeyLoginRequest = {}
      if (email) request.email = email
      if (tenantId) request.tenant_id = tenantId

      const response = await this.client.post<ApiResponse<BeginPasskeyLoginResponse>>(
        '/auth/passkey/login/begin',
        request,
        {
          skipAuth: true,
          skipAuthRedirect: true,
        } as any,
      )

      return response.data.data
    } catch (error: any) {
      console.error('Begin passkey login error:', error.response?.data || error)
      const message =
        error.response?.data?.message || error.message || 'Failed to start passkey login'
      throw new Error(message)
    }
  }

  /**
   * Finish passkey login flow
   * Completes WebAuthn authentication and returns JWT tokens
   */
  async finishPasskeyLogin(
    sessionId: string,
    credentialResponse: string,
  ): Promise<LoginResponse> {
    try {
      const request: FinishPasskeyLoginRequest = {
        session_id: sessionId,
        credential_response: credentialResponse,
      }

      const response = await this.client.post<ApiResponse<FinishPasskeyLoginResponse>>(
        '/auth/passkey/login/finish',
        request,
        {
          skipAuth: true,
          skipAuthRedirect: true,
        } as any,
      )

      const loginData = response.data.data
      const backendResponse = loginData as any

      // Normalize backend response (snake_case to camelCase)
      const normalizedData = {
        accessToken: backendResponse.access_token || backendResponse.accessToken,
        refreshToken: backendResponse.refresh_token || backendResponse.refreshToken,
        expiresIn: backendResponse.expires_in || backendResponse.expiresIn,
        user: backendResponse.user,
      }

      if (!normalizedData.accessToken) {
        throw new Error('Invalid login response from server')
      }

      const user = normalizeUser(normalizedData.user)

      this.setAuthToken(normalizedData.accessToken)
      if (normalizedData.refreshToken) {
        localStorage.setItem('maagi_refresh_token', normalizedData.refreshToken)
      }
      localStorage.setItem('maagi_user_data', JSON.stringify(user))

      return {
        accessToken: normalizedData.accessToken,
        refreshToken: normalizedData.refreshToken,
        expiresIn: normalizedData.expiresIn,
        user,
      }
    } catch (err: unknown) {
      const error = err as { response?: { data?: { message?: string } }; message?: string }
      console.error('Finish passkey login error:', error?.response?.data ?? err)
      const message =
        error?.response?.data?.message ?? error?.message ?? 'Passkey authentication failed'
      throw new Error(message)
    }
  }

  /**
   * Begin authenticated passkey registration
   * Starts the WebAuthn registration process for an authenticated user
   */
  async beginAuthenticatedPasskeyRegistration(): Promise<BeginAuthenticatedPasskeyRegistrationResponse> {
    try {
      const response = await this.client.post<
        ApiResponse<BeginAuthenticatedPasskeyRegistrationResponse>
      >('/auth/passkey/register/authenticated/begin')

      return response.data.data
    } catch (error: any) {
      console.error('Begin passkey registration error:', error.response?.data || error)
      const data = error.response?.data
      let message = data?.message || error.message || 'Failed to start passkey registration'
      if (data?.details) {
        message += `: ${data.details}`
      }
      throw new Error(message)
    }
  }

  /**
   * Finish authenticated passkey registration
   * Completes WebAuthn registration for an authenticated user
   */
  async finishAuthenticatedPasskeyRegistration(
    sessionId: string,
    credentialResponse: string,
    credentialName?: string,
  ): Promise<FinishAuthenticatedPasskeyRegistrationResponse> {
    try {
      const request: FinishAuthenticatedPasskeyRegistrationRequest = {
        session_id: sessionId,
        credential_response: credentialResponse,
        credential_name: credentialName,
      }

      const response = await this.client.post<
        ApiResponse<FinishAuthenticatedPasskeyRegistrationResponse>
      >('/auth/passkey/register/authenticated/finish', request)

      return response.data.data
    } catch (error: any) {
      console.error('Finish passkey registration error:', error.response?.data || error)
      const message =
        error.response?.data?.message || error.message || 'Passkey registration failed'
      throw new Error(message)
    }
  }
  /**
   * List user's passkey credentials
   */
  async listPasskeyCredentials(): Promise<PasskeyCredential[]> {
    try {
      const response = await this.client.get<ApiResponse<PasskeyCredential[]>>(
        '/auth/passkey/credentials',
      )
      return response.data.data
    } catch (error: any) {
      console.error('List passkey credentials error:', error.response?.data || error)
      const message =
        error.response?.data?.message || error.message || 'Failed to list passkey credentials'
      throw new Error(message)
    }
  }

  /**
   * Delete a passkey credential
   */
  async deletePasskeyCredential(credentialId: string): Promise<void> {
    try {
      await this.client.delete(`/auth/passkey/credentials/${credentialId}`)
    } catch (error: any) {
      console.error('Delete passkey credential error:', error.response?.data || error)
      const message =
        error.response?.data?.message || error.message || 'Failed to delete passkey credential'
      throw new Error(message)
    }
  }

  /**
   * Rename a passkey credential
   */
  async renamePasskeyCredential(credentialId: string, name: string): Promise<void> {
    try {
      await this.client.put(`/auth/passkey/credentials/${credentialId}`, { name })
    } catch (error: any) {
      console.error('Rename passkey credential error:', error.response?.data || error)
      const message =
        error.response?.data?.message || error.message || 'Failed to rename passkey credential'
      throw new Error(message)
    }
  }
}

export const authApi = new AuthApiService()

