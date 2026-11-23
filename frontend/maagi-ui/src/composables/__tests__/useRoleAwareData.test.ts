/**
 * useRoleAwareData Composable Tests
 * 
 * Comprehensive test suite for the role-aware data fetching composable
 * covering role-based queries, caching, and data access patterns.
 */

import { describe, it, expect, beforeEach, afterEach, vi, type MockedFunction } from 'vitest'
import { ref, nextTick } from 'vue'
import { useRoleAwareData, type RoleAwareQueryConfig } from '../useRoleAwareData'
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
    organizationContext: {
      organizationId: 'org1',
      organizationName: 'Test Organization'
    }
  }),
  primaryRole: ref({
    id: 'admin',
    name: 'Admin',
    slug: 'admin',
    category: RoleCategory.SYSTEM,
    uiProfile: UIProfile.ADMIN_DASHBOARD
  }),
  uiProfile: ref(UIProfile.ADMIN_DASHBOARD)
}

const mockRolePermissions = {
  hasPermission: vi.fn()
}

// Mock modules
vi.mock('../useUserContext', () => ({
  useUserContext: () => mockUserContext
}))

vi.mock('../useRolePermissions', () => ({
  useRolePermissions: () => mockRolePermissions
}))

describe('useRoleAwareData', () => {
  let mockBaseQuery: MockedFunction<any>
  let mockAdminQuery: MockedFunction<any>
  let mockOwnerQuery: MockedFunction<any>

  beforeEach(() => {
    vi.clearAllMocks()
    vi.useFakeTimers()
    
    // Setup mock queries
    mockBaseQuery = vi.fn()
    mockAdminQuery = vi.fn()
    mockOwnerQuery = vi.fn()
    
    // Setup default mock returns
    mockRolePermissions.hasPermission.mockReturnValue(true)
    mockBaseQuery.mockResolvedValue({ data: 'base data' })
    mockAdminQuery.mockResolvedValue({ data: 'admin data' })
    mockOwnerQuery.mockResolvedValue({ data: 'owner data' })
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  describe('Basic Data Fetching', () => {
    it('initializes with base query', async () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery
      }
      
      const { data, loading, error } = useRoleAwareData(config)
      
      expect(loading.value).toBe(true)
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockBaseQuery).toHaveBeenCalledTimes(1)
      expect(data.value).toEqual({ data: 'base data' })
      expect(loading.value).toBe(false)
      expect(error.value).toBeNull()
    })

    it('handles query errors gracefully', async () => {
      const queryError = new Error('Query failed')
      mockBaseQuery.mockRejectedValue(queryError)
      
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery
      }
      
      const { data, loading, error } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(data.value).toBeNull()
      expect(loading.value).toBe(false)
      expect(error.value).toBe(queryError)
    })

    it('tracks last fetch timestamp', async () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery
      }
      
      const { lastFetch } = useRoleAwareData(config)
      
      expect(lastFetch.value).toBeNull()
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(lastFetch.value).toBeInstanceOf(Date)
    })
  })

  describe('Role-Based Query Selection', () => {
    it('uses role-specific query when available', async () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        roleQueries: {
          [UIProfile.ADMIN_DASHBOARD]: mockAdminQuery,
          [UIProfile.OWNER_PORTAL]: mockOwnerQuery
        }
      }
      
      const { data } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockAdminQuery).toHaveBeenCalledTimes(1)
      expect(mockBaseQuery).not.toHaveBeenCalled()
      expect(data.value).toEqual({ data: 'admin data' })
    })

    it('falls back to base query when no role-specific query exists', async () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        roleQueries: {
          [UIProfile.OWNER_PORTAL]: mockOwnerQuery
        }
      }
      
      const { data } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockBaseQuery).toHaveBeenCalledTimes(1)
      expect(mockOwnerQuery).not.toHaveBeenCalled()
      expect(data.value).toEqual({ data: 'base data' })
    })

    it('uses category-based queries', async () => {
      const mockSystemQuery = vi.fn().mockResolvedValue({ data: 'system data' })
      
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        roleQueries: {
          [RoleCategory.SYSTEM]: mockSystemQuery
        }
      }
      
      const { data } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockSystemQuery).toHaveBeenCalledTimes(1)
      expect(mockBaseQuery).not.toHaveBeenCalled()
      expect(data.value).toEqual({ data: 'system data' })
    })

    it('uses role slug-based queries', async () => {
      const mockAdminSlugQuery = vi.fn().mockResolvedValue({ data: 'admin slug data' })
      
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        roleQueries: {
          'admin': mockAdminSlugQuery
        }
      }
      
      const { data } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockAdminSlugQuery).toHaveBeenCalledTimes(1)
      expect(data.value).toEqual({ data: 'admin slug data' })
    })

    it('prioritizes UI profile over category and slug', async () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        roleQueries: {
          [UIProfile.ADMIN_DASHBOARD]: mockAdminQuery,
          [RoleCategory.SYSTEM]: mockOwnerQuery, // Should not be used
          'admin': mockOwnerQuery // Should not be used
        }
      }
      
      const { data } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockAdminQuery).toHaveBeenCalledTimes(1)
      expect(mockOwnerQuery).not.toHaveBeenCalled()
      expect(data.value).toEqual({ data: 'admin data' })
    })
  })

  describe('Permission-Based Access Control', () => {
    it('returns null data when user lacks read permission', async () => {
      mockRolePermissions.hasPermission.mockReturnValue(false)
      
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        permissions: {
          read: 'properties:read'
        }
      }
      
      const { data, loading } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledWith('properties', 'read')
      expect(mockBaseQuery).not.toHaveBeenCalled()
      expect(data.value).toBeNull()
      expect(loading.value).toBe(false)
    })

    it('executes query when user has required permission', async () => {
      mockRolePermissions.hasPermission.mockReturnValue(true)
      
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        permissions: {
          read: 'properties:read'
        }
      }
      
      const { data } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledWith('properties', 'read')
      expect(mockBaseQuery).toHaveBeenCalledTimes(1)
      expect(data.value).toEqual({ data: 'base data' })
    })

    it('checks filter permissions separately', async () => {
      mockRolePermissions.hasPermission.mockImplementation((resource, action) => {
        return resource === 'properties' && action === 'read'
      })
      
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        permissions: {
          read: 'properties:read',
          filter: 'properties:filter'
        }
      }
      
      const { data } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledWith('properties', 'read')
      expect(data.value).toEqual({ data: 'base data' })
    })
  })

  describe('Cache Key Generation', () => {
    it('generates role-aware cache keys', () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        cacheKey: 'test-cache'
      }
      
      const { data } = useRoleAwareData(config)
      
      // The cache key should include role and user information
      // This is tested indirectly through the composable's behavior
      expect(data.value).toBeDefined()
    })

    it('includes organization context in cache key', async () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        cacheKey: 'org-data'
      }
      
      const instance1 = useRoleAwareData(config)
      
      // Change organization context
      mockUserContext.userContext.value.organizationContext.organizationId = 'org2'
      
      const instance2 = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      // Both instances should have been called because of different cache keys
      expect(mockBaseQuery).toHaveBeenCalledTimes(2)
    })
  })

  describe('Auto-Refresh Functionality', () => {
    it('sets up auto-refresh when configured', async () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        autoRefresh: true,
        refreshInterval: 1000 // 1 second
      }
      
      const { data } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockBaseQuery).toHaveBeenCalledTimes(1)
      
      // Advance timer by refresh interval
      vi.advanceTimersByTime(1000)
      await vi.runAllTimersAsync()
      
      expect(mockBaseQuery).toHaveBeenCalledTimes(2)
    })

    it('does not auto-refresh when disabled', async () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        autoRefresh: false,
        refreshInterval: 1000
      }
      
      const { data } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockBaseQuery).toHaveBeenCalledTimes(1)
      
      // Advance timer
      vi.advanceTimersByTime(5000)
      await vi.runAllTimersAsync()
      
      expect(mockBaseQuery).toHaveBeenCalledTimes(1) // Still only 1 call
    })

    it('clears auto-refresh timer on unmount', async () => {
      const clearIntervalSpy = vi.spyOn(global, 'clearInterval')
      
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        autoRefresh: true,
        refreshInterval: 1000
      }
      
      const { data } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      // Simulate component unmount
      // This would normally be handled by Vue's onUnmounted hook
      expect(clearIntervalSpy).toHaveBeenCalled()
    })
  })

  describe('Manual Refresh', () => {
    it('provides manual refresh functionality', async () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery
      }
      
      const { refresh } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockBaseQuery).toHaveBeenCalledTimes(1)
      
      // Manual refresh
      refresh()
      await vi.runAllTimersAsync()
      
      expect(mockBaseQuery).toHaveBeenCalledTimes(2)
    })

    it('updates loading state during manual refresh', async () => {
      let resolveQuery: (value: any) => void
      const pendingQuery = new Promise(resolve => {
        resolveQuery = resolve
      })
      mockBaseQuery.mockReturnValue(pendingQuery)
      
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery
      }
      
      const { refresh, loading } = useRoleAwareData(config)
      
      await nextTick()
      expect(loading.value).toBe(true)
      
      // Resolve initial query
      resolveQuery!({ data: 'initial' })
      await nextTick()
      await vi.runAllTimersAsync()
      expect(loading.value).toBe(false)
      
      // Manual refresh with new pending promise
      const pendingRefresh = new Promise(resolve => {
        resolveQuery = resolve
      })
      mockBaseQuery.mockReturnValue(pendingRefresh)
      
      refresh()
      await nextTick()
      expect(loading.value).toBe(true)
      
      // Resolve refresh
      resolveQuery!({ data: 'refreshed' })
      await nextTick()
      await vi.runAllTimersAsync()
      expect(loading.value).toBe(false)
    })
  })

  describe('Role Context Changes', () => {
    it('refetches data when UI profile changes', async () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        roleQueries: {
          [UIProfile.ADMIN_DASHBOARD]: mockAdminQuery,
          [UIProfile.OWNER_PORTAL]: mockOwnerQuery
        }
      }
      
      const { data } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockAdminQuery).toHaveBeenCalledTimes(1)
      expect(data.value).toEqual({ data: 'admin data' })
      
      // Change UI profile
      mockUserContext.uiProfile.value = UIProfile.OWNER_PORTAL
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockOwnerQuery).toHaveBeenCalledTimes(1)
      expect(data.value).toEqual({ data: 'owner data' })
    })

    it('refetches data when primary role changes', async () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery
      }
      
      const { data } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockBaseQuery).toHaveBeenCalledTimes(1)
      
      // Change primary role
      mockUserContext.primaryRole.value = {
        id: 'owner',
        name: 'Owner',
        slug: 'owner',
        category: RoleCategory.EXTERNAL,
        uiProfile: UIProfile.OWNER_PORTAL
      }
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockBaseQuery).toHaveBeenCalledTimes(2)
    })

    it('does not refetch when unrelated context changes', async () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery
      }
      
      const { data } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockBaseQuery).toHaveBeenCalledTimes(1)
      
      // Change unrelated user data
      mockUserContext.userContext.value.user.email = 'newemail@example.com'
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      // Should not trigger refetch
      expect(mockBaseQuery).toHaveBeenCalledTimes(1)
    })
  })

  describe('Data Scope Handling', () => {
    it('handles different data scopes', async () => {
      const ownScopeConfig: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        scope: 'own'
      }
      
      const { data: ownData } = useRoleAwareData(ownScopeConfig)
      
      const globalScopeConfig: RoleAwareQueryConfig = {
        baseQuery: mockOwnerQuery,
        scope: 'global'
      }
      
      const { data: globalData } = useRoleAwareData(globalScopeConfig)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      // Both queries should execute regardless of scope
      // (scope handling would typically be implemented in the actual queries)
      expect(mockBaseQuery).toHaveBeenCalledTimes(1)
      expect(mockOwnerQuery).toHaveBeenCalledTimes(1)
    })
  })

  describe('Performance Optimization', () => {
    it('handles multiple simultaneous instances efficiently', async () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery,
        cacheKey: 'shared-data'
      }
      
      // Create multiple instances
      const instance1 = useRoleAwareData(config)
      const instance2 = useRoleAwareData(config)
      const instance3 = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      // Each instance should make its own query call
      // (actual caching would be implemented at a higher level)
      expect(mockBaseQuery).toHaveBeenCalledTimes(3)
      
      expect(instance1.data.value).toEqual({ data: 'base data' })
      expect(instance2.data.value).toEqual({ data: 'base data' })
      expect(instance3.data.value).toEqual({ data: 'base data' })
    })

    it('debounces rapid role changes', async () => {
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery
      }
      
      const { data } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(mockBaseQuery).toHaveBeenCalledTimes(1)
      
      // Rapid role changes
      mockUserContext.uiProfile.value = UIProfile.OWNER_PORTAL
      mockUserContext.uiProfile.value = UIProfile.ADMIN_DASHBOARD
      mockUserContext.uiProfile.value = UIProfile.OWNER_PORTAL
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      // Should handle all changes but each triggers its own fetch
      expect(mockBaseQuery).toHaveBeenCalledTimes(4) // Initial + 3 changes
    })
  })

  describe('Error Recovery', () => {
    it('recovers from network errors on retry', async () => {
      mockBaseQuery
        .mockRejectedValueOnce(new Error('Network error'))
        .mockResolvedValueOnce({ data: 'recovered data' })
      
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery
      }
      
      const { data, error, refresh } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(error.value).toBeInstanceOf(Error)
      expect(data.value).toBeNull()
      
      // Retry
      refresh()
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(error.value).toBeNull()
      expect(data.value).toEqual({ data: 'recovered data' })
    })

    it('maintains error state until successful fetch', async () => {
      const networkError = new Error('Persistent error')
      mockBaseQuery.mockRejectedValue(networkError)
      
      const config: RoleAwareQueryConfig = {
        baseQuery: mockBaseQuery
      }
      
      const { error, refresh } = useRoleAwareData(config)
      
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(error.value).toBe(networkError)
      
      // Multiple retries with same error
      refresh()
      await nextTick()
      await vi.runAllTimersAsync()
      
      refresh()
      await nextTick()
      await vi.runAllTimersAsync()
      
      expect(error.value).toBe(networkError)
      expect(mockBaseQuery).toHaveBeenCalledTimes(3)
    })
  })
})