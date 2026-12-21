import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useOwnerFinancialStore } from '../ownerFinancial'
import OwnerPaymentService from '@/services/ownerPaymentService'
import { getDefaultCurrency } from '@/utils/currency'
import type {
  GenerateStatementRequest,
  StatementGenerationResponse
} from '@/types/ownerFinancial'

// Mock the service so no HTTP requests fire in tests.
vi.mock('@/services/ownerPaymentService', () => ({
  default: {
    generateStatement: vi.fn(),
    getFinancialDashboard: vi.fn(),
    getPaymentCenterKPI: vi.fn(),
    getFinancialDashboardKPI: vi.fn()
  }
}))

describe('ownerFinancial store', () => {
  let store: ReturnType<typeof useOwnerFinancialStore>

  beforeEach(() => {
    setActivePinia(createPinia())
    store = useOwnerFinancialStore()
    vi.clearAllMocks()
  })

  describe('initial state', () => {
    it('has correct initial state', () => {
      expect(store.paymentBatches).toEqual([])
      expect(store.ownerPayments).toEqual([])
      expect(store.statements).toEqual([])
      expect(store.transferOrders).toEqual([])
      expect(store.bankAccounts).toEqual([])
      expect(store.dashboardData).toBeNull()
      expect(store.loading).toBe(false)
      expect(store.error).toBeNull()
    })
  })

  describe('getters', () => {
    it('returns ready batches correctly', () => {
      store.paymentBatches = [
        { id: '1', status: 'READY', totalOwners: 5, totalAmount: { amount: 1000, currency: 'EUR' } },
        { id: '2', status: 'PROCESSING', totalOwners: 3, totalAmount: { amount: 750, currency: 'EUR' } },
        { id: '3', status: 'READY', totalOwners: 2, totalAmount: { amount: 500, currency: 'EUR' } }
      ] as any

      expect(store.readyBatches).toHaveLength(2)
      expect(store.readyBatches[0].id).toBe('1')
      expect(store.readyBatches[1].id).toBe('3')
    })

    it('calculates pending statements correctly', () => {
      store.statements = [
        { id: '1', status: 'DRAFT' },
        { id: '2', status: 'GENERATED' },
        { id: '3', status: 'SENT' },
        { id: '4', status: 'DRAFT' }
      ] as any

      expect(store.pendingStatements).toHaveLength(2)
      expect(store.pendingStatements.every(s => s.status === 'DRAFT')).toBe(true)
    })

    it('calculates pending transfers correctly', () => {
      store.transferOrders = [
        { id: '1', status: 'PENDING_APPROVAL' },
        { id: '2', status: 'APPROVED' },
        { id: '3', status: 'COMPLETED' },
        { id: '4', status: 'PENDING_APPROVAL' }
      ] as any

      expect(store.pendingTransfers).toHaveLength(2)
      expect(store.pendingTransfers.every(t => t.status === 'PENDING_APPROVAL')).toBe(true)
    })

    it('calculates total monthly revenue correctly', () => {
      store.dashboardData = {
        totalRentCollected: { amount: 15000, currency: 'EUR' },
        totalCommissions: { amount: 1500, currency: 'EUR' },
        totalExpenses: { amount: 800, currency: 'EUR' }
      } as any

      expect(store.totalMonthlyRevenue).toEqual({ amount: 12700, currency: 'EUR' })
    })

    it('returns zero revenue when no dashboard data', () => {
      expect(store.totalMonthlyRevenue).toEqual({ amount: 0, currency: getDefaultCurrency() })
    })
  })

  describe('actions', () => {
    describe('generateStatement', () => {
      it('generates statement successfully', async () => {
        const request: GenerateStatementRequest = {
          ownerId: '1',
          month: 1,
          year: 2025
        }

        const response: StatementGenerationResponse = {
          statement: {
            id: '1',
            ownerId: '1',
            month: 1,
            year: 2025,
            statementNumber: '2025-01-001',
            totalRentCollected: { amount: 3000, currency: 'EUR' },
            totalCommission: { amount: 300, currency: 'EUR' },
            totalExpenses: { amount: 200, currency: 'EUR' },
            netAmount: { amount: 2500, currency: 'EUR' },
            rentDetails: [],
            expenseDetails: [],
            commissionDetails: [],
            status: 'GENERATED',
            generatedAt: '2025-01-15T10:00:00Z',
            createdAt: '2025-01-15T10:00:00Z',
            updatedAt: '2025-01-15T10:00:00Z',
            createdBy: 'system'
          },
          metadata: {
            generationTime: 1500,
            propertiesIncluded: 2,
            transactionsIncluded: 3,
            totalPages: 2,
            fileSize: 156789
          }
        }

        vi.mocked(OwnerPaymentService.generateStatement).mockResolvedValue(response)

        const result = await store.generateStatement(request)

        expect(OwnerPaymentService.generateStatement).toHaveBeenCalledWith(request)
        expect(result).toEqual(response)
        expect(store.statements).toHaveLength(1)
        expect(store.statements[0]).toEqual(response.statement)
      })
    })

    describe('fetchDashboardData', () => {
      it('fetches dashboard data successfully', async () => {
        const period = { month: 1, year: 2025 }
        const dashboardData = {
          period,
          totalRentCollected: { amount: 15000, currency: 'EUR' },
          totalCommissions: { amount: 1500, currency: 'EUR' },
          totalExpenses: { amount: 800, currency: 'EUR' },
          netRevenue: { amount: 12700, currency: 'EUR' },
          collectionRate: 95.5,
          averageDaysToCollect: 3.2,
          overdueAmount: { amount: 750, currency: 'EUR' },
          scheduledPayments: 8,
          completedPayments: 6,
          pendingPayments: 2,
          totalPayoutAmount: { amount: 12700, currency: 'EUR' },
          trends: {
            rentCollectionTrend: {
              current: 15000,
              previous: 14200,
              percentageChange: 5.6,
              direction: 'up' as const
            },
            commissionTrend: {
              current: 1500,
              previous: 1420,
              percentageChange: 5.6,
              direction: 'up' as const
            },
            expenseTrend: {
              current: 800,
              previous: 920,
              percentageChange: -13.0,
              direction: 'down' as const
            },
            netRevenueTrend: {
              current: 12700,
              previous: 11860,
              percentageChange: 7.1,
              direction: 'up' as const
            }
          },
          recentPayments: [],
          recentStatements: [],
          upcomingSchedule: []
        }

        vi.mocked(OwnerPaymentService.getFinancialDashboard).mockResolvedValue(dashboardData)

        await store.fetchDashboardData(period)

        expect(OwnerPaymentService.getFinancialDashboard).toHaveBeenCalledWith(period)
        expect(store.dashboardData).toEqual(dashboardData)
      })
    })

    describe('loading states', () => {
      it('sets loading state during async operations', async () => {
        // Mock a delayed response
        vi.mocked(OwnerPaymentService.getFinancialDashboard).mockImplementation(
          () => new Promise(resolve => setTimeout(() => resolve({}), 100))
        )

        const promise = store.fetchDashboardData({ month: 1, year: 2025 })

        // Should be loading while promise is pending
        expect(store.loading).toBe(true)

        await promise

        // Should not be loading after promise resolves
        expect(store.loading).toBe(false)
      })
    })

    describe('error handling', () => {
      it('clears error when starting new operation', async () => {
        // Set initial error
        store.error = 'Previous error'

        vi.mocked(OwnerPaymentService.getFinancialDashboard).mockResolvedValue({})

        await store.fetchDashboardData({ month: 1, year: 2025 })

        expect(store.error).toBeNull()
      })
    })
  })

  describe('computed properties', () => {
    it('calculates financial metrics correctly', () => {
      store.dashboardData = {
        totalRentCollected: { amount: 10000, currency: 'EUR' },
        totalCommissions: { amount: 1000, currency: 'EUR' },
        totalExpenses: { amount: 500, currency: 'EUR' }
      } as any

      expect(store.totalMonthlyRevenue.amount).toBe(8500)
    })

    it('handles missing dashboard data gracefully', () => {
      store.dashboardData = null

      expect(store.totalMonthlyRevenue.amount).toBe(0)
      expect(store.readyBatches).toEqual([])
    })
  })
})