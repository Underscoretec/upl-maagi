/**
 * paymentApi — invoice-settlement calls for staged (cheque / transfer) payments.
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'

vi.mock('@/services/apiClient', () => {
  const patch = vi.fn()
  const post = vi.fn()
  const get = vi.fn()
  return { apiClient: { get, post, patch } }
})

vi.mock('@/utils/currency', () => ({
  getDefaultCurrency: () => 'XOF',
}))

import { paymentApi } from '@/features/renters/services/paymentApi'
import { apiClient } from '@/services/apiClient'

const PAYMENT_ID = 'pay-abc-123'

function patchCall(): [string, Record<string, unknown>] {
  expect(apiClient.patch).toHaveBeenCalledOnce()
  const call = (apiClient.patch as ReturnType<typeof vi.fn>).mock.calls[0]
  return [call[0] as string, call[1] as Record<string, unknown>]
}

describe('paymentApi — invoice settlement of staged payments', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(apiClient.patch).mockResolvedValue({ data: { data: { payment_id: PAYMENT_ID } } })
  })

  it('clears a staged payment with its bank reference and notes', async () => {
    await paymentApi.clearInvoiceSettlement(PAYMENT_ID, 'BNK-2026-1', 'credited on statement')
    const [url, body] = patchCall()
    expect(url).toBe(`/payments/invoice-settlement/${PAYMENT_ID}`)
    expect(body).toEqual({ action: 'clear', reference: 'BNK-2026-1', notes: 'credited on statement' })
  })

  it('omits an empty reference and notes', async () => {
    await paymentApi.clearInvoiceSettlement(PAYMENT_ID)
    expect(patchCall()[1]).toEqual({ action: 'clear' })
  })

  it('reverses a staged payment with its reason', async () => {
    await paymentApi.reverseInvoiceSettlement(PAYMENT_ID, 'cheque refused')
    const [url, body] = patchCall()
    expect(url).toBe(`/payments/invoice-settlement/${PAYMENT_ID}`)
    expect(body).toEqual({ action: 'reverse', reason: 'cheque refused' })
  })
})
