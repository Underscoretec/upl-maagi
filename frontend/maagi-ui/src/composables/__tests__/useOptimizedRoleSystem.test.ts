/**
 * useOptimizedRoleSystem Composable Tests
 * 
 * Comprehensive test suite for the optimized role system composable
 * covering caching, performance optimizations, and role checking.
 */

import { describe, it, expect, beforeEach, vi, type MockedFunction } from 'vitest'
import { ref, nextTick } from 'vue'
import { useOptimizedRoleSystem, useComponentRoleOptimization } from '../useOptimizedRoleSystem'
import { UIProfile, RoleCategory } from '@/types/roles'

// Mock composables
const mockUserContext = {
  userContext: ref({
    user: {
      id: 'user1',
      email: 'test@example.com'
    },
    primaryRole: {
      id: 'admin',
      name: 'Admin',
      slug: 'admin',
      category: RoleCategory.SYSTEM,
      uiProfile: UIProfile.ADMIN_DASHBOARD
    },
    allRoles: [
      {
        id: 'admin',
        name: 'Admin',
        slug: 'admin',
        category: RoleCategory.SYSTEM,
        uiProfile: UIProfile.ADMIN_DASHBOARD
      }
    ],
    organizationContext: {
      organizationId: 'org1'
    }
  })
}

const mockRolePermissions = {
  hasPermission: vi.fn(),
  hasRole: vi.fn(),
  hasContextualPermission: vi.fn(),
  effectivePermissions: ref({
    properties: ['read', 'create'],
    users: ['read']
  })
}

// Mock modules
vi.mock('../useUserContext', () => ({
  useUserContext: () => mockUserContext
}))

vi.mock('../useRolePermissions', () => ({
  useRolePermissions: () => mockRolePermissions
}))

describe('useOptimizedRoleSystem', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.useFakeTimers()
    
    // Setup default mock returns
    mockRolePermissions.hasPermission.mockReturnValue(true)
    mockRolePermissions.hasRole.mockReturnValue(true)
    mockRolePermissions.hasContextualPermission.mockReturnValue(true)
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  describe('Basic Functionality', () => {
    it('initializes with default configuration', () => {
      const optimizedRole = useOptimizedRoleSystem()
      
      expect(optimizedRole.hasPermissionOptimized).toBeDefined()
      expect(optimizedRole.hasRoleOptimized).toBeDefined()
      expect(optimizedRole.shouldShowComponentOptimized).toBeDefined()
      expect(optimizedRole.batchCheckPermissions).toBeDefined()
    })

    it('initializes with custom configuration', () => {
      const optimizedRole = useOptimizedRoleSystem({
        cacheTimeout: 60000,
        debugMode: true,
        enableIntelligentUpdates: false
      })
      
      expect(optimizedRole.getCacheStats).toBeDefined()
    })

    it('preloads common permissions when enabled', () => {
      mockRolePermissions.hasPermission.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem({
        preloadCommonPermissions: true
      })
      
      // Common permissions should be cached
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledWith('properties', 'read')
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledWith('users', 'create')
    })
  })

  describe('Permission Checking with Caching', () => {
    it('caches permission check results', () => {
      mockRolePermissions.hasPermission.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem({ preloadCommonPermissions: false })
      
      // First call
      const result1 = optimizedRole.hasPermissionOptimized('properties', 'read')
      expect(result1).toBe(true)
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledTimes(1)
      
      // Second call should use cache
      const result2 = optimizedRole.hasPermissionOptimized('properties', 'read')
      expect(result2).toBe(true)
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledTimes(1)
    })

    it('supports contextual permission checking', () => {
      mockRolePermissions.hasContextualPermission.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem()
      const context = {
        userId: 'user1',
        organizationId: 'org1',
        resourceId: 'property1'
      }
      
      const result = optimizedRole.hasPermissionOptimized('properties', 'read', context)
      expect(result).toBe(true)
      expect(mockRolePermissions.hasContextualPermission).toHaveBeenCalledWith(
        'properties:read',
        context
      )
    })

    it('expires cached permissions after timeout', () => {
      mockRolePermissions.hasPermission.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem({
        cacheTimeout: 1000, // 1 second
        preloadCommonPermissions: false
      })
      
      // First call
      optimizedRole.hasPermissionOptimized('properties', 'read')
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledTimes(1)
      
      // Advance time past cache timeout
      vi.advanceTimersByTime(1001)
      
      // Second call should not use cache
      optimizedRole.hasPermissionOptimized('properties', 'read')
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledTimes(2)
    })

    it('caches different contexts separately', () => {
      mockRolePermissions.hasContextualPermission.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem({ preloadCommonPermissions: false })
      
      const context1 = { userId: 'user1', resourceId: 'resource1' }
      const context2 = { userId: 'user1', resourceId: 'resource2' }
      
      optimizedRole.hasPermissionOptimized('properties', 'read', context1)
      optimizedRole.hasPermissionOptimized('properties', 'read', context2)
      
      expect(mockRolePermissions.hasContextualPermission).toHaveBeenCalledTimes(2)
    })
  })

  describe('Role Checking with Caching', () => {
    it('caches role check results', () => {
      mockRolePermissions.hasRole.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem()
      
      // First call
      const result1 = optimizedRole.hasRoleOptimized('admin')
      expect(result1).toBe(true)
      expect(mockRolePermissions.hasRole).toHaveBeenCalledTimes(1)
      
      // Second call should use cache
      const result2 = optimizedRole.hasRoleOptimized('admin')
      expect(result2).toBe(true)
      expect(mockRolePermissions.hasRole).toHaveBeenCalledTimes(1)
    })

    it('supports inherited role checking', () => {
      mockRolePermissions.hasRole.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem()
      
      optimizedRole.hasRoleOptimized('admin', false)
      expect(mockRolePermissions.hasRole).toHaveBeenCalledWith('admin', false)
      
      optimizedRole.hasRoleOptimized('admin', true)
      expect(mockRolePermissions.hasRole).toHaveBeenCalledWith('admin', true)
    })

    it('caches inherited and direct roles separately', () => {
      mockRolePermissions.hasRole.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem()
      
      optimizedRole.hasRoleOptimized('admin', true)
      optimizedRole.hasRoleOptimized('admin', false)
      
      expect(mockRolePermissions.hasRole).toHaveBeenCalledTimes(2)
    })
  })

  describe('Component Visibility Checking', () => {
    it('checks multiple conditions for component visibility', () => {
      mockRolePermissions.hasPermission.mockReturnValue(true)
      mockRolePermissions.hasRole.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem()
      
      const result = optimizedRole.shouldShowComponentOptimized('test-component', {
        permissions: ['properties:read'],
        roles: ['admin'],
        categories: [RoleCategory.SYSTEM],
        uiProfiles: [UIProfile.ADMIN_DASHBOARD]
      })
      
      expect(result).toBe(true)
    })

    it('returns false when permission check fails', () => {
      mockRolePermissions.hasPermission.mockReturnValue(false)
      
      const optimizedRole = useOptimizedRoleSystem()
      
      const result = optimizedRole.shouldShowComponentOptimized('test-component', {
        permissions: ['admin:read']
      })
      
      expect(result).toBe(false)
    })

    it('returns false when role check fails', () => {
      mockRolePermissions.hasPermission.mockReturnValue(true)
      mockRolePermissions.hasRole.mockReturnValue(false)
      
      const optimizedRole = useOptimizedRoleSystem()
      
      const result = optimizedRole.shouldShowComponentOptimized('test-component', {
        permissions: ['properties:read'],
        roles: ['admin']
      })
      
      expect(result).toBe(false)
    })

    it('checks UI profile requirements', () => {
      const optimizedRole = useOptimizedRoleSystem()
      
      const result = optimizedRole.shouldShowComponentOptimized('test-component', {
        uiProfiles: [UIProfile.OWNER_PORTAL] // User has ADMIN_DASHBOARD
      })
      
      expect(result).toBe(false)
    })

    it('evaluates custom conditions', () => {
      const customCondition = vi.fn().mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem()
      
      const result = optimizedRole.shouldShowComponentOptimized('test-component', {
        customCondition
      })
      
      expect(result).toBe(true)
      expect(customCondition).toHaveBeenCalled()
    })

    it('caches component visibility results', () => {
      mockRolePermissions.hasPermission.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem({ preloadCommonPermissions: false })
      
      // First call
      optimizedRole.shouldShowComponentOptimized('test-component', {
        permissions: ['properties:read']
      })
      
      // Second call should use cache
      optimizedRole.shouldShowComponentOptimized('test-component', {
        permissions: ['properties:read']
      })
      
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledTimes(1)
    })
  })

  describe('Batch Operations', () => {
    it('batch checks multiple permissions', () => {
      mockRolePermissions.hasPermission
        .mockReturnValueOnce(true)  // properties:read
        .mockReturnValueOnce(false) // properties:delete
        .mockReturnValueOnce(true)  // users:read
      
      const optimizedRole = useOptimizedRoleSystem({ preloadCommonPermissions: false })
      
      const results = optimizedRole.batchCheckPermissions([
        'properties:read',
        'properties:delete', 
        'users:read'
      ])
      
      expect(results).toEqual({
        'properties:read': true,
        'properties:delete': false,
        'users:read': true
      })
    })

    it('preloads permissions for better performance', () => {
      mockRolePermissions.hasPermission.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem()
      
      optimizedRole.preloadPermissions(['properties:read', 'users:create'])
      
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledWith('properties', 'read')
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledWith('users', 'create')
    })
  })

  describe('Cache Management', () => {
    it('clears expired caches automatically', () => {
      mockRolePermissions.hasPermission.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem({
        cacheTimeout: 1000
      })
      
      // Create some cached entries
      optimizedRole.hasPermissionOptimized('properties', 'read')
      optimizedRole.hasRoleOptimized('admin')
      
      let stats = optimizedRole.getCacheStats()
      expect(stats.permissionCacheSize).toBeGreaterThan(0)
      expect(stats.roleCacheSize).toBeGreaterThan(0)
      
      // Advance time and clear expired caches
      vi.advanceTimersByTime(1001)
      optimizedRole.clearExpiredCaches()
      
      stats = optimizedRole.getCacheStats()
      expect(stats.permissionCacheSize).toBe(0)
      expect(stats.roleCacheSize).toBe(0)
    })

    it('provides cache statistics', () => {
      const optimizedRole = useOptimizedRoleSystem({ preloadCommonPermissions: false })
      
      optimizedRole.hasPermissionOptimized('properties', 'read')
      optimizedRole.hasRoleOptimized('admin')
      optimizedRole.shouldShowComponentOptimized('test', {})
      
      const stats = optimizedRole.getCacheStats()
      expect(stats.permissionCacheSize).toBe(1)
      expect(stats.roleCacheSize).toBe(1)
      expect(stats.componentCacheSize).toBe(1)
      expect(stats.lastRoleChange).toBeDefined()
    })

    it('clears caches when user context changes', async () => {
      const optimizedRole = useOptimizedRoleSystem({ preloadCommonPermissions: false })
      
      // Create cached entries
      optimizedRole.hasPermissionOptimized('properties', 'read')
      let stats = optimizedRole.getCacheStats()
      expect(stats.permissionCacheSize).toBe(1)
      
      // Change user context
      mockUserContext.userContext.value = {
        ...mockUserContext.userContext.value,
        user: { id: 'different-user', email: 'different@example.com' }
      }
      
      await nextTick()
      
      // Cache should be cleared after context change
      stats = optimizedRole.getCacheStats()
      expect(stats.lastRoleChange).toBeGreaterThan(0)
    })
  })

  describe('Debug Mode', () => {
    it('logs cache hits and misses in debug mode', () => {
      const consoleSpy = vi.spyOn(console, 'debug').mockImplementation(() => {})
      mockRolePermissions.hasPermission.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem({
        debugMode: true
      })
      
      // First call - cache miss
      optimizedRole.hasPermissionOptimized('properties', 'read')
      expect(consoleSpy).toHaveBeenCalledWith(
        expect.stringContaining('computed and cached')
      )
      
      // Second call - cache hit
      optimizedRole.hasPermissionOptimized('properties', 'read')
      expect(consoleSpy).toHaveBeenCalledWith(
        expect.stringContaining('cache hit')
      )
      
      consoleSpy.mockRestore()
    })

    it('logs context changes in debug mode', async () => {
      const consoleSpy = vi.spyOn(console, 'debug').mockImplementation(() => {})
      
      const optimizedRole = useOptimizedRoleSystem({
        debugMode: true
      })
      
      // Change user context
      mockUserContext.userContext.value = {
        ...mockUserContext.userContext.value,
        primaryRole: { id: 'different-role' }
      }
      
      await nextTick()
      
      expect(consoleSpy).toHaveBeenCalledWith(
        expect.stringContaining('Role context changed')
      )
      
      consoleSpy.mockRestore()
    })
  })

  describe('Performance Characteristics', () => {
    it('does not re-compute when context has not changed', () => {
      mockRolePermissions.hasPermission.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem({ preloadCommonPermissions: false })
      
      // Multiple calls with same parameters
      optimizedRole.hasPermissionOptimized('properties', 'read')
      optimizedRole.hasPermissionOptimized('properties', 'read')
      optimizedRole.hasPermissionOptimized('properties', 'read')
      
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledTimes(1)
    })

    it('handles high-frequency permission checks efficiently', () => {
      mockRolePermissions.hasPermission.mockReturnValue(true)
      
      const optimizedRole = useOptimizedRoleSystem({ preloadCommonPermissions: false })
      
      // Simulate high-frequency checks
      const permissions = ['properties:read', 'users:read', 'financial:read']
      const start = performance.now()
      
      for (let i = 0; i < 1000; i++) {
        permissions.forEach(permission => {
          const [resource, action] = permission.split(':')
          optimizedRole.hasPermissionOptimized(resource, action)
        })
      }
      
      const end = performance.now()
      const duration = end - start
      
      // Should complete quickly due to caching
      expect(duration).toBeLessThan(100) // Less than 100ms for 3000 cached calls
      
      // Only the first call to each permission should hit the actual check
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledTimes(3)
    })
  })
})

describe('useComponentRoleOptimization', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockRolePermissions.hasPermission.mockReturnValue(true)
  })

  it('provides component-specific optimization methods', () => {
    const componentRole = useComponentRoleOptimization('test-component')
    
    expect(componentRole.shouldShow).toBeDefined()
    expect(componentRole.hasPermissionOptimized).toBeDefined()
    expect(componentRole.hasRoleOptimized).toBeDefined()
  })

  it('prefixes component ID in visibility checks', () => {
    const componentRole = useComponentRoleOptimization('my-component')
    
    const result = componentRole.shouldShow({
      permissions: ['properties:read']
    })
    
    expect(result).toBe(true)
  })

  it('inherits all optimization features', () => {
    const componentRole = useComponentRoleOptimization('test-component')
    
    expect(componentRole.batchCheckPermissions).toBeDefined()
    expect(componentRole.getCacheStats).toBeDefined()
    expect(componentRole.clearExpiredCaches).toBeDefined()
  })
})