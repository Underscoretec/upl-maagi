import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { CollectionsPage } from '@/types/collections'

const mockGet = vi.fn()

vi.mock('../apiClient', () => ({
  apiClient: { get: mockGet },
  handleApiResponse: vi.fn((response) => response.data.data),
}))

const { collectionsService } = await import('../collectionsService')

const SAMPLE_KPIS = {
  received_this_month: { amount: 100000, count: 2, currency: 'XOF' },
  in_transit: { amount: 50000, count: 1, currency: 'XOF' },
  to_be_matched: { amount: 25000, count: 1, currency: 'XOF' },
  reconciled: { amount: 75000, count: 3, currency: 'XOF' },
  ready_to_pay: { amount: 10000, count: 1, currency: 'XOF' },
}

describe('collectionsService', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('list', () => {
    it('calls GET /collections with the given filters', async () => {
      const payload: CollectionsPage = { kpis: SAMPLE_KPIS, items: [], total: 0, page: 1, page_size: 20, total_pages: 0 }
      mockGet.mockResolvedValueOnce({ data: { data: payload } })

      await collectionsService.list({ tab: 'reconciliation', page: 1, page_size: 20 })

      expect(mockGet).toHaveBeenCalledWith('/collections', {
        params: { tab: 'reconciliation', page: 1, page_size: 20 },
      })
    })

    it('calls GET /collections with search/channel/date filters', async () => {
      const payload: CollectionsPage = { kpis: SAMPLE_KPIS, items: [], total: 0, page: 1, page_size: 20, total_pages: 0 }
      mockGet.mockResolvedValueOnce({ data: { data: payload } })

      await collectionsService.list({ search: 'Jane', channel: 'wave', date_from: '2026-10-01', date_to: '2026-10-17' })

      expect(mockGet).toHaveBeenCalledWith('/collections', {
        params: { search: 'Jane', channel: 'wave', date_from: '2026-10-01', date_to: '2026-10-17' },
      })
    })

    it('calls GET /collections with no params when no filters given', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: { kpis: SAMPLE_KPIS, items: [], total: 0, page: 1, page_size: 20, total_pages: 0 } } })

      await collectionsService.list()

      expect(mockGet).toHaveBeenCalledWith('/collections', { params: undefined })
    })

    it('coalesces a null items array (Go nil slice -> JSON null)', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: { kpis: SAMPLE_KPIS, items: null, total: 0, page: 1, page_size: 20, total_pages: 0 } } })

      const result = await collectionsService.list()

      expect(result.items).toEqual([])
    })

    it('reflects the filtered total when filters are applied', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: { kpis: SAMPLE_KPIS, items: [], total: 3, page: 1, page_size: 20, total_pages: 1 } } })

      const result = await collectionsService.list({ search: 'Jane' })

      expect(result.total).toBe(3)
    })

    it('returns the KPIs as-is when present', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: { kpis: SAMPLE_KPIS, items: [], total: 0, page: 1, page_size: 20, total_pages: 0 } } })

      const result = await collectionsService.list()

      expect(result.kpis.received_this_month).toEqual(SAMPLE_KPIS.received_this_month)
      expect(result.kpis.to_be_matched).toEqual(SAMPLE_KPIS.to_be_matched)
    })

    it('backfills missing KPI buckets defensively', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: { kpis: {}, items: [], total: 0, page: 1, page_size: 20, total_pages: 0 } } })

      const result = await collectionsService.list()

      expect(result.kpis.received_this_month).toEqual({ amount: 0, count: 0, currency: 'XOF' })
      expect(result.kpis.ready_to_pay).toEqual({ amount: 0, count: 0, currency: 'XOF' })
    })

    it('propagates errors from the API', async () => {
      mockGet.mockRejectedValueOnce(new Error('Network error'))
      await expect(collectionsService.list()).rejects.toThrow('Network error')
    })
  })
})
