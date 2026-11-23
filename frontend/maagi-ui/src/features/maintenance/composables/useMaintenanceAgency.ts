// Agency maintenance composable
// Provides reactive state management for maintenance operations

import { ref, computed, readonly, watch, onUnmounted } from 'vue'
import { useIntervalFn, useDebounceFn, useThrottleFn } from '@vueuse/core'
import { maintenanceAgencyApi } from '../services/maintenanceAgencyApi'
import { useTenantStore } from '@/stores/tenant'
import { useDashboardRealtimeKPIs } from '@/composables/useDashboardRealtimeKPIs'
import type {
  MaintenanceRequest,
  WorkOrder,
  Contractor,
  AgencyMaintenanceDashboardStats,
  AgencyMaintenanceFilters,
  MaintenanceActivityItem,
  ContractorOption,
  ApproveRequestPayload,
  RejectRequestPayload,
  AssignRequestPayload,
  CompleteRequestPayload,
  CancelRequestPayload,
  MaintenanceApiError,
  TransitionAction,
  StartReviewPayload,
  StartAssessmentPayload,
  PutOnHoldPayload,
  ResumePayload,
  RequireFollowUpPayload,
  StartWorkPayload
} from '../types/maintenance'

// Default filter state
const defaultFilters: AgencyMaintenanceFilters = {
  page: 1,
  limit: 10,
  sortBy: 'reportedDate',
  sortOrder: 'desc'
}

export function useMaintenanceAgency() {
  // Wire up tenant currency to the API service
  const tenantStore = useTenantStore()
  maintenanceAgencyApi.setCurrencyResolver(() => tenantStore.tenantCurrency)

  // ============================================
  // State
  // ============================================

  // Dashboard data
  const dashboardStats = ref<AgencyMaintenanceDashboardStats | null>(null)
  const recentActivity = ref<MaintenanceActivityItem[]>([])

  // Requests data
  const requests = ref<MaintenanceRequest[]>([])
  const selectedRequest = ref<MaintenanceRequest | null>(null)
  const pagination = ref({
    page: 1,
    limit: 10,
    total: 0,
    totalPages: 0,
    hasNext: false,
    hasPrev: false
  })

  // Filters
  const filters = ref<AgencyMaintenanceFilters>({ ...defaultFilters })

  // Special lists
  const emergencyRequests = ref<MaintenanceRequest[]>([])
  const overdueRequests = ref<MaintenanceRequest[]>([])

  // Contractors
  const contractors = ref<Contractor[]>([])
  const contractorOptions = ref<ContractorOption[]>([])

  // Work orders
  const workOrders = ref<WorkOrder[]>([])

  // Available transitions for selected request
  const availableTransitions = ref<TransitionAction[]>([])

  // UI state
  const loading = ref(false)
  const dashboardLoading = ref(false)
  const actionLoading = ref(false)
  const error = ref<MaintenanceApiError | null>(null)

  // Track data freshness
  const lastFetched = ref<string | null>(null)
  const hasInitialData = ref(false)

  // ============================================
  // Real-time Updates via WebSocket
  // ============================================

  const {
    isConnected: wsConnected,
    connect: connectWebSocket,
    subscribe: subscribeToKPI,
    maintenanceCounts: realtimeMaintenanceCounts
  } = useDashboardRealtimeKPIs()

  // Subscribe to maintenance updates and refresh data when changes occur
  let unsubscribeMaintenance: (() => void) | null = null

  const setupRealtimeUpdates = () => {
    // Subscribe to maintenance count changes
    unsubscribeMaintenance = subscribeToKPI('maintenance_count', async () => {
      console.log('[MaintenanceAgency] Real-time update received, refreshing data...')
      // Refresh dashboard and emergency/overdue lists
      await Promise.all([
        fetchDashboardStats(),
        fetchEmergencyRequests(),
        fetchOverdueRequests()
      ])
      lastFetched.value = new Date().toISOString()
    })
  }

  const cleanupRealtimeUpdates = () => {
    if (unsubscribeMaintenance) {
      unsubscribeMaintenance()
      unsubscribeMaintenance = null
    }
  }

  // ============================================
  // Computed Properties
  // ============================================

  // Request counts by status
  const openRequestsCount = computed(() =>
    requests.value.filter(r =>
      ['submitted', 'acknowledged', 'assigned', 'in_progress'].includes(r.status)
    ).length
  )

  const pendingApprovalCount = computed(() =>
    requests.value.filter(r => r.status === 'submitted').length
  )

  const inProgressCount = computed(() =>
    requests.value.filter(r => r.status === 'in_progress').length
  )

  const completedCount = computed(() =>
    requests.value.filter(r => r.status === 'completed').length
  )

  // Priority-based counts
  const urgentRequestsCount = computed(() =>
    requests.value.filter(r => r.priority === 'urgent' && r.status !== 'completed').length
  )

  const highPriorityCount = computed(() =>
    requests.value.filter(r => r.priority === 'high' && r.status !== 'completed').length
  )

  // Requests grouped by status (for Kanban view)
  const requestsByStatus = computed(() => {
    const grouped: Record<string, MaintenanceRequest[]> = {
      submitted: [],
      acknowledged: [],
      assigned: [],
      in_progress: [],
      waiting_parts: [],
      waiting_approval: [],
      completed: [],
      cancelled: []
    }

    requests.value.forEach(request => {
      if (grouped[request.status]) {
        grouped[request.status].push(request)
      }
    })

    return grouped
  })

  // Has active emergency requests
  const hasEmergencies = computed(() =>
    emergencyRequests.value.length > 0
  )

  // Has overdue requests
  const hasOverdue = computed(() =>
    overdueRequests.value.length > 0
  )

  // Filter active state
  const hasActiveFilters = computed(() => {
    const f = filters.value
    return !!(
      f.status?.length ||
      f.category?.length ||
      f.priority?.length ||
      f.propertyId ||
      f.contractorId ||
      f.isEmergency ||
      f.isOverdue ||
      f.search
    )
  })

  // ============================================
  // Dashboard Actions
  // ============================================

  async function fetchDashboardStats() {
    dashboardLoading.value = true
    error.value = null

    try {
      dashboardStats.value = await maintenanceAgencyApi.getDashboardStats()
    } catch (err: any) {
      console.error('Failed to fetch dashboard stats:', err)
      error.value = {
        code: 'FETCH_ERROR',
        message: 'Failed to load dashboard statistics'
      }
    } finally {
      dashboardLoading.value = false
    }
  }

  async function fetchRecentActivity(limit: number = 20) {
    try {
      recentActivity.value = await maintenanceAgencyApi.getRecentActivity(limit)
    } catch (err) {
      console.error('Failed to fetch recent activity:', err)
    }
  }

  async function fetchDashboardData() {
    await Promise.all([
      fetchDashboardStats(),
      fetchRecentActivity(),
      fetchEmergencyRequests(),
      fetchOverdueRequests()
    ])
  }

  // ============================================
  // Request List Actions
  // ============================================

  async function fetchRequests(newFilters?: Partial<AgencyMaintenanceFilters>) {
    loading.value = true
    error.value = null

    if (newFilters) {
      filters.value = { ...filters.value, ...newFilters }
    }

    try {
      const response = await maintenanceAgencyApi.getRequests(filters.value)
      requests.value = response.requests
      pagination.value = response.pagination
      lastFetched.value = new Date().toISOString()
      hasInitialData.value = true
    } catch (err: any) {
      console.error('Failed to fetch requests:', err)
      error.value = {
        code: 'FETCH_ERROR',
        message: 'Failed to load maintenance requests'
      }
    } finally {
      loading.value = false
    }
  }

  async function fetchRequest(requestId: string) {
    loading.value = true
    error.value = null

    try {
      selectedRequest.value = await maintenanceAgencyApi.getRequest(requestId)
    } catch (err: any) {
      console.error('Failed to fetch request:', err)
      error.value = {
        code: 'FETCH_ERROR',
        message: 'Failed to load maintenance request details'
      }
    } finally {
      loading.value = false
    }
  }

  async function fetchEmergencyRequests() {
    try {
      emergencyRequests.value = await maintenanceAgencyApi.getEmergencyRequests()
    } catch (err) {
      console.error('Failed to fetch emergency requests:', err)
    }
  }

  async function fetchOverdueRequests() {
    try {
      overdueRequests.value = await maintenanceAgencyApi.getOverdueRequests()
    } catch (err) {
      console.error('Failed to fetch overdue requests:', err)
    }
  }

  async function searchRequests(query: string) {
    loading.value = true
    error.value = null

    try {
      const response = await maintenanceAgencyApi.searchRequests(query, filters.value)
      requests.value = response.requests
      pagination.value = response.pagination
    } catch (err: any) {
      console.error('Failed to search requests:', err)
      error.value = {
        code: 'SEARCH_ERROR',
        message: 'Failed to search maintenance requests'
      }
    } finally {
      loading.value = false
    }
  }

  // Debounced search for better performance - prevents excessive API calls during typing
  const debouncedSearch = useDebounceFn(async (query: string) => {
    if (!query || query.length < 2) {
      // Reset to normal fetch if search is cleared or too short
      await fetchRequests()
      return
    }
    await searchRequests(query)
  }, 300)

  // Throttled refresh for poll updates - prevents overwhelming the server
  const throttledRefresh = useThrottleFn(async () => {
    await fetchRequests()
  }, 5000)

  // ============================================
  // Request Actions
  // ============================================

  async function approveRequest(payload: ApproveRequestPayload): Promise<MaintenanceRequest | null> {
    actionLoading.value = true
    error.value = null

    try {
      const updated = await maintenanceAgencyApi.approveRequest(payload)
      updateRequestInList(updated)
      if (selectedRequest.value?.id === payload.requestId) {
        selectedRequest.value = updated
      }
      return updated
    } catch (err: any) {
      console.error('Failed to approve request:', err)
      error.value = {
        code: 'ACTION_ERROR',
        message: 'Failed to approve maintenance request'
      }
      return null
    } finally {
      actionLoading.value = false
    }
  }

  async function rejectRequest(payload: RejectRequestPayload): Promise<MaintenanceRequest | null> {
    actionLoading.value = true
    error.value = null

    try {
      const updated = await maintenanceAgencyApi.rejectRequest(payload)
      updateRequestInList(updated)
      if (selectedRequest.value?.id === payload.requestId) {
        selectedRequest.value = updated
      }
      return updated
    } catch (err: any) {
      console.error('Failed to reject request:', err)
      error.value = {
        code: 'ACTION_ERROR',
        message: 'Failed to reject maintenance request'
      }
      return null
    } finally {
      actionLoading.value = false
    }
  }

  async function assignRequest(payload: AssignRequestPayload): Promise<MaintenanceRequest | null> {
    actionLoading.value = true
    error.value = null

    try {
      const updated = await maintenanceAgencyApi.assignRequest(payload)
      updateRequestInList(updated)
      if (selectedRequest.value?.id === payload.requestId) {
        selectedRequest.value = updated
      }
      return updated
    } catch (err: any) {
      console.error('Failed to assign request:', err)
      error.value = {
        code: 'ACTION_ERROR',
        message: 'Failed to assign maintenance request'
      }
      return null
    } finally {
      actionLoading.value = false
    }
  }

  async function completeRequest(payload: CompleteRequestPayload): Promise<MaintenanceRequest | null> {
    actionLoading.value = true
    error.value = null

    try {
      const updated = await maintenanceAgencyApi.completeRequest(payload)
      updateRequestInList(updated)
      if (selectedRequest.value?.id === payload.requestId) {
        selectedRequest.value = updated
      }
      return updated
    } catch (err: any) {
      console.error('Failed to complete request:', err)
      error.value = {
        code: 'ACTION_ERROR',
        message: 'Failed to complete maintenance request'
      }
      return null
    } finally {
      actionLoading.value = false
    }
  }

  async function cancelRequest(payload: CancelRequestPayload): Promise<MaintenanceRequest | null> {
    actionLoading.value = true
    error.value = null

    try {
      const updated = await maintenanceAgencyApi.cancelRequest(payload)
      updateRequestInList(updated)
      if (selectedRequest.value?.id === payload.requestId) {
        selectedRequest.value = updated
      }
      return updated
    } catch (err: any) {
      console.error('Failed to cancel request:', err)
      error.value = {
        code: 'ACTION_ERROR',
        message: 'Failed to cancel maintenance request'
      }
      return null
    } finally {
      actionLoading.value = false
    }
  }

  async function createRequest(data: Partial<MaintenanceRequest>, files?: File[]): Promise<MaintenanceRequest | null> {
    actionLoading.value = true
    error.value = null

    try {
      const created = await maintenanceAgencyApi.createRequest(data, files)
      // Refresh the requests list to include the new request
      await fetchRequests()
      return created
    } catch (err: any) {
      console.error('Failed to create request:', err)
      error.value = {
        code: 'CREATE_ERROR',
        message: 'Failed to create maintenance request'
      }
      return null
    } finally {
      actionLoading.value = false
    }
  }

  async function updateRequest(requestId: string, data: Record<string, unknown>): Promise<MaintenanceRequest | null> {
    actionLoading.value = true
    error.value = null
    try {
      const updated = await maintenanceAgencyApi.updateRequest(requestId, data as Partial<MaintenanceRequest>)
      updateRequestInList(updated)
      if (selectedRequest.value?.id === requestId) {
        selectedRequest.value = updated
      }
      return updated
    } catch (err: any) {
      console.error('Failed to update request:', err)
      error.value = {
        code: 'ACTION_ERROR',
        message: 'Failed to update maintenance request'
      }
      return null
    } finally {
      actionLoading.value = false
    }
  }

  // ============================================
  // New Transition Actions
  // ============================================

  async function fetchAvailableTransitions(requestId: string) {
    try {
      const response = await maintenanceAgencyApi.getAvailableTransitions(requestId)
      // If API returns empty, use status-based fallback
      if (response.available_actions && response.available_actions.length > 0) {
        availableTransitions.value = response.available_actions
      } else {
        // Fallback to status-based transitions
        const currentStatus = selectedRequest.value?.status || ''
        availableTransitions.value = maintenanceAgencyApi.getAvailableTransitionsFromStatus(currentStatus)
      }
    } catch (err) {
      console.error('Failed to fetch available transitions:', err)
      // Fallback to status-based transitions on error
      const currentStatus = selectedRequest.value?.status || ''
      availableTransitions.value = maintenanceAgencyApi.getAvailableTransitionsFromStatus(currentStatus)
    }
  }

  async function startReview(requestId: string): Promise<MaintenanceRequest | null> {
    actionLoading.value = true
    error.value = null

    try {
      const updated = await maintenanceAgencyApi.startReview({ requestId })
      updateRequestInList(updated)
      if (selectedRequest.value?.id === requestId) {
        selectedRequest.value = updated
        await fetchAvailableTransitions(requestId)
      }
      return updated
    } catch (err: any) {
      console.error('Failed to start review:', err)
      error.value = {
        code: 'ACTION_ERROR',
        message: 'Failed to start review'
      }
      return null
    } finally {
      actionLoading.value = false
    }
  }

  async function startAssessment(requestId: string): Promise<MaintenanceRequest | null> {
    actionLoading.value = true
    error.value = null

    try {
      const updated = await maintenanceAgencyApi.startAssessment({ requestId })
      updateRequestInList(updated)
      if (selectedRequest.value?.id === requestId) {
        selectedRequest.value = updated
        await fetchAvailableTransitions(requestId)
      }
      return updated
    } catch (err: any) {
      console.error('Failed to start assessment:', err)
      error.value = {
        code: 'ACTION_ERROR',
        message: 'Failed to start assessment'
      }
      return null
    } finally {
      actionLoading.value = false
    }
  }

  async function putOnHold(requestId: string, reason: string): Promise<MaintenanceRequest | null> {
    actionLoading.value = true
    error.value = null

    try {
      const updated = await maintenanceAgencyApi.putOnHold({ requestId, reason })
      updateRequestInList(updated)
      if (selectedRequest.value?.id === requestId) {
        selectedRequest.value = updated
        await fetchAvailableTransitions(requestId)
      }
      return updated
    } catch (err: any) {
      console.error('Failed to put request on hold:', err)
      error.value = {
        code: 'ACTION_ERROR',
        message: 'Failed to put request on hold'
      }
      return null
    } finally {
      actionLoading.value = false
    }
  }

  async function resumeRequest(requestId: string): Promise<MaintenanceRequest | null> {
    actionLoading.value = true
    error.value = null

    try {
      const updated = await maintenanceAgencyApi.resumeRequest({ requestId })
      updateRequestInList(updated)
      if (selectedRequest.value?.id === requestId) {
        selectedRequest.value = updated
        await fetchAvailableTransitions(requestId)
      }
      return updated
    } catch (err: any) {
      console.error('Failed to resume request:', err)
      error.value = {
        code: 'ACTION_ERROR',
        message: 'Failed to resume request'
      }
      return null
    } finally {
      actionLoading.value = false
    }
  }

  async function requireFollowUp(requestId: string, reason: string): Promise<MaintenanceRequest | null> {
    actionLoading.value = true
    error.value = null

    try {
      const updated = await maintenanceAgencyApi.requireFollowUp({ requestId, reason })
      updateRequestInList(updated)
      if (selectedRequest.value?.id === requestId) {
        selectedRequest.value = updated
        await fetchAvailableTransitions(requestId)
      }
      return updated
    } catch (err: any) {
      console.error('Failed to require follow-up:', err)
      error.value = {
        code: 'ACTION_ERROR',
        message: 'Failed to require follow-up'
      }
      return null
    } finally {
      actionLoading.value = false
    }
  }

  async function startWork(requestId: string): Promise<MaintenanceRequest | null> {
    actionLoading.value = true
    error.value = null

    try {
      const updated = await maintenanceAgencyApi.startWork({ requestId })
      updateRequestInList(updated)
      if (selectedRequest.value?.id === requestId) {
        selectedRequest.value = updated
        await fetchAvailableTransitions(requestId)
      }
      return updated
    } catch (err: any) {
      console.error('Failed to start work:', err)
      error.value = {
        code: 'ACTION_ERROR',
        message: 'Failed to start work'
      }
      return null
    } finally {
      actionLoading.value = false
    }
  }

  // ============================================
  // Contractor Actions
  // ============================================

  async function fetchContractors() {
    try {
      const response = await maintenanceAgencyApi.getContractors()
      contractors.value = response.contractors
    } catch (err) {
      console.error('Failed to fetch contractors:', err)
    }
  }

  async function fetchContractorOptions(category: string) {
    try {
      contractorOptions.value = await maintenanceAgencyApi.getContractorOptions(category)
    } catch (err) {
      console.error('Failed to fetch contractor options:', err)
      contractorOptions.value = []
    }
  }

  // ============================================
  // Work Order Actions
  // ============================================

  async function fetchWorkOrders(requestId?: string) {
    try {
      const response = await maintenanceAgencyApi.getWorkOrders(
        requestId ? { requestId } : undefined
      )
      workOrders.value = response.workOrders
    } catch (err) {
      console.error('Failed to fetch work orders:', err)
    }
  }

  // ============================================
  // Filter & Pagination Actions
  // ============================================

  function setFilters(newFilters: Partial<AgencyMaintenanceFilters>) {
    filters.value = { ...filters.value, ...newFilters, page: 1 }
    fetchRequests()
  }

  function resetFilters() {
    filters.value = { ...defaultFilters }
    fetchRequests()
  }

  function setPage(page: number) {
    filters.value.page = page
    fetchRequests()
  }

  function setPageSize(limit: number) {
    filters.value.limit = limit
    filters.value.page = 1
    fetchRequests()
  }

  function setSorting(sortBy: AgencyMaintenanceFilters['sortBy'], sortOrder: 'asc' | 'desc') {
    filters.value.sortBy = sortBy
    filters.value.sortOrder = sortOrder
    fetchRequests()
  }

  // ============================================
  // Helper Functions
  // ============================================

  function updateRequestInList(updated: MaintenanceRequest) {
    const index = requests.value.findIndex(r => r.id === updated.id)
    if (index !== -1) {
      requests.value[index] = updated
    }
  }

  function clearSelectedRequest() {
    selectedRequest.value = null
  }

  function clearError() {
    error.value = null
  }

  // ============================================
  // Auto-refresh (polling)
  // ============================================

  const { pause: pausePolling, resume: resumePolling, isActive: isPollingActive } = useIntervalFn(
    () => {
      if (hasInitialData.value) {
        fetchRequests()
        fetchEmergencyRequests()
        fetchOverdueRequests()
      }
    },
    60000, // 1 minute
    { immediate: false }
  )

  // ============================================
  // Return
  // ============================================

  return {
    // State (readonly where appropriate)
    dashboardStats: readonly(dashboardStats),
    recentActivity: readonly(recentActivity),
    requests: readonly(requests),
    selectedRequest: readonly(selectedRequest),
    pagination: readonly(pagination),
    filters: readonly(filters),
    emergencyRequests: readonly(emergencyRequests),
    overdueRequests: readonly(overdueRequests),
    contractors: readonly(contractors),
    contractorOptions: readonly(contractorOptions),
    workOrders: readonly(workOrders),
    availableTransitions: readonly(availableTransitions),
    loading: readonly(loading),
    dashboardLoading: readonly(dashboardLoading),
    actionLoading: readonly(actionLoading),
    error: readonly(error),
    lastFetched: readonly(lastFetched),
    hasInitialData: readonly(hasInitialData),

    // Computed
    openRequestsCount,
    pendingApprovalCount,
    inProgressCount,
    completedCount,
    urgentRequestsCount,
    highPriorityCount,
    requestsByStatus,
    hasEmergencies,
    hasOverdue,
    hasActiveFilters,

    // Dashboard actions
    fetchDashboardStats,
    fetchRecentActivity,
    fetchDashboardData,

    // Request list actions
    fetchRequests,
    fetchRequest,
    fetchEmergencyRequests,
    fetchOverdueRequests,
    searchRequests,
    debouncedSearch,
    throttledRefresh,

    // Request actions
    createRequest,
    updateRequest,
    approveRequest,
    rejectRequest,
    assignRequest,
    completeRequest,
    cancelRequest,

    // New transition actions
    fetchAvailableTransitions,
    startReview,
    startAssessment,
    putOnHold,
    resumeRequest,
    requireFollowUp,
    startWork,

    // Contractor actions
    fetchContractors,
    fetchContractorOptions,

    // Work order actions
    fetchWorkOrders,

    // Filter & pagination
    setFilters,
    resetFilters,
    setPage,
    setPageSize,
    setSorting,

    // Helpers
    clearSelectedRequest,
    clearError,

    // Polling control
    pausePolling,
    resumePolling,
    isPollingActive,

    // Real-time updates
    wsConnected,
    connectWebSocket,
    setupRealtimeUpdates,
    cleanupRealtimeUpdates,
    realtimeMaintenanceCounts
  }
}

// Export type for external use
export type UseMaintenanceAgencyReturn = ReturnType<typeof useMaintenanceAgency>
