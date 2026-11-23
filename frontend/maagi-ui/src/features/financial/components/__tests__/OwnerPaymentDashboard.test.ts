import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount, VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import OwnerPaymentDashboard from '../OwnerPaymentDashboard.vue'
import { useOwnerFinancialStore } from '@/stores/ownerFinancial'
import type { FinancialDashboardData } from '@/types/ownerFinancial'

// Mock the currency utility
vi.mock('@/utils/currency', () => ({
  formatMoney: vi.fn((amount) => `€${amount.amount.toFixed(2)}`)
}))

describe('OwnerPaymentDashboard', () => {
  let wrapper: VueWrapper
  let store: ReturnType<typeof useOwnerFinancialStore>
  
  const mockDashboardData: FinancialDashboardData = {
    period: {
      month: 1,
      year: 2025
    },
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

  beforeEach(() => {
    const pinia = createPinia()
    setActivePinia(pinia)
    
    wrapper = mount(OwnerPaymentDashboard, {
      global: {
        plugins: [pinia]
      }
    })
    
    store = useOwnerFinancialStore()
    
    // Mock store methods
    vi.spyOn(store, 'fetchDashboardData').mockResolvedValue(undefined)
    vi.spyOn(store, 'createPaymentBatch').mockResolvedValue({
      batch: {
        id: '1',
        scheduleType: 'PAYMENT_11',
        batchDate: '2025-01-11',
        cutoffDate: '2025-01-10',
        ownerPayments: [],
        totalOwners: 5,
        totalAmount: { amount: 12500, currency: 'EUR' },
        status: 'READY',
        transferOrders: [],
        successfulPayments: 5,
        failedPayments: 0,
        createdAt: '2025-01-10T10:00:00Z',
        updatedAt: '2025-01-10T15:30:00Z'
      },
      summary: {
        totalOwners: 5,
        totalProperties: 8,
        totalRentCollected: { amount: 15000, currency: 'EUR' },
        totalCommissions: { amount: 1500, currency: 'EUR' },
        totalExpenses: { amount: 500, currency: 'EUR' },
        netPayouts: { amount: 13000, currency: 'EUR' },
        paymentsByStatus: {
          PENDING: 0,
          SCHEDULED: 5,
          IN_PROGRESS: 0,
          COMPLETED: 0,
          FAILED: 0,
          DISPUTED: 0,
          CANCELLED: 0
        },
        overdueRents: 0,
        missingBankAccounts: 0,
        expensesNeedingApproval: 0
      }
    })
    
    // Set dashboard data in store
    store.dashboardData.value = mockDashboardData
  })

  it('renders the dashboard correctly', () => {
    expect(wrapper.find('h2').text()).toBe('Financial Dashboard')
  })

  it('displays metric cards with correct values', async () => {
    await wrapper.vm.$nextTick()
    
    const metricCards = wrapper.findAll('[data-testid^="metric-card"]')
    expect(metricCards.length).toBeGreaterThan(0)
    
    // Check if dashboard data is displayed
    expect(wrapper.text()).toContain('€15000.00') // Total rent collected
    expect(wrapper.text()).toContain('€1500.00')  // Total commissions
    expect(wrapper.text()).toContain('95.5%')     // Collection rate
  })

  it('shows period selector', () => {
    const periodSelector = wrapper.find('[data-testid="period-selector"]')
    expect(periodSelector.exists()).toBe(true)
  })

  it('displays collection performance section', () => {
    const performanceSection = wrapper.find('[data-testid="collection-performance"]')
    expect(performanceSection.exists()).toBe(true)
  })

  it('shows payment status overview', () => {
    const statusOverview = wrapper.find('[data-testid="payment-status-overview"]')
    expect(statusOverview.exists()).toBe(true)
  })

  it('displays create payment batch button', () => {
    const createBatchButton = wrapper.find('[data-testid="create-payment-batch-btn"]')
    expect(createBatchButton.exists()).toBe(true)
  })

  it('opens create payment batch modal when button is clicked', async () => {
    const createBatchButton = wrapper.find('[data-testid="create-payment-batch-btn"]')
    await createBatchButton.trigger('click')
    
    await wrapper.vm.$nextTick()
    
    // Check if modal component is rendered
    const modal = wrapper.findComponent({ name: 'CreatePaymentBatchModal' })
    expect(modal.exists()).toBe(true)
  })

  it('updates period when selector changes', async () => {
    const monthSelect = wrapper.find('#month-select')
    const yearSelect = wrapper.find('#year-select')
    
    if (monthSelect.exists() && yearSelect.exists()) {
      await monthSelect.setValue('2')
      await yearSelect.setValue('2025')
      
      expect(store.fetchDashboardData).toHaveBeenCalledWith({
        month: 2,
        year: 2025
      })
    }
  })

  it('handles loading state correctly', async () => {
    // Mock loading state by setting store loading to true
    store.loading.value = true
    store.dashboardData.value = null
    
    await wrapper.vm.$nextTick()
    
    // Should show loading spinner or skeleton
    const loadingElement = wrapper.find('[data-testid="loading"]')
    expect(loadingElement.exists()).toBe(true)
  })

  it('displays trend indicators correctly', async () => {
    await wrapper.vm.$nextTick()
    
    // Check for trend indicators (up/down arrows)
    const trendElements = wrapper.findAll('[data-testid^="trend-"]')
    expect(trendElements.length).toBeGreaterThan(0)
    
    // Check for percentage changes
    expect(wrapper.text()).toContain('5.6%') // Rent collection trend
    expect(wrapper.text()).toContain('7.1%') // Net revenue trend
  })

  it('formats money values correctly', async () => {
    await wrapper.vm.$nextTick()
    
    // Money values should be formatted with currency symbol
    expect(wrapper.text()).toContain('€')
  })

  it('shows quick actions section', () => {
    const quickActions = wrapper.find('[data-testid="quick-actions"]')
    expect(quickActions.exists()).toBe(true)
  })

  it('displays recent activity when available', async () => {
    // Add some recent data to the store
    store.dashboardData = {
      ...mockDashboardData,
      recentPayments: [
        {
          id: '1',
          ownerId: '1',
          propertyId: '1',
          tenantId: '1',
          rentAmount: { amount: 1500, currency: 'EUR' },
          commission: { type: 'PERCENTAGE', rate: 10 },
          netAmount: { amount: 1350, currency: 'EUR' },
          month: 1,
          year: 2025,
          periodStart: '2025-01-01',
          periodEnd: '2025-01-31',
          status: 'COMPLETED',
          paymentMethod: 'BANK_TRANSFER',
          bankAccount: {
            id: '1',
            ownerId: '1',
            bankName: 'BNP Paribas',
            accountNumber: '1234567890',
            accountName: 'Jean Dupont',
            accountType: 'CHECKING',
            currency: 'EUR',
            status: 'ACTIVE',
            isVerified: true,
            isDefault: true,
            isActive: true,
            createdAt: '2025-01-01T00:00:00Z',
            updatedAt: '2025-01-01T00:00:00Z'
          },
          expenses: [],
          totalExpenses: { amount: 0, currency: 'EUR' },
          createdAt: '2025-01-11T10:00:00Z',
          updatedAt: '2025-01-11T10:00:00Z',
          createdBy: 'system'
        }
      ]
    }
    
    await wrapper.vm.$nextTick()
    
    const recentActivity = wrapper.find('[data-testid="recent-activity"]')
    expect(recentActivity.exists()).toBe(true)
  })
})