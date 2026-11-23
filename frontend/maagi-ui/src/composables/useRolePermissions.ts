/**
 * Role Permissions Management Composable
 * 
 * Provides role-based permission checking, inheritance handling,
 * and contextual permission evaluation for the unified role system.
 */

import { AGENCY_ADMIN_ROLE_SLUGS } from '@/utils/agencyAdmin'
import { computed, readonly } from 'vue'
import { useUserContext } from './useUserContext'
import type { 
  UnifiedRole,
  Permission,
  PermissionContext,
  PermissionCheckResult,
  ROLE_SLUGS,
  PERMISSION_SLUGS
} from '@/types/roles'
import { PermissionScope } from '@/types/roles'

/**
 * Checks if a role exists in the role hierarchy (including parent roles)
 */
function hasRoleInHierarchy(role: UnifiedRole | Readonly<UnifiedRole>, targetSlug: string): boolean {
  if (role.slug === targetSlug || (role.metadata as { apiSlug?: string } | undefined)?.apiSlug === targetSlug) return true
  if (role.parentRole) {
    return hasRoleInHierarchy(role.parentRole, targetSlug)
  }
  return false
}

/**
 * Evaluates contextual permission based on resource ownership and scope
 */
function evaluateContextualPermission(
  userContext: any,
  permission: string,
  context: PermissionContext
): boolean {
  const [resource, action] = permission.split(':')
  const userPermissions = userContext.effectivePermissions[resource] || []
  
  if (!userPermissions.includes(action)) {
    return false
  }
  
  // Find the specific permission to check its scope
  const userRoles = userContext.allRoles || []
  let permissionScope: PermissionScope = PermissionScope.OWN
  
  for (const role of userRoles) {
    const perm = role.permissions.find((p: Permission) => p.resource === resource && p.action === action)
    if (perm) {
      permissionScope = perm.scope
      break
    }
  }
  
  // Evaluate based on scope
  switch (permissionScope) {
    case PermissionScope.GLOBAL:
      return true
      
    case PermissionScope.ORGANIZATION:
      return context.userId === userContext.user.tenantId ||
             userContext.organizationContext.organizationId === context.organizationId
      
    case PermissionScope.DEPARTMENT:
      return userContext.organizationContext.department?.id === context.departmentId
      
    case PermissionScope.OWN:
      return context.userId === userContext.user.id ||
             context.resourceOwner === userContext.user.id
      
    default:
      return false
  }
}

/**
 * Gets all effective permissions for a user, including inherited permissions
 */
function calculateEffectivePermissions(roles: UnifiedRole[]): Record<string, string[]> {
  const permissions: Record<string, string[]> = {}
  const processed = new Set<string>() // Avoid processing same role multiple times
  
  const processRole = (role: UnifiedRole, inherited = false) => {
    if (processed.has(role.id)) return
    processed.add(role.id)
    
    // Process direct permissions
    role.permissions.forEach(perm => {
      if (perm.denied) return // Skip denied permissions
      
      if (!permissions[perm.resource]) {
        permissions[perm.resource] = []
      }
      
      if (!permissions[perm.resource].includes(perm.action)) {
        permissions[perm.resource].push(perm.action)
      }
    })
    
    // Process parent role permissions (inheritance)
    if (role.parentRole) {
      processRole(role.parentRole, true)
    }
  }
  
  roles.forEach(role => processRole(role))
  return permissions
}

/**
 * Checks if user has a specific permission with detailed result
 */
function checkPermissionDetailed(
  roles: UnifiedRole[],
  resource: string,
  action: string,
  context?: PermissionContext
): PermissionCheckResult {
  // Check direct permissions first
  for (const role of roles) {
    const permission = role.permissions.find(p => 
      p.resource === resource && p.action === action
    )
    
    if (permission) {
      if (permission.denied) {
        return {
          granted: false,
          reason: 'Permission explicitly denied',
          source: 'direct',
          roleSource: role.slug,
          scope: permission.scope
        }
      }
      
      // Check contextual constraints if provided
      if (context && permission.scope !== PermissionScope.GLOBAL) {
        const contextualAccess = evaluateContextualPermission(
          { allRoles: roles, effectivePermissions: calculateEffectivePermissions(roles) },
          `${resource}:${action}`,
          context
        )
        
        if (!contextualAccess) {
          return {
            granted: false,
            reason: 'Contextual permission check failed',
            source: 'contextual',
            roleSource: role.slug,
            scope: permission.scope
          }
        }
      }
      
      return {
        granted: true,
        reason: 'Direct permission granted',
        source: 'direct',
        roleSource: role.slug,
        scope: permission.scope
      }
    }
  }
  
  // Check inherited permissions
  for (const role of roles) {
    if (role.parentRole) {
      const parentResult = checkPermissionDetailed([role.parentRole], resource, action, context)
      if (parentResult.granted) {
        return {
          ...parentResult,
          source: 'inherited',
          roleSource: role.slug
        }
      }
    }
  }
  
  return {
    granted: false,
    reason: 'Permission not found',
    source: 'direct',
    scope: PermissionScope.OWN
  }
}

/**
 * Main composable for role and permission management
 */
export const useRolePermissions = () => {
  const { userContext } = useUserContext()
  
  const effectivePermissions = computed(() => 
    calculateEffectivePermissions(userContext.value.allRoles as UnifiedRole[])
  )
  
  // Core permission checking
  const hasRole = (roleSlug: string, inherited = true): boolean => {
    const roles = userContext.value.allRoles || []
    
    if (!inherited) {
      return roles.some(role => role.slug === roleSlug)
    }
    
    return roles.some(role => hasRoleInHierarchy(role, roleSlug))
  }
  
  const hasPermission = (resource: string, action: string, inherited = true): boolean => {
    const permissions = effectivePermissions.value
    // Wildcard-aware, mirroring the backend (unified_authorization.go): a "*"
    // resource grants every resource; a "*" action grants every action on a
    // resource. So *:* (super-admin), payment_gateways:* and concrete grants all
    // resolve correctly.
    const globalActions = permissions['*'] || []
    if (globalActions.includes('*') || globalActions.includes(action)) return true
    const resourcePermissions = permissions[resource] || []
    return resourcePermissions.includes(action) || resourcePermissions.includes('*')
  }
  
  const hasContextualPermission = (permission: string, context: PermissionContext): boolean => {
    const [resource, action] = permission.split(':')
    
    // Create a full context for evaluation including current user data
    const fullUserContext = {
      allRoles: userContext.value.allRoles,
      effectivePermissions: userContext.value.effectivePermissions,
      user: userContext.value.user,
      organizationContext: userContext.value.organizationContext
    }
    
    const perms = userContext.value.effectivePermissions
    const globalActions = perms['*'] || []
    const userPermissions = perms[resource] || []
    const granted = globalActions.includes('*') || globalActions.includes(action) ||
      userPermissions.includes(action) || userPermissions.includes('*')
    if (!granted) {
      return false
    }
    
    return evaluateContextualPermission(fullUserContext, permission, context)
  }
  
  const checkPermission = (
    resource: string, 
    action: string, 
    context?: PermissionContext
  ): PermissionCheckResult => {
    return checkPermissionDetailed(userContext.value.allRoles as UnifiedRole[], resource, action, context)
  }
  
  const getPermissions = (resource: string): string[] => {
    const permissions = effectivePermissions.value
    return permissions[resource] || []
  }
  
  const getAllPermissions = (): Record<string, string[]> => {
    return effectivePermissions.value
  }
  
  // Role category helpers
  const isSystemAdmin = computed(() => hasRole('system_admin'))
  // Agency administration — agency admin or owner (src/utils/agencyAdmin.ts).
  const isAgencyAdmin = computed(() => AGENCY_ADMIN_ROLE_SLUGS.some(slug => hasRole(slug)))
  const isAgencyOwner = computed(() => hasRole('agency_owner'))
  const isPropertyManager = computed(() => hasRole('property_manager'))
  const isFinanceManager = computed(() => hasRole('finance_manager'))
  const isLeasingAgent = computed(() => hasRole('leasing_agent'))
  const isPropertyOwner = computed(() => hasRole('property_owner'))
  const isRenter = computed(() => hasRole('renter') || hasRole('tenant'))
  const isVendor = computed(() => hasRole('vendor') || hasRole('contractor'))
  
  // Permission category helpers
  const canManageUsers = computed(() => hasPermission('users', 'create') || hasPermission('users', 'update'))
  const canManageProperties = computed(() => hasPermission('properties', 'create') || hasPermission('properties', 'update'))
  const canManageFinancials = computed(() => hasPermission('financial', 'create') || hasPermission('financial', 'update'))
  const canManageRoles = computed(() => hasPermission('roles', 'create') || hasPermission('roles', 'update'))
  const canViewReports = computed(() => hasPermission('reports', 'view'))
  const isSystemUser = computed(() => hasPermission('system', 'admin'))
  
  // Convenience methods for common permission patterns
  const canAccess = (feature: string): boolean => {
    // Map common features to permissions
    const featurePermissions: Record<string, string[]> = {
      'user_management': ['users:read', 'users:create'],
      'property_management': ['properties:read', 'properties:create'],
      'financial_management': ['financial:read', 'financial:create'],
      'maintenance': ['maintenance:read', 'maintenance:create'],
      'reports': ['reports:view'],
      'settings': ['system:admin', 'roles:read']
    }
    
    const requiredPermissions = featurePermissions[feature] || []
    return requiredPermissions.some(perm => {
      const [resource, action] = perm.split(':')
      return hasPermission(resource, action)
    })
  }
  
  const canManageUser = (targetUserId: string): boolean => {
    return hasContextualPermission('users:update', {
      userId: userContext.value.user.id,
      organizationId: userContext.value.organizationContext.organizationId,
      resourceId: targetUserId
    })
  }
  
  const canManageProperty = (propertyId: string, ownerId?: string): boolean => {
    return hasContextualPermission('properties:update', {
      userId: userContext.value.user.id,
      organizationId: userContext.value.organizationContext.organizationId,
      resourceId: propertyId,
      resourceOwner: ownerId
    })
  }
  
  // Role hierarchy utilities
  const getPrimaryRole = (): UnifiedRole => {
    return userContext.value.primaryRole as UnifiedRole
  }
  
  const getAllRoles = (): UnifiedRole[] => {
    return userContext.value.allRoles as UnifiedRole[]
  }
  
  const getRolesByCategory = (category: string): UnifiedRole[] => {
    return userContext.value.allRoles.filter(role => role.category === category) as UnifiedRole[]
  }
  
  const hasAnyRole = (...roleSlugs: string[]): boolean => {
    return roleSlugs.some(slug => hasRole(slug))
  }
  
  const hasAllRoles = (...roleSlugs: string[]): boolean => {
    return roleSlugs.every(slug => hasRole(slug))
  }

  const hasAnyPermission = (permission: string): boolean => {
    const [resource, action] = permission.split(':')
    return hasPermission(resource, action)
  }

  return {
    // Core permission checking
    hasRole: readonly(hasRole),
    hasPermission: readonly(hasPermission),
    hasAnyPermission: readonly(hasAnyPermission),
    hasContextualPermission: readonly(hasContextualPermission),
    checkPermission: readonly(checkPermission),
    
    // Permission getters
    getPermissions: readonly(getPermissions),
    getAllPermissions: readonly(getAllPermissions),
    effectivePermissions: readonly(effectivePermissions),
    
    // Role category helpers (computed)
    isSystemAdmin: readonly(isSystemAdmin),
    isAgencyAdmin: readonly(isAgencyAdmin),
    isAgencyOwner: readonly(isAgencyOwner),
    isPropertyManager: readonly(isPropertyManager),
    isFinanceManager: readonly(isFinanceManager),
    isLeasingAgent: readonly(isLeasingAgent),
    isPropertyOwner: readonly(isPropertyOwner),
    isRenter: readonly(isRenter),
    isVendor: readonly(isVendor),
    
    // Permission category helpers (computed)
    canManageUsers: readonly(canManageUsers),
    canManageProperties: readonly(canManageProperties),
    canManageFinancials: readonly(canManageFinancials),
    canManageRoles: readonly(canManageRoles),
    canViewReports: readonly(canViewReports),
    isSystemUser: readonly(isSystemUser),
    
    // Convenience methods
    canAccess: readonly(canAccess),
    canManageUser: readonly(canManageUser),
    canManageProperty: readonly(canManageProperty),
    
    // Role utilities
    getPrimaryRole: readonly(getPrimaryRole),
    getAllRoles: readonly(getAllRoles),
    getRolesByCategory: readonly(getRolesByCategory),
    hasAnyRole: readonly(hasAnyRole),
    hasAllRoles: readonly(hasAllRoles)
  }
}