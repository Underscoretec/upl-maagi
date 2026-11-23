/**
 * Polls GET /payments/me/:id until the payment reaches a terminal status
 * (completed | failed | cancelled | expired) or a timeout elapses.
 *
 * Extracted from the status view so the state machine can be unit-tested
 * without mounting a full component + fake DOM timers indirectly.
 */
import { ref, unref, onBeforeUnmount, type Ref } from 'vue'
import paymentApi from '../services/paymentApi'
import { TERMINAL_PAYMENT_STATUSES, type PaymentResponse } from '@/types/payments'

export interface UsePaymentPollingOptions {
  /** Delay between polls, in ms. Default 2500 (~2.5s). */
  intervalMs?: number
  /** Total time to keep polling before giving up, in ms. Default 120000 (2 min). */
  timeoutMs?: number
}

export function usePaymentPolling(
  paymentId: Ref<string> | string,
  options: UsePaymentPollingOptions = {}
) {
  const intervalMs = options.intervalMs ?? 2500
  const timeoutMs = options.timeoutMs ?? 120000

  const payment = ref<PaymentResponse | null>(null)
  const isPolling = ref(false)
  const timedOut = ref(false)
  const error = ref<string | null>(null)

  let timer: ReturnType<typeof setInterval> | null = null
  let startedAt = 0

  function isTerminal(status: string | undefined): boolean {
    return !!status && (TERMINAL_PAYMENT_STATUSES as readonly string[]).includes(status)
  }

  function stop(): void {
    if (timer !== null) {
      clearInterval(timer)
      timer = null
    }
    isPolling.value = false
  }

  async function tick(): Promise<void> {
    const id = unref(paymentId)
    try {
      const result = await paymentApi.getMyPayment(id)
      payment.value = result
      error.value = null
      if (isTerminal(result?.status)) {
        stop()
        return
      }
    } catch (err: unknown) {
      // Transient network errors don't stop polling — surface the message
      // but keep trying until the timeout.
      error.value = err instanceof Error ? err.message : 'Failed to check payment status'
    }

    if (isPolling.value && Date.now() - startedAt >= timeoutMs) {
      timedOut.value = true
      stop()
    }
  }

  async function start(): Promise<void> {
    if (isPolling.value) return
    isPolling.value = true
    timedOut.value = false
    startedAt = Date.now()

    await tick()

    if (isPolling.value) {
      timer = setInterval(tick, intervalMs)
    }
  }

  /** Manually re-check once (used by the "check again" action after a timeout). */
  async function checkNow(): Promise<void> {
    if (isPolling.value) return
    await start()
  }

  onBeforeUnmount(stop)

  return { payment, isPolling, timedOut, error, start, stop, checkNow, isTerminal }
}
