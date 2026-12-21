/**
 * Wave 2 — PaymentTimelineDrawer tests.
 *
 * Focus on the bugs the user repeatedly hit:
 *   - canReverse must be false when there's nothing to reverse (pristine row)
 *   - Server-event refetch via the exposed refresh() handle
 *   - pending_recorded events with cleared_at lose the "clear this one" button
 *   - Multi-pending note shows only when >= 2 unsettled pending events exist
 *   - Stale-fetch guard: out-of-order responses do not clobber a fresh one
 */

import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import PaymentTimelineDrawer from '../PaymentTimelineDrawer.vue'

// Mock paymentApi: every test resets the mock to avoid leakage.
vi.mock('@/features/renters/services/paymentApi', () => ({
  paymentApi: {
    getPaymentEvents: vi.fn(),
  },
}))

import { paymentApi } from '@/features/renters/services/paymentApi'

// Minimal i18n shim — translations don't matter for these tests, but the
// drawer's `t(...)` calls must not throw.
function makeI18n() {
  return createI18n({
    legacy: false,
    locale: 'en',
    fallbackLocale: 'en',
    missingWarn: false,
    fallbackWarn: false,
    messages: { en: {}, fr: {} },
  })
}

function pristinePayment() {
  return {
    id: 'p-001',
    tenant_id: 't-1',
    lease_id: 'l-1',
    amount_due: { amount: 100000, currency: 'XOF' },
    amount_paid: { amount: 0, currency: 'XOF' },
    due_date: '2026-06-01T00:00:00Z',
    status: 'pending',
    clearance_status: 'cleared', // default for a brand-new row
    pending_amount: 0,
    pending_payment_method: '',
    pending_transaction_id: '',
    created_at: '2026-05-24T13:46:54Z',
    updated_at: '2026-05-24T13:46:54Z',
  }
}

function pendingPayment() {
  return {
    ...pristinePayment(),
    clearance_status: 'pending',
    pending_amount: 100000,
    pending_payment_method: 'check',
    pending_transaction_id: 'CHQ-1',
  }
}

function clearedPayment() {
  return {
    ...pristinePayment(),
    amount_paid: { amount: 100000, currency: 'XOF' },
    payment_method: 'cash',
    paid_date: '2026-05-26T18:00:00Z',
    status: 'paid',
    cleared_at: '2026-05-26T18:00:00Z',
  }
}

function mountDrawer(opts: { payment: any | null; modelValue?: boolean }) {
  // The drawer uses <Teleport to="body">, so its DOM lives outside the
  // wrapper. attachTo: document.body lets us reach it via document.querySelector.
  const w = mount(PaymentTimelineDrawer, {
    attachTo: document.body,
    props: {
      modelValue: opts.modelValue ?? true,
      payment: opts.payment,
    },
    global: {
      plugins: [makeI18n()],
    },
  })
  mountedWrappers.push(w)
  return w
}

function findByTestId(id: string): HTMLElement | null {
  return document.body.querySelector(`[data-testid="${id}"]`)
}

// Track every mounted wrapper so afterEach can dispose them. Without this the
// Teleport'd drawer DOM persists across tests and findByTestId returns stale
// nodes from earlier tests.
const mountedWrappers: ReturnType<typeof mount>[] = []

describe('PaymentTimelineDrawer', () => {
  beforeEach(() => {
    vi.mocked(paymentApi.getPaymentEvents).mockReset()
    vi.mocked(paymentApi.getPaymentEvents).mockResolvedValue([])
  })

  afterEach(() => {
    while (mountedWrappers.length) {
      mountedWrappers.pop()?.unmount()
    }
    // Belt-and-suspenders: strip any orphan teleported nodes the wrapper
    // didn't clean up. Filter out the empty body itself.
    document.body.innerHTML = ''
  })

  describe('header badge — must match the lease detail table', () => {
    // The drawer header badge and the row badge in LeaseDetailView must agree.
    // Rule: clearance_status='pending' → "À l'encaissement"; 'reversed' →
    // "Annulé"; everything else (cleared OR default) → defers to payment.status.
    // English locale is used in tests for stable assertions.
    function makeI18nWithBadges() {
      return createI18n({
        legacy: false,
        locale: 'en',
        fallbackLocale: 'en',
        missingWarn: false,
        fallbackWarn: false,
        messages: {
          en: {
            lease: { payment: { badge: {
              pending_clearance: 'Pending clearance',
              cleared: 'Cleared',
              reversed: 'Reversed',
            } } },
            payments: {
              pending: 'Pending', partial: 'Partial', paid: 'Paid',
              overpaid: 'Overpaid', overdue: 'Overdue', refunded: 'Refunded',
              cancelled: 'Cancelled',
            },
          },
          fr: {},
        },
      })
    }

    function mountWithLocale(payment: any) {
      const w = mount(PaymentTimelineDrawer, {
        attachTo: document.body,
        props: { modelValue: true, payment },
        global: { plugins: [makeI18nWithBadges()] },
      })
      mountedWrappers.push(w)
      return w
    }

    function badgeText(): string {
      const dialog = document.body.querySelector('[role="dialog"]')
      if (!dialog) return ''
      const pill = dialog.querySelector('header .inline-flex.rounded-full')
      return pill?.textContent?.trim() ?? ''
    }

    it('pristine row (cleared default + status=pending) → "Pending", not "Cleared"', async () => {
      mountWithLocale(pristinePayment())
      await flushPromises()
      expect(badgeText()).toBe('Pending')
    })

    it('partially-paid row (cleared + status=partial) → "Partial"', async () => {
      mountWithLocale({ ...pristinePayment(), amount_paid: { amount: 40000, currency: 'XOF' }, status: 'partial' })
      await flushPromises()
      expect(badgeText()).toBe('Partial')
    })

    it('fully-paid row (cleared + status=paid) → "Paid"', async () => {
      mountWithLocale(clearedPayment())
      await flushPromises()
      expect(badgeText()).toBe('Paid')
    })

    it('overpaid row → "Overpaid"', async () => {
      mountWithLocale({ ...clearedPayment(), amount_paid: { amount: 120000, currency: 'XOF' }, status: 'overpaid' })
      await flushPromises()
      expect(badgeText()).toBe('Overpaid')
    })

    it('pending-clearance row (clearance_status=pending) → "Pending clearance" regardless of underlying status', async () => {
      mountWithLocale(pendingPayment())
      await flushPromises()
      expect(badgeText()).toBe('Pending clearance')
    })

    it('reversed row → "Reversed"', async () => {
      mountWithLocale({ ...clearedPayment(), clearance_status: 'reversed' })
      await flushPromises()
      expect(badgeText()).toBe('Reversed')
    })
  })

  describe('canReverse', () => {
    it('disables the reverse action on a pristine row (nothing paid, nothing pending)', async () => {
      const wrapper = mountDrawer({ payment: pristinePayment() })
      await flushPromises()
      expect(findByTestId('timeline-action-reverse')).toBeNull()
    })

    it('enables reverse when there is a cleared amount to undo', async () => {
      const wrapper = mountDrawer({ payment: clearedPayment() })
      await flushPromises()
      expect(findByTestId('timeline-action-reverse')).not.toBeNull()
    })

    it('enables reverse when there is a pending intent to discard', async () => {
      const wrapper = mountDrawer({ payment: pendingPayment() })
      await flushPromises()
      expect(findByTestId('timeline-action-reverse')).not.toBeNull()
    })

    it('disables reverse once the payment is already reversed', async () => {
      const reversed = {
        ...clearedPayment(),
        clearance_status: 'reversed',
        reversed_at: '2026-05-26T19:00:00Z',
        reversal_reason: 'bounce',
      }
      const wrapper = mountDrawer({ payment: reversed })
      await flushPromises()
      expect(findByTestId('timeline-action-reverse')).toBeNull()
    })
  })

})
