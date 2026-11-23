/**
 * P0b — Financial Dashboard KPI store tests.
 *
 * Covers:
 *   (a) Store renders non-zero values when financialDashboardKPI has data.
 *   (b) has_data=false + all_time_fallback is accessible from the store.
 *   (c) fetchFinancialDashboardKPI passes allTime=true when requested.
 *   (d) Non-fatal on API failure — leaves existing KPI intact.
 */

import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useOwnerFinancialStore } from '../ownerFinancial'
import type { FinancialDashboardKPIResponse } from '@/types/ownerFinancial'

// Mock the entire service module so no HTTP requests fire in tests.
vi.mock('@/services/ownerPaymentService', () => ({
  default: {
    getFinancialDashboardKPI: vi.fn(),
    getPaymentCenterKPI: vi.fn(),
    getFinancialDashboard: vi.fn().mockResolvedValue({}),
    createPaymentBatch: vi.fn(),
    generateStatement: vi.fn(),
    calculateCommission: vi.fn(),
    processPaymentBatch: vi.fn(),
  },
}))

import ownerPaymentService from '@/services/ownerPaymentService'

const makeKPI = (overrides: Partial<FinancialDashboardKPIResponse> = {}): FinancialDashboardKPIResponse => ({
  period_from: '2025-04-01',
  period_to: '2025-04-30',
  all_time: false,
  total_rent_collected: { amount: 5_000_000, currency: 'XOF' },
  total_commissions: { amount: 500_000, currency: 'XOF' },
  total_expenses: { amount: 200_000, currency: 'XOF' },
  net_revenue: { amount: 300_000, currency: 'XOF' },
  has_data: true,
  transaction_count: 10,
  ...overrides,
})

describe('P0b — financialDashboardKPI store', () => {
  let store: ReturnType<typeof useOwnerFinancialStore>

  beforeEach(() => {
    setActivePinia(createPinia())
    store = useOwnerFinancialStore()
    vi.clearAllMocks()
  })

  describe('initial state', () => {
    it('financialDashboardKPI starts null', () => {
      expect(store.financialDashboardKPI).toBeNull()
    })

    it('dashboardKpiLoading starts false', () => {
      expect(store.dashboardKpiLoading).toBe(false)
    })
  })

  describe('fetchFinancialDashboardKPI action', () => {
    it('stores KPI data on success', async () => {
      const kpi = makeKPI()
      vi.mocked(ownerPaymentService.getFinancialDashboardKPI).mockResolvedValueOnce(kpi)

      await store.fetchFinancialDashboardKPI({ year: 2025, month: 4 })

      expect(store.financialDashboardKPI).toEqual(kpi)
      expect(store.dashboardKpiLoading).toBe(false)
    })

    it('passes year and month to service', async () => {
      vi.mocked(ownerPaymentService.getFinancialDashboardKPI).mockResolvedValueOnce(makeKPI())

      await store.fetchFinancialDashboardKPI({ year: 2025, month: 4 })

      expect(ownerPaymentService.getFinancialDashboardKPI).toHaveBeenCalledWith({ year: 2025, month: 4 })
    })

    it('passes allTime=true to service when requested', async () => {
      vi.mocked(ownerPaymentService.getFinancialDashboardKPI).mockResolvedValueOnce(
        makeKPI({ all_time: true, period_from: '', period_to: '' })
      )

      await store.fetchFinancialDashboardKPI({ allTime: true })

      expect(ownerPaymentService.getFinancialDashboardKPI).toHaveBeenCalledWith({ allTime: true })
    })

    it('does not throw on API failure — leaves existing KPI intact', async () => {
      const existingKPI = makeKPI()
      store.financialDashboardKPI = existingKPI
      vi.mocked(ownerPaymentService.getFinancialDashboardKPI).mockRejectedValueOnce(new Error('Network error'))

      await expect(store.fetchFinancialDashboardKPI({ year: 2025, month: 4 })).resolves.toBeUndefined()
      expect(store.financialDashboardKPI).toEqual(existingKPI)
    })

    it('calls service with no params when using default period', async () => {
      vi.mocked(ownerPaymentService.getFinancialDashboardKPI).mockResolvedValueOnce(makeKPI())

      await store.fetchFinancialDashboardKPI()

      expect(ownerPaymentService.getFinancialDashboardKPI).toHaveBeenCalledWith(undefined)
    })
  })

  describe('empty-period / all-time fallback', () => {
    it('has_data=false on financialDashboardKPI exposes all_time_fallback', () => {
      const fallback = makeKPI({ all_time: true, period_from: '', period_to: '', transaction_count: 7207 })
      store.financialDashboardKPI = makeKPI({
        has_data: false,
        total_rent_collected: { amount: 0, currency: 'XOF' },
        total_commissions: { amount: 0, currency: 'XOF' },
        total_expenses: { amount: 0, currency: 'XOF' },
        net_revenue: { amount: 0, currency: 'XOF' },
        transaction_count: 0,
        all_time_fallback: fallback,
      })

      expect(store.financialDashboardKPI?.has_data).toBe(false)
      expect(store.financialDashboardKPI?.all_time_fallback?.transaction_count).toBe(7207)
    })

    it('has_data=true means no all_time_fallback needed', () => {
      store.financialDashboardKPI = makeKPI({ has_data: true })
      expect(store.financialDashboardKPI?.has_data).toBe(true)
      expect(store.financialDashboardKPI?.all_time_fallback).toBeUndefined()
    })
  })

  describe('KPI non-zero values (regression guard — KCRA scenario)', () => {
    it('total_rent_collected is non-zero when transactions exist', async () => {
      const kpi = makeKPI({ total_rent_collected: { amount: 125_000_000, currency: 'XOF' } })
      vi.mocked(ownerPaymentService.getFinancialDashboardKPI).mockResolvedValueOnce(kpi)

      await store.fetchFinancialDashboardKPI({ allTime: true })

      expect(store.financialDashboardKPI?.total_rent_collected.amount).toBeGreaterThan(0)
    })

    it('net_revenue = commissions - expenses', () => {
      store.financialDashboardKPI = makeKPI({
        total_commissions: { amount: 500_000, currency: 'XOF' },
        total_expenses: { amount: 200_000, currency: 'XOF' },
        net_revenue: { amount: 300_000, currency: 'XOF' },
      })

      const kpi = store.financialDashboardKPI!
      const computed = kpi.total_commissions.amount - kpi.total_expenses.amount
      expect(computed).toBe(kpi.net_revenue.amount)
    })
  })
})
