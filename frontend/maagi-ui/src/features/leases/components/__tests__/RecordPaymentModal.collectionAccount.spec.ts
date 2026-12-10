// A transfer or Mobile Money payment records the agency account it arrived in:
// the method's default account is preselected and sent with the payment.

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'

import enLeases from '@/locales/enhanced/en/leases.json'

const mocks = vi.hoisted(() => ({
  record: vi.fn().mockResolvedValue({}),
  list: vi.fn(),
}))

vi.mock('@/features/renters/services/paymentApi', () => ({ paymentApi: { recordInvoiceSettlement: mocks.record } }))
vi.mock('@/services/tenantApi', () => ({ tenantApi: { getCurrentTenant: vi.fn().mockResolvedValue({ id: 'agency-1' }) } }))
vi.mock('@/services/paymentDestinationApi', () => ({ paymentDestinationApi: { listForPayee: mocks.list } }))
vi.mock('@/stores/paymentMethods', () => ({
  usePaymentMethodsStore: () => ({
    load: vi.fn().mockResolvedValue(undefined),
    options: () => [
      { value: 'cash', label: 'Cash' },
      { value: 'bank_transfer', label: 'Bank transfer' },
      { value: 'orange_money', label: 'Orange Money' },
      { value: 'wave', label: 'Wave' },
    ],
    loading: false,
    error: null,
  }),
}))
vi.mock('@/features/payments/components/ChequePaymentFields.vue', () => ({
  default: { name: 'ChequePaymentFields', props: ['modelValue'], template: '<div></div>' },
}))

import RecordPaymentModal from '../RecordPaymentModal.vue'

function account(id: string, kind: string, details: Record<string, string>, isPrimary = false, active = true) {
  return { id, destinationKind: kind, displayLabel: id, isPrimary, active, purposes: ['collection'], details }
}

async function mountModal() {
  const wrapper = mount(RecordPaymentModal, {
    global: { plugins: [createI18n({ legacy: false, locale: 'en', messages: { en: { leases: enLeases, common: { cancel: 'Cancel', loading: '…' } } } })] },
    props: { isOpen: true, payment: null, leaseId: 'lease-1', clientId: 'renter-1' },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  mocks.list.mockResolvedValue([
    account('bni', 'bank_transfer', { bank_name: 'Bank A', account_number: '003395090008' }, true),
    account('ora', 'bank_transfer', { bank_name: 'Bank B', account_number: '030416607001' }),
    account('om', 'mobile_money', { provider: 'orange_money', phone: '0700000000' }, true),
    account('closed', 'bank_transfer', { bank_name: 'Bank C' }, false, false),
  ])
})

describe('RecordPaymentModal — received in', () => {
  it('preselects the default bank account for a transfer and sends it', async () => {
    const wrapper = await mountModal()
    await wrapper.find('#record-amount').setValue(150000)
    await wrapper.find('#record-method').setValue('bank_transfer')
    await flushPromises()

    const select = wrapper.find('#record-collection-account')
    expect(select.exists()).toBe(true)
    expect((select.element as HTMLSelectElement).value).toBe('bni')
    expect(wrapper.findAll('#record-collection-account option').map((o) => o.attributes('value'))).toEqual(['', 'bni', 'ora'])

    await select.setValue('ora')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(mocks.record).toHaveBeenCalledWith(expect.objectContaining({ method: 'bank_transfer', collection_account_id: 'ora' }))
  })

  it("preselects the operator's own number, never another operator's", async () => {
    const wrapper = await mountModal()
    await wrapper.find('#record-method').setValue('orange_money')
    await flushPromises()
    expect((wrapper.find('#record-collection-account').element as HTMLSelectElement).value).toBe('om')

    await wrapper.find('#record-method').setValue('wave')
    await flushPromises()
    expect((wrapper.find('#record-collection-account').element as HTMLSelectElement).value).toBe('')
  })

  it('asks nothing for cash, and sends no account', async () => {
    const wrapper = await mountModal()
    await wrapper.find('#record-amount').setValue(10000)
    await wrapper.find('#record-method').setValue('cash')
    await flushPromises()
    expect(wrapper.find('#record-collection-account').exists()).toBe(false)

    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(mocks.record).toHaveBeenCalledWith(expect.objectContaining({ method: 'cash', collection_account_id: undefined }))
  })
})
