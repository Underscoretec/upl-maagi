/**
 * Tests confirming that accountApi propagates errors instead of returning mock data.
 * Regression coverage for Butler Homes production bug where getMockRenterStats()
 * was silently returned on any API failure, showing hardcoded counts to operators.
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'

const mockGet = vi.fn()
const mockPost = vi.fn()

vi.mock('../apiClient', () => ({
  createApiClient: () => ({ get: mockGet, post: mockPost }),
  handleApiResponse: vi.fn((response) => response.data.data),
  buildQueryParams: vi.fn(() => new URLSearchParams()),
}))

// Import after mocks are set up
const { accountApi } = await import('../accountApi')

describe('accountApi — no mock fallback on error', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getRenterAccountStats', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('401 Unauthorized'))

      await expect(accountApi.getRenterAccountStats()).rejects.toThrow('401 Unauthorized')
    })

    it('does not return hardcoded totalCount: 31 on failure', async () => {
      mockGet.mockRejectedValueOnce(new Error('Network error'))

      const result = accountApi.getRenterAccountStats()
      await expect(result).rejects.toThrow()
    })
  })

  describe('listRenterAccounts', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('503 Service Unavailable'))

      await expect(accountApi.listRenterAccounts()).rejects.toThrow('503 Service Unavailable')
    })
  })

  describe('getRenterAccount', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('404 Not Found'))

      await expect(accountApi.getRenterAccount('some-id')).rejects.toThrow('404 Not Found')
    })
  })

  describe('getOwnerAccountStats', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('CORS error'))

      await expect(accountApi.getOwnerAccountStats()).rejects.toThrow('CORS error')
    })
  })

  describe('listOwnerAccounts', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('timeout'))

      await expect(accountApi.listOwnerAccounts()).rejects.toThrow('timeout')
    })
  })

  describe('getRenterLedger', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('Network error'))

      await expect(accountApi.getRenterLedger('acct-1')).rejects.toThrow()
    })
  })

  describe('getOwnerLedger', () => {
    it('rejects when the API call throws', async () => {
      mockGet.mockRejectedValueOnce(new Error('Network error'))

      await expect(accountApi.getOwnerLedger('acct-1')).rejects.toThrow()
    })
  })

  describe('createRenterAccount', () => {
    it('rejects when the API call throws', async () => {
      mockPost.mockRejectedValueOnce(new Error('400 Bad Request'))

      await expect(
        accountApi.createRenterAccount({
          renterId: 'r1',
          leaseId: 'l1',
          propertyId: 'p1',
          ownerId: 'o1',
          securityDeposit: 50000,
          currency: 'XOF',
        })
      ).rejects.toThrow('400 Bad Request')
    })
  })

  describe('getAccountLedgerFiltered', () => {
    it('returns mapped FilteredLedgerResponse on success', async () => {
      mockGet.mockResolvedValueOnce({
        data: {
          success: true,
          message: 'Ledger entries retrieved successfully',
          data: {
            entries: [
              {
                id: 'entry-1',
                tenant_id: 't1',
                account_id: 'acct-1',
                account_type: 'renter',
                entry_type: 'credit',
                category: 'rent_payment',
                description: 'Rent Jan',
                amount: { amount: 150000, currency: 'XOF' },
                balance: { amount: 0, currency: 'XOF' },
                source_type: 'import',
                occurred_at: '2025-01-01T00:00:00Z',
                created_at: '2025-01-01T00:00:00Z',
              },
            ],
            total_count: 1,
            page: 1,
            page_size: 20,
            total_pages: 1,
          },
        },
      })

      const result = await accountApi.getAccountLedgerFiltered('acct-1', 'renter', {
        entry_type: 'rent_payment',
        date_from: '2025-01-01',
        date_to: '2025-01-31',
      })

      expect(result.total_count).toBe(1)
      expect(result.total_pages).toBe(1)
      expect(result.entries).toHaveLength(1)
      expect(result.entries[0].id).toBe('entry-1')
      expect(result.entries[0].sourceType).toBe('import')
    })

    it('uses the owner segment for owner account type', async () => {
      mockGet.mockResolvedValueOnce({
        data: {
          success: true,
          data: { entries: [], total_count: 0, page: 1, page_size: 20, total_pages: 0 },
        },
      })

      await accountApi.getAccountLedgerFiltered('owner-acct-1', 'owner', {})

      // The URL should contain /owners/
      const calledUrl: string = mockGet.mock.calls[0][0]
      expect(calledUrl).toContain('/owners/owner-acct-1/ledger/filtered')
    })

    it('uses the renter segment for renter account type', async () => {
      mockGet.mockResolvedValueOnce({
        data: {
          success: true,
          data: { entries: [], total_count: 0, page: 1, page_size: 20, total_pages: 0 },
        },
      })

      await accountApi.getAccountLedgerFiltered('renter-acct-1', 'renter', {})

      const calledUrl: string = mockGet.mock.calls[0][0]
      expect(calledUrl).toContain('/renters/renter-acct-1/ledger/filtered')
    })

    it('rejects when the API returns an error', async () => {
      mockGet.mockRejectedValueOnce(new Error('400 INVALID_ENTRY_TYPE'))

      await expect(
        accountApi.getAccountLedgerFiltered('acct-1', 'renter', { entry_type: 'bad' as any })
      ).rejects.toThrow('400 INVALID_ENTRY_TYPE')
    })
  })
})
