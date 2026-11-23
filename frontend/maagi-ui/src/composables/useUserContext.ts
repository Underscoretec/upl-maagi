/**
 * User Context Management Composable
 * 
 * Provides comprehensive user context information including role detection,
 * organization mapping, device detection, and experience level determination.
 */

import { computed, readonly } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useTenantStore } from '@/stores/tenant'
import type {
  UserContext,
  UnifiedRole,
  EnhancedUser,
  OrganizationContext,
  UserPreferences
} from '@/types/roles'
import {
  RoleCategory,
  UIProfile
} from '@/types/roles'
import type { User } from '@/types/auth'

/**
 * Detects the current device type based on viewport and user agent
 */
function detectDeviceType(): 'mobile' | 'tablet' | 'desktop' {
  if (typeof window === 'undefined') return 'desktop'
  
  const width = window.innerWidth
  const userAgent = navigator.userAgent.toLowerCase()
  
  if (width <= 768 || /android|iphone|ipod|blackberry|iemobile|opera mini/i.test(userAgent)) {
    return 'mobile'
  } else if (width <= 1024 || /ipad|tablet/i.test(userAgent)) {
    return 'tablet'
  }
  
  return 'desktop'
}

/**
 * Determines organization type based on user's primary role
 */
function determineOrganizationType(user: User | EnhancedUser): 'agency' | 'individual_owner' | 'service_provider' {
  if (!user) return 'individual_owner'
  
  // For enhanced user, use primaryRole
  if ('primaryRole' in user && user.primaryRole) {
    switch (user.primaryRole.category) {
      case RoleCategory.AGENCY:
        return 'agency'
      case RoleCategory.SERVICE:
        return 'service_provider'
      case RoleCategory.EXTERNAL:
        // Check specific role to determine if owner or tenant
        if (user.primaryRole.slug === 'property_owner') {
          return 'individual_owner'
        }
        return 'individual_owner'
      case RoleCategory.SERVICE:
        return 'service_provider'
      default:
        return 'individual_owner'
    }
  }
  
  // Legacy userType fallback
  if ('userType' in user && user.userType) {
    switch (user.userType) {
      case 'system_admin':
      case 'agency_admin':
      case 'property_manager':
      case 'finance_manager':
      case 'agent':
        return 'agency'
      case 'owner':
        return 'individual_owner'
      case 'vendor':
      case 'contractor':
        return 'service_provider'
      case 'tenant':
      case 'renter':
      default:
        return 'individual_owner'
    }
  }
  
  return 'individual_owner'
}

/**
 * Extracts agency ID from user context
 */
function extractAgencyId(user: User | EnhancedUser): string | undefined {
  if (!user) return undefined
  
  // For agency users, tenantId is the agency ID
  const orgType = determineOrganizationType(user)
  if (orgType === 'agency') {
    return user.tenantId
  }
  
  return undefined
}

/**
 * Extracts managing agency ID for external users (property owners, tenants)
 */
function extractManagingAgencyId(user: User | EnhancedUser): string | undefined {
  if (!user) return undefined
  
  const orgType = determineOrganizationType(user)
  if (orgType === 'individual_owner') {
    // For external users, tenantId represents the managing agency
    return user.tenantId
  }
  
  return undefined
}

/**
 * Creates organization context from user data
 */
function createOrganizationContext(user: User | EnhancedUser, tenantName?: string): OrganizationContext {
  const orgType = determineOrganizationType(user)

  // Extract organization name from user metadata (added by backend during login)
  let organizationName = tenantName
  if (!organizationName && 'metadata' in user && user.metadata && typeof user.metadata === 'object') {
    organizationName = (user.metadata as any).organization_name as string
  }
  if (!organizationName && 'organizationName' in user) {
    organizationName = (user as any).organizationName
  }
  if (!organizationName) {
    organizationName = 'MAAGI Demo Company'
  }

  return {
    organizationId: user.tenantId,
    organizationName: organizationName,
    organizationType: orgType as 'agency' | 'individual_owner' | 'service_provider',
    managingAgencyId: extractManagingAgencyId(user),
    clientType: orgType === 'individual_owner' ? 'property_owner' :
                orgType === 'service_provider' ? 'vendor' : undefined
  }
}

/**
 * Creates default user preferences
 */
function getDefaultPreferences(): UserPreferences {
  return {
    language: 'en',
    workflowType: 'guided',
    experienceLevel: 'beginner',
    layoutDensity: 'comfortable',
    navigationStyle: 'sidebar',
    enableQuickActions: false,
    mobileOptimizations: true,
    theme: 'light',
    timezone: Intl.DateTimeFormat().resolvedOptions().timeZone
  }
}

/**
 * Builds the effective resource -> actions permission map used by
 * useRolePermissions.hasPermission. The backend does not send a pre-built map
 * (data.user.permissions is null); permissions arrive as objects on each role
 * (role.permissions[].resource/.action, including wildcards "*"). Derive the map
 * from those. Wildcards are stored as-is ("*") and expanded at check time by
 * hasPermission, mirroring the backend's resource/action "*" matching.
 */
function buildEffectivePermissions(legacyUser: any, roles: any[]): Record<string, string[]> {
  // Prefer a backend-provided map if one is ever populated (future-proofing).
  const provided = legacyUser?.permissions
  if (provided && typeof provided === 'object' && !Array.isArray(provided) && Object.keys(provided).length > 0) {
    return provided
  }
  const map: Record<string, Set<string>> = {}
  for (const role of roles || []) {
    for (const p of (role?.permissions || [])) {
      const resource = p?.resource || 'unknown'
      const action = p?.action || 'unknown'
      if (!map[resource]) map[resource] = new Set<string>()
      map[resource].add(action)
    }
  }
  const out: Record<string, string[]> = {}
  for (const resource of Object.keys(map)) out[resource] = Array.from(map[resource])
  return out
}

/**
 * Converts legacy user to enhanced user format
 */
function convertToEnhancedUser(legacyUser: User, tenantName?: string): EnhancedUser {
  // Find primary role from roles array or derive from userType
  let primaryRole: UnifiedRole | undefined
  let allRoles: UnifiedRole[] = []

  if (legacyUser.roles && legacyUser.roles.length > 0) {
    // Map legacy roles to unified roles (simplified conversion)
    allRoles = legacyUser.roles.map(role => ({
      id: role.id || 'unknown',
      name: role.name || 'Unknown Role',
      slug: role.name?.toLowerCase().replace(/\s+/g, '_') || 'unknown_role',
      description: role.description || '',
      category: RoleCategory.AGENCY, // Default, should be determined properly
      uiProfile: UIProfile.AGENCY_DASHBOARD, // Default, should be determined properly
      organizationLevel: 1,
      permissions: (role.permissions || []).map(perm => ({
        id: perm.id || 'unknown',
        name: perm.name || 'unknown',
        slug: `${perm.resource || 'unknown'}:${perm.action || 'unknown'}`,
        resource: perm.resource || 'unknown',
        action: perm.action || 'unknown',
        scope: perm.scope as any
      })),
      isSystemRole: false,
      // The API's own slug (e.g. agency_admin for "Agency Administrator"). The slug
      // above is derived from the name, which existing checks rely on; role checks
      // match either (see hasRoleInHierarchy in useRolePermissions).
      metadata: (role as { slug?: string }).slug ? { apiSlug: (role as { slug?: string }).slug } : {},
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }))
    primaryRole = allRoles[0]
  }

  // Fallback: create role from userType
  if (!primaryRole && legacyUser.userType) {
    primaryRole = {
      id: 'legacy-role',
      name: legacyUser.userType.replace(/_/g, ' ').replace(/\b\w/g, l => l.toUpperCase()),
      slug: legacyUser.userType,
      description: `Legacy role: ${legacyUser.userType}`,
      category: legacyUser.userType.includes('admin') || legacyUser.userType.includes('manager') ?
                RoleCategory.AGENCY : RoleCategory.EXTERNAL,
      uiProfile: legacyUser.userType === 'owner' ? UIProfile.OWNER_PORTAL :
                 legacyUser.userType === 'renter' ? UIProfile.RENTER_PORTAL :
                 UIProfile.AGENCY_DASHBOARD,
      organizationLevel: 1,
      permissions: [],
      isSystemRole: false,
      metadata: {},
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
    allRoles = [primaryRole]
  }

  // Final fallback
  if (!primaryRole) {
    primaryRole = {
      id: 'default-role',
      name: 'User',
      slug: 'user',
      description: 'Default user role',
      category: RoleCategory.EXTERNAL,
      uiProfile: UIProfile.RENTER_PORTAL,
      organizationLevel: 3,
      permissions: [],
      isSystemRole: false,
      metadata: {},
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
    allRoles = [primaryRole]
  }

  return {
    ...legacyUser,
    preferredLanguage: (legacyUser.preferredLanguage as 'en' | 'fr') || 'en',
    roles: allRoles,
    primaryRole,
    effectivePermissions: buildEffectivePermissions(legacyUser, allRoles),
    organizationContext: createOrganizationContext(legacyUser, tenantName),
    userPreferences: getDefaultPreferences(),
    fullName: `${legacyUser.firstName || 'User'} ${legacyUser.lastName || ''}`.trim(),
    initials: `${(legacyUser.firstName || 'U').charAt(0)}${(legacyUser.lastName || 'U').charAt(0)}`.toUpperCase(),
    isOnline: true
  }
}

/**
 * Creates a guest context for unauthenticated users
 */
function createGuestContext(): UserContext {
  const guestRole: UnifiedRole = {
    id: 'guest',
    name: 'Guest',
    slug: 'guest',
    description: 'Unauthenticated user',
    category: RoleCategory.EXTERNAL,
    uiProfile: UIProfile.RENTER_PORTAL,
    organizationLevel: 3,
    permissions: [],
    isSystemRole: true,
    metadata: {},
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString()
  }
  
  const guestUser: EnhancedUser = {
    id: 'guest',
    email: '',
    firstName: 'Guest',
    lastName: 'User',
    status: 'inactive',
    tenantId: '',
    preferredLanguage: 'en',
    roles: [guestRole],
    primaryRole: guestRole,
    effectivePermissions: {},
    organizationContext: {
      organizationId: '',
      organizationName: '',
      organizationType: 'individual_owner'
    },
    userPreferences: getDefaultPreferences(),
    fullName: 'Guest User',
    initials: 'GU',
    isOnline: false
  }
  
  return {
    user: guestUser,
    primaryRole: guestRole,
    allRoles: [guestRole],
    effectivePermissions: {},
    organizationContext: guestUser.organizationContext,
    userPreferences: guestUser.userPreferences,
    experienceLevel: 'beginner',
    preferredWorkflow: 'guided',
    deviceType: detectDeviceType()
  }
}

/**
 * Main composable for user context management
 */
export const useUserContext = () => {
  const authStore = useAuthStore()
  const tenantStore = useTenantStore()

  const userContext = computed((): UserContext => {
    const user = authStore.user
    if (!user) {
      return createGuestContext()
    }

    // Convert legacy user to enhanced user if needed
    const enhancedUser = 'primaryRole' in user ?
      user as EnhancedUser :
      convertToEnhancedUser(user as User, tenantStore.tenantName)

    return {
      user: enhancedUser,
      primaryRole: enhancedUser.primaryRole,
      allRoles: enhancedUser.roles,
      effectivePermissions: enhancedUser.effectivePermissions,
      organizationContext: enhancedUser.organizationContext,
      userPreferences: enhancedUser.userPreferences,
      experienceLevel: enhancedUser.userPreferences.experienceLevel,
      preferredWorkflow: enhancedUser.userPreferences.workflowType,
      deviceType: detectDeviceType()
    }
  })
  
  // Computed properties for common checks
  const isAuthenticated = computed(() => authStore.isAuthenticated)
  
  const isAgencyUser = computed(() => 
    userContext.value.primaryRole?.category === RoleCategory.AGENCY
  )
  
  const isExternalUser = computed(() => 
    userContext.value.primaryRole?.category === RoleCategory.EXTERNAL
  )
  
  const isSystemUser = computed(() => 
    userContext.value.primaryRole?.category === RoleCategory.SYSTEM
  )
  
  const uiProfile = computed(() => 
    userContext.value.primaryRole?.uiProfile || UIProfile.RENTER_PORTAL
  )
  
  const organizationType = computed(() => 
    userContext.value.organizationContext.organizationType
  )
  
  const deviceType = computed(() => userContext.value.deviceType)
  
  const isMobile = computed(() => deviceType.value === 'mobile')
  
  const isTablet = computed(() => deviceType.value === 'tablet')
  
  const isDesktop = computed(() => deviceType.value === 'desktop')

  // User display information
  const userFullName = computed(() => userContext.value.user.fullName ||
    `${userContext.value.user.firstName} ${userContext.value.user.lastName}`)

  const userInitials = computed(() => userContext.value.user.initials ||
    `${userContext.value.user.firstName.charAt(0)}${userContext.value.user.lastName.charAt(0)}`.toUpperCase())

  // Organization context
  const organizationContext = computed(() => userContext.value.organizationContext)

  return {
    // Core context
    userContext: readonly(userContext),
    user: readonly(computed(() => userContext.value.user)),
    primaryRole: readonly(computed(() => userContext.value.primaryRole)),
    allRoles: readonly(computed(() => userContext.value.allRoles)),

    // Authentication status
    isAuthenticated: readonly(isAuthenticated),

    // User type checks
    isAgencyUser: readonly(isAgencyUser),
    isExternalUser: readonly(isExternalUser),
    isSystemUser: readonly(isSystemUser),

    // UI configuration
    uiProfile: readonly(uiProfile),
    organizationType: readonly(organizationType),
    organizationContext: readonly(organizationContext),

    // Device information
    deviceType: readonly(deviceType),
    isMobile: readonly(isMobile),
    isTablet: readonly(isTablet),
    isDesktop: readonly(isDesktop),

    // User display
    userFullName: readonly(userFullName),
    userInitials: readonly(userInitials),

    // Preferences
    userPreferences: readonly(computed(() => userContext.value.userPreferences)),
    experienceLevel: readonly(computed(() => userContext.value.experienceLevel)),
    preferredWorkflow: readonly(computed(() => userContext.value.preferredWorkflow))
  }
}