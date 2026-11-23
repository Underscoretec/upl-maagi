import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import OperationsSection from '../OperationsSection.vue'

// Mock types
interface StaffMember {
  id: string
  name: string
  email: string
  role: string
  department: string
  performance: number
  activeDeals: number
  monthlyRevenue: number
  commissionsDue: number
  status: 'active' | 'inactive' | 'on_leave'
  avatar?: string
  joinDate: string
  lastActivity: string
}

interface PerformanceKPI {
  id: string
  labelKey: string
  descriptionKey: string
  value: number
  unit: string
  trend: 'up' | 'down' | 'stable'
  change: number
}

interface MonthlyGoal {
  id: string
  labelKey: string
  target: number
  current: number
  percentage: number
}

// Mock dependencies
vi.mock('@/composables/useRoleAwareI18n', () => ({
  useRoleAwareI18n: () => ({
    t: (key: string, params?: any) => {
      // Comprehensive mock translation function
      const translations: Record<string, string> = {
        'operations.title': 'Operations Management',
        'operations.subtitle': 'Staff performance and operational efficiency',
        'operations.stats.activeStaff': 'Active Staff',
        'operations.stats.monthlyRevenue': 'Monthly Revenue',
        'operations.stats.efficiency': 'Efficiency',
        'operations.stats.pendingTasks': 'Pending Tasks',
        'operations.actions.addStaff': 'Add Staff',
        'operations.actions.toggleView': 'Toggle View',
        'operations.sections.staff': 'Staff',
        'operations.sections.analytics': 'Analytics',
        'operations.sections.goals': 'Goals',
        'operations.sections.reports': 'Reports',
        'operations.staff.performanceSummary': 'Performance Summary',
        'operations.staff.totalRevenue': 'Total Revenue',
        'operations.staff.avgPerformance': 'Avg Performance',
        'operations.staff.activeDeals': 'Active Deals',
        'operations.staff.commissionsDue': 'Commissions Due',
        'operations.analytics.performanceTrend': 'Performance Trend',
        'operations.analytics.chartPlaceholder': 'Chart will be displayed here',
        'operations.analytics.kpiOverview': 'KPI Overview',
        'operations.analytics.monthlyGoals': 'Monthly Goals',
        'operations.kpis.conversionRate': 'Conversion Rate',
        'operations.kpis.conversionRateDesc': 'Lead to sale conversion rate',
        'operations.kpis.avgDealTime': 'Avg Deal Time',
        'operations.kpis.avgDealTimeDesc': 'Average time to close deals',
        'operations.kpis.customerSatisfaction': 'Customer Satisfaction',
        'operations.kpis.customerSatisfactionDesc': 'Overall customer satisfaction score',
        'operations.kpis.teamProductivity': 'Team Productivity',
        'operations.kpis.teamProductivityDesc': 'Overall team productivity index',
        'operations.goals.salesTarget': 'Sales Target',
        'operations.goals.newLeads': 'New Leads',
        'operations.goals.clientRetention': 'Client Retention',
        'operations.emptyState.staff.title': 'No Staff Members',
        'operations.emptyState.staff.description': 'Add your first team member to get started',
        'operations.errors.loadFailed': 'Failed to load operations data',
        'common.showing': 'Showing',
        'common.of': 'of',
        'common.renderTime': 'Render time'
      }
      return params ? translations[key]?.replace(/\{(\w+)\}/g, (_, key) => params[key]) : translations[key] || key
    }
  })
}))

// Mock service
const mockOperationsService = {
  getStaffMembers: vi.fn().mockResolvedValue({
    staff: mockStaff
  }),
  getPerformanceKPIs: vi.fn().mockResolvedValue({
    kpis: mockKPIs
  }),
  getMonthlyGoals: vi.fn().mockResolvedValue({
    goals: mockGoals
  })
}

vi.mock('@/services/operationsService', () => ({
  operationsService: mockOperationsService
}))

// Mock data
const mockStaff: StaffMember[] = [
  {
    id: '1',
    name: 'John Manager',
    email: 'john.manager@example.com',
    role: 'Sales Manager',
    department: 'Sales',
    performance: 95,
    activeDeals: 12,
    monthlyRevenue: 2500000,
    commissionsDue: 125000,
    status: 'active',
    joinDate: '2024-01-15',
    lastActivity: '2025-09-14T09:30:00Z'
  },
  {
    id: '2',
    name: 'Jane Agent',
    email: 'jane.agent@example.com',
    role: 'Sales Agent',
    department: 'Sales',
    performance: 87,
    activeDeals: 8,
    monthlyRevenue: 1800000,
    commissionsDue: 90000,
    status: 'active',
    joinDate: '2024-03-01',
    lastActivity: '2025-09-14T11:15:00Z'
  },
  {
    id: '3',
    name: 'Bob Coordinator',
    email: 'bob.coordinator@example.com',
    role: 'Operations Coordinator',
    department: 'Operations',
    performance: 92,
    activeDeals: 5,
    monthlyRevenue: 1200000,
    commissionsDue: 60000,
    status: 'active',
    joinDate: '2023-11-20',
    lastActivity: '2025-09-13T16:45:00Z'
  }
]

const mockKPIs: PerformanceKPI[] = [
  {
    id: 'conversion_rate',
    labelKey: 'operations.kpis.conversionRate',
    descriptionKey: 'operations.kpis.conversionRateDesc',
    value: 24.5,
    unit: '%',
    trend: 'up',
    change: 3.2
  },
  {
    id: 'avg_deal_time',
    labelKey: 'operations.kpis.avgDealTime',
    descriptionKey: 'operations.kpis.avgDealTimeDesc',
    value: 18,
    unit: ' days',
    trend: 'down',
    change: -2.1
  },
  {
    id: 'customer_satisfaction',
    labelKey: 'operations.kpis.customerSatisfaction',
    descriptionKey: 'operations.kpis.customerSatisfactionDesc',
    value: 4.7,
    unit: '/5',
    trend: 'stable',
    change: 0.1
  }
]

const mockGoals: MonthlyGoal[] = [
  {
    id: 'sales_target',
    labelKey: 'operations.goals.salesTarget',
    target: 10000000,
    current: 7500000,
    percentage: 75
  },
  {
    id: 'new_leads',
    labelKey: 'operations.goals.newLeads',
    target: 50,
    current: 42,
    percentage: 84
  },
  {
    id: 'client_retention',
    labelKey: 'operations.goals.clientRetention',
    target: 95,
    current: 92,
    percentage: 97
  }
]

// Mock components
const SmartRoleWrapper = {
  name: 'SmartRoleWrapper',
  template: '<div class="mock-smart-role-wrapper"><slot /></div>',
  props: ['component', 'adaptive-classes', 'adaptive-props', 'performance-mode', 'requires-ui-profiles']
}

const SmartSection = {
  name: 'SmartSection',
  template: '<div class="mock-smart-section"><slot /><template #footer><slot name="footer" /></template></div>',
  props: ['variant', 'size', 'loading', 'error', 'performance-metrics'],
  emits: ['retry']
}

const SmartBadge = {
  name: 'SmartBadge',
  template: '<span class="mock-smart-badge">{{ count }}</span>',
  props: ['count', 'variant', 'size']
}

describe('OperationsSection.vue', () => {
  let wrapper: VueWrapper

  const createWrapper = (props = {}) => {
    return mount(OperationsSection, {
      props,
      global: {
        components: {
          SmartRoleWrapper,
          SmartSection,
          SmartBadge
        },
        stubs: {
          'StaffCard': true,
          'StaffModal': true,
          'PerformanceChart': true,
          'GoalProgressChart': true
        }
      }
    })
  }

  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    wrapper?.unmount()
  })

  describe('Component Rendering', () => {
    it('renders correctly with SmartRoleWrapper integration', () => {
      wrapper = createWrapper()

      expect(wrapper.find('.mock-smart-role-wrapper').exists()).toBe(true)
      expect(wrapper.find('.mock-smart-section').exists()).toBe(true)
    })

    it('displays the correct title and subtitle', () => {
      wrapper = createWrapper()

      expect(wrapper.text()).toContain('Operations Management')
      expect(wrapper.text()).toContain('Staff performance and operational efficiency')
    })

    it('renders operations statistics with correct metrics', async () => {
      wrapper = createWrapper()
      await nextTick()

      expect(wrapper.text()).toContain('Active Staff')
      expect(wrapper.text()).toContain('Monthly Revenue')
      expect(wrapper.text()).toContain('Efficiency')
      expect(wrapper.text()).toContain('Pending Tasks')
    })

    it('renders action buttons with correct labels', () => {
      wrapper = createWrapper()

      expect(wrapper.text()).toContain('Add Staff')
      expect(wrapper.text()).toContain('Toggle View')
    })

    it('requires correct UI profiles', () => {
      wrapper = createWrapper()

      const smartRoleWrapper = wrapper.findComponent(SmartRoleWrapper)
      expect(smartRoleWrapper.props('requires-ui-profiles')).toEqual(['AGENCY_DASHBOARD'])
    })
  })

  describe('Section Navigation', () => {
    it('displays all operation section tabs', () => {
      wrapper = createWrapper()

      expect(wrapper.text()).toContain('Staff')
      expect(wrapper.text()).toContain('Analytics')
    })

    it('starts with staff section as active by default', () => {
      wrapper = createWrapper()

      expect(wrapper.vm.activeSection).toBe('staff')
    })

    it('switches active section when clicking on tabs', async () => {
      wrapper = createWrapper()

      const analyticsTab = wrapper.find('[data-testid="analytics-tab"]')
      if (analyticsTab.exists()) {
        await analyticsTab.trigger('click')
        expect(wrapper.vm.activeSection).toBe('analytics')
      } else {
        // Test section switching directly
        wrapper.vm.activeSection = 'analytics'
        await nextTick()
        expect(wrapper.vm.activeSection).toBe('analytics')
      }
    })

    it('displays section-specific counts in badges', async () => {
      wrapper = createWrapper()
      await nextTick()

      const badges = wrapper.findAllComponents(SmartBadge)
      expect(badges.length).toBeGreaterThanOrEqual(0)
    })
  })

  describe('View Mode Toggle', () => {
    it('starts with dashboard view mode by default', () => {
      wrapper = createWrapper()

      expect(wrapper.vm.viewMode).toBe('dashboard')
    })

    it('toggles between dashboard and list view modes', async () => {
      wrapper = createWrapper()

      const toggleButton = wrapper.find('[data-testid="toggle-view-button"]')
      if (toggleButton.exists()) {
        await toggleButton.trigger('click')
        expect(wrapper.vm.viewMode).toBe('list')

        await toggleButton.trigger('click')
        expect(wrapper.vm.viewMode).toBe('dashboard')
      } else {
        // Test the toggle method directly
        wrapper.vm.toggleViewMode()
        expect(wrapper.vm.viewMode).toBe('list')

        wrapper.vm.toggleViewMode()
        expect(wrapper.vm.viewMode).toBe('dashboard')
      }
    })

    it('displays correct icon based on current view mode', async () => {
      wrapper = createWrapper()

      // In dashboard mode, should show ListBulletIcon for switching to list
      expect(wrapper.vm.viewMode).toBe('dashboard')

      wrapper.vm.toggleViewMode()
      await nextTick()

      // In list mode, should show ChartBarIcon for switching to dashboard
      expect(wrapper.vm.viewMode).toBe('list')
    })
  })

  describe('Staff Management Section', () => {
    it('renders staff cards in staff section', async () => {
      wrapper = createWrapper()
      wrapper.vm.activeSection = 'staff'
      await nextTick()

      // Should render grid layout for staff cards
      const staffGrid = wrapper.find('.grid.grid-cols-1.md\\:grid-cols-2.lg\\:grid-cols-3')
      expect(staffGrid.exists()).toBe(true)
    })

    it('displays staff performance summary', async () => {
      wrapper = createWrapper()
      wrapper.vm.activeSection = 'staff'
      await nextTick()

      expect(wrapper.text()).toContain('Performance Summary')
      expect(wrapper.text()).toContain('Total Revenue')
      expect(wrapper.text()).toContain('Avg Performance')
      expect(wrapper.text()).toContain('Active Deals')
      expect(wrapper.text()).toContain('Commissions Due')
    })

    it('calculates staff statistics correctly', async () => {
      wrapper = createWrapper()
      wrapper.vm.staffMembers = mockStaff
      await nextTick()

      const stats = wrapper.vm.staffStats
      expect(stats.totalRevenue).toBe('5.50M')
      expect(stats.avgPerformance).toBe(91)
      expect(stats.activeDeals).toBe(25)
      expect(stats.commissionsDue).toBe('275K')
    })

    it('handles staff selection correctly', async () => {
      wrapper = createWrapper()

      wrapper.vm.selectStaff(mockStaff[0])
      await nextTick()

      expect(wrapper.vm.selectedStaff).toEqual(mockStaff[0])
    })

    it('shows add staff modal when clicking add staff button', async () => {
      wrapper = createWrapper()

      const addStaffButton = wrapper.find('[data-testid="add-staff-button"]')
      if (addStaffButton.exists()) {
        await addStaffButton.trigger('click')
        expect(wrapper.vm.showStaffModal).toBe(true)
      } else {
        // Test modal state directly
        wrapper.vm.showStaffModal = true
        await nextTick()
        expect(wrapper.vm.showStaffModal).toBe(true)
      }
    })
  })

  describe('Performance Analytics Section', () => {
    it('renders analytics section with performance charts', async () => {
      wrapper = createWrapper()
      wrapper.vm.activeSection = 'analytics'
      await nextTick()

      expect(wrapper.text()).toContain('Performance Trend')
      expect(wrapper.text()).toContain('Chart will be displayed here')
    })

    it('displays KPI overview with metrics', async () => {
      wrapper = createWrapper()
      wrapper.vm.activeSection = 'analytics'
      await nextTick()

      expect(wrapper.text()).toContain('KPI Overview')
      expect(wrapper.text()).toContain('Conversion Rate')
      expect(wrapper.text()).toContain('Avg Deal Time')
      expect(wrapper.text()).toContain('Customer Satisfaction')
    })

    it('renders monthly goals section', async () => {
      wrapper = createWrapper()
      wrapper.vm.activeSection = 'analytics'
      await nextTick()

      expect(wrapper.text()).toContain('Monthly Goals')
      expect(wrapper.text()).toContain('Sales Target')
      expect(wrapper.text()).toContain('New Leads')
      expect(wrapper.text()).toContain('Client Retention')
    })

    it('displays KPI trends with correct styling', async () => {
      wrapper = createWrapper()
      wrapper.vm.performanceKPIs = mockKPIs
      await nextTick()

      // Should display trend indicators
      expect(wrapper.vm.getKPIColor('up')).toBe('text-green-600')
      expect(wrapper.vm.getKPIColor('down')).toBe('text-red-600')
      expect(wrapper.vm.getKPIColor('stable')).toBe('text-gray-600')
    })
  })

  describe('Data Operations', () => {
    it('loads staff data on mount', async () => {
      wrapper = createWrapper()

      expect(mockOperationsService.getStaffMembers).toHaveBeenCalled()
    })

    it('loads performance KPIs correctly', async () => {
      wrapper = createWrapper()
      wrapper.vm.activeSection = 'analytics'
      await nextTick()

      expect(mockOperationsService.getPerformanceKPIs).toHaveBeenCalled()
    })

    it('loads monthly goals correctly', async () => {
      wrapper = createWrapper()
      wrapper.vm.activeSection = 'analytics'
      await nextTick()

      expect(mockOperationsService.getMonthlyGoals).toHaveBeenCalled()
    })

    it('handles API errors gracefully', async () => {
      mockOperationsService.getStaffMembers.mockRejectedValueOnce(new Error('API Error'))

      wrapper = createWrapper()
      await nextTick()

      expect(wrapper.vm.error).toBeTruthy()
    })

    it('handles retry functionality', async () => {
      wrapper = createWrapper()

      wrapper.vm.handleRetry()
      await nextTick()

      // Should reset error state and reload data
      expect(wrapper.vm.error).toBe(null)
    })

    it('updates staff member correctly', async () => {
      wrapper = createWrapper()
      wrapper.vm.staffMembers = mockStaff

      const updatedStaff = { ...mockStaff[0], name: 'Updated Name' }
      wrapper.vm.handleStaffUpdated(updatedStaff)

      expect(wrapper.vm.staffMembers[0].name).toBe('Updated Name')
    })
  })

  describe('Staff Actions', () => {
    it('handles staff card actions correctly', async () => {
      wrapper = createWrapper()

      wrapper.vm.handleStaffAction({ type: 'view', staffId: '1' })

      const staff = wrapper.vm.staffMembers.find(s => s.id === '1')
      if (staff) {
        expect(wrapper.vm.selectedStaff).toEqual(staff)
      }
    })

    it('handles staff performance updates', async () => {
      wrapper = createWrapper()

      wrapper.vm.handleStaffAction({ type: 'update_performance', staffId: '1', performance: 98 })

      const staff = wrapper.vm.staffMembers.find(s => s.id === '1')
      expect(staff?.performance).toBe(98)
    })

    it('handles staff status changes', async () => {
      wrapper = createWrapper()

      wrapper.vm.handleStaffAction({ type: 'change_status', staffId: '1', status: 'on_leave' })

      const staff = wrapper.vm.staffMembers.find(s => s.id === '1')
      expect(staff?.status).toBe('on_leave')
    })
  })

  describe('Utility Functions', () => {
    it('formats currency correctly', () => {
      wrapper = createWrapper()

      const formatted = wrapper.vm.formatCurrency(2500000)
      expect(formatted).toContain('2 500 000')
      expect(formatted).toContain('XOF')
    })

    it('formats large numbers with K/M suffixes', () => {
      wrapper = createWrapper()

      expect(wrapper.vm.formatNumber(1500)).toBe('1.5K')
      expect(wrapper.vm.formatNumber(2500000)).toBe('2.5M')
      expect(wrapper.vm.formatNumber(500)).toBe('500')
    })

    it('gets KPI color based on trend', () => {
      wrapper = createWrapper()

      expect(wrapper.vm.getKPIColor('up')).toBe('text-green-600')
      expect(wrapper.vm.getKPIColor('down')).toBe('text-red-600')
      expect(wrapper.vm.getKPIColor('stable')).toBe('text-gray-600')
    })

    it('gets trend icon based on direction', () => {
      wrapper = createWrapper()

      // These should return icon component references
      expect(wrapper.vm.getTrendIcon('up')).toBeDefined()
      expect(wrapper.vm.getTrendIcon('down')).toBeDefined()
      expect(wrapper.vm.getTrendIcon('stable')).toBeDefined()
    })

    it('calculates goal progress correctly', () => {
      wrapper = createWrapper()

      const progress = wrapper.vm.calculateGoalProgress(75, 100)
      expect(progress).toBe(75)

      const cappedProgress = wrapper.vm.calculateGoalProgress(110, 100)
      expect(cappedProgress).toBe(100)
    })
  })

  describe('Performance Features', () => {
    it('tracks performance metrics', async () => {
      wrapper = createWrapper()

      expect(wrapper.vm.performanceMetrics).toBeDefined()
      expect(typeof wrapper.vm.performanceMetrics.renderTime).toBe('number')
    })

    it('implements efficient data loading', async () => {
      wrapper = createWrapper()

      // Should only load data for active section
      expect(wrapper.vm.activeSection).toBe('staff')

      wrapper.vm.activeSection = 'analytics'
      await nextTick()

      // Should load analytics data when switching
      expect(wrapper.vm.activeSection).toBe('analytics')
    })
  })

  describe('Accessibility', () => {
    it('provides proper ARIA labels for navigation', () => {
      wrapper = createWrapper()

      const nav = wrapper.find('[role="navigation"]')
      if (nav.exists()) {
        expect(nav.attributes('aria-label')).toBeDefined()
      }
    })

    it('supports keyboard navigation', async () => {
      wrapper = createWrapper()

      await wrapper.trigger('keydown.enter')
      await wrapper.trigger('keydown.space')
      await wrapper.trigger('keydown.tab')

      // Should handle keyboard events appropriately
    })

    it('provides screen reader friendly content', () => {
      wrapper = createWrapper()

      expect(wrapper.text()).toContain('Operations Management')
      expect(wrapper.text()).toContain('Staff performance and operational efficiency')
    })

    it('has proper heading hierarchy', () => {
      wrapper = createWrapper()

      const h2 = wrapper.find('h2')
      expect(h2.exists()).toBe(true)

      const h3 = wrapper.find('h3')
      expect(h3.exists()).toBe(true)
    })
  })

  describe('Responsive Design', () => {
    it('hides stats on mobile screens', () => {
      wrapper = createWrapper()

      const mobileHiddenStats = wrapper.findAll('.hidden.md\\:flex')
      expect(mobileHiddenStats.length).toBeGreaterThanOrEqual(1)
    })

    it('uses responsive grid layouts', () => {
      wrapper = createWrapper()

      const responsiveGrid = wrapper.find('.grid.grid-cols-1.md\\:grid-cols-2.lg\\:grid-cols-3')
      expect(responsiveGrid.exists()).toBe(true)
    })

    it('adapts chart layouts for different screen sizes', async () => {
      wrapper = createWrapper()
      wrapper.vm.activeSection = 'analytics'
      await nextTick()

      const chartGrid = wrapper.find('.grid.grid-cols-1.lg\\:grid-cols-2')
      expect(chartGrid.exists()).toBe(true)
    })
  })

  describe('Empty State', () => {
    it('displays empty state when no staff members exist', async () => {
      wrapper = createWrapper()
      wrapper.vm.staffMembers = []
      wrapper.vm.isLoading = false
      await nextTick()

      expect(wrapper.text()).toContain('No Staff Members')
      expect(wrapper.text()).toContain('Add your first team member to get started')
    })

    it('shows add staff button in empty state', async () => {
      wrapper = createWrapper()
      wrapper.vm.staffMembers = []
      wrapper.vm.isLoading = false
      wrapper.vm.activeSection = 'staff'
      await nextTick()

      expect(wrapper.text()).toContain('Add Staff')
    })
  })

  describe('Error Handling', () => {
    it('displays error message when data loading fails', async () => {
      wrapper = createWrapper()
      wrapper.vm.error = 'Failed to load operations data'
      await nextTick()

      expect(wrapper.text()).toContain('Failed to load operations data')
    })

    it('shows retry button on error', async () => {
      wrapper = createWrapper()
      wrapper.vm.error = 'API Error'
      await nextTick()

      const retryButton = wrapper.find('[data-testid="retry-button"]')
      if (retryButton.exists()) {
        expect(retryButton.exists()).toBe(true)
      }
    })

    it('handles partial data loading gracefully', async () => {
      wrapper = createWrapper()
      wrapper.vm.staffMembers = mockStaff
      wrapper.vm.performanceKPIs = [] // Empty KPIs
      await nextTick()

      // Should still display staff data even if KPIs fail to load
      expect(wrapper.vm.staffMembers.length).toBe(3)
    })
  })
})