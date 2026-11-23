/**
 * Enhanced Role-Based Router Guards
 * 
 * Provides routing guards that work with the unified role system,
 * supporting both legacy User and EnhancedUser formats.
 */

import { AGENCY_ADMIN_ROLES } from '@/utils/agencyAdmin'
import type { RouteLocationNormalized, NavigationGuardNext } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import type { UnifiedRole, RoleCategory, UIProfile } from '@/types/roles'

/**
 * Route meta type for role-based permissions
 */
export interface RoleRouteMetadata {
  requiresAuth?: boolean
  requiresRole?: string | string[]
  requiresPermission?: {
    resource: string
    action: string
  }
  requiresCategory?: RoleCategory | RoleCategory[]
  requiresUIProfile?: UIProfile | UIProfile[]
  requiresOrganizationType?: 'agency' | 'individual_owner' | 'service_provider'
  fallbackRoute?: string
}

/**
 * Enhanced authentication guard that supports the unified role system
 */
export async function enhancedRequireAuth(
  to: RouteLocationNormalized,
  from: RouteLocationNormalized,
  next: NavigationGuardNext
) {
  const authStore = useAuthStore()
  
  // Initialize auth store if not already done
  if (!authStore.isInitialized) {
    await authStore.initialize()
  }
  
  // Check if user is authenticated
  if (!authStore.isAuthenticated) {
    next({
      name: 'login',
      query: { redirect: to.fullPath }
    })
    return
  }
  
  next()
}

/**
 * Role-based guard that checks if user has required role
 */
export function requireRole(...roleNames: string[]) {
  return async (
    to: RouteLocationNormalized,
    from: RouteLocationNormalized,
    next: NavigationGuardNext
  ) => {
    await enhancedRequireAuth(to, from, () => {})
    
    const authStore = useAuthStore()
    
    if (!authStore.isAuthenticated) {
      next({
        name: 'login',
        query: { redirect: to.fullPath }
      })
      return
    }
    
    // Check if user has any of the required roles
    const hasRole = authStore.hasRole(...roleNames)
    
    if (!hasRole) {
      const fallback = (to.meta as RoleRouteMetadata)?.fallbackRoute || 'dashboard'
      next({ name: fallback })
      return
    }
    
    next()
  }
}

/**
 * Permission-based guard that checks specific resource/action permissions
 */
export function requirePermission(resource: string, action: string) {
  return async (
    to: RouteLocationNormalized,
    from: RouteLocationNormalized,
    next: NavigationGuardNext
  ) => {
    await enhancedRequireAuth(to, from, () => {})
    
    const authStore = useAuthStore()
    
    if (!authStore.isAuthenticated) {
      next({
        name: 'login',
        query: { redirect: to.fullPath }
      })
      return
    }
    
    // Check if user has the required permission
    const hasPermission = authStore.hasPermission(resource, action)
    
    if (!hasPermission) {
      const fallback = (to.meta as RoleRouteMetadata)?.fallbackRoute || 'dashboard'
      next({ name: fallback })
      return
    }
    
    next()
  }
}

/**
 * Category-based guard that checks role category
 */
export function requireCategory(...categories: RoleCategory[]) {
  return async (
    to: RouteLocationNormalized,
    from: RouteLocationNormalized,
    next: NavigationGuardNext
  ) => {
    await enhancedRequireAuth(to, from, () => {})
    
    const authStore = useAuthStore()
    
    if (!authStore.isAuthenticated || !authStore.user) {
      next({
        name: 'login',
        query: { redirect: to.fullPath }
      })
      return
    }
    
    // Check if user's primary role matches any required category
    const primaryRole = authStore.primaryRole
    const hasCategory = primaryRole && categories.includes(primaryRole.category)
    
    // Fallback for legacy users
    if (!hasCategory && !authStore.isEnhancedUser) {
      // Allow access for legacy users for backward compatibility
      console.warn('Category check skipped for legacy user')
      next()
      return
    }
    
    if (!hasCategory) {
      const fallback = (to.meta as RoleRouteMetadata)?.fallbackRoute || 'dashboard'
      next({ name: fallback })
      return
    }
    
    next()
  }
}

/**
 * UI Profile-based guard that checks if user's UI profile matches required profile
 */
export function requireUIProfile(...profiles: UIProfile[]) {
  return async (
    to: RouteLocationNormalized,
    from: RouteLocationNormalized,
    next: NavigationGuardNext
  ) => {
    await enhancedRequireAuth(to, from, () => {})
    
    const authStore = useAuthStore()
    
    if (!authStore.isAuthenticated) {
      next({
        name: 'login',
        query: { redirect: to.fullPath }
      })
      return
    }
    
    // Check if user's UI profile matches any required profile
    const uiProfile = authStore.uiProfile
    const hasProfile = uiProfile && profiles.includes(uiProfile)
    
    // Fallback for legacy users
    if (!hasProfile && !authStore.isEnhancedUser) {
      // Allow access for legacy users for backward compatibility
      console.warn('UI Profile check skipped for legacy user')
      next()
      return
    }
    
    if (!hasProfile) {
      const fallback = (to.meta as RoleRouteMetadata)?.fallbackRoute || 'dashboard'
      next({ name: fallback })
      return
    }
    
    next()
  }
}

/**
 * Organization type-based guard
 */
export function requireOrganizationType(...types: ('agency' | 'individual_owner' | 'service_provider')[]) {
  return async (
    to: RouteLocationNormalized,
    from: RouteLocationNormalized,
    next: NavigationGuardNext
  ) => {
    await enhancedRequireAuth(to, from, () => {})
    
    const authStore = useAuthStore()
    
    if (!authStore.isAuthenticated) {
      next({
        name: 'login',
        query: { redirect: to.fullPath }
      })
      return
    }
    
    // Check if user's organization type matches any required type
    const orgType = authStore.organizationType
    const hasType = orgType && types.includes(orgType)
    
    // Fallback for legacy users
    if (!hasType && !authStore.isEnhancedUser) {
      // Allow access for legacy users for backward compatibility
      console.warn('Organization type check skipped for legacy user')
      next()
      return
    }
    
    if (!hasType) {
      const fallback = (to.meta as RoleRouteMetadata)?.fallbackRoute || 'dashboard'
      next({ name: fallback })
      return
    }
    
    next()
  }
}

/**
 * Composite guard that checks multiple criteria based on route metadata
 */
export function enhancedRouteGuard() {
  return async (
    to: RouteLocationNormalized,
    from: RouteLocationNormalized,
    next: NavigationGuardNext
  ) => {
    const meta = to.meta as RoleRouteMetadata
    
    // Skip if no requirements
    if (!meta.requiresAuth) {
      next()
      return
    }
    
    // Check authentication first
    await enhancedRequireAuth(to, from, () => {})
    
    const authStore = useAuthStore()
    
    if (!authStore.isAuthenticated) {
      next({
        name: 'login',
        query: { redirect: to.fullPath }
      })
      return
    }
    
    // Check role requirements
    if (meta.requiresRole) {
      const requiredRoles = Array.isArray(meta.requiresRole) ? meta.requiresRole : [meta.requiresRole]
      const hasRole = authStore.hasRole(...requiredRoles)
      
      if (!hasRole) {
        const fallback = meta.fallbackRoute || 'dashboard'
        next({ name: fallback })
        return
      }
    }
    
    // Check permission requirements
    if (meta.requiresPermission) {
      const { resource, action } = meta.requiresPermission
      const hasPermission = authStore.hasPermission(resource, action)
      
      if (!hasPermission) {
        const fallback = meta.fallbackRoute || 'dashboard'
        next({ name: fallback })
        return
      }
    }
    
    // Check category requirements
    if (meta.requiresCategory && authStore.isEnhancedUser && authStore.primaryRole) {
      const requiredCategories = Array.isArray(meta.requiresCategory) ? meta.requiresCategory : [meta.requiresCategory]
      const hasCategory = requiredCategories.includes(authStore.primaryRole.category)
      
      if (!hasCategory) {
        const fallback = meta.fallbackRoute || 'dashboard'
        next({ name: fallback })
        return
      }
    }
    
    // Check UI Profile requirements
    if (meta.requiresUIProfile && authStore.uiProfile) {
      const requiredProfiles = Array.isArray(meta.requiresUIProfile) ? meta.requiresUIProfile : [meta.requiresUIProfile]
      const hasProfile = requiredProfiles.includes(authStore.uiProfile)
      
      if (!hasProfile) {
        const fallback = meta.fallbackRoute || 'dashboard'
        next({ name: fallback })
        return
      }
    }
    
    // Check organization type requirements
    if (meta.requiresOrganizationType && authStore.organizationType) {
      if (authStore.organizationType !== meta.requiresOrganizationType) {
        const fallback = meta.fallbackRoute || 'dashboard'
        next({ name: fallback })
        return
      }
    }
    
    next()
  }
}

/**
 * Admin-only guard (convenience function)
 */
export const requireAdmin = () => requireRole('System Administrator', 'admin', 'system_admin')

/** Agency administration (agency admin or owner) — the agency settings pages. */
export const requireAgencyAdmin = () => requireRole(...AGENCY_ADMIN_ROLES)

/**
 * Agency user guard (convenience function)
 */
export const requireAgencyUser = () => requireCategory('agency' as RoleCategory)

/**
 * External user guard (convenience function)
 */
export const requireExternalUser = () => requireCategory('external' as RoleCategory)