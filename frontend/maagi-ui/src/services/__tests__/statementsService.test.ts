import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { Statement, StatementsPage } from '@/types/statements'

const mockGet = vi.fn()

vi.mock('../apiClient', () => ({
  apiClient: { get: mockGet },
  handleApiResponse: vi.fn((response) => response.data.data),
}))

const { statementsService } = await import('../statementsService')

describe('statementsService', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('list', () => {
    it('calls GET /statements with the given filters', async () => {
      const payload: StatementsPage = { statements: [], total_count: 0 }
      mockGet.mockResolvedValueOnce({ data: { data: payload } })

      await statementsService.list({ party_type: 'renter', limit: 20, offset: 0 })

      expect(mockGet).toHaveBeenCalledWith('/statements', {
        params: { party_type: 'renter', limit: 20, offset: 0 },
      })
    })

    it('calls GET /statements with the server-side search param', async () => {
      const payload: StatementsPage = { statements: [], total_count: 0 }
      mockGet.mockResolvedValueOnce({ data: { data: payload } })

      await statementsService.list({ search: 'Jane', limit: 25, offset: 0 })

      expect(mockGet).toHaveBeenCalledWith('/statements', {
        params: { search: 'Jane', limit: 25, offset: 0 },
      })
    })

    it('reflects the filtered total_count when search is applied', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: { statements: [], total_count: 3 } } })

      const result = await statementsService.list({ search: 'Jane' })

      expect(result.total_count).toBe(3)
    })

    it('calls GET /statements with no params when no filters given', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: { statements: [], total_count: 0 } } })

      await statementsService.list()

      expect(mockGet).toHaveBeenCalledWith('/statements', { params: undefined })
    })

    it('coalesces a null statements array (Go nil slice -> JSON null)', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: { statements: null, total_count: 0 } } })

      const result = await statementsService.list()

      expect(result.statements).toEqual([])
    })

    it('returns owner and renter statements merged', async () => {
      const ownerStmt: Statement = {
        id: 'o1',
        statement_number: 'S-2026-001',
        party_type: 'owner',
        party_id: 'owner-1',
        party_name: 'Jane Owner',
        period_start: '2026-05-01',
        period_end: '2026-05-31',
        status: 'issued',
        amount_due: 361000,
        currency: 'XOF',
        has_pdf: true,
      }
      const renterStmt: Statement = {
        id: 'lease-1',
        statement_number: '',
        party_type: 'renter',
        party_id: 'renter-1',
        party_name: 'John Renter',
        period_start: '2026-01-01',
        period_end: null,
        status: 'issued',
        amount_due: 75000,
        currency: 'XOF',
        has_pdf: false,
      }
      mockGet.mockResolvedValueOnce({
        data: { data: { statements: [ownerStmt, renterStmt], total_count: 2 } },
      })

      const result = await statementsService.list()

      expect(result.statements).toHaveLength(2)
      expect(result.total_count).toBe(2)
      expect(result.statements[0].party_type).toBe('owner')
      expect(result.statements[1].party_type).toBe('renter')
    })

    it('propagates errors from the API', async () => {
      mockGet.mockRejectedValueOnce(new Error('Network error'))
      await expect(statementsService.list()).rejects.toThrow('Network error')
    })
  })

  describe('get', () => {
    it('calls GET /statements/:party_type/:id', async () => {
      const stmt: Statement = {
        id: 'o1',
        statement_number: 'S-2026-001',
        party_type: 'owner',
        party_id: 'owner-1',
        party_name: 'Jane Owner',
        status: 'issued',
        amount_due: 361000,
        currency: 'XOF',
        has_pdf: true,
      }
      mockGet.mockResolvedValueOnce({ data: { data: stmt } })

      const result = await statementsService.get('owner', 'o1')

      expect(mockGet).toHaveBeenCalledWith('/statements/owner/o1')
      expect(result.id).toBe('o1')
    })

    it('propagates 404 errors', async () => {
      mockGet.mockRejectedValueOnce(new Error('404 Not Found'))
      await expect(statementsService.get('renter', 'missing')).rejects.toThrow('404 Not Found')
    })
  })
})
