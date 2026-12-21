import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import TenantOnboardingWorkflow from '../TenantOnboardingWorkflow.vue'
import { useCustomerExperienceStore } from '@/stores/customerExperience'
import { formatTimestamp } from '@/utils/date'
import type { TenantOnboardingWorkflow as WorkflowType } from '@/types/customerExperience'

const DAY_MS = 24 * 60 * 60 * 1000

describe('TenantOnboardingWorkflow', () => {
  let wrapper: VueWrapper<any>
  let store: ReturnType<typeof useCustomerExperienceStore>
  
  const mockWorkflow: WorkflowType = {
    id: 'workflow_123',
    tenantId: 'tenant_123',
    propertyId: 'property_123',
    ownerId: 'owner_123',
    workflowTemplate: {
      id: 'template_123',
      name: 'Standard Onboarding',
      description: 'Standard tenant onboarding process',
      version: '1.0',
      steps: [],
      estimatedDuration: 7,
      documentRequirements: [],
      dataRequirements: [],
      automaticReminders: [],
      isActive: true,
      isDefault: true,
      createdAt: '2025-01-01T00:00:00Z',
      updatedAt: '2025-01-01T00:00:00Z',
      createdBy: 'system'
    },
    currentStep: {
      id: 'step_1',
      stepDefinitionId: 'def_1',
      workflowId: 'workflow_123',
      title: 'Personal Information',
      description: 'Collect basic information',
      type: 'DATA_COLLECTION',
      order: 1,
      status: 'IN_PROGRESS',
      startedAt: '2025-01-01T00:00:00Z',
      requiredData: ['firstName', 'lastName'],
      requiredDocuments: ['ID_CARD'],
      submittedData: {},
      validationRules: [],
      isValid: false,
      validationErrors: [],
      createdAt: '2025-01-01T00:00:00Z',
      updatedAt: '2025-01-01T00:00:00Z'
    },
    totalSteps: 5,
    completedSteps: 1,
    status: 'IN_PROGRESS',
    startedAt: new Date(Date.now() - 2 * DAY_MS).toISOString(),
    estimatedCompletionDate: new Date(Date.now() + 5 * DAY_MS).toISOString(),
    collectedData: {
      personalInfo: {
        firstName: 'Jean',
        lastName: 'Dupont',
        email: 'jean.dupont@example.com',
        phone: '+33123456789'
      },
      emergencyContact: {
        name: 'Marie Dupont',
        relationship: 'Spouse',
        phone: '+33123456790'
      },
      employmentInfo: {},
      bankingInfo: {},
      preferences: {
        preferredLanguage: 'fr',
        communicationMethod: 'EMAIL',
        newsletterOptIn: false,
        marketingOptIn: false
      },
      additionalData: {}
    },
    requiredDocuments: [],
    submittedDocuments: [],
    messages: [],
    reminders: [],
    createdAt: '2025-01-01T00:00:00Z',
    updatedAt: '2025-01-01T00:00:00Z',
    createdBy: 'system'
  }

  const findButton = (text: string) =>
    wrapper.findAll('button').find(b => b.text().includes(text))

  beforeEach(() => {
    const pinia = createPinia()
    setActivePinia(pinia)

    store = useCustomerExperienceStore()

    // Mock store methods and seed data before mounting, since the component loads on mount
    vi.spyOn(store, 'fetchOnboardingWorkflows').mockResolvedValue(undefined)
    store.onboardingWorkflows = [mockWorkflow]

    wrapper = mount(TenantOnboardingWorkflow, {
      global: {
        plugins: [pinia],
        stubs: {
          CreateOnboardingModal: true,
          OnboardingWorkflowDetails: true
        }
      }
    })
  })

  it('renders the onboarding workflow component correctly', () => {
    expect(wrapper.find('h3').text()).toBe('Tenant Onboarding')
    expect(wrapper.text()).toContain('Manage tenant onboarding workflows')
  })

  it('displays stats cards with correct values', async () => {
    await wrapper.vm.$nextTick()
    
    // Should show active workflows count
    expect(wrapper.text()).toContain('Active Workflows')
    expect(wrapper.text()).toContain('1') // One active workflow in mock data
  })

  it('shows start new onboarding button', () => {
    const startButton = findButton('Start New Onboarding')
    expect(startButton).toBeTruthy()
  })

  it('displays filter controls', () => {
    const statusFilter = wrapper.find('#status-filter')
    const dateFromFilter = wrapper.find('#date-from')
    const dateToFilter = wrapper.find('#date-to')
    const refreshButton = findButton('Refresh')
    
    expect(statusFilter.exists()).toBe(true)
    expect(dateFromFilter.exists()).toBe(true)
    expect(dateToFilter.exists()).toBe(true)
    expect(refreshButton).toBeTruthy()
  })

  it('displays workflow cards correctly', async () => {
    await wrapper.vm.$nextTick()
    
    // Should display workflow information
    expect(wrapper.text()).toContain('Step 1 of 5')
    expect(wrapper.text()).toContain('In Progress')
  })

  it('shows progress bar with correct percentage', async () => {
    await wrapper.vm.$nextTick()
    
    const progressText = wrapper.text()
    expect(progressText).toContain('20%') // 1 of 5 steps completed = 20%
  })

  it('opens create workflow modal when button is clicked', async () => {
    const createButton = findButton('Start New Onboarding')
    await createButton!.trigger('click')
    
    await wrapper.vm.$nextTick()
    
    // Modal should be open (check via component state)
    expect(wrapper.vm.showCreateModal).toBe(true)
  })

  it('filters workflows by status', async () => {
    const statusFilter = wrapper.find('#status-filter')
    await statusFilter.setValue('COMPLETED')
    await statusFilter.trigger('change')
    
    await wrapper.vm.$nextTick()

    // The mock workflow is IN_PROGRESS, so it is filtered out
    expect(wrapper.text()).toContain('No workflows found')

    await statusFilter.setValue('IN_PROGRESS')
    expect(wrapper.text()).not.toContain('No workflows found')
    expect(wrapper.text()).toContain('Step 1 of 5')
  })

  it('calls fetchOnboardingWorkflows on mount', () => {
    expect(store.fetchOnboardingWorkflows).toHaveBeenCalled()
  })

  it('handles workflow selection', async () => {
    await wrapper.vm.$nextTick()
    
    const workflowCard = wrapper.find('.cursor-pointer')
    await workflowCard.trigger('click')
    
    await wrapper.vm.$nextTick()
    
    // Should open details modal
    expect(wrapper.vm.showDetailsModal).toBe(true)
    expect(wrapper.vm.selectedWorkflow).toBeTruthy()
  })

  it('shows correct status badge for workflow', async () => {
    await wrapper.vm.$nextTick()
    
    // Should show "In Progress" status
    const statusBadge = wrapper.find('span.bg-blue-100')
    expect(statusBadge.exists()).toBe(true)
    expect(statusBadge.text()).toContain('In Progress')
  })

  it('displays due date information correctly', async () => {
    await wrapper.vm.$nextTick()
    
    // Should show due date based on estimated completion
    expect(wrapper.text()).toContain('Due in')
  })

  it('handles empty workflow list', async () => {
    store.onboardingWorkflows = []
    
    await wrapper.vm.$nextTick()
    
    expect(wrapper.text()).toContain('No workflows found')
    expect(wrapper.text()).toContain('Get started by creating your first onboarding workflow')
  })

  it('shows loading state correctly', async () => {
    store.onboardingWorkflows = []
    store.loading = true
    
    await wrapper.vm.$nextTick()
    
    expect(wrapper.find('.animate-spin').exists()).toBe(true)
    expect(wrapper.text()).toContain('Loading workflows...')
  })

  it('displays error state correctly', async () => {
    store.error = 'Failed to load workflows'
    
    await wrapper.vm.$nextTick()
    
    expect(wrapper.text()).toContain('Error')
    expect(wrapper.text()).toContain('Failed to load workflows')
  })

  it('formats dates correctly', () => {
    const dateString = '2025-01-01T00:00:00Z'
    const formatted = wrapper.vm.formatDate(dateString)
    expect(formatted).toBe(formatTimestamp(dateString))
  })

  it('calculates progress percentage correctly', async () => {
    await wrapper.vm.$nextTick()
    
    // With 1 completed step out of 5 total steps
    const progressElement = wrapper.find('.h-2.bg-blue-600')
    expect(progressElement.exists()).toBe(true)
    // Progress bar should be 20% wide
    expect(progressElement.attributes('style')).toContain('width: 20%')
  })

  it('handles workflow creation callback', async () => {
    const newWorkflow = { ...mockWorkflow, id: 'new_workflow_456' }
    
    await wrapper.vm.onWorkflowCreated(newWorkflow)
    
    // Should trigger reload of workflows
    expect(store.fetchOnboardingWorkflows).toHaveBeenCalledTimes(2) // Once on mount, once on create
  })

  it('handles workflow update callback', async () => {
    const updatedWorkflow = { ...mockWorkflow, completedSteps: 2 }
    
    await wrapper.vm.onWorkflowUpdated(updatedWorkflow)
    
    // Should trigger reload of workflows
    expect(store.fetchOnboardingWorkflows).toHaveBeenCalledTimes(2)
  })

  it('provides correct status label for each status', () => {
    expect(wrapper.vm.getStatusLabel('NOT_STARTED')).toBe('Not Started')
    expect(wrapper.vm.getStatusLabel('IN_PROGRESS')).toBe('In Progress')
    expect(wrapper.vm.getStatusLabel('PENDING_REVIEW')).toBe('Pending Review')
    expect(wrapper.vm.getStatusLabel('PENDING_APPROVAL')).toBe('Pending Approval')
    expect(wrapper.vm.getStatusLabel('COMPLETED')).toBe('Completed')
    expect(wrapper.vm.getStatusLabel('CANCELLED')).toBe('Cancelled')
    expect(wrapper.vm.getStatusLabel('EXPIRED')).toBe('Expired')
  })

  it('applies correct CSS classes for different statuses', () => {
    expect(wrapper.vm.getStatusBadgeClass('IN_PROGRESS')).toContain('bg-blue-100 text-blue-800')
    expect(wrapper.vm.getStatusBadgeClass('COMPLETED')).toContain('bg-green-100 text-green-800')
    expect(wrapper.vm.getStatusBadgeClass('EXPIRED')).toContain('bg-red-100 text-red-800')
  })

  it('calculates due date labels correctly', () => {
    const today = new Date()
    const tomorrow = new Date(today.getTime() + 24 * 60 * 60 * 1000).toISOString()
    const overdue = new Date(today.getTime() - 24 * 60 * 60 * 1000).toISOString()
    
    expect(wrapper.vm.getDueDateLabel(tomorrow, 'IN_PROGRESS')).toBe('Due tomorrow')
    expect(wrapper.vm.getDueDateLabel(overdue, 'IN_PROGRESS')).toContain('overdue')
    expect(wrapper.vm.getDueDateLabel(tomorrow, 'COMPLETED')).toBe('Completed')
  })

  it('refreshes workflows when refresh button is clicked', async () => {
    const refreshButton = findButton('Refresh')
    
    await refreshButton!.trigger('click')
    
    expect(store.fetchOnboardingWorkflows).toHaveBeenCalledTimes(2)
  })
})