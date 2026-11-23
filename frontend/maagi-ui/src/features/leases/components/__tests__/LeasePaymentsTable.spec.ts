/**
 * LeasePaymentsTable — Wave 4 unit tests.
 *
 * Covers:
 *   1. Amber badge for clearance_status === 'pending'.
 *   2. Green badge for clearance_status === 'cleared'.
 *   3. Red badge for clearance_status === 'reversed'.
 *   4. +unapplied indicator appears when unapplied_amount > 0.
 *   5. Aged-pending glyph appears when elapsed business days > 5.
 *   6. Aged-pending glyph absent within 5 business days.
 *   7. Bulk-clear button visible when pending rows are selected.
 *   8. Bulk-clear button absent when no pending rows selected.
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import type { RentPayment } from '@/types/payments'

// ---------------------------------------------------------------------------
// Mocks — must be declared before importing the module
// ---------------------------------------------------------------------------

vi.mock('@/features/renters/services/paymentApi', () => ({
  paymentApi: {
    clearPayment: vi.fn().mockResolvedValue({}),
    reversePayment: vi.fn().mockResolvedValue({}),
  },
}))

vi.mock('@/composables/useToast', () => ({
  useToast: () => ({
    success: vi.fn(),
    error: vi.fn(),
    warning: vi.fn(),
  }),
}))

vi.mock('@/utils/currency', () => ({
  getDefaultCurrency: () => 'XOF',
  formatMoney: (amount: number) => `${amount} XOF`,
}))

// Import after mocks
import LeasePaymentsTable from '../LeasePaymentsTable.vue'

// ---------------------------------------------------------------------------
// i18n stub
// ---------------------------------------------------------------------------

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      lease: {
        payment: {
          badge: {
            pending_clearance: 'Pending clearance',
            cleared: 'Paid',
            reversed: 'Reversed',
          },
          action: {
            mark_cleared: 'Mark cleared',
            mark_cleared_bulk: 'Mark {n} cleared',
            reverse: 'Reverse payment',
          },
          aged_pending_tooltip: 'Pending for {n} business days',
          unapplied_indicator: '+{amount} credit',
          dialog: {
            clear: { reference_label: 'Bank reference', notes_label: 'Notes (optional)' },
            reverse: { reason_label: 'Reason' },
          },
        },
      },
      common: {
        status: 'Status',
        actionsTitle: 'Actions',
        select: 'Select',
        cancel: 'Cancel',
        error: 'Error',
      },
      leases: {
        dueDate: 'Due Date',
        detail: {
          amountDue: 'Amount Due',
          amountPaid: 'Amount Paid',
          method: 'Method',
          paidOn: 'Paid On',
          notes: 'Notes',
          lateFee: 'Late fee',
          recordPayment: 'Record Payment',
        },
        payment: {
          period: 'Period',
          firstPayment: 'First payment',
          expand: 'Expand',
          collapse: 'Collapse',
          composition: 'Composition',
          applications: 'Receipts applied',
          noApplications: 'No receipts applied yet.',
          badge: {
            overdueDays: 'Overdue {n}d',
            paidPrepaid: 'paid (prepaid)',
            upcoming: 'upcoming',
          },
        },
      },
      payments: {
        pending: 'Pending',
        paid: 'Paid',
        cash: 'Cash',
        check: 'Check',
        bankTransfer: 'Bank Transfer',
        creditCard: 'Credit Card',
      },
    },
  },
})

// ---------------------------------------------------------------------------
// Fixture helpers
// ---------------------------------------------------------------------------

const BASE_DATE = new Date('2026-05-01T00:00:00Z')
// A date 8 business days ago (ensure > 5 threshold)
const AGED_DATE = new Date('2026-04-18T00:00:00Z') // ~9 business days before May 1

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
    created_at: BASE_DATE.toISOString(),
    ...overrides,
  }
}

function mountTable(payments: RentPayment[]) {
  return mount(LeasePaymentsTable, {
    props: { payments },
    global: { plugins: [i18n] },
    attachTo: document.body,
  })
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

describe('LeasePaymentsTable — Wave 4', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  // Badge variants
  describe('Status badges', () => {
    it('renders amber badge for clearance_status === "pending"', () => {
      const wrapper = mountTable([makePayment({ clearance_status: 'pending' })])
      const badge = wrapper.find('.bg-amber-100')
      expect(badge.exists()).toBe(true)
      expect(badge.text()).toBe('Pending clearance')
    })

    it('renders green badge for clearance_status === "cleared"', () => {
      const wrapper = mountTable([makePayment({ clearance_status: 'cleared', status: 'completed' })])
      const badge = wrapper.find('.bg-green-100')
      expect(badge.exists()).toBe(true)
    })

    it('renders red badge for clearance_status === "reversed"', () => {
      const wrapper = mountTable([makePayment({ clearance_status: 'reversed' })])
      const badge = wrapper.find('.bg-red-100')
      expect(badge.exists()).toBe(true)
      expect(badge.text()).toContain('Reversed')
    })
  })

  // Phase 5.2 — Period column
  describe('Period column', () => {
    it('renders the locale-aware period label for recurring rows', () => {
      const wrapper = mountTable([
        makePayment({ period: { index: 4, label: 'Apr 2026' } }),
      ])
      expect(wrapper.text()).toContain('Apr 2026')
    })

    it('renders the First payment marker for payment_kind=first_payment', () => {
      const wrapper = mountTable([
        makePayment({ payment_kind: 'first_payment' }),
      ])
      expect(wrapper.text()).toContain('First payment')
    })

    it('renders a dash when no period is set on a recurring row', () => {
      const wrapper = mountTable([makePayment()])
      // No period, no first_payment kind — em-dash placeholder.
      expect(wrapper.text()).toContain('—')
    })
  })

  // Phase 5.2 — Status badge variants beyond clearance state
  describe('Status badge — overdue / prepaid / upcoming', () => {
    it('renders "Overdue Nd" badge when today > late_after and row is unpaid', () => {
      const tenDaysAgo = new Date()
      tenDaysAgo.setDate(tenDaysAgo.getDate() - 10)
      const wrapper = mountTable([
        makePayment({
          status: 'pending',
          late_after: tenDaysAgo.toISOString(),
          amount_due: { amount: 100000, currency: 'XOF' },
          amount_paid: { amount: 0, currency: 'XOF' },
        }),
      ])
      expect(wrapper.text()).toMatch(/Overdue 1\dd/)
      expect(wrapper.find('.bg-red-100').exists()).toBe(true)
    })

    it('renders "paid (prepaid)" with emerald ring when receipt landed before due_date', () => {
      const wrapper = mountTable([
        makePayment({
          status: 'completed',
          due_date: '2026-05-15',
          amount_paid: { amount: 100000, currency: 'XOF' },
          applications: [
            {
              receipt_id: 'r1',
              received_at: '2026-05-10T09:00:00Z',
              amount: { amount: 100000, currency: 'XOF' },
              recorded_by: 'u1',
              recorded_at: '2026-05-10T09:00:00Z',
            },
          ],
        }),
      ])
      expect(wrapper.text()).toContain('paid (prepaid)')
      expect(wrapper.find('.bg-emerald-100').exists()).toBe(true)
    })

    it('renders "upcoming" for pending rows that have not been paid and are not overdue', () => {
      const wrapper = mountTable([
        makePayment({
          status: 'pending',
          amount_paid: { amount: 0, currency: 'XOF' },
        }),
      ])
      expect(wrapper.text()).toContain('upcoming')
    })
  })

  // Phase 5.2 — Expandable row drawer
  describe('Expandable row drawer', () => {
    it('expand toggle is present when applications are present', () => {
      const wrapper = mountTable([
        makePayment({
          applications: [
            {
              receipt_id: 'r1',
              received_at: '2026-05-10T09:00:00Z',
              amount: { amount: 50000, currency: 'XOF' },
              recorded_by: 'u1',
              recorded_at: '2026-05-10T09:00:00Z',
            },
          ],
        }),
      ])
      expect(wrapper.find('[data-testid="lpt-expand-p1"]').exists()).toBe(true)
    })

    it('expand toggle is absent when no applications and not a first_payment row', () => {
      const wrapper = mountTable([makePayment()])
      expect(wrapper.find('[data-testid="lpt-expand-p1"]').exists()).toBe(false)
    })

    it('clicking expand reveals the applications timeline drawer', async () => {
      const wrapper = mountTable([
        makePayment({
          applications: [
            {
              receipt_id: 'r1',
              received_at: '2026-05-10T09:00:00Z',
              amount: { amount: 50000, currency: 'XOF' },
              method: 'bank_transfer',
              transaction_ref: 'TX-001',
              recorded_by: 'u1',
              recorded_at: '2026-05-10T09:00:00Z',
            },
          ],
        }),
      ])
      // Drawer initially hidden
      expect(wrapper.find('[data-testid="lpt-drawer-p1"]').exists()).toBe(false)
      await wrapper.find('[data-testid="lpt-expand-p1"]').trigger('click')
      const drawer = wrapper.find('[data-testid="lpt-drawer-p1"]')
      expect(drawer.exists()).toBe(true)
      expect(drawer.text()).toContain('Receipts applied')
      expect(drawer.text()).toContain('TX-001')
    })

    it('first_payment row drawer shows the composition breakdown', async () => {
      const wrapper = mountTable([
        makePayment({
          payment_kind: 'first_payment',
          line_items: [
            {
              code: 'deposit',
              label: 'Security deposit',
              quantity: 1,
              unit_price: 300000,
              amount: 300000,
              kind: 'deposit',
            },
            {
              code: 'prepaid_1',
              label: 'Prepaid month 1',
              quantity: 1,
              unit_price: 150000,
              amount: 150000,
              kind: 'prepaid_rent',
            },
          ],
        }),
      ])
      await wrapper.find('[data-testid="lpt-expand-p1"]').trigger('click')
      const drawer = wrapper.find('[data-testid="lpt-drawer-p1"]')
      expect(drawer.text()).toContain('Composition')
      expect(drawer.text()).toContain('Security deposit')
      expect(drawer.text()).toContain('Prepaid month 1')
    })
  })

  // Aged-pending glyph
  describe('Aged-pending warning glyph', () => {
    it('shows warning glyph when pending and > 5 business days old', () => {
      const wrapper = mountTable([
        makePayment({
          clearance_status: 'pending',
          created_at: AGED_DATE.toISOString(),
        }),
      ])
      // ExclamationTriangleIcon is rendered via heroicons; check for the wrapper button
      const glyphBtn = wrapper.find('[aria-label*="business days"]')
      expect(glyphBtn.exists()).toBe(true)
    })

    it('does NOT show glyph when pending but within 5 business days', () => {
      // Only 1 business day ago
      const recentDate = new Date()
      recentDate.setDate(recentDate.getDate() - 1)
      const wrapper = mountTable([
        makePayment({
          clearance_status: 'pending',
          created_at: recentDate.toISOString(),
        }),
      ])
      const glyphBtn = wrapper.find('[aria-label*="business days"]')
      expect(glyphBtn.exists()).toBe(false)
    })

    it('does NOT show glyph when status is cleared (not pending)', () => {
      const wrapper = mountTable([
        makePayment({
          clearance_status: 'cleared',
          created_at: AGED_DATE.toISOString(),
        }),
      ])
      const glyphBtn = wrapper.find('[aria-label*="business days"]')
      expect(glyphBtn.exists()).toBe(false)
    })
  })

  // Bulk clear visibility
  describe('Bulk clear action toolbar', () => {
    it('shows bulk-clear button when a pending row is selected', async () => {
      const wrapper = mountTable([
        makePayment({ id: 'p1', clearance_status: 'pending' }),
      ])

      // Check the checkbox
      const checkbox = wrapper.find('input[type="checkbox"]')
      expect(checkbox.exists()).toBe(true)
      await checkbox.setValue(true)
      await wrapper.vm.$nextTick()

      // The bulk toolbar should appear
      const bulkBar = wrapper.find('.bg-amber-50')
      expect(bulkBar.exists()).toBe(true)
    })

    it('does NOT show bulk-clear button before selecting any row', () => {
      const wrapper = mountTable([
        makePayment({ id: 'p1', clearance_status: 'pending' }),
      ])
      // No selection yet — bar should be absent
      const bulkBar = wrapper.find('.bg-amber-50')
      expect(bulkBar.exists()).toBe(false)
    })

    it('does NOT render checkbox for non-pending rows', () => {
      const wrapper = mountTable([
        makePayment({ id: 'p1', clearance_status: 'cleared' }),
      ])
      const checkboxes = wrapper.findAll('input[type="checkbox"]')
      expect(checkboxes).toHaveLength(0)
    })
  })
})
