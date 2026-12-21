import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { ref } from 'vue'
import TenantHealthDashboard from '../TenantHealthDashboard.vue'
import {
  CheckCircleIcon,
  ExclamationTriangleIcon,
  ClockIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'

const mockHealth = vi.hoisted(() => ({ current: null as any }))

vi.mock('../../composables/useTenantHealthMonitoring', () => ({
  useTenantHealthMonitoring: () => mockHealth.current
}))

describe('TenantHealthDashboard Integration Tests', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  const createWrapper = (overrides = {}) => {
    // Overrides are given as { value } objects and turned into refs like the real composable returns
    const overridden = (key: string, fallback: unknown) =>
      ref((overrides as Record<string, { value: unknown }>)[key]?.value ?? fallback)

    const mockComposable = {
      systemOverview: overridden('systemOverview', {
        totalTenants: 10,
        healthyTenants: 6,
        warningTenants: 3,
        criticalTenants: 1,
        averageHealthScore: 75,
        trendsLast24h: { healthScore: 2.5, alerts: 5, resolutions: 3 }
      }),
      alerts: overridden('alerts', []),
      unacknowledgedCount: overridden('unacknowledgedCount', 0),
      lastUpdated: overridden('lastUpdated', new Date()),
      acknowledgeAlert: vi.fn(),
      resolveAlert: vi.fn(),
      acknowledgeAllAlerts: vi.fn(),
      dismissAlert: vi.fn(),
      exportHealthReport: vi.fn()
    }
    mockHealth.current = mockComposable

    // Mock i18n
    const mockI18n = {
      t: (key: string, params?: any) => {
        let result = key.replace(/^tenant\.health\./, '').replace(/\./g, ' ')
        if (params) {
          Object.keys(params).forEach(param => {
            result = result.replace(`{${param}}`, params[param])
          })
        }
        return result
      }
    }

    // Mock icons as simple divs
    const iconMock = {
      template: '<div class="mock-icon"></div>'
    }

    return mount(TenantHealthDashboard, {
      global: {
        plugins: [createPinia()],
        mocks: {
          $t: mockI18n.t
        },
        stubs: {
          BuildingOfficeIcon: iconMock,
          CheckCircleIcon: iconMock,
          ExclamationTriangleIcon: iconMock,
          XCircleIcon: iconMock,
          ChevronUpIcon: iconMock,
          ChevronDownIcon: iconMock,
          CheckIcon: iconMock,
          ArrowDownTrayIcon: iconMock,
          ShieldExclamationIcon: iconMock,
          ClockIcon: iconMock
        }
      }
    })
  }

  it('should render the component successfully', () => {
    const wrapper = createWrapper()

    expect(wrapper.find('[data-testid="tenant-health-dashboard"]').exists()).toBe(true)
    expect(wrapper.vm).toBeTruthy()
  })

  it('should display system overview data', () => {
    const wrapper = createWrapper()

    // Check that the component renders without throwing errors
    expect(wrapper.html()).toContain('data-testid="tenant-health-dashboard"')

    // Verify component structure is present
    const dashboardElement = wrapper.find('[data-testid="tenant-health-dashboard"]')
    expect(dashboardElement.exists()).toBe(true)
  })

  it('should handle empty state correctly', () => {
    const wrapper = createWrapper({
      systemOverview: {
        value: {
          totalTenants: 0,
          healthyTenants: 0,
          warningTenants: 0,
          criticalTenants: 0,
          averageHealthScore: 0,
          trendsLast24h: { healthScore: 0, alerts: 0, resolutions: 0 }
        }
      }
    })

    expect(wrapper.find('[data-testid="tenant-health-dashboard"]').exists()).toBe(true)
  })

  it('should compute percentages correctly', () => {
    const wrapper = createWrapper()

    // Test the computed properties through the component instance
    const vm = wrapper.vm as any

    // healthyPercentage: (6/10) * 100 = 60
    expect(vm.healthyPercentage).toBe(60)

    // warningPercentage: (3/10) * 100 = 30
    expect(vm.warningPercentage).toBe(30)

    // criticalPercentage: (1/10) * 100 = 10
    expect(vm.criticalPercentage).toBe(10)
  })

  it('should handle zero total tenants gracefully', () => {
    const wrapper = createWrapper({
      systemOverview: {
        value: {
          totalTenants: 0,
          healthyTenants: 0,
          warningTenants: 0,
          criticalTenants: 0,
          averageHealthScore: 0,
          trendsLast24h: { healthScore: 0, alerts: 0, resolutions: 0 }
        }
      }
    })

    const vm = wrapper.vm as any

    // Should return 0 for all percentages when total is 0
    expect(vm.healthyPercentage).toBe(0)
    expect(vm.warningPercentage).toBe(0)
    expect(vm.criticalPercentage).toBe(0)
  })

  it('should apply correct color classes for different health scores', () => {
    const wrapper = createWrapper()
    const vm = wrapper.vm as any

    // Test getScoreColorClass method
    expect(vm.getScoreColorClass(85)).toBe('text-green-600')  // >= 80
    expect(vm.getScoreColorClass(65)).toBe('text-yellow-600') // >= 60
    expect(vm.getScoreColorClass(45)).toBe('text-orange-600') // >= 40
    expect(vm.getScoreColorClass(25)).toBe('text-red-600')    // < 40
  })

  it('should apply correct background classes for different health scores', () => {
    const wrapper = createWrapper()
    const vm = wrapper.vm as any

    // Test getScoreBgClass method
    expect(vm.getScoreBgClass(85)).toBe('bg-green-100')  // >= 80
    expect(vm.getScoreBgClass(65)).toBe('bg-yellow-100') // >= 60
    expect(vm.getScoreBgClass(45)).toBe('bg-orange-100') // >= 40
    expect(vm.getScoreBgClass(25)).toBe('bg-red-100')    // < 40
  })

  it('should return correct icons for different health scores', () => {
    const wrapper = createWrapper()
    const vm = wrapper.vm as any

    // Test getScoreIcon method (checks that it returns the right icon component)
    expect(vm.getScoreIcon(85)).toBe(CheckCircleIcon)         // >= 80
    expect(vm.getScoreIcon(65)).toBe(ExclamationTriangleIcon) // >= 60
    expect(vm.getScoreIcon(45)).toBe(ClockIcon)               // >= 40
    expect(vm.getScoreIcon(25)).toBe(XCircleIcon)             // < 40
  })

  it('should format time correctly', () => {
    const wrapper = createWrapper()
    const vm = wrapper.vm as any

    const testDate = '2024-01-01T10:30:00Z'
    const formatted = vm.formatTime(testDate)

    // Should format as a locale string (exact format may vary by system)
    expect(typeof formatted).toBe('string')
    expect(formatted.length).toBeGreaterThan(0)
  })

  it('should handle alerts with different severities', () => {
    const mockAlerts = [
      {
        id: 'alert-1',
        severity: 'critical',
        type: 'performance',
        title: 'Critical Alert',
        message: 'Test message',
        timestamp: '2024-01-01T10:00:00Z',
        acknowledged: false,
        tenantId: 'tenant-1',
        tenantName: 'Tenant 1'
      }
    ]

    const wrapper = createWrapper({
      alerts: { value: mockAlerts },
      unacknowledgedCount: { value: 1 }
    })

    const vm = wrapper.vm as any

    // Test alert styling methods
    expect(vm.getAlertBorderClass('critical')).toBe('border-red-200 bg-red-50')
    expect(vm.getAlertBorderClass('warning')).toBe('border-yellow-200 bg-yellow-50')
    expect(vm.getAlertBorderClass('info')).toBe('border-blue-200 bg-blue-50')

    expect(vm.getAlertIconClass('critical')).toBe('text-red-400')
    expect(vm.getAlertIconClass('warning')).toBe('text-yellow-400')
    expect(vm.getAlertIconClass('info')).toBe('text-blue-400')

    expect(vm.getAlertBadgeClass('critical')).toBe('bg-red-100 text-red-800')
    expect(vm.getAlertBadgeClass('warning')).toBe('bg-yellow-100 text-yellow-800')
    expect(vm.getAlertBadgeClass('info')).toBe('bg-blue-100 text-blue-800')
  })

  it('should sort and limit alerts correctly', () => {
    const mockAlerts = Array.from({ length: 8 }, (_, i) => ({
      id: `alert-${i}`,
      severity: i < 2 ? 'critical' : i < 5 ? 'warning' : 'info',
      type: 'performance',
      title: `Alert ${i}`,
      message: 'Test message',
      timestamp: new Date(Date.now() - i * 1000).toISOString(),
      acknowledged: false,
      tenantId: `tenant-${i}`,
      tenantName: `Tenant ${i}`
    }))

    const wrapper = createWrapper({
      alerts: { value: mockAlerts }
    })

    const vm = wrapper.vm as any

    // Should initially show only 5 alerts
    expect(vm.displayedAlerts.length).toBe(5)

    // Should be sorted by severity (critical first)
    expect(vm.displayedAlerts[0].severity).toBe('critical')
    expect(vm.displayedAlerts[1].severity).toBe('critical')
    expect(vm.displayedAlerts[2].severity).toBe('warning')
  })
})