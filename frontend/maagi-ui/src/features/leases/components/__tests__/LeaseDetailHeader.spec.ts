/**
 * LeaseDetailHeader — Wave 4 KPI tile tests.
 *
 * Covers:
 *   1. KPI tile renders when pendingClearanceCount > 0.
 *   2. KPI tile is hidden when count === 0.
 *   3. The count and total are derived from the payments prop.
 */

import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import type { RentPayment } from '@/types/payments'
import LeaseDetailHeader from '../LeaseDetailHeader.vue'

// ---------------------------------------------------------------------------
// Minimal i18n with the required Wave 4 keys
// ---------------------------------------------------------------------------

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      lease: {
        header: {
          kpi: {
            pending_clearance: {
              label: 'Pending clearance',
              body: '{n} payments · {total}',
            },
          },
        },
      },
    },
  },
})

// ---------------------------------------------------------------------------
// Fixture helpers
// ---------------------------------------------------------------------------

function makePayment(
  id: string,
  clearanceStatus: 'pending' | 'cleared' | 'reversed',
  amountDue = 100000
): RentPayment {
  return {
    id,
    lease_id: 'lease-1',
    amount_due: { amount: amountDue, currency: 'XOF' },
    amount_paid: { amount: 0, currency: 'XOF' },
    due_date: '2026-06-01',
    status: 'pending',
    late_fee_amount: { amount: 0, currency: 'XOF' },
    late_fee_applied: false,
    clearance_status: clearanceStatus,
  }
}

function mountHeader(payments: RentPayment[]) {
  return mount(LeaseDetailHeader, {
    props: { payments },
    global: { plugins: [i18n] },
  })
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

describe('LeaseDetailHeader — pending clearance KPI tile', () => {
  it('renders the KPI tile when pendingClearanceCount > 0', () => {
    const payments = [
      makePayment('p1', 'pending', 150000),
      makePayment('p2', 'cleared', 100000),
    ]
    const wrapper = mountHeader(payments)

    expect(wrapper.find('[data-testid="pending-clearance-kpi"]').exists()).toBe(true)
  })

  it('does NOT render the KPI tile when no pending payments', () => {
    const payments = [
      makePayment('p1', 'cleared', 100000),
      makePayment('p2', 'reversed', 50000),
    ]
    const wrapper = mountHeader(payments)

    expect(wrapper.find('[data-testid="pending-clearance-kpi"]').exists()).toBe(false)
  })

  it('is hidden when the payments array is empty', () => {
    const wrapper = mountHeader([])
    expect(wrapper.find('[data-testid="pending-clearance-kpi"]').exists()).toBe(false)
  })

  it('shows the correct count of pending payments', () => {
    const payments = [
      makePayment('p1', 'pending', 100000),
      makePayment('p2', 'pending', 200000),
      makePayment('p3', 'cleared', 50000),
    ]
    const wrapper = mountHeader(payments)

    const tile = wrapper.find('[data-testid="pending-clearance-kpi"]')
    expect(tile.exists()).toBe(true)
    // The body should contain the count "2"
    expect(tile.text()).toContain('2')
  })

  it('sums the amount_due of pending payments for the total', () => {
    const payments = [
      makePayment('p1', 'pending', 100000),
      makePayment('p2', 'pending', 200000),
    ]
    const wrapper = mountHeader(payments)

    // Both pending: total = 300 000 XOF
    const tile = wrapper.find('[data-testid="pending-clearance-kpi"]')
    expect(tile.text()).toContain('300')
  })
})
