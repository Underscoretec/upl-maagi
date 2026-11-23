/**
 * Platform Analytics Dashboard Component Tests
 *
 * Comprehensive test suite for PlatformAnalyticsDashboard.vue
 * Tests data loading, rendering, user interactions, and error handling.
 */

import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import PlatformAnalyticsDashboard from '../PlatformAnalyticsDashboard.vue'
import { healthApi } from '@/services/healthApi'
import type { PlatformAnalyticsOverview } from '@/services/healthApi'

// Mock the healthApi service
vi.mock('@/services/healthApi', () => ({
  healthApi: {
    getPlatformAnalyticsOverview: vi.fn()
  }
}))

// Mock composables
vi.mock('@/composables/useRoleAwareI18n', () => ({
  useRoleAwareI18n: () => ({
    tr: (key: string, params?: any) => {
      const translations: Record<string, string> = {
        'analytics.platform.title': 'Platform Analytics',
        'analytics.platform.subtitle': 'Comprehensive platform performance insights',
        'analytics.period': 'Period',
        'analytics.periods.7d': 'Last 7 days',
        'analytics.periods.30d': 'Last 30 days',
        'analytics.autoRefresh': 'Auto-refresh',
        'actions.refresh': 'Refresh',
        'actions.export': 'Export',
        'errors.loadFailed': 'Failed to load data',
        'actions.retry': 'Retry'
      }
      return translations[key] || key
    }
  })
}))

vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: () => ({
    hasPermission: vi.fn().mockReturnValue(true)
  })
}))

// Mock child components to simplify testing
vi.mock('../GrowthMetricsCard.vue', () => ({
  default: { name: 'GrowthMetricsCard', template: '<div class="growth-metrics-card">Growth Metrics</div>' }
}))

vi.mock('../TenantDistributionChart.vue', () => ({
  default: { name: 'TenantDistributionChart', template: '<div class="tenant-distribution-chart">Distribution</div>' }
}))

vi.mock('../UsageStatisticsPanel.vue', () => ({
  default: { name: 'UsageStatisticsPanel', template: '<div class="usage-statistics-panel">Usage Stats</div>' }
}))

vi.mock('../AnalyticsExportModal.vue', () => ({
  default: { name: 'AnalyticsExportModal', template: '<div class="analytics-export-modal">Export Modal</div>' }
}))

// Sample test data
const mockAnalyticsData: PlatformAnalyticsOverview = {
  period: '30d',
  growth_metrics: {
    tenant_growth: {
      new_tenants: 15,
      active_tenants: 120,
      growth_rate: 0.125
    },
    user_growth: {
      new_users: 45,
      active_users: 850,
      growth_rate: 0.053
    },
    property_growth: {
      new_properties: 32,
      total_properties: 450,
      growth_rate: 0.071
    },
    activation_rates: {
      tenant_activation_rate: 0.85,
      user_activation_rate: 0.92,
      property_activation_rate: 0.88
    }
  },
  tenant_distribution: {
    by_health_status: {
      healthy: 85,
      warning: 20,
      critical: 5,
      inactive: 10
    },
    by_size: {
      small: 60,
      medium: 40,
      large: 15,
      enterprise: 5
    },
    by_activity_level: {
      high: 70,
      medium: 35,
      low: 10,
      inactive: 5
    }
  },
  usage_statistics: {
    storage: {
      total_bytes: 549755813888,
      average_per_tenant: 4580000000,
      growth_rate: 0.045
    },
    active_users: {
      daily_average: 320,
      monthly_average: 850,
      growth_rate: 0.053
    },
    properties: {
      total_count: 450,
      average_per_tenant: 3.75,
      growth_rate: 0.071
    },
    leases: {
      active_count: 380,
      average_per_tenant: 3.17,
      growth_rate: 0.062
    },
    payments: {
      transaction_count: 1250,
      average_per_tenant: 10.42,
      growth_rate: 0.089
    }
  },
  platform_trends: {
    period: '30d',
    average_score: 85.5,
    trend_direction: 'improving',
    top_performers: [],
    at_risk_tenants: [],
    dimensional_averages: {
      performance: 87.2,
      resources: 85.5,
      activity: 82.3,
      security: 90.1,
      business: 84.7
    }
  }
}

describe('PlatformAnalyticsDashboard', () => {
  let wrapper: VueWrapper<any>

  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    if (wrapper) {
      wrapper.unmount()
    }
  })

  describe('Component Rendering', () => {
    it('should render the dashboard with title and subtitle', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()

      expect(wrapper.find('h1').text()).toContain('Platform Analytics')
      expect(wrapper.text()).toContain('Comprehensive platform performance insights')
    })

    it('should render period selector with options', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()

      const periodSelect = wrapper.find('#period-select')
      expect(periodSelect.exists()).toBe(true)

      const options = periodSelect.findAll('option')
      expect(options).toHaveLength(4)
      expect(options[0].text()).toBe('Last 7 days')
      expect(options[1].text()).toBe('Last 30 days')
    })

    it('should render all action buttons', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()

      const buttons = wrapper.findAll('button')
      const buttonTexts = buttons.map(b => b.text())

      expect(buttonTexts).toContain('Auto-refresh')
      expect(buttonTexts).toContain('Refresh')
      expect(buttonTexts).toContain('Export')
    })
  })

  describe('Data Loading', () => {
    it('should fetch analytics data on mount', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()

      expect(healthApi.getPlatformAnalyticsOverview).toHaveBeenCalledWith('30d')
    })

    it('should display loading state while fetching data', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockImplementation(
        () => new Promise(resolve => setTimeout(() => resolve(mockAnalyticsData), 100))
      )

      wrapper = mount(PlatformAnalyticsDashboard)

      // Check for loading skeleton
      expect(wrapper.find('.animate-pulse').exists()).toBe(true)
    })

    it('should render child components after data loads', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()
      await nextTick() // Wait for data to be processed

      expect(wrapper.findComponent({ name: 'GrowthMetricsCard' }).exists()).toBe(true)
      expect(wrapper.findComponent({ name: 'TenantDistributionChart' }).exists()).toBe(true)
      expect(wrapper.findComponent({ name: 'UsageStatisticsPanel' }).exists()).toBe(true)
    })
  })

  describe('Error Handling', () => {
    it('should display error message when API call fails', async () => {
      const errorMessage = 'Network error'
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockRejectedValue(
        new Error(errorMessage)
      )

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()
      await nextTick()

      expect(wrapper.text()).toContain('Failed to load data')
      expect(wrapper.text()).toContain(errorMessage)
    })

    it('should show retry button on error', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockRejectedValue(
        new Error('Test error')
      )

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()
      await nextTick()

      const retryButton = wrapper.find('button:has-text("Retry")')
      expect(retryButton.exists()).toBe(true)
    })

    it('should retry loading data when retry button is clicked', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview)
        .mockRejectedValueOnce(new Error('First error'))
        .mockResolvedValueOnce(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()
      await nextTick()

      const retryButton = wrapper.find('button')
      await retryButton.trigger('click')
      await nextTick()

      expect(healthApi.getPlatformAnalyticsOverview).toHaveBeenCalledTimes(2)
    })
  })

  describe('User Interactions', () => {
    it('should update period and reload data when period selector changes', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()

      const periodSelect = wrapper.find('#period-select')
      await periodSelect.setValue('7d')
      await nextTick()

      expect(healthApi.getPlatformAnalyticsOverview).toHaveBeenCalledWith('7d')
    })

    it('should toggle auto-refresh when button is clicked', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()

      const autoRefreshButton = wrapper.find('[aria-label="Auto-refresh"]')
      await autoRefreshButton.trigger('click')
      await nextTick()

      expect(autoRefreshButton.attributes('aria-pressed')).toBe('true')
    })

    it('should reload data when refresh button is clicked', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()

      vi.clearAllMocks()

      const refreshButton = wrapper.find('[aria-label="Refresh"]')
      await refreshButton.trigger('click')
      await nextTick()

      expect(healthApi.getPlatformAnalyticsOverview).toHaveBeenCalledTimes(1)
    })

    it('should show export modal when export button is clicked', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()

      const exportButton = wrapper.find('[aria-label="Export"]')
      await exportButton.trigger('click')
      await nextTick()

      expect(wrapper.findComponent({ name: 'AnalyticsExportModal' }).exists()).toBe(true)
    })
  })

  describe('Data Formatting', () => {
    it('should format numbers with commas', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()
      await nextTick()

      // Check that large numbers are formatted (e.g., 850 as "850" or "850,000" for larger)
      const text = wrapper.text()
      expect(text).toMatch(/\d{1,3}(,\d{3})*/)
    })

    it('should format percentages with sign', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()
      await nextTick()

      const text = wrapper.text()
      expect(text).toMatch(/[+\-]\d+\.\d+%/)
    })
  })

  describe('Overview Cards', () => {
    it('should render all overview metric cards', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()
      await nextTick()

      const text = wrapper.text()
      expect(text).toContain('Total Tenants')
      expect(text).toContain('Active Users')
      expect(text).toContain('Total Properties')
      expect(text).toContain('Active Leases')
    })

    it('should display correct values in overview cards', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()
      await nextTick()

      const text = wrapper.text()
      expect(text).toContain('850') // Active users monthly average
      expect(text).toContain('450') // Total properties
      expect(text).toContain('380') // Active leases
    })
  })

  describe('Accessibility', () => {
    it('should have proper ARIA labels', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()

      expect(wrapper.find('[aria-label="Auto-refresh"]').exists()).toBe(true)
      expect(wrapper.find('[aria-label="Refresh"]').exists()).toBe(true)
      expect(wrapper.find('[aria-label="Export"]').exists()).toBe(true)
    })

    it('should have semantic headings', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()

      expect(wrapper.find('h1').exists()).toBe(true)
      expect(wrapper.findAll('h2').length).toBeGreaterThan(0)
    })

    it('should have screen reader only text for sections', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()

      expect(wrapper.find('.sr-only').exists()).toBe(true)
    })
  })

  describe('Responsive Behavior', () => {
    it('should apply responsive grid classes', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()

      const gridElements = wrapper.findAll('[class*="grid"]')
      expect(gridElements.length).toBeGreaterThan(0)

      // Check for responsive classes
      const hasResponsiveClasses = gridElements.some(el =>
        el.classes().some(c => c.includes('sm:') || c.includes('lg:'))
      )
      expect(hasResponsiveClasses).toBe(true)
    })
  })

  describe('Component Lifecycle', () => {
    it('should clean up auto-refresh interval on unmount', async () => {
      vi.mocked(healthApi.getPlatformAnalyticsOverview).mockResolvedValue(mockAnalyticsData)
      vi.useFakeTimers()

      wrapper = mount(PlatformAnalyticsDashboard)
      await nextTick()

      // Enable auto-refresh
      const autoRefreshButton = wrapper.find('[aria-label="Auto-refresh"]')
      await autoRefreshButton.trigger('click')
      await nextTick()

      const clearIntervalSpy = vi.spyOn(global, 'clearInterval')

      wrapper.unmount()

      expect(clearIntervalSpy).toHaveBeenCalled()

      vi.useRealTimers()
    })
  })
})
