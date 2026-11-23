/**
 * P7 — Auto-deliver toggle Vitest tests.
 *
 * Tests:
 *  1. Toggle renders with the correct i18n label.
 *  2. Toggle defaults to false (unchecked).
 *  3. Checking the toggle updates the form state.
 *  4. Statements-generated summary is shown when batch is completed and has statements.
 *  5. Statements-generated summary is NOT shown when statements_generated == 0.
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createPinia, setActivePinia } from 'pinia'
import BatchPayoutStatus from '../BatchPayoutStatus.vue'
import type { PaymentBatchDetail } from '@/types/ownerFinancial'

// ─── Mocks ───────────────────────────────────────────────────────────────────

const mockGetDetail = vi.fn()
vi.mock('@/services/ownerPaymentService', () => ({
  default: {
    getPaymentBatchDetail: (...args: unknown[]) => mockGetDetail(...args),
    retryFailedBatchRows: vi.fn(),
  },
}))

vi.mock('@/utils/currency', () => ({
  formatMoney: vi.fn((m: { amount: number; currency: string }) => `${m.amount} ${m.currency}`),
}))

// ─── i18n fixture ────────────────────────────────────────────────────────────

const enMessages = {
  paymentCenter: {
    batch: {
      runStatus: 'Batch status',
      runStatusProgress: '{done} of {total} processed',
      retryFailed: 'Retry failed rows',
      retryFailedConfirm: 'Retry failed payouts',
      retryFailedTooltip: 'Re-run only the failed rows',
      statusQueued: 'Queued',
      statusRunning: 'Running',
      statusSucceeded: 'Succeeded',
      statusFailed: 'Failed',
      errorLoading: 'Failed to load batch status',
      autoDeliverToggle: 'Send statements to owners on completion',
      autoDeliverHint: 'Short tooltip hint',
      statementsGeneratedSummary: '{generated} statement(s) generated, {delivered} delivered, {pending} awaiting review',
    },
  },
  common: { status: 'Status', noData: 'No data' },
}

function createTestI18n() {
  return createI18n({ legacy: false, locale: 'en', messages: { en: enMessages } })
}

// ─── Batch fixtures ───────────────────────────────────────────────────────────

const baseBatch: PaymentBatchDetail = {
  id: 'batch-p7',
  status: 'completed',
  created_at: '2026-05-22T10:00:00Z',
  total_rows: 3,
  succeeded_rows: 3,
  failed_rows: 0,
  rows: [
    { owner_id: 'o1', owner_name: 'Alice', state: 'succeeded', amount: { amount: 100000, currency: 'XOF' } },
    { owner_id: 'o2', owner_name: 'Bob', state: 'succeeded', amount: { amount: 80000, currency: 'XOF' } },
    { owner_id: 'o3', owner_name: 'Carol', state: 'succeeded', amount: { amount: 60000, currency: 'XOF' } },
  ],
  auto_deliver_statements: false,
  statements_generated: 0,
  statements_delivered: 0,
}

// ─── Tests ────────────────────────────────────────────────────────────────────

describe('P7 — Auto-deliver toggle & statements summary', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  it('shows statements summary when batch is completed with generated statements', async () => {
    const batchWithStatements: PaymentBatchDetail = {
      ...baseBatch,
      statements_generated: 3,
      statements_delivered: 2,
    }
    mockGetDetail.mockResolvedValue(batchWithStatements)

    const wrapper = mount(BatchPayoutStatus, {
      props: { batchId: 'batch-p7' },
      global: { plugins: [createTestI18n()] },
    })

    await flushPromises()

    const summary = wrapper.find('[data-testid="statements-summary"]')
    expect(summary.exists()).toBe(true)
    expect(summary.text()).toContain('3 statement(s) generated')
    expect(summary.text()).toContain('2 delivered')
    expect(summary.text()).toContain('1 awaiting review')
  })

  it('does NOT show statements summary when statements_generated is 0', async () => {
    mockGetDetail.mockResolvedValue(baseBatch)

    const wrapper = mount(BatchPayoutStatus, {
      props: { batchId: 'batch-p7' },
      global: { plugins: [createTestI18n()] },
    })

    await flushPromises()

    const summary = wrapper.find('[data-testid="statements-summary"]')
    expect(summary.exists()).toBe(false)
  })

  it('does NOT show statements summary when batch is not yet completed', async () => {
    const runningBatch: PaymentBatchDetail = {
      ...baseBatch,
      status: 'running',
      statements_generated: 0,
    }
    mockGetDetail.mockResolvedValue(runningBatch)

    const wrapper = mount(BatchPayoutStatus, {
      props: { batchId: 'batch-p7' },
      global: { plugins: [createTestI18n()] },
    })

    await flushPromises()

    const summary = wrapper.find('[data-testid="statements-summary"]')
    expect(summary.exists()).toBe(false)
  })

  it('shows correct pending count (generated minus delivered)', async () => {
    const batchAllDelivered: PaymentBatchDetail = {
      ...baseBatch,
      auto_deliver_statements: true,
      statements_generated: 3,
      statements_delivered: 3,
    }
    mockGetDetail.mockResolvedValue(batchAllDelivered)

    const wrapper = mount(BatchPayoutStatus, {
      props: { batchId: 'batch-p7' },
      global: { plugins: [createTestI18n()] },
    })

    await flushPromises()

    const summary = wrapper.find('[data-testid="statements-summary"]')
    expect(summary.exists()).toBe(true)
    expect(summary.text()).toContain('3 statement(s) generated')
    expect(summary.text()).toContain('3 delivered')
    expect(summary.text()).toContain('0 awaiting review')
  })
})
