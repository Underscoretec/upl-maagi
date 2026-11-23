import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { RenterAccountStatementView } from '@/types/statements'

const mockGet = vi.fn()
const mockGenerateDocument = vi.fn()

vi.mock('../apiClient', () => ({
  apiClient: { get: mockGet },
  handleApiResponse: vi.fn((response) => response.data.data),
}))

vi.mock('../documentTemplatesApi', () => ({
  documentTemplatesApi: { generateDocument: mockGenerateDocument },
}))

const { renterAccountStatementService } = await import('../renterAccountStatementService')

function makeView(overrides: Partial<RenterAccountStatementView> = {}): RenterAccountStatementView {
  return {
    renter: { name: 'John Renter', code: 'R-001', phone: '0700000000', email: 'john@example.com' },
    lease: {
      property_location: 'Cocody, Abidjan',
      property_type: 'apartment',
      contract_code: 'LSE-2026-001',
      monthly_rent: 150000,
      charges: 10000,
      start_date: '2026-01-01',
    },
    opening_balance: 0,
    transactions: [],
    total_charged: 160000,
    total_paid: 160000,
    closing_balance: 0,
    credit_available: 0,
    currency: 'XOF',
    period: 'Lease-to-date',
    statement_date: '2026-10-16',
    period_start_iso: '2026-01-01T00:00:00Z',
    period_end_iso: '2026-10-16T00:00:00Z',
    as_of_iso: '2026-10-16T00:00:00Z',
    ...overrides,
  }
}

describe('renterAccountStatementService', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getForRenter', () => {
    it('calls GET /renters/:id/account-statement with query params', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: makeView() } })

      await renterAccountStatementService.getForRenter('renter-1', {
        lease_id: 'lease-1',
        from: '2026-01-01',
        to: '2026-10-16',
      })

      expect(mockGet).toHaveBeenCalledWith('/renters/renter-1/account-statement', {
        params: { lease_id: 'lease-1', from: '2026-01-01', to: '2026-10-16' },
      })
    })

    it('coalesces a null transactions array (Go nil slice -> JSON null)', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: makeView({ transactions: null as any }) } })

      const result = await renterAccountStatementService.getForRenter('renter-1')

      expect(result.transactions).toEqual([])
    })

    it('returns the full ledger view', async () => {
      const view = makeView({ multi_lease_note: 'multiple_active_leases' })
      mockGet.mockResolvedValueOnce({ data: { data: view } })

      const result = await renterAccountStatementService.getForRenter('renter-1')

      expect(result.renter.name).toBe('John Renter')
      expect(result.multi_lease_note).toBe('multiple_active_leases')
    })

    it('propagates errors from the API', async () => {
      mockGet.mockRejectedValueOnce(new Error('404 Not Found'))
      await expect(renterAccountStatementService.getForRenter('missing')).rejects.toThrow('404 Not Found')
    })
  })

  describe('getMine', () => {
    it('calls GET /renters/me/account-statement', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: makeView() } })

      await renterAccountStatementService.getMine()

      expect(mockGet).toHaveBeenCalledWith('/renters/me/account-statement', { params: undefined })
    })
  })

  describe('generatePdf', () => {
    it('calls generateDocument with the renter entity_ref, "renter_account_statement" document_type, language, and forwarded options', async () => {
      mockGenerateDocument.mockResolvedValueOnce({
        document_id: 'doc-1',
        document_number: 'DOC-001',
        pdf_path: '/pdfs/doc-1.pdf',
        download_url: 'https://example.com/doc-1.pdf',
        download_url_expires_at: '2026-10-17T00:00:00Z',
      })

      const result = await renterAccountStatementService.generatePdf('renter-1', 'John Renter', {
        lease_id: 'lease-1',
        from: '2026-01-01',
        to: '2026-10-16',
      })

      expect(mockGenerateDocument).toHaveBeenCalledWith({
        document_type: 'renter_account_statement',
        title: 'Relevé de compte — John Renter',
        entity_ref: 'renter:renter-1',
        language: 'fr',
        data: { lease_id: 'lease-1', from: '2026-01-01', to: '2026-10-16' },
      })
      expect(result.downloadUrl).toBe('https://example.com/doc-1.pdf')
      expect(result.documentId).toBe('doc-1')
    })

    it('omits unset query options from the forwarded data', async () => {
      mockGenerateDocument.mockResolvedValueOnce({
        document_id: 'doc-1',
        document_number: 'DOC-001',
        pdf_path: '/pdfs/doc-1.pdf',
        download_url: 'https://example.com/doc-1.pdf',
        download_url_expires_at: '2026-10-17T00:00:00Z',
      })

      await renterAccountStatementService.generatePdf('renter-1', 'John Renter')

      expect(mockGenerateDocument).toHaveBeenCalledWith(
        expect.objectContaining({ data: {} })
      )
    })

    it('propagates errors from document generation', async () => {
      mockGenerateDocument.mockRejectedValueOnce(new Error('500 Internal Server Error'))
      await expect(renterAccountStatementService.generatePdf('renter-1', 'John')).rejects.toThrow(
        '500 Internal Server Error'
      )
    })
  })

  describe('getPreviewHtml', () => {
    it('calls GET /renters/:id/account-statement/preview with text responseType and query params', async () => {
      mockGet.mockResolvedValueOnce({ data: '<html><body>Statement</body></html>' })

      const result = await renterAccountStatementService.getPreviewHtml('renter-1', {
        lease_id: 'lease-1',
        from: '2026-01-01',
        to: '2026-10-16',
      })

      expect(mockGet).toHaveBeenCalledWith('/renters/renter-1/account-statement/preview', {
        params: { lease_id: 'lease-1', from: '2026-01-01', to: '2026-10-16' },
        responseType: 'text',
      })
      expect(result).toBe('<html><body>Statement</body></html>')
    })

    it('calls with no query params when none given', async () => {
      mockGet.mockResolvedValueOnce({ data: '<html></html>' })

      await renterAccountStatementService.getPreviewHtml('renter-1')

      expect(mockGet).toHaveBeenCalledWith('/renters/renter-1/account-statement/preview', {
        params: undefined,
        responseType: 'text',
      })
    })

    it('propagates errors from the preview fetch', async () => {
      mockGet.mockRejectedValueOnce(new Error('404 Not Found'))
      await expect(renterAccountStatementService.getPreviewHtml('missing')).rejects.toThrow('404 Not Found')
    })
  })

  describe('getMyPreviewHtml', () => {
    it('calls GET /renters/me/account-statement/preview with text responseType', async () => {
      mockGet.mockResolvedValueOnce({ data: '<html><body>Statement</body></html>' })

      const result = await renterAccountStatementService.getMyPreviewHtml()

      expect(mockGet).toHaveBeenCalledWith('/renters/me/account-statement/preview', {
        params: undefined,
        responseType: 'text',
      })
      expect(result).toBe('<html><body>Statement</body></html>')
    })

    it('forwards query params', async () => {
      mockGet.mockResolvedValueOnce({ data: '<html></html>' })

      await renterAccountStatementService.getMyPreviewHtml({ lease_id: 'lease-1' })

      expect(mockGet).toHaveBeenCalledWith('/renters/me/account-statement/preview', {
        params: { lease_id: 'lease-1' },
        responseType: 'text',
      })
    })

    it('propagates errors from the preview fetch', async () => {
      mockGet.mockRejectedValueOnce(new Error('500 Internal Server Error'))
      await expect(renterAccountStatementService.getMyPreviewHtml()).rejects.toThrow('500 Internal Server Error')
    })
  })

  describe('getContentBlob', () => {
    it('calls GET /documents/:id/content with responseType blob and returns the blob', async () => {
      const blob = new Blob(['%PDF-1.4'], { type: 'application/pdf' })
      mockGet.mockResolvedValueOnce({ data: blob })

      const result = await renterAccountStatementService.getContentBlob('doc-1')

      expect(mockGet).toHaveBeenCalledWith('/documents/doc-1/content', { responseType: 'blob' })
      expect(result).toBe(blob)
    })

    it('propagates errors from the content fetch', async () => {
      mockGet.mockRejectedValueOnce(new Error('404 Not Found'))
      await expect(renterAccountStatementService.getContentBlob('doc-missing')).rejects.toThrow('404 Not Found')
    })
  })
})
