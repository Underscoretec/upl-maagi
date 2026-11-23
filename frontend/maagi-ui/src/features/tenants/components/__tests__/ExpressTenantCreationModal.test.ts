import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import ExpressTenantCreationModal from '../ExpressTenantCreationModal.vue'
import { useTenantOperationsService } from '../../composables/useTenantOperationsService'

// Mock the tenant operations service
vi.mock('../../composables/useTenantOperationsService', () => ({
  useTenantOperationsService: vi.fn(() => ({
    createTenantExpress: vi.fn(),
    getTenantTemplates: vi.fn()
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
  XMarkIcon: { name: 'XMarkIcon' },
  CheckIcon: { name: 'CheckIcon' },
  ArrowLeftIcon: { name: 'ArrowLeftIcon' },
  ArrowRightIcon: { name: 'ArrowRightIcon' },
  BuildingOfficeIcon: { name: 'BuildingOfficeIcon' },
  DocumentDuplicateIcon: { name: 'DocumentDuplicateIcon' },
  UserCircleIcon: { name: 'UserCircleIcon' },
  ClockIcon: { name: 'ClockIcon' },
  CheckCircleIcon: { name: 'CheckCircleIcon' }
}))

describe('ExpressTenantCreationModal', () => {
  let wrapper: VueWrapper
  let mockTenantService: ReturnType<typeof useTenantOperationsService>

  const mockTemplates = [
    {
      id: 'real-estate',
      name: 'Real Estate Agency',
      description: 'Complete setup for real estate agencies',
      agency_type: 'independent_agency',
      recommended: true,
      features: ['Property Management', 'Tenant Portal', 'Financial Reports'],
      limits: {
        max_users: 50,
        max_properties: 500
      }
    },
    {
      id: 'property-owner',
      name: 'Property Owner',
      description: 'Simple setup for individual property owners',
      agency_type: 'independent_agency',
      recommended: false,
      features: ['Basic Property Management', 'Tenant Communication'],
      limits: {
        max_users: 10,
        max_properties: 50
      }
    }
  ]

  beforeEach(() => {
    const pinia = createPinia()
    setActivePinia(pinia)

    mockTenantService = {
      createTenantExpress: vi.fn(),
      getTenantTemplates: vi.fn().mockResolvedValue(mockTemplates)
    } as any

    vi.mocked(useTenantOperationsService).mockReturnValue(mockTenantService)

    wrapper = mount(ExpressTenantCreationModal, {
      global: {
        plugins: [pinia],
        stubs: {
          teleport: true
        }
      }
    })
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('should render modal correctly', () => {
    expect(wrapper.find('[data-testid="express-creation-modal"]').exists()).toBe(true)
    expect(wrapper.find('h3').text()).toBe('tenant.expressCreation.title')
  })

  it('should close modal when close button is clicked', async () => {
    const closeButton = wrapper.find('[data-testid="close-button"]')
    await closeButton.trigger('click')

    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('should close modal when background overlay is clicked', async () => {
    const overlay = wrapper.find('[data-testid="modal-overlay"]')
    await overlay.trigger('click')

    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('should start with basic information step', () => {
    expect(wrapper.find('[data-testid="step-basic"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="step-template"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="step-review"]').exists()).toBe(false)
  })

  it('should validate basic information form', async () => {
    const form = wrapper.find('[data-testid="basic-form"]')
    const nextButton = wrapper.find('[data-testid="next-button"]')

    // Try to proceed without filling required fields
    await nextButton.trigger('click')

    // Should show validation errors
    expect(wrapper.find('[data-testid="organization-error"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="email-error"]').exists()).toBe(true)
  })

  it('should proceed to template step with valid data', async () => {
    const organizationInput = wrapper.find('[data-testid="organization-input"]')
    const emailInput = wrapper.find('[data-testid="email-input"]')
    const planSelect = wrapper.find('[data-testid="plan-select"]')
    const nextButton = wrapper.find('[data-testid="next-button"]')

    await organizationInput.setValue('Test Organization')
    await emailInput.setValue('admin@test.com')
    await planSelect.setValue('pro')
    await nextButton.trigger('click')

    await wrapper.vm.$nextTick()

    expect(wrapper.find('[data-testid="step-template"]').exists()).toBe(true)
  })

  it('should load templates on template step', async () => {
    // Navigate to template step
    await wrapper.setData({ currentStep: 2 })
    await wrapper.vm.$nextTick()

    expect(mockTenantService.getTenantTemplates).toHaveBeenCalled()
  })

  it('should display templates correctly', async () => {
    await wrapper.setData({
      currentStep: 2,
      templates: mockTemplates
    })
    await wrapper.vm.$nextTick()

    const templateCards = wrapper.findAll('[data-testid^="template-card"]')
    expect(templateCards.length).toBe(2)

    expect(wrapper.text()).toContain('Real Estate Agency')
    expect(wrapper.text()).toContain('Property Owner')
  })

  it('should select template', async () => {
    await wrapper.setData({
      currentStep: 2,
      templates: mockTemplates
    })
    await wrapper.vm.$nextTick()

    const firstTemplate = wrapper.find('[data-testid="template-card-0"]')
    await firstTemplate.trigger('click')

    expect(wrapper.vm.selectedTemplate).toBe('real-estate')
  })

  it('should proceed to review step', async () => {
    await wrapper.setData({
      currentStep: 2,
      selectedTemplate: 'real-estate',
      templates: mockTemplates
    })

    const nextButton = wrapper.find('[data-testid="next-button"]')
    await nextButton.trigger('click')
    await wrapper.vm.$nextTick()

    expect(wrapper.find('[data-testid="step-review"]').exists()).toBe(true)
  })

  it('should display form data in review step', async () => {
    await wrapper.setData({
      currentStep: 3,
      formData: {
        organizationName: 'Test Organization',
        adminEmail: 'admin@test.com',
        planType: 'pro'
      },
      selectedTemplate: 'real-estate',
      templates: mockTemplates
    })
    await wrapper.vm.$nextTick()

    expect(wrapper.text()).toContain('Test Organization')
    expect(wrapper.text()).toContain('admin@test.com')
    expect(wrapper.text()).toContain('Professional')
  })

  it('should create tenant on final submission', async () => {
    const mockResponse = {
      tenant_id: 'new-tenant-id',
      organization_name: 'Test Organization',
      domain: 'test-org',
      status: 'active',
      admin_email: 'admin@test.com',
      subscription: {
        max_users: 50,
        plan_name: 'Professional'
      },
      created_at: '2025-01-01T00:00:00Z'
    }

    mockTenantService.createTenantExpress.mockResolvedValue(mockResponse)

    await wrapper.setData({
      currentStep: 3,
      formData: {
        organizationName: 'Test Organization',
        adminEmail: 'admin@test.com',
        planType: 'pro',
        agencyType: 'independent_agency',
        domain: 'test-org',
        preferredLanguage: 'en'
      },
      selectedTemplate: 'real-estate'
    })

    const createButton = wrapper.find('[data-testid="create-button"]')
    await createButton.trigger('click')

    expect(mockTenantService.createTenantExpress).toHaveBeenCalledWith({
      organizationName: 'Test Organization',
      adminEmail: 'admin@test.com',
      planType: 'pro',
      agencyType: 'independent_agency',
      domain: 'test-org',
      preferredLanguage: 'en',
      template: 'real-estate'
    })
  })

  it('should show success state after creation', async () => {
    const mockResponse = {
      tenant_id: 'new-tenant-id',
      organization_name: 'Test Organization'
    }

    mockTenantService.createTenantExpress.mockResolvedValue(mockResponse)

    await wrapper.setData({
      currentStep: 3,
      formData: {
        organizationName: 'Test Organization',
        adminEmail: 'admin@test.com',
        planType: 'pro'
      },
      selectedTemplate: 'real-estate'
    })

    const createButton = wrapper.find('[data-testid="create-button"]')
    await createButton.trigger('click')
    await wrapper.vm.$nextTick()

    expect(wrapper.find('[data-testid="success-state"]').exists()).toBe(true)
    expect(wrapper.emitted('tenant-created')).toBeTruthy()
  })

  it('should handle creation error', async () => {
    const mockError = new Error('Creation failed')
    mockTenantService.createTenantExpress.mockRejectedValue(mockError)

    await wrapper.setData({
      currentStep: 3,
      formData: {
        organizationName: 'Test Organization',
        adminEmail: 'admin@test.com',
        planType: 'pro'
      },
      selectedTemplate: 'real-estate'
    })

    const createButton = wrapper.find('[data-testid="create-button"]')
    await createButton.trigger('click')
    await wrapper.vm.$nextTick()

    expect(wrapper.find('[data-testid="error-state"]').exists()).toBe(true)
  })

  it('should show loading state during creation', async () => {
    // Mock a promise that never resolves to keep loading state
    mockTenantService.createTenantExpress.mockImplementation(() => new Promise(() => {}))

    await wrapper.setData({
      currentStep: 3,
      formData: {
        organizationName: 'Test Organization',
        adminEmail: 'admin@test.com',
        planType: 'pro'
      },
      selectedTemplate: 'real-estate'
    })

    const createButton = wrapper.find('[data-testid="create-button"]')
    await createButton.trigger('click')
    await wrapper.vm.$nextTick()

    expect(wrapper.find('[data-testid="loading-state"]').exists()).toBe(true)
    expect(createButton.attributes('disabled')).toBeDefined()
  })

  it('should allow going back to previous steps', async () => {
    await wrapper.setData({ currentStep: 2 })

    const backButton = wrapper.find('[data-testid="back-button"]')
    await backButton.trigger('click')

    expect(wrapper.vm.currentStep).toBe(1)
  })

  it('should validate email format', async () => {
    const emailInput = wrapper.find('[data-testid="email-input"]')
    await emailInput.setValue('invalid-email')

    await wrapper.vm.$nextTick()

    expect(wrapper.find('[data-testid="email-error"]').text()).toContain('tenant.expressCreation.form.adminEmail.invalid')
  })

  it('should auto-generate domain from organization name', async () => {
    const organizationInput = wrapper.find('[data-testid="organization-input"]')
    await organizationInput.setValue('Test Organization Inc.')

    await wrapper.vm.$nextTick()

    expect(wrapper.vm.formData.domain).toBe('test-organization-inc')
  })

  it('should show progress indicator', () => {
    const progressIndicator = wrapper.find('[data-testid="progress-indicator"]')
    expect(progressIndicator.exists()).toBe(true)

    const progressSteps = wrapper.findAll('[data-testid^="progress-step"]')
    expect(progressSteps.length).toBe(3)
  })

  it('should skip template step if no templates available', async () => {
    mockTenantService.getTenantTemplates.mockResolvedValue([])

    await wrapper.setData({
      currentStep: 1,
      formData: {
        organizationName: 'Test Organization',
        adminEmail: 'admin@test.com',
        planType: 'pro'
      }
    })

    const nextButton = wrapper.find('[data-testid="next-button"]')
    await nextButton.trigger('click')
    await wrapper.vm.$nextTick()

    // Should skip directly to review step
    expect(wrapper.vm.currentStep).toBe(3)
  })
})