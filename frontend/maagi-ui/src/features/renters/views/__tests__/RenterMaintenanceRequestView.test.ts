import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
  useRoute: () => ({ query: {} })
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: { value: 'en' } }) }))

vi.mock('@/composables/useOptimizedRoleSystem', () => ({
  useOptimizedRoleSystem: () => ({ currentProfile: { value: 'RENTER_PORTAL' } })
}))
vi.mock('@/composables/useRoleAwareI18n', () => ({
  useRoleAwareI18n: () => ({ t: (key: string) => key })
}))
vi.mock('@/composables/useUserContext', () => ({
  useUserContext: () => ({
    userFullName: { value: 'Renter One' },
    user: { value: { id: 'u1', email: 'renter01@maagi-demo.com' } }
  })
}))
vi.mock('@/components/adaptive/SmartRoleWrapper.vue', () => ({
  default: { name: 'SmartRoleWrapper', template: '<div><slot /></div>' }
}))

const loadMyActiveLeases = vi.fn()
vi.mock('@/features/renters/composables/myActiveLeases', () => ({
  loadMyActiveLeases: (...a: unknown[]) => loadMyActiveLeases(...a)
}))

const submitRequest = vi.fn()
vi.mock('../../services/maintenanceApi', () => ({
  renterMaintenanceApi: { submitRequest: (...a: unknown[]) => submitRequest(...a) }
}))

import RenterMaintenanceRequestView from '../RenterMaintenanceRequestView.vue'

const LEASE = {
  id: 'lease-1',
  leaseNumber: 'LSE-1',
  propertyId: 'prop-1',
  propertyName: 'Modern house',
  propertyAddress: '100 Main st',
  unitId: 'unit-1',
  unitNumber: 'A1'
}

const mountView = () =>
  mount(RenterMaintenanceRequestView, {
    global: { mocks: { $t: (key: string) => key }, stubs: { RouterLink: true } }
  })

async function fillAndSubmit(wrapper: ReturnType<typeof mountView>) {
  await wrapper.find('input[type="text"]').setValue('Leaky faucet')
  const selects = wrapper.findAll('select')
  await selects[1].setValue('plumbing')
  await selects[2].setValue('medium')
  await wrapper.find('textarea').setValue('Kitchen faucet drips')
  await wrapper.find('form').trigger('submit.prevent')
  await flushPromises()
}

describe('RenterMaintenanceRequestView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    loadMyActiveLeases.mockResolvedValue([LEASE])
    submitRequest.mockResolvedValue({ id: 'req-1' })
  })
  afterEach(() => vi.useRealTimers())

  it('flags an invalid contact phone so the browser refuses to submit the form', async () => {
    const wrapper = mountView()
    await flushPromises()
    const phone = wrapper.find('[data-testid="phone-input-number"]')
    expect((phone.element as HTMLInputElement).checkValidity()).toBe(true)
    await wrapper.find('[data-testid="phone-input-country"]').setValue('CI')
    await phone.setValue('123')
    await flushPromises()
    expect((phone.element as HTMLInputElement).checkValidity()).toBe(false)
  })

  it('offers the renter portal leases and preselects the only one', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('select').element.value).toBe('lease-1')
    expect(wrapper.find('select').text()).toContain('Modern house')
  })

  it('submits to the renter maintenance client with the unit and no requestor fields', async () => {
    const wrapper = mountView()
    await flushPromises()
    await fillAndSubmit(wrapper)

    expect(submitRequest).toHaveBeenCalledTimes(1)
    const [payload, photos] = submitRequest.mock.calls[0]
    expect(payload).toMatchObject({
      property_id: 'prop-1',
      unit_id: 'unit-1',
      title: 'Leaky faucet',
      category: 'plumbing',
      priority: 'medium',
      description: 'Kitchen faucet drips'
    })
    expect(payload).not.toHaveProperty('requestor_id')
    expect(payload).not.toHaveProperty('requestor_type')
    expect(photos).toEqual([])
    expect(wrapper.text()).toContain('maintenanceRequest.success.title')
  })

  it('shows the error and no success when the server rejects the unit (localized by code)', async () => {
    submitRequest.mockRejectedValue(Object.assign(new Error('forbidden'), { code: 'MAINTENANCE_NOT_YOUR_UNIT' }))
    const wrapper = mountView()
    await flushPromises()
    await fillAndSubmit(wrapper)

    expect(wrapper.text()).not.toContain('maintenanceRequest.success.title')
    // The t() mock echoes keys: with no translation for the code, the generic
    // message shows, never the backend's own text.
    expect(wrapper.text()).toContain('maintenanceRequest.error.generic')
    expect(wrapper.text()).not.toContain('forbidden')
  })

  it('does not submit without a lease', async () => {
    loadMyActiveLeases.mockResolvedValue([])
    const wrapper = mountView()
    await flushPromises()
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()
    expect(submitRequest).not.toHaveBeenCalled()
  })

  it('shows an error when the leases cannot be loaded', async () => {
    loadMyActiveLeases.mockRejectedValue(new Error('boom'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('Unable to load your leases')
  })
})
