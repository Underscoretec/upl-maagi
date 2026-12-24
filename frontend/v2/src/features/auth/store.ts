import { computed, shallowRef } from 'vue'
import { defineStore } from 'pinia'

import type { Locale } from '@/i18n'
import { isApiError } from '@/lib/api'
import * as authApi from './api'
import { hasPermission } from './permissions'
import { hasAgencyAdminRole } from './roles'
import type { ApiAuthResponse, ApiAuthUser, ApiTenantOption, LoginCredentials } from './types'
import { HOME_ROUTE, normalizeProfile, type UIProfile } from './workspace'

/**
 * Session rules (docs/DEVELOPMENT_GUIDE.md §11):
 * - The access token lives in memory only.
 * - The refresh token lives in localStorage under this key until the backend
 *   can set it as an httpOnly cookie. It rotates on every refresh.
 * - Only this store and the API client touch tokens.
 */
export const REFRESH_TOKEN_KEY = 'maagi.refresh'

/** The signed-in person, normalised from the login and refresh responses. */
export interface SessionUser {
  id?: string
  email: string
  fullName: string
  agencyId?: string
  agencyName?: string
  profile: UIProfile | null
  role: { name: string; slug: string } | null
  permissions: string[]
  /** Slug and name of every role held. */
  roles: string[]
  preferredLanguage?: string
}

export type LoginOutcome =
  { status: 'signed_in' } | { status: 'select_agency'; agencies: ApiTenantOption[] }

/** Why the session ended: decides where the router sends the user. */
export type SignOutReason = 'logout' | 'expired'

function toSessionUser(u: ApiAuthUser, previous: SessionUser | null): SessionUser {
  const roles = [u.primary_role, ...(u.roles ?? [])].filter((r) => r != null)
  const permissions = new Set(roles.flatMap((r) => r.permissions ?? []).map((p) => p.slug))
  const sameAgency = previous?.agencyId === u.tenant_id
  return {
    id: u.id,
    email: u.email,
    fullName: [u.first_name, u.last_name].filter(Boolean).join(' ') || u.email,
    agencyId: u.tenant_id,
    // The refresh response has no tenant_name: keep the one login gave us.
    agencyName: u.tenant_name || (sameAgency ? previous?.agencyName : undefined),
    profile: normalizeProfile(u.ui_profile ?? u.primary_role?.ui_profile),
    role: u.primary_role ? { name: u.primary_role.name, slug: u.primary_role.slug } : null,
    permissions: [...permissions],
    roles: [...new Set(roles.flatMap((r) => [r.slug, r.name]))],
    preferredLanguage: u.preferred_language,
  }
}

function readRefreshToken(): string | null {
  try {
    return localStorage.getItem(REFRESH_TOKEN_KEY)
  } catch {
    return null
  }
}

function parseAgencies(details: unknown): ApiTenantOption[] {
  const tenants = (details as { tenants?: unknown } | null)?.tenants
  return Array.isArray(tenants)
    ? tenants.filter((t): t is ApiTenantOption => typeof t?.tenant_id === 'string')
    : []
}

/** Only one tab refreshes at a time: the refresh token rotates, so a second tab would use a dead one. */
function withRefreshLock<T>(fn: () => Promise<T>): Promise<T> {
  const locks = typeof navigator !== 'undefined' ? navigator.locks : undefined
  return locks?.request ? locks.request('maagi.refresh', fn) : fn()
}

export const useAuthStore = defineStore('auth', () => {
  const accessToken = shallowRef<string | null>(null)
  const user = shallowRef<SessionUser | null>(null)
  const signOutReason = shallowRef<SignOutReason | null>(null)

  let refreshTimer: ReturnType<typeof setTimeout> | undefined
  let refreshing: Promise<boolean> | null = null
  let restoring: Promise<void> | null = null

  const isAuthenticated = computed(() => accessToken.value !== null && user.value !== null)
  const profile = computed(() => user.value?.profile ?? null)
  /** Route name of the user's landing page, or null if their profile is unknown. */
  const homeRouteName = computed(() => (profile.value ? HOME_ROUTE[profile.value] : null))

  /** Agency administrator or owner. */
  const isAgencyAdmin = computed(() => hasAgencyAdminRole(user.value?.roles ?? []))

  /** Whether the user holds a permission ("resource:action", wildcards understood). */
  function can(permission: string): boolean {
    return hasPermission(user.value?.permissions ?? [], permission)
  }

  function scheduleRefresh(expiresIn: number) {
    clearTimeout(refreshTimer)
    if (!expiresIn) return
    // Renew at 80% of the token's life so requests rarely meet a 401.
    refreshTimer = setTimeout(() => void refresh(), Math.max(expiresIn * 800, 10_000))
  }

  /** The account's language, waiting for the router to show the page in it. */
  let languageDue: Locale | null = null

  function setSession(response: ApiAuthResponse) {
    // Only when a session starts (sign-in, reload): a token renewal must not
    // move someone who is in the middle of a page.
    const preferred = response.user.preferred_language
    if (!user.value && preferred !== undefined) languageDue = preferred === 'fr' ? 'fr' : 'en'
    accessToken.value = response.access_token
    user.value = toSessionUser(response.user, user.value)
    signOutReason.value = null
    if (response.refresh_token) localStorage.setItem(REFRESH_TOKEN_KEY, response.refresh_token)
    scheduleRefresh(response.expires_in)
  }

  function clearSession(reason: SignOutReason) {
    clearTimeout(refreshTimer)
    // Set the reason first: the router watcher reads it when isAuthenticated flips.
    if (isAuthenticated.value) signOutReason.value = reason
    accessToken.value = null
    user.value = null
    try {
      localStorage.removeItem(REFRESH_TOKEN_KEY)
    } catch {
      // Storage unavailable: nothing to remove.
    }
  }

  /** The language to show this new session in, once. No preference means English. */
  function takeLanguage(): Locale | null {
    const language = languageDue
    languageDue = null
    return language
  }

  async function login(credentials: LoginCredentials): Promise<LoginOutcome> {
    try {
      setSession(await authApi.login(credentials))
      return { status: 'signed_in' }
    } catch (error) {
      if (isApiError(error) && error.code === 'tenant_selection_required') {
        return { status: 'select_agency', agencies: parseAgencies(error.details) }
      }
      throw error
    }
  }

  async function doRefresh(): Promise<boolean> {
    const token = readRefreshToken()
    if (!token) {
      clearSession('expired')
      return false
    }
    try {
      setSession(await authApi.refresh(token))
      return true
    } catch (error) {
      if (!isApiError(error) || error.status === 0 || error.status >= 500) {
        return false // Offline or server trouble: keep the session, try again later.
      }
      // Without Web Locks another tab may have rotated the token meanwhile: try its new one.
      const latest = readRefreshToken()
      if (latest && latest !== token) {
        try {
          setSession(await authApi.refresh(latest))
          return true
        } catch {
          // Fall through: the session is over.
        }
      }
      clearSession('expired')
      return false
    }
  }

  /** Renew the access token. Concurrent callers share one request. */
  function refresh(): Promise<boolean> {
    refreshing ??= withRefreshLock(doRefresh).finally(() => {
      refreshing = null
    })
    return refreshing
  }

  /** Restore the session on app start; runs once, later calls wait for it. */
  function restore(): Promise<void> {
    restoring ??= (async () => {
      if (readRefreshToken()) await refresh()
    })()
    return restoring
  }

  async function logout() {
    const token = readRefreshToken()
    try {
      if (token && accessToken.value) await authApi.logout(token)
    } catch {
      // Signing out locally matters more than telling the server.
    } finally {
      clearSession('logout')
    }
  }

  /**
   * Start a session from tokens another flow returned (accepting an
   * invitation). That response carries no roles or profile, so the store asks
   * for a full session with the refresh token. False when that fails: the
   * account exists, the person signs in normally.
   */
  async function startSession(refreshToken: string): Promise<boolean> {
    try {
      localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken)
    } catch {
      return false
    }
    return refresh()
  }

  /** The person changed their own details (account dialog): show them at once. */
  function updateUser(patch: Partial<Pick<SessionUser, 'fullName' | 'preferredLanguage'>>) {
    if (user.value) user.value = { ...user.value, ...patch }
  }

  /** The refresh response has no agency name: the workspace fills it in. */
  function setAgencyName(name: string) {
    if (user.value && name) user.value = { ...user.value, agencyName: name }
  }

  /** The session ended outside this tab's control (refresh failed, another tab signed out). */
  function endSession(reason: SignOutReason) {
    clearSession(reason)
  }

  return {
    accessToken,
    user,
    signOutReason,
    isAuthenticated,
    profile,
    homeRouteName,
    can,
    isAgencyAdmin,
    takeLanguage,
    login,
    refresh,
    restore,
    logout,
    startSession,
    endSession,
    setAgencyName,
    updateUser,
  }
})
