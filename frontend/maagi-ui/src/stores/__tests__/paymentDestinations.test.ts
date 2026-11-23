/**
 * Unit tests for usePaymentDestinationsStore
 *
 * Key assertions per task:
 *  - destinationsByPayee keyed by `${payeeType}:${payeeId}`
 *  - create refreshes the map entry for that payee
 *  - getForPayee returns [] when not yet fetched
 *  - API failure sets error without re-throwing
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { usePaymentDestinationsStore, payeeKey } from '../paymentDestinations'
import type { PaymentDestination } from '../paymentDestinations'

// Mock the API module
vi.mock('@/services/paymentDestinationApi', () => ({
  paymentDestinationApi: {
    listForPayee: vi.fn(),
    getById: vi.fn(),
    create: vi.fn(),
    update: vi.fn(),
    verify: vi.fn(),
    softDelete: vi.fn(),
  },
}))

// ─── Fixtures ─────────────────────────────────────────────────────────────────

function makeDestination(overrides: Partial<PaymentDestination> = {}): PaymentDestination {
  return {
    id: 'dest-uuid-1',
    tenantId: 'tenant-uuid-1',
    payeeType: 'owner',
    payeeId: 'owner-uuid-1',
    destinationKind: 'bank_account',
    displayLabel: 'Main account',
    isPrimary: true,
    isVerified: false,
    verificationMethod: null,
    verifiedAt: null,
    details: { bank_name: 'SGBCI', account_number: '0012345678' },
    active: true,
    createdAt: '2026-05-01T10:00:00Z',
    updatedAt: '2026-05-01T10:00:00Z',
    ...overrides,
  }
}

describe('usePaymentDestinationsStore', () => {
  let store: ReturnType<typeof usePaymentDestinationsStore>
  let apiMock: Record<string, ReturnType<typeof vi.fn>>

  beforeEach(async () => {
    setActivePinia(createPinia())
    store = usePaymentDestinationsStore()
    vi.clearAllMocks()
    const mod = await import('@/services/paymentDestinationApi')
    apiMock = mod.paymentDestinationApi as unknown as Record<string, ReturnType<typeof vi.fn>>
  })

  // ─── initial state ────────────────────────────────────────────────────────

  describe('initial state', () => {
    it('has an empty destinations map, loading=false, error=null', () => {
      expect(store.destinationsByPayee.size).toBe(0)
      expect(store.loading).toBe(false)
      expect(store.error).toBeNull()
    })
  })

  // ─── payeeKey helper ──────────────────────────────────────────────────────

  describe('payeeKey helper', () => {
    it('produces a colon-delimited key', () => {
      expect(payeeKey('owner', 'owner-uuid-1')).toBe('owner:owner-uuid-1')
      expect(payeeKey('vendor', 'vendor-uuid-2')).toBe('vendor:vendor-uuid-2')
    })
  })

  // ─── getForPayee ──────────────────────────────────────────────────────────

  describe('getForPayee', () => {
    it('returns empty array when payee not yet fetched', () => {
      const result = store.getForPayee('owner', 'owner-uuid-1')
      expect(result).toEqual([])
    })

    it('returns cached list after fetchForPayee', async () => {
      const d = makeDestination()
      apiMock.listForPayee.mockResolvedValue([d])

      await store.fetchForPayee('owner', 'owner-uuid-1')
      const result = store.getForPayee('owner', 'owner-uuid-1')

      expect(result).toHaveLength(1)
      expect(result[0].id).toBe('dest-uuid-1')
    })
  })

  // ─── fetchForPayee ────────────────────────────────────────────────────────

  describe('fetchForPayee', () => {
    it('populates the map keyed by payeeType:payeeId', async () => {
      const d = makeDestination({ id: 'dest-1' })
      apiMock.listForPayee.mockResolvedValue([d])

      await store.fetchForPayee('owner', 'owner-uuid-1')

      expect(store.destinationsByPayee.has('owner:owner-uuid-1')).toBe(true)
      expect(store.destinationsByPayee.get('owner:owner-uuid-1')).toHaveLength(1)
    })

    it('keeps separate entries for different payees', async () => {
      const dOwner = makeDestination({ id: 'dest-owner', payeeType: 'owner', payeeId: 'owner-uuid-1' })
      const dVendor = makeDestination({ id: 'dest-vendor', payeeType: 'vendor', payeeId: 'vendor-uuid-1' })

      apiMock.listForPayee
        .mockResolvedValueOnce([dOwner])
        .mockResolvedValueOnce([dVendor])

      await store.fetchForPayee('owner', 'owner-uuid-1')
      await store.fetchForPayee('vendor', 'vendor-uuid-1')

      expect(store.destinationsByPayee.get('owner:owner-uuid-1')?.[0].id).toBe('dest-owner')
      expect(store.destinationsByPayee.get('vendor:vendor-uuid-1')?.[0].id).toBe('dest-vendor')
    })

    it('clears loading and sets error without re-throwing on failure', async () => {
      apiMock.listForPayee.mockRejectedValue({ code: 'DESTINATION_LIST_FORBIDDEN' })

      await expect(store.fetchForPayee('owner', 'owner-uuid-1')).resolves.toBeUndefined()

      expect(store.error).toBe('DESTINATION_LIST_FORBIDDEN')
      expect(store.loading).toBe(false)
    })
  })

  // ─── create ───────────────────────────────────────────────────────────────

  describe('create', () => {
    it('creates destination and refreshes the payee cache', async () => {
      const input = {
        payeeType: 'owner' as const,
        payeeId: 'owner-uuid-1',
        destinationKind: 'bank_account' as const,
        displayLabel: 'Main account',
        details: { bank_name: 'SGBCI', account_number: '0012345678' },
      }
      const created = makeDestination()
      apiMock.create.mockResolvedValue(created)
      apiMock.listForPayee.mockResolvedValue([created])

      const result = await store.create(input)

      expect(result).toEqual(created)
      expect(apiMock.create).toHaveBeenCalledTimes(1)
      expect(apiMock.listForPayee).toHaveBeenCalledWith('owner', 'owner-uuid-1')
      expect(store.destinationsByPayee.get('owner:owner-uuid-1')).toHaveLength(1)
    })

    it('returns null and sets error on API failure', async () => {
      apiMock.create.mockRejectedValue({ code: 'INVALID_DESTINATION_KIND' })
      apiMock.listForPayee.mockResolvedValue([])

      const result = await store.create({
        payeeType: 'owner',
        payeeId: 'owner-uuid-1',
        destinationKind: 'bank_account',
        displayLabel: 'Bad',
        details: {},
      })

      expect(result).toBeNull()
      expect(store.error).toBe('INVALID_DESTINATION_KIND')
    })
  })

  // ─── update ───────────────────────────────────────────────────────────────

  describe('update', () => {
    it('refreshes the payee cache after update', async () => {
      const d = makeDestination({ id: 'dest-1' })
      const updated = { ...d, displayLabel: 'Renamed' }
      apiMock.update.mockResolvedValue(updated)
      apiMock.listForPayee.mockResolvedValue([updated])

      const result = await store.update('dest-1', 'owner:owner-uuid-1', { displayLabel: 'Renamed' })

      expect(result?.displayLabel).toBe('Renamed')
      expect(apiMock.listForPayee).toHaveBeenCalledWith('owner', 'owner-uuid-1')
    })

    it('sets error without re-throwing on failure', async () => {
      apiMock.update.mockRejectedValue({ code: 'DESTINATION_NOT_FOUND' })
      apiMock.listForPayee.mockResolvedValue([])

      const result = await store.update('bad-id', 'owner:owner-uuid-1', { displayLabel: 'x' })

      expect(result).toBeNull()
      expect(store.error).toBe('DESTINATION_NOT_FOUND')
    })
  })

  // ─── verify ───────────────────────────────────────────────────────────────

  describe('verify', () => {
    it('marks destination verified and refreshes payee cache', async () => {
      const d = makeDestination()
      const verified = { ...d, isVerified: true, verificationMethod: 'manual_review' }
      apiMock.verify.mockResolvedValue(verified)
      apiMock.listForPayee.mockResolvedValue([verified])

      const result = await store.verify('dest-uuid-1', 'owner:owner-uuid-1', 'manual_review')

      expect(result?.isVerified).toBe(true)
      expect(result?.verificationMethod).toBe('manual_review')
      expect(apiMock.listForPayee).toHaveBeenCalledWith('owner', 'owner-uuid-1')
    })

    it('sets error without re-throwing on failure', async () => {
      apiMock.verify.mockRejectedValue({ message: 'Verification service unavailable' })
      apiMock.listForPayee.mockResolvedValue([])

      const result = await store.verify('dest-uuid-1', 'owner:owner-uuid-1', 'manual_review')

      expect(result).toBeNull()
      expect(store.error).toBe('Verification service unavailable')
    })
  })

  // ─── softDelete ───────────────────────────────────────────────────────────

  describe('softDelete', () => {
    it('soft-deletes and refreshes payee cache', async () => {
      const d = makeDestination({ id: 'dest-1', active: true })
      const deleted = { ...d, active: false }
      apiMock.softDelete.mockResolvedValue(undefined)
      apiMock.listForPayee.mockResolvedValue([deleted])

      const result = await store.softDelete('dest-1', 'owner:owner-uuid-1')

      expect(result).toBe(true)
      expect(apiMock.softDelete).toHaveBeenCalledWith('dest-1')
      expect(apiMock.listForPayee).toHaveBeenCalledWith('owner', 'owner-uuid-1')
    })

    it('returns false and sets error on API failure', async () => {
      apiMock.softDelete.mockRejectedValue({ code: 'DESTINATION_NOT_FOUND' })
      apiMock.listForPayee.mockResolvedValue([])

      const result = await store.softDelete('bad-id', 'owner:owner-uuid-1')

      expect(result).toBe(false)
      expect(store.error).toBe('DESTINATION_NOT_FOUND')
    })
  })

  // ─── clearError ───────────────────────────────────────────────────────────

  describe('clearError', () => {
    it('clears error value', () => {
      store.error = 'SOME_ERROR'
      store.clearError()
      expect(store.error).toBeNull()
    })
  })
})
