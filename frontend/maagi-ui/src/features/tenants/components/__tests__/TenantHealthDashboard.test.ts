import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import TenantHealthDashboard from '../TenantHealthDashboard.vue'
import { createApp } from 'vue'

// Mock the composable
const mockSystemOverview = {
  totalTenants: 10,
  healthyTenants: 6,
  warningTenants: 3,
  criticalTenants: 1,
  averageHealthScore: 75,
  trendsLast24h: {
    healthScore: 2.5,
    alerts: 5,
    resolutions: 3
  }
}

const mockAlerts = [
  {
    id: 'alert-1',
    tenantId: 'tenant-1',
    tenantName: 'Tenant 1',
    severity: 'critical' as const,
    type: 'performance' as const,
    title: 'Critical Tenant Health',
    message: 'Health score dropped to 45% - immediate action required',
    timestamp: '2024-01-01T10:00:00Z',
    acknowledged: false
  },
  {
    id: 'alert-2',
    tenantId: 'tenant-2',
    tenantName: 'Tenant 2',
    severity: 'warning' as const,
    type: 'security' as const,
    title: 'Security Vulnerabilities',
    message: '2 security vulnerability(s) detected',
    timestamp: '2024-01-01T09:30:00Z',
    acknowledged: false
  },
  {
    id: 'alert-3',
    tenantId: 'tenant-3',
    tenantName: 'Tenant 3',
    severity: 'info' as const,
    type: 'data_quality' as const,
    title: 'Data Quality Issue',
    message: 'Data completeness below threshold',
    timestamp: '2024-01-01T09:00:00Z',
    acknowledged: true
  }
]

const mockUseTenantHealthMonitoring = {
  systemOverview: { value: mockSystemOverview },
  alerts: { value: [...mockAlerts] },
  unacknowledgedCount: { value: 2 },
  lastUpdated: { value: new Date('2024-01-01T10:30:00Z') },
  acknowledgeAlert: vi.fn(),
  resolveAlert: vi.fn(),
  acknowledgeAllAlerts: vi.fn(),
  dismissAlert: vi.fn(),
  exportHealthReport: vi.fn()
}

vi.mock('../composables/useTenantHealthMonitoring', () => ({
  useTenantHealthMonitoring: () => mockUseTenantHealthMonitoring
}))

// Mock vue-i18n
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, params?: any) => {
      const translations: Record<string, string> = {
        'tenant.health.overview.totalTenants': 'Total Tenants',
        'tenant.health.overview.healthyTenants': 'Healthy Tenants',
        'tenant.health.overview.warningTenants': 'Warning Tenants',
        'tenant.health.overview.criticalTenants': 'Critical Tenants',
        'tenant.health.overview.averageHealthScore': 'Average Health Score',
        'tenant.health.overview.averageHealthScoreDescription': 'Overall average health score of all active tenants',
        'tenant.health.overview.trend24h': '24h Trend',
        'tenant.health.alerts.activeAlerts': 'Active Alerts',
        'tenant.health.alerts.acknowledgeAll': 'Acknowledge All',
        'tenant.health.alerts.exportReport': 'Export Report',
        'tenant.health.alerts.noAlerts': 'No Active Alerts',
        'tenant.health.alerts.noAlertsDescription': 'All tenants are operating normally',
        'tenant.health.alerts.acknowledge': 'Acknowledge',
        'tenant.health.alerts.resolve': 'Resolve',
        'tenant.health.alerts.dismiss': 'Dismiss',
        'tenant.health.alerts.tenant': 'Tenant',
        'tenant.health.alerts.showMore': 'Show {count} more',
        'tenant.health.alerts.showLess': 'Show less',
        'tenant.health.alerts.severity.critical': 'Critical',
        'tenant.health.alerts.severity.warning': 'Warning',
        'tenant.health.alerts.severity.info': 'Info',
        'tenant.health.lastUpdated': 'Last Updated',
        'common.never': 'Never'
      }

      let result = translations[key] || key
      if (params) {
        Object.keys(params).forEach(param => {
          result = result.replace(`{${param}}`, params[param])
        })
      }
      return result
    }
  })
}))

// Mock Heroicons
vi.mock('@heroicons/vue/24/outline', () => ({
  BuildingOfficeIcon: { name: 'BuildingOfficeIcon' },
  CheckCircleIcon: { name: 'CheckCircleIcon' },
  ExclamationTriangleIcon: { name: 'ExclamationTriangleIcon' },
  XCircleIcon: { name: 'XCircleIcon' },
  ChevronUpIcon: { name: 'ChevronUpIcon' },
  ChevronDownIcon: { name: 'ChevronDownIcon' },
  CheckIcon: { name: 'CheckIcon' },
  ArrowDownTrayIcon: { name: 'ArrowDownTrayIcon' },
  ShieldExclamationIcon: { name: 'ShieldExclamationIcon' },
  ClockIcon: { name: 'ClockIcon' }
}))

describe('TenantHealthDashboard', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('should render the component with correct test id', () => {
    const wrapper = mount(TenantHealthDashboard)
    expect(wrapper.find('[data-testid="tenant-health-dashboard"]').exists()).toBe(true)
  })

  it('should display system overview metrics correctly', () => {
    const wrapper = mount(TenantHealthDashboard)

    // Check that all overview cards are present
    expect(wrapper.text()).toContain('Total Tenants')
    expect(wrapper.text()).toContain('10') // totalTenants
    expect(wrapper.text()).toContain('Healthy Tenants')
    expect(wrapper.text()).toContain('6') // healthyTenants
    expect(wrapper.text()).toContain('Warning Tenants')
    expect(wrapper.text()).toContain('3') // warningTenants
    expect(wrapper.text()).toContain('Critical Tenants')
    expect(wrapper.text()).toContain('1') // criticalTenants
  })

  it('should calculate and display percentages correctly', () => {
    const wrapper = mount(TenantHealthDashboard)

    // Healthy percentage: (6/10) * 100 = 60%
    expect(wrapper.text()).toContain('60%')
    // Warning percentage: (3/10) * 100 = 30%
    expect(wrapper.text()).toContain('30%')
    // Critical percentage: (1/10) * 100 = 10%
    expect(wrapper.text()).toContain('10%')
  })

  it('should display average health score', () => {
    const wrapper = mount(TenantHealthDashboard)
    expect(wrapper.text()).toContain('Average Health Score')
    expect(wrapper.text()).toContain('75%') // averageHealthScore
  })

  it('should display trend indicators', () => {
    const wrapper = mount(TenantHealthDashboard)
    expect(wrapper.text()).toContain('24h Trend')
    expect(wrapper.text()).toContain('2.5%') // positive trend
  })

  it('should display active alerts section', () => {
    const wrapper = mount(TenantHealthDashboard)

    expect(wrapper.text()).toContain('Active Alerts')
    expect(wrapper.text()).toContain('2') // unacknowledged count badge
    expect(wrapper.text()).toContain('Critical Tenant Health')
    expect(wrapper.text()).toContain('Security Vulnerabilities')
  })

  it('should show acknowledge all button when there are unacknowledged alerts', () => {
    const wrapper = mount(TenantHealthDashboard)

    const acknowledgeAllButton = wrapper.find('[data-testid="acknowledge-all-button"]')
    expect(acknowledgeAllButton.exists()).toBe(true)
    expect(acknowledgeAllButton.text()).toContain('Acknowledge All')
  })

  it('should show export report button', () => {
    const wrapper = mount(TenantHealthDashboard)

    const exportButton = wrapper.find('[data-testid="export-report-button"]')
    expect(exportButton.exists()).toBe(true)
    expect(exportButton.text()).toContain('Export Report')
  })

  it('should call acknowledgeAlert when acknowledge button is clicked', async () => {
    const wrapper = mount(TenantHealthDashboard)

    const acknowledgeButton = wrapper.find('[data-testid="acknowledge-alert-1"]')
    expect(acknowledgeButton.exists()).toBe(true)

    await acknowledgeButton.trigger('click')
    expect(mockUseTenantHealthMonitoring.acknowledgeAlert).toHaveBeenCalledWith('alert-1')
  })

  it('should call resolveAlert when resolve button is clicked', async () => {
    const wrapper = mount(TenantHealthDashboard)

    const resolveButton = wrapper.find('[data-testid="resolve-alert-1"]')
    expect(resolveButton.exists()).toBe(true)

    await resolveButton.trigger('click')
    expect(mockUseTenantHealthMonitoring.resolveAlert).toHaveBeenCalledWith('alert-1')
  })

  it('should call dismissAlert when dismiss button is clicked', async () => {
    const wrapper = mount(TenantHealthDashboard)

    const dismissButton = wrapper.find('[data-testid="dismiss-alert-1"]')
    expect(dismissButton.exists()).toBe(true)

    await dismissButton.trigger('click')
    expect(mockUseTenantHealthMonitoring.dismissAlert).toHaveBeenCalledWith('alert-1')
  })

  it('should call acknowledgeAllAlerts when acknowledge all button is clicked', async () => {
    const wrapper = mount(TenantHealthDashboard)

    const acknowledgeAllButton = wrapper.find('[data-testid="acknowledge-all-button"]')
    await acknowledgeAllButton.trigger('click')

    expect(mockUseTenantHealthMonitoring.acknowledgeAllAlerts).toHaveBeenCalled()
  })

  it('should call exportHealthReport when export button is clicked', async () => {
    const wrapper = mount(TenantHealthDashboard)

    const exportButton = wrapper.find('[data-testid="export-report-button"]')
    await exportButton.trigger('click')

    expect(mockUseTenantHealthMonitoring.exportHealthReport).toHaveBeenCalledWith('json')
  })

  it('should display correct alert severity badges', () => {
    const wrapper = mount(TenantHealthDashboard)

    // Should show critical alert
    const criticalAlert = wrapper.find('[data-testid="alert-alert-1"]')
    expect(criticalAlert.exists()).toBe(true)
    expect(criticalAlert.text()).toContain('Critical')

    // Should show warning alert
    const warningAlert = wrapper.find('[data-testid="alert-alert-2"]')
    expect(warningAlert.exists()).toBe(true)
    expect(warningAlert.text()).toContain('Warning')
  })

  it('should sort alerts by severity and timestamp', () => {
    const wrapper = mount(TenantHealthDashboard)

    const alertElements = wrapper.findAll('[data-testid^="alert-"]')
    expect(alertElements).toHaveLength(3)

    // First should be critical (highest severity)
    expect(alertElements[0].attributes('data-testid')).toBe('alert-alert-1')
    // Second should be warning
    expect(alertElements[1].attributes('data-testid')).toBe('alert-alert-2')
    // Third should be info (acknowledged)
    expect(alertElements[2].attributes('data-testid')).toBe('alert-alert-3')
  })

  it('should show acknowledged alerts with reduced opacity', () => {
    const wrapper = mount(TenantHealthDashboard)

    const acknowledgedAlert = wrapper.find('[data-testid="alert-alert-3"]')
    expect(acknowledgedAlert.exists()).toBe(true)
    expect(acknowledgedAlert.classes()).toContain('opacity-60')
  })

  it('should not show acknowledge button for already acknowledged alerts', () => {
    const wrapper = mount(TenantHealthDashboard)

    const acknowledgeButton = wrapper.find('[data-testid="acknowledge-alert-3"]')
    expect(acknowledgeButton.exists()).toBe(false)
  })

  it('should show more/less functionality when there are many alerts', async () => {
    // Mock more than 5 alerts
    const manyAlerts = Array.from({ length: 8 }, (_, i) => ({
      id: `alert-${i + 1}`,
      tenantId: `tenant-${i + 1}`,
      tenantName: `Tenant ${i + 1}`,
      severity: 'warning' as const,
      type: 'performance' as const,
      title: `Alert ${i + 1}`,
      message: `Message ${i + 1}`,
      timestamp: new Date().toISOString(),
      acknowledged: false
    }))

    mockUseTenantHealthMonitoring.alerts.value = manyAlerts

    const wrapper = mount(TenantHealthDashboard)

    const showMoreButton = wrapper.find('[data-testid="show-more-alerts"]')
    expect(showMoreButton.exists()).toBe(true)
    expect(showMoreButton.text()).toContain('Show 3 more')

    await showMoreButton.trigger('click')
    expect(showMoreButton.text()).toContain('Show less')
  })

  it('should display no alerts message when there are no alerts', () => {
    mockUseTenantHealthMonitoring.alerts.value = []
    mockUseTenantHealthMonitoring.unacknowledgedCount.value = 0

    const wrapper = mount(TenantHealthDashboard)

    expect(wrapper.text()).toContain('No Active Alerts')
    expect(wrapper.text()).toContain('All tenants are operating normally')
  })

  it('should display last updated time', () => {
    const wrapper = mount(TenantHealthDashboard)

    expect(wrapper.text()).toContain('Last Updated')
    // Should format the date
    expect(wrapper.text()).toMatch(/\d{1,2}\/\d{1,2}\/\d{4}/)
  })

  it('should handle zero percentages correctly', () => {
    mockUseTenantHealthMonitoring.systemOverview.value = {
      ...mockSystemOverview,
      totalTenants: 0,
      healthyTenants: 0,
      warningTenants: 0,
      criticalTenants: 0
    }

    const wrapper = mount(TenantHealthDashboard)

    expect(wrapper.text()).toContain('0%')
  })

  it('should apply correct color classes for health scores', () => {
    const wrapper = mount(TenantHealthDashboard)

    // The health score of 75% should get yellow/warning color class
    const healthScoreElement = wrapper.find('.text-3xl')
    expect(healthScoreElement.classes()).toContain('text-yellow-600')
  })

  it('should format timestamps correctly', () => {
    const wrapper = mount(TenantHealthDashboard)

    // Should show formatted timestamp for alerts
    expect(wrapper.text()).toMatch(/\d{1,2}\/\d{1,2}\/\d{4}.*\d{1,2}:\d{2}:\d{2}/)
  })

  it('should show tenant names in alerts', () => {
    const wrapper = mount(TenantHealthDashboard)

    expect(wrapper.text()).toContain('Tenant: Tenant 1')
    expect(wrapper.text()).toContain('Tenant: Tenant 2')
    expect(wrapper.text()).toContain('Tenant: Tenant 3')
  })
})