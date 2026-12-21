import { defineStore } from 'pinia'
import { AGENCY_ADMIN_ROLES } from '@/utils/agencyAdmin'
import { ref, computed, readonly, onUnmounted } from 'vue'
import type {
  User,
  LoginCredentials,
  LoginResponse,
  RegisterRequest,
  UserSession,
  Permission,
  AuthState
} from '@/types/auth'
import type { EnhancedUser } from '@/types/roles'
import { authApi } from '@/services/authApi'
import { convertUserToEnhanced } from '@/services/userContextAdapter'
import { resetSessionExpiredFlag, cancelAllRequests, type MAAGIApiError } from '@/services/apiClient'
import { setLocale } from '@/i18n/enhancedI18n'
import { useTenantStore } from '@/stores/tenant'
import router from '@/router'
import { loadPartyTitles, refreshPartyTitles, resetPartyTitles } from '@/composables/usePartyTitles'

// Token refresh configuration
const TOKEN_CHECK_INTERVAL = 30 * 1000 // Check every 30 seconds
const TOKEN_REFRESH_BUFFER = 10 * 60 * 1000 // Refresh 10 minutes before expiry
const IDLE_TIMEOUT = 10 * 60 * 1000 // Force logout after 10 minutes of inactivity

export const useAuthStore = defineStore('auth', () => {
  // State - Support both legacy User and EnhancedUser formats
  const user = ref<User | EnhancedUser | null>(null)
  const accessToken = ref<string | null>(null)
  const refreshToken = ref<string | null>(null)
  const isLoading = ref(false)
  const isInitialized = ref(false)
  const isInitializing = ref(false) // Lock to prevent concurrent initialization
  const lastError = ref<string | null>(null)
  const sessionExpiresAt = ref<number | null>(null)
  const userSessions = ref<UserSession[]>([])
  const permissions = ref<Permission[]>([])

  // Token refresh timer
  let tokenCheckTimer: ReturnType<typeof setInterval> | null = null
  let visibilityHandler: (() => void) | null = null
  let activityHandler: (() => void) | null = null
  let lastActivityCheck = 0
  let lastUserActivity = Date.now() // Tracks last real user interaction for idle timeout

  // Getters
  const isAuthenticated = computed(() => {
    // Check both store state and API state for robustness
    return !!(accessToken.value && user.value) || authApi.isAuthenticated()
  })
  
  // Enhanced getters to support unified role system
  const userRole = computed(() => {
    if (!user.value) return undefined
    // Check if it's an EnhancedUser with primaryRole
    if ('primaryRole' in user.value && user.value.primaryRole) {
      return user.value.primaryRole.slug
    }
    // Fall back to legacy userType
    return (user.value as User).userType
  })
  
  const primaryRole = computed(() => {
    if (!user.value) return undefined
    if ('primaryRole' in user.value) {
      return user.value.primaryRole
    }
    return undefined
  })
  
  const tenantId = computed(() => user.value?.tenantId)
  
  const userFullName = computed(() => {
    if (!user.value) return ''
    // Check for enhanced user format first
    if ('fullName' in user.value && user.value.fullName) {
      return user.value.fullName
    }
    return `${user.value.firstName} ${user.value.lastName}`
  })
  
  const userPermissions = computed(() => {
    if (!user.value) return {}
    // Check for enhanced user format
    if ('effectivePermissions' in user.value) {
      return user.value.effectivePermissions
    }
    // Fall back to legacy permissions
    return (user.value as User).permissions || {}
  })
  
  const userRoles = computed(() => {
    return user.value?.roles || []
  })
  
  const isSessionExpired = computed(() => {
    if (!sessionExpiresAt.value) return false
    return Date.now() >= sessionExpiresAt.value
  })
  
  const timeUntilExpiry = computed(() => {
    if (!sessionExpiresAt.value) return 0
    return Math.max(0, sessionExpiresAt.value - Date.now())
  })
  
  // Enhanced user type checking based on unified role system
  const isEnhancedUser = computed(() => {
    return !!(user.value && 'primaryRole' in user.value)
  })

  // Platform admin computed property - for cross-tenant access
  const isPlatformAdmin = computed(() => {
    if (!user.value) return false
    // Check enhanced user format first
    if ('isPlatformAdmin' in user.value) {
      return user.value.isPlatformAdmin === true
    }
    return false
  })

  // Role slugs for quick role checking
  const roleSlugs = computed(() => {
    if (!user.value) return []
    if ('roleSlugs' in user.value && Array.isArray(user.value.roleSlugs)) {
      return user.value.roleSlugs
    }
    // Fallback: extract from roles
    return (user.value.roles || []).map(role =>
      typeof role === 'string' ? role : (role as any).slug || role.name.toLowerCase().replace(/\s+/g, '_')
    )
  })
  
  const organizationType = computed(() => {
    if (!user.value) return undefined
    if ('organizationContext' in user.value) {
      return user.value.organizationContext.organizationType
    }
    return undefined
  })
  
  const uiProfile = computed(() => {
    if (!user.value) return undefined

    // After a tenant switch, the JWT carries the correct ui_profile for the
    // switched-to tenant. The /users/me response still returns the HOME tenant's
    // role, so we must read from the JWT when in a switched context.
    const token = accessToken.value || localStorage.getItem('maagi_access_token') || localStorage.getItem('token')
    if (token) {
      try {
        const payload = JSON.parse(atob(token.split('.')[1]))
        // If primary_tenant_id differs from current tenant_id, we're switched —
        // use the JWT's ui_profile which reflects the membership role.
        if (payload.ui_profile && payload.primary_tenant_id && payload.current_tenant_id &&
            payload.primary_tenant_id !== payload.current_tenant_id) {
          const jwtProfile = payload.ui_profile.toUpperCase().replace(/-/g, '_')
          if (import.meta.env.DEV) {
            console.log('🔀 Using JWT ui_profile (switched tenant):', jwtProfile)
          }
          return jwtProfile
        }
      } catch {
        // JWT parsing failed — fall through to user object
      }
    }

    // Check enhanced user format first
    if ('primaryRole' in user.value && user.value.primaryRole) {
      const profile = user.value.primaryRole.uiProfile
      // Normalize to uppercase with underscores for consistency
      if (profile) {
        return profile.toUpperCase().replace(/-/g, '_')
      }
      return profile
    }

    // Fallback: detect UI profile from roles for users without primaryRole
    const userRoles = user.value.roles || []
    const isSystemAdmin = userRoles.some(role => {
      const roleName = typeof role === 'string' ? role : role.name
      return roleName === 'Platform Administrator' ||
             roleName === 'platform_administrator' ||
             roleName === 'System Admin' ||
             roleName === 'System Administrator' ||
             roleName === 'admin' ||
             roleName === 'system_admin'
    })

    if (isSystemAdmin) {
      if (import.meta.env.DEV) {
        console.log('🎯 Using fallback admin detection: ADMIN_DASHBOARD')
      }
      return 'ADMIN_DASHBOARD'
    }

    // Add other role-based UI profile detection as needed
    const isFinancialManager = userRoles.some(role => {
      const roleName = typeof role === 'string' ? role : role.name
      return roleName === 'Finance Manager' ||
             roleName === 'Financial Manager' ||
             roleName === 'finance_manager'
    })

    if (isFinancialManager) {
      return 'FINANCIAL_DASHBOARD'
    }

    const isPropertyManager = userRoles.some(role => {
      const roleName = typeof role === 'string' ? role : role.name
      return roleName === 'Property Manager' ||
             roleName === 'Agency Property Manager' ||
             roleName === 'property_manager' ||
             roleName === 'Leasing Agent' ||
             roleName === 'leasing_agent' ||
             roleName === 'Leasing Coordinator' ||
             roleName === 'leasing_coordinator' ||
             roleName === 'Assistant Property Manager' ||
             roleName === 'assistant_property_manager'
    })

    if (isPropertyManager) {
      return 'PROPERTY_DASHBOARD'
    }

    const isAgencyAdmin = userRoles.some(role => {
      const roleName = typeof role === 'string' ? role : role.name
      // Agency administration: admin or owner (src/utils/agencyAdmin.ts)
      return AGENCY_ADMIN_ROLES.includes(roleName)
    })

    if (isAgencyAdmin) {
      if (import.meta.env.DEV) {
        console.log('🎯 Using agency admin/owner detection: AGENCY_DASHBOARD')
      }
      return 'AGENCY_DASHBOARD'
    }

    if (import.meta.env.DEV) {
      console.log('⚠️ No UI profile detected, returning undefined')
    }
    return undefined
  })

  // Actions
  async function login(credentials: LoginCredentials): Promise<LoginResponse> {
    isLoading.value = true
    lastError.value = null

    try {
      const response = await authApi.login(credentials)

      // Reset the session expired flag since we're successfully logging in
      resetSessionExpiredFlag()

      // Update store state
      accessToken.value = response.accessToken
      refreshToken.value = response.refreshToken || null
      // Convert user data to enhanced format for consistent camelCase properties
      user.value = convertUserToEnhanced(response.user as User)

      // Apply the user's preferred language immediately after login
      const preferredLang = (response.user as any)?.preferred_language ||
        (response.user as any)?.preferredLanguage ||
        (user.value as any)?.preferredLanguage
      if (preferredLang && ['en', 'fr'].includes(preferredLang)) {
        setLocale(preferredLang as 'en' | 'fr')
      }

      // Set tenant name directly from login response (bypasses conversion chain)
      if (response.tenantName) {
        const tenantStore = useTenantStore()
        tenantStore.setTenantNameFromLogin(response.tenantName, user.value?.tenantId)
      }

      // Calculate session expiry
      if (response.expiresIn) {
        sessionExpiresAt.value = Date.now() + (response.expiresIn * 1000)
      }

      // Load user permissions (don't let this fail the login)
      try {
        await loadUserPermissions()
      } catch (error) {
        console.warn('Permission loading failed during login, continuing anyway:', error)
      }

      // Whether names carry their title is the agency's choice (not awaited)
      void refreshPartyTitles()

      // Reset idle timer and start the proactive token refresh timer
      lastUserActivity = Date.now()
      startTokenRefreshTimer()

      return response
    } catch (error: any) {
      lastError.value = error.message || 'Login failed'
      throw error
    } finally {
      isLoading.value = false
    }
  }

  async function register(userData: RegisterRequest): Promise<LoginResponse> {
    isLoading.value = true
    lastError.value = null

    try {
      const response = await authApi.register(userData)

      // Update store state
      accessToken.value = response.accessToken
      refreshToken.value = response.refreshToken || null
      // Convert user data to enhanced format for consistent camelCase properties
      user.value = convertUserToEnhanced(response.user as User)
      
      // Calculate session expiry
      if (response.expiresIn) {
        sessionExpiresAt.value = Date.now() + (response.expiresIn * 1000)
      }
      
      // Load user permissions (don't let this fail the login)
      try {
        await loadUserPermissions()
      } catch (error) {
        console.warn('Permission loading failed during login, continuing anyway:', error)
      }

      // Whether names carry their title is the agency's choice (not awaited)
      void refreshPartyTitles()

      // Reset idle timer and start the proactive token refresh timer
      lastUserActivity = Date.now()
      startTokenRefreshTimer()

      return response
    } catch (error: any) {
      lastError.value = error.message || 'Registration failed'
      throw error
    } finally {
      isLoading.value = false
    }
  }

  async function logout(): Promise<void> {
    // Stop the token refresh timer immediately so no new requests are scheduled.
    stopTokenRefreshTimer()

    // Cancel all in-flight API requests (e.g. polling /conversations) so they do not
    // continue after the user has logged out and do not block the UI thread.
    cancelAllRequests()

    // Optimistic logout: clear local state and redirect right away so the user is
    // never kept waiting.  The server-side invalidation call runs in the background
    // and its result is intentionally ignored — the server already handles expired
    // tokens gracefully.
    clearAuthState()
    authApi.clearAuthToken()

    if (window.location.pathname !== '/login') {
      router.push('/login')
    }

    // Fire-and-forget: notify the backend without blocking the UX.
    authApi.logout().catch(() => {
      // Errors are already logged inside authApi.logout(); nothing more to do here.
    })
  }
  
  function clearAuthState(): void {
    resetPartyTitles()
    user.value = null
    accessToken.value = null
    refreshToken.value = null
    sessionExpiresAt.value = null
    permissions.value = []
    userSessions.value = []
    lastError.value = null
    localStorage.removeItem('maagi_tenant_name')
  }

  async function initialize(): Promise<void> {
    // Already initialized, skip
    if (isInitialized.value) return

    // Prevent concurrent initialization - wait if another initialization is in progress
    if (isInitializing.value) {
      // Wait for existing initialization to complete (max 5 seconds)
      const maxWait = 5000
      const startTime = Date.now()
      while (isInitializing.value && Date.now() - startTime < maxWait) {
        await new Promise(resolve => setTimeout(resolve, 50))
      }
      return
    }

    isInitializing.value = true
    isLoading.value = true
    lastError.value = null

    try {
      // Check if there's an active session
      const session = authApi.getSession()

      if (session) {
        accessToken.value = session.accessToken
        refreshToken.value = session.refreshToken || null
        user.value = session.user
        sessionExpiresAt.value = session.expiresAt

        // Verify session is still valid
        if (authApi.isAuthenticated()) {
          // Try to get fresh user data with retry
          let retries = 2
          let lastError: any = null

          while (retries > 0) {
            try {
              user.value = await authApi.getCurrentUser()
              applyUserLocale() // honor the account's language on reload
              try {
                await loadUserPermissions()
              } catch (permError) {
                console.warn('Permission loading failed during initialization:', permError)
                // Continue anyway - permissions failure shouldn't clear session
              }
              void loadPartyTitles()
              break // Success, exit retry loop
            } catch (error: any) {
              lastError = error
              retries--
              if (retries > 0) {
                console.warn(`Failed to refresh user data, retrying... (${retries} attempts left)`)
                await new Promise(resolve => setTimeout(resolve, 500))
              }
            }
          }

          // Only clear state if ALL retries failed AND it's an auth error
          if (retries === 0 && lastError) {
            const isAuthError = lastError.status === 401 || lastError.status === 403
            if (isAuthError) {
              console.warn('Auth error after retries, clearing session:', lastError)
              forceLogout('Your session has expired. Please log in again.')
              return // Exit early, forceLogout will handle redirect
            } else {
              // Network or other error - keep existing session data
              console.warn('Non-auth error during initialization, keeping session:', lastError)
              // Still start the timer for existing session
              startTokenRefreshTimer()
            }
          } else {
            // Success - start the token refresh timer
            startTokenRefreshTimer()
          }
        } else {
          clearAuthState()
        }
      }
    } catch (error: any) {
      console.warn('Failed to initialize auth:', error)
      // Only clear on auth errors, not network errors
      if (error.status === 401 || error.status === 403) {
        forceLogout('Your session has expired. Please log in again.')
        return // Exit early
      }
    } finally {
      isInitialized.value = true
      isInitializing.value = false
      isLoading.value = false
    }
  }

  // Permission and role checking
  function hasPermission(resource: string, action: string): boolean {
    return authApi.hasPermission(resource, action)
  }
  
  function hasRole(...roleNames: string[]): boolean {
    return authApi.hasRole(...roleNames)
  }
  
  function getPermissions(resource: string): string[] {
    return authApi.getPermissions(resource)
  }
  
  async function loadUserPermissions(): Promise<void> {
    // Skip permissions loading for now since the API doesn't exist
    permissions.value = []
    return
  }

  async function updateProfile(profileData: Partial<User>): Promise<User> {
    isLoading.value = true
    lastError.value = null
    
    try {
      const updatedUser = await authApi.updateProfile(profileData)
      user.value = updatedUser
      return updatedUser
    } catch (error: any) {
      lastError.value = error.message || 'Failed to update profile'
      throw error
    } finally {
      isLoading.value = false
    }
  }

  // Apply the logged-in user's own language preference to the UI. Called after
  // loading the user (login + reload) so the account choice wins over the stale
  // localStorage value. Precedence: user preference > (tenant/country-pack default
  // seeded into the account) > app default.
  function applyUserLocale(): void {
    const lang = (user.value as any)?.preferredLanguage
    if (lang === 'en' || lang === 'fr') setLocale(lang)
  }

  // User-chosen UI language. Applies immediately, then persists to the account
  // (PUT /users/profile) so the choice sticks across reloads, logins, and devices.
  async function setPreferredLanguage(lang: 'en' | 'fr'): Promise<void> {
    setLocale(lang)
    if (!user.value) return // not logged in — session-only, nothing to persist
    try {
      await authApi.updateProfile({ preferred_language: lang } as any)
      ;(user.value as any).preferredLanguage = lang
    } catch (e) {
      console.warn('Failed to persist language preference:', e)
    }
  }
  
  async function refreshTokenAction(): Promise<void> {
    try {
      const tokenResponse = await authApi.refreshToken()
      accessToken.value = tokenResponse.accessToken
      if (tokenResponse.refreshToken) {
        refreshToken.value = tokenResponse.refreshToken
      }
      // Update session expiry after successful refresh
      if (accessToken.value) {
        try {
          const payload = JSON.parse(atob(accessToken.value.split('.')[1]))
          sessionExpiresAt.value = payload.exp * 1000
        } catch {
          sessionExpiresAt.value = Date.now() + (60 * 60 * 1000) // Default 1 hour
        }
      }
    } catch (error: any) {
      console.error('Failed to refresh token:', error)
      clearAuthState()
      throw error
    }
  }

  /**
   * Proactive token refresh - checks if token needs refresh and refreshes before expiry.
   * Respects idle timeout: if the user has been inactive for IDLE_TIMEOUT, force logout
   * instead of silently refreshing the token (which would keep sessions open forever).
   */
  async function checkAndRefreshToken(): Promise<void> {
    if (!accessToken.value || !sessionExpiresAt.value) {
      return
    }

    // Check idle timeout — if no user interaction for IDLE_TIMEOUT, force logout
    const idleTime = Date.now() - lastUserActivity
    if (idleTime >= IDLE_TIMEOUT) {
      console.warn(`🔒 User idle for ${Math.round(idleTime / 60000)} minutes, forcing logout`)
      forceLogout('Your session has expired due to inactivity. Please log in again.')
      return
    }

    const timeUntilExpiry = sessionExpiresAt.value - Date.now()

    if (timeUntilExpiry <= TOKEN_REFRESH_BUFFER && timeUntilExpiry > 0) {
      try {
        await refreshTokenAction()
      } catch (error) {
        console.error('Proactive token refresh failed:', error)
        forceLogout('Session expired. Please log in again.')
      }
    } else if (timeUntilExpiry <= 0) {
      forceLogout('Your session has expired. Please log in again.')
    }
  }

  /**
   * Force logout and redirect to login page
   * Used when token refresh fails or token is already expired
   */
  function forceLogout(message?: string): void {
    // Force logout — clear state and redirect

    // Clear all auth state
    clearAuthState()
    authApi.clearAuthToken()

    // Stop the token check timer
    stopTokenRefreshTimer()

    // Don't redirect to login if the current route is a guest page (requiresAuth: false).
    // Guest pages like invitation accept forms work without authentication, so a stale
    // session cleanup should not hijack the user away from them.
    const currentRoute = router.currentRoute.value
    if (currentRoute?.meta?.requiresAuth === false) {
      return
    }

    // Store message for login page to display
    if (message) {
      sessionStorage.setItem('login_message', message)
    }

    // Force navigation to login
    // Use window.location for a full page reload to ensure clean state
    if (window.location.pathname !== '/login') {
      window.location.href = '/login'
    }
  }

  /**
   * Start the token refresh timer
   * This should be called after successful login or session restoration
   */
  function startTokenRefreshTimer(): void {
    // Clear any existing timer
    stopTokenRefreshTimer()

    // Don't start if not authenticated
    if (!accessToken.value) {
      return
    }

    // Check immediately, then periodically
    checkAndRefreshToken()

    // Then check periodically
    tokenCheckTimer = setInterval(() => {
      checkAndRefreshToken()
    }, TOKEN_CHECK_INTERVAL)

    // Also check when user returns to the tab (visibility change)
    visibilityHandler = () => {
      if (document.visibilityState === 'visible') {
        checkAndRefreshToken()
      }
    }
    document.addEventListener('visibilitychange', visibilityHandler)

    // Track user activity for idle timeout and throttled token refresh checks
    activityHandler = () => {
      const now = Date.now()
      // Always update last activity timestamp for idle detection
      lastUserActivity = now
      // Throttle token refresh checks to once per 30s
      if (now - lastActivityCheck < 30000) return
      lastActivityCheck = now
      checkAndRefreshToken()
    }
    document.addEventListener('click', activityHandler, { passive: true })
    document.addEventListener('keydown', activityHandler, { passive: true })
    document.addEventListener('scroll', activityHandler, { passive: true })
    document.addEventListener('touchstart', activityHandler, { passive: true })
  }

  /**
   * Stop the token refresh timer
   */
  function stopTokenRefreshTimer(): void {
    if (tokenCheckTimer) {
      clearInterval(tokenCheckTimer)
      tokenCheckTimer = null
    }
    if (visibilityHandler) {
      document.removeEventListener('visibilitychange', visibilityHandler)
      visibilityHandler = null
    }
    if (activityHandler) {
      document.removeEventListener('click', activityHandler)
      document.removeEventListener('keydown', activityHandler)
      document.removeEventListener('scroll', activityHandler)
      document.removeEventListener('touchstart', activityHandler)
      activityHandler = null
    }
  }
  
  async function changePassword(currentPassword: string, newPassword: string): Promise<void> {
    isLoading.value = true
    lastError.value = null
    
    try {
      await authApi.changePassword(currentPassword, newPassword)
    } catch (error: any) {
      lastError.value = error.message || 'Failed to change password'
      throw error
    } finally {
      isLoading.value = false
    }
  }
  
  async function loadUserSessions(): Promise<void> {
    try {
      userSessions.value = await authApi.getUserSessions()
    } catch (error: any) {
      console.warn('Failed to load user sessions:', error)
      userSessions.value = []
    }
  }
  
  async function revokeSession(sessionId: string): Promise<void> {
    try {
      await authApi.revokeSession(sessionId)
      userSessions.value = userSessions.value.filter(s => s.id !== sessionId)
    } catch (error: any) {
      console.error('Failed to revoke session:', error)
      throw error
    }
  }
  
  async function revokeAllOtherSessions(): Promise<void> {
    try {
      await authApi.revokeAllOtherSessions()
      await loadUserSessions() // Refresh the list
    } catch (error: any) {
      console.error('Failed to revoke other sessions:', error)
      throw error
    }
  }
  
  async function checkAuthorization(resource: string, action: string): Promise<boolean> {
    try {
      return await authApi.checkAuthorization(resource, action)
    } catch (error: any) {
      console.warn('Authorization check failed:', error)
      return false
    }
  }

  // Legacy compatibility methods
  function isAdmin(): boolean {
    // Enhanced role checking first
    if (isEnhancedUser.value && user.value && 'primaryRole' in user.value) {
      const role = user.value.primaryRole.slug
      return role === 'system_admin' || role === 'admin'
    }
    // Legacy fallback
    return hasRole('System Administrator', 'admin') || (user.value as User)?.userType === 'system_admin'
  }
  
  // New helper methods for unified role system
  function isAgencyUser(): boolean {
    if (isEnhancedUser.value && user.value && 'primaryRole' in user.value) {
      return user.value.primaryRole.category === 'agency'
    }
    // Legacy fallback
    const legacyUser = user.value as User
    return legacyUser?.userType === 'agency_admin' || 
           legacyUser?.userType === 'property_manager' ||
           legacyUser?.userType === 'finance_manager'
  }
  
  function isExternalUser(): boolean {
    if (isEnhancedUser.value && user.value && 'primaryRole' in user.value) {
      return user.value.primaryRole.category === 'external'
    }
    // Legacy fallback
    const legacyUser = user.value as User
    return legacyUser?.userType === 'owner' || legacyUser?.userType === 'renter'
  }

  // Expose the current user getter for compatibility
  const token = computed(() => accessToken.value)

  // Legacy fetchCurrentUser method for compatibility
  async function fetchCurrentUser(): Promise<void> {
    try {
      user.value = await authApi.getCurrentUser()
      applyUserLocale()
      await loadUserPermissions()
      void loadPartyTitles()
    } catch (error: any) {
      throw error
    }
  }

  // Set demo credentials for demo login
  function setDemoCredentials(demoUser: User, token: string): void {
    accessToken.value = token
    user.value = demoUser
    sessionExpiresAt.value = Date.now() + (24 * 60 * 60 * 1000) // 24 hours
    localStorage.setItem('token', token)
    localStorage.setItem('maagi_access_token', token)
    localStorage.setItem('maagi_user_data', JSON.stringify(demoUser))
  }

  /**
   * Initialize auth state from wizard signup completion
   * Sets both access and refresh tokens, user data, and session expiry
   * Synchronizes both Pinia store state AND authApi sessionData
   */
  function initializeFromWizardSignup(userData: User | EnhancedUser, accessTokenValue: string, refreshTokenValue?: string, expiresInSeconds?: number): void {
    console.log('🎯 initializeFromWizardSignup called', {
      hasUser: !!userData,
      userEmail: userData.email,
      hasAccessToken: !!accessTokenValue,
      hasRefreshToken: !!refreshTokenValue,
      expiresIn: expiresInSeconds
    })

    accessToken.value = accessTokenValue
    refreshToken.value = refreshTokenValue || null

    // Always convert user data to enhanced format
    // This ensures consistent camelCase properties (e.g., primaryRole.uiProfile)
    // regardless of whether the API returns snake_case or camelCase
    // The convertUserToEnhanced function handles both formats gracefully
    const enhancedUserData = convertUserToEnhanced(userData as User)
    user.value = enhancedUserData

    // Calculate session expiry from expiresIn or default to token expiration
    if (expiresInSeconds) {
      sessionExpiresAt.value = Date.now() + (expiresInSeconds * 1000)
    } else {
      // Parse JWT to get expiration
      try {
        const payload = JSON.parse(atob(accessTokenValue.split('.')[1]))
        sessionExpiresAt.value = payload.exp * 1000
      } catch {
        sessionExpiresAt.value = Date.now() + (60 * 60 * 1000) // Default 1 hour
      }
    }

    // CRITICAL: Update authApi sessionData so authApi.isAuthenticated() returns true
    // This prevents route guards from redirecting to login after wizard signup
    authApi.updateSession(enhancedUserData, accessTokenValue, refreshTokenValue)

    // Mark auth as initialized to prevent route guards from calling initialize() again
    isInitialized.value = true

    // Reset idle timer and start the proactive token refresh timer
    lastUserActivity = Date.now()
    startTokenRefreshTimer()

    console.log('✅ Auth store initialized from wizard signup', {
      isAuthenticated: isAuthenticated.value,
      authApiAuthenticated: authApi.isAuthenticated(),
      userEmail: userData.email,
      isInitialized: isInitialized.value
    })
  }

  return {
    // State (readonly)
    user: readonly(user),
    accessToken: readonly(accessToken),
    refreshToken: readonly(refreshToken),
    token, // Legacy compatibility
    isLoading: readonly(isLoading),
    isInitialized: readonly(isInitialized),
    lastError: readonly(lastError),
    sessionExpiresAt: readonly(sessionExpiresAt),
    userSessions: readonly(userSessions),
    permissions: readonly(permissions),
    
    // Enhanced Getters
    isAuthenticated,
    userRole,
    primaryRole,
    tenantId,
    userFullName,
    userPermissions,
    userRoles,
    isSessionExpired,
    timeUntilExpiry,
    
    // Enhanced user type helpers
    isEnhancedUser,
    organizationType,
    uiProfile,
    isPlatformAdmin,
    roleSlugs,
    
    // Actions
    login,
    register,
    logout,
    initialize,
    hasPermission,
    hasRole,
    getPermissions,
    updateProfile,
    setPreferredLanguage,
    refreshTokenAction,
    changePassword,
    loadUserSessions,
    revokeSession,
    revokeAllOtherSessions,
    checkAuthorization,
    loadUserPermissions,
    clearAuthState,
    
    // Legacy compatibility
    isAdmin,
    fetchCurrentUser,
    
    // Enhanced role checking
    isAgencyUser,
    isExternalUser,

    // Demo functionality
    setDemoCredentials,

    // Wizard signup initialization
    initializeFromWizardSignup,

    // Token refresh management
    startTokenRefreshTimer,
    stopTokenRefreshTimer,
    forceLogout,
    checkAndRefreshToken
  }
})