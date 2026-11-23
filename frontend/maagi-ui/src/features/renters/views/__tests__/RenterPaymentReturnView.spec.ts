import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const { mockReplace, routeQuery } = vi.hoisted(() => ({
  mockReplace: vi.fn(),
  routeQuery: { value: {} as Record<string, string> },
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ replace: mockReplace }),
  useRoute: () => ({ query: routeQuery.value }),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key }),
}))

import RenterPaymentReturnView from '../RenterPaymentReturnView.vue'

const PENDING_KEY = 'maagi_pending_momo_payment_id'

// ---------------------------------------------------------------------------
// The global test setup (src/test/setup.ts) replaces window.localStorage with
// non-persistent vi.fn() stubs. Give it a real in-memory backing here so the
// view's localStorage.getItem/removeItem round-trips like it does in a browser.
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

describe('RenterPaymentReturnView', () => {
  beforeEach(() => {
    installFakeLocalStorage()
    mockReplace.mockReset()
    routeQuery.value = {}
  })

  it('resumes on the status page for the pending payment and clears the stashed id', async () => {
    window.localStorage.setItem(PENDING_KEY, 'pay-123')

    mount(RenterPaymentReturnView)
    await flushPromises()

    expect(mockReplace).toHaveBeenCalledWith({
      name: 'renter-payment-status',
      params: { id: 'pay-123' },
    })
    expect(window.localStorage.getItem(PENDING_KEY)).toBeNull()
  })

  it('falls back to the invoices list when there is no pending payment on file', async () => {
    mount(RenterPaymentReturnView)
    await flushPromises()

    expect(mockReplace).toHaveBeenCalledWith({ name: 'renter-invoices' })
  })

  it('shows the cancelled message and does not poll when status=cancelled', async () => {
    routeQuery.value = { status: 'cancelled' }
    window.localStorage.setItem(PENDING_KEY, 'pay-123')

    const wrapper = mount(RenterPaymentReturnView)
    await flushPromises()

    // Must NOT forward to the status poller on cancel.
    expect(mockReplace).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('payments.mobileMoney.cancelledTitle')
    // Still clears the stashed id so a later real payment starts clean.
    expect(window.localStorage.getItem(PENDING_KEY)).toBeNull()
  })
})
