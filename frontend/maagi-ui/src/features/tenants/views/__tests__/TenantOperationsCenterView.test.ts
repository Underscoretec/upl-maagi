import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { mount, flushPromises, VueWrapper } from '@vue/test-utils'
import { ref, reactive, nextTick } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import TenantOperationsCenterView from '../TenantOperationsCenterView.vue'
import ExpressTenantCreationModal from '../../components/ExpressTenantCreationModal.vue'
import TenantTemplatesModal from '../../components/TenantTemplatesModal.vue'

const state = vi.hoisted(() => ({
  service: null as any,
  bulk: null as any,
  filtering: null as any,
  route: null as any,
  router: { push: vi.fn() },
  toast: { success: vi.fn(), error: vi.fn() },
  resetTenantData: vi.fn()
}))

vi.mock('../../composables/useTenantOperationsService', () => ({
  useTenantOperationsService: () => state.service
}))

vi.mock('../../composables/useBulkTenantOperations', () => ({
  useBulkTenantOperations: () => state.bulk
}))

vi.mock('../../composables/useAdvancedTenantFiltering', () => ({
  useAdvancedTenantFiltering: () => state.filtering
}))

vi.mock('../../services/tenantApiService', () => ({
  tenantApiService: { resetTenantData: state.resetTenantData },
  useTenantApiService: () => ({})
}))

vi.mock('@/composables/useToast', () => ({
  useToast: () => state.toast
}))

vi.mock('vue-router', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-router')>()
  return {
    ...actual,
    useRoute: () => state.route,
    useRouter: () => state.router
  }
})

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: vi.fn(() => ({ t: (key: string) => key }))
  }
})

const SYSTEM_TENANT_ID = '00000000-0000-0000-0000-000000000001'

const mockTenants = [
  {
    id: '1',
    name: 'Test Organization 1',
    domain: 'test-org-1',
    status: 'active',
    adminEmail: 'admin1@test.com',
    healthScore: 94,
    activeUsers: 23,
    maxUsers: 50,
    plan: 'Professional',
    createdAt: '2024-08-15',
    lastActive: '2 minutes ago'
  },
  {
    id: '2',
    name: 'Test Organization 2',
    domain: 'test-org-2',
    status: 'trial',
    adminEmail: 'admin2@test.com',
    healthScore: 76,
    activeUsers: 8,
    maxUsers: 10,
    plan: 'Trial',
    createdAt: '2024-09-20',
    lastActive: '1 hour ago'
  }
]

const mockDashboardStats = [
  {
    name: 'Total Organizations',
    value: '12',
    change: '+2.3%',
    changeType: 'increase',
    icon: 'BuildingOfficeIcon',
    iconColor: 'text-blue-600'
  },
  {
    name: 'Active Tenants',
    value: '10',
    change: '+1.2%',
    changeType: 'increase',
    icon: 'CheckCircleIcon',
    iconColor: 'text-green-600'
  }
]

const mockPerformanceMetrics = [
  { name: 'Average Response Time', value: '142ms', score: 85 },
  { name: 'System Uptime', value: '99.97%', score: 99 }
]

describe('TenantOperationsCenterView', () => {
  let wrapper: VueWrapper<any>

  const buttonByText = (text: string) =>
    wrapper.findAll('button').find((b) => b.text().includes(text))

  const mountView = async (query: Record<string, string> = {}) => {
    state.route = reactive({ query })

    wrapper = mount(TenantOperationsCenterView, {
      global: {
        mocks: { $t: (key: string) => key },
        stubs: {
          ExpressTenantCreationModal: true,
          TenantTemplatesModal: true,
          BulkOperationsModal: true,
          AdvancedFilterSidebar: true,
          Teleport: true
        }
      }
    })
    await flushPromises()
  }

  beforeEach(async () => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    vi.spyOn(console, 'log').mockImplementation(() => {})

    state.service = {
      tenants: ref(mockTenants),
      dashboardStats: ref(mockDashboardStats),
      performanceMetrics: ref(mockPerformanceMetrics),
      fetchTenants: vi.fn().mockResolvedValue(undefined),
      fetchDashboardStats: vi.fn().mockResolvedValue(undefined),
      refreshData: vi.fn().mockResolvedValue(undefined),
      startRealTimeUpdates: vi.fn(),
      stopRealTimeUpdates: vi.fn()
    }
    state.bulk = {
      selectedTenants: ref<string[]>([]),
      hasSelection: ref(false),
      selectionCount: ref(0),
      toggleTenantSelection: vi.fn(),
      selectAllTenants: vi.fn(),
      clearSelection: vi.fn(),
      isTenantSelected: vi.fn(() => false)
    }
    state.filtering = {
      hasActiveFilters: ref(false),
      activeFilterCount: ref(0)
    }

    await mountView()
  })

  afterEach(() => {
    wrapper.unmount()
    vi.restoreAllMocks()
  })

  it('renders the operations center header', () => {
    expect(wrapper.text()).toContain('tenant.operationsCenter.title')
    expect(wrapper.text()).toContain('tenant.operationsCenter.subtitle')
  })

  it('displays dashboard stats', () => {
    expect(wrapper.text()).toContain('Total Organizations')
    expect(wrapper.text()).toContain('12')
    expect(wrapper.text()).toContain('Active Tenants')
    expect(wrapper.text()).toContain('10')
    expect(wrapper.text()).toContain('+2.3%')
    expect(wrapper.text()).toContain('+1.2%')
  })

  it('displays performance metrics', () => {
    expect(wrapper.text()).toContain('Average Response Time')
    expect(wrapper.text()).toContain('142ms')
    expect(wrapper.text()).toContain('99.97%')
  })

  it('displays one row per tenant with name, domain and users', () => {
    const rows = wrapper.findAll('[data-testid^="tenant-row"]')
    expect(rows).toHaveLength(mockTenants.length)

    expect(rows[0].text()).toContain('Test Organization 1')
    expect(rows[0].text()).toContain('test-org-1.maagi.com')
    expect(rows[0].text()).toContain('23/50')
    expect(rows[1].text()).toContain('Test Organization 2')
    expect(rows[1].text()).toContain('8/10')
  })

  it('displays the translated status of each tenant', () => {
    const rows = wrapper.findAll('[data-testid^="tenant-row"]')
    expect(rows[0].text()).toContain('tenant.status.active')
    expect(rows[1].text()).toContain('tenant.status.trial')
  })

  it('displays rounded health scores with a color matching the score', () => {
    const rows = wrapper.findAll('[data-testid^="tenant-row"]')
    expect(rows[0].text()).toContain('94%')
    expect(rows[1].text()).toContain('76%')
    expect(rows[0].find('svg.text-green-500').exists()).toBe(true)
    expect(rows[1].find('svg.text-yellow-500').exists()).toBe(true)
  })

  it('loads data and starts real-time updates on mount', () => {
    expect(state.service.fetchTenants).toHaveBeenCalled()
    expect(state.service.fetchDashboardStats).toHaveBeenCalled()
    expect(state.service.startRealTimeUpdates).toHaveBeenCalled()
  })

  it('stops real-time updates on unmount', () => {
    wrapper.unmount()

    expect(state.service.stopRealTimeUpdates).toHaveBeenCalled()
  })

  it('opens the express creation modal from the header button', async () => {
    expect(wrapper.findComponent(ExpressTenantCreationModal).exists()).toBe(false)

    await buttonByText('tenant.actions.createExpress')!.trigger('click')

    expect(wrapper.vm.showCreateModal).toBe(true)
    expect(wrapper.findComponent(ExpressTenantCreationModal).exists()).toBe(true)
  })

  it('opens the express creation modal from quick actions', async () => {
    await buttonByText('tenant.expressCreation.title')!.trigger('click')

    expect(wrapper.vm.showCreateModal).toBe(true)
  })

  it('opens the templates modal from quick actions', async () => {
    await buttonByText('tenant.templates.title')!.trigger('click')

    expect(wrapper.vm.showTemplatesModal).toBe(true)
    expect(wrapper.findComponent(TenantTemplatesModal).exists()).toBe(true)
  })

  it('closes the express creation modal when it emits close', async () => {
    wrapper.vm.showCreateModal = true
    await nextTick()

    wrapper.findComponent(ExpressTenantCreationModal).vm.$emit('close')
    await nextTick()

    expect(wrapper.vm.showCreateModal).toBe(false)
  })

  it('closes the modal and refreshes data when a tenant is created', async () => {
    wrapper.vm.showCreateModal = true
    await nextTick()

    wrapper.findComponent(ExpressTenantCreationModal).vm.$emit('created', { tenant_id: 'new-tenant' })
    await flushPromises()

    expect(wrapper.vm.showCreateModal).toBe(false)
    expect(state.service.refreshData).toHaveBeenCalled()
  })

  it('opens the creation modal after a template is selected', async () => {
    wrapper.vm.showTemplatesModal = true
    await nextTick()

    wrapper.findComponent(TenantTemplatesModal).vm.$emit('template-selected', { id: 'real-estate' })
    await nextTick()

    expect(wrapper.vm.showTemplatesModal).toBe(false)
    expect(wrapper.vm.showCreateModal).toBe(true)
  })

  it('refreshes data when the refresh button is clicked', async () => {
    await wrapper.find('[data-testid="refresh-button"]').trigger('click')
    await flushPromises()

    expect(state.service.refreshData).toHaveBeenCalled()
  })

  it('disables the refresh button while refreshing', async () => {
    state.service.refreshData.mockImplementation(() => new Promise(() => {}))

    await wrapper.find('[data-testid="refresh-button"]').trigger('click')

    expect(wrapper.find('[data-testid="refresh-button"]').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-testid="refresh-button"] svg').classes()).toContain('animate-spin')
  })

  it('shows the last updated time', () => {
    expect(wrapper.vm.lastUpdated).toBeTruthy()
    expect(wrapper.text()).toContain('tenant.health.details.lastUpdated')
  })

  it('filters tenants by name from the search query', async () => {
    await wrapper.find('[data-testid="search-input"]').setValue('Organization 1')

    expect(wrapper.vm.filteredTenants).toHaveLength(1)
    expect(wrapper.vm.filteredTenants[0].name).toBe('Test Organization 1')
    expect(wrapper.findAll('[data-testid^="tenant-row"]')).toHaveLength(1)
  })

  it('filters tenants by domain and admin email', async () => {
    const search = wrapper.find('[data-testid="search-input"]')

    await search.setValue('test-org-2')
    expect(wrapper.vm.filteredTenants.map((t: any) => t.id)).toEqual(['2'])

    await search.setValue('admin1@')
    expect(wrapper.vm.filteredTenants.map((t: any) => t.id)).toEqual(['1'])
  })

  it('shows a no results message when the search matches nothing', async () => {
    await wrapper.find('[data-testid="search-input"]').setValue('does-not-exist')

    expect(wrapper.findAll('[data-testid^="tenant-row"]')).toHaveLength(0)
    expect(wrapper.text()).toContain('tenant.list.search.noResults')
  })

  it('shows the empty state when there are no tenants', async () => {
    state.service.tenants.value = []
    await nextTick()

    expect(wrapper.text()).toContain('tenant.list.empty.description')
  })

  it('exports tenant data from quick actions', async () => {
    await buttonByText('tenant.actions.export')!.trigger('click')

    expect(console.log).toHaveBeenCalledWith('Export tenant data')
  })

  it('navigates to the tenant details and health pages', async () => {
    const pushSpy = state.router.push
    const row = wrapper.find('[data-testid="tenant-row-1"]')

    await row.find('button[title="tenant.list.actions.view"]').trigger('click')
    expect(pushSpy).toHaveBeenCalledWith({ name: 'tenant-detail', params: { id: '1' } })

    await row.find('button[title="tenant.list.actions.health"]').trigger('click')
    expect(pushSpy).toHaveBeenCalledWith({ name: 'tenant-health-monitoring', query: { tenant: '1' } })
  })

  it('toggles tenant selection from the row checkbox', async () => {
    await wrapper.find('[data-testid="tenant-checkbox-1"]').trigger('change')

    expect(state.bulk.toggleTenantSelection).toHaveBeenCalledWith('1')
  })

  it('selects all filtered tenants from the header checkbox', async () => {
    await wrapper.find('[data-testid="select-all-checkbox"]').trigger('change')

    expect(state.bulk.selectAllTenants).toHaveBeenCalledWith(['1', '2'])
  })

  it('shows the bulk operations button when tenants are selected', async () => {
    expect(wrapper.find('[data-testid="bulk-operations-button"]').exists()).toBe(false)

    state.bulk.hasSelection.value = true
    state.bulk.selectionCount.value = 2
    await nextTick()

    const button = wrapper.find('[data-testid="bulk-operations-button"]')
    expect(button.exists()).toBe(true)
    expect(button.text()).toContain('(2)')
  })

  it('disables the data reset action for the system tenant', async () => {
    state.service.tenants.value = [
      ...mockTenants,
      { ...mockTenants[0], id: SYSTEM_TENANT_ID, name: 'System' }
    ]
    await nextTick()

    const systemRow = wrapper.find(`[data-testid="tenant-row-${SYSTEM_TENANT_ID}"]`)
    const resetButton = systemRow.find('button[title="tenant.resetData.systemTenantDisabled"]')
    expect(resetButton.attributes('disabled')).toBeDefined()

    const normalRow = wrapper.find('[data-testid="tenant-row-1"]')
    expect(normalRow.find('button[title="tenant.resetData.button"]').attributes('disabled')).toBeUndefined()
  })

  it('requires a reason and the tenant name before a data reset can be confirmed', async () => {
    await wrapper.find('[data-testid="tenant-row-1"] button[title="tenant.resetData.button"]').trigger('click')

    expect(wrapper.text()).toContain('tenant.resetData.title')
    expect(wrapper.vm.canReset).toBe(false)

    wrapper.vm.resetReason = 'Cleanup'
    wrapper.vm.resetConfirmation = 'Test Organization 1'
    await nextTick()

    expect(wrapper.vm.canReset).toBe(true)
  })

  it('resets tenant data, notifies and refreshes after confirmation', async () => {
    state.resetTenantData.mockResolvedValue({ tables_reset: 7 })

    await wrapper.find('[data-testid="tenant-row-1"] button[title="tenant.resetData.button"]').trigger('click')
    wrapper.vm.resetReason = 'Cleanup'
    wrapper.vm.resetConfirmation = 'Test Organization 1'
    await nextTick()

    await wrapper.vm.executeReset()
    await flushPromises()

    expect(state.resetTenantData).toHaveBeenCalledWith('1', 'Cleanup', 'Test Organization 1')
    expect(state.toast.success).toHaveBeenCalled()
    expect(state.service.refreshData).toHaveBeenCalled()
    expect(wrapper.vm.showResetModal).toBe(false)
  })

  it('opens the creation modal when mounted with the express-create quick action', async () => {
    wrapper.unmount()
    await mountView({ action: 'express-create' })

    expect(wrapper.vm.showCreateModal).toBe(true)
  })

  it('opens the creation modal when the express-create quick action is navigated to', async () => {
    expect(wrapper.vm.showCreateModal).toBe(false)

    state.route.query.action = 'express-create'
    await flushPromises()

    expect(wrapper.vm.showCreateModal).toBe(true)
  })
})
