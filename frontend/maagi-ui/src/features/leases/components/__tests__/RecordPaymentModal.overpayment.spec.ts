// Phase 5.3 — RecordPaymentModal overpayment-policy interaction tests.
//
// Covers:
//   - Radio panel hidden when amount ≤ remaining balance
//   - Radio panel shown when amount > remaining balance
//   - apply-to-next disabled when hasNextPeriod=false (visually + functionally)
//   - apply-to-next defaulted when hasNextPeriod=true, hold-as-credit when false
//   - PATCH wire body carries overpayment_policy when overpayment present
//   - Legacy PATCH body (no overpayment_policy) when amount fits

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'

import enLeases from '@/locales/enhanced/en/leases.json'
import type { RentPayment } from '@/types/payments'

// ---- Mocks ----------------------------------------------------------------

const { processRentPaymentMock, processRentPaymentWithPolicyMock } = vi.hoisted(() => ({
  processRentPaymentMock: vi.fn().mockResolvedValue({}),
  processRentPaymentWithPolicyMock: vi.fn().mockResolvedValue({
    bound_payment: { id: 'p1' },
    overflow_amount: { amount: 25000, currency: 'XOF' },
    policy: 'hold-as-credit',
  }),
}))

vi.mock('@/features/renters/services/paymentApi', () => ({
  paymentApi: {
    createRentPayment: vi.fn(),
    processRentPayment: processRentPaymentMock,
    processRentPaymentWithPolicy: processRentPaymentWithPolicyMock,
  },
}))

vi.mock('@/composables/useUserContext', () => ({
  useUserContext: () => ({ userFullName: { value: 'Test Agent' } }),
}))

const CATALOG_OPTIONS = [
  { value: 'cash', label: 'Cash' },
  { value: 'bank_transfer', label: 'Bank Transfer' },
]

vi.mock('@/stores/paymentMethods', () => ({
  usePaymentMethodsStore: () => ({
    load: vi.fn().mockResolvedValue(undefined),
    options: () => CATALOG_OPTIONS,
    loading: false,
    error: null,
  }),
}))

vi.mock('@/features/payments/components/ChequePaymentFields.vue', () => ({
  default: { name: 'ChequePaymentFields', template: '<div></div>' },
}))

import RecordPaymentModal from '../RecordPaymentModal.vue'

// ---- Helpers --------------------------------------------------------------

function buildI18n() {
  return createI18n({
    legacy: false,
    locale: 'en',
    messages: {
      en: { leases: enLeases, common: { cancel: 'Cancel', loading: 'Loading...' } },
    },
  })
}

function makePayment(overrides: Partial<RentPayment> = {}): RentPayment {
  return {
    id: 'p1',
    lease_id: 'lease-1',
    amount_due: { amount: 100000, currency: 'XOF' },
    amount_paid: { amount: 0, currency: 'XOF' },
    due_date: '2026-05-01',
    status: 'pending',
    late_fee_amount: { amount: 0, currency: 'XOF' },
    late_fee_applied: false,
    ...overrides,
  }
}

async function mountModal(
  payment: RentPayment | null,
  hasNextPeriod = false,
) {
  const wrapper = mount(RecordPaymentModal, {
    global: { plugins: [buildI18n()] },
    props: {
      isOpen: true,
      payment,
      leaseId: 'lease-1',
      hasNextPeriod,
    },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}

async function fillBaseFields(wrapper: ReturnType<typeof mount>) {
  await wrapper.find('#record-amount').setValue(150000)
  await wrapper.find('#record-method').setValue('cash')
  await wrapper.vm.$nextTick()
}

describe('RecordPaymentModal — Phase 5.3 overpayment policy', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  it('hides the overpayment panel when amount ≤ remaining balance', async () => {
    const wrapper = await mountModal(makePayment())
    await wrapper.find('#record-amount').setValue(80000)
    expect(wrapper.find('[data-testid="rpm-overpay-panel"]').exists()).toBe(false)
  })

  it('shows the overpayment panel when amount > remaining balance', async () => {
    const wrapper = await mountModal(makePayment(), true)
    await wrapper.find('#record-amount').setValue(150000)
    expect(wrapper.find('[data-testid="rpm-overpay-panel"]').exists()).toBe(true)
  })

  it('apply-to-next radio is disabled when hasNextPeriod=false', async () => {
    const wrapper = await mountModal(makePayment(), false)
    await wrapper.find('#record-amount').setValue(150000)
    const radio = wrapper.find('[data-testid="rpm-policy-apply-to-next"]')
    expect((radio.element as HTMLInputElement).disabled).toBe(true)
  })

  it('apply-to-next radio is enabled when hasNextPeriod=true', async () => {
    const wrapper = await mountModal(makePayment(), true)
    await wrapper.find('#record-amount').setValue(150000)
    const radio = wrapper.find('[data-testid="rpm-policy-apply-to-next"]')
    expect((radio.element as HTMLInputElement).disabled).toBe(false)
  })

  it('PATCH body carries overpayment_policy when amount > remaining', async () => {
    const wrapper = await mountModal(makePayment(), true)
    await fillBaseFields(wrapper)
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(processRentPaymentWithPolicyMock).toHaveBeenCalledTimes(1)
    const callArgs = processRentPaymentWithPolicyMock.mock.calls[0][1]
    expect(callArgs.overpayment_policy).toBe('apply-to-next')
    expect(callArgs.amount_paid.amount).toBe(150000)
  })

  it('falls back to hold-as-credit policy when hasNextPeriod=false and operator overpays', async () => {
    const wrapper = await mountModal(makePayment(), false)
    await fillBaseFields(wrapper)
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(processRentPaymentWithPolicyMock).toHaveBeenCalledTimes(1)
    const callArgs = processRentPaymentWithPolicyMock.mock.calls[0][1]
    expect(callArgs.overpayment_policy).toBe('hold-as-credit')
  })

  it('falls through to legacy processRentPayment when amount fits remaining balance', async () => {
    const wrapper = await mountModal(makePayment())
    // Modal's isOpen watcher only fires on transitions, so mounting with
    // isOpen=true leaves amount=0. Set it explicitly to the at-or-below
    // remaining-balance value so isValid is satisfied.
    await wrapper.find('#record-amount').setValue(100000)
    await wrapper.find('#record-method').setValue('cash')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(processRentPaymentMock).toHaveBeenCalledTimes(1)
    expect(processRentPaymentWithPolicyMock).not.toHaveBeenCalled()
  })

  it('emits recorded with the split response when overpayment policy was used', async () => {
    const wrapper = await mountModal(makePayment(), true)
    await fillBaseFields(wrapper)
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    const recorded = wrapper.emitted('recorded')
    expect(recorded).toHaveLength(1)
    expect(recorded![0][0]).toMatchObject({
      bound_payment: { id: 'p1' },
      overflow_amount: { amount: 25000, currency: 'XOF' },
      policy: 'hold-as-credit',
    })
  })

  it('emits recorded with no payload for non-overpayment submissions', async () => {
    const wrapper = await mountModal(makePayment())
    await wrapper.find('#record-amount').setValue(100000)
    await wrapper.find('#record-method').setValue('cash')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    const recorded = wrapper.emitted('recorded')
    expect(recorded).toHaveLength(1)
    expect(recorded![0][0]).toBeUndefined()
  })
})
