import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { defineComponent, h } from 'vue'
import { mount } from '@vue/test-utils'
import { usePaymentPolling } from '../usePaymentPolling'

vi.mock('../../services/paymentApi', () => ({
  default: {
    getMyPayment: vi.fn(),
  },
}))

// usePaymentPolling calls onBeforeUnmount, so it needs an active component
// instance — mount a trivial host component that exposes the composable's
// return value on the instance for assertions.
function mountPolling(paymentId: string, options?: Parameters<typeof usePaymentPolling>[1]) {
  let exposed: ReturnType<typeof usePaymentPolling>
  const Host = defineComponent({
    setup() {
      exposed = usePaymentPolling(paymentId, options)
      return () => h('div')
    },
  })
  const wrapper = mount(Host)
  return { wrapper, get state() { return exposed } }
}

function payment(overrides: Record<string, unknown> = {}) {
  return {
    id: 'pay-1',
    payment_reference: 'REF-1',
    status: 'pending',
    amount: 500000,
    currency: 'XOF',
    provider: 'wave',
    ...overrides,
  }
}

describe('usePaymentPolling', () => {
  let paymentApiMock: { getMyPayment: ReturnType<typeof vi.fn> }

  beforeEach(async () => {
    vi.useFakeTimers()
    vi.clearAllMocks()
    paymentApiMock = (await import('../../services/paymentApi')).default as unknown as {
      getMyPayment: ReturnType<typeof vi.fn>
    }
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('fetches immediately on start()', async () => {
    paymentApiMock.getMyPayment.mockResolvedValue(payment({ status: 'pending' }))
    const { state } = mountPolling('pay-1')

    await state.start()

    expect(paymentApiMock.getMyPayment).toHaveBeenCalledWith('pay-1')
    expect(state.payment.value?.status).toBe('pending')
    expect(state.isPolling.value).toBe(true)
  })

  it('keeps polling at the configured interval while status is non-terminal', async () => {
    paymentApiMock.getMyPayment.mockResolvedValue(payment({ status: 'processing' }))
    const { state } = mountPolling('pay-1', { intervalMs: 2500, timeoutMs: 120000 })

    await state.start()
    expect(paymentApiMock.getMyPayment).toHaveBeenCalledTimes(1)

    await vi.advanceTimersByTimeAsync(2500)
    expect(paymentApiMock.getMyPayment).toHaveBeenCalledTimes(2)

    await vi.advanceTimersByTimeAsync(2500)
    expect(paymentApiMock.getMyPayment).toHaveBeenCalledTimes(3)
  })

  it('stops polling once a terminal status (completed) is reached', async () => {
    paymentApiMock.getMyPayment
      .mockResolvedValueOnce(payment({ status: 'processing' }))
      .mockResolvedValueOnce(payment({ status: 'completed' }))
    const { state } = mountPolling('pay-1', { intervalMs: 1000, timeoutMs: 120000 })

    await state.start()
    await vi.advanceTimersByTimeAsync(1000)

    expect(state.payment.value?.status).toBe('completed')
    expect(state.isPolling.value).toBe(false)

    const callsAtCompletion = paymentApiMock.getMyPayment.mock.calls.length
    await vi.advanceTimersByTimeAsync(5000)
    expect(paymentApiMock.getMyPayment).toHaveBeenCalledTimes(callsAtCompletion)
  })

  it.each(['failed', 'cancelled', 'expired'])('stops polling on terminal status %s', async (status) => {
    paymentApiMock.getMyPayment.mockResolvedValue(payment({ status }))
    const { state } = mountPolling('pay-1')

    await state.start()

    expect(state.isPolling.value).toBe(false)
    expect(state.payment.value?.status).toBe(status)
  })

  it('marks timedOut and stops after the timeout elapses without a terminal status', async () => {
    paymentApiMock.getMyPayment.mockResolvedValue(payment({ status: 'pending' }))
    const { state } = mountPolling('pay-1', { intervalMs: 1000, timeoutMs: 3000 })

    await state.start()
    await vi.advanceTimersByTimeAsync(1000)
    await vi.advanceTimersByTimeAsync(1000)
    // Third tick lands exactly at timeoutMs (3000ms) — trips timedOut + stop.
    await vi.advanceTimersByTimeAsync(1000)

    expect(state.timedOut.value).toBe(true)
    expect(state.isPolling.value).toBe(false)
  })

  it('keeps polling through a transient error and surfaces the message', async () => {
    paymentApiMock.getMyPayment
      .mockRejectedValueOnce(new Error('network blip'))
      .mockResolvedValueOnce(payment({ status: 'completed' }))
    const { state } = mountPolling('pay-1', { intervalMs: 1000, timeoutMs: 120000 })

    await state.start()
    expect(state.error.value).toBe('network blip')
    expect(state.isPolling.value).toBe(true)

    await vi.advanceTimersByTimeAsync(1000)
    expect(state.payment.value?.status).toBe('completed')
    expect(state.isPolling.value).toBe(false)
  })

  it('checkNow() re-starts polling after a timeout', async () => {
    paymentApiMock.getMyPayment.mockResolvedValue(payment({ status: 'pending' }))
    const { state } = mountPolling('pay-1', { intervalMs: 1000, timeoutMs: 1000 })

    await state.start()
    await vi.advanceTimersByTimeAsync(1000)
    expect(state.timedOut.value).toBe(true)
    expect(state.isPolling.value).toBe(false)

    paymentApiMock.getMyPayment.mockResolvedValue(payment({ status: 'completed' }))
    await state.checkNow()

    expect(state.payment.value?.status).toBe('completed')
  })
})
