import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import SystemAdminNavigation from '../SystemAdminNavigation.vue'

const mockRoute = vi.hoisted(() => ({ name: 'system-overview' }))

// Translation keys are returned as-is so assertions are locale independent
vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: () => ({ t: (key: string) => key })
}))

vi.mock('vue-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-router')>()),
  useRoute: () => mockRoute,
  useRouter: () => ({ push: vi.fn() })
}))

vi.mock('../../CollapsibleSection.vue', () => ({
  default: {
    name: 'CollapsibleSection',
    template:
      '<section data-testid="section" :data-expanded="String(isExpanded)"><h3>{{ title }}</h3><slot name="icon" /><slot /></section>',
    props: ['title', 'isExpanded'],
    emits: ['toggle']
  }
}))

vi.mock('../../NavItem.vue', () => ({
  default: {
    name: 'NavItem',
    template: '<a data-testid="nav-item" :data-route="routeName">{{ label }}</a>',
    props: ['to', 'routeName', 'label', 'icon']
  }
}))

vi.mock('@/features/admin/components/OperationsCenterWidget.vue', () => ({
  default: { name: 'OperationsCenterWidget', template: '<div data-testid="operations-widget" />' }
}))

vi.mock('@/features/admin/components/QuickActionsSection.vue', () => ({
  default: { name: 'QuickActionsSection', template: '<div data-testid="quick-actions" />' }
}))

const mountNav = () => mount(SystemAdminNavigation)

const sectionTitles = [
  'admin.navigation.sections.tenantManagement',
  'admin.navigation.sections.userAdministration',
  'admin.navigation.sections.securityCompliance',
  'admin.navigation.sections.systemAdministration'
]

describe('SystemAdminNavigation', () => {
  it('renders the operations center widget and quick actions above the sections', () => {
    const wrapper = mountNav()

    expect(wrapper.find('[data-testid="operations-widget"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="quick-actions"]').exists()).toBe(true)
  })

  it('renders the four administration sections in order', () => {
    const wrapper = mountNav()
    const titles = wrapper.findAllComponents({ name: 'CollapsibleSection' }).map(s => s.props('title'))

    expect(titles).toEqual(sectionTitles)
  })

  it('expands tenant management and user administration by default', () => {
    const wrapper = mountNav()
    const expanded = wrapper
      .findAllComponents({ name: 'CollapsibleSection' })
      .map(s => s.props('isExpanded'))

    expect(expanded).toEqual([true, true, false, false])
  })

  it('toggles a section when it emits toggle', async () => {
    const wrapper = mountNav()
    const sections = wrapper.findAllComponents({ name: 'CollapsibleSection' })

    sections[2].vm.$emit('toggle')
    await wrapper.vm.$nextTick()
    expect(sections[2].props('isExpanded')).toBe(true)

    sections[0].vm.$emit('toggle')
    await wrapper.vm.$nextTick()
    expect(sections[0].props('isExpanded')).toBe(false)
    // other sections are untouched
    expect(sections[1].props('isExpanded')).toBe(true)
    expect(sections[3].props('isExpanded')).toBe(false)

    sections[2].vm.$emit('toggle')
    await wrapper.vm.$nextTick()
    expect(sections[2].props('isExpanded')).toBe(false)
  })

  it.each([
    ['tenants-list', 'admin.navigation.tenantManagement.overview'],
    ['tenant-operations-center', 'admin.navigation.tenantManagement.quickSetup'],
    ['tenant-health-monitoring', 'admin.navigation.tenantManagement.healthMonitoring'],
    ['tenant-analytics', 'admin.navigation.tenantManagement.usageAnalytics'],
    ['system-users', 'admin.navigation.userAdministration.userManagement'],
    ['system-roles', 'admin.navigation.userAdministration.rolePermissions'],
    ['tenant-statistics', 'admin.navigation.userAdministration.userAnalytics'],
    ['access-audit', 'admin.navigation.userAdministration.accessAudit'],
    ['security-center', 'admin.navigation.securityCompliance.securityDashboard'],
    ['access-audit', 'admin.navigation.securityCompliance.auditTrail'],
    ['platform-config', 'admin.navigation.systemAdministration.platformSettings'],
    ['system-overview', 'admin.navigation.systemAdministration.systemOverview'],
    ['system-performance', 'admin.navigation.systemAdministration.performanceMonitoring'],
    ['system-reports', 'admin.navigation.systemAdministration.systemReports'],
    ['workflow-definitions', 'admin.navigation.systemAdministration.workflowDefinitions'],
    ['schedules', 'admin.navigation.systemAdministration.schedules']
  ])('links route %s with label %s', (routeName, label) => {
    const wrapper = mountNav()
    const item = wrapper
      .findAllComponents({ name: 'NavItem' })
      .find(i => i.props('label') === label)

    expect(item).toBeDefined()
    expect(item!.props('routeName')).toBe(routeName)
    expect(item!.props('to')).toEqual({ name: routeName })
  })

  it('places each nav item inside its section', () => {
    const wrapper = mountNav()
    const counts = wrapper
      .findAllComponents({ name: 'CollapsibleSection' })
      .map(s => s.findAllComponents({ name: 'NavItem' }).length)

    expect(counts).toEqual([4, 4, 2, 6])
  })

  it('gives every nav item a label, route name and target', () => {
    const wrapper = mountNav()
    const items = wrapper.findAllComponents({ name: 'NavItem' })

    expect(items.length).toBe(16)
    items.forEach(item => {
      expect(item.props('label')).toBeTruthy()
      expect(item.props('routeName')).toBeTruthy()
      expect(item.props('to')).toHaveProperty('name')
    })
  })

  it('exposes the current route name', () => {
    const wrapper = mountNav()

    expect((wrapper.vm as any).currentRouteName).toBe('system-overview')
  })
})
