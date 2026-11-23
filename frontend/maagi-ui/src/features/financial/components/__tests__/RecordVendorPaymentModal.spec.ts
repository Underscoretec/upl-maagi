import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

// ---------------------------------------------------------------------------
// vi.hoisted runs BEFORE vi.mock factories
// ---------------------------------------------------------------------------

const { mockPost, mockGet } = vi.hoisted(() => ({
  mockPost: vi.fn(),
  mockGet: vi.fn()
}))

vi.mock('@/services/apiClient', () => ({
  createApiClient: () => ({ post: mockPost, get: mockGet }),
  handleApiResponse: (r: any) => r?.data?.data ?? r?.data,
  apiClient: { get: mockGet, post: mockPost }
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

import RecordVendorPaymentModal from '../RecordVendorPaymentModal.vue'

// ---------------------------------------------------------------------------
// Constants
// ---------------------------------------------------------------------------

const MOCK_VENDORS = [
  { id: 'vendor-1', name: 'Acme Plumbing' },
  { id: 'vendor-2', name: 'FastElec SARL' }
]

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function mountModal() {
  return mount(RecordVendorPaymentModal, {
    global: { plugins: [createPinia()] }
  })
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

describe('RecordVendorPaymentModal', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockGet.mockReset()
    mockPost.mockReset()
    mockGet.mockResolvedValue({ data: { data: { items: MOCK_VENDORS } } })
  })

  it('renders without crashing', () => {
    const wrapper = mountModal()
    expect(wrapper.find('[role="dialog"]').exists()).toBe(true)
  })

  it('displays the modal title via i18n key (no {{ }} leakage)', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const title = wrapper.find('#vendor-payment-modal-title').text()
    expect(title).not.toMatch(/\{\{/)
    expect(title).toBe('paymentCenter.vendorPayment.title')
  })

  it('shows validation error when vendor is not selected', async () => {
    const wrapper = mountModal()
    await flushPromises()
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('paymentCenter.vendorPayment.errors.vendor_required')
  })

  it('shows validation error when amount is missing', async () => {
    const wrapper = mountModal()
    await flushPromises()
    await wrapper.find('select#vendor-select').setValue('vendor-1')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('paymentCenter.vendorPayment.errors.invalid_amount')
  })

  it('calls POST /payments/vendor with exact payload shape', async () => {
    mockPost.mockResolvedValueOnce({ data: { success: true } })
    const wrapper = mountModal()
    await flushPromises()

    await wrapper.find('select#vendor-select').setValue('vendor-1')
    await wrapper.find('select#vendor-select').trigger('change')
    await wrapper.find('input#vendor-amount').setValue('150000')
    await wrapper.find('input#vendor-reference').setValue('INV-2026-001')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(mockPost).toHaveBeenCalledOnce()
    const [url, payload] = mockPost.mock.calls[0]
    expect(url).toBe('/payments/vendor')
    expect(payload.vendor_id).toBe('vendor-1')
    expect(payload.vendor_name).toBe('Acme Plumbing')
    expect(payload.amount).toEqual({ amount: 150000, currency: 'XOF' })
    expect(payload.reference_number).toBe('INV-2026-001')
  })

  it('emits "recorded" on successful submit', async () => {
    mockPost.mockResolvedValueOnce({ data: { success: true } })
    const wrapper = mountModal()
    await flushPromises()

    await wrapper.find('select#vendor-select').setValue('vendor-1')
    await wrapper.find('select#vendor-select').trigger('change')
    await wrapper.find('input#vendor-amount').setValue('50000')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(wrapper.emitted('recorded')).toBeTruthy()
  })

  it('shows error alert on API failure and does not emit "recorded"', async () => {
    mockPost.mockRejectedValueOnce({
      response: { data: { code: 'recording_failed' } }
    })
    const wrapper = mountModal()
    await flushPromises()

    await wrapper.find('select#vendor-select').setValue('vendor-1')
    await wrapper.find('select#vendor-select').trigger('change')
    await wrapper.find('input#vendor-amount').setValue('50000')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(wrapper.find('[role="alert"]').exists()).toBe(true)
    expect(wrapper.emitted('recorded')).toBeFalsy()
  })

  it('emits "close" when cancel button is clicked', async () => {
    const wrapper = mountModal()
    await flushPromises()
    await wrapper.find('button[type="button"]').trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })
})
