/**
 * Component tests for ProspectDetailView
 *
 * Covers the config-driven action button logic introduced by the useWorkflow
 * composable integration.  The mock strategy mirrors the patterns used
 * throughout the project:
 *
 *  - Composables are replaced with vi.mock factory functions.
 *  - Child modal components are fully stubbed so they do not trigger
 *    their own side-effects or network calls.
 *  - vue-router and vue-i18n are mocked at the module level, which is the
 *    pattern used in RenterMaintenanceRequestView.test.ts and
 *    TenantOperationsCenterView.test.ts.
 *
 * The setup.ts global configuration (i18n, router, pinia, axios) is active
 * for every test in the suite, so only the prospect- and workflow-specific
 * mocks need to be declared here.
 */

import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref, computed } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import ProspectDetailView from '../ProspectDetailView.vue'
import { useProspects } from '@/composables/useProspects'
import { useWorkflow } from '@/composables/useWorkflow'

// ---------------------------------------------------------------------------
// Module-level mocks
// ---------------------------------------------------------------------------

const mockFetchProspect = vi.fn()
const mockApproveProspect = vi.fn()
const mockStartVetting = vi.fn()
const mockConvertToRenter = vi.fn()

vi.mock('@/composables/useProspects', () => ({
  useProspects: vi.fn(() => ({
    currentProspect: ref(null),
    loading: ref(false),
    error: ref<string | null>(null),
    fetchProspect: mockFetchProspect,
    approveProspect: mockApproveProspect,
    startVetting: mockStartVetting,
    convertToRenter: mockConvertToRenter
  }))
}))

const mockLoadTransitions = vi.fn()
const mockExecuteTransition = vi.fn()
// canPerformAction is a plain function (not reactive), so we capture it in a
// mutable wrapper so individual tests can override it.
let mockCanPerformAction = vi.fn((_action: string) => false)
const mockAvailableActions = ref<string[]>([])
const mockIsTerminal = computed(() => mockAvailableActions.value.length === 0)

vi.mock('@/composables/useWorkflow', () => ({
  useWorkflow: vi.fn(() => ({
    transitions: ref(null),
    loading: ref(false),
    error: ref<string | null>(null),
    loadTransitions: mockLoadTransitions,
    canPerformAction: (...args: Parameters<typeof mockCanPerformAction>) => mockCanPerformAction(...args),
    availableActions: mockAvailableActions,
    isTerminal: mockIsTerminal,
    executeTransition: mockExecuteTransition
  }))
}))

// Route params need the prospect id
const mockRouterPush = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: vi.fn(() => ({
    params: { id: 'prospect-test-001' }
  })),
  useRouter: vi.fn(() => ({
    push: mockRouterPush
  }))
}))

vi.mock('vue-i18n', () => ({
  useI18n: vi.fn(() => ({
    t: vi.fn((key: string, fallback?: string) => fallback ?? key)
  }))
}))

// Currency utils — return a predictable string so template assertions are easy
vi.mock('@/utils/currency', () => ({
  formatMoney: vi.fn((amount: number) => `${amount} XOF`),
  getDefaultCurrency: vi.fn(() => 'XOF')
}))

// Stub every modal so they do not mount and trigger their own effects
vi.mock('../../components/ApplicationSubmissionModal.vue', () => ({
  default: { name: 'ApplicationSubmissionModal', template: '<div />' }
}))
vi.mock('../../components/VettingStatusModal.vue', () => ({
  default: { name: 'VettingStatusModal', template: '<div />' }
}))
vi.mock('../../components/RejectProspectModal.vue', () => ({
  default: { name: 'RejectProspectModal', template: '<div />' }
}))
vi.mock('../../components/StartVettingModal.vue', () => ({
  default: { name: 'StartVettingModal', template: '<div />' }
}))
vi.mock('../../components/ConvertToRenterModal.vue', () => ({
  default: { name: 'ConvertToRenterModal', template: '<div />' }
}))

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

/** A minimal Prospect fixture with fields referenced by the template */
const makeProspect = (overrides: Record<string, unknown> = {}) => ({
  id: 'prospect-test-001',
  first_name: 'Alice',
  last_name: 'Martin',
  email: 'alice.martin@example.com',
  phone_number: '+33 6 12 34 56 78',
  status: 'applicant',
  source: 'website',
  desired_move_date: '2026-05-01',
  budget_range: {
    min: { amount: 50000, currency: 'XOF' },
    max: { amount: 80000, currency: 'XOF' }
  },
  application_data: null,
  status_history: [
    {
      from_status: null,
      to_status: 'prospect',
      transition_at: '2026-01-15T10:00:00Z',
      reason: null
    }
  ],
  ...overrides
})

const mountView = (pinia = createPinia()) =>
  mount(ProspectDetailView, {
    global: {
      plugins: [pinia],
      stubs: {
        ApplicationSubmissionModal: true,
        VettingStatusModal: true,
        RejectProspectModal: true,
        StartVettingModal: true,
        ConvertToRenterModal: true
      }
    }
  })

// ---------------------------------------------------------------------------
// Test suite
// ---------------------------------------------------------------------------

describe('ProspectDetailView', () => {
  let pinia: ReturnType<typeof createPinia>

  beforeEach(() => {
    pinia = createPinia()
    setActivePinia(pinia)

    // Reset to safe defaults before each test
    vi.clearAllMocks()
    mockAvailableActions.value = []
    mockCanPerformAction = vi.fn((_action: string) => false)
    mockLoadTransitions.mockResolvedValue(undefined)
    mockExecuteTransition.mockResolvedValue(undefined)
    mockFetchProspect.mockResolvedValue(undefined)

    // Ensure mocked composables return fresh defaults
    vi.mocked(useProspects).mockReturnValue({
      currentProspect: ref(null),
      loading: ref(false),
      error: ref(null),
      fetchProspect: mockFetchProspect,
      approveProspect: mockApproveProspect,
      startVetting: mockStartVetting,
      convertToRenter: mockConvertToRenter
    } as any)

    vi.mocked(useWorkflow).mockReturnValue({
      transitions: ref(null),
      loading: ref(false),
      error: ref(null),
      loadTransitions: mockLoadTransitions,
      canPerformAction: (...args: [string]) => mockCanPerformAction(...args),
      availableActions: mockAvailableActions,
      isTerminal: mockIsTerminal,
      executeTransition: mockExecuteTransition
    } as any)
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  // -------------------------------------------------------------------------
  // Loading state
  // -------------------------------------------------------------------------

  describe('Loading state', () => {
    it('renders the loading message when loading is true', () => {
      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(null),
        loading: ref(true),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      expect(wrapper.find('.loading').exists()).toBe(true)
      expect(wrapper.find('.prospect-details').exists()).toBe(false)
      expect(wrapper.find('.error').exists()).toBe(false)
    })

    it('does not render prospect details while loading', () => {
      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect()),
        loading: ref(true),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      // v-if="loading" is evaluated first — details panel must be hidden
      expect(wrapper.find('.loading').exists()).toBe(true)
      expect(wrapper.find('.prospect-details').exists()).toBe(false)
    })
  })

  // -------------------------------------------------------------------------
  // Error state
  // -------------------------------------------------------------------------

  describe('Error state', () => {
    it('renders the error message when error is set and loading is false', () => {
      const errorMessage = 'Failed to fetch prospect'

      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(null),
        loading: ref(false),
        error: ref(errorMessage),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      expect(wrapper.find('.error').exists()).toBe(true)
      expect(wrapper.find('.error').text()).toBe(errorMessage)
      expect(wrapper.find('.loading').exists()).toBe(false)
      expect(wrapper.find('.prospect-details').exists()).toBe(false)
    })
  })

  // -------------------------------------------------------------------------
  // Loaded prospect details
  // -------------------------------------------------------------------------

  describe('Prospect details', () => {
    it('renders prospect full name in the heading', () => {
      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect()),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      expect(wrapper.find('h1').text()).toContain('Alice')
      expect(wrapper.find('h1').text()).toContain('Martin')
    })

    it('renders the prospect email', () => {
      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect()),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      expect(wrapper.text()).toContain('alice.martin@example.com')
    })

    it('renders the status history timeline', () => {
      const prospect = makeProspect({
        status_history: [
          { from_status: null, to_status: 'prospect', transition_at: '2026-01-15T10:00:00Z', reason: null },
          { from_status: 'prospect', to_status: 'applicant', transition_at: '2026-02-01T09:00:00Z', reason: 'Applied online' }
        ]
      })

      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(prospect),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      const timelineItems = wrapper.findAll('.timeline-item')
      expect(timelineItems).toHaveLength(2)
      expect(wrapper.text()).toContain('Applied online')
    })

    it('renders application data section when application_data is present', () => {
      const prospect = makeProspect({
        application_data: {
          employment_info: {
            employer_name: 'Acme Corp',
            job_title: 'Software Engineer',
            annual_income: 720000
          }
        }
      })

      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(prospect),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      expect(wrapper.text()).toContain('Acme Corp')
      expect(wrapper.text()).toContain('Software Engineer')
    })

    it('does not render application data section when application_data is null', () => {
      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect({ application_data: null })),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      // The application info heading must not be present
      const headings = wrapper.findAll('h2')
      const headingTexts = headings.map(h => h.text())
      expect(headingTexts.some(t => t.toLowerCase().includes('application'))).toBe(false)
    })
  })

  // -------------------------------------------------------------------------
  // Workflow action buttons — visibility
  // -------------------------------------------------------------------------

  describe('Action button visibility', () => {
    const mountWithActions = (allowedActions: string[]) => {
      mockCanPerformAction = vi.fn((action: string) => allowedActions.includes(action))
      mockAvailableActions.value = allowedActions

      vi.mocked(useWorkflow).mockReturnValueOnce({
        transitions: ref(null),
        loading: ref(false),
        error: ref(null),
        loadTransitions: mockLoadTransitions,
        canPerformAction: (action: string) => mockCanPerformAction(action),
        availableActions: mockAvailableActions,
        isTerminal: mockIsTerminal,
        executeTransition: mockExecuteTransition
      } as any)

      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect()),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      return mountView(pinia)
    }

    it('shows the submit application button when canPerformAction("submit_application") returns true', () => {
      const wrapper = mountWithActions(['submit_application'])

      const buttons = wrapper.findAll('button')
      const submitBtn = buttons.find(b => b.text().includes('prospects.submitApplication'))
      expect(submitBtn).toBeDefined()
      expect(submitBtn!.exists()).toBe(true)
    })

    it('shows the approve button when canPerformAction("approve") returns true', () => {
      const wrapper = mountWithActions(['approve'])

      const buttons = wrapper.findAll('button')
      const approveBtn = buttons.find(b => b.text().includes('prospects.approve'))
      expect(approveBtn).toBeDefined()
      expect(approveBtn!.exists()).toBe(true)
    })

    it('shows the start vetting button when canPerformAction("start_vetting") returns true', () => {
      const wrapper = mountWithActions(['start_vetting'])

      const buttons = wrapper.findAll('button')
      const vettingBtn = buttons.find(b => b.text().includes('Start Vetting'))
      expect(vettingBtn).toBeDefined()
      expect(vettingBtn!.exists()).toBe(true)
    })

    it('shows the convert to renter button when canPerformAction("convert_to_renter") returns true', () => {
      const wrapper = mountWithActions(['convert_to_renter'])

      const buttons = wrapper.findAll('button')
      const convertBtn = buttons.find(b => b.text().includes('Convert to Renter'))
      expect(convertBtn).toBeDefined()
      expect(convertBtn!.exists()).toBe(true)
    })

    it('shows the reject button when canPerformAction("rejected") returns true', () => {
      const wrapper = mountWithActions(['rejected'])

      const buttons = wrapper.findAll('button')
      const rejectBtn = buttons.find(b => b.text().includes('prospects.reject'))
      expect(rejectBtn).toBeDefined()
      expect(rejectBtn!.exists()).toBe(true)
    })

    it('hides the submit application button when the action is not in transitions', () => {
      const wrapper = mountWithActions([])

      const buttons = wrapper.findAll('button')
      const submitBtn = buttons.find(b => b.text().includes('prospects.submitApplication'))
      expect(submitBtn).toBeUndefined()
    })

    it('hides the approve button when the action is not in transitions', () => {
      const wrapper = mountWithActions([])

      const buttons = wrapper.findAll('button')
      const approveBtn = buttons.find(b => b.text().includes('prospects.approve'))
      expect(approveBtn).toBeUndefined()
    })

    it('hides all workflow action buttons when transitions list is empty and status has no view-vetting eligibility', () => {
      // Use a status not in ['applicant', 'in_vetting', 'approved'] so that
      // canViewVetting (a status-only check) also evaluates to false.
      mockCanPerformAction = vi.fn(() => false)
      mockAvailableActions.value = []

      vi.mocked(useWorkflow).mockReturnValueOnce({
        transitions: ref(null),
        loading: ref(false),
        error: ref(null),
        loadTransitions: mockLoadTransitions,
        canPerformAction: mockCanPerformAction,
        availableActions: mockAvailableActions,
        isTerminal: mockIsTerminal,
        executeTransition: mockExecuteTransition
      } as any)

      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect({ status: 'rejected' })),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      // Only the back button (px-4 class) should be present.
      // 'common.back' is the translation key returned by the mock t() function.
      const allButtons = wrapper.findAll('button')
      const nonBackButtons = allButtons.filter(b => !b.text().includes('common.back'))
      expect(nonBackButtons).toHaveLength(0)
    })

    it('shows the view vetting button when prospect status is "in_vetting" regardless of workflow', () => {
      // canPerformAction returns false for everything — view vetting relies on status
      mockCanPerformAction = vi.fn(() => false)
      mockAvailableActions.value = []

      vi.mocked(useWorkflow).mockReturnValueOnce({
        transitions: ref(null),
        loading: ref(false),
        error: ref(null),
        loadTransitions: mockLoadTransitions,
        canPerformAction: mockCanPerformAction,
        availableActions: mockAvailableActions,
        isTerminal: mockIsTerminal,
        executeTransition: mockExecuteTransition
      } as any)

      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect({ status: 'in_vetting' })),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      const buttons = wrapper.findAll('button')
      const viewVettingBtn = buttons.find(b => b.text().includes('prospects.viewVettingStatus'))
      expect(viewVettingBtn).toBeDefined()
      expect(viewVettingBtn!.exists()).toBe(true)
    })

    it('hides the view vetting button when prospect status is "rejected"', () => {
      mockCanPerformAction = vi.fn(() => false)
      mockAvailableActions.value = []

      vi.mocked(useWorkflow).mockReturnValueOnce({
        transitions: ref(null),
        loading: ref(false),
        error: ref(null),
        loadTransitions: mockLoadTransitions,
        canPerformAction: mockCanPerformAction,
        availableActions: mockAvailableActions,
        isTerminal: mockIsTerminal,
        executeTransition: mockExecuteTransition
      } as any)

      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect({ status: 'rejected' })),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      const buttons = wrapper.findAll('button')
      const viewVettingBtn = buttons.find(b => b.text().includes('prospects.viewVettingStatus'))
      expect(viewVettingBtn).toBeUndefined()
    })
  })

  // -------------------------------------------------------------------------
  // newStageActions — dynamic pipeline buttons
  // -------------------------------------------------------------------------

  describe('newStageActions — dynamic pipeline buttons', () => {
    it('renders a button for each action that is not a known modal action', () => {
      // The known modal actions are:
      //   submit_application, start_vetting, approve, convert_to_renter, rejected
      // Any action outside that list should produce a dynamic "advance" button.
      mockAvailableActions.value = ['advance_to_shortlisted', 'advance_to_interview']
      mockCanPerformAction = vi.fn((action: string) =>
        mockAvailableActions.value.includes(action)
      )

      vi.mocked(useWorkflow).mockReturnValueOnce({
        transitions: ref(null),
        loading: ref(false),
        error: ref(null),
        loadTransitions: mockLoadTransitions,
        canPerformAction: (action: string) => mockCanPerformAction(action),
        availableActions: mockAvailableActions,
        isTerminal: mockIsTerminal,
        executeTransition: mockExecuteTransition
      } as any)

      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect()),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      // Each new-stage button uses the btn-primary class
      const allButtons = wrapper.findAll('button.btn-primary')
      // Filter to only those rendered via the v-for loop in the template —
      // text includes the translated advance_to_* key pattern
      const advanceButtons = allButtons.filter(b =>
        b.text().includes('prospects.action.advance_to_')
      )
      expect(advanceButtons).toHaveLength(2)
    })

    it('does not render any dynamic buttons when availableActions only contains known modal actions', () => {
      mockAvailableActions.value = ['approve', 'rejected']
      mockCanPerformAction = vi.fn((action: string) =>
        mockAvailableActions.value.includes(action)
      )

      vi.mocked(useWorkflow).mockReturnValueOnce({
        transitions: ref(null),
        loading: ref(false),
        error: ref(null),
        loadTransitions: mockLoadTransitions,
        canPerformAction: (action: string) => mockCanPerformAction(action),
        availableActions: mockAvailableActions,
        isTerminal: mockIsTerminal,
        executeTransition: mockExecuteTransition
      } as any)

      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect()),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      const advanceButtons = wrapper
        .findAll('button')
        .filter(b => b.text().includes('prospects.action.advance_to_'))
      expect(advanceButtons).toHaveLength(0)
    })

    it('renders no dynamic buttons when availableActions is empty', () => {
      mockAvailableActions.value = []

      vi.mocked(useWorkflow).mockReturnValueOnce({
        transitions: ref(null),
        loading: ref(false),
        error: ref(null),
        loadTransitions: mockLoadTransitions,
        canPerformAction: vi.fn(() => false),
        availableActions: mockAvailableActions,
        isTerminal: mockIsTerminal,
        executeTransition: mockExecuteTransition
      } as any)

      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect()),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      const advanceButtons = wrapper
        .findAll('button')
        .filter(b => b.text().includes('prospects.action.advance_to_'))
      expect(advanceButtons).toHaveLength(0)
    })
  })

  // -------------------------------------------------------------------------
  // onMounted calls
  // -------------------------------------------------------------------------

  describe('onMounted lifecycle', () => {
    it('calls fetchProspect with the route param id on mount', async () => {
      const wrapper = mountView(pinia)
      await wrapper.vm.$nextTick()

      expect(mockFetchProspect).toHaveBeenCalledWith('prospect-test-001')
    })

    it('calls loadTransitions with the route param id on mount', async () => {
      const wrapper = mountView(pinia)
      await wrapper.vm.$nextTick()

      expect(mockLoadTransitions).toHaveBeenCalledWith('prospect-test-001')
    })

    it('calls both fetchProspect and loadTransitions exactly once on initial mount', async () => {
      const wrapper = mountView(pinia)
      await wrapper.vm.$nextTick()

      expect(mockFetchProspect).toHaveBeenCalledTimes(1)
      expect(mockLoadTransitions).toHaveBeenCalledTimes(1)
    })
  })

  // -------------------------------------------------------------------------
  // Dynamic button click — executeTransition
  // -------------------------------------------------------------------------

  describe('Dynamic action button click', () => {
    it('calls executeTransition with the correct action when a dynamic button is clicked', async () => {
      mockAvailableActions.value = ['advance_to_shortlisted']
      mockCanPerformAction = vi.fn(() => false)

      vi.mocked(useWorkflow).mockReturnValueOnce({
        transitions: ref(null),
        loading: ref(false),
        error: ref(null),
        loadTransitions: mockLoadTransitions,
        canPerformAction: mockCanPerformAction,
        availableActions: mockAvailableActions,
        isTerminal: mockIsTerminal,
        executeTransition: mockExecuteTransition
      } as any)

      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect()),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)
      await wrapper.vm.$nextTick()

      const advanceButton = wrapper
        .findAll('button')
        .find(b => b.text().includes('prospects.action.advance_to_shortlisted'))

      expect(advanceButton).toBeDefined()
      await advanceButton!.trigger('click')
      await wrapper.vm.$nextTick()

      expect(mockExecuteTransition).toHaveBeenCalledWith(
        'prospect-test-001',
        'advance_to_shortlisted'
      )
    })

    it('calls fetchProspect again after a successful dynamic action', async () => {
      mockAvailableActions.value = ['advance_to_shortlisted']
      mockExecuteTransition.mockResolvedValueOnce(makeProspect({ status: 'shortlisted' }))

      vi.mocked(useWorkflow).mockReturnValueOnce({
        transitions: ref(null),
        loading: ref(false),
        error: ref(null),
        loadTransitions: mockLoadTransitions,
        canPerformAction: vi.fn(() => false),
        availableActions: mockAvailableActions,
        isTerminal: mockIsTerminal,
        executeTransition: mockExecuteTransition
      } as any)

      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect()),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)
      await wrapper.vm.$nextTick()

      const advanceButton = wrapper
        .findAll('button')
        .find(b => b.text().includes('prospects.action.advance_to_shortlisted'))

      await advanceButton!.trigger('click')
      // Wait for the async handleAdvance handler to resolve
      await wrapper.vm.$nextTick()
      await new Promise(resolve => setTimeout(resolve, 0))

      // fetchProspect is called once on mount and once after the transition
      expect(mockFetchProspect).toHaveBeenCalledTimes(2)
    })

    it('does not throw when executeTransition rejects — error is surfaced via useWorkflow error ref', async () => {
      mockAvailableActions.value = ['advance_to_shortlisted']
      mockExecuteTransition.mockRejectedValueOnce(new Error('Transition blocked'))

      vi.mocked(useWorkflow).mockReturnValueOnce({
        transitions: ref(null),
        loading: ref(false),
        error: ref(null),
        loadTransitions: mockLoadTransitions,
        canPerformAction: vi.fn(() => false),
        availableActions: mockAvailableActions,
        isTerminal: mockIsTerminal,
        executeTransition: mockExecuteTransition
      } as any)

      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect()),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)
      await wrapper.vm.$nextTick()

      const advanceButton = wrapper
        .findAll('button')
        .find(b => b.text().includes('prospects.action.advance_to_shortlisted'))

      // The view swallows the error — this must not throw at the test level
      await expect(advanceButton!.trigger('click')).resolves.not.toThrow()
    })
  })

  // -------------------------------------------------------------------------
  // Back navigation
  // -------------------------------------------------------------------------

  describe('Back navigation', () => {
    it('calls router.push to the prospects list when back button is clicked', async () => {
      vi.mocked(useProspects).mockReturnValueOnce({
        currentProspect: ref(makeProspect()),
        loading: ref(false),
        error: ref(null),
        fetchProspect: mockFetchProspect,
        approveProspect: mockApproveProspect,
        startVetting: mockStartVetting,
        convertToRenter: mockConvertToRenter
      } as any)

      const wrapper = mountView(pinia)

      const backButton = wrapper.find('button.px-4')
      await backButton.trigger('click')

      expect(mockRouterPush).toHaveBeenCalledWith({ name: 'prospects' })
    })
  })
})
