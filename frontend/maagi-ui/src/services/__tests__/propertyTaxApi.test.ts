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

})
