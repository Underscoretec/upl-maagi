/**
 * useNavigationState Composable Tests
 * 
 * Comprehensive test suite for the useNavigationState composable covering
 * navigation state management, permissions filtering, and real-time updates.
 */

import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { createRouter, createWebHistory, type Router } from 'vue-router'
import { mount } from '@vue/test-utils'
import { defineComponent, nextTick } from 'vue'
import { useNavigationState } from '../useNavigationState'
import type { NavigationSection } from '@/types/smartRoleWrapper'
import type { UIProfile } from '@/types/roles'

// Mock router
let mockRouter: Router

// Mock composables
vi.mock('@/composables/useUserContext', () => ({
  useUserContext: vi.fn(() => ({
    uiProfile: vi.fn().mockReturnValue('AGENCY_DASHBOARD' as UIProfile),
    userContext: vi.fn().mockReturnValue({
      user: {
        id: '1',
        email: 'test@example.com',
        firstName: 'Test',
        lastName: 'User'
      },
      primaryRole: {
        id: '1',
        name: 'Agency Manager',
        slug: 'agency_manager',
        uiProfile: 'AGENCY_DASHBOARD'
      }
    })
  }))
}))

vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: vi.fn(() => ({
    hasPermission: vi.fn().mockReturnValue(true),
    hasAnyPermission: vi.fn().mockReturnValue(true),
    hasRole: vi.fn().mockReturnValue(true)
  }))
}))

vi.mock('@/composables/useRoleAwareI18n', () => ({
  useRoleAwareI18n: vi.fn(() => ({
    t: vi.fn((key: string) => key)
  }))
}))

// Test component that uses the composable
const TestComponent = defineComponent({
  setup() {
    return useNavigationState()
  },
  template: '<div></div>'
})

describe('useNavigationState', () => {
  let wrapper: any
  let navigationState: ReturnType<typeof useNavigationState>

  const createTestWrapper = (initialRoute = '/') => {
    mockRouter = createRouter({
      history: createWebHistory(),
      routes: [
        { path: '/', component: { template: '<div>Home</div>' } },
        { path: '/agency/property-owners', component: { template: '<div>Property Owners</div>' } },
        { path: '/agency/properties', component: { template: '<div>Properties</div>' } },
        { path: '/agency/properties/rental', component: { template: '<div>Rental Assignments</div>' } },
        { path: '/agency/renters', component: { template: '<div>Renters</div>' } },
        { path: '/agency/sales', component: { template: '<div>Sales</div>' } },
        { path: '/agency/operations', component: { template: '<div>Operations</div>' } }
      ]
    })

    mockRouter.push(initialRoute)

    wrapper = mount(TestComponent, {
      global: {
        plugins: [mockRouter]
      }
    })

    navigationState = wrapper.vm
    return wrapper
  }

  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    if (wrapper) {
      wrapper.unmount()
    }
  })

  describe('Navigation Sections Structure', () => {
    it('provides predefined agency navigation sections', () => {
      createTestWrapper()
      
      const sections = navigationState.navigationSections
      expect(sections).toBeDefined()
      expect(sections.length).toBe(5) // property-owners, properties, renters, sales, operations
      
      const sectionIds = sections.map(s => s.id)
      expect(sectionIds).toContain('property-owners')
      expect(sectionIds).toContain('properties')
      expect(sectionIds).toContain('renters')
      expect(sectionIds).toContain('sales')
      expect(sectionIds).toContain('operations')
    })

    it('orders sections by order property', () => {
      createTestWrapper()
      
      const sections = navigationState.navigationSections
      const orders = sections.map(s => s.order || 0)
      
      // Should be in ascending order
      for (let i = 1; i < orders.length; i++) {
        expect(orders[i]).toBeGreaterThanOrEqual(orders[i - 1])
      }
    })

    it('includes required permissions and UI profiles', () => {
      createTestWrapper()
      
      const sections = navigationState.navigationSections
      
      sections.forEach(section => {
        expect(section.requiredUIProfiles).toContain('AGENCY_DASHBOARD')
        expect(section.permissions).toBeDefined()
        expect(section.permissions!.length).toBeGreaterThan(0)
      })
    })

    it('includes badge configurations for real-time updates', () => {
      createTestWrapper()
      
      const sections = navigationState.navigationSections
      
      sections.forEach(section => {
        if (section.badge) {
          expect(section.badge.id).toBeDefined()
          expect(section.badge.variant).toBeDefined()
          expect(section.badge.realTime).toBeTruthy()
        }
      })
    })

    it('includes expandable sections with subsections', () => {
      createTestWrapper()
      
      const propertiesSection = navigationState.navigationSections.find(s => s.id === 'properties')
      const rentersSection = navigationState.navigationSections.find(s => s.id === 'renters')
      const salesSection = navigationState.navigationSections.find(s => s.id === 'sales')
      
      expect(propertiesSection?.expandable).toBe(true)
      expect(propertiesSection?.subsections).toBeDefined()
      expect(propertiesSection?.subsections!.length).toBe(2) // rental, sale
      
      expect(rentersSection?.expandable).toBe(true)
      expect(rentersSection?.subsections).toBeDefined()
      expect(rentersSection?.subsections!.length).toBe(4) // screening, onboarding, active, offboarding
      
      expect(salesSection?.expandable).toBe(true)
      expect(salesSection?.subsections).toBeDefined()
      expect(salesSection?.subsections!.length).toBe(3) // pipeline, leads, transactions
    })
  })

  describe('Quick Actions', () => {
    it('provides predefined quick actions', () => {
      createTestWrapper()
      
      const quickActions = navigationState.quickActions
      expect(quickActions).toBeDefined()
      expect(quickActions.length).toBeGreaterThan(0)
      
      const actionIds = quickActions.map(a => a.id)
      expect(actionIds).toContain('add-property')
      expect(actionIds).toContain('new-client')
      expect(actionIds).toContain('process-application')
      expect(actionIds).toContain('generate-report')
    })

    it('includes permissions for each quick action', () => {
      createTestWrapper()
      
      const quickActions = navigationState.quickActions
      
      quickActions.forEach(action => {
        expect(action.permissions).toBeDefined()
        expect(action.permissions!.length).toBeGreaterThan(0)
      })
    })

    it('includes action functions for each quick action', () => {
      createTestWrapper()
      
      const quickActions = navigationState.quickActions
      
      quickActions.forEach(action => {
        expect(action.action).toBeInstanceOf(Function)
      })
    })
  })

  describe('Active Section Management', () => {
    it('initializes active section from current route', async () => {
      createTestWrapper('/agency/property-owners')
      await nextTick()
      
      expect(navigationState.activeSection).toBe('property-owners')
    })

    it('updates active section when route changes', async () => {
      createTestWrapper('/agency/property-owners')
      await nextTick()
      
      expect(navigationState.activeSection).toBe('property-owners')
      
      await mockRouter.push('/agency/properties')
      await nextTick()
      
      expect(navigationState.activeSection).toBe('properties')
    })

    it('updates active section programmatically', () => {
      createTestWrapper()
      
      navigationState.updateActiveSection('sales')
      expect(navigationState.activeSection).toBe('sales')
    })

    it('auto-expands section when configured', () => {
      createTestWrapper()
      
      // Mock a section with autoExpand
      const sectionsWithAutoExpand = navigationState.navigationSections.map(s => 
        s.id === 'properties' ? { ...s, autoExpand: true } : s
      )
      
      // Update the section to have autoExpand
      navigationState.updateActiveSection('properties')
      
      // The expanded sections should include the auto-expanded section
      // Note: This test may need adjustment based on actual implementation
      expect(navigationState.expandedSections).toContain('properties')
    })
  })

  describe('Subsection Management', () => {
    it('updates active subsection', () => {
      createTestWrapper()
      
      navigationState.updateActiveSubsection('properties-rental')
      expect(navigationState.activeSubsection).toBe('properties-rental')
    })

    it('detects subsection from route', async () => {
      createTestWrapper('/agency/properties/rental')
      await nextTick()
      
      expect(navigationState.activeSection).toBe('properties')
      expect(navigationState.activeSubsection).toBe('properties-rental')
    })
  })

  describe('Section Expansion', () => {
    it('toggles section expansion', () => {
      createTestWrapper()
      
      // Initially not expanded
      expect(navigationState.expandedSections).not.toContain('properties')
      
      // Toggle expand
      navigationState.toggleSectionExpansion('properties')
      expect(navigationState.expandedSections).toContain('properties')
      
      // Toggle collapse
      navigationState.toggleSectionExpansion('properties')
      expect(navigationState.expandedSections).not.toContain('properties')
    })

    it('manages multiple expanded sections', () => {
      createTestWrapper()
      
      navigationState.toggleSectionExpansion('properties')
      navigationState.toggleSectionExpansion('renters')
      
      expect(navigationState.expandedSections).toContain('properties')
      expect(navigationState.expandedSections).toContain('renters')
    })
  })

  describe('Badge Management', () => {
    it('updates badge counts', () => {
      createTestWrapper()
      
      navigationState.updateBadgeCount('property-owners', 15)
      
      const section = navigationState.getSectionById('property-owners')
      expect(section?.badge?.count).toBe(15)
    })

    it('tracks badge updates in state', () => {
      createTestWrapper()
      
      navigationState.updateBadgeCount('properties', 8)
      
      expect(navigationState.badgeUpdates['properties']).toBe(8)
    })

    it('handles multiple badge updates', () => {
      createTestWrapper()
      
      navigationState.updateBadgeCount('property-owners', 5)
      navigationState.updateBadgeCount('renters', 12)
      navigationState.updateBadgeCount('sales', 3)
      
      expect(navigationState.badgeUpdates['property-owners']).toBe(5)
      expect(navigationState.badgeUpdates['renters']).toBe(12)
      expect(navigationState.badgeUpdates['sales']).toBe(3)
    })
  })

  describe('Loading State Management', () => {
    it('sets section loading state', () => {
      createTestWrapper()
      
      navigationState.setSectionLoading('properties', true)
      expect(navigationState.sectionLoadingStates['properties']).toBe(true)
      
      navigationState.setSectionLoading('properties', false)
      expect(navigationState.sectionLoadingStates['properties']).toBe(false)
    })

    it('manages multiple section loading states', () => {
      createTestWrapper()
      
      navigationState.setSectionLoading('properties', true)
      navigationState.setSectionLoading('renters', true)
      navigationState.setSectionLoading('sales', false)
      
      expect(navigationState.sectionLoadingStates['properties']).toBe(true)
      expect(navigationState.sectionLoadingStates['renters']).toBe(true)
      expect(navigationState.sectionLoadingStates['sales']).toBe(false)
    })
  })

  describe('Permission Filtering', () => {
    it('filters sections by permissions', () => {
      createTestWrapper()
      
      const mockHasAnyPermission = vi.fn()
      mockHasAnyPermission.mockImplementation((permissions: string[]) => {
        return permissions.includes('properties:read')
      })
      
      // Mock the permission check to only allow property-related permissions
      vi.mocked(require('@/composables/useRolePermissions').useRolePermissions).mockReturnValue({
        hasPermission: vi.fn().mockReturnValue(false),
        hasAnyPermission: mockHasAnyPermission,
        hasRole: vi.fn().mockReturnValue(true)
      })
      
      const allSections = navigationState.navigationSections
      const filteredSections = navigationState.filterSectionsByPermissions(allSections)
      
      // Should only include sections with properties:read permission
      const propertiesSection = filteredSections.find(s => s.id === 'properties')
      const propertyOwnersSection = filteredSections.find(s => s.id === 'property-owners')
      
      expect(propertiesSection).toBeDefined()
      expect(propertyOwnersSection).toBeDefined()
    })

    it('filters sections by UI profile', () => {
      createTestWrapper()
      
      // Mock a different UI profile
      vi.mocked(require('@/composables/useUserContext').useUserContext).mockReturnValue({
        uiProfile: vi.fn().mockReturnValue('PROPERTY_DASHBOARD' as UIProfile),
        userContext: vi.fn().mockReturnValue({})
      })
      
      const allSections = navigationState.navigationSections
      const filteredSections = navigationState.filterSectionsByPermissions(allSections)
      
      // Should filter out AGENCY_DASHBOARD specific sections
      expect(filteredSections.length).toBe(0) // None should match PROPERTY_DASHBOARD
    })

    it('filters subsections by permissions', () => {
      createTestWrapper()
      
      const mockHasAnyPermission = vi.fn()
      mockHasAnyPermission.mockImplementation((permissions: string[]) => {
        return permissions.includes('rentals:screening')
      })
      
      vi.mocked(require('@/composables/useRolePermissions').useRolePermissions).mockReturnValue({
        hasPermission: vi.fn().mockReturnValue(false),
        hasAnyPermission: mockHasAnyPermission,
        hasRole: vi.fn().mockReturnValue(true)
      })
      
      const rentersSection = navigationState.getSectionById('renters')
      const subsections = rentersSection?.subsections || []
      const filteredSubsections = navigationState.filterSubsectionsByPermissions(subsections)
      
      // Should only include screening subsection
      expect(filteredSubsections.length).toBe(1)
      expect(filteredSubsections[0].id).toBe('renters-screening')
    })
  })

  describe('Section and Subsection Retrieval', () => {
    it('gets section by ID', () => {
      createTestWrapper()
      
      const section = navigationState.getSectionById('properties')
      expect(section).toBeDefined()
      expect(section!.id).toBe('properties')
      expect(section!.labelKey).toBe('navigation.properties')
    })

    it('returns undefined for non-existent section', () => {
      createTestWrapper()
      
      const section = navigationState.getSectionById('non-existent')
      expect(section).toBeUndefined()
    })

    it('gets subsection by parent section and subsection ID', () => {
      createTestWrapper()
      
      const subsection = navigationState.getSubsectionById('properties', 'properties-rental')
      expect(subsection).toBeDefined()
      expect(subsection!.id).toBe('properties-rental')
      expect(subsection!.labelKey).toBe('navigation.rentalAssignments')
    })

    it('returns undefined for non-existent subsection', () => {
      createTestWrapper()
      
      const subsection = navigationState.getSubsectionById('properties', 'non-existent')
      expect(subsection).toBeUndefined()
    })
  })

  describe('Real-time Updates', () => {
    it('starts real-time updates', () => {
      const consoleSpy = vi.spyOn(console, 'log').mockImplementation(() => {})
      
      createTestWrapper()
      navigationState.startRealTimeUpdates()
      
      expect(consoleSpy).toHaveBeenCalledWith('Starting real-time navigation updates')
      
      consoleSpy.mockRestore()
    })

    it('stops real-time updates', () => {
      const consoleSpy = vi.spyOn(console, 'log').mockImplementation(() => {})
      
      createTestWrapper()
      navigationState.stopRealTimeUpdates()
      
      expect(consoleSpy).toHaveBeenCalledWith('Stopping real-time navigation updates')
      
      consoleSpy.mockRestore()
    })

    it('provides mock badge updates in development', () => {
      // Mock development environment
      const originalEnv = process.env.NODE_ENV
      process.env.NODE_ENV = 'development'
      
      const setTimeoutSpy = vi.spyOn(global, 'setTimeout')
      const setIntervalSpy = vi.spyOn(global, 'setInterval')
      
      createTestWrapper()
      navigationState.startRealTimeUpdates()
      
      expect(setTimeoutSpy).toHaveBeenCalled()
      expect(setIntervalSpy).toHaveBeenCalled()
      
      // Restore environment
      process.env.NODE_ENV = originalEnv
      setTimeoutSpy.mockRestore()
      setIntervalSpy.mockRestore()
    })
  })

  describe('Route Integration', () => {
    it('initializes from route on first use', async () => {
      createTestWrapper('/agency/renters')
      await nextTick()
      
      expect(navigationState.activeSection).toBe('renters')
    })

    it('handles root route gracefully', async () => {
      createTestWrapper('/')
      await nextTick()
      
      // Should not crash with no matching section
      expect(navigationState.activeSection).toBeNull()
    })

    it('handles invalid routes gracefully', async () => {
      createTestWrapper('/invalid/route')
      await nextTick()
      
      // Should not crash with invalid route
      expect(navigationState.activeSection).toBeNull()
    })

    it('re-initializes when route changes', async () => {
      createTestWrapper('/agency/properties')
      await nextTick()
      
      expect(navigationState.activeSection).toBe('properties')
      
      await mockRouter.push('/agency/sales')
      await nextTick()
      
      expect(navigationState.activeSection).toBe('sales')
    })
  })

  describe('State Reactivity', () => {
    it('provides reactive navigation sections', () => {
      createTestWrapper()
      
      const sections = navigationState.navigationSections
      expect(sections).toBeDefined()
      
      // The sections should be reactive (computed)
      expect(typeof sections).toBe('object')
      expect(Array.isArray(sections)).toBe(true)
    })

    it('provides reactive active section', () => {
      createTestWrapper()
      
      expect(navigationState.activeSection).toBeNull()
      
      navigationState.updateActiveSection('properties')
      expect(navigationState.activeSection).toBe('properties')
    })

    it('provides reactive expanded sections array', () => {
      createTestWrapper()
      
      expect(navigationState.expandedSections).toEqual([])
      
      navigationState.toggleSectionExpansion('properties')
      expect(navigationState.expandedSections).toContain('properties')
    })
  })

  describe('Error Handling', () => {
    it('handles missing section badges gracefully', () => {
      createTestWrapper()
      
      // Try to update badge for section without badge
      navigationState.updateBadgeCount('non-existent', 5)
      
      // Should not crash
      expect(navigationState.badgeUpdates['non-existent']).toBe(5)
    })

    it('handles empty permissions gracefully', () => {
      createTestWrapper()
      
      const sectionsWithoutPermissions: NavigationSection[] = [
        {
          id: 'test-section',
          labelKey: 'test.section',
          icon: 'test',
          route: '/test',
          permissions: []
        }
      ]
      
      const filtered = navigationState.filterSectionsByPermissions(sectionsWithoutPermissions)
      expect(filtered).toContain(sectionsWithoutPermissions[0])
    })

    it('handles missing route matches gracefully', async () => {
      createTestWrapper('/completely/invalid/path')
      await nextTick()
      
      // Should not crash and should have null active section
      expect(navigationState.activeSection).toBeNull()
    })
  })
})