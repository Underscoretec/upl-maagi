import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { OwnerPortalStatementsResponse, OwnerStatementPreview } from '@/types/ownerPortal'

const mockGet = vi.fn()

vi.mock('../apiClient', () => ({
  apiClient: { get: mockGet },
  handleApiResponse: vi.fn((response) => response.data.data),
}))

const { ownerPortalService } = await import('../ownerPortalService')

describe('ownerPortalService — statements endpoints', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  // ─── listMyStatements ────────────────────────────────────────────────────

  describe('listMyStatements', () => {
    it('calls GET /owners/me/statements without params when no filters given', async () => {
      const payload: OwnerPortalStatementsResponse = { statements: [], total: 0, page: 1, limit: 20 }
      mockGet.mockResolvedValueOnce({ data: { data: payload } })

      const result = await ownerPortalService.listMyStatements()

      expect(mockGet).toHaveBeenCalledWith('/owners/me/statements', { params: undefined })
      expect(result).toEqual(payload)
    })

    it('forwards filters as query params', async () => {
      const payload: OwnerPortalStatementsResponse = { statements: [], total: 0, page: 1, limit: 20 }
      mockGet.mockResolvedValueOnce({ data: { data: payload } })

      const filters = { page: 2, limit: 20, payment_status: 'issued', period_start: '2026-01-01' }
      await ownerPortalService.listMyStatements(filters)

      expect(mockGet).toHaveBeenCalledWith('/owners/me/statements', { params: filters })
    })

    it('propagates errors from the API', async () => {
      mockGet.mockRejectedValueOnce(new Error('Network error'))
      await expect(ownerPortalService.listMyStatements()).rejects.toThrow('Network error')
    })

    it('returns statements array from response', async () => {
      const stmt = {
        id: 'abc123',
        statement_number: 'S-2026-001',
        status: 'issued',
        gross_rental_income: { amount: 450000, currency: 'XOF' },
        net_amount: { amount: 361000, currency: 'XOF' },
        created_at: '2026-05-01T00:00:00Z',
        updated_at: '2026-05-01T00:00:00Z',
      }
      const payload: OwnerPortalStatementsResponse = { statements: [stmt as any], total: 1, page: 1, limit: 20 }
      mockGet.mockResolvedValueOnce({ data: { data: payload } })

      const result = await ownerPortalService.listMyStatements()
      expect(result.statements).toHaveLength(1)
      expect(result.statements[0].id).toBe('abc123')
      expect(result.total).toBe(1)
    })
  })

  // ─── getMyStatementPreview ───────────────────────────────────────────────

  describe('getMyStatementPreview', () => {
    const makePreview = (): OwnerStatementPreview => ({
      period: { start: '2026-05-01', end: '2026-05-31', label: 'Mai 2026' },
      currency: 'XOF',
      is_preview: true,
      totals: {
        gross_rental_income: { amount: 450000, currency: 'XOF' },
        agency_commission: { amount: 45000, currency: 'XOF' },
        total_expenses: { amount: 44000, currency: 'XOF' },
        net_amount: { amount: 361000, currency: 'XOF' },
      },
      properties: [],
      expenses: [],
      scheduled_recovery: [],
    })

    it('calls GET /owners/me/statements/preview with empty params when no period given', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: makePreview() } })

      await ownerPortalService.getMyStatementPreview()

      expect(mockGet).toHaveBeenCalledWith('/owners/me/statements/preview', { params: {} })
    })

    it('forwards period param when provided', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: makePreview() } })

      await ownerPortalService.getMyStatementPreview('2026-03')

      expect(mockGet).toHaveBeenCalledWith('/owners/me/statements/preview', { params: { period: '2026-03' } })
    })

    it('returns the preview snapshot including is_preview flag', async () => {
      const preview = makePreview()
      mockGet.mockResolvedValueOnce({ data: { data: preview } })

      const result = await ownerPortalService.getMyStatementPreview('2026-05')

      expect(result.is_preview).toBe(true)
      expect(result.period.label).toBe('Mai 2026')
      expect(result.totals.net_amount.amount).toBe(361000)
    })

    it('propagates errors from the API', async () => {
      mockGet.mockRejectedValueOnce(new Error('400 Bad Request'))
      await expect(ownerPortalService.getMyStatementPreview('bad-format')).rejects.toThrow('400 Bad Request')
    })

    it('handles empty snapshot (no properties, no expenses) without error', async () => {
      const empty = makePreview()
      empty.properties = []
      empty.expenses = []
      empty.scheduled_recovery = []
      mockGet.mockResolvedValueOnce({ data: { data: empty } })

      const result = await ownerPortalService.getMyStatementPreview()

      expect(result.properties).toHaveLength(0)
      expect(result.expenses).toHaveLength(0)
      expect(result.scheduled_recovery).toHaveLength(0)
    })
  })
})
