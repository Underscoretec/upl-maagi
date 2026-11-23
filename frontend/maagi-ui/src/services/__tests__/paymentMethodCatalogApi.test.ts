import { describe, it, expect, vi, beforeEach } from 'vitest'
import { paymentMethodCatalogApi } from '../paymentMethodCatalogApi'

interface CodedError extends Error {
  code?: string
}

function codedError(message: string, code: string): CodedError {
  const err = new Error(message) as CodedError
  err.code = code
  return err
}

vi.mock('../apiClient', () => ({
  apiClient: {
    get: vi.fn(),
    put: vi.fn(),
  },
  handleApiResponse: vi.fn(),
}))

describe('paymentMethodCatalogApi', () => {
  let apiClientMock: Record<string, ReturnType<typeof vi.fn>>
  let handleApiResponseMock: ReturnType<typeof vi.fn>

  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('../apiClient')
    apiClientMock = mod.apiClient as unknown as Record<string, ReturnType<typeof vi.fn>>
    handleApiResponseMock = mod.handleApiResponse as ReturnType<typeof vi.fn>
  })

  describe('get', () => {
    it('reads the provenance-tagged catalog from GET /settings/payment-method-catalog', async () => {
      apiClientMock.get.mockResolvedValue({})
      const methods = [
        { code: 'cash', label_en: 'Cash', label_fr: 'Espèces', sort_order: 10, settles_async: false, requires_fields: [], enabled: true, source: 'default' },
        { code: 'moov_money', label_en: 'Moov Money', label_fr: 'Moov Money', sort_order: 20, settles_async: false, requires_fields: [], enabled: false, source: 'override' },
      ]
      handleApiResponseMock.mockReturnValue({ methods })

      const result = await paymentMethodCatalogApi.get()

      expect(apiClientMock.get).toHaveBeenCalledWith('/settings/payment-method-catalog')
      expect(result).toEqual(methods)
    })

    it('returns an empty array when methods is absent', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({})

      const result = await paymentMethodCatalogApi.get()

      expect(result).toEqual([])
    })

    it('propagates errors (e.g. TENANT_PAYMENT_METHOD_CATALOG_UNAVAILABLE) so callers can read the error code', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockImplementation(() => {
        throw codedError('unavailable', 'TENANT_PAYMENT_METHOD_CATALOG_UNAVAILABLE')
      })

      await expect(paymentMethodCatalogApi.get()).rejects.toMatchObject({
        code: 'TENANT_PAYMENT_METHOD_CATALOG_UNAVAILABLE',
      })
    })
  })

  describe('replace', () => {
    it('PUTs the entries wrapped under payment_method_catalog', async () => {
      apiClientMock.put.mockResolvedValue({})
      const entries = [
        { code: 'cash', label_en: 'Cash', label_fr: 'Espèces', sort_order: 10, settles_async: false, requires_fields: [], enabled: false },
      ]
      handleApiResponseMock.mockReturnValue({ payment_method_catalog: entries })

      const result = await paymentMethodCatalogApi.replace(entries)

      expect(apiClientMock.put).toHaveBeenCalledWith('/settings/payment-method-catalog', {
        payment_method_catalog: entries,
      })
      expect(result).toEqual(entries)
    })

    it('propagates validation error codes (duplicate / empty code)', async () => {
      apiClientMock.put.mockResolvedValue({})
      handleApiResponseMock.mockImplementation(() => {
        throw codedError('duplicate', 'TENANT_PAYMENT_METHOD_CATALOG_DUPLICATE_CODE')
      })

      await expect(paymentMethodCatalogApi.replace([])).rejects.toMatchObject({
        code: 'TENANT_PAYMENT_METHOD_CATALOG_DUPLICATE_CODE',
      })
    })
  })
})
