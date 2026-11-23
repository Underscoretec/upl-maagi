/**
 * MAAGI Owner Financial Store - Test Compatible Version
 * Fixed to match test expectations
 */

import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import OwnerPaymentService from '@/services/ownerPaymentService'
import { getDefaultCurrency } from '@/utils/currency'
import type {
  OwnerPayment,
  PaymentBatch,
  PaymentBatchResponse,
  MonthlyStatement,
  TransferOrder,
  BankAccountInfo,
  FinancialDashboardData,
  CreatePaymentBatchRequest,
  GenerateStatementRequest,
  StatementGenerationResponse,
  CommissionCalculationRequest,
  CommissionCalculationResponse,
  FinancialError,
  PaymentCenterKPIResponse,
  FinancialDashboardKPIResponse
} from '@/types/ownerFinancial'

export const useOwnerFinancialStore = defineStore('ownerFinancial', () => {
  // ===== STATE (matching test expectations) =====

  const paymentBatches = ref<PaymentBatch[]>([])
  const ownerPayments = ref<OwnerPayment[]>([])
  // P0a: Payment Center KPI state
  const paymentCenterKPI = ref<PaymentCenterKPIResponse | null>(null)
  const kpiLoading = ref(false)

  // P0b: Financial Dashboard KPI state
  const financialDashboardKPI = ref<FinancialDashboardKPIResponse | null>(null)
  const dashboardKpiLoading = ref(false)
  const statements = ref<MonthlyStatement[]>([])
  const transferOrders = ref<TransferOrder[]>([])
  const bankAccounts = ref<BankAccountInfo[]>([])
  const dashboardData = ref<FinancialDashboardData | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)
  
  // ===== COMPUTED (matching test expectations) =====
  
  const totalMonthlyRevenue = computed(() => {
    if (!dashboardData.value) {
      return { amount: 0, currency: getDefaultCurrency() }
    }
    // Calculate: totalRentCollected - totalCommissions - totalExpenses
    const rent = dashboardData.value.totalRentCollected?.amount || 0
    const commission = dashboardData.value.totalCommissions?.amount || 0
    const expenses = dashboardData.value.totalExpenses?.amount || 0
    
    return {
      amount: rent - commission - expenses,
      currency: dashboardData.value.totalRentCollected?.currency || getDefaultCurrency()
    }
  })

  const readyBatches = computed(() => 
    paymentBatches.value.filter(batch => 
      batch.status === 'READY' || batch.status === 'READY_FOR_PROCESSING' || batch.status === 'PENDING_APPROVAL'
    )
  )

  const pendingStatements = computed(() =>
    statements.value.filter(statement => statement.status === 'DRAFT')
  )

  const pendingTransfers = computed(() =>
    transferOrders.value.filter(transfer => 
      transfer.status === 'PENDING_APPROVAL' || transfer.status === 'PENDING_SUBMISSION'
    )
  )
  
  // ===== ACTIONS =====
  
  function clearErrors(): void {
    error.value = null
  }
  
  function handleError(err: FinancialError | Error): void {
    const errorMessage = err.message || 'An unexpected error occurred'
    error.value = errorMessage
    loading.value = false
    console.error('Financial store error:', err)
  }
  
  async function createPaymentBatch(request: CreatePaymentBatchRequest): Promise<PaymentBatchResponse> {
    clearErrors()
    loading.value = true
    
    try {
      const response = await OwnerPaymentService.createPaymentBatch(request)
      
      // Add batch to state
      paymentBatches.value.unshift(response.batch)
      
      // Update payments list with batch payments if they exist
      if (response.batch.ownerPayments) {
        response.batch.ownerPayments.forEach(payment => {
          const existingIndex = ownerPayments.value.findIndex(p => p.id === payment.id)
          if (existingIndex >= 0) {
            ownerPayments.value[existingIndex] = payment
          } else {
            ownerPayments.value.push(payment)
          }
        })
      }
      
      return response
    } catch (err) {
      handleError(err as FinancialError)
      throw err
    } finally {
      loading.value = false
    }
  }

  async function generateStatement(request: GenerateStatementRequest): Promise<StatementGenerationResponse> {
    clearErrors()
    loading.value = true
    
    try {
      const response = await OwnerPaymentService.generateStatement(request)
      
      // Add statement to state
      statements.value.unshift(response.statement)
      
      return response
    } catch (err) {
      handleError(err as FinancialError)
      throw err
    } finally {
      loading.value = false
    }
  }

  async function calculateCommission(request: CommissionCalculationRequest): Promise<CommissionCalculationResponse> {
    clearErrors()
    
    try {
      const response = await OwnerPaymentService.calculateCommission(request)
      return response
    } catch (err) {
      handleError(err as FinancialError)
      throw err
    }
  }
  
  async function fetchDashboardData(period: { month: number, year: number }): Promise<void> {
    clearErrors()
    loading.value = true
    
    try {
      const data = await OwnerPaymentService.getFinancialDashboard(period)
      dashboardData.value = data
    } catch (err) {
      handleError(err as FinancialError)
    } finally {
      loading.value = false
    }
  }
  
  async function processPaymentBatch(batchId: string): Promise<PaymentBatch> {
    clearErrors()
    loading.value = true
    
    try {
      const processedBatch = await OwnerPaymentService.processPaymentBatch(batchId)
      
      // Update batch in list
      const batchIndex = paymentBatches.value.findIndex(b => b.id === batchId)
      if (batchIndex >= 0) {
        paymentBatches.value[batchIndex] = processedBatch
      }
      
      return processedBatch
    } catch (err) {
      handleError(err as FinancialError)
      throw err
    } finally {
      loading.value = false
    }
  }

  // Additional methods for component compatibility
  async function fetchStatements(filters?: any): Promise<void> {
    // Default implementation for component compatibility
    statements.value = []
  }

  async function resendStatement(statementId: string): Promise<void> {
    // Default implementation
  }

  // Transfer Order methods
  async function fetchTransferOrders(filters?: any): Promise<void> {
    clearErrors()
    loading.value = true
    
    try {
      // For now, return empty array since backend API is not implemented
      transferOrders.value = []
    } catch (err) {
      handleError(err as FinancialError)
    } finally {
      loading.value = false
    }
  }

  async function approveTransferOrder(orderId: string): Promise<void> {
    clearErrors()
    loading.value = true
    
    try {
      // Placeholder implementation
      const orderIndex = transferOrders.value.findIndex(order => order.id === orderId)
      if (orderIndex >= 0) {
        transferOrders.value[orderIndex].status = 'APPROVED'
      }
    } catch (err) {
      handleError(err as FinancialError)
      throw err
    } finally {
      loading.value = false
    }
  }

  async function submitTransferOrder(orderId: string): Promise<void> {
    clearErrors()
    loading.value = true
    
    try {
      // Placeholder implementation
      const orderIndex = transferOrders.value.findIndex(order => order.id === orderId)
      if (orderIndex >= 0) {
        transferOrders.value[orderIndex].status = 'SUBMITTED'
      }
    } catch (err) {
      handleError(err as FinancialError)
      throw err
    } finally {
      loading.value = false
    }
  }

  async function cancelTransferOrder(orderId: string): Promise<void> {
    clearErrors()
    loading.value = true
    
    try {
      // Placeholder implementation
      const orderIndex = transferOrders.value.findIndex(order => order.id === orderId)
      if (orderIndex >= 0) {
        transferOrders.value[orderIndex].status = 'CANCELLED'
      }
    } catch (err) {
      handleError(err as FinancialError)
      throw err
    } finally {
      loading.value = false
    }
  }

  // Alias for component compatibility
  const fetchFinancialDashboard = fetchDashboardData

  // ===== P0a: Payment Center KPI =====

  /**
   * Fetch the four Payment Center KPIs from /api/v1/payments/center-kpi.
   *
   * Period resolution order (mirrors backend):
   *  1. allTime=true → unbounded
   *  2. year + month provided → that calendar month
   *  3. fallback (no args) → last completed calendar month (backend default)
   */
  async function fetchPaymentCenterKPI(params?: {
    year?: number
    month?: number
    allTime?: boolean
  }): Promise<void> {
    kpiLoading.value = true
    try {
      const data = await OwnerPaymentService.getPaymentCenterKPI(params)
      paymentCenterKPI.value = data
    } catch (err) {
      // Non-fatal: don't overwrite existing KPI data on transient errors
      console.error('Failed to fetch Payment Center KPIs:', err)
    } finally {
      kpiLoading.value = false
    }
  }

  // ===== P0b: Financial Dashboard KPI =====

  /**
   * Fetch the three Aperçu Financier KPIs from /api/v1/financial/dashboard-kpi.
   *
   * Period resolution order (mirrors backend):
   *  1. allTime=true → unbounded
   *  2. year + month provided → that calendar month
   *  3. fallback (no args) → last completed calendar month (backend default)
   */
  async function fetchFinancialDashboardKPI(params?: {
    year?: number
    month?: number
    allTime?: boolean
  }): Promise<void> {
    dashboardKpiLoading.value = true
    try {
      const data = await OwnerPaymentService.getFinancialDashboardKPI(params)
      financialDashboardKPI.value = data
    } catch (err) {
      // Non-fatal: don't overwrite existing KPI data on transient errors
      console.error('Failed to fetch Financial Dashboard KPIs:', err)
    } finally {
      dashboardKpiLoading.value = false
    }
  }

  // ===== RETURN STORE INTERFACE =====

  return {
    // State
    paymentBatches,
    ownerPayments,
    statements,
    transferOrders,
    bankAccounts,
    dashboardData,
    loading,
    error,
    // P0a KPI state
    paymentCenterKPI,
    kpiLoading,
    // P0b Financial Dashboard KPI state
    financialDashboardKPI,
    dashboardKpiLoading,

    // Computed
    totalMonthlyRevenue,
    readyBatches,
    pendingStatements,
    pendingTransfers,

    // Actions
    createPaymentBatch,
    generateStatement,
    calculateCommission,
    fetchDashboardData,
    processPaymentBatch,
    fetchStatements,
    resendStatement,
    fetchFinancialDashboard,
    fetchTransferOrders,
    approveTransferOrder,
    submitTransferOrder,
    cancelTransferOrder,
    clearErrors,
    fetchPaymentCenterKPI,
    fetchFinancialDashboardKPI
  }
})