/**
 * Unit tests for the renter self-service mobile money methods added to
 * paymentApi (PR #971 contract):
 *   - getEnabledGateways(): GET /renters/me/payment-gateways
 *   - initiateMyPayment(): POST /renters/me/payments (snake_case body, no amount)
 *   - getMyPayment(): GET /renters/me/payments/:id (renter-safe poll target)
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'

vi.mock('@/services/apiClient', () => ({
  apiClient: {
    get: vi.fn(),
    post: vi.fn(),
    patch: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
  },
}))

describe('paymentApi — mobile money renter self-service', () => {
  let apiClientMock: Record<string, ReturnType<typeof vi.fn>>
  let paymentApi: typeof import('../paymentApi').default

  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('@/services/apiClient')
    apiClientMock = mod.apiClient as unknown as Record<string, ReturnType<typeof vi.fn>>
    paymentApi = (await import('../paymentApi')).default
  })

  describe('getEnabledGateways', () => {
    it('returns the providers array on success', async () => {
      apiClientMock.get.mockResolvedValue({
        data: { success: true, data: { providers: ['wave', 'orange_money'] } },
      })

      const result = await paymentApi.getEnabledGateways()

      expect(apiClientMock.get).toHaveBeenCalledWith('/renters/me/payment-gateways')
      expect(result).toEqual(['wave', 'orange_money'])
    })

    it('returns an empty array when the tenant has none enabled', async () => {
      apiClientMock.get.mockResolvedValue({ data: { success: true, data: { providers: [] } } })

      const result = await paymentApi.getEnabledGateways()

      expect(result).toEqual([])
    })

    it('returns an empty array when the response shape is unexpected', async () => {
      apiClientMock.get.mockResolvedValue({ data: { success: true, data: {} } })

      const result = await paymentApi.getEnabledGateways()

      expect(result).toEqual([])
    })
  })

  describe('initiateMyPayment', () => {
    it('POSTs a snake_case body with invoice_id and no amount', async () => {
      const paymentResponse = {
        id: 'pay-1',
        payment_reference: 'REF-1',
        status: 'pending',
        amount: 500000,
        currency: 'XOF',
        provider: 'wave',
        redirect_url: 'https://wave.example/checkout/abc',
      }
      apiClientMock.post.mockResolvedValue({ data: { success: true, data: paymentResponse } })

      const result = await paymentApi.initiateMyPayment({
        provider: 'wave',
        phone: '+221771234567',
        invoiceId: 'invoice-1',
      })

      expect(apiClientMock.post).toHaveBeenCalledWith('/renters/me/payments', {
        provider: 'wave',
        phone: '+221771234567',
        invoice_id: 'invoice-1',
      })
      // No `amount` key anywhere in the sent body — server derives it.
      const sentBody = apiClientMock.post.mock.calls[0][1]
      expect(sentBody).not.toHaveProperty('amount')
      expect(result).toEqual(paymentResponse)
    })

    it('returns instructions/qr_code for push-model providers (no redirect_url)', async () => {
      const paymentResponse = {
        id: 'pay-2',
        payment_reference: 'REF-2',
        status: 'pending',
        amount: 250000,
        currency: 'XOF',
        provider: 'mtn_momo',
        instructions: 'Dial *123# to confirm',
        qr_code: 'data:image/png;base64,abc',
      }
      apiClientMock.post.mockResolvedValue({ data: { success: true, data: paymentResponse } })

      const result = await paymentApi.initiateMyPayment({
        provider: 'mtn_momo',
        phone: '+221701234567',
        invoiceId: 'invoice-2',
      })

      expect(result.redirect_url).toBeUndefined()
      expect(result.instructions).toBe('Dial *123# to confirm')
      expect(result.qr_code).toBe('data:image/png;base64,abc')
    })
  })

  describe('getMyPayment', () => {
    it('GETs the renter-safe poll endpoint (not GET /payments/:id)', async () => {
      const paymentResponse = {
        id: 'pay-1',
        payment_reference: 'REF-1',
        status: 'completed',
        amount: 500000,
        currency: 'XOF',
        provider: 'wave',
      }
      apiClientMock.get.mockResolvedValue({ data: { success: true, data: paymentResponse } })

      const result = await paymentApi.getMyPayment('pay-1')

      expect(apiClientMock.get).toHaveBeenCalledWith('/renters/me/payments/pay-1')
      expect(apiClientMock.get).not.toHaveBeenCalledWith('/payments/pay-1')
      expect(result).toEqual(paymentResponse)
    })
  })
})
