/**
 * User Context Adapter Service
 * 
 * Converts legacy User objects from API responses to EnhancedUser format
 * compatible with the unified role system.
 */

import type { User } from '@/types/auth'
import type { EnhancedUser, UnifiedRole, UserPreferences, OrganizationContext } from '@/types/roles'
import { RoleCategory, UIProfile, PermissionScope } from '@/types/roles'

// System tenant ID for platform admin detection (matches backend SystemTenantID)
const SYSTEM_TENANT_ID = '00000000-0000-0000-0000-000000000001'

// Platform admin role slugs (matches backend isPlatformAdminUser)
const PLATFORM_ADMIN_ROLE_SLUGS = [
  'platform_admin',
  'platform_administrator',
  'system_admin',
  'system_administrator'
]

/**
 * Convert legacy user data to EnhancedUser format
 */
export function convertUserToEnhanced(inputUser: User): EnhancedUser {
  // Normalize snake_case API response to camelCase
  // The backend may return either format depending on the endpoint
  const rawUser = inputUser as any
  const normalizedUser: User = {
    id: rawUser.id,
    email: rawUser.email,
    firstName: rawUser.firstName || rawUser.first_name || '',
    lastName: rawUser.lastName || rawUser.last_name || '',
    phone: rawUser.phone,
    userType: rawUser.userType || rawUser.user_type || 'agent',
    status: rawUser.status || 'active',
    tenantId: rawUser.tenantId || rawUser.tenant_id || '',
    lastLoginAt: rawUser.lastLoginAt || rawUser.last_login_at,
    emailVerifiedAt: rawUser.emailVerifiedAt || rawUser.email_verified_at,
    preferredLanguage: rawUser.preferredLanguage || rawUser.preferred_language || 'en',
    roles: rawUser.roles || (rawUser.primary_role ? [rawUser.primary_role] : []),
    permissions: rawUser.permissions || rawUser.effective_permissions || {},
    metadata: rawUser.metadata,
    isPlatformAdmin: rawUser.isPlatformAdmin || rawUser.is_platform_admin,
    roleSlugs: rawUser.roleSlugs || rawUser.role_slugs,
  }

  if (import.meta.env.DEV) {
    console.log('🔄 UserContextAdapter: Converting user', {
      email: normalizedUser.email,
      firstName: normalizedUser.firstName,
      lastName: normalizedUser.lastName,
      rolesCount: normalizedUser.roles?.length || 0,
      firstRoleName: normalizedUser.roles?.[0]?.name,
      firstRoleUIProfile: normalizedUser.roles?.[0]?.uiProfile
    })
  }

  // Create unified roles from legacy role data
  const unifiedRoles: UnifiedRole[] = (normalizedUser.roles || []).filter(Boolean).map(rawRole => {
    // Handle both string roles (e.g., "agency_manager") and role objects
    const legacyRole = typeof rawRole === 'string'
      ? { id: '', name: rawRole, description: '', permissions: [] as any[], uiProfile: '', slug: rawRole }
      : { ...rawRole, name: rawRole.name || rawRole.slug || '' }

    // Check for both camelCase and snake_case property names from API
    const apiUIProfile = legacyRole.uiProfile || (legacyRole as any).ui_profile
    const hasUIProfile = !!apiUIProfile
    const uiProfileValue = apiUIProfile
      ? (apiUIProfile.toUpperCase().replace(/-/g, '_') as UIProfile)
      : determineUIProfile(legacyRole.name, normalizedUser.userType)

    if (import.meta.env.DEV) {
      console.log(`🔄 Converting role "${legacyRole.name}":`, {
        hasUIProfileFromAPI: hasUIProfile,
        apiValue: apiUIProfile,
        computedValue: uiProfileValue
      })
    }

    return {
      id: legacyRole.id,
      name: legacyRole.name,
      slug: legacyRole.name.toLowerCase().replace(/\s+/g, '_'),
      description: legacyRole.description || `Legacy role: ${legacyRole.name}`,
      category: determineRoleCategory(legacyRole.name, normalizedUser.userType),
      // Use ui_profile from API if available, otherwise determine from role name
      uiProfile: uiProfileValue,
      organizationLevel: determineOrganizationLevel(legacyRole.name, normalizedUser.userType),
      permissions: (legacyRole.permissions || []).map(perm => ({
        id: perm.id,
        name: perm.name,
        slug: `${perm.resource}:${perm.action}`,
        resource: perm.resource,
        action: perm.action,
        scope: perm.scope as PermissionScope || PermissionScope.OWN,
        description: `Permission to ${perm.action} ${perm.resource}`,
        inherited: false,
        denied: false
      })),
      isSystemRole: false,
      metadata: {},
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
  })

  // If no roles exist, create a role from userType
  if (unifiedRoles.length === 0 && normalizedUser.userType) {
    const fallbackRole: UnifiedRole = {
      id: `legacy-${normalizedUser.userType}`,
      name: formatRoleName(normalizedUser.userType),
      slug: normalizedUser.userType,
      description: `Legacy role based on userType: ${normalizedUser.userType}`,
      category: determineRoleCategory(normalizedUser.userType, normalizedUser.userType),
      uiProfile: determineUIProfile(normalizedUser.userType, normalizedUser.userType),
      organizationLevel: determineOrganizationLevel(normalizedUser.userType, normalizedUser.userType),
      permissions: convertLegacyPermissions(normalizedUser.permissions || {}),
      isSystemRole: false,
      metadata: {},
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
    unifiedRoles.push(fallbackRole)
  }

  // Determine primary role (first role or fallback)
  const primaryRole = unifiedRoles[0] || createGuestRole()

  // Create organization context
  const organizationContext: OrganizationContext = {
    organizationId: normalizedUser.tenantId || '',
    organizationName: normalizedUser.metadata?.organization_name || 'Organization',
    organizationType: determineOrganizationType(primaryRole.category),
    managingAgencyId: determineManagingAgencyId(primaryRole.category, normalizedUser.tenantId),
    clientType: determineClientType(primaryRole.category)
  }

  // Create user preferences
  const userPreferences: UserPreferences = {
    language: (normalizedUser.preferredLanguage as 'en' | 'fr') || 'en',
    workflowType: 'guided',
    experienceLevel: 'beginner',
    layoutDensity: 'comfortable',
    navigationStyle: 'sidebar',
    enableQuickActions: false,
    mobileOptimizations: true,
    theme: 'light',
    timezone: Intl.DateTimeFormat().resolvedOptions().timeZone
  }

  // Compute role slugs from unified roles
  const roleSlugs = unifiedRoles.map(role => role.slug)

  // Compute isPlatformAdmin: must be in system tenant AND have platform admin role
  const isInSystemTenant = normalizedUser.tenantId === SYSTEM_TENANT_ID
  const hasPlatformAdminRole = roleSlugs.some(slug => PLATFORM_ADMIN_ROLE_SLUGS.includes(slug)) ||
    // Also check original role names for matching
    (normalizedUser.roles || []).some(role => {
      const roleName = (role.name || role.slug || '').toLowerCase().replace(/\s+/g, '_')
      return PLATFORM_ADMIN_ROLE_SLUGS.includes(roleName)
    }) ||
    // Check for ADMIN_DASHBOARD ui_profile
    primaryRole.uiProfile === UIProfile.ADMIN_DASHBOARD

  const isPlatformAdmin = isInSystemTenant && hasPlatformAdminRole

  if (import.meta.env.DEV) {
    console.log('🔐 Platform admin check:', {
      email: normalizedUser.email,
      tenantId: normalizedUser.tenantId,
      isInSystemTenant,
      hasPlatformAdminRole,
      isPlatformAdmin,
      roleSlugs
    })
  }

  // Create enhanced user
  const enhancedUser: EnhancedUser = {
    ...normalizedUser,
    roles: unifiedRoles,
    primaryRole,
    effectivePermissions: normalizedUser.permissions || {},
    organizationContext,
    userPreferences,
    isPlatformAdmin,
    roleSlugs,
    fullName: `${normalizedUser.firstName || ''} ${normalizedUser.lastName || ''}`.trim() || 'User',
    initials: `${(normalizedUser.firstName || 'U').charAt(0)}${(normalizedUser.lastName || 'U').charAt(0)}`.toUpperCase(),
    isOnline: true
  }

  return enhancedUser
}

/**
 * Convert legacy permissions object to Permission array
 */
function convertLegacyPermissions(legacyPermissions: Record<string, string[]>) {
  const permissions = []
  
  for (const [resource, actions] of Object.entries(legacyPermissions)) {
    for (const action of actions) {
      permissions.push({
        id: `${resource}-${action}`,
        name: `${formatAction(action)} ${formatResource(resource)}`,
        slug: `${resource}:${action}`,
        resource,
        action,
        scope: PermissionScope.OWN,
        description: `Permission to ${action} ${resource}`,
        inherited: false,
        denied: false
      })
    }
  }
  
  return permissions
}

/**
 * Determine role category from legacy role name or userType
 */
function determineRoleCategory(roleName: string, userType?: string): RoleCategory {
  const roleKey = (roleName || userType || '').toLowerCase()
  
  if (roleKey.includes('system') || roleKey.includes('admin') && roleKey.includes('system')) {
    return RoleCategory.SYSTEM
  }
  
  if (roleKey.includes('admin') || roleKey.includes('manager') || 
      roleKey.includes('agent') || roleKey.includes('finance')) {
    return RoleCategory.AGENCY
  }
  
  if (roleKey.includes('vendor') || roleKey.includes('contractor')) {
    return RoleCategory.SERVICE
  }
  
  return RoleCategory.EXTERNAL
}

/**
 * Determine UI profile from legacy role
 */
function determineUIProfile(roleName: string, userType?: string): UIProfile {
  const roleKey = (roleName || userType || '').toLowerCase()
  
  if (roleKey.includes('system') || (roleKey.includes('admin') && roleKey.includes('system'))) {
    return UIProfile.ADMIN_DASHBOARD
  }
  
  if (roleKey.includes('finance')) {
    return UIProfile.FINANCIAL_DASHBOARD
  }
  
  if ((roleKey.includes('property') && roleKey.includes('manager')) || roleKey.includes('leasing')) {
    return UIProfile.PROPERTY_DASHBOARD
  }
  
  if (roleKey.includes('agency') || roleKey.includes('admin') || roleKey.includes('manager')) {
    return UIProfile.AGENCY_DASHBOARD
  }
  
  if (roleKey.includes('owner')) {
    return UIProfile.OWNER_PORTAL
  }
  
  if (roleKey.includes('vendor') || roleKey.includes('contractor')) {
    return UIProfile.VENDOR_PORTAL
  }
  
  return UIProfile.RENTER_PORTAL
}

/**
 * Determine organization level from role
 */
function determineOrganizationLevel(roleName: string, userType?: string): number {
  const roleKey = (roleName || userType || '').toLowerCase()
  
  if (roleKey.includes('system')) return 0
  if (roleKey.includes('admin')) return 1
  if (roleKey.includes('manager')) return 2
  return 3
}

/**
 * Determine organization type from role category
 */
function determineOrganizationType(category: RoleCategory): 'agency' | 'individual_owner' | 'service_provider' {
  switch (category) {
    case RoleCategory.AGENCY:
    case RoleCategory.SYSTEM:
      return 'agency'
    case RoleCategory.SERVICE:
      return 'service_provider'
    default:
      return 'individual_owner'
  }
}

/**
 * Determine managing agency ID for external users
 */
function determineManagingAgencyId(category: RoleCategory, tenantId?: string): string | undefined {
  if (category === RoleCategory.EXTERNAL && tenantId) {
    return tenantId
  }
  return undefined
}

/**
 * Determine client type from role category
 */
function determineClientType(category: RoleCategory): 'property_owner' | 'renter' | 'vendor' | undefined {
  switch (category) {
    case RoleCategory.EXTERNAL:
      return 'property_owner' // Default, could be more specific
    case RoleCategory.SERVICE:
      return 'vendor'
    default:
      return undefined
  }
}

/**
 * Create a guest role for unauthenticated users
 */
function createGuestRole(): UnifiedRole {
  return {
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
}

/**
 * Format role name from userType
 */
function formatRoleName(userType: string): string {
  return userType
    .split('_')
    .map(word => word.charAt(0).toUpperCase() + word.slice(1))
    .join(' ')
}

/**
 * Format action name for display
 */
function formatAction(action: string): string {
  return action.charAt(0).toUpperCase() + action.slice(1)
}

/**
 * Format resource name for display
 */
function formatResource(resource: string): string {
  return resource.charAt(0).toUpperCase() + resource.slice(1)
}