// RecordPaymentModal records every payment through invoice settlement: the
// selected invoice, or (an advance) the renter's open invoices oldest first,
// with any excess kept as the renter's credit.

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'

import enLeases from '@/locales/enhanced/en/leases.json'
import type { RentPayment } from '@/types/payments'

const { recordInvoiceSettlementMock } = vi.hoisted(() => ({
  recordInvoiceSettlementMock: vi.fn().mockResolvedValue({}),
}))

vi.mock('@/features/renters/services/paymentApi', () => ({
  paymentApi: { recordInvoiceSettlement: recordInvoiceSettlementMock },
}))

vi.mock('@/stores/paymentMethods', () => ({
  usePaymentMethodsStore: () => ({
    load: vi.fn().mockResolvedValue(undefined),
    options: () => [
      { value: 'cash', label: 'Cash' },
      { value: 'check', label: 'Cheque' },
    ],
    loading: false,
    error: null,
  }),
}))

vi.mock('@/features/payments/components/ChequePaymentFields.vue', () => ({
  default: { name: 'ChequePaymentFields', props: ['modelValue'], emits: ['update:modelValue'], template: '<div></div>' },
}))

import RecordPaymentModal from '../RecordPaymentModal.vue'

function buildI18n() {
  return createI18n({
    legacy: false,
    locale: 'en',
    messages: { en: { leases: enLeases, common: { cancel: 'Cancel', loading: 'Loading...' } } },
  })
}

function invoiceRow(): RentPayment {
  return {
    id: 'inv-1',
    invoice_id: 'inv-1',
    lease_id: 'lease-1',
    amount_due: { amount: 100000, currency: 'XOF' },
    amount_paid: { amount: 0, currency: 'XOF' },
    due_date: '2026-05-01',
    status: 'pending',
    late_fee_amount: { amount: 0, currency: 'XOF' },
    late_fee_applied: false,
  } as RentPayment
}

async function mountModal(payment: RentPayment | null, clientId: string | undefined = 'renter-1') {
  const wrapper = mount(RecordPaymentModal, {
    global: { plugins: [buildI18n()] },
    props: { isOpen: true, payment, leaseId: 'lease-1', clientId },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}

async function fill(wrapper: ReturnType<typeof mount>, amount: number, method = 'cash') {
  await wrapper.find('#record-amount').setValue(amount)
  await wrapper.find('#record-method').setValue(method)
  await wrapper.vm.$nextTick()
}

async function submit(wrapper: ReturnType<typeof mount>) {
  await wrapper.find('form').trigger('submit')
  await flushPromises()
}

describe('RecordPaymentModal — invoice settlement', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  it('settles the selected invoice', async () => {
    const wrapper = await mountModal(invoiceRow())
    await fill(wrapper, 100000)
    await submit(wrapper)
    expect(recordInvoiceSettlementMock).toHaveBeenCalledWith(expect.objectContaining({
      client_id: 'renter-1',
      invoice_id: 'inv-1',
      lease_id: 'lease-1',
      amount: { amount: 100000, currency: 'XOF' },
      method: 'cash',
      generate_receipt: true,
    }))
    expect(wrapper.emitted('recorded')).toBeTruthy()
  })

  it('records an advance (no invoice) against the lease', async () => {
    const wrapper = await mountModal(null)
    await fill(wrapper, 50000)
    await submit(wrapper)
    const body = recordInvoiceSettlementMock.mock.calls[0][0]
    expect(body.invoice_id).toBeUndefined()
    expect(body.lease_id).toBe('lease-1')
  })

  it('says the excess becomes credit when the amount exceeds the balance', async () => {
    const wrapper = await mountModal(invoiceRow())
    await fill(wrapper, 150000)
    const panel = wrapper.find('[data-testid="rpm-overpay-panel"]')
    expect(panel.exists()).toBe(true)
    expect(panel.text()).toContain("renter's credit")
  })

  it('asks for a renter when the lease has none, without calling the API', async () => {
    const wrapper = await mountModal(invoiceRow(), '')
    await fill(wrapper, 100000)
    await submit(wrapper)
    expect(recordInvoiceSettlementMock).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('This lease has no renter yet')
  })
})
