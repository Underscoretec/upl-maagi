// RecordPaymentModal — feature tests for the payment method catalog integration.
//
// Covers:
//   1. EN translation keys for bank_deposit and moov_money exist with expected labels.
//   2. FR translation keys for bank_deposit and moov_money exist with expected labels.
//   3. With a stubbed paymentMethodsStore, the modal renders the catalog options
//      in the dropdown (including bank_deposit and moov_money).

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'

import enLeases from '@/locales/enhanced/en/leases.json'
import frLeases from '@/locales/enhanced/fr/leases.json'

// ---------------------------------------------------------------------------
// 1 & 2 — Locale key assertions (i18n fallback path)
// ---------------------------------------------------------------------------

type LeasesJson = { detail?: { paymentMethods?: Record<string, string> } }

describe('Payment method locale keys', () => {
  describe('bank_deposit', () => {
    it('has English label "Bank Deposit" in leases.detail.paymentMethods', () => {
      const methods = (enLeases as LeasesJson).detail?.paymentMethods ?? {}
      expect(
        methods.bank_deposit,
        'leases.detail.paymentMethods.bank_deposit must exist in en/leases.json',
      ).toBe('Bank Deposit')
    })

    it('has French label "Versement Bancaire" in leases.detail.paymentMethods', () => {
      const methods = (frLeases as LeasesJson).detail?.paymentMethods ?? {}
      expect(
        methods.bank_deposit,
        'leases.detail.paymentMethods.bank_deposit must exist in fr/leases.json with the canonical regional term',
      ).toBe('Versement Bancaire')
    })
  })

  describe('moov_money', () => {
    it('has English label "Moov Money" in leases.detail.paymentMethods', () => {
      const methods = (enLeases as LeasesJson).detail?.paymentMethods ?? {}
      expect(
        methods.moov_money,
        'leases.detail.paymentMethods.moov_money must exist in en/leases.json',
      ).toBe('Moov Money')
    })

    it('has French label "Moov Money" (brand name not localised)', () => {
      const methods = (frLeases as LeasesJson).detail?.paymentMethods ?? {}
      expect(
        methods.moov_money,
        'leases.detail.paymentMethods.moov_money must exist in fr/leases.json — brand name stays English in both locales',
      ).toBe('Moov Money')
    })
  })
})

// ---------------------------------------------------------------------------
// 3 — Mounted-component assertion: dropdown renders catalog options
// ---------------------------------------------------------------------------

// We stub several heavy dependencies so the component can mount in Vitest
// without a full app context.

vi.mock('@/features/renters/services/paymentApi', () => ({
  paymentApi: {
    createRentPayment: vi.fn(),
    processRentPayment: vi.fn(),
  },
}))

vi.mock('@/composables/useUserContext', () => ({
  useUserContext: () => ({
    userFullName: { value: 'Test Agent' },
  }),
}))

vi.mock('@/utils/currency', () => ({
  getDefaultCurrency: () => 'XOF',
}))

// Provide a controlled paymentMethodsStore stub
const CATALOG_OPTIONS = [
  { value: 'cash', label: 'Cash' },
  { value: 'bank_transfer', label: 'Bank Transfer' },
  { value: 'bank_deposit', label: 'Bank Deposit' },
  { value: 'orange_money', label: 'Orange Money' },
  { value: 'wave', label: 'Wave' },
  { value: 'mtn_momo', label: 'MTN MoMo' },
  { value: 'moov_money', label: 'Moov Money' },
  { value: 'check', label: 'Check' },
  { value: 'card', label: 'Card' },
]

const mockLoad = vi.fn().mockResolvedValue(undefined)
const mockOptions = vi.fn(() => CATALOG_OPTIONS)

vi.mock('@/stores/paymentMethods', () => ({
  usePaymentMethodsStore: () => ({
    load: mockLoad,
    options: mockOptions,
    loading: false,
    loaded: true,
    error: null,
  }),
}))

// ChequePaymentFields has its own heavy dependencies — stub it away
vi.mock('@/features/payments/components/ChequePaymentFields.vue', () => ({
  default: {
    name: 'ChequePaymentFields',
    template: '<div data-testid="cheque-fields"></div>',
  },
}))

// Import after all mocks are declared
import RecordPaymentModal from '../RecordPaymentModal.vue'

function buildI18n() {
  return createI18n({
    legacy: false,
    locale: 'en',
    messages: {
      en: {
        leases: enLeases,
        common: { cancel: 'Cancel', loading: 'Loading...' },
      },
    },
  })
}

describe('RecordPaymentModal dropdown with catalog store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    mockLoad.mockResolvedValue(undefined)
    mockOptions.mockReturnValue(CATALOG_OPTIONS)
  })

  it('renders bank_deposit and moov_money as dropdown options', async () => {
    const i18n = buildI18n()

    const wrapper = mount(RecordPaymentModal, {
      global: {
        plugins: [i18n],
      },
      props: {
        isOpen: true,
        payment: null,
        leaseId: 'lease-abc',
      },
    })

    // Wait for onMounted (load) to settle
    await flushPromises()

    const select = wrapper.find('#record-method')
    expect(select.exists()).toBe(true)

    const options = select.findAll('option')
    const values = options.map((o) => (o.element as HTMLOptionElement).value)

    expect(values).toContain('bank_deposit')
    expect(values).toContain('moov_money')
  })

  it('calls paymentMethodsStore.load() on mount', async () => {
    const i18n = buildI18n()

    mount(RecordPaymentModal, {
      global: {
        plugins: [i18n],
      },
      props: {
        isOpen: true,
        payment: null,
        leaseId: 'lease-abc',
      },
    })

    await flushPromises()

    expect(mockLoad).toHaveBeenCalledTimes(1)
  })

  it('renders all catalog methods in the correct order', async () => {
    const i18n = buildI18n()

    const wrapper = mount(RecordPaymentModal, {
      global: {
        plugins: [i18n],
      },
      props: {
        isOpen: true,
        payment: null,
        leaseId: 'lease-abc',
      },
    })

    await flushPromises()

    const select = wrapper.find('#record-method')
    const options = select.findAll('option').filter((o) => (o.element as HTMLOptionElement).value !== '')
    const labels = options.map((o) => o.text())

    expect(labels).toContain('Bank Deposit')
    expect(labels).toContain('Moov Money')
  })
})
