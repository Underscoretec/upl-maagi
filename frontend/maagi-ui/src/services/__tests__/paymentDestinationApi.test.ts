/**
 * Unit tests for paymentDestinationApi
 *
 * Key assertions per task:
 *  - Wire bodies are snake_case (payee_type, destination_kind, display_label, is_primary)
 *  - Response mapping: kind→destinationKind, label→displayLabel, verified→isVerified
 *  - kind-specific `details` round-trip (JSONB blob passes through untouched)
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { paymentDestinationApi } from '../paymentDestinationApi'
import type { CreatePaymentDestinationInput, UpdatePaymentDestinationInput } from '../paymentDestinationApi'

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

const bankAccountDetails = {
  bank_name: 'SGBCI',
  account_holder: 'Kofi Atta',
  account_number: '0012345678',
  swift: 'SGBCCIAB',
  bank_branch_code: '01001',
}

const rawDestination = {
  id: 'dest-uuid-1',
  tenant_id: 'tenant-uuid-1',
  payee_type: 'owner',
  payee_id: 'owner-uuid-1',
  payee_name: 'Kofi Atta',
  // Backend uses `kind` (not `destination_kind`) in response
  kind: 'bank_account',
  // Backend uses `label` (not `display_label`) in response
  label: 'Main SGBCI account',
  is_primary: true,
  verified: false,
  verification_method: null,
  verified_at: null,
  verified_by: null,
  details: bankAccountDetails,
  active: true,
  currency: 'XOF',
  created_at: '2026-05-01T10:00:00Z',
  updated_at: '2026-05-01T10:00:00Z',
}

const mobileMoneyDetails = {
  provider: 'wave',
  phone_number: '+2250700000000',
  registered_name: 'Kofi Atta',
}

const rawMobileDestination = {
  ...rawDestination,
  id: 'dest-uuid-2',
  kind: 'mobile_money',
  label: 'Wave Mobile Money',
  is_primary: false,
  details: mobileMoneyDetails,
}

describe('paymentDestinationApi', () => {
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
      const input: CreatePaymentDestinationInput = {
        payeeType: 'owner',
        payeeId: 'owner-uuid-1',
        destinationKind: 'bank_account',
        displayLabel: 'Main SGBCI account',
        isPrimary: true,
        details: bankAccountDetails,
      }

      apiClientMock.post.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue(rawDestination)

      await paymentDestinationApi.create(input)

      const [url, body] = apiClientMock.post.mock.calls[0]
      expect(url).toBe('/payment-destinations')
      // All keys must be snake_case on the wire
      expect(body).toHaveProperty('payee_type', 'owner')
      expect(body).not.toHaveProperty('payeeType')
      expect(body).toHaveProperty('payee_id', 'owner-uuid-1')
      expect(body).not.toHaveProperty('payeeId')
      expect(body).toHaveProperty('destination_kind', 'bank_account')
      expect(body).not.toHaveProperty('destinationKind')
      expect(body).toHaveProperty('display_label', 'Main SGBCI account')
      expect(body).not.toHaveProperty('displayLabel')
      expect(body).toHaveProperty('is_primary', true)
      expect(body).not.toHaveProperty('isPrimary')
      expect(body).toHaveProperty('details', bankAccountDetails)
    })

    it('maps snake_case response to camelCase PaymentDestination', async () => {
      const input: CreatePaymentDestinationInput = {
        payeeType: 'owner',
        payeeId: 'owner-uuid-1',
        destinationKind: 'bank_account',
        displayLabel: 'Main SGBCI account',
        details: bankAccountDetails,
      }

      apiClientMock.post.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue(rawDestination)

      const result = await paymentDestinationApi.create(input)

      expect(result.id).toBe('dest-uuid-1')
      expect(result.tenantId).toBe('tenant-uuid-1')
      expect(result.payeeType).toBe('owner')
      expect(result.payeeId).toBe('owner-uuid-1')
      // `kind` → `destinationKind`
      expect(result.destinationKind).toBe('bank_account')
      // `label` → `displayLabel`
      expect(result.displayLabel).toBe('Main SGBCI account')
      expect(result.isPrimary).toBe(true)
      // `verified` → `isVerified`
      expect(result.isVerified).toBe(false)
      expect(result.verificationMethod).toBeNull()
      expect(result.active).toBe(true)
    })

    it('round-trips kind-specific details blob without modification', async () => {
      const input: CreatePaymentDestinationInput = {
        payeeType: 'owner',
        payeeId: 'owner-uuid-1',
        destinationKind: 'mobile_money',
        displayLabel: 'Wave Mobile Money',
        details: mobileMoneyDetails,
      }

      apiClientMock.post.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue(rawMobileDestination)

      const result = await paymentDestinationApi.create(input)

      expect(result.destinationKind).toBe('mobile_money')
      expect(result.details).toEqual(mobileMoneyDetails)
    })
  })

  // ─── listForPayee ─────────────────────────────────────────────────────────

  describe('listForPayee', () => {
    it('sends snake_case query params', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ items: [rawDestination, rawMobileDestination], total: 2 })

      await paymentDestinationApi.listForPayee('owner', 'owner-uuid-1')

      const [url, config] = apiClientMock.get.mock.calls[0]
      expect(url).toBe('/payment-destinations')
      expect(config.params).toHaveProperty('payee_type', 'owner')
      expect(config.params).not.toHaveProperty('payeeType')
      expect(config.params).toHaveProperty('payee_id', 'owner-uuid-1')
      expect(config.params).not.toHaveProperty('payeeId')
    })

    it('returns array of camelCase PaymentDestination', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ items: [rawDestination, rawMobileDestination], total: 2 })

      const result = await paymentDestinationApi.listForPayee('owner', 'owner-uuid-1')

      expect(result).toHaveLength(2)
      expect(result[0].destinationKind).toBe('bank_account')
      expect(result[0].displayLabel).toBe('Main SGBCI account')
      expect(result[1].destinationKind).toBe('mobile_money')
      expect(result[1].details).toEqual(mobileMoneyDetails)
    })
  })

  // ─── getById ──────────────────────────────────────────────────────────────

  describe('getById', () => {
    it('calls correct URL and maps response', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue(rawDestination)

      const result = await paymentDestinationApi.getById('dest-uuid-1')

      expect(apiClientMock.get).toHaveBeenCalledWith('/payment-destinations/dest-uuid-1')
      expect(result.id).toBe('dest-uuid-1')
      expect(result.destinationKind).toBe('bank_account')
      expect(result.numberChangedAt).toBeNull()
    })

    it('maps number_changed_at', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ ...rawDestination, number_changed_at: '2026-12-01T09:30:00Z' })

      const result = await paymentDestinationApi.getById('dest-uuid-1')

      expect(result.numberChangedAt).toBe('2026-12-01T09:30:00Z')
    })
  })

  // ─── history / details ────────────────────────────────────────────────────

  describe('history', () => {
    it('maps the entries to camelCase, empty when null', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue([
        { id: 'c2', action: 'viewed', changed_by: 'u1', changed_by_name: 'Awa Koné', changed_at: '2026-12-13T10:00:00Z', changes: {} },
        { id: 'c1', action: 'updated', changed_at: '2026-12-12T10:00:00Z', changes: { account_number: { from: '••••0008', to: '••••1234' } } },
      ])

      const result = await paymentDestinationApi.history('dest-uuid-1')

      expect(apiClientMock.get).toHaveBeenCalledWith('/payment-destinations/dest-uuid-1/history')
      expect(result[0]).toEqual({ id: 'c2', action: 'viewed', changedBy: 'u1', changedByName: 'Awa Koné', changedAt: '2026-12-13T10:00:00Z', changes: {} })
      expect(result[1].changedBy).toBeNull()
      expect(result[1].changedByName).toBe('')
      expect(result[1].changes.account_number).toEqual({ from: '••••0008', to: '••••1234' })

      handleApiResponseMock.mockReturnValue(null)
      expect(await paymentDestinationApi.history('dest-uuid-1')).toEqual([])
    })
  })

  describe('getDetails', () => {
    it('returns the full details', async () => {
      apiClientMock.get.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ id: 'dest-uuid-1', details: { account_number: '0012345678' } })

      const result = await paymentDestinationApi.getDetails('dest-uuid-1')

      expect(apiClientMock.get).toHaveBeenCalledWith('/payment-destinations/dest-uuid-1/details')
      expect(result).toEqual({ account_number: '0012345678' })
    })
  })

  // ─── update ───────────────────────────────────────────────────────────────

  describe('update', () => {
    it('sends snake_case body to the wire', async () => {
      const edits: UpdatePaymentDestinationInput = {
        displayLabel: 'Renamed label',
        isPrimary: false,
        details: { ...bankAccountDetails, account_number: '9999999999' },
      }

      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ ...rawDestination, label: 'Renamed label', is_primary: false })

      await paymentDestinationApi.update('dest-uuid-1', edits)

      const [url, body] = apiClientMock.patch.mock.calls[0]
      expect(url).toBe('/payment-destinations/dest-uuid-1')
      expect(body).toHaveProperty('display_label', 'Renamed label')
      expect(body).not.toHaveProperty('displayLabel')
      expect(body).toHaveProperty('is_primary', false)
      expect(body).not.toHaveProperty('isPrimary')
      expect(body).toHaveProperty('details')
    })

    it('maps updated response to camelCase', async () => {
      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({ ...rawDestination, label: 'Renamed label', is_primary: false })

      const result = await paymentDestinationApi.update('dest-uuid-1', { displayLabel: 'Renamed label' })

      expect(result.displayLabel).toBe('Renamed label')
      expect(result.isPrimary).toBe(false)
    })
  })

  // ─── verify ───────────────────────────────────────────────────────────────

  describe('verify', () => {
    it('sends method in wire body and maps verified response', async () => {
      apiClientMock.patch.mockResolvedValue({})
      handleApiResponseMock.mockReturnValue({
        ...rawDestination,
        verified: true,
        verification_method: 'manual_review',
        verified_at: '2026-05-03T12:00:00Z',
      })

      const result = await paymentDestinationApi.verify('dest-uuid-1', 'manual_review')

      const [url, body] = apiClientMock.patch.mock.calls[0]
      expect(url).toBe('/payment-destinations/dest-uuid-1')
      expect(body).toEqual({ action: 'verify', method: 'manual_review' })

      expect(result.isVerified).toBe(true)
      expect(result.verificationMethod).toBe('manual_review')
      expect(result.verifiedAt).toBe('2026-05-03T12:00:00Z')
    })
  })

  // ─── softDelete ───────────────────────────────────────────────────────────

  describe('softDelete', () => {
    it('calls DELETE endpoint and returns void', async () => {
      apiClientMock.delete.mockResolvedValue({ status: 204 })

      await paymentDestinationApi.softDelete('dest-uuid-1')

      expect(apiClientMock.delete).toHaveBeenCalledWith('/payment-destinations/dest-uuid-1')
    })
  })
})
