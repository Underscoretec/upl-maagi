import { ref, computed, reactive, watch, onMounted, onUnmounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import paymentApi from '../services/paymentApi'
import type {
  Payment,
  RentPayment,
  PaymentMethodDetails,
  PaymentBalance,
  UpcomingPayment,
  PaymentStats,
  ScheduledPayment,
  PaymentFormData,
  PaymentValidation,
  PaymentHistoryFilters,
  PaymentError,
  PaymentState
} from '@/types/payments'

export function usePayments() {
  const authStore = useAuthStore()
  
  // Reactive state
  const state = reactive<PaymentState>({
    // Payment data
    payments: [],
    rent_payments: [],
    payment_methods: [],
    balance: null,
    upcoming_payments: [],
    scheduled_payments: [],
    payment_stats: null,
    payments_pagination: {
      page: 1,
      limit: 20,
      total: 0,
      total_pages: 0
    },
    
    // UI state
    loading: false,
    error: null,
    selected_payment_method: null,
    payment_form_visible: false,
    
    // Metadata
    last_updated: null,
    has_loaded_initial_data: false
  })
  
  // Polling interval reference
  let pollingInterval: number | null = null
  
  // Computed properties
  const hasOverduePayments = computed(() => {
    return state.balance?.overdue_amount.amount > 0 ||
           state.upcoming_payments.some(p => p.is_overdue)
  })
  
  const hasDuePayments = computed(() => {
    return state.upcoming_payments.some(p => !p.is_overdue && p.days_until_due <= 7)
  })
  
  const totalBalance = computed(() => {
    return state.balance?.total_balance.amount || 0
  })
  
  const nextPaymentDue = computed(() => {
    const sortedPayments = state.upcoming_payments
      .filter(p => !p.is_overdue)
      .sort((a, b) => new Date(a.due_date).getTime() - new Date(b.due_date).getTime())
    
    return sortedPayments[0] || null
  })
  
  const paymentMethodsForDisplay = computed(() => {
    return state.payment_methods.map(method => ({
      ...method,
      display_name: paymentApi.formatPaymentMethodName(method)
    }))
  })
  
  const defaultPaymentMethod = computed(() => {
    return state.payment_methods.find(method => method.is_default) || 
           state.payment_methods[0] || 
           null
  })
  
  const recentPayments = computed(() => {
    const payments = Array.isArray(state.payments) ? state.payments : []
    return payments
      .filter(p => p.status === 'completed')
      .sort((a, b) => new Date(b.completed_at || b.initiated_at).getTime() -
                      new Date(a.completed_at || a.initiated_at).getTime())
      .slice(0, 5)
  })
  
  // Error handling
  const setError = (error: PaymentError | string | null): void => {
    if (typeof error === 'string') {
      state.error = {
        code: 'PAYMENT_ERROR',
        message: error
      }
    } else {
      state.error = error
    }
  }
  
  const clearError = (): void => {
    state.error = null
  }
  
  // Data fetching methods
  const fetchPaymentBalance = async (leaseId?: string): Promise<void> => {
    try {
      const balance = await paymentApi.getPaymentBalance(leaseId)
      state.balance = balance
    } catch (error) {
      console.error('Failed to fetch payment balance:', error)
      setError('Failed to load balance information')
    }
  }
  
  const fetchUpcomingPayments = async (leaseId?: string): Promise<void> => {
    try {
      const payments = await paymentApi.getUpcomingPayments(leaseId)
      state.upcoming_payments = payments
    } catch (error) {
      console.error('Failed to fetch upcoming payments:', error)
      setError('Failed to load upcoming payments')
    }
  }
  
  const fetchPaymentHistory = async (filters: PaymentHistoryFilters = {}): Promise<void> => {
    try {
      const response = await paymentApi.getPaymentHistory(filters)
      state.payments = Array.isArray(response.payments) ? response.payments : []
      state.payments_pagination = response.pagination
    } catch (error) {
      console.error('Failed to fetch payment history:', error)
      setError('Failed to load payment history')
    }
  }
  
  const fetchRentPaymentHistory = async (leaseId?: string, filters: PaymentHistoryFilters = {}): Promise<void> => {
    try {
      const response = await paymentApi.getRentPaymentHistory(leaseId, filters)
      state.rent_payments = response.payments
    } catch (error) {
      console.error('Failed to fetch rent payment history:', error)
      setError('Failed to load rent payment history')
    }
  }
  
  const fetchPaymentMethods = async (): Promise<void> => {
    try {
      const methods = await paymentApi.getPaymentMethods()
      state.payment_methods = methods
      
      // Set default selected method if none selected
      if (!state.selected_payment_method && methods.length > 0) {
        const defaultMethod = methods.find(m => m.is_default) || methods[0]
        state.selected_payment_method = defaultMethod.id
      }
    } catch (error) {
      console.error('Failed to fetch payment methods:', error)
      setError('Failed to load payment methods')
    }
  }
  
  const fetchScheduledPayments = async (): Promise<void> => {
    try {
      const scheduled = await paymentApi.getScheduledPayments()
      state.scheduled_payments = scheduled
    } catch (error) {
      console.error('Failed to fetch scheduled payments:', error)
      setError('Failed to load scheduled payments')
    }
  }
  
  const fetchPaymentStats = async (timeRange: '12m' | '24m' | 'all' = '12m'): Promise<void> => {
    try {
      const stats = await paymentApi.getPaymentStats(timeRange)
      state.payment_stats = stats
    } catch (error) {
      console.error('Failed to fetch payment stats:', error)
      setError('Failed to load payment statistics')
    }
  }
  
  const fetchAllPaymentData = async (leaseId?: string): Promise<void> => {
    if (!authStore.isAuthenticated) {
      setError('User not authenticated')
      return
    }
    
    state.loading = true
    clearError()
    
    try {
      // Fetch all data in parallel
      await Promise.allSettled([
        fetchPaymentBalance(leaseId),
        fetchUpcomingPayments(leaseId),
        fetchPaymentHistory({ lease_id: leaseId, limit: 10 }),
        fetchRentPaymentHistory(leaseId, { limit: 10 }),
        fetchPaymentMethods(),
        fetchScheduledPayments(),
        fetchPaymentStats()
      ])
      
      state.last_updated = new Date().toISOString()
      state.has_loaded_initial_data = true
    } catch (error) {
      console.error('Failed to fetch payment data:', error)
      setError('Failed to load payment information')
    } finally {
      state.loading = false
    }
  }
  
  // Payment operations
  const validatePayment = async (formData: PaymentFormData): Promise<PaymentValidation> => {
    try {
      const validation = await paymentApi.validatePayment(formData)
      return validation
    } catch (error) {
      console.error('Payment validation failed:', error)
      throw new Error('Payment validation failed')
    }
  }
  
  const makeRentPayment = async (formData: PaymentFormData): Promise<Payment> => {
    clearError()
    
    try {
      // Validate payment first
      const validation = await validatePayment(formData)
      if (!validation.is_valid) {
        throw new Error(validation.errors.join(', '))
      }
      
      const payment = await paymentApi.makeRentPayment(formData)
      
      // Refresh data after successful payment
      await fetchAllPaymentData()
      
      return payment
    } catch (error) {
      console.error('Rent payment failed:', error)
      setError(error instanceof Error ? error.message : 'Payment failed')
      throw error
    }
  }
  
  const getPaymentReceipt = async (paymentId: string) => {
    try {
      const receipt = await paymentApi.getPaymentReceipt(paymentId)
      return receipt
    } catch (error) {
      console.error('Failed to get payment receipt:', error)
      setError('Failed to load payment receipt')
      throw error
    }
  }
  
  const downloadReceipt = async (paymentId: string): Promise<void> => {
    try {
      const blob = await paymentApi.downloadReceipt(paymentId)
      
      // Create download link
      const url = window.URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = `receipt-${paymentId}.pdf`
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      window.URL.revokeObjectURL(url)
    } catch (error) {
      console.error('Failed to download receipt:', error)
      setError('Failed to download receipt')
    }
  }
  
  // Payment method management
  const addPaymentMethod = async (methodData: any): Promise<void> => {
    try {
      const newMethod = await paymentApi.addPaymentMethod(methodData)
      state.payment_methods.push(newMethod)
      
      // Set as selected if it's the first method
      if (state.payment_methods.length === 1) {
        state.selected_payment_method = newMethod.id
      }
    } catch (error) {
      console.error('Failed to add payment method:', error)
      setError('Failed to add payment method')
      throw error
    }
  }
  
  const updatePaymentMethod = async (methodId: string, updateData: any): Promise<void> => {
    try {
      const updatedMethod = await paymentApi.updatePaymentMethod(methodId, updateData)
      const index = state.payment_methods.findIndex(m => m.id === methodId)
      if (index >= 0) {
        state.payment_methods[index] = updatedMethod
      }
    } catch (error) {
      console.error('Failed to update payment method:', error)
      setError('Failed to update payment method')
      throw error
    }
  }
  
  const deletePaymentMethod = async (methodId: string): Promise<void> => {
    try {
      await paymentApi.deletePaymentMethod(methodId)
      state.payment_methods = state.payment_methods.filter(m => m.id !== methodId)
      
      // Update selected method if deleted
      if (state.selected_payment_method === methodId) {
        state.selected_payment_method = state.payment_methods[0]?.id || null
      }
    } catch (error) {
      console.error('Failed to delete payment method:', error)
      setError('Failed to delete payment method')
      throw error
    }
  }
  
  const setDefaultPaymentMethod = async (methodId: string): Promise<void> => {
    try {
      await paymentApi.setDefaultPaymentMethod(methodId)
      
      // Update local state
      state.payment_methods.forEach(method => {
        method.is_default = method.id === methodId
      })
      
      state.selected_payment_method = methodId
    } catch (error) {
      console.error('Failed to set default payment method:', error)
      setError('Failed to set default payment method')
      throw error
    }
  }
  
  // Scheduled payments
  const createScheduledPayment = async (scheduleData: any): Promise<void> => {
    try {
      const scheduled = await paymentApi.createScheduledPayment(scheduleData)
      state.scheduled_payments.push(scheduled)
    } catch (error) {
      console.error('Failed to create scheduled payment:', error)
      setError('Failed to create scheduled payment')
      throw error
    }
  }
  
  const cancelScheduledPayment = async (scheduleId: string): Promise<void> => {
    try {
      await paymentApi.cancelScheduledPayment(scheduleId)
      state.scheduled_payments = state.scheduled_payments.filter(s => s.id !== scheduleId)
    } catch (error) {
      console.error('Failed to cancel scheduled payment:', error)
      setError('Failed to cancel scheduled payment')
      throw error
    }
  }
  
  // UI state management
  const showPaymentForm = (): void => {
    state.payment_form_visible = true
  }
  
  const hidePaymentForm = (): void => {
    state.payment_form_visible = false
  }
  
  const selectPaymentMethod = (methodId: string): void => {
    state.selected_payment_method = methodId
  }
  
  // Auto-refresh functionality
  const startPolling = (intervalMs: number = 300000): void => { // 5 minutes
    if (pollingInterval) {
      clearInterval(pollingInterval)
    }
    
    pollingInterval = window.setInterval(async () => {
      if (authStore.isAuthenticated) {
        await fetchAllPaymentData()
      }
    }, intervalMs)
  }
  
  const stopPolling = (): void => {
    if (pollingInterval) {
      clearInterval(pollingInterval)
      pollingInterval = null
    }
  }
  
  const refreshPaymentData = async (): Promise<void> => {
    await fetchAllPaymentData()
  }
  
  // Watch for authentication changes
  watch(() => authStore.isAuthenticated, async (isAuthenticated) => {
    if (isAuthenticated) {
      await fetchAllPaymentData()
      startPolling()
    } else {
      stopPolling()
      // Reset state
      Object.assign(state, {
        payments: [],
        rent_payments: [],
        payment_methods: [],
        balance: null,
        upcoming_payments: [],
        scheduled_payments: [],
        payment_stats: null,
        loading: false,
        error: null,
        selected_payment_method: null,
        payment_form_visible: false,
        last_updated: null,
        has_loaded_initial_data: false
      })
    }
  }, { immediate: true })
  
  // Lifecycle management
  onMounted(() => {
    if (authStore.isAuthenticated && !state.has_loaded_initial_data) {
      fetchAllPaymentData()
      startPolling()
    }
  })
  
  onUnmounted(() => {
    stopPolling()
  })
  
  return {
    // State
    state,
    
    // Computed properties
    hasOverduePayments,
    hasDuePayments,
    totalBalance,
    nextPaymentDue,
    paymentMethodsForDisplay,
    defaultPaymentMethod,
    recentPayments,
    
    // Data fetching
    fetchAllPaymentData,
    fetchPaymentBalance,
    fetchUpcomingPayments,
    fetchPaymentHistory,
    fetchRentPaymentHistory,
    fetchPaymentMethods,
    fetchScheduledPayments,
    fetchPaymentStats,
    refreshPaymentData,
    
    // Payment operations
    validatePayment,
    makeRentPayment,
    getPaymentReceipt,
    downloadReceipt,
    
    // Payment method management
    addPaymentMethod,
    updatePaymentMethod,
    deletePaymentMethod,
    setDefaultPaymentMethod,
    
    // Scheduled payments
    createScheduledPayment,
    cancelScheduledPayment,
    
    // UI state management
    showPaymentForm,
    hidePaymentForm,
    selectPaymentMethod,
    clearError,
    
    // Polling
    startPolling,
    stopPolling
  }
}

// Type exports for external use
export type { PaymentState, PaymentError }
export default usePayments