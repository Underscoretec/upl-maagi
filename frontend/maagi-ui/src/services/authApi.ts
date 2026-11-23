import type { AxiosInstance } from 'axios'
import { AGENCY_ADMIN_ROLES } from '@/utils/agencyAdmin'
import type { ApiResponse, } from '@/types/api'
import type {
  LoginCredentials,
  LoginResponse,
  Permission,
  RegisterRequest,
  TenantOption,
  TokenRefreshResponse,
  User,
  UserSession
} from '@/types/auth'
import type { EnhancedUser } from '@/types/roles'
import { createApiClient, } from './apiClient'
import { convertUserToEnhanced } from './userContextAdapter'

// Multi-tenant error for 409 responses
export class MultiTenantLoginError extends Error {
  tenants: TenantOption[]
  preferred_language?: string
  constructor(message: string, tenants: TenantOption[], preferred_language?: string) {
    super(message)
    this.name = 'MultiTenantLoginError'
    this.tenants = tenants
    this.preferred_language = preferred_language
  }
}

// Token storage keys
const TOKEN_STORAGE_KEY = 'maagi_access_token'
const REFRESH_TOKEN_STORAGE_KEY = 'maagi_refresh_token'
const USER_STORAGE_KEY = 'maagi_user_data'

// Session management interface
interface SessionData {
  user: User | EnhancedUser
  accessToken: string
  refreshToken?: string
  expiresAt: number
  lastActivity: number
}

class AuthApiService {
  private client: AxiosInstance
  private sessionData: SessionData | null = null
  private tokenRefreshPromise: Promise<string> | null = null

  constructor() {
    // Use the standardized API client
    this.client = createApiClient({
      timeout: 15000 // Longer timeout for auth operations
    })

    // Initialize session from localStorage
    this.initializeSession()
  }

  /**
   * Set authentication token and update client headers
   */
  setAuthToken(token: string): void {
    this.client.defaults.headers.common.Authorization = `Bearer ${token}`
    localStorage.setItem(TOKEN_STORAGE_KEY, token)
    // Also set legacy token key for backward compatibility
    localStorage.setItem('token', token)
  }

  /**
   * Clear authentication token from client and storage
   */
  clearAuthToken(): void {
    delete this.client.defaults.headers.common.Authorization
    localStorage.removeItem(TOKEN_STORAGE_KEY)
    localStorage.removeItem(REFRESH_TOKEN_STORAGE_KEY)
    localStorage.removeItem(USER_STORAGE_KEY)
    // Also remove legacy token key
    localStorage.removeItem('token')
    localStorage.removeItem('refreshToken')
    this.sessionData = null
  }

  /**
   * Extract permissions from user roles and convert to frontend format
   */
  private extractPermissionsFromRoles(roles: any[]): Record<string, string[]> {
    const permissions: Record<string, string[]> = {}

    roles.forEach(role => {
      if (role.permissions && Array.isArray(role.permissions)) {
        role.permissions.forEach((perm: any) => {
          let resource = perm.resource
          let action = perm.action

          // Permissions are stored keyed by slug ("resource:action", e.g.
          // "financial:update"); the resource/action fields are computed-not-stored
          // and usually arrive empty. Derive them from the slug so the
          // effective-permissions map (resource -> [actions]) is actually
          // populated — otherwise every requires-permission guard fails even
          // when the role holds the permission.
          if ((!resource || !action) && typeof perm.slug === 'string' && perm.slug.includes(':')) {
            const [slugResource, slugAction] = perm.slug.split(':')
            if (!resource) resource = slugResource
            if (!action) action = slugAction
          }

          if (resource && action) {
            if (!permissions[resource]) {
              permissions[resource] = []
            }
            if (!permissions[resource].includes(action)) {
              permissions[resource].push(action)
            }
          }
        })
      }
    })

    return permissions
  }

  /**
   * Convert legacy user to enhanced user format
   */
  private convertToEnhancedUser(legacyUser: User): EnhancedUser {
    return convertUserToEnhanced(legacyUser)
  }

  /**
   * Prepare user data for storage and session management
   */
  private prepareUserData(user: User): User | EnhancedUser {
    // For now, convert legacy users to enhanced format
    // In the future, this could be configurable or based on API version
    return this.convertToEnhancedUser(user)
  }

  /**
   * Initialize session from localStorage
   */
  private initializeSession(): void {
    try {
      // Try to get token from both storage keys
      const token = localStorage.getItem(TOKEN_STORAGE_KEY) || localStorage.getItem('token')
      const refreshToken = localStorage.getItem(REFRESH_TOKEN_STORAGE_KEY) || localStorage.getItem('refreshToken')
      const userData = localStorage.getItem(USER_STORAGE_KEY)

      if (token && userData) {
        const user = JSON.parse(userData)
        this.sessionData = {
          user,
          accessToken: token,
          refreshToken: refreshToken || undefined,
          expiresAt: this.getTokenExpiration(token),
          lastActivity: Date.now()
        }
        this.setAuthToken(token)
      }
    } catch (error) {
      console.warn('Failed to initialize session from storage:', error)
      this.clearAuthToken()
    }
  }

  /**
   * Get token expiration timestamp
   */
  private getTokenExpiration(token: string): number {
    try {
      const payload = JSON.parse(atob(token.split('.')[1]))
      return payload.exp * 1000 // Convert to milliseconds
    } catch {
      return Date.now() + (60 * 60 * 1000) // Default to 1 hour
    }
  }

  /**
   * Check if token is expired or will expire soon
   */
  private isTokenExpired(token?: string): boolean {
    const tokenToCheck = token || this.sessionData?.accessToken
    if (!tokenToCheck) return true

    const expiresAt = this.getTokenExpiration(tokenToCheck)
    const buffer = 5 * 60 * 1000 // 5 minutes buffer
    return Date.now() >= (expiresAt - buffer)
  }

  /**
   * Automatically refresh token if needed
   */
  async ensureValidToken(): Promise<string> {
    if (!this.sessionData) {
      throw new Error('No active session')
    }

    if (!this.isTokenExpired(this.sessionData.accessToken)) {
      return this.sessionData.accessToken
    }

    // If no refresh token available, just return current token
    if (!this.sessionData.refreshToken) {
      console.warn('No refresh token available, using current token')
      return this.sessionData.accessToken
    }

    // Prevent multiple concurrent refresh requests
    if (this.tokenRefreshPromise) {
      return this.tokenRefreshPromise
    }

    this.tokenRefreshPromise = this.performTokenRefresh()
    try {
      const newToken = await this.tokenRefreshPromise
      return newToken
    } catch (error) {
      // If refresh fails, still return the current token so the request can attempt
      // and get a proper 401 that triggers the apiClient interceptor
      console.warn('Token refresh failed in ensureValidToken:', error)
      if (this.sessionData?.accessToken) {
        return this.sessionData.accessToken
      }
      throw error
    } finally {
      this.tokenRefreshPromise = null
    }
  }

  /**
   * Perform actual token refresh
   */
  private async performTokenRefresh(): Promise<string> {
    try {
      if (!this.sessionData?.refreshToken) {
        throw new Error('No refresh token available')
      }

      const response = await this.client.post<ApiResponse<TokenRefreshResponse>>('/auth/refresh', {
        refresh_token: this.sessionData.refreshToken
      })

      // Backend returns snake_case: access_token, refresh_token, expires_in
      const data = response.data.data as any
      const newAccessToken = data.access_token || data.accessToken
      const newRefreshToken = data.refresh_token || data.refreshToken

      if (!newAccessToken) {
        throw new Error('Refresh response missing access_token')
      }

      // Update session data
      this.sessionData = {
        ...this.sessionData,
        accessToken: newAccessToken,
        refreshToken: newRefreshToken || this.sessionData.refreshToken,
        expiresAt: this.getTokenExpiration(newAccessToken),
        lastActivity: Date.now()
      }

      // Update storage and headers
      this.setAuthToken(newAccessToken)
      if (newRefreshToken) {
        localStorage.setItem(REFRESH_TOKEN_STORAGE_KEY, newRefreshToken)
      }

      return newAccessToken
    } catch (error) {
      // Refresh failed, clear session
      this.clearAuthToken()
      throw error
    }
  }

  /**
   * Authenticate user with credentials
   */
  async login(credentials: LoginCredentials): Promise<LoginResponse> {
    try {
      // Clear expired tokens before login attempt
      // This prevents 401 redirects when user tries to login with expired token in storage
      if (this.isTokenExpired()) {
        console.log('Token expired, clearing before login attempt')
        this.clearAuthToken()
      }

      // Use skipAuth and skipAuthRedirect to prevent sending expired tokens
      // and prevent auto-redirect on 401 during login
      const response = await this.client.post<ApiResponse<LoginResponse>>(
        '/auth/login',
        credentials,
        {
          skipAuth: true,  // Don't send expired/invalid tokens with login request
          skipAuthRedirect: true  // Don't auto-redirect on 401 - let login form handle it
        } as any
      )

      // Handle standardized envelope response format
      const loginData = response.data.data

      // Cast to any to handle backend snake_case format
      const backendResponse = loginData as any

      // Normalize field names (backend uses snake_case, frontend expects camelCase)
      const normalizedData = {
        accessToken: backendResponse.access_token || backendResponse.accessToken,
        refreshToken: backendResponse.refresh_token || backendResponse.refreshToken,
        expiresIn: backendResponse.expires_in || backendResponse.expiresIn,
        user: backendResponse.user
      }

      // Validate required fields
      if (!normalizedData.accessToken) {
        console.error('Invalid login response - missing access_token/accessToken:', loginData)
        throw new Error('Invalid login response from server')
      }

      // Normalize user data from backend format
      const backendUser = normalizedData.user as any
      // Use roles array if populated, otherwise fall back to primary_role
      const effectiveRoles = backendUser.roles?.length > 0
        ? backendUser.roles
        : (backendUser.primary_role ? [backendUser.primary_role] : [])
      const legacyUser: User = {
        id: backendUser.id,
        email: backendUser.email,
        firstName: backendUser.first_name || backendUser.firstName || 'User',
        lastName: backendUser.last_name || backendUser.lastName || '',
        phone: backendUser.phone || '',
        userType: (backendUser.user_type || backendUser.userType || 'user') as any,
        status: (backendUser.status || 'active') as any,
        tenantId: backendUser.tenant_id || backendUser.tenantId || 'default',
        preferredLanguage: backendUser.preferred_language || backendUser.preferredLanguage || 'en',
        roles: effectiveRoles,
        permissions: this.extractPermissionsFromRoles(effectiveRoles),
        metadata: {
          ...(backendUser.metadata || {}),
          organization_name: backendUser.tenant_name || backendUser.metadata?.organization_name || ''
        }
      }

      // Convert to enhanced user format
      const enhancedUser = this.prepareUserData(legacyUser)

      // Store session data
      this.sessionData = {
        user: enhancedUser,
        accessToken: normalizedData.accessToken,
        refreshToken: normalizedData.refreshToken,
        expiresAt: this.getTokenExpiration(normalizedData.accessToken),
        lastActivity: Date.now()
      }

      // Update storage and headers
      this.setAuthToken(normalizedData.accessToken)
      if (normalizedData.refreshToken) {
        localStorage.setItem(REFRESH_TOKEN_STORAGE_KEY, normalizedData.refreshToken)
      }
      localStorage.setItem(USER_STORAGE_KEY, JSON.stringify(enhancedUser))

      return {
        accessToken: normalizedData.accessToken,
        refreshToken: normalizedData.refreshToken,
        expiresIn: normalizedData.expiresIn,
        user: enhancedUser,
        tenantName: backendUser.tenant_name || ''
      }
    } catch (error: any) {
      console.error('Login error:', error)

      // Handle 409 multi-tenant response
      // Check both Axios error shape (error.response) and MAAGIApiError shape (error.status/error.code)
      const is409 = error.response?.status === 409 || error.status === 409 || error.code === 'tenant_selection_required'
      if (is409) {
        // MAAGIApiError: tenants at error.details.tenants (details = full response body from transformApiError)
        // Axios error: tenants at error.response.data.details.tenants
        const details = error.details || error.details?.details || error.response?.data?.details || {}
        const tenants = details.tenants || error.details?.details?.tenants || error.response?.data?.details?.tenants || []
        if (tenants.length > 0) {
          const preferred_language = details.preferred_language || error.response?.data?.details?.preferred_language
          throw new MultiTenantLoginError(
            error.message || 'Multiple organizations found. Please select one.',
            tenants,
            preferred_language
          )
        }
      }

      const message = error.response?.data?.message || error.message || 'Login failed'
      throw new Error(message)
    }
  }

  /**
   * Logout user and clear session.
   *
   * Returns a Promise that resolves once the server request completes (or fails).
   * Callers should NOT await this if they want optimistic (instant) logout — fire and forget.
   * The request uses a short 3 s timeout and is never retried so it cannot block the UI.
   */
  async logout(): Promise<void> {
    try {
      if (this.sessionData?.accessToken && this.sessionData?.refreshToken) {
        await this.client.post(
          '/auth/logout',
          { refresh_token: this.sessionData.refreshToken },
          {
            timeout: 3000,         // Short timeout — do not block the UI
            skipAuthRedirect: true, // Do not trigger a /login redirect on failure
            signal: undefined      // Exempt from the global AbortController (it gets cancelled before this fires)
          } as any
        )
      }
    } catch (error: any) {
      // Ignore logout errors — local session is always cleared by the caller
      console.warn('Logout request failed (non-blocking):', error)
    } finally {
      this.clearAuthToken()
    }
  }

  /**
   * Register new user
   */
  async register(userData: RegisterRequest): Promise<LoginResponse> {
    try {
      const response = await this.client.post<ApiResponse<LoginResponse>>('/auth/register', userData)
      const loginData = response.data.data

      // Convert legacy user to enhanced format
      const enhancedUser = this.prepareUserData(loginData.user as User)

      // Store session data after successful registration
      this.sessionData = {
        user: enhancedUser,
        accessToken: loginData.accessToken,
        refreshToken: loginData.refreshToken,
        expiresAt: this.getTokenExpiration(loginData.accessToken),
        lastActivity: Date.now()
      }

      // Update storage and headers
      this.setAuthToken(loginData.accessToken)
      if (loginData.refreshToken) {
        localStorage.setItem(REFRESH_TOKEN_STORAGE_KEY, loginData.refreshToken)
      }
      localStorage.setItem(USER_STORAGE_KEY, JSON.stringify(enhancedUser))

      return {
        ...loginData,
        user: enhancedUser
      }
    } catch (error: any) {
      const message = error instanceof Error ? error.message : 'Registration failed'
      throw new Error(message)
    }
  }

  /**
   * Get current authenticated user
   */
  async getCurrentUser(): Promise<User | EnhancedUser> {
    try {
      // If we already have user data in session, return it without API call
      if (this.sessionData?.user) {
        return this.sessionData.user
      }

      await this.ensureValidToken()
      const response = await this.client.get<ApiResponse<User>>('/users/profile')
      const legacyUser = response.data.data

      // Convert to enhanced user format
      const enhancedUser = this.prepareUserData(legacyUser)

      // Update session data
      if (this.sessionData) {
        this.sessionData.user = enhancedUser
        this.sessionData.lastActivity = Date.now()
        localStorage.setItem(USER_STORAGE_KEY, JSON.stringify(enhancedUser))
      }

      return enhancedUser
    } catch (error: any) {
      // Return current session user if available
      if (this.sessionData?.user) {
        console.log('API call failed, returning cached user data')
        return this.sessionData.user
      }

      console.warn('Failed to fetch user profile from server:', error.response?.status, error.message)
      throw error
    }
  }

  /**
   * Manually refresh authentication token
   */
  async refreshToken(): Promise<TokenRefreshResponse> {
    try {
      const newToken = await this.ensureValidToken()
      return {
        accessToken: newToken,
        refreshToken: this.sessionData?.refreshToken
      }
    } catch (error: any) {
      const message = error instanceof Error ? error.message : 'Failed to refresh token'
      throw new Error(message)
    }
  }

  /**
   * Request magic link for passwordless login
   */
  async requestMagicLink(email: string, tenantId?: string): Promise<{ message: string }> {
    try {
      // Clear expired tokens and explicitly remove Authorization header
      // This ensures no expired tokens are sent with the magic link request
      if (this.isTokenExpired()) {
        console.log('Token expired, clearing before magic link request')
        this.clearAuthToken()
      }

      // Temporarily store and remove the Authorization header from default headers
      // This is necessary because Axios interceptors might add it even with skipAuth flag
      const tempAuthHeader = this.client.defaults.headers.common.Authorization
      delete this.client.defaults.headers.common.Authorization

      try {
        const response = await this.client.post<ApiResponse<{ message: string }>>(
          '/auth/magic-link/request',
          {
            email,
            ...(tenantId ? { tenant_id: tenantId } : {}),
            purpose: 'login'
          },
          {
            skipAuth: true,  // Don't send expired/invalid tokens
            skipAuthRedirect: true  // Don't redirect to login during magic link request
          } as any
        )
        return response.data.data
      } finally {
        // Restore the Authorization header if it was there and still valid
        if (tempAuthHeader && !this.isTokenExpired()) {
          this.client.defaults.headers.common.Authorization = tempAuthHeader
        }
      }
    } catch (error: any) {
      console.error('Magic link request error:', error)

      // Handle 409 multi-tenant response — auto-pick the last used tenant
      // (or the first one) and retry. The user can switch tenants later from the dashboard.
      const status = error.status || error.response?.status
      const is409 = status === 409 || error.code === 'tenant_selection_required'
      if (is409 && !tenantId) {
        const tenants = error.details?.details?.tenants  // MAAGIApiError: details = whole response body
          || error.details?.tenants                       // MAAGIApiError: details = details object
          || error.response?.data?.details?.tenants       // raw Axios error
          || []
        if (tenants.length > 0) {
          const lastTenantId = localStorage.getItem('maagi_last_tenant_id')
          const picked = tenants.find((t: any) => t.tenant_id === lastTenantId) || tenants[0]
          if (import.meta.env.DEV) {
            console.log('🔀 Multiple tenants found for magic link, auto-selecting:', picked.tenant_name || picked.tenant_id,
              lastTenantId ? '(last used)' : '(first available)')
          }
          return this.requestMagicLink(email, picked.tenant_id)
        }
      }

      const message = error.response?.data?.message || error.message || 'Failed to send magic link'
      throw new Error(message)
    }
  }

  /**
   * Verify magic link token and authenticate user
   */
  async verifyMagicLink(token: string): Promise<LoginResponse> {
    try {
      const response = await this.client.post<ApiResponse<LoginResponse>>(
        '/auth/magic-link/verify',
        { token },
        {
          skipAuth: true,  // Don't send expired/invalid tokens - the magic link token is the auth
          skipAuthRedirect: true  // Don't redirect to login on 401 during verification
        } as any
      )

      // Handle standardized envelope response format
      const loginData = response.data.data

      // Cast to any to handle backend snake_case format
      const backendResponse = loginData as any

      // Normalize field names (backend uses snake_case, frontend expects camelCase)
      const normalizedData = {
        accessToken: backendResponse.access_token || backendResponse.accessToken,
        refreshToken: backendResponse.refresh_token || backendResponse.refreshToken,
        expiresIn: backendResponse.expires_in || backendResponse.expiresIn,
        user: backendResponse.user
      }

      // Validate required fields
      if (!normalizedData.accessToken) {
        console.error('Invalid magic link response - missing access_token/accessToken:', loginData)
        throw new Error('Invalid response from server')
      }

      // Normalize user data from backend format
      const backendUser = normalizedData.user as any
      // Use roles array if populated, otherwise fall back to primary_role
      const effectiveRoles = backendUser.roles?.length > 0
        ? backendUser.roles
        : (backendUser.primary_role ? [backendUser.primary_role] : [])
      const legacyUser: User = {
        id: backendUser.id,
        email: backendUser.email,
        firstName: backendUser.first_name || backendUser.firstName || 'User',
        lastName: backendUser.last_name || backendUser.lastName || '',
        phone: backendUser.phone || '',
        userType: (backendUser.user_type || backendUser.userType || 'user') as any,
        status: (backendUser.status || 'active') as any,
        tenantId: backendUser.tenant_id || backendUser.tenantId || 'default',
        preferredLanguage: backendUser.preferred_language || backendUser.preferredLanguage || 'en',
        roles: effectiveRoles,
        permissions: this.extractPermissionsFromRoles(effectiveRoles),
        metadata: {
          ...(backendUser.metadata || {}),
          organization_name: backendUser.tenant_name || backendUser.metadata?.organization_name || ''
        }
      }

      // Convert to enhanced user format
      const enhancedUser = this.prepareUserData(legacyUser)

      // Store session data
      this.sessionData = {
        user: enhancedUser,
        accessToken: normalizedData.accessToken,
        refreshToken: normalizedData.refreshToken,
        expiresAt: this.getTokenExpiration(normalizedData.accessToken),
        lastActivity: Date.now()
      }

      // Update storage and headers
      this.setAuthToken(normalizedData.accessToken)
      if (normalizedData.refreshToken) {
        localStorage.setItem(REFRESH_TOKEN_STORAGE_KEY, normalizedData.refreshToken)
      }
      localStorage.setItem(USER_STORAGE_KEY, JSON.stringify(enhancedUser))

      return {
        accessToken: normalizedData.accessToken,
        refreshToken: normalizedData.refreshToken,
        expiresIn: normalizedData.expiresIn,
        user: enhancedUser,
        tenantName: backendUser.tenant_name || ''
      }
    } catch (error: any) {
      console.error('Magic link verification error:', error.response?.data || error)
      const message = error.response?.data?.message || error.message || 'Invalid or expired magic link'
      throw new Error(message)
    }
  }

  /**
   * Request password reset
   */
  async forgotPassword(email: string): Promise<{ message: string }> {
    try {
      // Clear expired tokens before password reset request
      if (this.isTokenExpired()) {
        console.log('Token expired, clearing before forgot password request')
        this.clearAuthToken()
      }

      const response = await this.client.post<ApiResponse<{ message: string }>>(
        '/auth/forgot-password',
        { email },
        {
          skipAuth: true,  // Don't send expired/invalid tokens
          skipAuthRedirect: true  // Don't redirect to login
        } as any
      )
      return response.data.data
    } catch (error: any) {
      console.error('Forgot password error:', error.response?.data || error)
      const message = error.response?.data?.message || error.message || 'Failed to send password reset email'
      throw new Error(message)
    }
  }

  /**
   * Validate password reset token
   */
  async validateResetToken(token: string): Promise<{ valid: boolean; masked_email?: string; expires_at?: string }> {
    try {
      const response = await this.client.get<ApiResponse<{ valid: boolean; masked_email?: string; expires_at?: string }>>(
        `/auth/reset-password/validate?token=${encodeURIComponent(token)}`,
        {
          skipAuth: true,  // Don't send expired/invalid tokens
          skipAuthRedirect: true  // Don't redirect to login
        } as any
      )
      return response.data.data
    } catch (error: any) {
      console.error('Validate reset token error:', error.response?.data || error)
      const message = error.response?.data?.message || error.message || 'Failed to validate reset token'
      throw new Error(message)
    }
  }

  /**
   * Reset password with token
   */
  async resetPassword(token: string, newPassword: string): Promise<{ message: string }> {
    try {
      const response = await this.client.post<ApiResponse<{ message: string }>>(
        '/auth/reset-password',
        {
          token,
          new_password: newPassword  // Backend expects snake_case
        },
        {
          skipAuth: true,  // Don't send expired/invalid tokens
          skipAuthRedirect: true  // Don't redirect to login
        } as any
      )
      return response.data.data
    } catch (error: any) {
      console.error('Reset password error:', error.response?.data || error)
      const message = error.response?.data?.message || error.message || 'Failed to reset password'
      throw new Error(message)
    }
  }

  /**
   * Change user password
   */
  async changePassword(currentPassword: string, newPassword: string): Promise<void> {
    try {
      await this.ensureValidToken()
      await this.client.post('/auth/change-password', {
        currentPassword,
        newPassword
      })
    } catch (error: any) {
      const message = error instanceof Error ? error.message : 'Failed to change password'
      throw new Error(message)
    }
  }

  /**
   * Update user profile
   */
  async updateProfile(profileData: Partial<User>): Promise<User | EnhancedUser> {
    try {
      await this.ensureValidToken()
      // Backend route is PUT /users/profile (routes.go), not /auth/profile.
      const response = await this.client.put<ApiResponse<User>>('/users/profile', profileData)
      const updatedLegacyUser = response.data.data

      // Convert to enhanced user format
      const enhancedUser = this.prepareUserData(updatedLegacyUser)

      // Update session data
      if (this.sessionData) {
        this.sessionData.user = enhancedUser
        this.sessionData.lastActivity = Date.now()
        localStorage.setItem(USER_STORAGE_KEY, JSON.stringify(enhancedUser))
      }

      return enhancedUser
    } catch (error: any) {
      const message = error instanceof Error ? error.message : 'Failed to update profile'
      throw new Error(message)
    }
  }

  /**
   * Check if user has specific permission
   */
  hasPermission(resource: string, action: string): boolean {
    if (!this.sessionData?.user) return false

    const user = this.sessionData.user

    // Platform admins have all permissions (cross-tenant access)
    // This is computed during user conversion and matches backend isPlatformAdminUser
    if ('isPlatformAdmin' in user && user.isPlatformAdmin === true) {
      return true
    }

    // Get UI profile from primaryRole (EnhancedUser format) or direct property
    const uiProfile = (user as any).primaryRole?.uiProfile || (user as any).uiProfile

    // System administrators have all permissions (fallback check)
    if (uiProfile === 'ADMIN_DASHBOARD') {
      return true
    }

    // Check roles for system admin (legacy fallback)
    const userRoles = user.roles || []
    const isSystemAdmin = userRoles.some(role => {
      const roleName = typeof role === 'string' ? role : role.name
      const roleUIProfile = typeof role === 'string' ? null : (role as any).uiProfile
      return roleName === 'System Admin' ||
             roleName === 'System Administrator' ||
             roleName === 'admin' ||
             roleName === 'system_admin' ||
             roleUIProfile === 'ADMIN_DASHBOARD'
    })

    if (isSystemAdmin) {
      return true
    }

    // Agency configuration belongs to agency administration (admin or owner) —
    // not every agency-dashboard user.
    if (resource === 'agency' && action === 'configure') {
      const isAgencyAdmin = userRoles.some(role => {
        const roleName = typeof role === 'string' ? role : role.name
        const roleSlug = typeof role === 'string' ? role : (role as any).slug
        return AGENCY_ADMIN_ROLES.includes(roleName) || AGENCY_ADMIN_ROLES.includes(roleSlug)
      })
      if (isAgencyAdmin) {
        return true
      }
    }

    // Agency admins have full permissions within their tenant
    if (uiProfile === 'AGENCY_DASHBOARD') {
      return true
    }

    // Check enhanced user format first
    if ('effectivePermissions' in user) {
      const userPermissions = user.effectivePermissions
      if (!userPermissions || !userPermissions[resource]) return false
      return userPermissions[resource].includes(action)
    }

    // Fallback to legacy format
    const legacyUser = user as User
    const userPermissions = legacyUser.permissions
    if (!userPermissions || !userPermissions[resource]) return false

    return userPermissions[resource].includes(action)
  }

  /**
   * Check if user has any of the specified roles
   */
  hasRole(...roleNames: string[]): boolean {
    if (!this.sessionData?.user?.roles) return false

    const user = this.sessionData.user

    // Enhanced user format - check role slugs and names
    if ('primaryRole' in user) {
      const userRoleNames = user.roles.map(role => role.name)
      const userRoleSlugs = user.roles.map(role => role.slug)
      return roleNames.some(roleName =>
        userRoleNames.includes(roleName) || userRoleSlugs.includes(roleName)
      )
    }

    // Legacy format
    const userRoleNames = user.roles.map(role => role.name)
    return roleNames.some(roleName => userRoleNames.includes(roleName))
  }

  /**
   * Update session data (for wizard signup and external auth flows)
   * This method synchronizes authApi sessionData with tokens stored by external flows
   */
  updateSession(user: User | EnhancedUser, accessToken: string, refreshToken?: string): void {
    this.sessionData = {
      user,
      accessToken,
      refreshToken,
      expiresAt: this.getTokenExpiration(accessToken),
      lastActivity: Date.now()
    }

    // Update storage and headers
    this.setAuthToken(accessToken)
    if (refreshToken) {
      localStorage.setItem(REFRESH_TOKEN_STORAGE_KEY, refreshToken)
    }
    localStorage.setItem(USER_STORAGE_KEY, JSON.stringify(user))
  }

  /**
   * Get current session data
   */
  getSession(): SessionData | null {
    return this.sessionData
  }

  /**
   * Check if user is authenticated
   */
  isAuthenticated(): boolean {
    return !!(this.sessionData?.accessToken && !this.isTokenExpired())
  }

  /**
   * Get user permissions for a specific resource
   */
  getPermissions(resource: string): string[] {
    if (!this.sessionData?.user) return []

    const user = this.sessionData.user

    // Check enhanced user format first
    if ('effectivePermissions' in user) {
      if (!user.effectivePermissions) return []
      return user.effectivePermissions[resource] || []
    }

    // Fallback to legacy format
    const legacyUser = user as User
    if (!legacyUser.permissions) return []
    return legacyUser.permissions[resource] || []
  }

  /**
   * Get available tenants for the current user (for tenant switching)
   */
  async getAvailableTenants(): Promise<{ primary_tenant_id: string; is_system_user: boolean; tenants: { tenant_id: string; name: string; tenant_type: string; is_primary: boolean; access_type?: string }[] }> {
    try {
      await this.ensureValidToken()
      const response = await this.client.get<ApiResponse<any>>('/auth/available-tenants')
      return response.data.data
    } catch (error: any) {
      console.warn('Failed to fetch available tenants:', error)
      return { primary_tenant_id: '', is_system_user: false, tenants: [] }
    }
  }

  /**
   * Switch tenant context and get new JWT
   */
  async switchTenant(targetTenantId: string): Promise<{ access_token: string; current_tenant_id: string; tenant_name: string; tenant_type: string; ui_profile: string; expires_in: number }> {
    await this.ensureValidToken()
    const response = await this.client.post<ApiResponse<any>>('/auth/switch-tenant', {
      target_tenant_id: targetTenantId
    })
    const data = response.data.data

    // Update stored token and clear cached user so fetchCurrentUser hits the API
    const newToken = data.access_token
    if (newToken) {
      this.setAuthToken(newToken)
      if (this.sessionData) {
        this.sessionData.accessToken = newToken
        this.sessionData.expiresAt = this.getTokenExpiration(newToken)
        this.sessionData.user = null as any // Force fresh fetch with new JWT
      }
      localStorage.removeItem(USER_STORAGE_KEY)
    }

    return data
  }

  /**
   * Get all user sessions
   */
  async getUserSessions(): Promise<UserSession[]> {
    try {
      await this.ensureValidToken()
      const response = await this.client.get<ApiResponse<UserSession[]>>('/auth/sessions')
      return response.data.data
    } catch (error: any) {
      const message = error instanceof Error ? error.message : 'Failed to fetch user sessions'
      throw new Error(message)
    }
  }

  /**
   * Revoke a specific user session
   */
  async revokeSession(sessionId: string): Promise<void> {
    try {
      await this.ensureValidToken()
      await this.client.delete(`/auth/sessions/${sessionId}`)
    } catch (error: any) {
      const message = error instanceof Error ? error.message : 'Failed to revoke session'
      throw new Error(message)
    }
  }

  /**
   * Revoke all user sessions except current
   */
  async revokeAllOtherSessions(): Promise<void> {
    try {
      await this.ensureValidToken()
      await this.client.post('/auth/sessions/revoke-others')
    } catch (error: any) {
      const message = error instanceof Error ? error.message : 'Failed to revoke sessions'
      throw new Error(message)
    }
  }

  /**
   * Check user permissions for authorization endpoints
   */
  async checkAuthorization(resource: string, action: string): Promise<boolean> {
    try {
      await this.ensureValidToken()
      const response = await this.client.post<ApiResponse<{ authorized: boolean }>>('/auth/check', {
        resource,
        action
      })
      return response.data.data.authorized
    } catch (error: any) {
      console.warn('Authorization check failed:', error)
      return false
    }
  }

  /**
   * Get user permissions from server
   */
  async getUserPermissions(): Promise<Permission[]> {
    try {
      // Only ensure valid token if we have session data
      if (this.sessionData?.accessToken) {
        await this.ensureValidToken()
      }
      const response = await this.client.get<ApiResponse<Permission[]>>('/auth/permissions')
      return response.data.data
    } catch (error: any) {
      // Handle 404 and other errors gracefully
      if (error.response?.status === 404) {
        console.log('Permissions endpoint not available (404), using user object permissions')
      } else {
        console.warn('Failed to fetch permissions from server:', error)
      }

      // Fallback to extracting permissions from user's roles if available
      if (this.sessionData?.user?.roles) {
        const allPermissions: Permission[] = []
        this.sessionData.user.roles.forEach(role => {
          if (role.permissions) {
            allPermissions.push(...role.permissions)
          }
        })
        console.log('Using permissions from user roles:', allPermissions.length, 'permissions')
        return allPermissions
      }

      // Return empty array as final fallback
      return []
    }
  }
}

export const authApi = new AuthApiService()