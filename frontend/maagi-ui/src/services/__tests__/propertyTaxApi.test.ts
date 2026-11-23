/**
 * Tests confirming that propertyTaxApi propagates errors instead of returning mock data.
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'

const mockGet = vi.fn()
const mockPost = vi.fn()
const mockPatch = vi.fn()
const mockDelete = vi.fn()

vi.mock('../apiClient', () => ({
  createApiClient: () => ({
    get: mockGet,
    post: mockPost,
    patch: mockPatch,
    delete: mockDelete,
  }),
  handleApiResponse: vi.fn((response) => response.data.data),
  buildQueryParams: vi.fn(() => new URLSearchParams()),
}))

vi.mock('@/utils/currency', () => ({
  getDefaultCurrency: vi.fn(() => 'XOF'),
}))

const { propertyTaxApi } = await import('../propertyTaxApi')

describe('propertyTaxApi — no mock fallback on error', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getPropertyTaxes', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('401 Unauthorized'))

      await expect(propertyTaxApi.getPropertyTaxes()).rejects.toThrow('401 Unauthorized')
    })
  })

  describe('getPropertyTax', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('404 Not Found'))

      await expect(propertyTaxApi.getPropertyTax('ptax-1')).rejects.toThrow('404 Not Found')
    })
  })

  describe('getPropertyTaxByPropertyAndYear', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('Network error'))

      await expect(
        propertyTaxApi.getPropertyTaxByPropertyAndYear('prop-1', 2026)
      ).rejects.toThrow('Network error')
    })
  })

  describe('createPropertyTax', () => {
    it('rejects when the API call throws', async () => {
      mockPost.mockRejectedValueOnce(new Error('422 Unprocessable Entity'))

      await expect(
        propertyTaxApi.createPropertyTax({
          propertyId: 'prop-1',
          taxYear: 2026,
          assessedValue: 100000,
          taxableValue: 100000,
          taxRate: 1.2,
          jurisdiction: 'CI',
          assessor: 'DGI',
          dueDate: '2026-12-31',
        })
      ).rejects.toThrow('422 Unprocessable Entity')
    })
  })

  describe('updatePropertyTax', () => {
    it('rejects when the API call throws', async () => {
      mockPatch.mockRejectedValueOnce(new Error('500 Internal Server Error'))

      await expect(
        propertyTaxApi.updatePropertyTax('ptax-1', { taxRate: 1.5 })
      ).rejects.toThrow('500 Internal Server Error')
    })
  })

  describe('addTaxExemption', () => {
    it('rejects when the API call throws', async () => {
      mockPost.mockRejectedValueOnce(new Error('400 Bad Request'))

      await expect(
        propertyTaxApi.addTaxExemption('ptax-1', {
          type: 'homestead',
          description: 'Test',
          exemptionAmount: 50000,
          percentage: 10,
          startDate: '2026-01-01',
          documents: [],
        })
      ).rejects.toThrow('400 Bad Request')
    })
  })

  describe('processTaxPayment', () => {
    it('rejects when the API call throws', async () => {
      mockPost.mockRejectedValueOnce(new Error('CORS error'))

      await expect(
        propertyTaxApi.processTaxPayment({
          propertyTaxId: 'ptax-1',
          installmentIds: ['inst-1'],
          amount: 50000,
          paymentMethod: 'bank_transfer',
          transactionReference: 'TXN-001',
        })
      ).rejects.toThrow('CORS error')
    })
  })

  describe('getTaxPaymentHistory', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('timeout'))

      await expect(
        propertyTaxApi.getTaxPaymentHistory('ptax-1')
      ).rejects.toThrow('timeout')
    })
  })

  describe('getTaxNotices', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('Service Unavailable'))

      await expect(propertyTaxApi.getTaxNotices('ptax-1')).rejects.toThrow('Service Unavailable')
    })
  })

  describe('submitTaxAppeal', () => {
    it('rejects when the API call throws', async () => {
      mockPost.mockRejectedValueOnce(new Error('409 Conflict'))

      await expect(
        propertyTaxApi.submitTaxAppeal({
          propertyTaxId: 'ptax-1',
          reason: 'Assessment too high',
          requestedValue: 80000,
        })
      ).rejects.toThrow('409 Conflict')
    })
  })

  describe('getTaxAppeals', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('Network error'))

      await expect(propertyTaxApi.getTaxAppeals('ptax-1')).rejects.toThrow()
    })
  })

  describe('getPropertyTaxStatistics', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('401 Unauthorized'))

      await expect(propertyTaxApi.getPropertyTaxStatistics()).rejects.toThrow('401 Unauthorized')
    })
  })

  describe('getOverduePropertyTaxes', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('Network error'))

      await expect(propertyTaxApi.getOverduePropertyTaxes()).rejects.toThrow()
    })
  })

  describe('calculatePropertyTax', () => {
    it('rejects when the API call throws', async () => {
      mockPost.mockRejectedValueOnce(new Error('Service Unavailable'))

      await expect(
        propertyTaxApi.calculatePropertyTax(100000, 1.2)
      ).rejects.toThrow('Service Unavailable')
    })
  })

  describe('getTaxDashboardSummary', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('401 Unauthorized'))

      await expect(propertyTaxApi.getTaxDashboardSummary(2026)).rejects.toThrow('401 Unauthorized')
    })
  })

  describe('getTaxDeclarations', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('Network error'))

      await expect(propertyTaxApi.getTaxDeclarations(2026)).rejects.toThrow()
    })
  })

  describe('deleteTaxExemption', () => {
    it('rejects when the API call throws instead of silently swallowing', async () => {
      mockDelete.mockRejectedValueOnce(new Error('403 Forbidden'))

      await expect(
        propertyTaxApi.deleteTaxExemption('ptax-1', 'exemption-1')
      ).rejects.toThrow('403 Forbidden')
    })
  })

  describe('generateTaxBillPDF', () => {
    it('rejects when the API call throws instead of returning mock Blob', async () => {
      mockGet.mockRejectedValueOnce(new Error('404 Not Found'))

      await expect(
        propertyTaxApi.generateTaxBillPDF('ptax-1')
      ).rejects.toThrow('404 Not Found')
    })
  })
})
