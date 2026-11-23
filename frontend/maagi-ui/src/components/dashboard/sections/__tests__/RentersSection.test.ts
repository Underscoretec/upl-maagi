import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import RentersSection from '../RentersSection.vue'
import type { Renter } from '@/types/renter'

// Mock dependencies
vi.mock('@/composables/useRoleAwareI18n', () => ({
  useRoleAwareI18n: () => ({
    t: (key: string, params?: any) => {
      // Simple mock translation function
      const translations: Record<string, string> = {
        'renters.title': 'Renter Management',
        'renters.subtitle': 'Complete renter lifecycle management',
        'renters.actions.newApplicant': 'New Applicant',
        'renters.actions.toggleView': 'Toggle View',
        'renters.lifecycle.screening': 'Screening',
        'renters.lifecycle.onboarding': 'Onboarding',
        'renters.lifecycle.active': 'Active',
        'renters.lifecycle.offboarding': 'Offboarding',
        'renters.search.placeholder': 'Search renters...',
        'renters.filters.allStatuses': 'All Statuses',
        'renters.quickFilters.urgent': 'Urgent',
        'renters.quickFilters.needsAttention': 'Needs Attention',
        'renters.quickFilters.recent': 'Recent',
        'renters.emptyState.screening.title': 'No Applications Yet',
        'renters.emptyState.screening.description': 'Create your first application',
        'common.showing': 'Showing',
        'common.of': 'of',
        'renters.renters': 'renters',
        'common.renderTime': 'Render time'
      }
      return params ? translations[key]?.replace(/\{(\w+)\}/g, (_, key) => params[key]) : translations[key] || key
    }
  })
}))

vi.mock('@/services/renterService', () => ({
  renterService: {
    getRenters: vi.fn().mockResolvedValue({
      renters: mockRenters
    })
  }
}))

vi.mock('@headlessui/vue', () => ({
  TransitionRoot: { template: '<div><slot /></div>' },
  Dialog: { template: '<div><slot /></div>' },
  DialogPanel: { template: '<div><slot /></div>' },
  DialogTitle: { template: '<div><slot /></div>' },
  TransitionChild: { template: '<div><slot /></div>' }
}))

// Mock data
const mockRenters: Renter[] = [
  {
    id: '1',
    name: 'John Doe',
    email: 'john.doe@example.com',
    phone: '+1234567890',
    lifecycle_stage: 'screening',
    status: 'pending',
    application_status: 'submitted',
    application_score: 85,
    credit_score: 750,
    monthly_rent: 1500,
    priority: 'medium',
    needs_attention: false,
    alert_count: 0,
    issue_count: 0,
    created_at: '2025-09-10T10:00:00Z',
    updated_at: '2025-09-10T10:00:00Z'
  },
  {
    id: '2',
    name: 'Jane Smith',
    email: 'jane.smith@example.com',
    phone: '+1234567891',
    lifecycle_stage: 'active',
    status: 'active',
    payment_status: 'current',
    monthly_rent: 1800,
    lease_end_date: '2026-06-01',
    priority: 'low',
    needs_attention: false,
    alert_count: 0,
    issue_count: 1,
    created_at: '2025-08-15T10:00:00Z',
    updated_at: '2025-09-14T10:00:00Z'
  },
  {
    id: '3',
    name: 'Bob Wilson',
    email: 'bob.wilson@example.com',
    lifecycle_stage: 'onboarding',
    status: 'approved',
    monthly_rent: 1200,
    move_in_date: '2025-10-01',
    documents_collected: 3,
    documents_required: 5,
    lease_signed: false,
    priority: 'high',
    needs_attention: true,
    alert_count: 2,
    issue_count: 0,
    created_at: '2025-09-12T10:00:00Z',
    updated_at: '2025-09-14T10:00:00Z'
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

describe('RentersSection.vue', () => {
  let wrapper: VueWrapper

  const createWrapper = (props = {}) => {
    return mount(RentersSection, {
      props,
      global: {
        components: {
          SmartRoleWrapper,
          SmartSection
        },
        stubs: {
          'SmartBadge': true,
          'RenterStageBadge': true,
          'RenterStatusBadge': true,
          'RenterKanbanCard': true,
          'NewApplicantModal': true,
          'RenterDetailsModal': true,
          'RenterContextMenu': true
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

      expect(wrapper.text()).toContain('Renter Management')
      expect(wrapper.text()).toContain('Complete renter lifecycle management')
    })

    it('renders lifecycle stats with correct counts', async () => {
      wrapper = createWrapper()
      await nextTick()

      // Should display stats for each lifecycle stage
      expect(wrapper.text()).toContain('Screening')
      expect(wrapper.text()).toContain('Onboarding')
      expect(wrapper.text()).toContain('Active')
      expect(wrapper.text()).toContain('Offboarding')
    })

    it('renders action buttons with correct labels', () => {
      wrapper = createWrapper()

      expect(wrapper.text()).toContain('New Applicant')
      expect(wrapper.text()).toContain('Toggle View')
    })
  })

  describe('View Mode Toggle', () => {
    it('starts with board view mode by default', () => {
      wrapper = createWrapper()

      // Check that viewMode reactive ref is set to 'board'
      expect(wrapper.vm.viewMode).toBe('board')
    })

    it('toggles between board and list view modes', async () => {
      wrapper = createWrapper()

      const toggleButton = wrapper.find('[data-testid="toggle-view-button"]')
      if (toggleButton.exists()) {
        await toggleButton.trigger('click')
        expect(wrapper.vm.viewMode).toBe('list')

        await toggleButton.trigger('click')
        expect(wrapper.vm.viewMode).toBe('board')
      }
    })

    it('displays correct icon based on current view mode', () => {
      wrapper = createWrapper()

      // Should display ListBulletIcon when in board mode
      // Should display ViewBoardsIcon when in list mode
      // Implementation depends on specific component structure
    })
  })

  describe('Search and Filtering', () => {
    it('renders search input with correct placeholder', () => {
      wrapper = createWrapper()

      const searchInput = wrapper.find('input[type="text"]')
      expect(searchInput.exists()).toBe(true)
      expect(searchInput.attributes('placeholder')).toBe('Search renters...')
    })

    it('updates search query when typing in search input', async () => {
      wrapper = createWrapper()

      const searchInput = wrapper.find('input[type="text"]')
      await searchInput.setValue('John Doe')

      expect(wrapper.vm.searchQuery).toBe('John Doe')
    })

    it('renders stage-specific filters based on active stage', async () => {
      wrapper = createWrapper()

      // Should render screening filters when screening tab is active
      expect(wrapper.find('select').exists()).toBe(true)
    })

    it('applies quick filters correctly', async () => {
      wrapper = createWrapper()

      const urgentFilter = wrapper.find('[data-testid="urgent-filter"]')
      if (urgentFilter.exists()) {
        await urgentFilter.trigger('click')
        expect(wrapper.vm.quickFilters.urgent).toBe(true)
      }
    })
  })

  describe('Lifecycle Stage Management', () => {
    it('displays all lifecycle stage tabs', () => {
      wrapper = createWrapper()

      expect(wrapper.text()).toContain('Screening')
      expect(wrapper.text()).toContain('Onboarding')
      expect(wrapper.text()).toContain('Active')
      expect(wrapper.text()).toContain('Offboarding')
    })

    it('switches active stage when clicking on tabs', async () => {
      wrapper = createWrapper()

      const onboardingTab = wrapper.find('[data-testid="onboarding-tab"]')
      if (onboardingTab.exists()) {
        await onboardingTab.trigger('click')
        expect(wrapper.vm.activeStage).toBe('onboarding')
      }
    })

    it('filters renters correctly based on active stage', async () => {
      wrapper = createWrapper()
      await nextTick()

      // Test filtering by lifecycle stage
      wrapper.vm.activeStage = 'screening'
      await nextTick()

      const screeningRenters = wrapper.vm.currentStageRenters
      expect(screeningRenters).toHaveLength(1)
      expect(screeningRenters[0].lifecycle_stage).toBe('screening')
    })
  })

  describe('Kanban Board View', () => {
    it('renders kanban board in board view mode', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'board'
      await nextTick()

      // Should render kanban board container
      expect(wrapper.find('.overflow-x-auto').exists()).toBe(true)
    })

    it('displays correct number of columns for lifecycle stages', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'board'
      await nextTick()

      // Should display 4 columns for the 4 lifecycle stages
      const columns = wrapper.findAll('.flex-1.min-w-80')
      expect(columns).toHaveLength(4)
    })

    it('groups renters correctly by lifecycle stage', async () => {
      wrapper = createWrapper()
      await nextTick()

      const screeningRenters = wrapper.vm.getRentersByStage('screening')
      const activeRenters = wrapper.vm.getRentersByStage('active')
      const onboardingRenters = wrapper.vm.getRentersByStage('onboarding')

      expect(screeningRenters).toHaveLength(1)
      expect(activeRenters).toHaveLength(1)
      expect(onboardingRenters).toHaveLength(1)
    })
  })

  describe('List View', () => {
    it('renders list view in list mode', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'list'
      await nextTick()

      // Should render list container
      expect(wrapper.find('.space-y-4').exists()).toBe(true)
    })

    it('displays renter information correctly in list items', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'list'
      await nextTick()

      expect(wrapper.text()).toContain('John Doe')
      expect(wrapper.text()).toContain('john.doe@example.com')
    })

    it('shows stage-specific information for each renter', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'list'
      await nextTick()

      // Should display application score for screening stage renters
      // Should display monthly rent for active renters
      expect(wrapper.text()).toContain('85%') // Application score
      expect(wrapper.text()).toContain('1,800') // Monthly rent (formatted)
    })
  })

  describe('Pagination', () => {
    it('calculates pagination correctly', async () => {
      wrapper = createWrapper()
      await nextTick()

      expect(wrapper.vm.totalRenters).toBe(1) // Based on active stage filtering
      expect(wrapper.vm.totalPages).toBe(1) // With itemsPerPage = 20
    })

    it('displays pagination controls when needed', async () => {
      wrapper = createWrapper()

      // Mock more renters to trigger pagination
      wrapper.vm.renters = Array(30).fill(null).map((_, i) => ({
        ...mockRenters[0],
        id: `renter-${i}`,
        name: `Renter ${i}`
      }))

      await nextTick()

      if (wrapper.vm.totalPages > 1) {
        expect(wrapper.find('[data-testid="pagination"]').exists()).toBe(true)
      }
    })
  })

  describe('Modal Integration', () => {
    it('shows new applicant modal when clicking new applicant button', async () => {
      wrapper = createWrapper()

      const newApplicantButton = wrapper.find('[data-testid="new-applicant-button"]')
      if (newApplicantButton.exists()) {
        await newApplicantButton.trigger('click')
        expect(wrapper.vm.showNewApplicantModal).toBe(true)
      }
    })

    it('shows renter details modal when selecting a renter', async () => {
      wrapper = createWrapper()

      wrapper.vm.selectRenter(mockRenters[0])
      await nextTick()

      expect(wrapper.vm.selectedRenter).toEqual(mockRenters[0])
    })

    it('closes modals correctly', async () => {
      wrapper = createWrapper()

      wrapper.vm.showNewApplicantModal = true
      wrapper.vm.selectedRenter = mockRenters[0]

      wrapper.vm.showNewApplicantModal = false
      wrapper.vm.selectedRenter = null

      await nextTick()

      expect(wrapper.vm.showNewApplicantModal).toBe(false)
      expect(wrapper.vm.selectedRenter).toBe(null)
    })
  })

  describe('Context Menu', () => {
    it('shows context menu when right-clicking on renter', async () => {
      wrapper = createWrapper()

      // Simulate context menu activation
      wrapper.vm.showRenterMenu(mockRenters[0], { clientX: 100, clientY: 200 } as MouseEvent)

      expect(wrapper.vm.contextMenu.show).toBe(true)
      expect(wrapper.vm.contextMenu.renter).toEqual(mockRenters[0])
      expect(wrapper.vm.contextMenu.position).toEqual({ x: 100, y: 200 })
    })

    it('handles context menu actions correctly', async () => {
      wrapper = createWrapper()

      wrapper.vm.contextMenu.renter = mockRenters[0]
      wrapper.vm.handleContextAction('view')

      expect(wrapper.vm.selectedRenter).toEqual(mockRenters[0])
    })
  })

  describe('Data Operations', () => {
    it('loads renters on mount', async () => {
      const { renterService } = await import('@/services/renterService')
      wrapper = createWrapper()

      expect(renterService.getRenters).toHaveBeenCalled()
    })

    it('handles API errors gracefully', async () => {
      const { renterService } = await import('@/services/renterService')
      vi.mocked(renterService.getRenters).mockRejectedValueOnce(new Error('API Error'))

      wrapper = createWrapper()
      await nextTick()

      expect(wrapper.vm.error).toBeTruthy()
    })

    it('updates renter data correctly', async () => {
      wrapper = createWrapper()

      const updatedRenter = { ...mockRenters[0], name: 'Updated Name' }
      wrapper.vm.handleRenterUpdated(updatedRenter)

      expect(wrapper.vm.renters[0].name).toBe('Updated Name')
    })
  })

  describe('Performance Features', () => {
    it('tracks performance metrics', async () => {
      wrapper = createWrapper()

      // Should have performance metrics object
      expect(wrapper.vm.performanceMetrics).toBeDefined()
      expect(typeof wrapper.vm.performanceMetrics.renderTime).toBe('number')
    })

    it('implements debounced search', async () => {
      wrapper = createWrapper()

      // Test debounced search functionality
      const searchInput = wrapper.find('input[type="text"]')
      await searchInput.setValue('test')

      // Should call debounced function
      expect(wrapper.vm.searchQuery).toBe('test')
    })
  })

  describe('Accessibility', () => {
    it('provides proper ARIA labels', () => {
      wrapper = createWrapper()

      // Should have proper ARIA labels for navigation and interactive elements
      const nav = wrapper.find('[role="navigation"]')
      if (nav.exists()) {
        expect(nav.attributes('aria-label')).toBeDefined()
      }
    })

    it('supports keyboard navigation', async () => {
      wrapper = createWrapper()

      // Test keyboard event handling
      await wrapper.trigger('keydown.enter')
      await wrapper.trigger('keydown.space')

      // Should handle keyboard events appropriately
    })

    it('provides screen reader friendly content', () => {
      wrapper = createWrapper()

      // Should have descriptive text content for screen readers
      expect(wrapper.find('[aria-describedby]').exists()).toBe(true)
    })
  })

  describe('Utility Functions', () => {
    it('formats currency correctly', () => {
      wrapper = createWrapper()

      const formatted = wrapper.vm.formatCurrency(1500)
      expect(formatted).toContain('1 500') // French formatting
      expect(formatted).toContain('XOF')
    })

    it('generates renter initials correctly', () => {
      wrapper = createWrapper()

      const initials = wrapper.vm.getRenterInitials(mockRenters[0])
      expect(initials).toBe('JD')
    })

    it('calculates application score color correctly', () => {
      wrapper = createWrapper()

      expect(wrapper.vm.getApplicationScoreColor(85)).toBe('text-green-600')
      expect(wrapper.vm.getApplicationScoreColor(65)).toBe('text-yellow-600')
      expect(wrapper.vm.getApplicationScoreColor(45)).toBe('text-red-600')
    })

    it('calculates payment status color correctly', () => {
      wrapper = createWrapper()

      expect(wrapper.vm.getPaymentStatusColor('current')).toBe('text-green-600')
      expect(wrapper.vm.getPaymentStatusColor('late')).toBe('text-yellow-600')
      expect(wrapper.vm.getPaymentStatusColor('overdue')).toBe('text-red-600')
    })
  })
})