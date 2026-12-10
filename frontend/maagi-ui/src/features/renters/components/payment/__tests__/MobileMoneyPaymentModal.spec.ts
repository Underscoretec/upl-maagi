import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises, DOMWrapper } from '@vue/test-utils'

// ---------------------------------------------------------------------------
// vi.hoisted runs BEFORE vi.mock factories
// ---------------------------------------------------------------------------

const { mockInitiateMyPayment, mockGetMyProfile, mockUseAuthStore } = vi.hoisted(() => ({
  mockInitiateMyPayment: vi.fn(),
  mockGetMyProfile: vi.fn(),
  mockUseAuthStore: vi.fn(),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    locale: { value: 'en' },
    // Keys echo back (a missing translation looks like this in vue-i18n), except
    // one backend error code, which proves the code-localization path.
    t: (key: string, params?: Record<string, unknown>) =>
      key === 'payments.mobileMoney.errors.PISPI_ALIAS_INVALID'
        ? 'Localized: alias not valid'
        : params && Object.keys(params).length ? `${key}(${JSON.stringify(params)})` : key,
  }),
}))

vi.mock('@/composables/usePhoneDefaults', () => ({
  usePhoneDefaults: () => ({ defaults: { value: { dial_code: '+221', preferred_countries: [] } }, ready: Promise.resolve() }),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: mockUseAuthStore,
}))

vi.mock('@/services/renterService', () => ({
  renterService: { getMyProfile: mockGetMyProfile },
}))

vi.mock('@/features/renters/services/paymentApi', () => ({
  default: { initiateMyPayment: mockInitiateMyPayment },
}))

import MobileMoneyPaymentModal from '../MobileMoneyPaymentModal.vue'

const PENDING_KEY = 'maagi_pending_momo_payment_id'

// ---------------------------------------------------------------------------
// The global test setup (src/test/setup.ts) replaces window.localStorage with
// non-persistent vi.fn() stubs. Give it a real in-memory backing here so the
// modal's localStorage.setItem/getItem round-trips like it does in a browser.
// ---------------------------------------------------------------------------
function installFakeLocalStorage() {
  let store: Record<string, string> = {}
  Object.assign(window.localStorage, {
    getItem: (key: string) => (key in store ? store[key] : null),
    setItem: (key: string, value: string) => { store[key] = String(value) },
    removeItem: (key: string) => { delete store[key] },
    clear: () => { store = {} },
  })
}

// Headless UI's <Dialog> teleports its content to document.body, outside the
// mounted wrapper's own element tree — query the body directly.
function body() {
  return new DOMWrapper(document.body)
}

function mountModal(overrides: Record<string, unknown> = {}) {
  return mount(MobileMoneyPaymentModal, {
    attachTo: document.body,
    props: {
      visible: true,
      invoiceId: 'inv-1',
      invoiceNumber: 'INV-001',
      amount: 150000,
      currency: 'XOF',
      providers: ['mock_momo'],
      ...overrides,
    },
  })
}

function phoneInput() {
  return body().find('[data-testid="phone-input-number"]').element as HTMLInputElement
}

// PhoneInput shows the national part (the dial code lives in the picker),
// grouped with spaces; compare on digits only.
function shownDigits() {
  return phoneInput().value.replace(/\s/g, '')
}

describe('MobileMoneyPaymentModal', () => {
  beforeEach(() => {
    installFakeLocalStorage()
    mockInitiateMyPayment.mockReset()
    mockGetMyProfile.mockReset()
    mockUseAuthStore.mockReset()
    mockUseAuthStore.mockReturnValue({ user: { phone: '+221770000000' } })
    mockGetMyProfile.mockResolvedValue({ phone: '+221779999999' })
  })

  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('prefills the phone field from the authenticated user immediately on mount', async () => {
    // Never resolves within this test, so only the sync auth-store value applies.
    mockGetMyProfile.mockImplementation(() => new Promise(() => {}))
    mountModal()
    await flushPromises()
    expect(shownDigits()).toBe('770000000')
  })

  it('overrides the prefill with the renter profile phone once it loads', async () => {
    mountModal()
    await flushPromises()
    expect(shownDigits()).toBe('779999999')
  })

  it('does not clobber a phone number the renter already started typing', async () => {
    let resolveProfile!: (value: { phone: string }) => void
    mockGetMyProfile.mockImplementation(
      () => new Promise((resolve) => { resolveProfile = resolve })
    )
    mountModal()
    await flushPromises()

    await body().find('[data-testid="phone-input-number"]').setValue('+221701112233')
    resolveProfile({ phone: '+221779999999' })
    await flushPromises()

    expect(shownDigits()).toBe('701112233')
  })

  it('leaves the field blank (not "undefined") when neither source has a phone on file', async () => {
    mockUseAuthStore.mockReturnValue({ user: { phone: '' } })
    mockGetMyProfile.mockResolvedValue({ phone: '' })
    mountModal()
    await flushPromises()
    expect(phoneInput().value).toBe('')
  })

  it('is always editable — a prefilled value can be cleared and replaced', async () => {
    mountModal()
    await flushPromises()
    expect(shownDigits()).toBe('779999999')

    await body().find('[data-testid="phone-input-number"]').setValue('+221709998877')
    expect(shownDigits()).toBe('709998877')
  })

  it('emits "initiated" for a push-model provider with no redirect_url', async () => {
    mockInitiateMyPayment.mockResolvedValue({ id: 'pay-1', status: 'pending' })
    const wrapper = mountModal()
    await flushPromises()

    await body().find('[data-testid="phone-input-number"]').setValue('+221770000000')
    await body().find('form').trigger('submit')
    await flushPromises()

    expect(mockInitiateMyPayment).toHaveBeenCalledWith({
      provider: 'mock_momo',
      phone: '+221770000000',
      invoiceId: 'inv-1',
    })
    // Non-redirect case: the modal hands the result to the caller, which is
    // responsible for navigating to the status page (see RenterInvoicesView).
    expect(wrapper.emitted('initiated')).toBeTruthy()
    expect(wrapper.emitted('initiated')![0][0]).toEqual({ id: 'pay-1', status: 'pending' })
    expect(window.localStorage.getItem(PENDING_KEY)).toBeNull()
  })

  it('refuses to submit a number that is not valid for the chosen country', async () => {
    mockUseAuthStore.mockReturnValue({ user: { phone: '' } })
    mockGetMyProfile.mockResolvedValue({ phone: '' })
    mountModal()
    await flushPromises()

    await body().find('[data-testid="phone-input-number"]').setValue('123')
    await body().find('form').trigger('submit')
    await flushPromises()

    expect(mockInitiateMyPayment).not.toHaveBeenCalled()
    expect(body().text()).toContain('payments.mobileMoney.errors.phoneInvalid')
  })

  it('account mode: sends lease_id + the edited (partial) amount, not an invoice_id', async () => {
    mockInitiateMyPayment.mockResolvedValue({ id: 'pay-acct', status: 'pending' })
    const wrapper = mountModal({
      mode: 'account',
      leaseId: 'lease-1',
      invoiceId: undefined,
      invoiceNumber: undefined,
      amount: 600000, // statement balance (prefilled)
    })
    await flushPromises()

    // Renter edits the amount down to a partial payment.
    await body().find('#momo-amount').setValue('400000')
    await body().find('[data-testid="phone-input-number"]').setValue('+221770000000')
    await body().find('form').trigger('submit')
    await flushPromises()

    expect(mockInitiateMyPayment).toHaveBeenCalledWith({
      provider: 'mock_momo',
      phone: '+221770000000',
      leaseId: 'lease-1',
      amount: 400000,
    })
    expect(wrapper.emitted('initiated')).toBeTruthy()
  })

  it('stashes the payment id in localStorage before handing off to a redirect-model provider', async () => {
    mockInitiateMyPayment.mockResolvedValue({
      id: 'pay-2',
      status: 'pending',
      redirect_url: 'https://mock.local/webpayment/OM-approve-1',
    })
    const wrapper = mountModal()
    await flushPromises()

    await body().find('[data-testid="phone-input-number"]').setValue('+221770000000')
    // jsdom does not implement real navigation; the assignment to
    // window.location.href is expected to no-op/log rather than throw, and
    // happens after the localStorage write asserted below.
    await body().find('form').trigger('submit')
    await flushPromises()

    expect(window.localStorage.getItem(PENDING_KEY)).toBe('pay-2')
    // No in-app "initiated" event for the redirect case — the browser is
    // leaving the app for the provider's hosted checkout page and will
    // return via renter-payment-return (see RenterPaymentReturnView).
    expect(wrapper.emitted('initiated')).toBeFalsy()
  })

  describe('PI-SPI (request to pay)', () => {
    const SHID = '3fa85f64-5717-4562-b3fc-2c963f66afa6'

    it('asks for the PI-SPI alias instead of a phone number and sends payer_alias', async () => {
      mockInitiateMyPayment.mockResolvedValue({ id: 'pay-p', status: 'processing', provider: 'pispi' })
      const wrapper = mountModal({ providers: ['pispi'] })
      await flushPromises()

      expect(body().find('[data-testid="phone-input-number"]').exists()).toBe(false)
      await body().find('#momo-alias').setValue(SHID)
      await body().find('form').trigger('submit')
      await flushPromises()

      expect(mockInitiateMyPayment).toHaveBeenCalledWith({
        provider: 'pispi',
        payerAlias: SHID,
        invoiceId: 'inv-1',
      })
      // No redirect: the renter approves in their banking app; the caller polls.
      expect(wrapper.emitted('initiated')).toBeTruthy()
      // The alias is remembered for the next payment.
      expect(window.localStorage.getItem('maagi_pispi_alias')).toBe(SHID)
    })

    it('refuses an account number before calling the API', async () => {
      mountModal({ providers: ['pispi'] })
      await flushPromises()

      await body().find('#momo-alias').setValue('CI1010010100123456789012345')
      await body().find('form').trigger('submit')
      await flushPromises()

      expect(mockInitiateMyPayment).not.toHaveBeenCalled()
      expect(body().text()).toContain('payments.mobileMoney.errors.aliasInvalid')
    })

    it('localizes the code of a MAAGIApiError (what the API client really throws)', async () => {
      mockInitiateMyPayment.mockRejectedValue(Object.assign(new Error('raw'), { name: 'MAAGIApiError', status: 400, code: 'PISPI_ALIAS_INVALID' }))
      mountModal({ providers: ['pispi'] })
      await flushPromises()

      await body().find('#momo-alias').setValue(SHID)
      await body().find('form').trigger('submit')
      await flushPromises()

      expect(body().text()).toContain('Localized: alias not valid')
    })

    it('prefills the remembered alias', async () => {
      window.localStorage.setItem('maagi_pispi_alias', SHID)
      mountModal({ providers: ['pispi'] })
      await flushPromises()

      expect((body().find('#momo-alias').element as HTMLInputElement).value).toBe(SHID)
    })

    it('localizes a backend error code', async () => {
      mockInitiateMyPayment.mockRejectedValue({ response: { data: { code: 'PISPI_ALIAS_INVALID', message: 'raw' } } })
      mountModal({ providers: ['pispi'] })
      await flushPromises()

      await body().find('#momo-alias').setValue(SHID)
      await body().find('form').trigger('submit')
      await flushPromises()

      expect(body().text()).toContain('Localized: alias not valid')
      expect(body().text()).not.toContain('raw')
    })
  })
})
