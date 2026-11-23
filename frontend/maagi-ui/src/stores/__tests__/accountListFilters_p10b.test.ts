/**
 * P10b — Extend filter parity on renter/owner account-list endpoints.
 *
 * Vitest tests asserting that all new AccountFilters dimensions flow from
 * onLedgerFilterChange (via AccountsListView) through the store actions
 * (fetchRenterAccounts / fetchOwnerAccounts) down to the API call URL.
 *
 * Covers:
 *   1. fetchRenterAccounts forwards all P10b filter fields to accountApi.listRenterAccounts
 *   2. fetchOwnerAccounts forwards all P10b filter fields to accountApi.listOwnerAccounts
 *   3. renter_code is forwarded on renter calls and NOT on owner calls
 *   4. Clearing filters resets the state
 */

import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useAccountStore } from '../accountStore'
import type { AccountFilters } from '@/types/account'
import { accountApi } from '@/services/accountApi'

// Mock accountApi so no real HTTP calls fire.
// vi.mock is hoisted, so we must NOT reference outer variables here —
// use vi.fn() inline only.
vi.mock('@/services/accountApi', () => ({
  accountApi: {
    listRenterAccounts: vi.fn().mockResolvedValue({ accounts: [], totalCount: 0, page: 1, pageSize: 20, totalPages: 0 }),
    listOwnerAccounts: vi.fn().mockResolvedValue({ accounts: [], totalCount: 0, page: 1, pageSize: 20, totalPages: 0 }),
    getRenterAccountStats: vi.fn().mockResolvedValue({ countsByStatus: {}, totalCount: 0, totalOutstanding: { amount: 0, currency: 'XOF' } }),
    getOwnerAccountStats: vi.fn().mockResolvedValue({ countsByStatus: {}, totalCount: 0, totalOwed: { amount: 0, currency: 'XOF' } }),
    getAgencyStats: vi.fn().mockResolvedValue({ netBalance: { amount: 0, currency: 'XOF' }, mtdIncome: { amount: 0, currency: 'XOF' }, mtdExpenses: { amount: 0, currency: 'XOF' } }),
    getAgencyLedgerEntries: vi.fn().mockResolvedValue({ entries: [], totalCount: 0, page: 1, pageSize: 20, totalPages: 0 }),
    getAgencyPeriodSummary: vi.fn().mockResolvedValue({ commissionEarned: { amount: 0, currency: 'XOF' }, operatingOutflow: { amount: 0, currency: 'XOF' }, netPosition: { amount: 0, currency: 'XOF' }, periodStart: '', periodEnd: '' }),
  },
}))

// Full P10b renter filter set (all new dimensions)
const renterFilters: AccountFilters = {
  status: 'in_arrears',
  propertyId: '11111111-1111-1111-1111-111111111111',
  propertyCode: 'PROP-001',
  renterCode: 'RC-0042',
  q: 'Dupont',
  dateFrom: '2025-01-01',
  dateTo: '2026-01-01',
  amountMin: 0,
  amountMax: 500000,
  page: 1,
  pageSize: 20,
}

// Full P10b owner filter set (renterCode intentionally absent)
const ownerFilters: AccountFilters = {
  status: 'active',
  propertyId: '22222222-2222-2222-2222-222222222222',
  propertyCode: 'PROP-002',
  // renterCode NOT included — not applicable on owner tab
  q: 'Smith',
  dateFrom: '2025-06-01',
  dateTo: '2026-06-01',
  amountMin: 1000,
  amountMax: 1000000,
  page: 1,
  pageSize: 20,
}

// Typed references to the mocked functions (set after vi.mock is hoisted)
const listRenterMock = () => accountApi.listRenterAccounts as ReturnType<typeof vi.fn>
const listOwnerMock = () => accountApi.listOwnerAccounts as ReturnType<typeof vi.fn>

describe('P10b — AccountFilters parity through store → API boundary', () => {
  let store: ReturnType<typeof useAccountStore>

  beforeEach(() => {
    setActivePinia(createPinia())
    store = useAccountStore()
    listRenterMock().mockClear()
    listOwnerMock().mockClear()
  })

  // =========================================================================
  // Renter tab
  // =========================================================================

  it('fetchRenterAccounts forwards all P10b filter fields to listRenterAccounts', async () => {
    await store.fetchRenterAccounts(renterFilters)

    expect(listRenterMock()).toHaveBeenCalledOnce()
    const calledWith: AccountFilters = listRenterMock().mock.calls[0][0]

    expect(calledWith.status).toBe('in_arrears')
    expect(calledWith.propertyId).toBe('11111111-1111-1111-1111-111111111111')
    expect(calledWith.propertyCode).toBe('PROP-001')
    expect(calledWith.renterCode).toBe('RC-0042')
    expect(calledWith.q).toBe('Dupont')
    expect(calledWith.dateFrom).toBe('2025-01-01')
    expect(calledWith.dateTo).toBe('2026-01-01')
    expect(calledWith.amountMin).toBe(0)
    expect(calledWith.amountMax).toBe(500000)
  })

  it('fetchRenterAccounts persists filters in store.filters', async () => {
    await store.fetchRenterAccounts({ propertyCode: 'PROP-X', renterCode: 'RC-Y' })
    expect(store.filters.propertyCode).toBe('PROP-X')
    expect(store.filters.renterCode).toBe('RC-Y')
  })

  it('fetchRenterAccounts with only q filter forwards q correctly', async () => {
    await store.fetchRenterAccounts({ q: 'Durand' })
    const calledWith: AccountFilters = listRenterMock().mock.calls[0][0]
    expect(calledWith.q).toBe('Durand')
  })

  it('fetchRenterAccounts with date range filters forwards dateFrom/dateTo', async () => {
    await store.fetchRenterAccounts({ dateFrom: '2025-01-01', dateTo: '2025-12-31' })
    const calledWith: AccountFilters = listRenterMock().mock.calls[0][0]
    expect(calledWith.dateFrom).toBe('2025-01-01')
    expect(calledWith.dateTo).toBe('2025-12-31')
  })

  it('fetchRenterAccounts with amount range filters forwards amountMin/amountMax', async () => {
    await store.fetchRenterAccounts({ amountMin: 100, amountMax: 9999 })
    const calledWith: AccountFilters = listRenterMock().mock.calls[0][0]
    expect(calledWith.amountMin).toBe(100)
    expect(calledWith.amountMax).toBe(9999)
  })

  // =========================================================================
  // Owner tab
  // =========================================================================

  it('fetchOwnerAccounts forwards all applicable P10b filter fields to listOwnerAccounts', async () => {
    await store.fetchOwnerAccounts(ownerFilters)

    expect(listOwnerMock()).toHaveBeenCalledOnce()
    const calledWith: AccountFilters = listOwnerMock().mock.calls[0][0]

    expect(calledWith.status).toBe('active')
    expect(calledWith.propertyId).toBe('22222222-2222-2222-2222-222222222222')
    expect(calledWith.propertyCode).toBe('PROP-002')
    expect(calledWith.q).toBe('Smith')
    expect(calledWith.dateFrom).toBe('2025-06-01')
    expect(calledWith.dateTo).toBe('2026-06-01')
    expect(calledWith.amountMin).toBe(1000)
    expect(calledWith.amountMax).toBe(1000000)
  })

  it('fetchOwnerAccounts does NOT pass renterCode when omitted on owner tab', async () => {
    // Owner tab call should have renterCode absent (we omit it in onLedgerFilterChange)
    await store.fetchOwnerAccounts({ propertyCode: 'PROP-002', q: 'Smith' })
    const calledWith: AccountFilters = listOwnerMock().mock.calls[0][0]
    expect(calledWith.renterCode).toBeUndefined()
  })

  it('fetchOwnerAccounts with only property_code filter narrows by property_code', async () => {
    await store.fetchOwnerAccounts({ propertyCode: 'PROP-' })
    const calledWith: AccountFilters = listOwnerMock().mock.calls[0][0]
    expect(calledWith.propertyCode).toBe('PROP-')
    expect(calledWith.renterCode).toBeUndefined()
  })

  // =========================================================================
  // Filter clearing
  // =========================================================================

  it('clearFilters resets to empty state and triggers a fresh fetch', async () => {
    store.setActiveTab('renter')
    await store.fetchRenterAccounts(renterFilters)
    listRenterMock().mockClear()

    store.clearFilters()

    // clearFilters triggers a new fetch with the empty filter state
    await new Promise(resolve => setTimeout(resolve, 10))
    expect(listRenterMock()).toHaveBeenCalled()
    const calledWith: AccountFilters = listRenterMock().mock.calls[0][0]
    expect(calledWith.propertyCode).toBeUndefined()
    expect(calledWith.renterCode).toBeUndefined()
    expect(calledWith.q).toBeUndefined()
    expect(calledWith.dateFrom).toBeUndefined()
    expect(calledWith.amountMin).toBeUndefined()
  })
})
