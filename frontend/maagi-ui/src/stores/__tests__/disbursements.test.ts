/**
 * Unit tests for useDisbursementsStore
 *
 * Key assertions per task:
 *  - fetchList updates items + pagination + clears loading
 *  - transition updates the targeted item in items (immutable replacement)
 *  - API failure sets error without re-throwing
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useDisbursementsStore } from '../disbursements'
import type { Disbursement, DisbursementKPIs } from '../disbursements'

// Mock the API module
vi.mock('@/services/disbursementApi', () => ({
  disbursementApi: {
    list: vi.fn(),
    getById: vi.fn(),
    getKPIs: vi.fn(),
    create: vi.fn(),
    transition: vi.fn(),
    updateDraft: vi.fn(),
  },
}))

// ─── Fixtures ─────────────────────────────────────────────────────────────────

function makeDisbursement(overrides: Partial<Disbursement> = {}): Disbursement {
  return {
    id: 'disb-uuid-1',
    tenantId: 'tenant-uuid-1',
    payeeType: 'owner',
    payeeId: 'owner-uuid-1',
    payeeSnapshot: {},
    amount: { amount: 540000, currency: 'XOF' },
    method: 'bank_transfer',
    destinationId: null,
    destinationSnapshot: null,
    referencePeriodStart: null,
    referencePeriodEnd: null,
    linkedArtefactType: null,
    linkedArtefactId: null,
    status: 'draft',
    notes: '',
    pendingSignatureAt: null,
    depositedAt: null,
    depositDocumentId: null,
    confirmedAt: null,
    confirmationDocumentId: null,
    validatedAt: null,
    validatedBy: null,
    cancelledAt: null,
    cancelReason: null,
    failedAt: null,
    failureReason: null,
    createdAt: '2026-05-01T10:00:00Z',
    updatedAt: '2026-05-01T10:00:00Z',
    ...overrides,
  }
}

function makeKPIs(overrides: Partial<DisbursementKPIs> = {}): DisbursementKPIs {
  return {
    pendingSignatureCount: 3,
    pendingSignatureTotal: 1500000,
    pendingDepositCount: 2,
    pendingDepositTotal: 800000,
    pendingConfirmationCount: 1,
    pendingConfirmationTotal: 400000,
    pendingValidationCount: 5,
    pendingValidationTotal: 2000000,
    dueWithin7dCount: 4,
    dueWithin7dTotal: 1200000,
    currency: 'XOF',
    ...overrides,
  }
}

const makeListResponse = (items: Disbursement[]) => ({
  items,
  total: items.length,
  page: 1,
  pageSize: 25,
  totalPages: 1,
  hasNext: false,
  hasPrevious: false,
})

describe('useDisbursementsStore', () => {
  let store: ReturnType<typeof useDisbursementsStore>
  let apiMock: Record<string, ReturnType<typeof vi.fn>>

  beforeEach(async () => {
    setActivePinia(createPinia())
    store = useDisbursementsStore()
    vi.clearAllMocks()
    const mod = await import('@/services/disbursementApi')
    apiMock = mod.disbursementApi as unknown as Record<string, ReturnType<typeof vi.fn>>
  })

  // ─── initial state ────────────────────────────────────────────────────────

  describe('initial state', () => {
    it('has correct defaults', () => {
      expect(store.items).toEqual([])
      expect(store.currentDisbursement).toBeNull()
      expect(store.kpis).toBeNull()
      expect(store.filters).toEqual({ page: 1, pageSize: 25 })
      expect(store.pagination).toBeNull()
      expect(store.loading).toBe(false)
      expect(store.error).toBeNull()
    })
  })

  // ─── fetchList ────────────────────────────────────────────────────────────

  describe('fetchList', () => {
    it('updates items and pagination, clears loading on success', async () => {
      const d1 = makeDisbursement({ id: 'disb-1' })
      const d2 = makeDisbursement({ id: 'disb-2', status: 'pending_signature' })
      apiMock.list.mockResolvedValue(makeListResponse([d1, d2]))

      await store.fetchList()

      expect(store.items).toHaveLength(2)
      expect(store.items[0].id).toBe('disb-1')
      expect(store.items[1].status).toBe('pending_signature')
      expect(store.pagination).toEqual({
        total: 2,
        page: 1,
        pageSize: 25,
        totalPages: 1,
        hasNext: false,
        hasPrevious: false,
      })
      expect(store.loading).toBe(false)
      expect(store.error).toBeNull()
    })

    it('merges filter patch into current filters', async () => {
      apiMock.list.mockResolvedValue(makeListResponse([]))

      await store.fetchList({ payeeType: 'owner', status: 'draft' })

      expect(store.filters.payeeType).toBe('owner')
      expect(store.filters.status).toBe('draft')
      // Default page should be preserved
      expect(store.filters.page).toBe(1)
    })

    it('sets error and clears loading on API failure without re-throwing', async () => {
      apiMock.list.mockRejectedValue({ message: 'Network error' })

      await expect(store.fetchList()).resolves.toBeUndefined()

      expect(store.error).toBe('Network error')
      expect(store.loading).toBe(false)
    })

    it('surfaces backend error code in error.value when present', async () => {
      apiMock.list.mockRejectedValue({ code: 'DISBURSEMENT_LIST_FORBIDDEN', message: 'Forbidden' })

      await store.fetchList()

      expect(store.error).toBe('DISBURSEMENT_LIST_FORBIDDEN')
    })
  })

  // ─── fetchById ────────────────────────────────────────────────────────────

  describe('fetchById', () => {
    it('populates currentDisbursement on success', async () => {
      const d = makeDisbursement({ id: 'disb-uuid-1' })
      apiMock.getById.mockResolvedValue(d)

      await store.fetchById('disb-uuid-1')

      expect(store.currentDisbursement).toEqual(d)
      expect(store.loading).toBe(false)
    })

    it('sets error on failure without re-throwing', async () => {
      apiMock.getById.mockRejectedValue({ code: 'DISBURSEMENT_NOT_FOUND' })

      await expect(store.fetchById('bad-id')).resolves.toBeUndefined()

      expect(store.error).toBe('DISBURSEMENT_NOT_FOUND')
      expect(store.currentDisbursement).toBeNull()
    })
  })

  // ─── fetchKPIs ────────────────────────────────────────────────────────────

  describe('fetchKPIs', () => {
    it('populates kpis on success', async () => {
      const kpis = makeKPIs()
      apiMock.getKPIs.mockResolvedValue(kpis)

      await store.fetchKPIs()

      expect(store.kpis).toEqual(kpis)
      expect(store.loading).toBe(false)
    })

    it('sets error on failure without re-throwing', async () => {
      apiMock.getKPIs.mockRejectedValue(new Error('KPI fetch failed'))

      await expect(store.fetchKPIs()).resolves.toBeUndefined()

      expect(store.error).toBe('KPI fetch failed')
    })
  })

  // ─── create ───────────────────────────────────────────────────────────────

  describe('create', () => {
    it('creates disbursement and refreshes list + KPIs', async () => {
      const created = makeDisbursement()
      apiMock.create.mockResolvedValue(created)
      apiMock.list.mockResolvedValue(makeListResponse([created]))
      apiMock.getKPIs.mockResolvedValue(makeKPIs())

      const result = await store.create({
        payeeType: 'owner',
        payeeId: 'owner-uuid-1',
        amount: { amount: 540000, currency: 'XOF' },
        method: 'bank_transfer',
      })

      expect(result).toEqual(created)
      expect(apiMock.create).toHaveBeenCalledTimes(1)
      expect(apiMock.list).toHaveBeenCalledTimes(1)
      expect(apiMock.getKPIs).toHaveBeenCalledTimes(1)
    })

    it('returns null and sets error on API failure', async () => {
      apiMock.create.mockRejectedValue({ code: 'AMOUNT_INVALID' })
      apiMock.list.mockResolvedValue(makeListResponse([]))
      apiMock.getKPIs.mockResolvedValue(makeKPIs())

      const result = await store.create({
        payeeType: 'owner',
        payeeId: 'owner-uuid-1',
        amount: { amount: -1, currency: 'XOF' },
        method: 'bank_transfer',
      })

      expect(result).toBeNull()
      expect(store.error).toBe('AMOUNT_INVALID')
    })
  })

  // ─── transition ───────────────────────────────────────────────────────────

  describe('transition', () => {
    it('updates the targeted item in items (immutable replacement)', async () => {
      const d1 = makeDisbursement({ id: 'disb-1', status: 'draft' })
      const d2 = makeDisbursement({ id: 'disb-2', status: 'draft' })
      store.items = [d1, d2]

      const updated = { ...d1, status: 'pending_signature' as const, pendingSignatureAt: '2026-05-02T09:00:00Z' }
      apiMock.transition.mockResolvedValue(updated)
      apiMock.getKPIs.mockResolvedValue(makeKPIs())

      await store.transition('disb-1', 'request_signature')

      // d1 replaced, d2 unchanged
      expect(store.items[0].status).toBe('pending_signature')
      expect(store.items[0].pendingSignatureAt).toBe('2026-05-02T09:00:00Z')
      expect(store.items[1].id).toBe('disb-2')
      expect(store.items[1].status).toBe('draft')
    })

    it('also updates currentDisbursement when it matches', async () => {
      const d = makeDisbursement({ id: 'disb-1', status: 'draft' })
      store.currentDisbursement = d
      store.items = [d]

      const updated = { ...d, status: 'pending_signature' as const }
      apiMock.transition.mockResolvedValue(updated)
      apiMock.getKPIs.mockResolvedValue(makeKPIs())

      await store.transition('disb-1', 'request_signature')

      expect(store.currentDisbursement?.status).toBe('pending_signature')
    })

    it('sets error without re-throwing on API failure', async () => {
      store.items = [makeDisbursement({ id: 'disb-1' })]
      apiMock.transition.mockRejectedValue({ code: 'INVALID_TRANSITION' })
      apiMock.getKPIs.mockResolvedValue(makeKPIs())

      const result = await store.transition('disb-1', 'validate')

      expect(result).toBeNull()
      expect(store.error).toBe('INVALID_TRANSITION')
    })

    it('refreshes KPIs after successful transition', async () => {
      store.items = [makeDisbursement({ id: 'disb-1' })]
      const updated = makeDisbursement({ id: 'disb-1', status: 'pending_signature' })
      apiMock.transition.mockResolvedValue(updated)
      apiMock.getKPIs.mockResolvedValue(makeKPIs())

      await store.transition('disb-1', 'request_signature')

      expect(apiMock.getKPIs).toHaveBeenCalledTimes(1)
    })
  })

  // ─── updateDraft ──────────────────────────────────────────────────────────

  describe('updateDraft', () => {
    it('updates the item in place (immutable replacement)', async () => {
      const d = makeDisbursement({ id: 'disb-1', notes: 'old' })
      store.items = [d]

      const updated = { ...d, notes: 'updated notes' }
      apiMock.updateDraft.mockResolvedValue(updated)

      await store.updateDraft('disb-1', { notes: 'updated notes' })

      expect(store.items[0].notes).toBe('updated notes')
    })

    it('sets error without re-throwing on API failure', async () => {
      store.items = [makeDisbursement({ id: 'disb-1' })]
      apiMock.updateDraft.mockRejectedValue({ code: 'EDIT_NOT_ALLOWED_AFTER_DRAFT' })

      const result = await store.updateDraft('disb-1', { notes: 'too late' })

      expect(result).toBeNull()
      expect(store.error).toBe('EDIT_NOT_ALLOWED_AFTER_DRAFT')
    })
  })

  // ─── setFilter / resetFilters ─────────────────────────────────────────────

  describe('setFilter', () => {
    it('merges patch into filters and resets page to 1', () => {
      store.filters = { page: 3, pageSize: 25, status: 'draft' }

      store.setFilter({ status: 'deposited', payeeType: 'owner' })

      expect(store.filters.status).toBe('deposited')
      expect(store.filters.payeeType).toBe('owner')
      expect(store.filters.page).toBe(1)
      expect(store.filters.pageSize).toBe(25)
    })

    it('honours an explicit page in the patch instead of forcing page=1', () => {
      // Regression: setFilter used to unconditionally set page=1 at the end of
      // the spread, which silently broke goToPage(2) — pagination always
      // re-fetched page 1.
      store.filters = { page: 1, pageSize: 25, status: 'draft' }

      store.setFilter({ page: 2 })

      expect(store.filters.page).toBe(2)
      expect(store.filters.status).toBe('draft') // unchanged
    })
  })

  describe('resetFilters', () => {
    it('resets to defaults', () => {
      store.filters = { page: 5, pageSize: 100, status: 'draft', payeeType: 'owner' }

      store.resetFilters()

      expect(store.filters).toEqual({ page: 1, pageSize: 25 })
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
