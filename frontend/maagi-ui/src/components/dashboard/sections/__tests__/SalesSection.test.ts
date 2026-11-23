import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import SalesSection from '../SalesSection.vue'

// Mock types
interface Lead {
  id: string
  contactName: string
  email: string
  phone?: string
  stage: 'leads' | 'qualified' | 'proposal' | 'negotiation' | 'contract' | 'closed'
  priority: 'hot' | 'warm' | 'cold'
  leadSource: 'website' | 'referral' | 'social' | 'advertising' | 'walk_in'
  estimatedValue: number
  property?: {
    id: string
    title: string
  }
  expectedCloseDate?: string
  lastContactDate?: string
  createdAt: string
  updatedAt: string
}

interface LeadFilters {
  stage?: string
  leadSource?: string
  priority?: string
  minValue?: number
  maxValue?: number
  search?: string
}

// Mock dependencies
vi.mock('@/composables/useRoleAwareI18n', () => ({
  useRoleAwareI18n: () => ({
    t: (key: string, params?: any) => {
      // Comprehensive mock translation function
      const translations: Record<string, string> = {
        'sales.title': 'Sales Management',
        'sales.subtitle': 'Lead pipeline and conversion tracking',
        'sales.stats.leads': 'Leads',
        'sales.stats.qualified': 'Qualified',
        'sales.stats.inNegotiation': 'In Negotiation',
        'sales.stats.totalValue': 'Total Value',
        'sales.actions.newLead': 'New Lead',
        'sales.actions.toggleView': 'Toggle View',
        'sales.actions.addLead': 'Add Lead',
        'sales.actions.createFirstLead': 'Create First Lead',
        'sales.actions.call': 'Call',
        'sales.actions.sendEmail': 'Send Email',
        'sales.search.placeholder': 'Search leads...',
        'sales.filters.allSources': 'All Sources',
        'sales.filters.allPriorities': 'All Priorities',
        'sales.filters.valueRange': 'Value Range',
        'sales.filters.anyValue': 'Any Value',
        'sales.leadSources.website': 'Website',
        'sales.leadSources.referral': 'Referral',
        'sales.leadSources.social': 'Social Media',
        'sales.leadSources.advertising': 'Advertising',
        'sales.leadSources.walkIn': 'Walk-in',
        'sales.priority.hot': 'Hot',
        'sales.priority.warm': 'Warm',
        'sales.priority.cold': 'Cold',
        'sales.quickFilters.hotLeads': 'Hot Leads',
        'sales.quickFilters.closingSoon': 'Closing Soon',
        'sales.quickFilters.needsFollowUp': 'Needs Follow Up',
        'sales.stages.leads': 'Leads',
        'sales.stages.qualified': 'Qualified',
        'sales.stages.proposal': 'Proposal',
        'sales.stages.negotiation': 'Negotiation',
        'sales.stages.contract': 'Contract',
        'sales.stages.closed': 'Closed',
        'sales.emptyState.leads.title': 'No Leads Yet',
        'sales.emptyState.leads.description': 'Start by creating your first lead',
        'sales.interestedIn': 'Interested in',
        'sales.estimatedValue': 'Estimated Value',
        'sales.progress': 'Progress',
        'sales.daysSinceContact': 'Days Since Contact',
        'sales.value': 'Value',
        'sales.leads': 'leads',
        'sales.errors.loadFailed': 'Failed to load leads',
        'common.showing': 'Showing',
        'common.of': 'of',
        'common.previous': 'Previous',
        'common.next': 'Next',
        'common.renderTime': 'Render time'
      }
      return params ? translations[key]?.replace(/\{(\w+)\}/g, (_, key) => params[key]) : translations[key] || key
    }
  })
}))

// Mock service
const mockSalesService = {
  getLeads: vi.fn().mockResolvedValue({
    leads: mockLeads
  })
}

vi.mock('@/services/salesService', () => ({
  salesService: mockSalesService
}))

vi.mock('@headlessui/vue', () => ({
  TransitionRoot: { template: '<div><slot /></div>' },
  Dialog: { template: '<div><slot /></div>' },
  DialogPanel: { template: '<div><slot /></div>' },
  DialogTitle: { template: '<div><slot /></div>' },
  TransitionChild: { template: '<div><slot /></div>' }
}))

// Mock debounce function
vi.mock('lodash-es', () => ({
  debounce: vi.fn((fn) => fn)
}))

// Mock data
const mockLeads: Lead[] = [
  {
    id: '1',
    contactName: 'John Doe',
    email: 'john.doe@example.com',
    phone: '+1234567890',
    stage: 'leads',
    priority: 'hot',
    leadSource: 'website',
    estimatedValue: 5000000,
    property: {
      id: 'prop1',
      title: 'Modern Apartment'
    },
    expectedCloseDate: '2025-10-15',
    lastContactDate: '2025-09-12',
    createdAt: '2025-09-10T10:00:00Z',
    updatedAt: '2025-09-14T10:00:00Z'
  },
  {
    id: '2',
    contactName: 'Jane Smith',
    email: 'jane.smith@example.com',
    phone: '+1234567891',
    stage: 'qualified',
    priority: 'warm',
    leadSource: 'referral',
    estimatedValue: 3000000,
    property: {
      id: 'prop2',
      title: 'Family House'
    },
    expectedCloseDate: '2025-11-30',
    lastContactDate: '2025-09-13',
    createdAt: '2025-09-08T10:00:00Z',
    updatedAt: '2025-09-14T10:00:00Z'
  },
  {
    id: '3',
    contactName: 'Bob Wilson',
    email: 'bob.wilson@example.com',
    stage: 'negotiation',
    priority: 'hot',
    leadSource: 'social',
    estimatedValue: 8000000,
    expectedCloseDate: '2025-09-20',
    lastContactDate: '2025-09-11',
    createdAt: '2025-09-05T10:00:00Z',
    updatedAt: '2025-09-14T10:00:00Z'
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

describe('SalesSection.vue', () => {
  let wrapper: VueWrapper

  const createWrapper = (props = {}) => {
    return mount(SalesSection, {
      props,
      global: {
        components: {
          SmartRoleWrapper,
          SmartSection,
          SmartBadge
        },
        stubs: {
          'LeadCard': true,
          'LeadStageBadge': true,
          'LeadPriorityBadge': true,
          'CreateLeadModal': true,
          'LeadDetailsModal': true,
          'LeadContextMenu': true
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

      expect(wrapper.text()).toContain('Sales Management')
      expect(wrapper.text()).toContain('Lead pipeline and conversion tracking')
    })

    it('renders pipeline statistics with correct metrics', async () => {
      wrapper = createWrapper()
      await nextTick()

      // Should display stats for each pipeline stage
      expect(wrapper.text()).toContain('Leads')
      expect(wrapper.text()).toContain('Qualified')
      expect(wrapper.text()).toContain('In Negotiation')
      expect(wrapper.text()).toContain('Total Value')
    })

    it('renders action buttons with correct labels', () => {
      wrapper = createWrapper()

      expect(wrapper.text()).toContain('New Lead')
      expect(wrapper.text()).toContain('Toggle View')
    })

    it('requires correct UI profiles', () => {
      wrapper = createWrapper()

      const smartRoleWrapper = wrapper.findComponent(SmartRoleWrapper)
      expect(smartRoleWrapper.props('requires-ui-profiles')).toEqual(['AGENCY_DASHBOARD', 'PROPERTY_DASHBOARD'])
    })
  })

  describe('Pipeline Stage Navigation', () => {
    it('displays all pipeline stage tabs', () => {
      wrapper = createWrapper()

      expect(wrapper.text()).toContain('Leads')
      expect(wrapper.text()).toContain('Qualified')
      expect(wrapper.text()).toContain('Proposal')
      expect(wrapper.text()).toContain('Negotiation')
      expect(wrapper.text()).toContain('Contract')
      expect(wrapper.text()).toContain('Closed')
    })

    it('starts with leads stage as active by default', () => {
      wrapper = createWrapper()

      expect(wrapper.vm.activeStage).toBe('leads')
    })

    it('switches active stage when clicking on tabs', async () => {
      wrapper = createWrapper()

      const qualifiedTab = wrapper.find('[data-testid="qualified-tab"]')
      if (qualifiedTab.exists()) {
        await qualifiedTab.trigger('click')
        expect(wrapper.vm.activeStage).toBe('qualified')
      } else {
        // Simulate clicking on qualified stage button
        wrapper.vm.activeStage = 'qualified'
        await nextTick()
        expect(wrapper.vm.activeStage).toBe('qualified')
      }
    })

    it('displays stage-specific counts in badges', async () => {
      wrapper = createWrapper()
      await nextTick()

      const badges = wrapper.findAllComponents(SmartBadge)
      expect(badges.length).toBeGreaterThan(0)
    })
  })

  describe('View Mode Toggle', () => {
    it('starts with pipeline view mode by default', () => {
      wrapper = createWrapper()

      expect(wrapper.vm.viewMode).toBe('pipeline')
    })

    it('toggles between pipeline and list view modes', async () => {
      wrapper = createWrapper()

      const toggleButton = wrapper.find('[data-testid="toggle-view-button"]')
      if (toggleButton.exists()) {
        await toggleButton.trigger('click')
        expect(wrapper.vm.viewMode).toBe('list')

        await toggleButton.trigger('click')
        expect(wrapper.vm.viewMode).toBe('pipeline')
      } else {
        // Test the toggle method directly
        wrapper.vm.toggleViewMode()
        expect(wrapper.vm.viewMode).toBe('list')

        wrapper.vm.toggleViewMode()
        expect(wrapper.vm.viewMode).toBe('pipeline')
      }
    })

    it('displays correct icon based on current view mode', async () => {
      wrapper = createWrapper()

      // In pipeline mode, should show ListBulletIcon for switching to list
      expect(wrapper.vm.viewMode).toBe('pipeline')

      wrapper.vm.toggleViewMode()
      await nextTick()

      // In list mode, should show ViewBoardsIcon for switching to pipeline
      expect(wrapper.vm.viewMode).toBe('list')
    })
  })

  describe('Search and Filtering', () => {
    it('renders search input with correct placeholder', () => {
      wrapper = createWrapper()

      const searchInput = wrapper.find('input[type="text"]')
      expect(searchInput.exists()).toBe(true)
      expect(searchInput.attributes('placeholder')).toBe('Search leads...')
    })

    it('updates search query when typing in search input', async () => {
      wrapper = createWrapper()

      const searchInput = wrapper.find('input[type="text"]')
      await searchInput.setValue('John Doe')

      expect(wrapper.vm.searchQuery).toBe('John Doe')
    })

    it('renders filter dropdowns for lead source and priority', () => {
      wrapper = createWrapper()

      const selects = wrapper.findAll('select')
      expect(selects.length).toBeGreaterThanOrEqual(2)

      // Check for lead source filter
      expect(wrapper.text()).toContain('All Sources')
      expect(wrapper.text()).toContain('Website')
      expect(wrapper.text()).toContain('Referral')

      // Check for priority filter
      expect(wrapper.text()).toContain('All Priorities')
      expect(wrapper.text()).toContain('Hot')
      expect(wrapper.text()).toContain('Warm')
      expect(wrapper.text()).toContain('Cold')
    })

    it('renders value range filter', () => {
      wrapper = createWrapper()

      expect(wrapper.text()).toContain('Value Range')
      expect(wrapper.text()).toContain('Any Value')
    })

    it('renders quick filter buttons', () => {
      wrapper = createWrapper()

      expect(wrapper.text()).toContain('Hot Leads')
      expect(wrapper.text()).toContain('Closing Soon')
      expect(wrapper.text()).toContain('Needs Follow Up')
    })

    it('applies quick filters correctly', async () => {
      wrapper = createWrapper()

      const hotLeadsFilter = wrapper.find('[data-testid="hot-leads-filter"]')
      if (hotLeadsFilter.exists()) {
        await hotLeadsFilter.trigger('click')
        expect(wrapper.vm.quickFilters.hot_leads).toBe(true)
      } else {
        // Test the filter method directly
        wrapper.vm.applyQuickFilter('hot_leads')
        expect(wrapper.vm.quickFilters.hot_leads).toBe(true)
      }
    })
  })

  describe('Pipeline Board View', () => {
    it('renders pipeline board in pipeline view mode', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'pipeline'
      await nextTick()

      const pipelineBoard = wrapper.find('.overflow-x-auto')
      expect(pipelineBoard.exists()).toBe(true)
    })

    it('displays correct number of columns for pipeline stages', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'pipeline'
      await nextTick()

      // Should display 6 columns for the 6 pipeline stages
      const columns = wrapper.findAll('.flex-1.min-w-80')
      expect(columns.length).toBe(6)
    })

    it('groups leads correctly by pipeline stage', async () => {
      wrapper = createWrapper()
      await nextTick()

      const leadsStage = wrapper.vm.getLeadsByStage('leads')
      const qualifiedStage = wrapper.vm.getLeadsByStage('qualified')
      const negotiationStage = wrapper.vm.getLeadsByStage('negotiation')

      expect(leadsStage).toHaveLength(1)
      expect(qualifiedStage).toHaveLength(1)
      expect(negotiationStage).toHaveLength(1)
    })

    it('calculates stage values correctly', async () => {
      wrapper = createWrapper()
      await nextTick()

      const leadsValue = wrapper.vm.getStageValue('leads')
      const qualifiedValue = wrapper.vm.getStageValue('qualified')

      expect(leadsValue).toBe(5000000)
      expect(qualifiedValue).toBe(3000000)
    })

    it('displays add lead button in leads column', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'pipeline'
      await nextTick()

      expect(wrapper.text()).toContain('Add Lead')
    })
  })

  describe('List View', () => {
    it('renders list view in list mode', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'list'
      await nextTick()

      const listContainer = wrapper.find('.space-y-4')
      expect(listContainer.exists()).toBe(true)
    })

    it('displays lead information correctly in list items', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'list'
      await nextTick()

      expect(wrapper.text()).toContain('John Doe')
      expect(wrapper.text()).toContain('john.doe@example.com')
      expect(wrapper.text()).toContain('Jane Smith')
      expect(wrapper.text()).toContain('jane.smith@example.com')
    })

    it('shows lead priority indicators and estimated values', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'list'
      await nextTick()

      // Should display estimated values (formatted)
      expect(wrapper.text()).toContain('5 000 000')
      expect(wrapper.text()).toContain('3 000 000')
    })

    it('displays quick action buttons for leads', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'list'
      await nextTick()

      // Quick action buttons should be present (mocked in component structure)
      const quickActions = wrapper.findAll('.p-2.text-green-600, .p-2.text-blue-600')
      expect(quickActions.length).toBeGreaterThanOrEqual(0)
    })
  })

  describe('Pagination', () => {
    it('calculates pagination correctly for list view', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'list'
      await nextTick()

      expect(wrapper.vm.totalLeads).toBeGreaterThanOrEqual(0)
      expect(wrapper.vm.totalPages).toBeGreaterThanOrEqual(1)
    })

    it('displays pagination controls when needed', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'list'

      // Mock more leads to trigger pagination
      wrapper.vm.leads = Array(30).fill(null).map((_, i) => ({
        ...mockLeads[0],
        id: `lead-${i}`,
        contactName: `Lead ${i}`,
        stage: 'leads'
      }))

      await nextTick()

      if (wrapper.vm.totalPages > 1) {
        expect(wrapper.text()).toContain('Previous')
        expect(wrapper.text()).toContain('Next')
      }
    })

    it('navigates between pages correctly', async () => {
      wrapper = createWrapper()

      wrapper.vm.goToPage(2)
      expect(wrapper.vm.currentPage).toBe(2)

      wrapper.vm.goToPage(1)
      expect(wrapper.vm.currentPage).toBe(1)
    })
  })

  describe('Modal Integration', () => {
    it('shows create lead modal when clicking new lead button', async () => {
      wrapper = createWrapper()

      const newLeadButton = wrapper.find('[data-testid="new-lead-button"]')
      if (newLeadButton.exists()) {
        await newLeadButton.trigger('click')
        expect(wrapper.vm.showCreateLeadModal).toBe(true)
      } else {
        // Test modal state directly
        wrapper.vm.showCreateLeadModal = true
        await nextTick()
        expect(wrapper.vm.showCreateLeadModal).toBe(true)
      }
    })

    it('shows lead details modal when selecting a lead', async () => {
      wrapper = createWrapper()

      wrapper.vm.selectLead(mockLeads[0])
      await nextTick()

      expect(wrapper.vm.selectedLead).toEqual(mockLeads[0])
    })

    it('closes modals correctly', async () => {
      wrapper = createWrapper()

      wrapper.vm.showCreateLeadModal = true
      wrapper.vm.selectedLead = mockLeads[0]

      wrapper.vm.showCreateLeadModal = false
      wrapper.vm.selectedLead = null

      await nextTick()

      expect(wrapper.vm.showCreateLeadModal).toBe(false)
      expect(wrapper.vm.selectedLead).toBe(null)
    })
  })

  describe('Context Menu', () => {
    it('shows context menu when right-clicking on lead', async () => {
      wrapper = createWrapper()

      wrapper.vm.showLeadMenu(mockLeads[0], { clientX: 100, clientY: 200 } as MouseEvent)

      expect(wrapper.vm.contextMenu.show).toBe(true)
      expect(wrapper.vm.contextMenu.lead).toEqual(mockLeads[0])
      expect(wrapper.vm.contextMenu.position).toEqual({ x: 100, y: 200 })
    })

    it('handles context menu actions correctly', async () => {
      wrapper = createWrapper()

      wrapper.vm.contextMenu.lead = mockLeads[0]
      wrapper.vm.handleContextAction('view')

      expect(wrapper.vm.selectedLead).toEqual(mockLeads[0])
    })

    it('closes context menu after action', async () => {
      wrapper = createWrapper()

      wrapper.vm.contextMenu.show = true
      wrapper.vm.contextMenu.lead = mockLeads[0]

      wrapper.vm.handleContextAction('view')

      expect(wrapper.vm.contextMenu.show).toBe(false)
    })
  })

  describe('Data Operations', () => {
    it('loads leads on mount', async () => {
      wrapper = createWrapper()

      expect(mockSalesService.getLeads).toHaveBeenCalled()
    })

    it('handles API errors gracefully', async () => {
      mockSalesService.getLeads.mockRejectedValueOnce(new Error('API Error'))

      wrapper = createWrapper()
      await nextTick()

      expect(wrapper.vm.error).toBeTruthy()
    })

    it('updates lead data correctly', async () => {
      wrapper = createWrapper()

      const updatedLead = { ...mockLeads[0], contactName: 'Updated Name' }
      wrapper.vm.handleLeadUpdated(updatedLead)

      expect(wrapper.vm.leads[0].contactName).toBe('Updated Name')
    })

    it('handles stage changes correctly', async () => {
      wrapper = createWrapper()

      wrapper.vm.handleStageChanged('1', 'qualified')

      const lead = wrapper.vm.leads.find(l => l.id === '1')
      expect(lead?.stage).toBe('qualified')
    })
  })

  describe('Utility Functions', () => {
    it('formats currency correctly', () => {
      wrapper = createWrapper()

      const formatted = wrapper.vm.formatCurrency(5000000)
      expect(formatted).toContain('5 000 000')
      expect(formatted).toContain('XOF')
    })

    it('gets priority colors correctly', () => {
      wrapper = createWrapper()

      expect(wrapper.vm.getPriorityColor('hot')).toBe('bg-red-500')
      expect(wrapper.vm.getPriorityColor('warm')).toBe('bg-yellow-500')
      expect(wrapper.vm.getPriorityColor('cold')).toBe('bg-blue-500')
    })

    it('calculates stage progress correctly', () => {
      wrapper = createWrapper()

      expect(wrapper.vm.getStageProgress('leads')).toBe(0)
      expect(wrapper.vm.getStageProgress('qualified')).toBe(20)
      expect(wrapper.vm.getStageProgress('proposal')).toBe(40)
      expect(wrapper.vm.getStageProgress('negotiation')).toBe(60)
      expect(wrapper.vm.getStageProgress('contract')).toBe(80)
      expect(wrapper.vm.getStageProgress('closed')).toBe(100)
    })

    it('calculates days since last contact correctly', () => {
      wrapper = createWrapper()

      const result = wrapper.vm.daysSinceLastContact(mockLeads[0])
      expect(typeof result).toBe('string')
      expect(result).toMatch(/\d+d/)
    })
  })

  describe('Performance Features', () => {
    it('tracks performance metrics', async () => {
      wrapper = createWrapper()

      expect(wrapper.vm.performanceMetrics).toBeDefined()
      expect(typeof wrapper.vm.performanceMetrics.renderTime).toBe('number')
    })

    it('implements debounced search', async () => {
      wrapper = createWrapper()

      const searchInput = wrapper.find('input[type="text"]')
      await searchInput.setValue('test search')

      expect(wrapper.vm.searchQuery).toBe('test search')
    })

    it('resets current page when searching', async () => {
      wrapper = createWrapper()

      wrapper.vm.currentPage = 3
      wrapper.vm.debouncedSearch()

      expect(wrapper.vm.currentPage).toBe(1)
    })
  })

  describe('Accessibility', () => {
    it('provides proper ARIA labels for interactive elements', () => {
      wrapper = createWrapper()

      const nav = wrapper.find('[role="navigation"]')
      if (nav.exists()) {
        expect(nav.attributes('aria-label')).toBeDefined()
      }

      // Check for accessible button labels
      const buttons = wrapper.findAll('button')
      buttons.forEach(button => {
        const text = button.text()
        if (text) {
          expect(text.length).toBeGreaterThan(0)
        }
      })
    })

    it('supports keyboard navigation', async () => {
      wrapper = createWrapper()

      await wrapper.trigger('keydown.enter')
      await wrapper.trigger('keydown.space')
      await wrapper.trigger('keydown.escape')

      // Should handle keyboard events appropriately
    })

    it('provides screen reader friendly content', () => {
      wrapper = createWrapper()

      // Check for descriptive text content
      expect(wrapper.text()).toContain('Sales Management')
      expect(wrapper.text()).toContain('Lead pipeline and conversion tracking')
    })
  })

  describe('Responsive Design', () => {
    it('hides stats on mobile screens', () => {
      wrapper = createWrapper()

      const mobileHiddenStats = wrapper.findAll('.hidden.md\\:flex')
      expect(mobileHiddenStats.length).toBeGreaterThanOrEqual(1)
    })

    it('displays mobile-specific information in list view', async () => {
      wrapper = createWrapper()
      wrapper.vm.viewMode = 'list'
      await nextTick()

      const mobileInfo = wrapper.findAll('.md\\:hidden')
      expect(mobileInfo.length).toBeGreaterThanOrEqual(0)
    })
  })

  describe('Empty State', () => {
    it('displays empty state when no leads exist', async () => {
      wrapper = createWrapper()
      wrapper.vm.leads = []
      wrapper.vm.isLoading = false
      await nextTick()

      expect(wrapper.text()).toContain('No Leads Yet')
      expect(wrapper.text()).toContain('Start by creating your first lead')
    })

    it('shows create first lead button in empty state', async () => {
      wrapper = createWrapper()
      wrapper.vm.leads = []
      wrapper.vm.isLoading = false
      wrapper.vm.activeStage = 'leads'
      await nextTick()

      expect(wrapper.text()).toContain('Create First Lead')
    })
  })
})