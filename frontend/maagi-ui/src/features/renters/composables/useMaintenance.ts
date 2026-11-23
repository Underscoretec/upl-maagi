import { ref, computed, reactive, watch, onMounted, onUnmounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import renterMaintenanceApi, { type MaintenanceRequester } from '../services/maintenanceApi'
import type {
  MaintenanceRequest,
  MaintenanceRequestFormData,
  MaintenanceRequestFilters,
  MaintenanceStats,
  MaintenanceEmergencyContact,
  MaintenanceCommunication,
  MaintenanceError,
  MaintenanceState,
  WorkOrder,
  MaintenanceAttachment
} from '@/types/maintenance'

export function useMaintenance() {
  const authStore = useAuthStore()
  
  // Reactive state
  const state = reactive<MaintenanceState>({
    // Current user maintenance data
    requests: [],
    work_orders: [],
    contractors: [],
    emergency_contacts: [],
    maintenance_stats: null,
    requests_pagination: {
      page: 1,
      limit: 20,
      total: 0,
      total_pages: 0
    },
    
    // Current request being viewed/edited
    current_request: null,
    current_work_order: null,
    
    // UI state
    loading: false,
    submitting: false,
    error: null,
    request_form_visible: false,
    
    // Filters and search
    active_filters: {},
    search_query: '',
    
    // Metadata
    last_updated: null,
    has_loaded_initial_data: false
  })
  
  // Polling interval reference
  let pollingInterval: number | null = null
  
  // Computed properties - aligned with backend MaintenanceRequestStatus
  // Active = any non-terminal status
  const activeStatuses = ['submitted', 'reviewing', 'assessing', 'approved', 'assigned', 'scheduled', 'in_progress', 'on_hold', 'follow_up']
  const terminalStatuses = ['completed', 'cancelled', 'rejected']

  const hasActiveRequests = computed(() => {
    return state.requests.some(r => activeStatuses.includes(r.status))
  })
  
  const hasEmergencyRequests = computed(() => {
    return state.requests.some(r => r.urgency === 'emergency')
  })
  
  // Pending = awaiting review/approval (early workflow stages)
  const pendingRequests = computed(() => {
    return state.requests.filter(r =>
      ['submitted', 'reviewing', 'assessing'].includes(r.status)
    )
  })

  // In Progress = actively being worked on
  const inProgressRequests = computed(() => {
    return state.requests.filter(r =>
      ['approved', 'assigned', 'scheduled', 'in_progress', 'on_hold', 'follow_up'].includes(r.status)
    )
  })
  
  // Terminal statuses - requests that are finished (closed is not a valid backend status)
  const completedRequests = computed(() => {
    return state.requests.filter(r => terminalStatuses.includes(r.status))
  })
  
  const recentRequests = computed(() => {
    return state.requests
      .sort((a, b) => new Date(b.reportedDate).getTime() - new Date(a.reportedDate).getTime())
      .slice(0, 5)
  })
  
  const overdueRequests = computed(() => {
    const now = new Date()
    return state.requests.filter(r => {
      if (r.status === 'completed' || r.status === 'closed' || r.status === 'cancelled') {
        return false
      }
      if (r.scheduledDate) {
        return new Date(r.scheduledDate) < now
      }
      // Consider requests overdue if they've been open for more than 7 days
      const reportedDate = new Date(r.reportedDate)
      const daysSinceReported = (now.getTime() - reportedDate.getTime()) / (1000 * 60 * 60 * 24)
      return daysSinceReported > 7
    })
  })
  
  const requestsByCategory = computed(() => {
    const categories = state.requests.reduce((acc, request) => {
      acc[request.category] = (acc[request.category] || 0) + 1
      return acc
    }, {} as Record<string, number>)
    
    return Object.entries(categories).map(([category, count]) => ({
      category,
      count,
      percentage: state.requests.length > 0 ? (count / state.requests.length) * 100 : 0
    }))
  })
  
  const averageRating = computed(() => {
    const ratedRequests = state.requests.filter(r => r.tenantRating && r.tenantRating > 0)
    if (ratedRequests.length === 0) return 0
    
    const totalRating = ratedRequests.reduce((sum, r) => sum + (r.tenantRating || 0), 0)
    return totalRating / ratedRequests.length
  })
  
  // Error handling
  const setError = (error: MaintenanceError | string | null): void => {
    if (typeof error === 'string') {
      state.error = {
        code: 'MAINTENANCE_ERROR',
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
  const fetchMaintenanceRequests = async (filters: MaintenanceRequestFilters = {}): Promise<void> => {
    try {
      const response = await renterMaintenanceApi.getMyMaintenanceRequests(filters)
      state.requests = response.requests
      state.requests_pagination = response.pagination
      state.active_filters = filters
    } catch (error) {
      console.error('Failed to fetch maintenance requests:', error)
      setError('Failed to load maintenance requests')
    }
  }
  
  const fetchMaintenanceRequest = async (requestId: string): Promise<void> => {
    try {
      const request = await renterMaintenanceApi.getMaintenanceRequest(requestId)
      state.current_request = request
      
      // Update the request in the list if it exists
      const index = state.requests.findIndex(r => r.id === requestId)
      if (index >= 0) {
        state.requests[index] = request
      }
    } catch (error) {
      console.error('Failed to fetch maintenance request:', error)
      setError('Failed to load maintenance request details')
    }
  }
  
  const fetchWorkOrders = async (requestId?: string): Promise<void> => {
    try {
      const response = await renterMaintenanceApi.getMyWorkOrders(requestId)
      state.work_orders = response.work_orders
    } catch (error) {
      console.error('Failed to fetch work orders:', error)
      setError('Failed to load work orders')
    }
  }
  
  const fetchMaintenanceStats = async (timeRange: '6m' | '12m' | '24m' = '12m'): Promise<void> => {
    try {
      const stats = await renterMaintenanceApi.getMaintenanceStats(timeRange)
      state.maintenance_stats = stats
    } catch (error) {
      console.error('Failed to fetch maintenance stats:', error)
      setError('Failed to load maintenance statistics')
    }
  }
  
  const fetchEmergencyContacts = async (): Promise<void> => {
    try {
      const contacts = await renterMaintenanceApi.getEmergencyContacts()
      state.emergency_contacts = contacts
    } catch (error) {
      console.error('Failed to fetch emergency contacts:', error)
      setError('Failed to load emergency contacts')
    }
  }
  
  const fetchAllMaintenanceData = async (): Promise<void> => {
    if (!authStore.isAuthenticated) {
      setError('User not authenticated')
      return
    }
    
    state.loading = true
    clearError()
    
    try {
      // Fetch all data in parallel - use high limit for dashboard KPIs
      await Promise.allSettled([
        fetchMaintenanceRequests({ limit: 500 }),
        fetchWorkOrders(),
        fetchMaintenanceStats(),
        fetchEmergencyContacts()
      ])
      
      state.last_updated = new Date().toISOString()
      state.has_loaded_initial_data = true
    } catch (error) {
      console.error('Failed to fetch maintenance data:', error)
      setError('Failed to load maintenance information')
    } finally {
      state.loading = false
    }
  }
  
  // Maintenance request operations
  const createMaintenanceRequest = async (formData: MaintenanceRequestFormData, requester: MaintenanceRequester): Promise<MaintenanceRequest> => {
    state.submitting = true
    clearError()
    
    try {
      const request = await renterMaintenanceApi.createMaintenanceRequest(formData, requester)
      
      // Add the new request to the beginning of the list
      state.requests.unshift(request)
      state.current_request = request
      
      // Refresh pagination info
      state.requests_pagination.total += 1
      
      // Refresh stats if available
      if (state.maintenance_stats) {
        await fetchMaintenanceStats()
      }
      
      return request
    } catch (error) {
      console.error('Failed to create maintenance request:', error)
      setError(error instanceof Error ? error.message : 'Failed to create maintenance request')
      throw error
    } finally {
      state.submitting = false
    }
  }
  
  const updateMaintenanceRequest = async (
    requestId: string,
    updates: Partial<MaintenanceRequestFormData>
  ): Promise<MaintenanceRequest> => {
    try {
      const request = await renterMaintenanceApi.updateMaintenanceRequest(requestId, updates)
      
      // Update the request in the list
      const index = state.requests.findIndex(r => r.id === requestId)
      if (index >= 0) {
        state.requests[index] = request
      }
      
      // Update current request if it's the same one
      if (state.current_request?.id === requestId) {
        state.current_request = request
      }
      
      return request
    } catch (error) {
      console.error('Failed to update maintenance request:', error)
      setError('Failed to update maintenance request')
      throw error
    }
  }
  
  const cancelMaintenanceRequest = async (requestId: string, reason?: string): Promise<MaintenanceRequest> => {
    try {
      const request = await renterMaintenanceApi.cancelMaintenanceRequest(requestId, reason)
      
      // Update the request in the list
      const index = state.requests.findIndex(r => r.id === requestId)
      if (index >= 0) {
        state.requests[index] = request
      }
      
      // Update current request if it's the same one
      if (state.current_request?.id === requestId) {
        state.current_request = request
      }
      
      return request
    } catch (error) {
      console.error('Failed to cancel maintenance request:', error)
      setError('Failed to cancel maintenance request')
      throw error
    }
  }
  
  const addCommunication = async (
    requestId: string,
    message: string,
    attachments?: File[]
  ): Promise<MaintenanceCommunication> => {
    try {
      const communication = await renterMaintenanceApi.addCommunication(requestId, message, attachments)
      
      // Refresh the current request to get updated communications
      if (state.current_request?.id === requestId) {
        await fetchMaintenanceRequest(requestId)
      }
      
      return communication
    } catch (error) {
      console.error('Failed to add communication:', error)
      setError('Failed to add communication')
      throw error
    }
  }
  
  const getCommunications = async (requestId: string): Promise<MaintenanceCommunication[]> => {
    try {
      return await renterMaintenanceApi.getCommunications(requestId)
    } catch (error) {
      console.error('Failed to fetch communications:', error)
      setError('Failed to load communications')
      throw error
    }
  }
  
  const rateMaintenanceRequest = async (
    requestId: string,
    rating: number,
    feedback?: string
  ): Promise<MaintenanceRequest> => {
    try {
      const request = await renterMaintenanceApi.rateMaintenanceRequest(requestId, rating, feedback)
      
      // Update the request in the list
      const index = state.requests.findIndex(r => r.id === requestId)
      if (index >= 0) {
        state.requests[index] = request
      }
      
      // Update current request if it's the same one
      if (state.current_request?.id === requestId) {
        state.current_request = request
      }
      
      // Refresh stats to include the new rating
      if (state.maintenance_stats) {
        await fetchMaintenanceStats()
      }
      
      return request
    } catch (error) {
      console.error('Failed to rate maintenance request:', error)
      setError('Failed to submit rating')
      throw error
    }
  }
  
  const uploadAttachments = async (
    requestId: string,
    files: File[],
    onProgress?: (progress: { loaded: number; total: number; percentage: number }) => void
  ): Promise<MaintenanceAttachment[]> => {
    try {
      const attachments = await renterMaintenanceApi.uploadAttachments(requestId, files, onProgress)
      
      // Refresh the current request to get updated attachments
      if (state.current_request?.id === requestId) {
        await fetchMaintenanceRequest(requestId)
      }
      
      return attachments
    } catch (error) {
      console.error('Failed to upload attachments:', error)
      setError('Failed to upload attachments')
      throw error
    }
  }
  
  // UI state management
  const showRequestForm = (): void => {
    state.request_form_visible = true
  }
  
  const hideRequestForm = (): void => {
    state.request_form_visible = false
  }
  
  const setCurrentRequest = (request: MaintenanceRequest | null): void => {
    state.current_request = request
  }
  
  const updateFilters = (filters: MaintenanceRequestFilters): void => {
    state.active_filters = { ...filters }
  }
  
  const setSearchQuery = (query: string): void => {
    state.search_query = query
  }
  
  // Auto-refresh functionality
  const startPolling = (intervalMs: number = 300000): void => { // 5 minutes
    if (pollingInterval) {
      clearInterval(pollingInterval)
    }
    
    pollingInterval = window.setInterval(async () => {
      if (authStore.isAuthenticated) {
        await fetchAllMaintenanceData()
      }
    }, intervalMs)
  }
  
  const stopPolling = (): void => {
    if (pollingInterval) {
      clearInterval(pollingInterval)
      pollingInterval = null
    }
  }
  
  const refreshMaintenanceData = async (): Promise<void> => {
    await fetchAllMaintenanceData()
  }
  
  // Watch for authentication changes
  watch(() => authStore.isAuthenticated, async (isAuthenticated) => {
    if (isAuthenticated) {
      await fetchAllMaintenanceData()
      startPolling()
    } else {
      stopPolling()
      // Reset state
      Object.assign(state, {
        requests: [],
        work_orders: [],
        contractors: [],
        emergency_contacts: [],
        maintenance_stats: null,
        current_request: null,
        current_work_order: null,
        loading: false,
        submitting: false,
        error: null,
        request_form_visible: false,
        active_filters: {},
        search_query: '',
        last_updated: null,
        has_loaded_initial_data: false
      })
    }
  }, { immediate: true })
  
  // Lifecycle management
  onMounted(() => {
    if (authStore.isAuthenticated && !state.has_loaded_initial_data) {
      fetchAllMaintenanceData()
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
    hasActiveRequests,
    hasEmergencyRequests,
    pendingRequests,
    inProgressRequests,
    completedRequests,
    recentRequests,
    overdueRequests,
    requestsByCategory,
    averageRating,
    
    // Data fetching
    fetchAllMaintenanceData,
    fetchMaintenanceRequests,
    fetchMaintenanceRequest,
    fetchWorkOrders,
    fetchMaintenanceStats,
    fetchEmergencyContacts,
    refreshMaintenanceData,
    
    // Maintenance request operations
    createMaintenanceRequest,
    updateMaintenanceRequest,
    cancelMaintenanceRequest,
    addCommunication,
    getCommunications,
    rateMaintenanceRequest,
    uploadAttachments,
    
    // UI state management
    showRequestForm,
    hideRequestForm,
    setCurrentRequest,
    updateFilters,
    setSearchQuery,
    clearError,
    
    // Polling
    startPolling,
    stopPolling
  }
}

// Type exports for external use
export type { MaintenanceState, MaintenanceError }
export default useMaintenance