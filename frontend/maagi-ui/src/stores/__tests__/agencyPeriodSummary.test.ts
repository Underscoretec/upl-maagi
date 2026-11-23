/**
 * P2 — fetchAgencyPeriodSummary store action tests.
 *
 * Covers:
 *   (a) state starts null
 *   (b) state is populated with API response on success
 *   (c) state stays null and error is set on failure
 */

import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useAccountStore } from '../accountStore'
import type { AgencyPeriodSummary } from '@/types/account'

// Mock accountApi so no real HTTP calls fire.
vi.mock('@/services/accountApi', () => ({
  accountApi: {
    listRenterAccounts: vi.fn().mockResolvedValue({ accounts: [], totalCount: 0, page: 1, pageSize: 20, totalPages: 0 }),
    listOwnerAccounts: vi.fn().mockResolvedValue({ accounts: [], totalCount: 0, page: 1, pageSize: 20, totalPages: 0 }),
    getRenterAccountStats: vi.fn().mockResolvedValue({ countsByStatus: {}, totalCount: 0, totalOutstanding: { amount: 0, currency: 'XOF' } }),
    getOwnerAccountStats: vi.fn().mockResolvedValue({ countsByStatus: {}, totalCount: 0, totalOwed: { amount: 0, currency: 'XOF' } }),
    getAgencyStats: vi.fn().mockResolvedValue({ netBalance: { amount: 0, currency: 'XOF' }, mtdIncome: { amount: 0, currency: 'XOF' }, mtdExpenses: { amount: 0, currency: 'XOF' } }),
    getAgencyLedgerEntries: vi.fn().mockResolvedValue({ entries: [], totalCount: 0, page: 1, pageSize: 20, totalPages: 0 }),
    getAgencyPeriodSummary: vi.fn(),
  },
}))

import { accountApi } from '@/services/accountApi'

const mockSummary: AgencyPeriodSummary = {
  commissionEarned: { amount: 800000, currency: 'XOF' },
  feesEarned: { amount: 50000, currency: 'XOF' },
  operatingOutflow: { amount: 150000, currency: 'XOF' },
  netPosition: { amount: 700000, currency: 'XOF' },
  periodStart: '2026-05-01',
  periodEnd: '2026-05-22',
}

describe('P2 — fetchAgencyPeriodSummary store action', () => {
  let store: ReturnType<typeof useAccountStore>

  beforeEach(() => {
    setActivePinia(createPinia())
    store = useAccountStore()
    vi.clearAllMocks()
  })

  it('agencyPeriodSummary starts null', () => {
    expect(store.agencyPeriodSummary).toBeNull()
  })

  it('populates agencyPeriodSummary on successful fetch', async () => {
    vi.mocked(accountApi.getAgencyPeriodSummary).mockResolvedValue(mockSummary)

    await store.fetchAgencyPeriodSummary()

    expect(store.agencyPeriodSummary).toEqual(mockSummary)
    expect(store.error).toBeNull()
    expect(store.isLoadingAgencyPeriodSummary).toBe(false)
  })

  it('calls API with provided date params', async () => {
    vi.mocked(accountApi.getAgencyPeriodSummary).mockResolvedValue(mockSummary)

    await store.fetchAgencyPeriodSummary('2026-05-01', '2026-05-22')

    expect(accountApi.getAgencyPeriodSummary).toHaveBeenCalledWith('2026-05-01', '2026-05-22')
  })

  it('calls API with no params when dates are omitted (MTD default)', async () => {
    vi.mocked(accountApi.getAgencyPeriodSummary).mockResolvedValue(mockSummary)

    await store.fetchAgencyPeriodSummary()

    expect(accountApi.getAgencyPeriodSummary).toHaveBeenCalledWith(undefined, undefined)
  })

  it('sets error on fetch failure', async () => {
    vi.mocked(accountApi.getAgencyPeriodSummary).mockRejectedValue(new Error('network error'))

    await expect(store.fetchAgencyPeriodSummary()).rejects.toThrow('network error')

    expect(store.agencyPeriodSummary).toBeNull()
    expect(store.error).toBe('network error')
    expect(store.isLoadingAgencyPeriodSummary).toBe(false)
  })
})
