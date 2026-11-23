/**
 * Unit tests for disbursementApi
 *
 * Key assertions per task:
 *  - Wire bodies are snake_case (payee_type not payeeType, etc.)
 *  - transition() body contains the `action` field
 *  - updateDraft() body does NOT contain the `action` field
 *  - Response mapping converts snake_case raw → camelCase TS types
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { disbursementApi } from '../disbursementApi'
import type { CreateDisbursementInput, TransitionInput, DraftEditInput } from '../disbursementApi'

// Mock apiClient module
vi.mock('../apiClient', () => ({
  apiClient: {
    get: vi.fn(),
    post: vi.fn(),
    patch: vi.fn(),
    delete: vi.fn(),
  },
  handleApiResponse: vi.fn(),
}))

// ─── Shared fixtures ─────────────────────────────────────────────────────────

const rawDisbursement = {
  id: 'disb-uuid-1',
  tenant_id: 'tenant-uuid-1',
  payee_type: 'owner',
  payee_id: 'owner-uuid-1',
  payee_snapshot: { name: 'Kofi Atta' },
  amount: { amount: 540000, currency: 'XOF' },
  method: 'bank_transfer',
  destination_id: 'dest-uuid-1',
  destination_snapshot: null,
  reference_period_start: '2026-01-01',
  reference_period_end: '2026-01-31',
  linked_artefact_type: 'statement',
  linked_artefact_id: 'stmt-uuid-1',
  status: 'draft',
  notes: 'January payout',
  signature_requested_at: null,
  deposited_at: null,
  deposit_document_id: null,
  confirmed_at: null,
  confirmation_document_id: null,
  validated_at: null,
  validated_by: null,
  cancelled_at: null,
  cancellation_reason: null,
  failed_at: null,
  failure_reason: null,
  created_at: '2026-05-01T10:00:00Z',
  updated_at: '2026-05-01T10:00:00Z',
}

const rawKPIs = {
  pending_signature_count: 3,
  pending_signature_total: 1500000,
  pending_deposit_count: 2,
  pending_deposit_total: 800000,
  pending_confirmation_count: 1,
  pending_confirmation_total: 400000,
  pending_validation_count: 5,
  pending_validation_total: 2000000,
  due_within_7d_count: 4,
  due_within_7d_total: 1200000,
  currency: 'XOF',
}

describe('disbursementApi', () => {
  let apiClientMock: Record<string, ReturnType<typeof vi.fn>>
  let handleApiResponseMock: ReturnType<typeof vi.fn>

  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('../apiClient')
    apiClientMock = mod.apiClient as unknown as Record<string, ReturnType<typeof vi.fn>>
    handleApiResponseMock = mod.handleApiResponse as ReturnType<typeof vi.fn>
  })

  // ─── create ──────────────────────────────────────────────────────────────

  describe('create', () => {
    it('sends snake_case body to the wire', async () => {
      const input: CreateDisbursementInput = {
        payeeType: 'owner',
        payeeId: 'owner-uuid-1',
        amount: { amount: 540000, currency: 'XOF' },
        method: 'bank_transfer',
        destinationId: 'dest-uuid-1',
        referencePeriodStart: '2026-01-01',
        referencePeriodEnd: '2026-01-31',
        linkedArtefactType: 'statement',
        linkedArtefactId: 'stmt-uuid-1',
        notes: 'January payout',
      }

      const mockAxiosResponse = { data: { success: true, data: rawDisbursement } }
      apiClientMock.post.mockResolvedValue(mockAxiosResponse)
      handleApiResponseMock.mockReturnValue(rawDisbursement)

      await disbursementApi.create(input)

      const [url, body] = apiClientMock.post.mock.calls[0]
      expect(url).toBe('/disbursements')
      // Wire body must use snake_case keys — not camelCase
      expect(body).toHaveProperty('payee_type', 'owner')
      expect(body).not.toHaveProperty('payeeType')
      expect(body).toHaveProperty('payee_id', 'owner-uuid-1')
      expect(body).not.toHaveProperty('payeeId')
      expect(body).toHaveProperty('destination_id', 'dest-uuid-1')
      expect(body).not.toHaveProperty('destinationId')
      expect(body).toHaveProperty('reference_period_start', '2026-01-01')
      expect(body).not.toHaveProperty('referencePeriodStart')
      expect(body).toHaveProperty('linked_artefact_type', 'statement')
      expect(body).not.toHaveProperty('linkedArtefactType')
      expect(body.amount).toEqual({ amount: 540000, currency: 'XOF' })
    })

    it('maps snake_case response to camelCase Disbursement', async () => {
      const input: CreateDisbursementInput = {
        payeeType: 'owner',
        payeeId: 'owner-uuid-1',
        amount: { amount: 540000, currency: 'XOF' },
        method: 'bank_transfer',
      }

      apiClientMock.post.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue(rawDisbursement)

      const result = await disbursementApi.create(input)

      expect(result.id).toBe('disb-uuid-1')
      expect(result.tenantId).toBe('tenant-uuid-1')
      expect(result.payeeType).toBe('owner')
      expect(result.payeeId).toBe('owner-uuid-1')
      expect(result.method).toBe('bank_transfer')
      expect(result.status).toBe('draft')
      expect(result.amount).toEqual({ amount: 540000, currency: 'XOF' })
      expect(result.referencePeriodStart).toBe('2026-01-01')
      // pendingSignatureAt maps from signature_requested_at
      expect(result.pendingSignatureAt).toBeNull()
      expect(result.cancelReason).toBeNull()
    })

    it('omits optional fields when not provided', async () => {
      const input: CreateDisbursementInput = {
        payeeType: 'vendor',
        payeeId: 'vendor-uuid-1',
        amount: { amount: 100000, currency: 'XOF' },
        method: 'cash',
      }

      apiClientMock.post.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ ...rawDisbursement, payee_type: 'vendor' })

      await disbursementApi.create(input)

      const [, body] = apiClientMock.post.mock.calls[0]
      expect(body).not.toHaveProperty('destination_id')
      expect(body).not.toHaveProperty('reference_period_start')
      expect(body).not.toHaveProperty('linked_artefact_type')
      expect(body).not.toHaveProperty('notes')
    })
  })

  // ─── list ─────────────────────────────────────────────────────────────────

  describe('list', () => {
    const rawList = {
      items: [rawDisbursement],
      total: 1,
      page: 1,
      page_size: 25,
      total_pages: 1,
      has_next: false,
      has_previous: false,
    }

    it('sends snake_case query params', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue(rawList)

      await disbursementApi.list({
        payeeType: 'owner',
        payeeId: 'owner-uuid-1',
        status: 'draft',
        dateFrom: '2026-01-01',
        dateTo: '2026-01-31',
        amountMin: 100,
        amountMax: 1000000,
        pageSize: 50,
      })

      const [, config] = apiClientMock.get.mock.calls[0]
      expect(config.params).toHaveProperty('payee_type', 'owner')
      expect(config.params).not.toHaveProperty('payeeType')
      expect(config.params).toHaveProperty('payee_id', 'owner-uuid-1')
      expect(config.params).not.toHaveProperty('payeeId')
      expect(config.params).toHaveProperty('date_from', '2026-01-01')
      expect(config.params).not.toHaveProperty('dateFrom')
      expect(config.params).toHaveProperty('date_to', '2026-01-31')
      expect(config.params).toHaveProperty('amount_min', 100)
      expect(config.params).toHaveProperty('amount_max', 1000000)
      expect(config.params).toHaveProperty('page_size', 50)
      expect(config.params).not.toHaveProperty('pageSize')
    })

    it('maps response list to camelCase DisbursementListResponse', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue(rawList)

      const result = await disbursementApi.list()

      expect(result.items).toHaveLength(1)
      expect(result.items[0].id).toBe('disb-uuid-1')
      expect(result.total).toBe(1)
      expect(result.pageSize).toBe(25)
      expect(result.totalPages).toBe(1)
      expect(result.hasNext).toBe(false)
      expect(result.hasPrevious).toBe(false)
    })
  })

  // ─── getById ──────────────────────────────────────────────────────────────

  describe('getById', () => {
    it('calls the correct URL and maps response', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue(rawDisbursement)

      const result = await disbursementApi.getById('disb-uuid-1')

      expect(apiClientMock.get).toHaveBeenCalledWith('/disbursements/disb-uuid-1')
      expect(result.id).toBe('disb-uuid-1')
      expect(result.status).toBe('draft')
    })
  })

  // ─── transition ───────────────────────────────────────────────────────────

  describe('transition', () => {
    it('body contains the action field', async () => {
      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ ...rawDisbursement, status: 'pending_signature' })

      const input: TransitionInput = { action: 'request_signature' }
      await disbursementApi.transition('disb-uuid-1', input)

      const [url, body] = apiClientMock.patch.mock.calls[0]
      expect(url).toBe('/disbursements/disb-uuid-1')
      expect(body).toHaveProperty('action', 'request_signature')
    })

    it('maps snake_case transition payloads to snake_case wire body', async () => {
      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ ...rawDisbursement, status: 'deposited' })

      const input: TransitionInput = {
        action: 'mark_deposited',
        depositDocumentId: 'doc-uuid-1',
      }
      await disbursementApi.transition('disb-uuid-1', input)

      const [, body] = apiClientMock.patch.mock.calls[0]
      expect(body).toHaveProperty('action', 'mark_deposited')
      expect(body).toHaveProperty('deposit_document_id', 'doc-uuid-1')
      expect(body).not.toHaveProperty('depositDocumentId')
    })

    it('sends reason in snake_case wire body', async () => {
      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ ...rawDisbursement, status: 'cancelled' })

      await disbursementApi.transition('disb-uuid-1', {
        action: 'cancel',
        reason: 'Duplicate disbursement',
      })

      const [, body] = apiClientMock.patch.mock.calls[0]
      expect(body).toHaveProperty('action', 'cancel')
      expect(body).toHaveProperty('reason', 'Duplicate disbursement')
    })

    it('maps response to updated Disbursement', async () => {
      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({
        ...rawDisbursement,
        status: 'pending_signature',
        signature_requested_at: '2026-05-02T09:00:00Z',
      })

      const result = await disbursementApi.transition('disb-uuid-1', { action: 'request_signature' })

      expect(result.status).toBe('pending_signature')
      expect(result.pendingSignatureAt).toBe('2026-05-02T09:00:00Z')
    })
  })

  // ─── updateDraft ──────────────────────────────────────────────────────────

  describe('updateDraft', () => {
    it('body does NOT contain the action field', async () => {
      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ ...rawDisbursement, notes: 'Updated notes' })

      const edits: DraftEditInput = { notes: 'Updated notes' }
      await disbursementApi.updateDraft('disb-uuid-1', edits)

      const [url, body] = apiClientMock.patch.mock.calls[0]
      expect(url).toBe('/disbursements/disb-uuid-1')
      expect(body).not.toHaveProperty('action')
    })

    it('sends amount as snake_case nested object', async () => {
      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ ...rawDisbursement, amount: { amount: 600000, currency: 'XOF' } })

      await disbursementApi.updateDraft('disb-uuid-1', {
        amount: { amount: 600000, currency: 'XOF' },
        destinationId: 'new-dest-uuid',
      })

      const [, body] = apiClientMock.patch.mock.calls[0]
      expect(body).not.toHaveProperty('action')
      expect(body).toHaveProperty('amount', { amount: 600000, currency: 'XOF' })
      expect(body).toHaveProperty('destination_id', 'new-dest-uuid')
      expect(body).not.toHaveProperty('destinationId')
    })

    it('maps response to updated Disbursement', async () => {
      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({
        ...rawDisbursement,
        notes: 'Updated notes',
        amount: { amount: 600000, currency: 'XOF' },
      })

      const result = await disbursementApi.updateDraft('disb-uuid-1', {
        notes: 'Updated notes',
        amount: { amount: 600000, currency: 'XOF' },
      })

      expect(result.notes).toBe('Updated notes')
      expect(result.amount).toEqual({ amount: 600000, currency: 'XOF' })
    })
  })

  // ─── getKPIs ──────────────────────────────────────────────────────────────

  describe('getKPIs', () => {
    it('calls /disbursements/kpis and maps snake_case response to camelCase', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue(rawKPIs)

      const result = await disbursementApi.getKPIs()

      expect(apiClientMock.get).toHaveBeenCalledWith('/disbursements/kpis')
      expect(result.pendingSignatureCount).toBe(3)
      expect(result.pendingSignatureTotal).toBe(1500000)
      expect(result.pendingDepositCount).toBe(2)
      expect(result.pendingDepositTotal).toBe(800000)
      expect(result.pendingConfirmationCount).toBe(1)
      expect(result.pendingConfirmationTotal).toBe(400000)
      expect(result.pendingValidationCount).toBe(5)
      expect(result.pendingValidationTotal).toBe(2000000)
      expect(result.dueWithin7dCount).toBe(4)
      expect(result.dueWithin7dTotal).toBe(1200000)
      expect(result.currency).toBe('XOF')
    })
  })
})
