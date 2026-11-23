/**
 * P5 — TransactionLegsModal.vue unit tests
 *
 * Covers:
 *   1. Renders 4-leg table from mock API response
 *   2. Renders empty state when no legs are returned
 *   3. Renders error state when API returns 404 / throws
 *   4. Modal is hidden (not rendered) when isOpen = false
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import TransactionLegsModal from '../TransactionLegsModal.vue'
import type { TransactionLegsData } from '@/types/account'

// ── Mock accountApi ──────────────────────────────────────────────────────────

const mockGetTransactionLegs = vi.fn<(txId: string) => Promise<TransactionLegsData>>()

vi.mock('@/services/accountApi', () => ({
  accountApi: {
    getTransactionLegs: (...args: any[]) => mockGetTransactionLegs(...args),
  },
}))

// ── Mock utilities ───────────────────────────────────────────────────────────

vi.mock('@/utils/currency', () => ({
  formatMoney: (m: { amount: number; currency: string }) =>
    `${m.currency} ${m.amount.toLocaleString()}`,
  getDefaultCurrency: () => 'XOF',
}))

vi.mock('@/utils/date', () => ({
  formatTimestamp: (iso: string) => iso.substring(0, 10),
}))

// ── i18n setup ───────────────────────────────────────────────────────────────

const messages = {
  en: {
    accounts: {
      actions: {
        dismiss: 'Dismiss',
        viewTransaction: 'View transaction',
      },
      transactionLegs: {
        title: 'Transaction detail',
        empty: 'No legs found for this transaction.',
        error: 'Failed to load transaction detail.',
        columns: {
          leg: 'Leg',
          account: 'Account',
          entryType: 'Type',
          amount: 'Amount',
          description: 'Description',
          occurredAt: 'Date',
        },
      },
      entryType: {
        renter: 'Renter',
        owner: 'Owner',
        agency: 'Agency',
        charge: 'Charge',
        payment: 'Payment',
        credit: 'Credit',
        debit: 'Debit',
      },
    },
  },
}

function makeI18n() {
  return createI18n({ legacy: false, locale: 'en', messages })
}

// ── Fixtures ─────────────────────────────────────────────────────────────────

const TX_ID = 'aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee'

function makeLeg(
  legIndex: number | null,
  accountType: string,
  entryType: string,
  amount: number,
  description: string,
): TransactionLegsData['legs'][number] {
  return {
    id: `leg-${legIndex ?? 'null'}-${entryType}`,
    legIndex,
    accountType,
    entryType,
    amount: { amount, currency: 'XOF' },
    description,
    occurredAt: '2026-05-01T10:00:00Z',
    metadata: undefined,
  }
}

const fourLegData: TransactionLegsData = {
  transactionId: TX_ID,
  totalCount: 4,
  legs: [
    makeLeg(0, 'renter', 'charge', 120000, 'Rent charge – May 2026'),
    makeLeg(1, 'renter', 'payment', -120000, 'Rent payment – May 2026'),
    makeLeg(2, 'owner', 'credit', -108000, 'Owner net credit – May 2026'),
    makeLeg(3, 'agency', 'credit', -12000, 'Commission – May 2026'),
  ],
}

// ── Helpers ───────────────────────────────────────────────────────────────────

function mountModal(props: { transactionId: string; isOpen: boolean }) {
  return mount(TransactionLegsModal, {
    props,
    global: { plugins: [makeI18n()] },
  })
}

// ── Tests ─────────────────────────────────────────────────────────────────────

describe('TransactionLegsModal', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders 4-leg table from mock API response', async () => {
    mockGetTransactionLegs.mockResolvedValueOnce(fourLegData)

    const wrapper = mountModal({ transactionId: TX_ID, isOpen: true })
    await flushPromises()

    // Title visible
    expect(wrapper.text()).toContain('Transaction detail')

    // All 4 rows present
    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(4)

    // Leg 0: renter charge
    expect(rows[0].text()).toContain('0')
    expect(rows[0].text()).toContain('Rent charge – May 2026')

    // Leg 3: agency commission
    expect(rows[3].text()).toContain('3')
    expect(rows[3].text()).toContain('Commission – May 2026')

    // tx ID shown in the mono line above the table
    expect(wrapper.text()).toContain(TX_ID)
  })

  it('renders empty state when API returns zero legs', async () => {
    mockGetTransactionLegs.mockResolvedValueOnce({
      transactionId: TX_ID,
      totalCount: 0,
      legs: [],
    })

    const wrapper = mountModal({ transactionId: TX_ID, isOpen: true })
    await flushPromises()

    expect(wrapper.text()).toContain('No legs found for this transaction.')
    expect(wrapper.find('table').exists()).toBe(false)
  })

  it('renders error state when API throws (404 or network error)', async () => {
    mockGetTransactionLegs.mockRejectedValueOnce(
      Object.assign(new Error('Not found'), { response: { status: 404, data: { code: 'transaction_not_found' } } })
    )

    const wrapper = mountModal({ transactionId: TX_ID, isOpen: true })
    await flushPromises()

    expect(wrapper.text()).toContain('Failed to load transaction detail.')
    expect(wrapper.find('table').exists()).toBe(false)
  })

  it('does not render modal content when isOpen is false', () => {
    const wrapper = mountModal({ transactionId: TX_ID, isOpen: false })

    // The outer div has v-if="isOpen" — the component should not be in the DOM.
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
    // API should never be called
    expect(mockGetTransactionLegs).not.toHaveBeenCalled()
  })

  it('emits close event when Dismiss button is clicked', async () => {
    mockGetTransactionLegs.mockResolvedValueOnce(fourLegData)

    const wrapper = mountModal({ transactionId: TX_ID, isOpen: true })
    await flushPromises()

    const dismissBtn = wrapper.findAll('button').find(b => b.text() === 'Dismiss')
    expect(dismissBtn).toBeTruthy()
    await dismissBtn!.trigger('click')

    expect(wrapper.emitted('close')).toBeTruthy()
  })
})
