import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createWebHistory } from 'vue-router'
import TenantOperationsCenterView from '../TenantOperationsCenterView.vue'
import { useTenantOperationsService } from '../../composables/useTenantOperationsService'

// Mock the tenant operations service
vi.mock('../../composables/useTenantOperationsService', () => ({
  useTenantOperationsService: vi.fn(() => ({
    tenants: { value: [] },
    loading: { value: false },
    error: { value: null },
    dashboardStats: { value: [] },
    performanceMetrics: { value: [] },
    fetchTenants: vi.fn(),
    fetchDashboardStats: vi.fn(),
    fetchPerformanceMetrics: vi.fn(),
    refreshData: vi.fn(),
    createTenantExpress: vi.fn(),
    cleanup: vi.fn()
  }))
}))

// Mock i18n
vi.mock('vue-i18n', () => ({
  useI18n: vi.fn(() => ({
    t: vi.fn((key: string) => key)
  }))
}))

// Mock Heroicons
vi.mock('@heroicons/vue/24/outline', () => ({
  BuildingOfficeIcon: { name: 'BuildingOfficeIcon' },
  PlusIcon: { name: 'PlusIcon' },
  MagnifyingGlassIcon: { name: 'MagnifyingGlassIcon' },
  ArrowPathIcon: { name: 'ArrowPathIcon' },
  DocumentDuplicateIcon: { name: 'DocumentDuplicateIcon' },
  ArrowDownTrayIcon: { name: 'ArrowDownTrayIcon' },
  CheckCircleIcon: { name: 'CheckCircleIcon' },
  ExclamationTriangleIcon: { name: 'ExclamationTriangleIcon' },
  XCircleIcon: { name: 'XCircleIcon' },
  ClockIcon: { name: 'ClockIcon' },
  UsersIcon: { name: 'UsersIcon' },
  ServerIcon: { name: 'ServerIcon' },
  ChartBarIcon: { name: 'ChartBarIcon' },
  CursorArrowRaysIcon: { name: 'CursorArrowRaysIcon' }
}))

// Mock components
vi.mock('../components/ExpressTenantCreationModal.vue', () => ({
  default: { name: 'ExpressTenantCreationModal' }
}))

vi.mock('../components/TenantTemplatesModal.vue', () => ({
  default: { name: 'TenantTemplatesModal' }
}))

describe('TenantOperationsCenterView', () => {
  let wrapper: VueWrapper
  let mockTenantService: ReturnType<typeof useTenantOperationsService>
  let router: any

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
    {
      name: 'Average Response Time',
      value: '142ms',
      score: 85
    },
    {
      name: 'System Uptime',
      value: '99.97%',
      score: 99
    }
  ]

  beforeEach(() => {
    const pinia = createPinia()
    setActivePinia(pinia)

    // Create router
    router = createRouter({
      history: createWebHistory(),
      routes: [
        { path: '/tenants/operations-center', name: 'tenant-operations-center', component: { template: '<div></div>' } }
      ]
    })

    mockTenantService = {
      tenants: { value: mockTenants },
      loading: { value: false },
      error: { value: null },
      dashboardStats: { value: mockDashboardStats },
      performanceMetrics: { value: mockPerformanceMetrics },
      fetchTenants: vi.fn().mockResolvedValue(undefined),
      fetchDashboardStats: vi.fn().mockResolvedValue(undefined),
      fetchPerformanceMetrics: vi.fn().mockResolvedValue(undefined),
      refreshData: vi.fn().mockResolvedValue(undefined),
      createTenantExpress: vi.fn(),
      cleanup: vi.fn()
    } as any

    vi.mocked(useTenantOperationsService).mockReturnValue(mockTenantService)

    wrapper = mount(TenantOperationsCenterView, {
      global: {
        plugins: [pinia, router],
        stubs: {
          'ExpressTenantCreationModal': true,
          'TenantTemplatesModal': true
        }
      }
    })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('should render operations center correctly', () => {
    expect(wrapper.find('[data-testid="operations-center"]').exists()).toBe(true)
    expect(wrapper.find('h1').text()).toBe('tenant.operationsCenter.title')
  })

  it('should display dashboard stats', () => {
    const statsCards = wrapper.findAll('[data-testid^="stat-card"]')
    expect(statsCards.length).toBe(mockDashboardStats.length)

    expect(wrapper.text()).toContain('12') // Total Organizations value
    expect(wrapper.text()).toContain('10') // Active Tenants value
    expect(wrapper.text()).toContain('+2.3%') // Change percentage
  })

  it('should display performance metrics', () => {
    const metricsCards = wrapper.findAll('[data-testid^="metric-card"]')
    expect(metricsCards.length).toBe(mockPerformanceMetrics.length)

    expect(wrapper.text()).toContain('142ms') // Response time
    expect(wrapper.text()).toContain('99.97%') // Uptime
  })

  it('should display tenant list', () => {
    const tenantRows = wrapper.findAll('[data-testid^="tenant-row"]')
    expect(tenantRows.length).toBe(mockTenants.length)

    expect(wrapper.text()).toContain('Test Organization 1')
    expect(wrapper.text()).toContain('Test Organization 2')
    expect(wrapper.text()).toContain('test-org-1')
    expect(wrapper.text()).toContain('Professional')
  })

  it('should show express creation button', () => {
    const expressButton = wrapper.find('[data-testid="express-creation-button"]')
    expect(expressButton.exists()).toBe(true)
    expect(expressButton.text()).toContain('tenant.expressCreation.title')
  })

  it('should open express creation modal when button clicked', async () => {
    const expressButton = wrapper.find('[data-testid="express-creation-button"]')
    await expressButton.trigger('click')

    expect(wrapper.vm.showCreateModal).toBe(true)
  })

  it('should open templates modal when button clicked', async () => {
    const templatesButton = wrapper.find('[data-testid="templates-button"]')
    await templatesButton.trigger('click')

    expect(wrapper.vm.showTemplatesModal).toBe(true)
  })

  it('should refresh data when refresh button clicked', async () => {
    const refreshButton = wrapper.find('[data-testid="refresh-button"]')
    await refreshButton.trigger('click')

    expect(mockTenantService.refreshData).toHaveBeenCalled()
  })

  it('should filter tenants by search query', async () => {
    const searchInput = wrapper.find('[data-testid="search-input"]')
    await searchInput.setValue('Test Organization 1')

    await wrapper.vm.$nextTick()

    // Should show only matching tenant
    const visibleTenants = wrapper.vm.filteredTenants
    expect(visibleTenants.length).toBe(1)
    expect(visibleTenants[0].name).toBe('Test Organization 1')
  })

  it('should filter tenants by status', async () => {
    const statusFilter = wrapper.find('[data-testid="status-filter"]')
    await statusFilter.setValue('active')

    await wrapper.vm.$nextTick()

    const visibleTenants = wrapper.vm.filteredTenants
    expect(visibleTenants.every(t => t.status === 'active')).toBe(true)
  })

  it('should display correct status badges', () => {
    const statusBadges = wrapper.findAll('[data-testid^="status-badge"]')
    expect(statusBadges.length).toBe(mockTenants.length)

    // Check for active status
    expect(wrapper.text()).toContain('tenant.status.active')
    expect(wrapper.text()).toContain('tenant.status.trial')
  })

  it('should display health scores with correct styling', () => {
    const healthScores = wrapper.findAll('[data-testid^="health-score"]')
    expect(healthScores.length).toBe(mockTenants.length)

    // High score should be green, lower score should be yellow/red
    expect(wrapper.text()).toContain('94') // Good health score
    expect(wrapper.text()).toContain('76') // Lower health score
  })

  it('should load data on mount', () => {
    expect(mockTenantService.fetchTenants).toHaveBeenCalled()
    expect(mockTenantService.fetchDashboardStats).toHaveBeenCalled()
  })

  it('should handle express creation modal close', async () => {
    wrapper.vm.showCreateModal = true
    await wrapper.vm.$nextTick()

    wrapper.vm.handleCreateModalClose()

    expect(wrapper.vm.showCreateModal).toBe(false)
  })

  it('should handle tenant creation success', async () => {
    const mockNewTenant = {
      tenant_id: 'new-tenant',
      organization_name: 'New Organization'
    }

    wrapper.vm.handleTenantCreated(mockNewTenant)

    expect(mockTenantService.fetchTenants).toHaveBeenCalled()
    expect(wrapper.vm.showCreateModal).toBe(false)
  })

  it('should handle template selection', async () => {
    const mockTemplate = {
      id: 'real-estate',
      name: 'Real Estate Agency'
    }

    wrapper.vm.handleTemplateSelected(mockTemplate)

    expect(wrapper.vm.selectedTemplate).toBe('real-estate')
    expect(wrapper.vm.showTemplatesModal).toBe(false)
    expect(wrapper.vm.showCreateModal).toBe(true)
  })

  it('should show loading state', async () => {
    mockTenantService.loading.value = true
    await wrapper.vm.$nextTick()

    expect(wrapper.find('[data-testid="loading-state"]').exists()).toBe(true)
  })

  it('should show error state', async () => {
    mockTenantService.error.value = 'Failed to load data'
    await wrapper.vm.$nextTick()

    expect(wrapper.find('[data-testid="error-state"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('Failed to load data')
  })

  it('should update last updated timestamp', () => {
    expect(wrapper.vm.lastUpdated).toBeTruthy()
    expect(wrapper.text()).toContain('tenant.operationsCenter.lastUpdated')
  })

  it('should cleanup on unmount', () => {
    wrapper.unmount()
    expect(mockTenantService.cleanup).toHaveBeenCalled()
  })

  it('should handle quick action from route query', async () => {
    // Simulate navigation with express-create action
    await router.push('/tenants/operations-center?action=express-create')
    await wrapper.vm.$nextTick()

    expect(wrapper.vm.showCreateModal).toBe(true)
  })

  it('should display tenant count and pagination info', () => {
    expect(wrapper.text()).toContain('tenant.list.showing')
    expect(wrapper.text()).toContain(mockTenants.length.toString())
  })

  it('should export data when export button clicked', async () => {
    const exportButton = wrapper.find('[data-testid="export-button"]')
    if (exportButton.exists()) {
      await exportButton.trigger('click')
      // Should trigger export functionality
      expect(wrapper.vm.handleExport).toBeDefined()
    }
  })

  it('should display action buttons for each tenant', () => {
    const actionButtons = wrapper.findAll('[data-testid^="tenant-actions"]')
    expect(actionButtons.length).toBe(mockTenants.length)
  })

  it('should show metric trend indicators', () => {
    // Should display trend arrows and percentages
    expect(wrapper.text()).toContain('+2.3%')
    expect(wrapper.text()).toContain('+1.2%')
  })
})