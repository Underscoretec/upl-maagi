import { describe, it, expect, vi, beforeEach } from 'vitest'
import { paymentGatewayApi } from '../paymentGatewayApi'
import type { PaymentGatewayConfig } from '../paymentGatewayApi'

interface CodedError extends Error {
  code?: string
  status?: number
}

function codedError(message: string, code: string, status?: number): CodedError {
  const err = new Error(message) as CodedError
  err.code = code
  err.status = status
  return err
}

vi.mock('../apiClient', () => ({
  apiClient: {
    get: vi.fn(),
    put: vi.fn(),
    patch: vi.fn(),
  },
  handleApiResponse: vi.fn(),
}))

const SAMPLE_CONFIG: PaymentGatewayConfig = {
  id: 'gw-1',
  provider: 'wave',
  environment: 'sandbox',
  merchant_id: 'MERCH-1',
  base_url: 'https://api.wave.example.com',
  api_key_masked: '••••ab12',
  secret_masked: '••••cd34',
  webhook_secret_masked: '••••ef56',
  enabled: true,
  updated_at: '2026-01-01T00:00:00Z',
}

describe('paymentGatewayApi', () => {
  let apiClientMock: Record<string, ReturnType<typeof vi.fn>>
  let handleApiResponseMock: ReturnType<typeof vi.fn>

  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('../apiClient')
    apiClientMock = mod.apiClient as unknown as Record<string, ReturnType<typeof vi.fn>>
    handleApiResponseMock = mod.handleApiResponse as ReturnType<typeof vi.fn>
  })

  describe('list', () => {
    it('reads the configured gateways from GET /settings/payment-gateways', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue([SAMPLE_CONFIG])

      const result = await paymentGatewayApi.list()

      expect(apiClientMock.get).toHaveBeenCalledWith('/settings/payment-gateways')
      expect(result).toEqual([SAMPLE_CONFIG])
    })

    it('returns an empty array when the response is not an array', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue(null)

      const result = await paymentGatewayApi.list()

      expect(result).toEqual([])
    })

    it('propagates a 403 as a coded error (insufficient payment_gateways:read)', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockImplementation(() => {
        throw codedError('forbidden', 'FORBIDDEN', 403)
      })

      await expect(paymentGatewayApi.list()).rejects.toMatchObject({ status: 403 })
    })
  })

  describe('available', () => {
    it('reads the platform-supported providers from GET .../available', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ country: 'SN', providers: ['wave', 'orange_money', 'mtn_momo', 'mock_momo'] })

      const result = await paymentGatewayApi.available()

      expect(apiClientMock.get).toHaveBeenCalledWith('/settings/payment-gateways/available')
      expect(result).toEqual({ country: 'SN', providers: ['wave', 'orange_money', 'mtn_momo', 'mock_momo'] })
    })
  })

  describe('save', () => {
    it('PUTs credentials to /:provider', async () => {
      apiClientMock.put.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue(SAMPLE_CONFIG)

      const input = {
        environment: 'sandbox' as const,
        merchant_id: 'MERCH-1',
        base_url: 'https://api.wave.example.com',
        api_key: 'key123',
        secret_key: 'secret123',
        webhook_secret: 'whsec123',
        enabled: true,
      }
      const result = await paymentGatewayApi.save('wave', input)

      expect(apiClientMock.put).toHaveBeenCalledWith('/settings/payment-gateways/wave', input)
      expect(result).toEqual(SAMPLE_CONFIG)
    })

    it('allows omitting secret fields so the backend preserves stored values', async () => {
      apiClientMock.put.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue(SAMPLE_CONFIG)

      const input = {
        environment: 'sandbox' as const,
        merchant_id: 'MERCH-1',
        base_url: 'https://api.wave.example.com',
        enabled: true,
      }
      await paymentGatewayApi.save('wave', input)

      expect(apiClientMock.put).toHaveBeenCalledWith('/settings/payment-gateways/wave', input)
    })

    it('propagates a validation error code (invalid_payment_provider)', async () => {
      apiClientMock.put.mockResolvedValue({})
      handleApiResponseMock.mockImplementation(() => {
        throw codedError('bad provider', 'invalid_payment_provider')
      })

      await expect(
        paymentGatewayApi.save('wave', {
          environment: 'sandbox',
          merchant_id: '',
          base_url: '',
          enabled: false,
        })
      ).rejects.toMatchObject({ code: 'invalid_payment_provider' })
    })
  })

  describe('setEnabled', () => {
    it('PATCHes the enable/disable action to /:provider', async () => {
      apiClientMock.patch.mockResolvedValue({})
      const updated = { ...SAMPLE_CONFIG, enabled: false }
      handleApiResponseMock.mockReturnValue(updated)

      const result = await paymentGatewayApi.setEnabled('wave', { action: 'disable', environment: 'sandbox' })

      expect(apiClientMock.patch).toHaveBeenCalledWith('/settings/payment-gateways/wave', {
        action: 'disable',
        environment: 'sandbox',
      })
      expect(result).toEqual(updated)
    })
  })
})
