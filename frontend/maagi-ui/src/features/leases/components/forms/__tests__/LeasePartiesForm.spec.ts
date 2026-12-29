/**
 * LeasePartiesForm — Slice 3 (Unified New Lease) unit tests.
 * Verifies the 3-mode party selector emits exactly one party field.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enLeases from '@/locales/enhanced/en/leases.json'
import commonEn from '@/locales/enhanced/en/common.json'

const { mockRentersGet } = vi.hoisted(() => ({ mockRentersGet: vi.fn() }))
vi.mock('@/services/apiClient', () => ({
  createApiClient: () => ({ get: mockRentersGet }),
  handleApiResponse: (resp: any) => resp?.data?.data ?? resp?.data,
}))

vi.mock('@/services/prospectApi', () => ({
  prospectApi: {
    listProspects: vi.fn().mockResolvedValue({
      data: { prospects: [{ id: 'prospect-1', first_name: 'Ada', last_name: 'Lovelace', email: 'ada@x.io', status: 'approved' }] },
    }),
  },
}))

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { leases: enLeases, common: commonEn } } })
const mountOptions = { global: { plugins: [i18n] } }

const lastEmit = (wrapper: any) => {
  const calls = wrapper.emitted('update:modelValue')
  return calls[calls.length - 1][0]
}

describe('LeasePartiesForm — unified party modes', () => {
  let LeasePartiesForm: any
  beforeEach(async () => {
    vi.clearAllMocks()
    mockRentersGet.mockResolvedValue({ data: { data: { renter_profiles: [] } } })
    LeasePartiesForm = (await import('../LeasePartiesForm.vue')).default
  })

  it('loads existing renters from the renter_profiles payload key', async () => {
    // Regression: the list payload keys the array under `renter_profiles`
    // (not `renters`) — reading the wrong key left the search dropdown empty.
    mockRentersGet.mockResolvedValue({
      data: { data: { renter_profiles: [{ id: 'r1', full_name: 'John Doe', email: 'john@x.io' }] } },
    })
    const wrapper = mount(LeasePartiesForm, { ...mountOptions, props: { modelValue: {} } })
    await flushPromises()
    await wrapper.find('#renterSearch').trigger('focus')
    await flushPromises()
    expect(wrapper.text()).toContain('John Doe')
  })

  it('defaults to existing mode and is invalid with no renter selected', async () => {
    const wrapper = mount(LeasePartiesForm, { ...mountOptions, props: { modelValue: {} } })
    await flushPromises()
    const validEmits = wrapper.emitted('valid') as any[]
    expect(validEmits[validEmits.length - 1][0]).toBe(false)
  })

  it('new-renter mode emits a newRenter block and becomes valid', async () => {
    const wrapper = mount(LeasePartiesForm, { ...mountOptions, props: { modelValue: {} } })
    await flushPromises()

    await wrapper.find('[data-testid="party-mode-new"]').trigger('click')
    await wrapper.find('[data-testid="new-renter-category"]').setValue('company')
    await flushPromises()

    // fill company + contact fields
    const inputs = wrapper.find('[data-testid="new-renter-form"]').findAll('input')
    // company name, registration, contact, tax number, email, phone (order in template)
    await inputs[0].setValue('Acme SARL')
    expect(wrapper.find('[data-testid="renter-tax-number"]').exists()).toBe(true)
    await inputs[4].setValue('ada@acme.example')
    await inputs[5].setValue('+2250700000000')
    await flushPromises()

    const payload = lastEmit(wrapper)
    expect(payload.renterId).toBeUndefined()
    expect(payload.prospectId).toBeUndefined()
    expect(payload.newRenter).toMatchObject({
      renterType: 'company',
      companyName: 'Acme SARL',
      email: 'ada@acme.example',
      phone: '+2250700000000',
    })
    const validEmits = wrapper.emitted('valid') as any[]
    expect(validEmits[validEmits.length - 1][0]).toBe(true)
  })

  it('new-renter mode stays invalid while the phone is not a valid number', async () => {
    const wrapper = mount(LeasePartiesForm, { ...mountOptions, props: { modelValue: {} } })
    await flushPromises()
    await wrapper.find('[data-testid="party-mode-new"]').trigger('click')
    await wrapper.find('[data-testid="new-renter-category"]').setValue('company')
    await flushPromises()

    const inputs = wrapper.find('[data-testid="new-renter-form"]').findAll('input')
    await inputs[0].setValue('Acme SARL')
    await inputs[3].setValue('ada@acme.example')
    await wrapper.find('[data-testid="new-renter-phone"], #new-renter-phone').setValue('+22507')
    await flushPromises()

    const validEmits = wrapper.emitted('valid') as any[]
    expect(validEmits[validEmits.length - 1][0]).toBe(false)
  })

  it('new-renter mode offers the shared categories and carries identity fields into the payload', async () => {
    const wrapper = mount(LeasePartiesForm, { ...mountOptions, props: { modelValue: {} } })
    await flushPromises()

    await wrapper.find('[data-testid="party-mode-new"]').trigger('click')
    await flushPromises()

    // The category picker offers the six shared categories.
    const optionValues = wrapper.find('[data-testid="new-renter-category"]').findAll('option').map(o => o.element.value)
    expect(optionValues).toEqual(['individual', 'individual_enterprise', 'company', 'nonprofit', 'public_body', 'other_organization'])

    // Identity fields are present and flow into the emitted payload.
    await wrapper.find('[data-testid="new-renter-category"]').setValue('individual')
    const idInputs = wrapper.find('[data-testid="new-renter-form"]').findAll('input')
    // individual: firstName, lastName, email, phone, idNumber
    await idInputs[0].setValue('Ada')
    await idInputs[1].setValue('Lovelace')
    await idInputs[2].setValue('ada@x.io')
    await idInputs[3].setValue('+2250700000000')
    await wrapper.find('[data-testid="new-renter-id-type"]').setValue('passport')
    await wrapper.find('[data-testid="new-renter-id-number"]').setValue('P1234567')
    await flushPromises()

    const payload = lastEmit(wrapper)
    expect(payload.newRenter).toMatchObject({ idType: 'passport', idNumber: 'P1234567' })
  })

  it('prospect mode loads approved prospects and emits prospectId', async () => {
    const wrapper = mount(LeasePartiesForm, { ...mountOptions, props: { modelValue: {} } })
    await flushPromises()

    await wrapper.find('[data-testid="party-mode-prospect"]').trigger('click')
    await flushPromises()

    const select = wrapper.find('[data-testid="prospect-picker"] select')
    await select.setValue('prospect-1')
    await flushPromises()

    const payload = lastEmit(wrapper)
    expect(payload.prospectId).toBe('prospect-1')
    expect(payload.newRenter).toBeUndefined()
    expect(payload.renterId).toBeUndefined()
  })

  it('preselects prospect mode when modelValue has a prospectId', async () => {
    const wrapper = mount(LeasePartiesForm, { ...mountOptions, props: { modelValue: { prospectId: 'prospect-1' } } })
    await flushPromises()

    expect(wrapper.find('[data-testid="party-mode-prospect"]').attributes('aria-checked')).toBe('true')
    expect(wrapper.find('[data-testid="prospect-picker"]').exists()).toBe(true)
    expect((wrapper.find('[data-testid="prospect-picker"] select').element as HTMLSelectElement).value).toBe('prospect-1')
  })

  it('switching away from new mode clears the newRenter block', async () => {
    const wrapper = mount(LeasePartiesForm, { ...mountOptions, props: { modelValue: {} } })
    await flushPromises()

    await wrapper.find('[data-testid="party-mode-new"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="party-mode-prospect"]').trigger('click')
    await flushPromises()

    const payload = lastEmit(wrapper)
    expect(payload.newRenter).toBeUndefined()
  })
})
