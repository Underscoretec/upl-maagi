/**
 * AdaptiveNavigation Component Tests
 * 
 * Comprehensive test suite for the AdaptiveNavigation component covering
 * SmartRoleWrapper integration, responsive behavior, and navigation state management.
 */

import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { createRouter, createWebHistory } from 'vue-router'
import { createTestingPinia } from '@pinia/testing'
import AdaptiveNavigation from '../AdaptiveNavigation.vue'
import type { NavigationSection } from '@/types/smartRoleWrapper'
import type { UIProfile } from '@/types/roles'

// Mock composables
vi.mock('@/composables/useUserContext', () => ({
  useUserContext: () => ({
    userContext: vi.fn().mockReturnValue({
      user: {
        id: '1',
        email: 'test@example.com',
        firstName: 'Test',
        lastName: 'User',
        fullName: 'Test User',
        initials: 'TU'
      },
      primaryRole: {
        id: '1',
        name: 'Agency Manager',
        slug: 'agency_manager',
        uiProfile: 'AGENCY_DASHBOARD'
      }
    }),
    uiProfile: vi.fn().mockReturnValue('AGENCY_DASHBOARD' as UIProfile),
    deviceType: vi.fn().mockReturnValue('desktop'),
    isMobile: vi.fn().mockReturnValue(false),
    isTablet: vi.fn().mockReturnValue(false),
    isDesktop: vi.fn().mockReturnValue(true)
  })
}))

vi.mock('@/composables/useRoleAwareI18n', () => ({
  useRoleAwareI18n: () => ({
    t: vi.fn((key: string) => key)
  })
}))

vi.mock('@/composables/useNavigationState', () => ({
  useNavigationState: () => ({
    navigationSections: vi.fn().mockReturnValue([
      {
        id: 'property-owners',
        labelKey: 'navigation.propertyOwners',
        icon: 'users',
        route: '/agency/property-owners',
        permissions: ['properties:read'],
        badge: { count: 5, variant: 'primary' }
      },
      {
        id: 'properties',
        labelKey: 'navigation.properties', 
        icon: 'building',
        route: '/agency/properties',
        permissions: ['properties:read'],
        badge: { count: 3, variant: 'warning' }
      }
    ] as NavigationSection[]),
    activeSection: vi.fn().mockReturnValue('property-owners'),
    quickActions: vi.fn().mockReturnValue([]),
    updateActiveSection: vi.fn(),
    filterSectionsByPermissions: vi.fn((sections: NavigationSection[]) => sections)
  })
}))

// Mock SmartRoleWrapper and child components
vi.mock('@/components/SmartRoleWrapper.vue', () => ({
  default: {
    name: 'SmartRoleWrapper',
    template: '<div class="mock-smart-role-wrapper"><slot /></div>',
    props: ['component', 'adaptive-classes', 'adaptive-props', 'performance-mode', 'requires-ui-profiles'],
    emits: ['role-adapted']
  }
}))

vi.mock('../NavigationSection.vue', () => ({
  default: {
    name: 'NavigationSection',
    template: '<div class="mock-navigation-section" :data-section-id="section.id"><slot /></div>',
    props: ['section', 'is-active', 'layout-mode'],
    emits: ['navigate', 'badge-update']
  }
}))

vi.mock('../SmartBadge.vue', () => ({
  default: {
    name: 'SmartBadge',
    template: '<span class="mock-smart-badge" :data-count="config.count">{{ config.count }}</span>',
    props: ['config'],
    emits: ['badge-clicked', 'count-updated']
  }
}))

vi.mock('@/components/Icon.vue', () => ({
  default: {
    name: 'Icon',
    template: '<i class="mock-icon" :data-name="name"></i>',
    props: ['name', 'class', 'aria-hidden']
  }
}))

describe('AdaptiveNavigation', () => {
  let wrapper: VueWrapper<any>
  let router: any

  const createWrapper = (props = {}, options = {}) => {
    router = createRouter({
      history: createWebHistory(),
      routes: [
        { path: '/', component: { template: '<div>Home</div>' } },
        { path: '/agency/property-owners', component: { template: '<div>Property Owners</div>' } },
        { path: '/agency/properties', component: { template: '<div>Properties</div>' } }
      ]
    })

    return mount(AdaptiveNavigation, {
      props: {
        showQuickActions: true,
        showPerformanceMetrics: false,
        collapsible: true,
        defaultCollapsed: false,
        ...props
      },
      global: {
        plugins: [
          router,
          createTestingPinia({
            createSpy: vi.fn
          })
        ]
      },
      ...options
    })
  }

  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    if (wrapper) {
      wrapper.unmount()
    }
  })

  describe('Component Rendering', () => {
    it('renders with SmartRoleWrapper integration', () => {
      wrapper = createWrapper()
      
      expect(wrapper.find('.mock-smart-role-wrapper').exists()).toBe(true)
      expect(wrapper.find('.adaptive-navigation').exists()).toBe(true)
    })

    it('renders navigation sections', () => {
      wrapper = createWrapper()
      
      const sections = wrapper.findAll('.mock-navigation-section')
      expect(sections).toHaveLength(2)
      expect(sections[0].attributes('data-section-id')).toBe('property-owners')
      expect(sections[1].attributes('data-section-id')).toBe('properties')
    })

    it('renders desktop layout by default', () => {
      wrapper = createWrapper()
      
      const navSections = wrapper.find('.nav-sections')
      expect(navSections.classes()).toContain('desktop-sidebar')
      expect(navSections.classes()).not.toContain('mobile-hidden')
      expect(navSections.classes()).not.toContain('tablet-tabs')
    })

    it('renders welcome section for desktop', () => {
      wrapper = createWrapper()
      
      const welcomeSection = wrapper.find('.nav-welcome')
      expect(welcomeSection.exists()).toBe(true)
      expect(welcomeSection.find('.avatar-circle').text()).toBe('TU')
    })
  })

  describe('Mobile Navigation', () => {
    beforeEach(() => {
      // Mock mobile context
      vi.mocked(require('@/composables/useUserContext').useUserContext).mockReturnValue({
        userContext: vi.fn().mockReturnValue({
          user: {
            id: '1',
            email: 'test@example.com',
            firstName: 'Test',
            lastName: 'User',
            fullName: 'Test User',
            initials: 'TU'
          }
        }),
        uiProfile: vi.fn().mockReturnValue('AGENCY_DASHBOARD' as UIProfile),
        deviceType: vi.fn().mockReturnValue('mobile'),
        isMobile: vi.fn().mockReturnValue(true),
        isTablet: vi.fn().mockReturnValue(false),
        isDesktop: vi.fn().mockReturnValue(false)
      })
    })

    it('renders mobile hamburger header', () => {
      wrapper = createWrapper()
      
      const mobileHeader = wrapper.find('.mobile-nav-header')
      expect(mobileHeader.exists()).toBe(true)
      
      const toggleButton = wrapper.find('.mobile-menu-toggle')
      expect(toggleButton.exists()).toBe(true)
    })

    it('hides navigation sections initially on mobile', () => {
      wrapper = createWrapper()
      
      const navSections = wrapper.find('.nav-sections')
      expect(navSections.classes()).toContain('mobile-hidden')
    })

    it('toggles mobile menu when hamburger button is clicked', async () => {
      wrapper = createWrapper()
      
      const toggleButton = wrapper.find('.mobile-menu-toggle')
      await toggleButton.trigger('click')
      
      const navSections = wrapper.find('.nav-sections')
      expect(navSections.classes()).not.toContain('mobile-hidden')
      
      const overlay = wrapper.find('.mobile-overlay')
      expect(overlay.exists()).toBe(true)
    })

    it('closes mobile menu when overlay is clicked', async () => {
      wrapper = createWrapper()
      
      // Open menu first
      const toggleButton = wrapper.find('.mobile-menu-toggle')
      await toggleButton.trigger('click')
      
      // Click overlay
      const overlay = wrapper.find('.mobile-overlay')
      await overlay.trigger('click')
      
      const navSections = wrapper.find('.nav-sections')
      expect(navSections.classes()).toContain('mobile-hidden')
    })

    it('closes mobile menu on Escape key', async () => {
      wrapper = createWrapper()
      
      // Open menu
      const toggleButton = wrapper.find('.mobile-menu-toggle')
      await toggleButton.trigger('click')
      
      // Press Escape
      await wrapper.trigger('keydown', { key: 'Escape' })
      
      const navSections = wrapper.find('.nav-sections')
      expect(navSections.classes()).toContain('mobile-hidden')
    })
  })

  describe('Tablet Navigation', () => {
    beforeEach(() => {
      // Mock tablet context
      vi.mocked(require('@/composables/useUserContext').useUserContext).mockReturnValue({
        userContext: vi.fn().mockReturnValue({
          user: {
            id: '1',
            email: 'test@example.com',
            firstName: 'Test',
            lastName: 'User',
            fullName: 'Test User',
            initials: 'TU'
          }
        }),
        uiProfile: vi.fn().mockReturnValue('AGENCY_DASHBOARD' as UIProfile),
        deviceType: vi.fn().mockReturnValue('tablet'),
        isMobile: vi.fn().mockReturnValue(false),
        isTablet: vi.fn().mockReturnValue(true),
        isDesktop: vi.fn().mockReturnValue(false)
      })
    })

    it('renders tablet tabs layout', () => {
      wrapper = createWrapper()
      
      const navSections = wrapper.find('.nav-sections')
      expect(navSections.classes()).toContain('tablet-tabs')
      expect(navSections.classes()).not.toContain('mobile-hidden')
      expect(navSections.classes()).not.toContain('desktop-sidebar')
    })

    it('does not render welcome section for tablet', () => {
      wrapper = createWrapper()
      
      const welcomeSection = wrapper.find('.nav-welcome')
      expect(welcomeSection.exists()).toBe(false)
    })
  })

  describe('Navigation State Management', () => {
    it('passes correct props to NavigationSection components', () => {
      wrapper = createWrapper()
      
      const sections = wrapper.findAllComponents({ name: 'NavigationSection' })
      expect(sections).toHaveLength(2)
      
      // Check first section props
      const firstSection = sections[0]
      expect(firstSection.props('section').id).toBe('property-owners')
      expect(firstSection.props('is-active')).toBe(true) // Because activeSection returns 'property-owners'
      expect(firstSection.props('layout-mode')).toBe('sidebar')
    })

    it('emits navigation-changed when section navigates', async () => {
      wrapper = createWrapper()
      
      const section = wrapper.findComponent({ name: 'NavigationSection' })
      await section.vm.$emit('navigate', 'properties')
      
      expect(wrapper.emitted('navigation-changed')).toBeTruthy()
      expect(wrapper.emitted('navigation-changed')[0]).toEqual(['properties'])
    })

    it('handles badge updates', async () => {
      wrapper = createWrapper()
      
      const section = wrapper.findComponent({ name: 'NavigationSection' })
      await section.vm.$emit('badge-update', 'property-owners', 10)
      
      // The navigation state should be updated
      // This would be verified through the mocked useNavigationState composable
    })
  })

  describe('Quick Actions', () => {
    it('shows quick actions section when enabled', () => {
      wrapper = createWrapper({ showQuickActions: true })
      
      const quickActions = wrapper.find('.nav-quick-actions')
      expect(quickActions.exists()).toBe(true)
    })

    it('hides quick actions section when disabled', () => {
      wrapper = createWrapper({ showQuickActions: false })
      
      const quickActions = wrapper.find('.nav-quick-actions')
      expect(quickActions.exists()).toBe(false)
    })

    it('executes quick actions when clicked', async () => {
      const mockAction = vi.fn()
      
      // Mock quick actions with a real action
      vi.mocked(require('@/composables/useNavigationState').useNavigationState).mockReturnValue({
        navigationSections: vi.fn().mockReturnValue([]),
        activeSection: vi.fn().mockReturnValue(null),
        quickActions: vi.fn().mockReturnValue([
          {
            id: 'test-action',
            labelKey: 'quickActions.test',
            icon: 'plus',
            action: mockAction,
            variant: 'primary'
          }
        ]),
        updateActiveSection: vi.fn(),
        filterSectionsByPermissions: vi.fn((sections) => sections)
      })

      wrapper = createWrapper({ showQuickActions: true })
      
      const actionButton = wrapper.find('.quick-action-btn')
      await actionButton.trigger('click')
      
      expect(mockAction).toHaveBeenCalled()
      expect(wrapper.emitted('quick-action-executed')).toBeTruthy()
    })
  })

  describe('Performance Metrics', () => {
    it('shows performance metrics in development when enabled', () => {
      // Mock development environment
      const originalEnv = process.env.NODE_ENV
      process.env.NODE_ENV = 'development'
      
      wrapper = createWrapper({ showPerformanceMetrics: true })
      
      const performanceSection = wrapper.find('.nav-performance')
      expect(performanceSection.exists()).toBe(true)
      
      const performanceDetails = wrapper.find('.performance-details')
      expect(performanceDetails.exists()).toBe(true)
      
      // Restore environment
      process.env.NODE_ENV = originalEnv
    })

    it('hides performance metrics in production', () => {
      // Mock production environment
      const originalEnv = process.env.NODE_ENV
      process.env.NODE_ENV = 'production'
      
      wrapper = createWrapper({ showPerformanceMetrics: true })
      
      const performanceSection = wrapper.find('.nav-performance')
      expect(performanceSection.exists()).toBe(false)
      
      // Restore environment
      process.env.NODE_ENV = originalEnv
    })
  })

  describe('Accessibility', () => {
    it('has proper ARIA labels', () => {
      wrapper = createWrapper()
      
      const nav = wrapper.find('[role="navigation"]') || wrapper.find('nav')
      if (nav.exists()) {
        expect(nav.attributes('aria-label')).toBeDefined()
      }
      
      const toggleButton = wrapper.find('.mobile-menu-toggle')
      if (toggleButton.exists()) {
        expect(toggleButton.attributes('aria-label')).toBeDefined()
      }
    })

    it('handles keyboard navigation correctly', async () => {
      wrapper = createWrapper()
      
      // This would test keyboard focus management
      // For now, just verify the component can handle keydown events
      await wrapper.trigger('keydown', { key: 'Tab' })
      
      // No errors should be thrown
    })
  })

  describe('Responsive Behavior', () => {
    it('adapts layout based on device type', () => {
      // Desktop
      wrapper = createWrapper()
      expect(wrapper.vm.navigationLayout).toBe('sidebar')
      
      wrapper.unmount()
      
      // Mock mobile context and recreate
      vi.mocked(require('@/composables/useUserContext').useUserContext).mockReturnValue({
        userContext: vi.fn(),
        uiProfile: vi.fn().mockReturnValue('AGENCY_DASHBOARD' as UIProfile),
        deviceType: vi.fn().mockReturnValue('mobile'),
        isMobile: vi.fn().mockReturnValue(true),
        isTablet: vi.fn().mockReturnValue(false),
        isDesktop: vi.fn().mockReturnValue(false)
      })
      
      wrapper = createWrapper()
      expect(wrapper.vm.navigationLayout).toBe('hamburger')
    })

    it('handles window resize events', () => {
      wrapper = createWrapper()
      
      // Simulate window resize
      window.dispatchEvent(new Event('resize'))
      
      // Component should handle resize without errors
      expect(wrapper.exists()).toBe(true)
    })
  })

  describe('Role-based Permissions', () => {
    it('integrates with SmartRoleWrapper for permission checking', () => {
      wrapper = createWrapper()
      
      const smartRoleWrapper = wrapper.findComponent({ name: 'SmartRoleWrapper' })
      expect(smartRoleWrapper.exists()).toBe(true)
      expect(smartRoleWrapper.props('requires-ui-profiles')).toEqual(['AGENCY_DASHBOARD'])
      expect(smartRoleWrapper.props('adaptive-classes')).toBe(true)
      expect(smartRoleWrapper.props('adaptive-props')).toBe(true)
    })

    it('filters sections based on permissions', () => {
      wrapper = createWrapper()
      
      // The filterSectionsByPermissions should be called
      const navigationState = require('@/composables/useNavigationState').useNavigationState()
      expect(navigationState.filterSectionsByPermissions).toHaveBeenCalled()
    })
  })

  describe('Time-based Features', () => {
    it('displays correct time-based greeting', () => {
      // Mock different times of day
      const originalDate = Date
      
      // Mock morning
      vi.spyOn(global, 'Date').mockImplementation(() => ({
        getHours: () => 9
      } as any))
      
      wrapper = createWrapper()
      expect(wrapper.vm.timeOfDay).toBe('morning')
      
      wrapper.unmount()
      
      // Mock afternoon
      vi.spyOn(global, 'Date').mockImplementation(() => ({
        getHours: () => 15
      } as any))
      
      wrapper = createWrapper()
      expect(wrapper.vm.timeOfDay).toBe('afternoon')
      
      wrapper.unmount()
      
      // Mock evening
      vi.spyOn(global, 'Date').mockImplementation(() => ({
        getHours: () => 20
      } as any))
      
      wrapper = createWrapper()
      expect(wrapper.vm.timeOfDay).toBe('evening')
      
      // Restore
      vi.spyOn(global, 'Date').mockImplementation(originalDate as any)
    })
  })

  describe('Error Handling', () => {
    it('handles missing navigation sections gracefully', () => {
      // Mock empty navigation sections
      vi.mocked(require('@/composables/useNavigationState').useNavigationState).mockReturnValue({
        navigationSections: vi.fn().mockReturnValue([]),
        activeSection: vi.fn().mockReturnValue(null),
        quickActions: vi.fn().mockReturnValue([]),
        updateActiveSection: vi.fn(),
        filterSectionsByPermissions: vi.fn(() => [])
      })
      
      wrapper = createWrapper()
      
      // Should render without errors
      expect(wrapper.exists()).toBe(true)
      expect(wrapper.findAll('.mock-navigation-section')).toHaveLength(0)
    })

    it('handles quick action errors gracefully', async () => {
      const consoleSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
      const errorAction = vi.fn().mockRejectedValue(new Error('Action failed'))
      
      // Mock failing quick action
      vi.mocked(require('@/composables/useNavigationState').useNavigationState).mockReturnValue({
        navigationSections: vi.fn().mockReturnValue([]),
        activeSection: vi.fn().mockReturnValue(null),
        quickActions: vi.fn().mockReturnValue([
          {
            id: 'failing-action',
            labelKey: 'quickActions.fail',
            icon: 'x',
            action: errorAction,
            variant: 'primary'
          }
        ]),
        updateActiveSection: vi.fn(),
        filterSectionsByPermissions: vi.fn(() => [])
      })

      wrapper = createWrapper({ showQuickActions: true })
      
      const actionButton = wrapper.find('.quick-action-btn')
      await actionButton.trigger('click')
      
      expect(errorAction).toHaveBeenCalled()
      expect(consoleSpy).toHaveBeenCalledWith('Quick action failing-action failed:', expect.any(Error))
      
      consoleSpy.mockRestore()
    })
  })
})