import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { Owner } from '@/types/owner'
import type {
  MonthlyStatement,
  PaymentBatch,
  TransferOrder,
  OwnerFinancialSummary
} from '@/types/ownerFinancial'

export const useOwnerFinancialStore = defineStore('ownerFinancial', () => {
  // State
  const currentWave = ref<1 | 2 | null>(null)
  const selectedMonth = ref(new Date().getMonth())
  const selectedYear = ref(new Date().getFullYear())
  const paymentBatches = ref<PaymentBatch[]>([])
  const statements = ref<MonthlyStatement[]>([])
  const transferOrders = ref<TransferOrder[]>([])
  const financialSummaries = ref<Map<string, OwnerFinancialSummary>>(new Map())
  const loading = ref(false)
  const error = ref<string | null>(null)

  // Payment Wave State
  const wave1Summary = ref({
    ownerCount: 0,
    totalAmount: 0,
    status: 'pending' as 'pending' | 'processing' | 'completed' | 'issues',
    processedCount: 0,
    pendingCount: 0,
    date: null as Date | null
  })

  const wave2Summary = ref({
    ownerCount: 0,
    totalAmount: 0,
    status: 'pending' as 'pending' | 'processing' | 'completed' | 'issues',
    processedCount: 0,
    pendingCount: 0,
    date: null as Date | null
  })

  // Computed
  const currentPaymentBatch = computed(() => {
    if (!currentWave.value) return null
    return paymentBatches.value.find(
      batch =>
        batch.waveNumber === currentWave.value &&
        batch.month === selectedMonth.value &&
        batch.year === selectedYear.value
    )
  })

  const upcomingPayments = computed(() => {
    const today = new Date()
    return paymentBatches.value
      .filter(batch => new Date(batch.scheduledDate) > today)
      .sort((a, b) => new Date(a.scheduledDate).getTime() - new Date(b.scheduledDate).getTime())
      .slice(0, 5)
  })

  const overduePayments = computed(() => {
    const today = new Date()
    return paymentBatches.value
      .filter(
        batch =>
          new Date(batch.scheduledDate) < today &&
          batch.status !== 'completed' &&
          batch.status !== 'cancelled'
      )
      .sort((a, b) => new Date(a.scheduledDate).getTime() - new Date(b.scheduledDate).getTime())
  })

  const totalPendingAmount = computed(() => {
    return paymentBatches.value
      .filter(batch => batch.status === 'pending' || batch.status === 'scheduled')
      .reduce((sum, batch) => sum + batch.totalAmount, 0)
  })

  const totalProcessedAmount = computed(() => {
    return paymentBatches.value
      .filter(batch => batch.status === 'completed')
      .reduce((sum, batch) => sum + batch.totalAmount, 0)
  })

  // Actions

  /**
   * Fetch payment wave data for a specific month and year
   */
  async function fetchPaymentWaveData(month: number, year: number): Promise<void> {
    loading.value = true
    error.value = null

    try {
      // TODO: Replace with actual API call
      // const response = await fetch(`/api/v1/owners/payment-waves?month=${month}&year=${year}`)
      // const data = await response.json()

      // Mock data for development
      await new Promise(resolve => setTimeout(resolve, 500))

      const wave1Date = new Date(year, month, 11)
      const wave2Date = new Date(year, month, 20)
      const today = new Date()

      wave1Summary.value = {
        ownerCount: 24,
        totalAmount: 45600000,
        status: wave1Date < today ? 'completed' : wave1Date.toDateString() === today.toDateString() ? 'processing' : 'pending',
        processedCount: wave1Date < today ? 24 : 0,
        pendingCount: wave1Date >= today ? 24 : 0,
        date: wave1Date
      }

      wave2Summary.value = {
        ownerCount: 18,
        totalAmount: 34200000,
        status: wave2Date < today ? 'completed' : wave2Date.toDateString() === today.toDateString() ? 'processing' : 'pending',
        processedCount: wave2Date < today ? 18 : 0,
        pendingCount: wave2Date >= today ? 18 : 0,
        date: wave2Date
      }

      selectedMonth.value = month
      selectedYear.value = year
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to fetch payment wave data'
      throw err
    } finally {
      loading.value = false
    }
  }

  /**
   * Fetch financial summary for a specific owner
   */
  async function fetchOwnerFinancialSummary(
    ownerId: string,
    period: 'current' | 'last-month' | 'last-3-months' | 'last-6-months' = 'current'
  ): Promise<OwnerFinancialSummary> {
    loading.value = true
    error.value = null

    try {
      // TODO: Replace with actual API call
      // const response = await fetch(`/api/v1/owners/${ownerId}/financial-summary?period=${period}`)
      // const data = await response.json()

      // Mock data for development
      await new Promise(resolve => setTimeout(resolve, 300))

      const summary: OwnerFinancialSummary = {
        ownerId,
        period: {
          start: new Date(new Date().setMonth(new Date().getMonth() - 1)).toISOString(),
          end: new Date().toISOString()
        },
        totalProperties: 5,
        rentCollected: 2500000,
        totalExpenses: 350000,
        expenseBreakdown: {
          maintenance: 150000,
          taxes: 100000,
          fees: 50000,
          insurance: 50000
        },
        commission: 250000,
        commissionRate: 10,
        netPayment: 1900000,
        outstandingBalance: 0,
        paymentWave: 1,
        nextPaymentDate: new Date(new Date().getFullYear(), new Date().getMonth(), 11).toISOString(),
        paymentHistory: []
      }

      financialSummaries.value.set(ownerId, summary)
      return summary
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to fetch financial summary'
      throw err
    } finally {
      loading.value = false
    }
  }

  /**
   * Generate statements for selected owners
   */
  async function generateStatements(
    ownerIds: string[],
    options: {
      period: string
      format: string
      includes: string[]
      deliveryMethods: string[]
    }
  ): Promise<MonthlyStatement[]> {
    loading.value = true
    error.value = null

    try {
      // TODO: Replace with actual API call
      // const response = await fetch('/api/v1/statements/generate', {
      //   method: 'POST',
      //   headers: { 'Content-Type': 'application/json' },
      //   body: JSON.stringify({ ownerIds, ...options })
      // })
      // const data = await response.json()

      // Mock generation
      await new Promise(resolve => setTimeout(resolve, 1000))

      const generatedStatements: MonthlyStatement[] = ownerIds.map((ownerId, index) => ({
        id: `stmt-${Date.now()}-${index}`,
        ownerId,
        month: selectedMonth.value,
        year: selectedYear.value,
        rentCollected: 2500000,
        totalExpenses: 350000,
        commission: 250000,
        netPayment: 1900000,
        generatedAt: new Date().toISOString(),
        generatedBy: 'current-user-id',
        status: 'generated',
        fileUrl: `/statements/${ownerId}-${selectedMonth.value}-${selectedYear.value}.pdf`,
        sentAt: options.deliveryMethods.includes('email') ? new Date().toISOString() : undefined
      }))

      statements.value.push(...generatedStatements)
      return generatedStatements
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to generate statements'
      throw err
    } finally {
      loading.value = false
    }
  }

  /**
   * Create transfer orders for selected owners
   */
  async function createTransferOrders(
    ownerIds: string[],
    options: {
      groupingMethod: 'by-bank' | 'single'
      exportFormats: string[]
      requiresApproval: boolean
    }
  ): Promise<TransferOrder[]> {
    loading.value = true
    error.value = null

    try {
      // TODO: Replace with actual API call
      // const response = await fetch('/api/v1/transfer-orders/create', {
      //   method: 'POST',
      //   headers: { 'Content-Type': 'application/json' },
      //   body: JSON.stringify({ ownerIds, ...options })
      // })
      // const data = await response.json()

      // Mock creation
      await new Promise(resolve => setTimeout(resolve, 1500))

      const orders: TransferOrder[] = [
        {
          id: `order-${Date.now()}-1`,
          batchId: currentPaymentBatch.value?.id || `batch-${Date.now()}`,
          bankName: 'Banque Atlantique',
          ownerIds: ownerIds.slice(0, Math.ceil(ownerIds.length / 2)),
          totalAmount: 22800000,
          transferCount: Math.ceil(ownerIds.length / 2),
          status: options.requiresApproval ? 'pending_approval' : 'approved',
          createdAt: new Date().toISOString(),
          createdBy: 'current-user-id',
          fileUrls: {
            csv: '/transfer-orders/banque-atlantique.csv',
            pdf: '/transfer-orders/banque-atlantique.pdf'
          }
        },
        {
          id: `order-${Date.now()}-2`,
          batchId: currentPaymentBatch.value?.id || `batch-${Date.now()}`,
          bankName: 'UBA Sénégal',
          ownerIds: ownerIds.slice(Math.ceil(ownerIds.length / 2)),
          totalAmount: 15200000,
          transferCount: Math.floor(ownerIds.length / 2),
          status: options.requiresApproval ? 'pending_approval' : 'approved',
          createdAt: new Date().toISOString(),
          createdBy: 'current-user-id',
          fileUrls: {
            csv: '/transfer-orders/uba-senegal.csv',
            pdf: '/transfer-orders/uba-senegal.pdf'
          }
        }
      ]

      transferOrders.value.push(...orders)
      return orders
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to create transfer orders'
      throw err
    } finally {
      loading.value = false
    }
  }

  /**
   * Process a payment wave
   */
  async function processPaymentWave(
    wave: 1 | 2,
    ownerIds: string[]
  ): Promise<PaymentBatch> {
    loading.value = true
    error.value = null

    try {
      // TODO: Replace with actual API call
      // const response = await fetch('/api/v1/payment-waves/process', {
      //   method: 'POST',
      //   headers: { 'Content-Type': 'application/json' },
      //   body: JSON.stringify({ wave, ownerIds, month: selectedMonth.value, year: selectedYear.value })
      // })
      // const data = await response.json()

      // Mock processing
      await new Promise(resolve => setTimeout(resolve, 2000))

      const paymentDate = new Date(selectedYear.value, selectedMonth.value, wave === 1 ? 11 : 20)
      const summary = wave === 1 ? wave1Summary.value : wave2Summary.value

      const batch: PaymentBatch = {
        id: `batch-${Date.now()}`,
        waveNumber: wave,
        month: selectedMonth.value,
        year: selectedYear.value,
        scheduledDate: paymentDate.toISOString(),
        ownerIds,
        totalAmount: summary.totalAmount,
        paymentCount: summary.ownerCount,
        status: 'completed',
        createdAt: new Date().toISOString(),
        processedAt: new Date().toISOString(),
        processedBy: 'current-user-id'
      }

      paymentBatches.value.push(batch)
      currentWave.value = wave

      // Update wave summary
      if (wave === 1) {
        wave1Summary.value.status = 'completed'
        wave1Summary.value.processedCount = summary.ownerCount
        wave1Summary.value.pendingCount = 0
      } else {
        wave2Summary.value.status = 'completed'
        wave2Summary.value.processedCount = summary.ownerCount
        wave2Summary.value.pendingCount = 0
      }

      return batch
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to process payment wave'
      throw err
    } finally {
      loading.value = false
    }
  }

  /**
   * Update commission rates for selected owners
   */
  async function updateCommissionRates(
    ownerIds: string[],
    commissionRate: number
  ): Promise<void> {
    loading.value = true
    error.value = null

    try {
      // TODO: Replace with actual API call
      // await fetch('/api/v1/owners/commission-rates', {
      //   method: 'PUT',
      //   headers: { 'Content-Type': 'application/json' },
      //   body: JSON.stringify({ ownerIds, commissionRate })
      // })

      // Mock update
      await new Promise(resolve => setTimeout(resolve, 800))

      // Update local cache
      ownerIds.forEach(ownerId => {
        const summary = financialSummaries.value.get(ownerId)
        if (summary) {
          summary.commissionRate = commissionRate
          summary.commission = summary.rentCollected * (commissionRate / 100)
          summary.netPayment = summary.rentCollected - summary.totalExpenses - summary.commission
        }
      })
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to update commission rates'
      throw err
    } finally {
      loading.value = false
    }
  }

  /**
   * Get statement for a specific owner and period
   */
  function getStatement(ownerId: string, month: number, year: number): MonthlyStatement | undefined {
    return statements.value.find(
      s => s.ownerId === ownerId && s.month === month && s.year === year
    )
  }

  /**
   * Get transfer orders for a specific batch
   */
  function getTransferOrdersByBatch(batchId: string): TransferOrder[] {
    return transferOrders.value.filter(order => order.batchId === batchId)
  }

  /**
   * Clear all cached data
   */
  function clearCache(): void {
    paymentBatches.value = []
    statements.value = []
    transferOrders.value = []
    financialSummaries.value.clear()
    currentWave.value = null
    error.value = null
  }

  /**
   * Reset to current month
   */
  function resetToCurrentMonth(): void {
    selectedMonth.value = new Date().getMonth()
    selectedYear.value = new Date().getFullYear()
    fetchPaymentWaveData(selectedMonth.value, selectedYear.value)
  }

  return {
    // State
    currentWave,
    selectedMonth,
    selectedYear,
    paymentBatches,
    statements,
    transferOrders,
    financialSummaries,
    loading,
    error,
    wave1Summary,
    wave2Summary,

    // Computed
    currentPaymentBatch,
    upcomingPayments,
    overduePayments,
    totalPendingAmount,
    totalProcessedAmount,

    // Actions
    fetchPaymentWaveData,
    fetchOwnerFinancialSummary,
    generateStatements,
    createTransferOrders,
    processPaymentWave,
    updateCommissionRates,
    getStatement,
    getTransferOrdersByBatch,
    clearCache,
    resetToCurrentMonth
  }
})
