import { defineStore } from 'pinia'
import { ref, computed, readonly } from 'vue'
import { useRouter } from 'vue-router'
import { authApi, type LoginCredentials, type LoginResponse, type User } from '../services/authApi'
import type { BackendRole } from '@/types/roles'
import { toUIProfile } from '@/types/roles'

export const useAuthStore = defineStore('auth', () => {
  const router = useRouter()

  // State
  const user = ref<User | null>(null)
  /** Authority only; never recompute from user.primary_role. Synced on setUser/clearAuth/initialize. */
  const permissions = ref<string[]>([])
  /** Permissions the backend has denied (403). Used by safeCan() to hide/disable after 403. Cleared on logout/setUser. */
  const deniedPermissions = ref<Set<string>>(new Set())
  const accessToken = ref<string | null>(null)
  const refreshToken = ref<string | null>(null)
  const isLoading = ref(false)
  const isInitialized = ref(false)
  const lastError = ref<string | null>(null)

  /** Check permission (exact or resource:*). Empty permission => false. Backend may use different action (e.g. reports:view); we accept common aliases. */
  function can(permission: string): boolean {
    if (!permission) return false
    if (permissions.value.includes(permission)) return true
    const [resource] = permission.split(':')
    if (resource && permissions.value.includes(`${resource}:*`)) return true
    // Backend sometimes sends reports:view; treat as reports:read for UI
    if (permission === 'reports:read' && permissions.value.includes('reports:view')) return true
    return false
  }

  /** Like can(), but returns false if backend has returned 403 for this permission (optional UX: hide/disable after deny). */
  function safeCan(permission: string): boolean {
    if (deniedPermissions.value.has(permission)) return false
    return can(permission)
  }

  /** Call when backend returns 403 and you know the permission (e.g. after createProperty 403 => record403Permission('properties:create')). */
  function record403Permission(permission: string): void {
    const next = new Set(deniedPermissions.value)
    next.add(permission)
    deniedPermissions.value = next
  }

  /** True if the backend has returned 403 for this permission this session. Use for lock overlay: show data when false, lock when true. Cleared on login/setUser so backend permission updates take effect. */
  function isDenied(permission: string): boolean {
    return deniedPermissions.value.has(permission)
  }

  /** Clear denied permissions (e.g. after login or when retrying). */
  function clearDeniedPermissions(): void {
    deniedPermissions.value = new Set()
  }

  /** Set user and sync permissions from user.permissionSlugs; persist user. Clears deniedPermissions. */
  function setUser(newUser: User | null): void {
    user.value = newUser
    const slugs = newUser?.permissionSlugs
    permissions.value = Array.isArray(slugs) ? [...slugs] : []
    deniedPermissions.value = new Set()
    if (newUser) {
      localStorage.setItem('maagi_user_data', JSON.stringify(newUser))
    }
  }

  // Getters
  const isAuthenticated = computed(() => {
    return !!(accessToken.value && user.value) || authApi.isAuthenticated()
  })

  const userFullName = computed(() => {
    if (!user.value) return ''
    return `${user.value.firstName} ${user.value.lastName}`
  })

  const userEmail = computed(() => user.value?.email || '')

  const userRoleName = computed(() => {
    if (!user.value) return ''
    const primary = user.value.primaryRole ?? (user.value as User & { primary_role?: { name?: string } }).primary_role
    return primary?.name ?? user.value.roles?.[0]?.name ?? ''
  })

  // Actions
  async function login(credentials: LoginCredentials, redirectPath?: string): Promise<LoginResponse> {
    isLoading.value = true
    lastError.value = null

    try {
      const response = await authApi.login(credentials)

      // Update store state (setUser syncs permissions and persists user)
      accessToken.value = response.accessToken
      refreshToken.value = response.refreshToken || null
      setUser(response.user)

      authApi.setAuthToken(response.accessToken)

      // Apply pending name update from activation (stored before user had auth)
      try {
        const pendingName = localStorage.getItem('maagi_pending_name')
        if (pendingName) {
          const { email: pendingEmail, firstName, lastName } = JSON.parse(pendingName)
          if (pendingEmail === response.user?.email && (firstName || lastName)) {
            await authApi.updateProfile({ firstName, lastName, first_name: firstName, last_name: lastName } as any)
            localStorage.removeItem('maagi_pending_name')
            // Refresh user data with updated name
            const updated = await authApi.getCurrentUser()
            if (updated) setUser({ ...updated, permissionSlugs: (updated as User).permissionSlugs ?? [] })
          }
        }
      } catch {
        // Non-critical: name update can happen later via profile settings
      }

      // Redirect: use provided path, or default based on user's primary role
      if (redirectPath && redirectPath !== '/login') {
        await router.push(redirectPath)
      } else {
        const primary = response.user?.primaryRole ?? (response.user as User & { primary_role?: { slug?: string; name?: string } })?.primary_role
        const slug = (primary?.slug ?? primary?.name ?? '').toLowerCase()
        const roles: BackendRole[] = response.user?.roles ?? []
        const isRenter =
          slug === 'renter' ||
          slug === 'tenant' ||
          roles.some((r: BackendRole) => r.slug === 'renter' || r.slug === 'tenant' || r.name?.toLowerCase().includes('renter'))
        const isOwner =
          slug === 'property_owner' ||
          roles.some((r: BackendRole) => r.slug === 'property_owner' || (r.name?.toLowerCase().includes('owner') && !r.name?.toLowerCase().includes('agency')))

        if (isRenter) {
          await router.push('/renter-dashboard')
        } else if (isOwner) {
          await router.push('/owner-dashboard')
        } else {
          await router.push('/')
        }
      }

      return response
    } catch (err: unknown) {
      lastError.value = (err as Error)?.message ?? 'Login failed'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function logout(): Promise<void> {
    try {
      await authApi.logout()
    } catch (error: unknown) {
      console.warn('Logout request failed:', error)
    } finally {
      clearAuthState()
    }
  }

  function clearAuthState(): void {
    user.value = null
    permissions.value = []
    deniedPermissions.value = new Set()
    accessToken.value = null
    refreshToken.value = null
    lastError.value = null
  }

  /** Sync store from localStorage after magic-link or token refresh. */
  function setSessionFromStorage(): void {
    const session = authApi.getSession()
    if (session) {
      accessToken.value = session.accessToken
      setUser(session.user)
      refreshToken.value = localStorage.getItem('maagi_refresh_token')
      authApi.setAuthToken(session.accessToken)
    }
  }

  async function initialize(): Promise<void> {
    if (isInitialized.value) return

    isLoading.value = true
    lastError.value = null

    try {
      const session = authApi.getSession()

      if (session) {
        accessToken.value = session.accessToken
        setUser(session.user)
        authApi.setAuthToken(session.accessToken)

        if (authApi.isAuthenticated()) {
          try {
            const currentUser = await authApi.getCurrentUser()
            if (currentUser) {
              const u = currentUser as User
              setUser({
                ...u,
                permissionSlugs: u.permissionSlugs ?? permissions.value,
              })
            }
          } catch (error) {
            console.warn('Failed to refresh user data from API, using stored data:', error)
          }
        } else {
          clearAuthState()
        }
      }
    } catch (error: unknown) {
      console.warn('Failed to initialize auth:', error)
      // Only clear if we can't even get session from localStorage
      const session = authApi.getSession()
      if (!session) {
        clearAuthState()
      }
    } finally {
      isInitialized.value = true
      isLoading.value = false
    }
  }

  return {
    // State (readonly)
    user: readonly(user),
    permissions: readonly(permissions),
    deniedPermissions: readonly(deniedPermissions),
    accessToken: readonly(accessToken),
    refreshToken: readonly(refreshToken),
    isLoading: readonly(isLoading),
    isInitialized: readonly(isInitialized),
    lastError: readonly(lastError),

    // Permission (authority only; use can() for nav/guards/buttons)
    can,
    safeCan,
    isDenied,
    record403Permission,
    clearDeniedPermissions,

    // Getters
    isAuthenticated,
    userFullName,
    userRoleName,
    userEmail,

    // Actions
    login,
    logout,
    initialize,
    clearAuthState,
    setSessionFromStorage,
    setUser,
  }
})
