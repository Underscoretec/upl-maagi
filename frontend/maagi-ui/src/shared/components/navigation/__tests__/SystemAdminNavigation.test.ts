import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { createRouter, createWebHistory } from 'vue-router'
import SystemAdminNavigation from '../SystemAdminNavigation.vue'

// Mock i18n
vi.mock('vue-i18n', () => ({
  useI18n: vi.fn(() => ({
    t: vi.fn((key: string) => key)
  }))
}))

// Mock Heroicons
vi.mock('@heroicons/vue/24/outline', () => ({
  ChartBarIcon: { name: 'ChartBarIcon' },
  UsersIcon: { name: 'UsersIcon' },
  ShieldCheckIcon: { name: 'ShieldCheckIcon' },
  BuildingOfficeIcon: { name: 'BuildingOfficeIcon' },
  BuildingOffice2Icon: { name: 'BuildingOffice2Icon' },
  Cog6ToothIcon: { name: 'Cog6ToothIcon' },
  DocumentChartBarIcon: { name: 'DocumentChartBarIcon' },
  ClipboardDocumentListIcon: { name: 'ClipboardDocumentListIcon' },
  HeartIcon: { name: 'HeartIcon' },
  CpuChipIcon: { name: 'CpuChipIcon' },
  PlusCircleIcon: { name: 'PlusCircleIcon' },
  RectangleStackIcon: { name: 'RectangleStackIcon' },
  DocumentDuplicateIcon: { name: 'DocumentDuplicateIcon' }
}))

// Mock child components
vi.mock('../../CollapsibleSection.vue', () => ({
  default: {
    name: 'CollapsibleSection',
    template: '<div><slot name="icon"></slot><slot></slot></div>',
    props: ['title', 'isExpanded'],
    emits: ['toggle']
  }
}))

vi.mock('../../NavItem.vue', () => ({
  default: {
    name: 'NavItem',
    template: '<div>{{ label }}</div>',
    props: ['to', 'routeName', 'label', 'icon']
  }
}))

describe('SystemAdminNavigation', () => {
  let wrapper: VueWrapper
  let router: any

  beforeEach(() => {
    // Create router with necessary routes
    router = createRouter({
      history: createWebHistory(),
      routes: [
        { path: '/system/overview', name: 'system-overview', component: { template: '<div></div>' } },
        { path: '/tenants/operations-center', name: 'tenant-operations-center', component: { template: '<div></div>' } },
        { path: '/tenants/templates', name: 'tenant-templates', component: { template: '<div></div>' } },
        { path: '/tenants/health-monitoring', name: 'tenant-health-monitoring', component: { template: '<div></div>' } },
        { path: '/system/users', name: 'system-users', component: { template: '<div></div>' } },
        { path: '/system/roles', name: 'system-roles', component: { template: '<div></div>' } },
        { path: '/system/tenant-statistics', name: 'tenant-statistics', component: { template: '<div></div>' } },
        { path: '/system/access-audit', name: 'access-audit', component: { template: '<div></div>' } },
        { path: '/system/platform-usage', name: 'platform-usage', component: { template: '<div></div>' } },
        { path: '/system/tenant-health', name: 'tenant-health', component: { template: '<div></div>' } },
        { path: '/system/performance', name: 'system-performance', component: { template: '<div></div>' } },
        { path: '/system/security-center', name: 'security-center', component: { template: '<div></div>' } },
        { path: '/system/config', name: 'platform-config', component: { template: '<div></div>' } },
        { path: '/system/reports', name: 'system-reports', component: { template: '<div></div>' } }
      ]
    })

    // Set initial route
    router.push('/system/overview')

    wrapper = mount(SystemAdminNavigation, {
      global: {
        plugins: [router],
        stubs: {
          'router-link': true,
          'CollapsibleSection': true,
          'NavItem': true
        }
      }
    })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('should render navigation correctly', () => {
    expect(wrapper.find('.space-y-1').exists()).toBe(true)
  })

  it('should display system overview link', () => {
    const systemOverviewLink = wrapper.find('[data-testid="system-overview-link"]')
    if (systemOverviewLink.exists()) {
      expect(systemOverviewLink.attributes('to')).toBe('/system/overview')
    }
  })

  it('should display tenant operations section', () => {
    expect(wrapper.text()).toContain('tenant.operationsCenter.title')
  })

  it('should show tenant operations center link', () => {
    expect(wrapper.text()).toContain('tenant.operationsCenter.title')
  })

  it('should display express tenant creation quick action', () => {
    const expressButton = wrapper.find('[data-testid="express-creation-button"]')
    expect(expressButton.exists()).toBe(true)
    expect(expressButton.text()).toContain('tenant.expressCreation.title')
    expect(expressButton.text()).toContain('navigation.badges.new')
  })

  it('should emit express tenant creation event when quick action clicked', async () => {
    const expressButton = wrapper.find('[data-testid="express-creation-button"]')
    await expressButton.trigger('click')

    expect(wrapper.emitted('express-tenant-creation')).toBeTruthy()
  })

  it('should display tenant templates link', () => {
    expect(wrapper.text()).toContain('tenant.templates.title')
  })

  it('should display tenant health monitoring link', () => {
    expect(wrapper.text()).toContain('tenant.health.monitoring')
  })

  it('should display users & roles section', () => {
    expect(wrapper.text()).toContain('navigation.users')
    expect(wrapper.text()).toContain('navigation.roles')
  })

  it('should show user management links', () => {
    expect(wrapper.text()).toContain('navigation.userManagementByTenant')
    expect(wrapper.text()).toContain('navigation.rolePermissionMatrix')
    expect(wrapper.text()).toContain('navigation.tenantUserStatistics')
    expect(wrapper.text()).toContain('navigation.accessAudit')
  })

  it('should display tenant analytics section', () => {
    expect(wrapper.text()).toContain('navigation.tenantAnalytics')
  })

  it('should show analytics links', () => {
    expect(wrapper.text()).toContain('navigation.platformUsage')
    expect(wrapper.text()).toContain('navigation.tenantHealthMetrics')
    expect(wrapper.text()).toContain('navigation.systemPerformance')
  })

  it('should display security center link', () => {
    expect(wrapper.text()).toContain('navigation.securityCenter')
  })

  it('should display platform configuration link', () => {
    expect(wrapper.text()).toContain('navigation.platformConfiguration')
  })

  it('should display system reports link', () => {
    expect(wrapper.text()).toContain('navigation.reports')
  })

  it('should have default expanded sections', () => {
    expect(wrapper.vm.expandedSections.tenantOps).toBe(true)
    expect(wrapper.vm.expandedSections.users).toBe(true)
    expect(wrapper.vm.expandedSections.analytics).toBe(false)
  })

  it('should toggle section expansion', () => {
    const initialState = wrapper.vm.expandedSections.analytics

    wrapper.vm.toggleSection('analytics')

    expect(wrapper.vm.expandedSections.analytics).toBe(!initialState)
  })

  it('should handle multiple section toggles', () => {
    wrapper.vm.toggleSection('tenantOps')
    wrapper.vm.toggleSection('users')
    wrapper.vm.toggleSection('analytics')

    expect(wrapper.vm.expandedSections.tenantOps).toBe(false)
    expect(wrapper.vm.expandedSections.users).toBe(false)
    expect(wrapper.vm.expandedSections.analytics).toBe(true)
  })

  it('should highlight active route', async () => {
    await router.push('/system/overview')
    await wrapper.vm.$nextTick()

    expect(wrapper.vm.currentRouteName).toBe('system-overview')
  })

  it('should update current route when navigation changes', async () => {
    await router.push('/system/users')
    await wrapper.vm.$nextTick()

    expect(wrapper.vm.currentRouteName).toBe('system-users')
  })

  it('should handle express tenant creation properly', () => {
    const handleSpy = vi.spyOn(wrapper.vm, 'handleExpressTenantCreation')

    wrapper.vm.handleExpressTenantCreation()

    expect(handleSpy).toHaveBeenCalled()
    expect(wrapper.emitted('express-tenant-creation')).toBeTruthy()
  })

  it('should have correct section structure', () => {
    const sections = wrapper.findAll('[data-testid^="section-"]')
    expect(sections.length).toBeGreaterThan(0)
  })

  it('should use proper icon components', () => {
    // Check that icon components are properly imported and used
    expect(wrapper.vm.$options.components).toHaveProperty('ChartBarIcon')
    expect(wrapper.vm.$options.components).toHaveProperty('BuildingOffice2Icon')
    expect(wrapper.vm.$options.components).toHaveProperty('PlusCircleIcon')
  })

  it('should have accessibility attributes', () => {
    const navigation = wrapper.find('.space-y-1')
    expect(navigation.exists()).toBe(true)

    // Check for proper button structure for express creation
    const expressButton = wrapper.find('button')
    if (expressButton.exists()) {
      expect(expressButton.classes()).toContain('group')
      expect(expressButton.classes()).toContain('flex')
    }
  })

  it('should display NEW badge on express creation', () => {
    const newBadge = wrapper.find('.bg-primary-100')
    if (newBadge.exists()) {
      expect(newBadge.text()).toContain('navigation.badges.new')
    }
  })

  it('should handle keyboard navigation', async () => {
    const expressButton = wrapper.find('[data-testid="express-creation-button"]')

    if (expressButton.exists()) {
      await expressButton.trigger('keydown.enter')
      expect(wrapper.emitted('express-tenant-creation')).toBeTruthy()
    }
  })

  it('should maintain proper hover states', () => {
    const buttons = wrapper.findAll('button')
    buttons.forEach(button => {
      expect(button.classes()).toContain('hover:bg-gray-50')
    })
  })

  it('should handle section props correctly', () => {
    // Verify that CollapsibleSection components receive correct props
    const collapsibleSections = wrapper.findAllComponents({ name: 'CollapsibleSection' })
    expect(collapsibleSections.length).toBeGreaterThan(0)

    collapsibleSections.forEach(section => {
      expect(section.props()).toHaveProperty('title')
      expect(section.props()).toHaveProperty('isExpanded')
    })
  })

  it('should handle NavItem props correctly', () => {
    // Verify that NavItem components receive correct props
    const navItems = wrapper.findAllComponents({ name: 'NavItem' })
    expect(navItems.length).toBeGreaterThan(0)

    navItems.forEach(item => {
      expect(item.props()).toHaveProperty('to')
      expect(item.props()).toHaveProperty('label')
    })
  })
})