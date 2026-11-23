/**
 * SmartRoleWrapper Component Tests
 * 
 * Comprehensive test suite for the SmartRoleWrapper component
 * covering role-based adaptations, permissions, caching, and UI behavior.
 */

import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { ref, nextTick } from 'vue'
import SmartRoleWrapper from '../../SmartRoleWrapper.vue'
import { UIProfile, RoleCategory } from '@/types/roles'
import type { RoleContext } from '@/types/smartRoleWrapper'

// Mock composables
const mockUserContext = {
  userContext: ref({
    user: {
      id: '1',
      email: 'test@example.com',
      firstName: 'Test',
      lastName: 'User',
      fullName: 'Test User'
    },
    primaryRole: {
      id: 'admin',
      name: 'Admin',
      slug: 'admin',
      category: RoleCategory.SYSTEM,
      uiProfile: UIProfile.ADMIN_DASHBOARD,
      organizationLevel: 1,
      permissions: []
    },
    allRoles: [{
      id: 'admin',
      name: 'Admin',
      slug: 'admin',
      category: RoleCategory.SYSTEM,
      uiProfile: UIProfile.ADMIN_DASHBOARD,
      organizationLevel: 1,
      permissions: []
    }],
    effectivePermissions: {},
    organizationContext: {
      organizationId: 'org1',
      organizationName: 'Test Organization',
      organizationType: 'agency' as const
    },
    userPreferences: {
      language: 'en' as const,
      layoutDensity: 'comfortable' as const,
      navigationStyle: 'sidebar' as const,
      workflowType: 'guided' as const,
      experienceLevel: 'intermediate' as const,
      enableQuickActions: true,
      theme: 'light' as const
    }
  }),
  uiProfile: ref(UIProfile.ADMIN_DASHBOARD),
  deviceType: ref('desktop' as const),
  isMobile: ref(false)
}

const mockRolePermissions = {
  hasPermission: vi.fn(() => true),
  hasRole: vi.fn(() => true),
  hasAnyRole: vi.fn(() => true),
  hasUIProfile: vi.fn(() => true)
}

const mockRoleAwareI18n = {
  t: vi.fn((key: string, params?: any) => {
    if (params) {
      return `${key} ${JSON.stringify(params)}`
    }
    return key
  })
}

const mockAdaptiveUI = {
  getAdaptiveClasses: vi.fn(() => 'adaptive-classes'),
  getAdaptiveProps: vi.fn(() => ({ 'data-adaptive': 'true' })),
  getCurrentDensity: vi.fn(() => 'comfortable'),
  getResponsiveClasses: vi.fn(() => 'responsive-classes')
}

// Mock RoleCache
const mockRoleCache = {
  get: vi.fn((key, factory) => factory()),
  set: vi.fn(),
  has: vi.fn(() => false),
  invalidate: vi.fn(),
  invalidateByEvent: vi.fn(),
  getStats: vi.fn(() => ({
    size: 10,
    hitCount: 8,
    missCount: 2,
    hitRate: 80,
    eventListeners: 5,
    memoryUsage: 1024,
    averageAccessTime: 2.5,
    totalEvictions: 0
  })),
  invalidatePattern: vi.fn()
}

vi.mock('@/utils/performance/RoleCache', () => ({
  RoleCache: vi.fn(() => mockRoleCache)
}))

// Mock composables
vi.mock('@/composables/useUserContext', () => ({
  useUserContext: () => mockUserContext
}))

vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: () => mockRolePermissions
}))

vi.mock('@/composables/useRoleAwareI18n', () => ({
  useRoleAwareI18n: () => mockRoleAwareI18n
}))

vi.mock('@/composables/useAdaptiveUI', () => ({
  useAdaptiveUI: () => mockAdaptiveUI
}))

// Mock Icon component
vi.mock('@/components/Icon.vue', () => ({
  default: {
    name: 'Icon',
    props: ['name', 'class'],
    template: '<span :class="$props.class">{{ name }}</span>'
  }
}))

describe('SmartRoleWrapper', () => {
  let wrapper: VueWrapper<any>

  beforeEach(() => {
    vi.clearAllMocks()
    
    // Reset mock implementations
    mockRolePermissions.hasPermission.mockReturnValue(true)
    mockRolePermissions.hasRole.mockReturnValue(true)
    mockRolePermissions.hasAnyRole.mockReturnValue(true)
    mockRolePermissions.hasUIProfile.mockReturnValue(true)
    mockRoleCache.get.mockImplementation((key, factory) => factory())
    mockRoleCache.has.mockReturnValue(false)
  })

  afterEach(() => {
    wrapper?.unmount()
  })

  describe('Basic Rendering', () => {
    it('renders component with default configuration', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div'
        },
        slots: {
          default: '<span>Test Content</span>'
        }
      })

      expect(wrapper.find('div').exists()).toBe(true)
      expect(wrapper.text()).toContain('Test Content')
    })

    it('renders string component correctly', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'section',
          componentProps: {
            'data-testid': 'test-section'
          }
        },
        slots: {
          default: '<p>Section Content</p>'
        }
      })

      const section = wrapper.find('section[data-testid="test-section"]')
      expect(section.exists()).toBe(true)
      expect(section.text()).toContain('Section Content')
    })

    it('applies adaptive classes when enabled', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          adaptiveClasses: true,
          layoutMode: 'dashboard',
          class: 'base-class'
        }
      })

      expect(mockAdaptiveUI.getAdaptiveClasses).toHaveBeenCalledWith({
        uiProfile: UIProfile.ADMIN_DASHBOARD,
        organizationLevel: 1,
        layoutMode: 'dashboard',
        componentType: 'wrapper',
        density: 'comfortable',
        theme: 'light',
        isMobile: false
      })

      expect(mockAdaptiveUI.getResponsiveClasses).toHaveBeenCalled()
      
      const element = wrapper.find('div')
      expect(element.classes()).toContain('base-class')
    })

    it('skips adaptive classes when disabled', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          adaptiveClasses: false,
          class: 'static-class'
        }
      })

      expect(mockAdaptiveUI.getAdaptiveClasses).not.toHaveBeenCalled()
      
      const element = wrapper.find('div')
      expect(element.classes()).toContain('static-class')
    })

    it('applies adaptive props when enabled', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          adaptiveProps: true,
          componentProps: {
            'data-base': 'value'
          }
        }
      })

      expect(mockAdaptiveUI.getAdaptiveProps).toHaveBeenCalledWith({
        uiProfile: UIProfile.ADMIN_DASHBOARD,
        organizationLevel: 1,
        layoutMode: 'default',
        performanceMode: 'standard',
        userPreferences: expect.objectContaining({
          language: 'en',
          layoutDensity: 'comfortable'
        }),
        deviceType: 'desktop'
      })

      const element = wrapper.find('div')
      expect(element.attributes('data-base')).toBe('value')
      expect(element.attributes('data-adaptive')).toBe('true')
    })

    it('skips adaptive props when disabled', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          adaptiveProps: false,
          componentProps: {
            'data-static': 'value'
          }
        }
      })

      expect(mockAdaptiveUI.getAdaptiveProps).not.toHaveBeenCalled()
      
      const element = wrapper.find('div')
      expect(element.attributes('data-static')).toBe('value')
      expect(element.attributes('data-adaptive')).toBeUndefined()
    })
  })

  describe('Permission-Based Access Control', () => {
    it('renders component when user has required permissions', () => {
      mockRolePermissions.hasPermission.mockReturnValue(true)
      mockRolePermissions.hasRole.mockReturnValue(true)

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          requiresPermissions: ['properties:read'],
          requiresRoles: ['admin']
        },
        slots: {
          default: '<span>Protected Content</span>'
        }
      })

      expect(wrapper.text()).toContain('Protected Content')
      expect(mockRolePermissions.hasPermission).toHaveBeenCalledWith('properties:read')
      expect(mockRolePermissions.hasRole).toHaveBeenCalledWith('admin')
    })

    it('shows fallback when user lacks permissions', () => {
      mockRolePermissions.hasPermission.mockReturnValue(false)
      mockRoleAwareI18n.t.mockReturnValue('Insufficient permissions')

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          requiresPermissions: ['admin:read'],
          showFallback: true,
          fallbackMessage: 'Access denied'
        },
        slots: {
          default: '<span>Protected Content</span>'
        }
      })

      expect(wrapper.text()).not.toContain('Protected Content')
      expect(wrapper.text()).toContain('Access denied')
      expect(wrapper.find('[role="alert"]').exists()).toBe(true)
    })

    it('shows fallback when user lacks required roles', () => {
      mockRolePermissions.hasRole.mockReturnValue(false)
      mockRoleAwareI18n.t.mockReturnValue('Insufficient role')

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          requiresRoles: ['admin'],
          showFallback: true
        }
      })

      expect(wrapper.find('[role="alert"]').exists()).toBe(true)
      expect(mockRolePermissions.hasRole).toHaveBeenCalledWith('admin')
    })

    it('respects UI profile restrictions', () => {
      mockRolePermissions.hasUIProfile.mockReturnValue(false)
      mockRoleAwareI18n.t.mockReturnValue('Insufficient UI profile')

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          requiresUIProfiles: [UIProfile.OWNER_PORTAL],
          showFallback: true
        }
      })

      expect(wrapper.find('[role="alert"]').exists()).toBe(true)
      expect(mockRolePermissions.hasUIProfile).toHaveBeenCalledWith(UIProfile.OWNER_PORTAL)
    })

    it('renders custom fallback component', () => {
      mockRolePermissions.hasPermission.mockReturnValue(false)

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          requiresPermissions: ['admin:read'],
          showFallback: true,
          fallbackComponent: 'section'
        },
        slots: {
          fallback: '<p>Custom fallback content</p>'
        }
      })

      expect(wrapper.find('section').exists()).toBe(true)
      expect(wrapper.text()).toContain('Custom fallback content')
    })
  })

  describe('Caching Behavior', () => {
    it('uses cache for classes computation', () => {
      mockRoleCache.get.mockImplementation((key, factory) => {
        if (key.includes('classes')) {
          return 'cached-classes'
        }
        return factory()
      })

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          adaptiveClasses: true
        }
      })

      expect(mockRoleCache.get).toHaveBeenCalledWith(
        expect.stringContaining('classes'),
        expect.any(Function),
        expect.objectContaining({
          ttl: 300000,
          priority: 'medium',
          invalidateOn: ['user_preferences_updated', 'theme_changed']
        })
      )
    })

    it('uses cache for props computation', () => {
      mockRoleCache.get.mockImplementation((key, factory) => {
        if (key.includes('props')) {
          return { 'data-cached': 'true' }
        }
        return factory()
      })

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          adaptiveProps: true
        }
      })

      expect(mockRoleCache.get).toHaveBeenCalledWith(
        expect.stringContaining('props'),
        expect.any(Function),
        expect.objectContaining({
          ttl: 300000,
          priority: 'medium',
          invalidateOn: ['user_preferences_updated', 'organization_changed']
        })
      )
    })

    it('emits cache events correctly', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          adaptiveClasses: true
        }
      })

      // Should emit cache-miss when cache doesn't have the key
      expect(wrapper.emitted('cache-miss')).toBeTruthy()
    })
  })

  describe('Performance Mode', () => {
    it('handles standard performance mode', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          performanceMode: 'standard',
          adaptiveProps: true
        }
      })

      expect(mockAdaptiveUI.getAdaptiveProps).toHaveBeenCalledWith(
        expect.objectContaining({
          performanceMode: 'standard'
        })
      )
    })

    it('handles optimized performance mode', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          performanceMode: 'optimized',
          adaptiveClasses: true
        }
      })

      expect(mockAdaptiveUI.getAdaptiveClasses).toHaveBeenCalled()
    })

    it('handles aggressive performance mode', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          performanceMode: 'aggressive',
          adaptiveClasses: true
        }
      })

      // In aggressive mode, should still use caching
      expect(mockRoleCache.get).toHaveBeenCalled()
    })
  })

  describe('Event Emission', () => {
    it('emits role-adapted event', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          adaptiveClasses: true
        }
      })

      const roleAdaptedEvents = wrapper.emitted('role-adapted')
      expect(roleAdaptedEvents).toBeTruthy()
      expect(roleAdaptedEvents?.[0]?.[0]).toMatchObject({
        baseClasses: undefined,
        baseProps: undefined,
        roleContext: expect.objectContaining({
          primaryRole: expect.any(Object),
          uiProfile: UIProfile.ADMIN_DASHBOARD
        }),
        layoutMode: 'default',
        componentType: 'wrapper'
      })
    })

    it('emits permission-denied event when access is restricted', () => {
      mockRolePermissions.hasPermission.mockReturnValue(false)

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          requiresPermissions: ['admin:read'],
          showFallback: false
        }
      })

      const permissionDeniedEvents = wrapper.emitted('permission-denied')
      expect(permissionDeniedEvents).toBeTruthy()
      expect(permissionDeniedEvents?.[0]?.[0]).toEqual(['admin:read'])
    })

    it('emits fallback-rendered event when fallback is shown', () => {
      mockRolePermissions.hasPermission.mockReturnValue(false)

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          requiresPermissions: ['admin:read'],
          showFallback: true,
          fallbackMessage: 'Access denied'
        }
      })

      const fallbackRenderedEvents = wrapper.emitted('fallback-rendered')
      expect(fallbackRenderedEvents).toBeTruthy()
      expect(fallbackRenderedEvents?.[0]?.[0]).toContain('Insufficient permissions')
    })
  })

  describe('Slot Handling', () => {
    it('forwards all slots to the wrapped component', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div'
        },
        slots: {
          default: '<span>Default slot</span>',
          header: '<h1>Header slot</h1>',
          footer: '<p>Footer slot</p>'
        }
      })

      expect(wrapper.text()).toContain('Default slot')
      expect(wrapper.text()).toContain('Header slot')
      expect(wrapper.text()).toContain('Footer slot')
    })

    it('renders fallback slot when permission denied', () => {
      mockRolePermissions.hasPermission.mockReturnValue(false)

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          requiresPermissions: ['admin:read'],
          showFallback: true,
          fallbackComponent: 'section'
        },
        slots: {
          default: '<span>Protected content</span>',
          fallback: '<div>Access restricted</div>'
        }
      })

      expect(wrapper.text()).not.toContain('Protected content')
      expect(wrapper.text()).toContain('Access restricted')
      expect(wrapper.find('section').exists()).toBe(true)
    })
  })

  describe('Error Handling', () => {
    it('handles component resolution errors gracefully', () => {
      const consoleSpy = vi.spyOn(console, 'error').mockImplementation(() => {})

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: null as any, // Invalid component
          showFallback: true,
          fallbackMessage: 'Component error'
        }
      })

      expect(wrapper.text()).toContain('Component error')
      
      consoleSpy.mockRestore()
    })

    it('handles permission check failures', () => {
      const consoleSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
      mockRolePermissions.hasPermission.mockImplementation(() => {
        throw new Error('Permission check failed')
      })
      mockRoleAwareI18n.t.mockReturnValue('Permission check failed')

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          requiresPermissions: ['test:read'],
          showFallback: true
        }
      })

      expect(wrapper.find('[role="alert"]').exists()).toBe(true)
      expect(wrapper.text()).toContain('Permission check failed')
      
      consoleSpy.mockRestore()
    })

    it('handles class adaptation errors', () => {
      const consoleSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
      mockAdaptiveUI.getAdaptiveClasses.mockImplementation(() => {
        throw new Error('Class adaptation failed')
      })

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          adaptiveClasses: true,
          class: 'fallback-class'
        }
      })

      // Should fallback to original class
      const element = wrapper.find('div')
      expect(element.classes()).toContain('fallback-class')
      
      consoleSpy.mockRestore()
    })

    it('handles props adaptation errors', () => {
      const consoleSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
      mockAdaptiveUI.getAdaptiveProps.mockImplementation(() => {
        throw new Error('Props adaptation failed')
      })

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          adaptiveProps: true,
          componentProps: {
            'data-fallback': 'true'
          }
        }
      })

      // Should fallback to original props
      const element = wrapper.find('div')
      expect(element.attributes('data-fallback')).toBe('true')
      
      consoleSpy.mockRestore()
    })
  })

  describe('Responsive Behavior', () => {
    it('adapts to mobile device', () => {
      mockUserContext.deviceType.value = 'mobile'
      mockUserContext.isMobile.value = true

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          adaptiveClasses: true
        }
      })

      expect(mockAdaptiveUI.getAdaptiveClasses).toHaveBeenCalledWith(
        expect.objectContaining({
          isMobile: true
        })
      )
    })

    it('uses different layout modes correctly', () => {
      const layoutModes = ['default', 'navigation', 'dashboard', 'form', 'modal'] as const

      layoutModes.forEach(mode => {
        wrapper = mount(SmartRoleWrapper, {
          props: {
            component: 'div',
            layoutMode: mode,
            adaptiveClasses: true
          }
        })

        expect(mockAdaptiveUI.getAdaptiveClasses).toHaveBeenCalledWith(
          expect.objectContaining({
            layoutMode: mode
          })
        )
      })
    })
  })

  describe('Component Exposure', () => {
    it('exposes cache stats', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div'
        }
      })

      const cacheStats = wrapper.vm.cacheStats()
      expect(cacheStats).toMatchObject({
        size: expect.any(Number),
        hitCount: expect.any(Number),
        missCount: expect.any(Number),
        hitRate: expect.any(Number)
      })
    })

    it('exposes performance metrics', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div'
        }
      })

      const performanceMetrics = wrapper.vm.performanceMetrics()
      expect(performanceMetrics).toMatchObject({
        totalAdaptations: expect.any(Number),
        averageTime: expect.any(Number),
        cacheHitRate: expect.any(Number)
      })
    })

    it('exposes role context', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div'
        }
      })

      const roleContext = wrapper.vm.roleContext()
      expect(roleContext).toMatchObject({
        user: expect.objectContaining({
          id: '1',
          fullName: 'Test User'
        }),
        primaryRole: expect.objectContaining({
          uiProfile: UIProfile.ADMIN_DASHBOARD
        }),
        uiProfile: UIProfile.ADMIN_DASHBOARD
      })
    })

    it('exposes adaptation config', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          class: 'test-class',
          componentProps: { 'data-test': 'true' }
        }
      })

      const adaptationConfig = wrapper.vm.adaptationConfig()
      expect(adaptationConfig).toMatchObject({
        baseClasses: 'test-class',
        baseProps: { 'data-test': 'true' },
        roleContext: expect.any(Object),
        layoutMode: 'default',
        componentType: 'wrapper'
      })
    })

    it('exposes permission status', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          requiresPermissions: ['test:read']
        }
      })

      const isPermitted = wrapper.vm.isPermitted()
      expect(typeof isPermitted).toBe('boolean')
    })

    it('allows cache invalidation', () => {
      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div'
        }
      })

      wrapper.vm.invalidateCache()
      expect(mockRoleCache.invalidatePattern).toHaveBeenCalled()
    })
  })

  describe('Integration with Different UI Profiles', () => {
    it('adapts for OWNER_PORTAL profile', () => {
      const ownerUserContext = {
        ...mockUserContext.userContext.value,
        primaryRole: {
          ...mockUserContext.userContext.value.primaryRole,
          uiProfile: UIProfile.OWNER_PORTAL
        }
      }
      mockUserContext.userContext.value = ownerUserContext
      mockUserContext.uiProfile.value = UIProfile.OWNER_PORTAL

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          adaptiveClasses: true
        }
      })

      expect(mockAdaptiveUI.getAdaptiveClasses).toHaveBeenCalledWith(
        expect.objectContaining({
          uiProfile: UIProfile.OWNER_PORTAL
        })
      )
    })

    it('adapts for RENTER_PORTAL profile', () => {
      const renterUserContext = {
        ...mockUserContext.userContext.value,
        primaryRole: {
          ...mockUserContext.userContext.value.primaryRole,
          uiProfile: UIProfile.RENTER_PORTAL
        }
      }
      mockUserContext.userContext.value = renterUserContext
      mockUserContext.uiProfile.value = UIProfile.RENTER_PORTAL

      wrapper = mount(SmartRoleWrapper, {
        props: {
          component: 'div',
          adaptiveProps: true
        }
      })

      expect(mockAdaptiveUI.getAdaptiveProps).toHaveBeenCalledWith(
        expect.objectContaining({
          uiProfile: UIProfile.RENTER_PORTAL
        })
      )
    })

    it('handles all UI profiles correctly', () => {
      const profiles = Object.values(UIProfile)

      profiles.forEach(profile => {
        const profileUserContext = {
          ...mockUserContext.userContext.value,
          primaryRole: {
            ...mockUserContext.userContext.value.primaryRole,
            uiProfile: profile
          }
        }
        mockUserContext.userContext.value = profileUserContext
        mockUserContext.uiProfile.value = profile

        wrapper = mount(SmartRoleWrapper, {
          props: {
            component: 'div',
            adaptiveClasses: true
          }
        })

        expect(mockAdaptiveUI.getAdaptiveClasses).toHaveBeenCalledWith(
          expect.objectContaining({
            uiProfile: profile
          })
        )
      })
    })
  })
})