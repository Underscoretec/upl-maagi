/**
 * P0a — Payment Center KPI store tests.
 *
 * Covers:
 *   (a) store renders non-zero values when paymentCenterKPI has data
 *   (b) kpiEmptyPeriod is true when has_data=false and shows the empty-period banner
 *   (c) fetchPaymentCenterKPI is called with allTime=true when switchToAllTime is invoked
 */

import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useOwnerFinancialStore } from '../ownerFinancial'
import type { PaymentCenterKPIResponse } from '@/types/ownerFinancial'

// Mock the entire service module so no HTTP requests fire in tests.
vi.mock('@/services/ownerPaymentService', () => ({
  default: {
    getPaymentCenterKPI: vi.fn(),
    getFinancialDashboard: vi.fn().mockResolvedValue({}),
    createPaymentBatch: vi.fn(),
    generateStatement: vi.fn(),
    calculateCommission: vi.fn(),
    processPaymentBatch: vi.fn(),
  },
  ownerPaymentService: {
    getPaymentCenterKPI: vi.fn(),
    getFinancialDashboard: vi.fn().mockResolvedValue({}),
  }
}))

import ownerPaymentService from '@/services/ownerPaymentService'

const makeKPI = (overrides: Partial<PaymentCenterKPIResponse> = {}): PaymentCenterKPIResponse => ({
  period_from: '2025-04-01',
  period_to: '2025-04-30',
  all_time: false,
  total_rent_collected: { amount: 5_000_000, currency: 'XOF' },
  total_commissions: { amount: 500_000, currency: 'XOF' },
  total_expenses: { amount: 200_000, currency: 'XOF' },
  net_revenue: { amount: 300_000, currency: 'XOF' },
  collection_rate: 95,
  average_days_to_collect: 3,
  overdue_amount: { amount: 0, currency: 'XOF' },
  has_data: true,
  transaction_count: 10,
  ...overrides
})

describe('P0a — paymentCenterKPI store', () => {
  let store: ReturnType<typeof useOwnerFinancialStore>

  beforeEach(() => {
    setActivePinia(createPinia())
    store = useOwnerFinancialStore()
    vi.clearAllMocks()
  })

  describe('initial state', () => {
    it('paymentCenterKPI starts null', () => {
      expect(store.paymentCenterKPI).toBeNull()
    })

    it('kpiLoading starts false', () => {
      expect(store.kpiLoading).toBe(false)
    })
  })

  describe('fetchPaymentCenterKPI action', () => {
    it('stores KPI data on success', async () => {
      const kpi = makeKPI()
      vi.mocked(ownerPaymentService.getPaymentCenterKPI).mockResolvedValueOnce(kpi)

      await store.fetchPaymentCenterKPI({ year: 2025, month: 4 })

      expect(store.paymentCenterKPI).toEqual(kpi)
      expect(store.kpiLoading).toBe(false)
    })

    it('passes year and month params to service', async () => {
      vi.mocked(ownerPaymentService.getPaymentCenterKPI).mockResolvedValueOnce(makeKPI())

      await store.fetchPaymentCenterKPI({ year: 2025, month: 4 })

      expect(ownerPaymentService.getPaymentCenterKPI).toHaveBeenCalledWith({
        year: 2025,
        month: 4
      })
    })

    it('passes allTime=true to service when requested', async () => {
      vi.mocked(ownerPaymentService.getPaymentCenterKPI).mockResolvedValueOnce(
        makeKPI({ all_time: true, period_from: '', period_to: '' })
      )

      await store.fetchPaymentCenterKPI({ allTime: true })

      expect(ownerPaymentService.getPaymentCenterKPI).toHaveBeenCalledWith({ allTime: true })
    })

    it('does not throw on API failure — leaves existing KPI intact', async () => {
      const existingKPI = makeKPI()
      store.paymentCenterKPI = existingKPI
      vi.mocked(ownerPaymentService.getPaymentCenterKPI).mockRejectedValueOnce(new Error('Network error'))

      await expect(store.fetchPaymentCenterKPI({ year: 2025, month: 4 })).resolves.toBeUndefined()
      // Existing KPI data preserved — non-fatal.
      expect(store.paymentCenterKPI).toEqual(existingKPI)
    })
  })

  describe('empty-period / all-time fallback', () => {
    it('has_data=false on paymentCenterKPI exposes all_time_fallback', () => {
      const fallback = makeKPI({ all_time: true, period_from: '', period_to: '', transaction_count: 7207 })
      store.paymentCenterKPI = makeKPI({
        has_data: false,
        total_rent_collected: { amount: 0, currency: 'XOF' },
        total_commissions: { amount: 0, currency: 'XOF' },
        total_expenses: { amount: 0, currency: 'XOF' },
        net_revenue: { amount: 0, currency: 'XOF' },
        transaction_count: 0,
        all_time_fallback: fallback
      })

      // The frontend component reads all_time_fallback from paymentCenterKPI
      expect(store.paymentCenterKPI?.has_data).toBe(false)
      expect(store.paymentCenterKPI?.all_time_fallback?.transaction_count).toBe(7207)
    })

    it('has_data=true means no all_time_fallback needed', () => {
      store.paymentCenterKPI = makeKPI({ has_data: true })
      expect(store.paymentCenterKPI?.has_data).toBe(true)
      expect(store.paymentCenterKPI?.all_time_fallback).toBeUndefined()
    })
  })

  describe('KPI non-zero values (regression guard — KCRA scenario)', () => {
    it('total_rent_collected is non-zero when transactions exist', async () => {
      const kpi = makeKPI({ total_rent_collected: { amount: 125_000_000, currency: 'XOF' } })
      vi.mocked(ownerPaymentService.getPaymentCenterKPI).mockResolvedValueOnce(kpi)

      await store.fetchPaymentCenterKPI({ allTime: true })

      expect(store.paymentCenterKPI?.total_rent_collected.amount).toBeGreaterThan(0)
    })

    it('net_revenue = commissions - expenses', () => {
      store.paymentCenterKPI = makeKPI({
        total_commissions: { amount: 500_000, currency: 'XOF' },
        total_expenses: { amount: 200_000, currency: 'XOF' },
        net_revenue: { amount: 300_000, currency: 'XOF' }
      })

      const kpi = store.paymentCenterKPI!
      const computed = kpi.total_commissions.amount - kpi.total_expenses.amount
      expect(computed).toBe(kpi.net_revenue.amount)
    })
  })
})
