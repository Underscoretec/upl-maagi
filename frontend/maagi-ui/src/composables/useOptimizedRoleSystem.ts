/**
 * Optimized Role System Composable
 * 
 * Provides performance-optimized role checking with caching,
 * memoization, and intelligent re-rendering strategies.
 */

import { computed, ref, shallowRef, watchEffect, readonly, type Ref } from 'vue'
import { useUserContext } from './useUserContext'
import { useRolePermissions } from './useRolePermissions'
import type { UIProfile, RoleCategory, Permission, UnifiedRole, PermissionContext } from '@/types/roles'

// Performance optimization types
interface PermissionCache {
  [key: string]: {
    result: boolean
    timestamp: number
    contextHash?: string
  }
}

interface RoleCache {
  [roleSlug: string]: {
    hasRole: boolean
    timestamp: number
  }
}

interface ComponentVisibilityCache {
  [componentId: string]: {
    visible: boolean
    timestamp: number
    dependencies: string[]
  }
}

export interface OptimizedRoleConfig {
  cacheTimeout?: number // milliseconds
  enableIntelligentUpdates?: boolean
  debugMode?: boolean
  preloadCommonPermissions?: boolean
}

/**
 * Main optimized role system composable
 */
export function useOptimizedRoleSystem(config: OptimizedRoleConfig = {}) {
  // Configuration with defaults
  const {
    cacheTimeout = 30000, // 30 seconds
    enableIntelligentUpdates = true,
    debugMode = false,
    preloadCommonPermissions = true
  } = config

  // Base composables
  const userContext = useUserContext()
  const rolePermissions = useRolePermissions()

  // Performance caches
  const permissionCache = ref<PermissionCache>({})
  const roleCache = ref<RoleCache>({})
  const componentVisibilityCache = ref<ComponentVisibilityCache>({})
  const lastRoleChangeTimestamp = ref(Date.now())

  // Memoized computeds for expensive operations
  const memoizedUserContext = shallowRef(userContext.userContext.value)
  const memoizedEffectivePermissions = shallowRef(rolePermissions.effectivePermissions.value)

  // Update memoized values only when necessary
  watchEffect(() => {
    const currentContext = userContext.userContext.value
    const currentPermissions = rolePermissions.effectivePermissions.value
    
    // Check if context actually changed (deep comparison for critical fields)
    const contextChanged = 
      memoizedUserContext.value.primaryRole?.id !== currentContext.primaryRole?.id ||
      memoizedUserContext.value.user.id !== currentContext.user.id ||
      JSON.stringify(memoizedUserContext.value.allRoles.map(r => r.id)) !== 
      JSON.stringify(currentContext.allRoles.map(r => r.id))

    if (contextChanged) {
      memoizedUserContext.value = currentContext
      lastRoleChangeTimestamp.value = Date.now()
      clearExpiredCaches()
      
      if (debugMode) {
        console.debug('Role context changed, clearing caches')
      }
    }

    // Check if permissions changed
    const permissionsChanged = 
      JSON.stringify(memoizedEffectivePermissions.value) !== 
      JSON.stringify(currentPermissions)

    if (permissionsChanged) {
      memoizedEffectivePermissions.value = currentPermissions
      permissionCache.value = {}
      
      if (debugMode) {
        console.debug('Permissions changed, clearing permission cache')
      }
    }
  })

  /**
   * Optimized permission checking with caching
   */
  const hasPermissionOptimized = (
    resource: string, 
    action: string, 
    context?: PermissionContext
  ): boolean => {
    const cacheKey = `${resource}:${action}`
    const contextHash = context ? hashObject(context) : ''
    const fullCacheKey = context ? `${cacheKey}:${contextHash}` : cacheKey
    
    // Check cache
    const cached = permissionCache.value[fullCacheKey]
    const now = Date.now()
    
    if (cached && (now - cached.timestamp) < cacheTimeout) {
      if (debugMode) {
        console.debug(`Permission cache hit: ${fullCacheKey}`)
      }
      return cached.result
    }

    // Compute permission
    const result = context 
      ? rolePermissions.hasContextualPermission(`${resource}:${action}`, context)
      : rolePermissions.hasPermission(resource, action)

    // Cache result
    permissionCache.value[fullCacheKey] = {
      result,
      timestamp: now,
      contextHash
    }

    if (debugMode) {
      console.debug(`Permission computed and cached: ${fullCacheKey} = ${result}`)
    }

    return result
  }

  /**
   * Optimized role checking with caching
   */
  const hasRoleOptimized = (roleSlug: string, inherited = true): boolean => {
    const cacheKey = `${roleSlug}:${inherited}`
    const cached = roleCache.value[cacheKey]
    const now = Date.now()
    
    if (cached && (now - cached.timestamp) < cacheTimeout) {
      return cached.hasRole
    }

    const result = rolePermissions.hasRole(roleSlug, inherited)
    
    roleCache.value[cacheKey] = {
      hasRole: result,
      timestamp: now
    }

    return result
  }

  /**
   * Optimized component visibility checking
   */
  const shouldShowComponentOptimized = (
    componentId: string,
    conditions: {
      permissions?: string[]
      roles?: string[]
      categories?: RoleCategory[]
      uiProfiles?: UIProfile[]
      customCondition?: () => boolean
    }
  ): boolean => {
    const dependencies = [
      ...(conditions.permissions || []),
      ...(conditions.roles || []),
      ...(conditions.categories || []),
      ...(conditions.uiProfiles || [])
    ]

    const dependencyHash = hashObject({ dependencies, timestamp: lastRoleChangeTimestamp.value })
    const cached = componentVisibilityCache.value[componentId]
    const now = Date.now()

    if (cached && 
        (now - cached.timestamp) < cacheTimeout &&
        JSON.stringify(cached.dependencies) === JSON.stringify(dependencies)) {
      return cached.visible
    }

    // Compute visibility
    let visible = true

    // Check permissions
    if (conditions.permissions && conditions.permissions.length > 0) {
      visible = conditions.permissions.some(permission => {
        const [resource, action] = permission.split(':')
        return hasPermissionOptimized(resource, action)
      })
    }

    // Check roles
    if (visible && conditions.roles && conditions.roles.length > 0) {
      visible = conditions.roles.some(role => hasRoleOptimized(role))
    }

    // Check categories
    if (visible && conditions.categories && conditions.categories.length > 0) {
      const currentCategory = memoizedUserContext.value.primaryRole?.category
      visible = currentCategory ? conditions.categories.includes(currentCategory) : false
    }

    // Check UI profiles
    if (visible && conditions.uiProfiles && conditions.uiProfiles.length > 0) {
      const currentProfile = memoizedUserContext.value.primaryRole?.uiProfile
      visible = currentProfile ? conditions.uiProfiles.includes(currentProfile) : false
    }

    // Check custom condition
    if (visible && conditions.customCondition) {
      visible = conditions.customCondition()
    }

    // Cache result
    componentVisibilityCache.value[componentId] = {
      visible,
      timestamp: now,
      dependencies
    }

    return visible
  }

  /**
   * Batch permission checking for improved performance
   */
  const batchCheckPermissions = (permissions: string[]): Record<string, boolean> => {
    const results: Record<string, boolean> = {}
    
    permissions.forEach(permission => {
      const [resource, action] = permission.split(':')
      results[permission] = hasPermissionOptimized(resource, action)
    })

    return results
  }

  /**
   * Preload common permissions for better performance
   */
  const preloadPermissions = (permissions: string[]): void => {
    if (preloadCommonPermissions) {
      permissions.forEach(permission => {
        const [resource, action] = permission.split(':')
        hasPermissionOptimized(resource, action) // This will cache the result
      })
    }
  }

  /**
   * Clear expired cache entries
   */
  const clearExpiredCaches = (): void => {
    const now = Date.now()
    
    // Clear expired permission cache
    Object.keys(permissionCache.value).forEach(key => {
      const cached = permissionCache.value[key]
      if ((now - cached.timestamp) > cacheTimeout) {
        delete permissionCache.value[key]
      }
    })

    // Clear expired role cache
    Object.keys(roleCache.value).forEach(key => {
      const cached = roleCache.value[key]
      if ((now - cached.timestamp) > cacheTimeout) {
        delete roleCache.value[key]
      }
    })

    // Clear expired component cache
    Object.keys(componentVisibilityCache.value).forEach(key => {
      const cached = componentVisibilityCache.value[key]
      if ((now - cached.timestamp) > cacheTimeout) {
        delete componentVisibilityCache.value[key]
      }
    })
  }

  /**
   * Get cache statistics for debugging
   */
  const getCacheStats = () => {
    return {
      permissionCacheSize: Object.keys(permissionCache.value).length,
      roleCacheSize: Object.keys(roleCache.value).length,
      componentCacheSize: Object.keys(componentVisibilityCache.value).length,
      lastRoleChange: lastRoleChangeTimestamp.value
    }
  }

  // Preload common permissions
  if (preloadCommonPermissions) {
    const commonPermissions = [
      'properties:read', 'properties:create', 'properties:update',
      'users:read', 'users:create', 'users:update',
      'financial:read', 'financial:create',
      'maintenance:read', 'maintenance:create',
      'reports:view'
    ]
    preloadPermissions(commonPermissions)
  }

  return {
    // Optimized methods
    hasPermissionOptimized: readonly(hasPermissionOptimized),
    hasRoleOptimized: readonly(hasRoleOptimized),
    shouldShowComponentOptimized: readonly(shouldShowComponentOptimized),
    batchCheckPermissions: readonly(batchCheckPermissions),
    preloadPermissions: readonly(preloadPermissions),
    
    // Cache management
    clearExpiredCaches: readonly(clearExpiredCaches),
    getCacheStats: readonly(getCacheStats),
    
    // Memoized state
    memoizedUserContext: readonly(memoizedUserContext),
    memoizedEffectivePermissions: readonly(memoizedEffectivePermissions),
    
    // Legacy compatibility (delegates to optimized versions)
    hasPermission: readonly(hasPermissionOptimized),
    hasRole: readonly(hasRoleOptimized)
  }
}

/**
 * Stable cache key for an object. Uses the full serialization: a truncated
 * hash collides for contexts that differ only in trailing fields.
 */
function hashObject(obj: any): string {
  return JSON.stringify(obj)
}

/**
 * Hook for component-specific optimizations
 */
export function useComponentRoleOptimization(componentId: string) {
  const optimizedRole = useOptimizedRoleSystem()
  
  return {
    shouldShow: (conditions: Parameters<typeof optimizedRole.shouldShowComponentOptimized>[1]) =>
      optimizedRole.shouldShowComponentOptimized(componentId, conditions),
    ...optimizedRole
  }
}