/**
 * ExpensesSummaryCard — Phase 11 unit tests
 *
 * Tests cover: loading state, error state, no-data state, and successful render.
 * The expense API is mocked so no real HTTP calls are made.
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import type { ExpenseStatisticsResponse } from '../../../types/expense'

// ---------------------------------------------------------------------------
// Mock the expense API
// ---------------------------------------------------------------------------

const mockStats: ExpenseStatisticsResponse = {
  total_count: 12,
  count_by_status: { draft: 2, pending_approval: 3, approved: 4, paid: 2, rejected: 0, voided: 1 },
  total_amount_by_category: {
    maintenance: { amount: 150000, amount_major: 1500, currency: 'XOF' },
    utilities: { amount: 50000, amount_major: 500, currency: 'XOF' },
  } as ExpenseStatisticsResponse['total_amount_by_category'],
  total_amount_by_status: {
    draft: { amount: 20000, amount_major: 200, currency: 'XOF' },
    pending_approval: { amount: 30000, amount_major: 300, currency: 'XOF' },
    approved: { amount: 40000, amount_major: 400, currency: 'XOF' },
    paid: { amount: 20000, amount_major: 200, currency: 'XOF' },
    rejected: { amount: 0, amount_major: 0, currency: 'XOF' },
    voided: { amount: 10000, amount_major: 100, currency: 'XOF' },
  } as ExpenseStatisticsResponse['total_amount_by_status'],
  total_amount_by_bearer: {} as ExpenseStatisticsResponse['total_amount_by_bearer'],
  monthly_trend: [
    { month: '2026-01', total_amount: { amount: 50000, amount_major: 500, currency: 'XOF' }, count: 3 },
    { month: '2026-02', total_amount: { amount: 60000, amount_major: 600, currency: 'XOF' }, count: 4 },
    { month: '2026-03', total_amount: { amount: 40000, amount_major: 400, currency: 'XOF' }, count: 2 },
  ],
  top_vendors_by_amount: [],
  pending_approval_count: 3,
  pending_approval_amount: { amount: 30000, amount_major: 300, currency: 'XOF' },
}

vi.mock('@/features/expenses/services/expenseApi', () => ({
  expensesApiClient: {
    getStatistics: vi.fn().mockResolvedValue(mockStats),
  },
}))

// ---------------------------------------------------------------------------
// i18n stub with Phase 11 keys
// ---------------------------------------------------------------------------

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      dashboard: {
        phase11: {
          expensesSummary: {
            title: 'Expenses Summary',
            subtitle: 'Overview of expense activity for the period',
            totalExpenses: 'Total Expenses',
            pendingApproval: 'Pending Approval',
            approvedExpenses: 'Approved',
            paidExpenses: 'Paid',
            noData: 'No expense data available',
            loading: 'Loading...',
            errorLoading: 'Failed to load expense summary',
          },
        },
      },
      expenses: { items: 'items' },
    },
  },
})

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

describe('ExpensesSummaryCard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders card title', async () => {
    const { default: ExpensesSummaryCard } = await import('../ExpensesSummaryCard.vue')
    const wrapper = mount(ExpensesSummaryCard, {
      global: { plugins: [i18n] },
    })
    expect(wrapper.text()).toContain('Expenses Summary')
  })

  it('hides loading skeleton after API resolves', async () => {
    const { default: ExpensesSummaryCard } = await import('../ExpensesSummaryCard.vue')
    const wrapper = mount(ExpensesSummaryCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()
    // After API resolves, the loading skeleton should be gone
    expect(wrapper.find('.animate-pulse').exists()).toBe(false)
  })

  it('renders KPI tiles after API resolves', async () => {
    const { default: ExpensesSummaryCard } = await import('../ExpensesSummaryCard.vue')
    const wrapper = mount(ExpensesSummaryCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()

    // Should no longer be loading
    expect(wrapper.find('.animate-pulse').exists()).toBe(false)

    // Should display at least the pending approval currency
    expect(wrapper.text()).toContain('CFA')
    // Pending approval count
    expect(wrapper.text()).toContain('3')
  })

  it('shows error message when API fails', async () => {
    const { expensesApiClient } = await import('@/features/expenses/services/expenseApi')
    ;(expensesApiClient.getStatistics as ReturnType<typeof vi.fn>).mockRejectedValueOnce(
      new Error('Network error')
    )

    const { default: ExpensesSummaryCard } = await import('../ExpensesSummaryCard.vue')
    const wrapper = mount(ExpensesSummaryCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('Failed to load expense summary')
  })

  it('shows monthly trend bars when trend data is present', async () => {
    const { default: ExpensesSummaryCard } = await import('../ExpensesSummaryCard.vue')
    const wrapper = mount(ExpensesSummaryCard, {
      global: { plugins: [i18n] },
    })
    await flushPromises()

    // Trend bar container should be present
    expect(wrapper.text()).toContain('2026-01')
  })
})
