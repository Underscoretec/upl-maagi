import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

// ---------------------------------------------------------------------------
// vi.hoisted runs BEFORE vi.mock factories
// ---------------------------------------------------------------------------

const { mockPost } = vi.hoisted(() => ({
  mockPost: vi.fn()
}))

vi.mock('@/services/apiClient', () => ({
  createApiClient: () => ({ post: mockPost }),
  handleApiResponse: (r: any) => r?.data?.data ?? r?.data,
  apiClient: { post: mockPost }
}))

vi.mock('@/services/renterService', () => ({
  renterService: {
    getRenters: vi.fn().mockResolvedValue({
      renters: [
        { id: 'renter-1', first_name: 'Jean', last_name: 'Dupont', company_name: null, renter_code: 'R-00001' },
        { id: 'renter-2', first_name: null, last_name: null, company_name: 'SCI Riviera', renter_code: 'R-00002' }
      ],
      total: 2,
      page: 1,
      pageSize: 100
    })
  }
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

import RecordRenterRefundModal from '../RecordRenterRefundModal.vue'

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function mountModal() {
  return mount(RecordRenterRefundModal, {
    global: { plugins: [createPinia()] }
  })
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

describe('RecordRenterRefundModal', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockPost.mockReset()
  })

  it('renders without crashing', () => {
    const wrapper = mountModal()
    expect(wrapper.find('[role="dialog"]').exists()).toBe(true)
  })

  it('displays the modal title via i18n key (no {{ }} leakage)', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const title = wrapper.find('#renter-refund-modal-title').text()
    expect(title).not.toMatch(/\{\{/)
    expect(title).toBe('paymentCenter.renterRefund.title')
  })

  it('shows validation error when renter is not selected', async () => {
    const wrapper = mountModal()
    await flushPromises()
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('paymentCenter.renterRefund.errors.renter_required')
  })

  it('shows validation error when amount is missing', async () => {
    const wrapper = mountModal()
    await flushPromises()
    await wrapper.find('select#refund-renter').setValue('renter-1')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('paymentCenter.renterRefund.errors.invalid_amount')
  })

  it('shows validation error when reason is not selected', async () => {
    const wrapper = mountModal()
    await flushPromises()
    await wrapper.find('select#refund-renter').setValue('renter-1')
    await wrapper.find('input#refund-amount').setValue('25000')
    // reason left empty
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('paymentCenter.renterRefund.errors.reason_required')
  })

  it('calls POST /payments/renter-refund with exact payload shape', async () => {
    mockPost.mockResolvedValueOnce({ data: { success: true } })
    const wrapper = mountModal()
    await flushPromises()

    await wrapper.find('select#refund-renter').setValue('renter-1')
    await wrapper.find('select#refund-renter').trigger('change')
    await wrapper.find('input#refund-amount').setValue('25000')
    await wrapper.find('select#refund-reason').setValue('security_deposit')
    await wrapper.find('input#refund-reference').setValue('REF-2026-007')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(mockPost).toHaveBeenCalledOnce()
    const [url, payload] = mockPost.mock.calls[0]
    expect(url).toBe('/payments/renter-refund')
    expect(payload.renter_id).toBe('renter-1')
    expect(payload.renter_name).toBe('Jean Dupont')
    expect(payload.amount).toEqual({ amount: 25000, currency: 'XOF' })
    expect(payload.reason).toBe('security_deposit')
    expect(payload.reference_number).toBe('REF-2026-007')
  })

  it('emits "recorded" on successful submit', async () => {
    mockPost.mockResolvedValueOnce({ data: { success: true } })
    const wrapper = mountModal()
    await flushPromises()

    await wrapper.find('select#refund-renter').setValue('renter-1')
    await wrapper.find('select#refund-renter').trigger('change')
    await wrapper.find('input#refund-amount').setValue('10000')
    await wrapper.find('select#refund-reason').setValue('overpayment')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(wrapper.emitted('recorded')).toBeTruthy()
  })

  it('shows error alert on API failure and does not emit "recorded"', async () => {
    mockPost.mockRejectedValueOnce({
      response: { data: { code: 'validation_error' } }
    })
    const wrapper = mountModal()
    await flushPromises()

    await wrapper.find('select#refund-renter').setValue('renter-1')
    await wrapper.find('select#refund-renter').trigger('change')
    await wrapper.find('input#refund-amount').setValue('10000')
    await wrapper.find('select#refund-reason').setValue('other')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(wrapper.find('[role="alert"]').exists()).toBe(true)
    expect(wrapper.emitted('recorded')).toBeFalsy()
  })

  it('renders all three reason options', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const reasonSelect = wrapper.find('select#refund-reason')
    const options = reasonSelect.findAll('option')
    const values = options.map(o => o.element.value)
    expect(values).toContain('security_deposit')
    expect(values).toContain('overpayment')
    expect(values).toContain('other')
  })
})
