import { computed } from 'vue'
import { useAuthStore } from '@/stores/auth'
import type { UIProfile } from '@/types/roles'
import { UI_PROFILES, toUIProfile } from '@/types/roles'

/**
 * Canonical role slugs (as per Phase 1 decisions)
 */
export const CANONICAL_ROLES = {
  // Agency roles
  AGENCY_ADMIN: 'agency_admin',
  AGENCY_OWNER: 'agency_owner',
  AGENCY_MANAGER: 'agency_manager',
  PROPERTY_MANAGER: 'property_manager',
  FINANCE_MANAGER: 'finance_manager',
  MAINTENANCE_COORDINATOR: 'maintenance_coordinator',
  LEASING_AGENT: 'leasing_agent',
  PROPERTY_AGENT: 'property_agent',
  
  // External roles
  PROPERTY_OWNER: 'property_owner',
  RENTER: 'renter',
  TENANT: 'renter', // Alias – backend may send 'tenant'
  
  // System roles
  PLATFORM_ADMIN: 'platform_admin',
  SYSTEM_ADMIN: 'system_admin',
} as const

/**
 * Agency role slugs (for route guards and isAgencyRole)
 */
export const AGENCY_ROLES = [
  CANONICAL_ROLES.AGENCY_ADMIN,
  CANONICAL_ROLES.AGENCY_OWNER,
  CANONICAL_ROLES.AGENCY_MANAGER,
  CANONICAL_ROLES.PROPERTY_MANAGER,
  CANONICAL_ROLES.FINANCE_MANAGER,
  CANONICAL_ROLES.MAINTENANCE_COORDINATOR,
  CANONICAL_ROLES.LEASING_AGENT,
  CANONICAL_ROLES.PROPERTY_AGENT,
] as const

/**
 * Domain access levels
 */
export type AccessLevel = 'FULL' | 'READ' | 'NONE' | 'OWN' | 'ASSIGNED'

/**
 * Domain definitions for access control.
 * Closed set: use only these values for canAccess(domain, level).
 */
export const DOMAINS = {
  DASHBOARD: 'dashboard',
  PROPERTIES: 'properties',
  OWNERS: 'owners',
  RENTERS: 'renters',
  PROSPECTS: 'prospects',
  LEASES: 'leases',
  MAINTENANCE: 'maintenance',
  FINANCE: 'finance',
  DOCUMENTS: 'documents',
  SCHEDULES: 'schedules',
  SALES: 'sales',
  TEAM: 'team',
  SETTINGS: 'settings',
  /** Property tax (finance sub-domain); gates Property tax nav item. */
  TAX: 'tax',
  /** Agency operations overview tab (all agency roles). */
  AGENCY_OPERATIONS_OVERVIEW: 'agency-operations-overview',
  /** Reports (revenue, analytics); gates Reports nav item. */
  REPORTS: 'reports',
} as const

/** Closed domain type – only DOMAINS values allowed (no stringly-typed domains). */
export type Domain = (typeof DOMAINS)[keyof typeof DOMAINS]

/**
 * Map (domain, level) to the permission slug required for access. Authority from auth.can() only.
 */
export const domainPermissionMap: Record<string, { READ?: string; FULL?: string; NONE?: string }> = {
  [DOMAINS.DASHBOARD]: { READ: 'dashboard:read', FULL: 'dashboard:*' },
  [DOMAINS.PROPERTIES]: { READ: 'properties:read', FULL: 'properties:*' },
  [DOMAINS.OWNERS]: { READ: 'owners:read', FULL: 'owners:*' },
  [DOMAINS.RENTERS]: { READ: 'renters:read', FULL: 'renters:*' },
  [DOMAINS.PROSPECTS]: { READ: 'prospects:read', FULL: 'prospects:*' },
  [DOMAINS.LEASES]: { READ: 'leases:read', FULL: 'leases:*' },
  [DOMAINS.MAINTENANCE]: { READ: 'maintenance:read', FULL: 'maintenance:*' },
  [DOMAINS.FINANCE]: { READ: 'financial:read', FULL: 'financial:*' },
  [DOMAINS.DOCUMENTS]: { READ: 'documents:read', FULL: 'documents:*' },
  [DOMAINS.SCHEDULES]: { READ: 'schedules:read', FULL: 'schedules:*' },
  [DOMAINS.SALES]: { READ: 'listings:read', FULL: 'listings:*' },
  [DOMAINS.TEAM]: { READ: 'users:read', FULL: 'users:*' },
  [DOMAINS.SETTINGS]: { READ: 'settings:read', FULL: 'settings:*' },
  [DOMAINS.TAX]: { READ: 'tax:read', FULL: 'tax:*' },
  [DOMAINS.REPORTS]: { READ: 'reports:read', FULL: 'reports:*' },
  [DOMAINS.AGENCY_OPERATIONS_OVERVIEW]: { READ: 'agency:read', FULL: 'agency:*' },
}

/** Backend uses this tenant ID to identify system admins; they are blocked from agency paths (draft-approvals, agency-operations, settings). */
const SYSTEM_TENANT_ID = '00000000-0000-0000-0000-000000000001'

/**
 * Map API request URL path to domain for 403 handling.
 * Used so we only redirect to permission-denied when the user has no access to that domain per our matrix.
 * Handles both relative paths (/invoices, maintenance/requests) and full URLs (extracts pathname).
 */
export function urlToDomain(requestUrl: string): Domain | null {
  let raw: string = String(requestUrl).split('?')[0] ?? ''
  // Normalize full URLs to pathname so /invoices and /maintenance patterns match
  try {
    if (raw.startsWith('http://') || raw.startsWith('https://')) {
      const u = new URL(raw)
      raw = u.pathname
    }
  } catch {
    // leave raw as-is
  }
  const url = raw.toLowerCase()
  const path = url.startsWith('/') ? url : `/${url}`
  if (/\/invoices?(\/|$)/.test(path) || /\/payments?(\/|$)/.test(path) || /\/financial/.test(path)) return DOMAINS.FINANCE
  if (/\/property-tax(\/|$)/.test(path) || /\/tax(\/|$)/.test(path)) return DOMAINS.TAX
  if (/\/documents?(\/|$)/.test(path)) return DOMAINS.DOCUMENTS
  if (/\/propert(y|ies)(\/|$)/.test(path)) return DOMAINS.PROPERTIES
  if (/\/owners?(\/|$)/.test(path)) return DOMAINS.OWNERS
  if (/\/rent(als?|er[s\-]?management)(\/|$)/.test(path)) return DOMAINS.RENTERS
  if (/\/prospects?(\/|$)/.test(path)) return DOMAINS.PROSPECTS
  // Treat both /leases and /lease-management paths as the LEASES domain
  if (/\/leases?(\/|$)/.test(path) || /\/lease-management(\/|$)/.test(path)) return DOMAINS.LEASES
  if (/\/maintenance|\/requests?(\/|$)/.test(path) && !/\/payment/.test(path)) return DOMAINS.MAINTENANCE
  if (/\/schedules?(\/|$)/.test(path)) return DOMAINS.SCHEDULES
  if (/\/listings?|\/sales?(\/|$)/.test(path)) return DOMAINS.SALES
  if (/\/users?(\/|$)|\/invitations?(\/|$)/.test(path)) return DOMAINS.TEAM
  if (/\/reports?(\/|$)/.test(path)) return DOMAINS.REPORTS
  return null
}

/**
 * Role permissions composable
 * 
 * Single source of truth for role-based access control in the frontend.
 * Access is determined by the user's roles (from login/user profile) and our frontend role matrix only;
 * we do not gate by backend permission APIs.
 * 
 * @example
 * const { hasRole, canAccess, canManageTeam } = useRolePermissions()
 * 
 * if (hasRole(['agency_admin'])) {
 *   // Show admin-only UI
 * }
 * 
 * if (canAccess(DOMAINS.TEAM, 'FULL')) {
 *   // Show team management
 * }
 * 
 * if (canManageTeam.value) {
 *   // Show team tab
 * }
 */
/** Normalize a raw role slug or name from the backend to our canonical slug. */
function normalizeToCanonicalSlug(slugOrName: string): string {
  const slug = (slugOrName ?? '').toLowerCase().trim().replace(/\s+/g, '_')
  if (slug === 'maintenance_manager') return CANONICAL_ROLES.MAINTENANCE_COORDINATOR
  if (slug === 'agency_administrator') return CANONICAL_ROLES.AGENCY_ADMIN
  if (slug === 'agency_owner') return CANONICAL_ROLES.AGENCY_OWNER
  if (slug === 'renter' || slug === 'tenant') return CANONICAL_ROLES.RENTER
  if (slug === 'platform_administrator' || slug === 'platform_admin') return CANONICAL_ROLES.PLATFORM_ADMIN
  if (slug === 'system_administrator' || slug === 'system_admin') return CANONICAL_ROLES.SYSTEM_ADMIN
  if (slug === 'finance_manager') return CANONICAL_ROLES.FINANCE_MANAGER
  if (slug === 'property_manager') return CANONICAL_ROLES.PROPERTY_MANAGER
  if (slug === 'agency_manager') return CANONICAL_ROLES.AGENCY_MANAGER
  if (slug === 'maintenance_coordinator') return CANONICAL_ROLES.MAINTENANCE_COORDINATOR
  if (slug === 'leasing_agent') return CANONICAL_ROLES.LEASING_AGENT
  if (slug === 'property_agent') return CANONICAL_ROLES.PROPERTY_AGENT
  return slug
}

export function useRolePermissions() {
  const authStore = useAuthStore()

  /**
   * Backend ui_profile (e.g. agency_dashboard, financial_dashboard, property_dashboard).
   * From login primary_role; used for nav/routing and what to show/hide.
   * Value is one of UI_PROFILES when set, or '' when no user.
   */
  const uiProfile = computed((): string => {
    const user = authStore.user
    if (!user) return ''
    const u = user as { uiProfile?: UIProfile | string; ui_profile?: string; primaryRole?: { uiProfile?: UIProfile; ui_profile?: string } }
    const raw = u.uiProfile ?? u.ui_profile ?? u.primaryRole?.uiProfile ?? u.primaryRole?.ui_profile ?? ''
    return toUIProfile(raw) ?? (raw || '')
  })

  /** Check if current user has a given UI profile (for conditional show/hide). */
  const hasUIProfile = (profile: UIProfile): boolean => {
    const p = toUIProfile(uiProfile.value)
    return p === profile
  }

  /**
   * Single role used for the frontend permission matrix.
   * We use primary_role.slug from the login response; if missing, fall back to the first role in user.roles.
   * This fixes the bug where users with multiple roles (e.g. property_manager + agency_admin) got additive permissions.
   */
  const effectiveRoleSlug = computed(() => {
    const user = authStore.user
    if (!user) return ''

    const primary = user.primaryRole ?? (user as { primary_role?: { slug?: string; name?: string } }).primary_role
    const raw = primary?.slug ?? primary?.name ?? user.roles?.[0]?.slug ?? user.roles?.[0]?.name
    if (!raw) return ''
    return normalizeToCanonicalSlug(String(raw))
  })

  /**
   * User's role slugs (for backward compat: now a single-element array from effective role).
   * Used for the permission matrix (canAccess) so a single effective role is used.
   * @deprecated Prefer effectiveRoleSlug for permission checks.
   */
  const userRoleSlugs = computed(() => {
    const slug = effectiveRoleSlug.value
    return slug ? [slug] : []
  })

  /**
   * All role slugs the user has (from user.roles and primary), normalized to canonical slugs.
   * Used by hasRole/hasAllRoles so UI that depends on "has this role" (e.g. agency admin dashboard)
   * works when the role is in the user's roles array even if it is not the primary role.
   */
  const allRoleSlugs = computed(() => {
    const user = authStore.user
    if (!user) return []
    const slugs = new Set<string>()
    const primary = user.primaryRole ?? (user as { primary_role?: { slug?: string; name?: string } }).primary_role
    const primaryRaw = primary?.slug ?? primary?.name
    if (primaryRaw) slugs.add(normalizeToCanonicalSlug(String(primaryRaw)))
    const roleList = user.roles ?? []
    for (const r of roleList) {
      const raw = (r as { slug?: string; name?: string }).slug ?? (r as { slug?: string; name?: string }).name
      if (raw) slugs.add(normalizeToCanonicalSlug(String(raw)))
    }
    return Array.from(slugs)
  })

  /**
   * Check if user has any of the specified roles.
   * Considers all roles in user.roles (not only primary), so e.g. a user with primary "System Admin"
   * but "Agency Administrator" in roles[] will still get hasRole(['agency_admin']) === true.
   *
   * @param roleSlugs - Array of role slugs to check (canonical names)
   * @returns true if user has at least one of the specified roles
   */
  const hasRole = (roleSlugs: string[]): boolean => {
    if (!roleSlugs || roleSlugs.length === 0) {
      return false
    }

    const normalizedSlugs = roleSlugs.map((slug) => slug.toLowerCase())
    return allRoleSlugs.value.some((userSlug) =>
      normalizedSlugs.includes(userSlug.toLowerCase())
    )
  }

  /**
   * Check if user has all of the specified roles
   *
   * @param roleSlugs - Array of role slugs to check
   * @returns true if user has all specified roles
   */
  const hasAllRoles = (roleSlugs: string[]): boolean => {
    if (!roleSlugs || roleSlugs.length === 0) {
      return false
    }

    const normalizedSlugs = roleSlugs.map((slug) => slug.toLowerCase())
    return normalizedSlugs.every((slug) =>
      allRoleSlugs.value.some((userSlug) => userSlug.toLowerCase() === slug)
    )
  }

  /**
   * Check if user is an agency role (not external)
   */
  const isAgencyRole = computed(() => {
    return hasRole(AGENCY_ROLES as unknown as string[])
  })

  /**
   * Check if user is an external role (property_owner, renter)
   */
  const isExternalRole = computed(() => {
    return hasRole([CANONICAL_ROLES.PROPERTY_OWNER, CANONICAL_ROLES.RENTER])
  })


  /**
   * User is platform/system admin: must have platform_admin or system_admin role AND belong to the system tenant.
   * Agency Administrator (admin@maagi-demo.com) has role agency_admin and agency tenant → sees agency sidebar, not platform.
   */
  const isSystemAdminRole = computed(() => {
    const hasPlatformRole = hasRole([CANONICAL_ROLES.PLATFORM_ADMIN, CANONICAL_ROLES.SYSTEM_ADMIN])
    if (!hasPlatformRole) return false
    const tenantId = authStore.user?.tenantId ?? (authStore.user as { tenant_id?: string })?.tenant_id ?? ''
    return String(tenantId).toLowerCase() === SYSTEM_TENANT_ID.toLowerCase()
  })

  /**
   * Check if user can manage team (invite, resend, revoke). Authority from permissions; system admin blocked by backend.
   */
  const canManageTeam = computed(() => authStore.can('users:*') || authStore.can('users:write'))

  /**
   * Check if user can access settings. Authority from permissions; system admin blocked by backend.
   */
  const canAccessSettings = computed(() => authStore.can('settings:*') || authStore.can('settings:read'))

  /**
   * Check domain access level. Uses auth.can(permission) only; permission from domainPermissionMap.
   */
  const canAccess = (domain: Domain, requiredLevel: AccessLevel): boolean => {
    if (requiredLevel === 'NONE') return true
    const slug = domainPermissionMap[domain]?.[requiredLevel as 'READ' | 'FULL']
    if (!slug) return false
    return authStore.can(slug)
  }

  /** Delegate to auth store; use for optimistic hints (e.g. styling, order). May be wrong. */
  const can = (permission: string): boolean => authStore.can(permission)

  /**
   * Authoritative for API-backed UI: can(permission) and not denied by backend (no 403 recorded).
   * Use for permission-gated sections that depend on data from an API; call record403Permission in the API catch on 403.
   */
  const safeCan = (permission: string): boolean => authStore.safeCan(permission)

  /**
   * True if the backend has returned 403 for this permission this session.
   * Use for lock overlay: show data when false, show lock when true. Rely on API response; cleared on login so backend permission updates take effect.
   */
  const isDenied = (permission: string): boolean => authStore.isDenied(permission)

  /** Call when the backend returns 403 for a permission; updates store so isDenied()/safeCan() reflect denial. */
  const record403Permission = (permission: string): void => authStore.record403Permission(permission)

  /**
   * First route name system/platform admins can access (no dashboard; redirect / here).
   * Order matches nav: first domain they have access to.
   */
  const systemAdminFirstRoute = { name: 'audit-trail' as const }

  return {
    // Single role used for the permission matrix (from user.primary_role.slug or first role)
    effectiveRoleSlug,

    // Backend ui_profile (use UI_PROFILES for possible values)
    uiProfile,

    // Helpers for role/UI profile–based show/hide
    hasUIProfile,
    UI_PROFILES,

    // First page for system/platform admin when they hit /
    systemAdminFirstRoute,

    // Role slugs (for backward compat; now [effectiveRoleSlug])
    userRoleSlugs,

    // Role checks (all based on effectiveRoleSlug)
    hasRole,
    hasAllRoles,
    isAgencyRole,
    isExternalRole,
    isSystemAdminRole,

    // Permission checks (authority from auth.permissions only)
    can,
    safeCan,
    isDenied,
    record403Permission,
    canManageTeam,
    canAccessSettings,
    canAccess,

    // Constants
    CANONICAL_ROLES,
    AGENCY_ROLES,
    DOMAINS,
    domainPermissionMap,
  }
}
