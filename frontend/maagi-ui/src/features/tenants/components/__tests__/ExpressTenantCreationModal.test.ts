import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount, flushPromises, VueWrapper } from '@vue/test-utils'
import ExpressTenantCreationModal from '../ExpressTenantCreationModal.vue'

const { mockTenantApi, mockConfigApi } = vi.hoisted(() => ({
  mockTenantApi: {
    createTenantExpress: vi.fn(),
    getTenantTemplates: vi.fn()
  },
  mockConfigApi: {
    listCountries: vi.fn()
  }
}))

vi.mock('../../services/tenantApiService', () => ({
  useTenantApiService: vi.fn(() => mockTenantApi)
}))

vi.mock('@/services/configApi', () => ({
  configApi: mockConfigApi
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: vi.fn(() => ({
      t: (key: string) => key,
      locale: { value: 'en' }
    }))
  }
})

const mockTemplates = [
  {
    id: 'real-estate',
    name: 'Real Estate Agency',
    description: 'Complete setup for real estate agencies',
    recommended: true,
    features: ['Property Management', 'Tenant Portal', 'Financial Reports', 'Extra']
  },
  {
    id: 'property-owner',
    name: 'Property Owner',
    description: 'Simple setup for individual property owners',
    recommended: false,
    features: ['Basic Property Management']
  }
]

describe('ExpressTenantCreationModal', () => {
  let wrapper: VueWrapper<any>

  const submit = async () => {
    await wrapper.find('form').trigger('submit')
    await flushPromises()
  }

  const fillBasicStep = async (name = 'Test Organization', email = 'admin@test.com') => {
    await wrapper.find('#organization-name').setValue(name)
    await wrapper.find('#admin-email').setValue(email)
    await wrapper.find('#plan-type').setValue('pro')
  }

  const goToReview = async () => {
    await fillBasicStep()
    await submit()
    await submit()
  }

  beforeEach(async () => {
    vi.clearAllMocks()
    vi.spyOn(console, 'error').mockImplementation(() => {})
    mockTenantApi.getTenantTemplates.mockResolvedValue(mockTemplates)
    mockTenantApi.createTenantExpress.mockResolvedValue({ tenant_id: 'new-tenant-id' })
    mockConfigApi.listCountries.mockResolvedValue([
      { isActive: true, countries: ['CI', 'FR'] },
      { isActive: false, countries: ['US'] }
    ])

    wrapper = mount(ExpressTenantCreationModal, {
      global: {
        mocks: { $t: (key: string) => key }
      }
    })
    await flushPromises()
  })

  it('renders the modal dialog with its title', () => {
    expect(wrapper.find('[role="dialog"]').exists()).toBe(true)
    expect(wrapper.find('h3').text()).toBe('tenant.expressCreation.title')
  })

  it('emits close when the header close button is clicked', async () => {
    await wrapper.find('.items-start button').trigger('click')

    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('emits close when the background overlay is clicked', async () => {
    await wrapper.find('[aria-hidden="true"].fixed').trigger('click')

    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('emits close when cancel is clicked', async () => {
    const cancel = wrapper
      .findAll('button')
      .find((b) => b.text() === 'common.general.cancel')
    await cancel!.trigger('click')

    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('starts on the basic information step', () => {
    expect(wrapper.find('#organization-name').exists()).toBe(true)
    expect(wrapper.find('#admin-email').exists()).toBe(true)
    expect(wrapper.find('input[name="template"]').exists()).toBe(false)
    expect(wrapper.vm.currentStep).toBe(0)
  })

  it('disables next until required fields are filled', async () => {
    const next = wrapper.find('button[type="submit"]')
    expect(next.attributes('disabled')).toBeDefined()

    await fillBasicStep()

    expect(wrapper.find('button[type="submit"]').attributes('disabled')).toBeUndefined()
  })

  it('shows validation errors and stays on step one when required fields are missing', async () => {
    await submit()

    expect(wrapper.text()).toContain('tenant.expressCreation.form.organizationName.required')
    expect(wrapper.text()).toContain('tenant.expressCreation.form.adminEmail.required')
    expect(wrapper.vm.currentStep).toBe(0)
  })

  it('validates the email format', async () => {
    await wrapper.find('#organization-name').setValue('Test Organization')
    await wrapper.find('#admin-email').setValue('invalid-email')
    await submit()

    expect(wrapper.text()).toContain('tenant.expressCreation.form.adminEmail.invalid')
    expect(wrapper.vm.currentStep).toBe(0)
  })

  it('proceeds to the template step with valid data', async () => {
    await fillBasicStep()
    await submit()

    expect(wrapper.vm.currentStep).toBe(1)
    expect(wrapper.find('#organization-name').exists()).toBe(false)
    expect(wrapper.find('input[name="template"]').exists()).toBe(true)
  })

  it('loads templates on mount', () => {
    expect(mockTenantApi.getTenantTemplates).toHaveBeenCalledTimes(1)
  })

  it('displays the templates with feature overflow', async () => {
    await fillBasicStep()
    await submit()

    const radios = wrapper.findAll('input[name="template"]')
    expect(radios).toHaveLength(2)
    expect(wrapper.text()).toContain('Real Estate Agency')
    expect(wrapper.text()).toContain('Property Owner')
    expect(wrapper.text()).toContain('+1 more')
  })

  it('selects a template', async () => {
    await fillBasicStep()
    await submit()

    await wrapper.find('#template-property-owner').setValue(true)

    expect(wrapper.vm.formData.template).toBe('property-owner')
  })

  it('defaults the country to CI when a CI profile is available', async () => {
    await fillBasicStep()
    await submit()

    expect(wrapper.vm.formData.country).toBe('CI')
    const options = wrapper.findAll('#country option').map((o) => o.attributes('value'))
    expect(options).toEqual(['', 'CI', 'FR'])
  })

  it('proceeds to the review step and shows the entered data', async () => {
    await goToReview()

    expect(wrapper.vm.currentStep).toBe(2)
    expect(wrapper.text()).toContain('Test Organization')
    expect(wrapper.text()).toContain('admin@test.com')
    expect(wrapper.text()).toContain('tenant.expressCreation.form.planType.options.pro')
    expect(wrapper.text()).toContain('Real Estate Agency')
    expect(wrapper.text()).toContain('test-organization.maagi.com')
  })

  it('creates the tenant on final submission and emits created', async () => {
    await goToReview()
    await submit()

    expect(mockTenantApi.createTenantExpress).toHaveBeenCalledWith(
      expect.objectContaining({
        organization_name: 'Test Organization',
        admin_email: 'admin@test.com',
        plan_type: 'pro',
        template: 'real-estate',
        domain: 'test-organization'
      })
    )
    expect(wrapper.emitted('created')).toEqual([[{ tenant_id: 'new-tenant-id' }]])
  })

  it('does not emit created when creation fails and re-enables the form', async () => {
    mockTenantApi.createTenantExpress.mockRejectedValue(new Error('Creation failed'))

    await goToReview()
    await submit()

    expect(wrapper.emitted('created')).toBeFalsy()
    expect(wrapper.vm.creating).toBe(false)
    expect(wrapper.vm.currentStep).toBe(2)
  })

  it('shows a processing state and disables actions during creation', async () => {
    mockTenantApi.createTenantExpress.mockImplementation(() => new Promise(() => {}))

    await goToReview()
    await submit()

    expect(wrapper.text()).toContain('tenant.expressCreation.validation.processing')
    expect(wrapper.find('button[type="submit"]').attributes('disabled')).toBeDefined()
  })

  it('allows going back to the previous step', async () => {
    await fillBasicStep()
    await submit()

    const back = wrapper.findAll('button').find((b) => b.text() === 'common.general.back')
    await back!.trigger('click')

    expect(wrapper.vm.currentStep).toBe(0)
  })

  it('suggests a domain from the organization name', async () => {
    await wrapper.find('#organization-name').setValue('Test Organization Inc.')

    expect(wrapper.find('#domain').attributes('placeholder')).toBe('test-organization-inc')
    expect(wrapper.text()).toContain('tenant.expressCreation.form.domain.autoGenerated')
  })

  it('shows a three step progress indicator', () => {
    const indicators = wrapper.findAll('.rounded-full.w-8')
    expect(indicators).toHaveLength(3)
    expect(wrapper.text()).toContain('tenant.expressCreation.steps.basic')
  })
})
