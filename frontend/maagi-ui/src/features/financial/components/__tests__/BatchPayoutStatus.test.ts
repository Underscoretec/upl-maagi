import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import BatchPayoutStatus from '../BatchPayoutStatus.vue'
import type { PaymentBatchDetail } from '@/types/ownerFinancial'

// Mock the ownerPaymentService
const mockGetDetail = vi.fn()
const mockRetryFailed = vi.fn()

vi.mock('@/services/ownerPaymentService', () => ({
  default: {
    getPaymentBatchDetail: (...args: unknown[]) => mockGetDetail(...args),
    retryFailedBatchRows: (...args: unknown[]) => mockRetryFailed(...args),
  },
}))

vi.mock('@/utils/currency', () => ({
  formatMoney: vi.fn((m) => `${m.amount} ${m.currency}`),
}))

// P7 zero-value defaults shared across fixtures
const p7Defaults = {
  auto_deliver_statements: false,
  statements_generated: 0,
  statements_delivered: 0,
} as const

// Batch in "running" state with 3 queued rows
const runningBatch: PaymentBatchDetail = {
  id: 'batch-1',
  status: 'running',
  created_at: '2026-05-22T00:00:00Z',
  total_rows: 3,
  succeeded_rows: 1,
  failed_rows: 0,
  rows: [
    { owner_id: 'o1', owner_name: 'Alice', state: 'succeeded', amount: { amount: 100000, currency: 'XOF' } },
    { owner_id: 'o2', owner_name: 'Bob', state: 'running' },
    { owner_id: 'o3', owner_name: 'Carol', state: 'queued' },
  ],
  ...p7Defaults,
}

// Batch completed with 2 failed rows
const completedWithFailures: PaymentBatchDetail = {
  id: 'batch-1',
  status: 'completed',
  created_at: '2026-05-22T00:00:00Z',
  total_rows: 3,
  succeeded_rows: 1,
  failed_rows: 2,
  rows: [
    { owner_id: 'o1', owner_name: 'Alice', state: 'succeeded', amount: { amount: 100000, currency: 'XOF' } },
    { owner_id: 'o2', owner_name: 'Bob', state: 'failed', error_code: 'insufficient_funds' },
    { owner_id: 'o3', owner_name: 'Carol', state: 'failed', error_code: 'account_not_found' },
  ],
  ...p7Defaults,
}

// Batch fully completed
const completedBatch: PaymentBatchDetail = {
  ...runningBatch,
  status: 'completed',
  succeeded_rows: 3,
  failed_rows: 0,
  rows: [
    { owner_id: 'o1', owner_name: 'Alice', state: 'succeeded', amount: { amount: 100000, currency: 'XOF' } },
    { owner_id: 'o2', owner_name: 'Bob', state: 'succeeded', amount: { amount: 80000, currency: 'XOF' } },
    { owner_id: 'o3', owner_name: 'Carol', state: 'succeeded', amount: { amount: 60000, currency: 'XOF' } },
  ],
}

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      paymentCenter: {
        batch: {
          runStatus: 'Batch status',
          runStatusProgress: '{done} of {total} processed',
          columnOwner: 'Owner',
          columnAmount: 'Amount',
          statusQueued: 'Queued',
          statusRunning: 'Running',
          statusSucceeded: 'Succeeded',
          statusFailed: 'Failed',
          progressLabel: 'Progress',
          retryFailed: 'Retry failed rows',
          retryFailedConfirm: 'Retry failed payouts',
          retryFailedTooltip: 'Re-run failed rows',
          errorLoading: 'Failed to load batch status',
        },
      },
      common: { status: 'Status', close: 'Close' },
    },
  },
})

function makeWrapper(batchId = 'batch-1') {
  return mount(BatchPayoutStatus, {
    global: { plugins: [i18n] },
    props: { batchId },
  })
}

beforeEach(() => {
  vi.useFakeTimers()
  mockGetDetail.mockReset()
  mockRetryFailed.mockReset()
})

afterEach(() => {
  vi.useRealTimers()
})

describe('BatchPayoutStatus', () => {
  it('renders loading state before first fetch', async () => {
    // Never resolve so we stay in loading
    mockGetDetail.mockReturnValue(new Promise(() => {}))
    const wrapper = makeWrapper()
    expect(wrapper.find('[data-testid="status-loading"]').exists()).toBe(true)
  })

  it('renders batch rows after fetch', async () => {
    mockGetDetail.mockResolvedValue(runningBatch)
    const wrapper = makeWrapper()
    await flushPromises()

    const rows = wrapper.findAll('[data-testid="status-row"]')
    expect(rows).toHaveLength(3)
    expect(rows[0].text()).toContain('Alice')
    expect(rows[1].text()).toContain('Bob')
  })

  it('renders status badge for each row state', async () => {
    mockGetDetail.mockResolvedValue(runningBatch)
    const wrapper = makeWrapper()
    await flushPromises()

    expect(wrapper.find('[data-testid="row-state-succeeded"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="row-state-running"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="row-state-queued"]').exists()).toBe(true)
  })

  it('shows retry section when batch has failed rows', async () => {
    mockGetDetail.mockResolvedValue(completedWithFailures)
    const wrapper = makeWrapper()
    await flushPromises()

    expect(wrapper.find('[data-testid="retry-section"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="retry-btn"]').exists()).toBe(true)
  })

  it('does not show retry section when no failures', async () => {
    mockGetDetail.mockResolvedValue(completedBatch)
    const wrapper = makeWrapper()
    await flushPromises()

    expect(wrapper.find('[data-testid="retry-section"]').exists()).toBe(false)
  })

  it('calls retryFailedBatchRows and re-fetches on retry click', async () => {
    mockGetDetail.mockResolvedValue(completedWithFailures)
    mockRetryFailed.mockResolvedValue({ retried_count: 2, batch_id: 'batch-1' })

    const wrapper = makeWrapper()
    await flushPromises()

    // Now set up re-fetch to return updated state
    mockGetDetail.mockResolvedValue({ ...completedWithFailures, status: 'running', failed_rows: 0 })

    await wrapper.get('[data-testid="retry-btn"]').trigger('click')
    await flushPromises()

    expect(mockRetryFailed).toHaveBeenCalledWith('batch-1')
    expect(mockGetDetail).toHaveBeenCalledTimes(2)
  })

  it('stops polling when batch reaches terminal completed state', async () => {
    // First fetch → running, second fetch → completed (terminal)
    mockGetDetail
      .mockResolvedValueOnce(runningBatch)
      .mockResolvedValueOnce(completedBatch)

    const wrapper = makeWrapper()
    await flushPromises()
    expect(mockGetDetail).toHaveBeenCalledTimes(1)

    // Advance timer to trigger first poll
    await vi.advanceTimersByTimeAsync(3000)
    await flushPromises()
    expect(mockGetDetail).toHaveBeenCalledTimes(2)

    // No more polls expected after completed
    await vi.advanceTimersByTimeAsync(6000)
    await flushPromises()
    expect(mockGetDetail).toHaveBeenCalledTimes(2)
  })

  it('shows error state when fetch fails', async () => {
    mockGetDetail.mockRejectedValue(new Error('network error'))
    const wrapper = makeWrapper()
    await flushPromises()

    expect(wrapper.find('[data-testid="status-error"]').exists()).toBe(true)
  })

  it('shows progress bar and text', async () => {
    mockGetDetail.mockResolvedValue(runningBatch)
    const wrapper = makeWrapper()
    await flushPromises()

    const bar = wrapper.find('[data-testid="progress-bar"]')
    expect(bar.exists()).toBe(true)
    const progressText = wrapper.find('[data-testid="progress-text"]')
    expect(progressText.text()).toContain('1 of 3 processed')
  })

  it('renders error codes on failed rows', async () => {
    mockGetDetail.mockResolvedValue(completedWithFailures)
    const wrapper = makeWrapper()
    await flushPromises()

    expect(wrapper.text()).toContain('insufficient_funds')
  })
})
