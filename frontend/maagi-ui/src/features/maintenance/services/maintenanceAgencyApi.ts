import { matchesSearch } from '@/utils/searchKey'
// Agency-side maintenance API service
// Provides comprehensive maintenance management capabilities for property managers and agency staff

import { createApiClient, handleApiResponse, buildQueryParams } from '@/services/apiClient'
import { getDefaultCurrency } from '@/utils/currency'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'
import type {
  MaintenanceRequest,
  WorkOrder,
  Contractor,
  MaintenanceCommunication
} from '@/types/maintenance'
import type {
  AgencyMaintenanceDashboardStats,
  AgencyMaintenanceFilters,
  AgencyMaintenanceListResponse,
  AgencyWorkOrderListResponse,
  ContractorListResponse,
  ContractorOption,
  ApproveRequestPayload,
  RejectRequestPayload,
  AssignRequestPayload,
  CompleteRequestPayload,
  CancelRequestPayload,
  MaintenanceActivityItem,
  AgencyMaintenanceReport,
  BulkActionPayload,
  BulkActionResult,
  TransitionRequest,
  TransitionAction,
  AvailableTransitionsResponse,
  StartReviewPayload,
  StartAssessmentPayload,
  PutOnHoldPayload,
  ResumePayload,
  RequireFollowUpPayload,
  StartWorkPayload
} from '../types/maintenance'

class MaintenanceAgencyApiService {
  private client: AxiosInstance
  // Note: createApiClient already uses '/api/v1' as base URL, so we just add '/maintenance'
  private baseUrl: string = '/maintenance'
  // Currency resolver — returns the tenant's configured currency
  private currencyResolver: (() => string) | null = null

  setCurrencyResolver(resolver: () => string) {
    this.currencyResolver = resolver
  }

  private get currency(): string {
    return this.currencyResolver?.() || getDefaultCurrency()
  }

  constructor() {
    this.client = createApiClient({
      timeout: 30000
    })
  }

  // ============================================
  // Dashboard & Statistics
  // ============================================

  /**
   * Get dashboard statistics for agency maintenance overview
   * Transforms backend response to frontend expected format
   */
  async getDashboardStats(): Promise<AgencyMaintenanceDashboardStats> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `${this.baseUrl}/dashboard`
      )
      const backendData = handleApiResponse(response)

      // Debug: Log raw backend response
      console.log('[MaintenanceAgencyApi] Raw dashboard response:', backendData)

      // Transform backend response to frontend format
      const transformed = this.transformDashboardResponse(backendData)
      console.log('[MaintenanceAgencyApi] Transformed dashboard stats:', transformed)

      return transformed
    } catch (error) {
      console.warn('[MaintenanceAgencyApi] Failed to fetch dashboard stats, using fallback:', error)
      return this.getMockDashboardStats()
    }
  }

  /**
   * Transform backend dashboard response to frontend format
   * Backend structure: { tenant_id, generated_at, current_month, year_to_date, quick_stats, alerts_and_warnings, ... }
   * Note: Backend GetMaintenanceDashboard doesn't populate quick_stats, data is in current_month.metrics
   */
  private transformDashboardResponse(data: any): AgencyMaintenanceDashboardStats {
    // Handle null/undefined data
    if (!data) {
      console.warn('[MaintenanceAgencyApi] Dashboard data is null/undefined, using mock')
      return this.getMockDashboardStats()
    }

    // Handle case where data is already in the expected format (mock data)
    if (data.openRequests !== undefined) {
      console.log('[MaintenanceAgencyApi] Data already in expected format')
      return data as AgencyMaintenanceDashboardStats
    }

    // Extract data from backend nested structure
    // Backend uses snake_case: current_month, year_to_date, quick_stats, alerts_and_warnings
    // IMPORTANT: Backend GetMaintenanceDashboard does NOT populate quick_stats!
    // The metrics are in current_month.metrics and year_to_date.metrics
    const currentMonthMetrics = data.current_month?.metrics || {}
    const yearToDateMetrics = data.year_to_date?.metrics || {}
    const quickStats = data.quick_stats || {}
    const alerts = data.alerts_and_warnings || []
    const recentActivities = data.recent_activities || []

    console.log('[MaintenanceAgencyApi] Raw backend data:', data)
    console.log('[MaintenanceAgencyApi] Extracted nested data:', {
      currentMonthMetrics,
      yearToDateMetrics,
      quickStats,
      alertsCount: alerts.length,
      recentActivitiesCount: recentActivities.length
    })

    // Get request counts from current month metrics (backend populates these)
    // DashboardMetrics has: total_requests, total_work_orders, total_cost, completion_rate, average_rating, emergency_requests, overdue_requests
    const totalRequestsThisMonth = currentMonthMetrics.total_requests || 0
    const totalWorkOrdersThisMonth = currentMonthMetrics.total_work_orders || 0
    const completionRate = currentMonthMetrics.completion_rate || 0

    // Use explicit status counts from quick_stats (populated by backend)
    // QuickStats now includes: open_requests, in_progress_requests, completed_this_month
    const openRequests = quickStats.open_requests || 0
    const inProgressRequests = quickStats.in_progress_requests || 0
    const completedThisMonth = quickStats.completed_this_month || 0

    // Fallback calculations if backend doesn't provide explicit counts
    const pendingRequests = quickStats.pending_requests || openRequests || 0
    const activeWorkOrders = quickStats.active_work_orders || totalWorkOrdersThisMonth || 0

    // Get emergency and overdue from metrics
    const emergencyRequests = currentMonthMetrics.emergency_requests || yearToDateMetrics.emergency_requests || 0
    const overdueRequests = currentMonthMetrics.overdue_requests || yearToDateMetrics.overdue_requests || quickStats.overdue_items || 0

    // Count emergency and overdue from alerts as fallback
    const emergencyAlert = alerts.find((a: any) => a.type === 'emergency_requests' || a.type === 'emergency' || a.type === 'overdue_requests')
    const overdueAlert = alerts.find((a: any) => a.type === 'overdue_items' || a.type === 'overdue' || a.type === 'overdue_requests')

    // Parse category breakdown from backend
    const categoryBreakdown = data.category_breakdown || []
    const requestsByCategory = categoryBreakdown.map((item: any) => ({
      category: item.category || 'general',
      count: item.count || 0,
      percentage: item.percentage || 0
    }))

    const result: AgencyMaintenanceDashboardStats = {
      // Summary counts - use explicit status counts from backend QuickStats
      // NOTE: Use nullish coalescing (??) instead of || to properly handle 0 values
      totalRequests: totalRequestsThisMonth || yearToDateMetrics.total_requests || 0,
      openRequests: openRequests ?? pendingRequests ?? 0,
      inProgressRequests: inProgressRequests ?? 0,
      inProgress: inProgressRequests ?? 0,
      assignedCount: inProgressRequests ?? 0,
      completedThisMonth: completedThisMonth ?? 0,
      overdueRequests: overdueRequests || overdueAlert?.count || 0,
      emergencyRequests: emergencyRequests || emergencyAlert?.count || 0,
      pendingApproval: pendingRequests || openRequests || 0,

      // Time-based metrics (in hours)
      averageResolutionTimeHours: 0,
      averageResolutionTime: 0,
      averageResponseTimeHours: 0,

      // Trend percentages (placeholder)
      openRequestsTrend: 0,
      completedTrend: 0,
      resolutionTimeTrend: 0,

      // Cost metrics - handle Money type from backend
      totalCostThisMonth: this.extractMoneyAmount(currentMonthMetrics.total_cost) || this.extractMoneyAmount(quickStats.monthly_spend),
      totalCostThisYear: this.extractMoneyAmount(yearToDateMetrics.total_cost),
      averageCostPerRequest: 0,

      // Satisfaction ratings
      averageSatisfactionRating: currentMonthMetrics.average_rating || yearToDateMetrics.average_rating || 0,
      satisfactionRating: currentMonthMetrics.average_rating || yearToDateMetrics.average_rating || 0,
      totalRatingsReceived: 0,

      // Breakdown data - now populated from backend
      requestsByStatus: [],
      requestsByCategory: requestsByCategory,
      requestsByPriority: [],
      requestsByProperty: []
    }

    console.log('[MaintenanceAgencyApi] Final transformed result:', result)
    console.log('[MaintenanceAgencyApi] Category breakdown:', requestsByCategory)
    return result
  }

  /**
   * Extract amount from Money type (handles both object and number formats)
   */
  private extractMoneyAmount(money: any): number {
    if (!money) return 0
    if (typeof money === 'number') return money
    if (typeof money === 'object' && money.amount !== undefined) {
      return typeof money.amount === 'number' ? money.amount : parseFloat(money.amount) || 0
    }
    return 0
  }

  /**
   * Get recent activity feed for dashboard
   */
  async getRecentActivity(limit: number = 20): Promise<MaintenanceActivityItem[]> {
    try {
      const response = await this.client.get<ApiResponse<MaintenanceActivityItem[]>>(
        `${this.baseUrl}/activity?limit=${limit}`
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to fetch recent activity, using fallback:', error)
      return this.getMockRecentActivity()
    }
  }

  // ============================================
  // Maintenance Requests - CRUD
  // ============================================

  /**
   * Get paginated list of maintenance requests with filters
   * Backend now returns proper paginated structure per API guidelines
   */
  async getRequests(filters: AgencyMaintenanceFilters = {}): Promise<AgencyMaintenanceListResponse> {
    try {
      const queryParams = buildQueryParams(filters)
      const response = await this.client.get<ApiResponse<any>>(
        `${this.baseUrl}/requests?${queryParams}`
      )
      const data = handleApiResponse(response)

      console.log('[MaintenanceAgencyApi] Raw requests response:', data)

      // Transform backend response to expected frontend structure
      return this.transformRequestsResponse(data, filters)
    } catch (error) {
      console.warn('Failed to fetch maintenance requests, using fallback:', error)
      return this.getMockRequestList(filters)
    }
  }

  /**
   * Transform backend requests response to frontend expected structure
   * Backend now returns: { requests, total, page, limit, total_pages, has_next, has_previous }
   * Frontend expects: { requests, pagination, appliedFilters }
   */
  private transformRequestsResponse(data: any, filters: AgencyMaintenanceFilters): AgencyMaintenanceListResponse {
    // Handle null/undefined
    if (!data) {
      return this.getMockRequestList(filters)
    }

    // Handle backend paginated response (new format per API guidelines)
    if (data.requests !== undefined) {
      const requests = Array.isArray(data.requests)
        ? data.requests.map(this.transformRequest.bind(this))
        : []

      return {
        requests,
        pagination: {
          page: data.page || 1,
          limit: data.limit || 10,
          total: data.total || requests.length,
          totalPages: data.total_pages || Math.ceil((data.total || requests.length) / (data.limit || 10)),
          hasNext: data.has_next || false,
          hasPrev: data.has_previous || false
        },
        appliedFilters: filters
      }
    }

    // Handle legacy array format (backwards compatibility)
    let requests: MaintenanceRequest[] = []
    if (Array.isArray(data)) {
      requests = data.map(this.transformRequest.bind(this))
    }

    console.log('[MaintenanceAgencyApi] Transformed', requests.length, 'requests from legacy array format')

    const page = filters.page || 1
    const limit = filters.limit || 25
    const total = requests.length
    const totalPages = Math.ceil(total / limit) || 1

    return {
      requests,
      pagination: {
        page,
        limit,
        total,
        totalPages,
        hasNext: page < totalPages,
        hasPrev: page > 1
      },
      appliedFilters: filters
    }
  }

  /**
   * Transform a single backend request to frontend format
   */
  private transformRequest(backendRequest: any): MaintenanceRequest {
    // Map snake_case backend fields to camelCase frontend fields
    return {
      id: backendRequest.id || backendRequest.ID,
      tenantId: backendRequest.tenant_id || backendRequest.tenantId,
      propertyId: backendRequest.property_id || backendRequest.propertyId,
      unitId: backendRequest.unit_id || backendRequest.unitId,
      renterId: backendRequest.renter_id || backendRequest.renterId,
      title: backendRequest.title || backendRequest.Title || 'Untitled Request',
      description: backendRequest.description || backendRequest.Description || '',
      category: backendRequest.category || backendRequest.Category || 'general',
      priority: backendRequest.priority || backendRequest.Priority || 'medium',
      status: backendRequest.status || backendRequest.Status || 'submitted',
      urgency: backendRequest.urgency || 'routine',
      propertyName: backendRequest.property_name || backendRequest.propertyName || '',
      propertyAddress: backendRequest.property_address || backendRequest.propertyAddress || '',
      unitNumber: backendRequest.unit_number || backendRequest.unitNumber,
      tenantName: backendRequest.tenant_name || backendRequest.tenantName || backendRequest.contact_info?.name,
      tenantSalutation: backendRequest.tenant_salutation || undefined,
      tenantEmail: backendRequest.tenant_email || backendRequest.tenantEmail || backendRequest.contact_info?.email,
      tenantPhone: backendRequest.tenant_phone || backendRequest.tenantPhone || backendRequest.contact_info?.phone,
      requestedAt: backendRequest.requested_at || backendRequest.requestedAt,
      preferredDate: backendRequest.preferred_date || backendRequest.preferredDate,
      reportedDate: backendRequest.requested_at || backendRequest.reportedDate || backendRequest.created_at || new Date().toISOString(),
      createdAt: backendRequest.created_at || backendRequest.createdAt || new Date().toISOString(),
      updatedAt: backendRequest.updated_at || backendRequest.updatedAt || new Date().toISOString(),
      images: backendRequest.images || [],
      notes: backendRequest.notes || backendRequest.internal_notes || [],
      location: backendRequest.location_details || backendRequest.location || '',
      workOrders: backendRequest.work_orders || backendRequest.workOrders || [],
      lastUpdated: backendRequest.updated_at || backendRequest.lastUpdated || new Date().toISOString(),
      createdBy: backendRequest.created_by || backendRequest.createdBy || '',
      tenantVisible: backendRequest.tenant_visible ?? backendRequest.tenantVisible ?? true,
      warrantyIssue: backendRequest.warranty_issue ?? backendRequest.warrantyIssue ?? false,
      assignedContractorId: backendRequest.assigned_contractor_id || backendRequest.assignedContractorId,
      assignedContractorName: backendRequest.assigned_contractor_name || backendRequest.assignedContractorName,
      completedDate: backendRequest.completed_at || backendRequest.completedDate,
      scheduledDate: backendRequest.scheduled_date || backendRequest.scheduledDate
    } as MaintenanceRequest
  }

  /**
   * Get a single maintenance request by ID
   */
  async getRequest(requestId: string): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.get<ApiResponse<MaintenanceRequest>>(
        `${this.baseUrl}/requests/${requestId}`
      )
      const raw = handleApiResponse(response)
      return this.transformRequest(raw)
    } catch (error) {
      console.warn('Failed to fetch maintenance request, using fallback:', error)
      return this.getMockRequest(requestId)
    }
  }

  /**
   * Create a new maintenance request (agency creating on behalf of tenant)
   * Supports optional file attachments via multipart/form-data.
   */
  async createRequest(data: Partial<MaintenanceRequest>, files?: File[]): Promise<MaintenanceRequest> {
    try {
      if (files && files.length > 0) {
        const formData = new FormData()
        for (const [key, value] of Object.entries(data)) {
          if (value !== undefined && value !== null) {
            formData.append(key, typeof value === 'object' ? JSON.stringify(value) : String(value))
          }
        }
        files.forEach((file, index) => {
          formData.append(`before_images[${index}]`, file)
        })
        const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
          `${this.baseUrl}/requests`,
          formData,
          { headers: { 'Content-Type': 'multipart/form-data' } }
        )
        return handleApiResponse(response)
      }
      // No files — send JSON as before
      const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
        `${this.baseUrl}/requests`,
        data
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to create maintenance request:', error)
      throw error
    }
  }

  /**
   * Update a maintenance request
   */
  async updateRequest(requestId: string, data: Partial<MaintenanceRequest>): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.put<ApiResponse<MaintenanceRequest>>(
        `${this.baseUrl}/requests/${requestId}`,
        data
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to update maintenance request:', error)
      throw error
    }
  }

  // ============================================
  // Maintenance Requests - Actions
  // ============================================

  // ============================================
  // Unified Transition System
  // ============================================

  /**
   * Unified transition endpoint - handles all status transitions
   */
  async transitionRequest(requestId: string, request: TransitionRequest): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
        `${this.baseUrl}/requests/${requestId}/transition`,
        request
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to transition maintenance request:', error)
      throw error
    }
  }

  /**
   * Get available transitions for a request
   */
  async getAvailableTransitions(requestId: string): Promise<AvailableTransitionsResponse> {
    try {
      const response = await this.client.get<ApiResponse<AvailableTransitionsResponse>>(
        `${this.baseUrl}/requests/${requestId}/transitions`
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to get available transitions, using fallback:', error)
      // Return empty transitions - the UI will fall back to status-based logic
      return { available_actions: [] }
    }
  }

  /**
   * Compute available transitions from status (fallback when API unavailable)
   */
  getAvailableTransitionsFromStatus(status: string): TransitionAction[] {
    const transitionMap: Record<string, TransitionAction[]> = {
      'submitted': ['start_review', 'approve', 'reject', 'cancel'],
      'reviewing': ['start_assessment', 'approve', 'reject', 'cancel'],
      'assessing': ['approve', 'reject', 'cancel'],
      'approved': ['assign', 'cancel'],
      'assigned': ['start_work', 'cancel'],
      'scheduled': ['start_work', 'cancel'],
      'in_progress': ['put_on_hold', 'complete', 'cancel'],
      'on_hold': ['resume', 'cancel'],
      'completed': ['require_follow_up'],
      'follow_up': [],
      'rejected': [],
      'cancelled': []
    }
    return transitionMap[status] || []
  }

  // ============================================
  // Individual Transition Methods (New)
  // ============================================

  /**
   * Start review process for a maintenance request
   */
  async startReview(payload: StartReviewPayload): Promise<MaintenanceRequest> {
    return this.transitionRequest(payload.requestId, { action: 'start_review' })
  }

  /**
   * Start assessment for a maintenance request
   */
  async startAssessment(payload: StartAssessmentPayload): Promise<MaintenanceRequest> {
    return this.transitionRequest(payload.requestId, { action: 'start_assessment' })
  }

  /**
   * Put a maintenance request on hold
   */
  async putOnHold(payload: PutOnHoldPayload): Promise<MaintenanceRequest> {
    return this.transitionRequest(payload.requestId, {
      action: 'put_on_hold',
      reason: payload.reason
    })
  }

  /**
   * Resume a maintenance request from on-hold status
   */
  async resumeRequest(payload: ResumePayload): Promise<MaintenanceRequest> {
    return this.transitionRequest(payload.requestId, { action: 'resume' })
  }

  /**
   * Mark a maintenance request as requiring follow-up
   */
  async requireFollowUp(payload: RequireFollowUpPayload): Promise<MaintenanceRequest> {
    return this.transitionRequest(payload.requestId, {
      action: 'require_follow_up',
      reason: payload.reason
    })
  }

  /**
   * Start work on a maintenance request
   */
  async startWork(payload: StartWorkPayload): Promise<MaintenanceRequest> {
    return this.transitionRequest(payload.requestId, { action: 'start_work' })
  }

  // ============================================
  // Existing Action Methods (Updated to use unified endpoint)
  // ============================================

  /**
   * Approve a maintenance request
   */
  async approveRequest(payload: ApproveRequestPayload): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.patch<ApiResponse<MaintenanceRequest>>(
        `${this.baseUrl}/requests/${payload.requestId}`,
        {
          action: 'approve',
          notes: payload.notes,
          // Backend expects Money type: { amount, currency }
          estimated_cost: payload.estimatedCost
            ? { amount: payload.estimatedCost, currency: this.currency }
            : undefined,
          priority_override: payload.priorityOverride
        }
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to approve maintenance request:', error)
      throw error
    }
  }

  /**
   * Reject a maintenance request
   */
  async rejectRequest(payload: RejectRequestPayload): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.patch<ApiResponse<MaintenanceRequest>>(
        `${this.baseUrl}/requests/${payload.requestId}`,
        {
          action: 'reject',
          reason: payload.reason,
          suggested_action: payload.suggestedAction
        }
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to reject maintenance request:', error)
      throw error
    }
  }

  /**
   * Assign a maintenance request to a contractor
   */
  async assignRequest(payload: AssignRequestPayload): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.patch<ApiResponse<MaintenanceRequest>>(
        `${this.baseUrl}/requests/${payload.requestId}`,
        {
          action: 'assign',
          contractor_id: payload.contractorId,
          scheduled_date: payload.scheduledDate,
          scheduled_time_slot: payload.scheduledTimeSlot,
          notes: payload.notes,
          urgent_assignment: payload.urgentAssignment,
          // Backend expects Money type: { amount, currency }
          estimated_cost: payload.estimatedCost
            ? { amount: payload.estimatedCost, currency: this.currency }
            : undefined
        }
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to assign maintenance request:', error)
      throw error
    }
  }

  /**
   * Mark a maintenance request as completed
   */
  async completeRequest(payload: CompleteRequestPayload): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.patch<ApiResponse<MaintenanceRequest>>(
        `${this.baseUrl}/requests/${payload.requestId}`,
        {
          action: 'complete',
          completion_notes: payload.completionNotes,
          actual_cost: payload.actualCost != null ? { amount: payload.actualCost, currency: this.currency } : undefined,
          after_images: payload.afterImages,
          requires_follow_up: payload.requiresFollowUp,
          follow_up_notes: payload.followUpNotes
        }
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to complete maintenance request:', error)
      throw error
    }
  }

  /**
   * Cancel a maintenance request
   */
  async cancelRequest(payload: CancelRequestPayload): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.patch<ApiResponse<MaintenanceRequest>>(
        `${this.baseUrl}/requests/${payload.requestId}`,
        {
          action: 'cancel',
          reason: payload.reason,
          refund_required: payload.refundRequired
        }
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to cancel maintenance request:', error)
      throw error
    }
  }

  // ============================================
  // Special Queries
  // ============================================

  /**
   * Get overdue maintenance requests
   */
  async getOverdueRequests(): Promise<MaintenanceRequest[]> {
    try {
      const response = await this.client.get<ApiResponse<MaintenanceRequest[]>>(
        `${this.baseUrl}/requests/overdue`
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to fetch overdue requests, using fallback:', error)
      return []
    }
  }

  /**
   * Get emergency maintenance requests
   */
  async getEmergencyRequests(): Promise<MaintenanceRequest[]> {
    try {
      const response = await this.client.get<ApiResponse<MaintenanceRequest[]>>(
        `${this.baseUrl}/requests/emergency`
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to fetch emergency requests, using fallback:', error)
      return []
    }
  }

  /**
   * Search maintenance requests.
   * Delegates to GET /requests with the free-text as the `search` query param
   * (the list endpoint already supports the full filter set). The former
   * POST /requests/search is deprecated (API simplification item 9).
   */
  async searchRequests(query: string, filters?: AgencyMaintenanceFilters): Promise<AgencyMaintenanceListResponse> {
    return this.getRequests({ ...filters, search: query })
  }

  // ============================================
  // Communication
  // ============================================

  /**
   * Add communication entry to a request
   */
  async addCommunication(
    requestId: string,
    message: string,
    isInternal: boolean = false
  ): Promise<MaintenanceCommunication> {
    try {
      const response = await this.client.post<ApiResponse<MaintenanceCommunication>>(
        `${this.baseUrl}/requests/${requestId}/communication`,
        {
          message,
          is_internal: isInternal
        }
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to add communication:', error)
      throw error
    }
  }

  /**
   * Get communication history for a request
   */
  async getCommunications(requestId: string): Promise<MaintenanceCommunication[]> {
    try {
      const response = await this.client.get<ApiResponse<MaintenanceCommunication[]>>(
        `${this.baseUrl}/requests/${requestId}/communication`
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to fetch communications:', error)
      return []
    }
  }

  // ============================================
  // Work Orders
  // ============================================

  /**
   * Get work orders with optional filters
   */
  async getWorkOrders(filters?: Record<string, any>): Promise<AgencyWorkOrderListResponse> {
    try {
      const queryParams = filters ? buildQueryParams(filters) : ''
      const response = await this.client.get<ApiResponse<AgencyWorkOrderListResponse>>(
        `${this.baseUrl}/work-orders${queryParams ? `?${queryParams}` : ''}`
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to fetch work orders, using fallback:', error)
      return this.getMockWorkOrders()
    }
  }

  /**
   * Get a single work order
   */
  async getWorkOrder(workOrderId: string): Promise<WorkOrder> {
    try {
      const response = await this.client.get<ApiResponse<WorkOrder>>(
        `${this.baseUrl}/work-orders/${workOrderId}`
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to fetch work order:', error)
      throw error
    }
  }

  /**
   * Create a work order for a maintenance request
   */
  async createWorkOrder(requestId: string, data: Partial<WorkOrder>): Promise<WorkOrder> {
    try {
      const response = await this.client.post<ApiResponse<WorkOrder>>(
        `${this.baseUrl}/work-orders`,
        {
          maintenance_request_id: requestId,
          ...data
        }
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to create work order:', error)
      throw error
    }
  }

  /**
   * Update a work order
   */
  async updateWorkOrder(workOrderId: string, data: Partial<WorkOrder>): Promise<WorkOrder> {
    try {
      const response = await this.client.put<ApiResponse<WorkOrder>>(
        `${this.baseUrl}/work-orders/${workOrderId}`,
        data
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to update work order:', error)
      throw error
    }
  }

  /**
   * Complete a work order
   */
  async completeWorkOrder(workOrderId: string, data: {
    actualCost?: number
    actualHours?: number
    notes?: string
  }): Promise<WorkOrder> {
    try {
      const response = await this.client.patch<ApiResponse<WorkOrder>>(
        `${this.baseUrl}/work-orders/${workOrderId}`,
        { action: 'complete', ...data }
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to complete work order:', error)
      throw error
    }
  }

  // ============================================
  // Contractors
  // ============================================

  /**
   * Get list of contractors
   */
  async getContractors(filters?: Record<string, any>): Promise<ContractorListResponse> {
    try {
      const queryParams = filters ? buildQueryParams(filters) : ''
      const response = await this.client.get<ApiResponse<ContractorListResponse>>(
        `${this.baseUrl}/contractors${queryParams ? `?${queryParams}` : ''}`
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to fetch contractors, using fallback:', error)
      return this.getMockContractors()
    }
  }

  /**
   * Get contractor options for assignment (with availability and matching)
   */
  async getContractorOptions(category: string): Promise<ContractorOption[]> {
    try {
      const response = await this.client.get<ApiResponse<any[]>>(
        `${this.baseUrl}/contractors/available?category=${category}`
      )
      const data = handleApiResponse(response)

      // Handle both array format and nested data format
      const rawContractors = Array.isArray(data) ? data : (data.data || [])

      // Map backend ContractorAvailabilityResponse to frontend ContractorOption
      return rawContractors.map((c: any) => this.mapContractorAvailabilityToOption(c))
    } catch (error) {
      console.warn('No contractors available for category:', category, error)
      return []
    }
  }

  /**
   * Map backend ContractorAvailabilityResponse to frontend ContractorOption
   */
  private mapContractorAvailabilityToOption(apiContractor: any): ContractorOption {
    // Determine availability status based on backend fields
    let availability: 'available' | 'busy' | 'unavailable' = 'unavailable'
    const isAvailable = apiContractor.is_available ?? apiContractor.isAvailable ?? false
    const currentWorkload = apiContractor.current_workload ?? apiContractor.currentWorkload ?? 0
    const maxJobs = apiContractor.max_concurrent_jobs ?? apiContractor.maxConcurrentJobs ?? 5

    if (isAvailable) {
      if (currentWorkload < maxJobs) {
        availability = 'available'
      } else {
        availability = 'busy'
      }
    }

    return {
      // Map contractor_id to id
      id: apiContractor.contractor_id || apiContractor.id || '',
      // Map company_name to name (since ContractorAvailabilityResponse has company_name)
      name: apiContractor.company_name || apiContractor.name || apiContractor.contact_name || '',
      company: apiContractor.company_name || apiContractor.company || '',
      specialties: apiContractor.specialties || [],
      rating: apiContractor.rating || 0,
      completedJobs: apiContractor.completed_jobs || apiContractor.completedJobs || 0,
      availability,
      available: isAvailable,
      estimatedResponseTime: apiContractor.estimated_response_time_hours
        ? `${apiContractor.estimated_response_time_hours}h`
        : undefined,
      hourlyRate: apiContractor.hourly_rate || apiContractor.hourlyRate || 0,
      emergencyAvailable: apiContractor.available_for_emergency || apiContractor.emergencyAvailable || false,
      matchScore: apiContractor.match_score || apiContractor.matchScore
    }
  }

  /**
   * Get contractor performance metrics
   */
  async getContractorPerformance(contractorId: string): Promise<{
    totalJobs: number
    completedJobs: number
    averageRating: number
    averageCompletionTime: number
    onTimePercentage: number
    recentJobs: MaintenanceRequest[]
  }> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `${this.baseUrl}/contractors/${contractorId}/performance`
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to fetch contractor performance:', error)
      throw error
    }
  }

  // ============================================
  // Reporting
  // ============================================

  /**
   * Get maintenance report
   */
  async getReport(params: {
    reportType: 'summary' | 'detailed' | 'cost_analysis' | 'contractor_performance'
    startDate: string
    endDate: string
    propertyIds?: string[]
  }): Promise<AgencyMaintenanceReport> {
    try {
      const queryParams = buildQueryParams(params)
      const response = await this.client.get<ApiResponse<AgencyMaintenanceReport>>(
        `${this.baseUrl}/reports?${queryParams}`
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to fetch maintenance report:', error)
      throw error
    }
  }

  /**
   * Get category breakdown report
   */
  async getCategoryReport(): Promise<{
    categories: { category: string; count: number; totalCost: number; percentage: number }[]
  }> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `${this.baseUrl}/reports/categories`
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to fetch category report:', error)
      throw error
    }
  }

  /**
   * Get trends report
   */
  async getTrendsReport(period: 'week' | 'month' | 'quarter' | 'year'): Promise<{
    requestVolume: { date: string; count: number }[]
    resolutionTimes: { date: string; hours: number }[]
    costs: { date: string; amount: number }[]
  }> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `${this.baseUrl}/reports/trends?period=${period}`
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to fetch trends report:', error)
      throw error
    }
  }

  // ============================================
  // Bulk Actions
  // ============================================

  /**
   * Perform bulk action on multiple requests
   */
  async bulkAction(payload: BulkActionPayload): Promise<BulkActionResult> {
    try {
      const response = await this.client.post<ApiResponse<BulkActionResult>>(
        `${this.baseUrl}/requests/bulk`,
        payload
      )
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Failed to perform bulk action:', error)
      throw error
    }
  }

  // ============================================
  // Mock Data (Development Fallbacks)
  // ============================================

  private getMockDashboardStats(): AgencyMaintenanceDashboardStats {
    return {
      totalRequests: 156,
      openRequests: 23,
      inProgressRequests: 12,
      inProgress: 12,
      assignedCount: 8,
      completedThisMonth: 34,
      overdueRequests: 3,
      emergencyRequests: 1,
      pendingApproval: 5,
      averageResolutionTimeHours: 48,
      averageResolutionTime: 48,
      averageResponseTimeHours: 4,
      openRequestsTrend: 5,
      completedTrend: 12,
      resolutionTimeTrend: -8,
      totalCostThisMonth: 12500,
      totalCostThisYear: 145000,
      averageCostPerRequest: 285,
      averageSatisfactionRating: 4.3,
      satisfactionRating: 4.3,
      totalRatingsReceived: 89,
      requestsByStatus: [
        { status: 'submitted', count: 8, percentage: 5.1 },
        { status: 'acknowledged', count: 5, percentage: 3.2 },
        { status: 'assigned', count: 12, percentage: 7.7 },
        { status: 'in_progress', count: 10, percentage: 6.4 },
        { status: 'completed', count: 115, percentage: 73.7 },
        { status: 'cancelled', count: 6, percentage: 3.8 }
      ],
      requestsByCategory: [
        { category: 'plumbing', count: 45, percentage: 28.8 },
        { category: 'electrical', count: 32, percentage: 20.5 },
        { category: 'hvac', count: 28, percentage: 17.9 },
        { category: 'appliance', count: 22, percentage: 14.1 },
        { category: 'general', count: 29, percentage: 18.6 }
      ],
      requestsByPriority: [
        { priority: 'urgent', count: 8, percentage: 5.1 },
        { priority: 'high', count: 24, percentage: 15.4 },
        { priority: 'medium', count: 78, percentage: 50.0 },
        { priority: 'low', count: 46, percentage: 29.5 }
      ],
      requestsByProperty: [
        { propertyId: 'prop-1', propertyName: 'Maple Heights', propertyAddress: '123 Maple St', requestCount: 35, openCount: 5, overdueCount: 1 },
        { propertyId: 'prop-2', propertyName: 'Oak Gardens', propertyAddress: '456 Oak Ave', requestCount: 28, openCount: 4, overdueCount: 0 },
        { propertyId: 'prop-3', propertyName: 'Pine Terrace', propertyAddress: '789 Pine Rd', requestCount: 22, openCount: 3, overdueCount: 1 }
      ]
    }
  }

  private getMockRecentActivity(): MaintenanceActivityItem[] {
    const now = new Date()
    return [
      {
        id: 'act-1',
        requestId: 'maint-101',
        requestTitle: 'Leaking kitchen faucet',
        title: 'Request Completed',
        propertyName: 'Maple Heights #204',
        activityType: 'request_completed',
        type: 'completed',
        description: 'Work completed by Quick Fix Plumbing',
        performedBy: 'contractor-1',
        performedByName: 'Quick Fix Plumbing',
        performedAt: new Date(now.getTime() - 30 * 60 * 1000).toISOString(),
        timestamp: new Date(now.getTime() - 30 * 60 * 1000).toISOString(),
        category: 'plumbing'
      },
      {
        id: 'act-2',
        requestId: 'maint-102',
        requestTitle: 'AC not cooling properly',
        title: 'Contractor Assigned',
        propertyName: 'Oak Gardens #105',
        activityType: 'contractor_assigned',
        type: 'assigned',
        description: 'Assigned to Cool Air Services',
        performedBy: 'user-1',
        performedByName: 'John Manager',
        performedAt: new Date(now.getTime() - 2 * 60 * 60 * 1000).toISOString(),
        timestamp: new Date(now.getTime() - 2 * 60 * 60 * 1000).toISOString(),
        category: 'hvac'
      },
      {
        id: 'act-3',
        requestId: 'maint-103',
        requestTitle: 'Broken window lock',
        title: 'Request Approved',
        propertyName: 'Pine Terrace #302',
        activityType: 'request_approved',
        type: 'acknowledged',
        description: 'Request approved for repair',
        performedBy: 'user-2',
        performedByName: 'Jane Admin',
        performedAt: new Date(now.getTime() - 4 * 60 * 60 * 1000).toISOString(),
        timestamp: new Date(now.getTime() - 4 * 60 * 60 * 1000).toISOString(),
        category: 'security'
      },
      {
        id: 'act-4',
        requestId: 'maint-104',
        requestTitle: 'Water heater malfunction',
        title: 'New Emergency Request',
        propertyName: 'Maple Heights #112',
        activityType: 'request_created',
        type: 'submitted',
        description: 'New emergency request submitted',
        performedBy: 'tenant-5',
        performedByName: 'Mike Tenant',
        performedAt: new Date(now.getTime() - 6 * 60 * 60 * 1000).toISOString(),
        timestamp: new Date(now.getTime() - 6 * 60 * 60 * 1000).toISOString(),
        category: 'plumbing',
        isEmergency: true
      },
      {
        id: 'act-5',
        requestId: 'maint-105',
        requestTitle: 'Garage door opener repair',
        title: 'Rating Received',
        propertyName: 'Oak Gardens #201',
        activityType: 'rating_received',
        type: 'completed',
        description: 'Tenant rated 5 stars',
        performedBy: 'tenant-6',
        performedByName: 'Sarah Tenant',
        performedAt: new Date(now.getTime() - 12 * 60 * 60 * 1000).toISOString(),
        timestamp: new Date(now.getTime() - 12 * 60 * 60 * 1000).toISOString(),
        category: 'general'
      }
    ]
  }

  private getMockRequestList(filters: AgencyMaintenanceFilters): AgencyMaintenanceListResponse {
    const mockRequests = this.getAllMockRequests()

    // Apply filters
    let filtered = mockRequests
    if (filters.status?.length) {
      filtered = filtered.filter(r => filters.status!.includes(r.status))
    }
    if (filters.category?.length) {
      filtered = filtered.filter(r => filters.category!.includes(r.category))
    }
    if (filters.priority?.length) {
      filtered = filtered.filter(r => filters.priority!.includes(r.priority))
    }
    if (filters.isEmergency) {
      filtered = filtered.filter(r => r.urgency === 'emergency')
    }
    if (filters.search) {
      const searchLower = filters.search.toLowerCase()
      filtered = filtered.filter(r =>
        matchesSearch(r.title, searchLower) ||
        matchesSearch(r.description, searchLower) ||
        matchesSearch(r.propertyName, searchLower)
      )
    }

    // Pagination
    const page = filters.page || 1
    const limit = filters.limit || 25
    const start = (page - 1) * limit
    const paginated = filtered.slice(start, start + limit)

    return {
      requests: paginated,
      pagination: {
        page,
        limit,
        total: filtered.length,
        totalPages: Math.ceil(filtered.length / limit),
        hasNext: page < Math.ceil(filtered.length / limit),
        hasPrev: page > 1
      },
      appliedFilters: filters,
      summary: {
        totalCount: filtered.length,
        emergencyCount: filtered.filter(r => r.urgency === 'emergency').length,
        overdueCount: 3
      }
    }
  }

  private getMockRequest(id: string): MaintenanceRequest {
    const requests = this.getAllMockRequests()
    return requests.find(r => r.id === id) || requests[0]
  }

  private getAllMockRequests(): MaintenanceRequest[] {
    const now = new Date()
    return [
      {
        id: 'maint-101',
        propertyId: 'prop-1',
        propertyName: 'Maple Heights',
        propertyAddress: '123 Maple St, Unit 204',
        unitNumber: '204',
        tenantId: 'tenant-1',
        tenantName: 'John Smith',
        tenantEmail: 'john.smith@email.com',
        tenantPhone: '+1 555-123-4567',
        title: 'Leaking kitchen faucet',
        description: 'The kitchen faucet has been dripping continuously for 2 days. Water pooling under sink.',
        category: 'plumbing',
        priority: 'medium',
        status: 'assigned',
        urgency: 'routine',
        location: 'Kitchen',
        reportedDate: new Date(now.getTime() - 3 * 24 * 60 * 60 * 1000).toISOString(),
        scheduledDate: new Date(now.getTime() + 1 * 24 * 60 * 60 * 1000).toISOString(),
        estimatedCost: 150,
        images: [],
        workOrders: [],
        notes: [],
        assignedContractorId: 'contractor-1',
        assignedContractorName: 'Quick Fix Plumbing',
        tenantVisible: true,
        warrantyIssue: false,
        lastUpdated: new Date(now.getTime() - 12 * 60 * 60 * 1000).toISOString(),
        createdBy: 'tenant-1'
      },
      {
        id: 'maint-102',
        propertyId: 'prop-2',
        propertyName: 'Oak Gardens',
        propertyAddress: '456 Oak Ave, Unit 105',
        unitNumber: '105',
        tenantId: 'tenant-2',
        tenantName: 'Emily Davis',
        tenantEmail: 'emily.davis@email.com',
        tenantPhone: '+1 555-234-5678',
        title: 'AC not cooling properly',
        description: 'Air conditioning unit is running but not cooling the apartment. Temperature stays above 80F.',
        category: 'hvac',
        priority: 'high',
        status: 'in_progress',
        urgency: 'urgent',
        location: 'Living Room',
        reportedDate: new Date(now.getTime() - 2 * 24 * 60 * 60 * 1000).toISOString(),
        scheduledDate: new Date(now.getTime()).toISOString(),
        estimatedCost: 350,
        images: [],
        workOrders: [],
        notes: [],
        assignedContractorId: 'contractor-2',
        assignedContractorName: 'Cool Air Services',
        tenantVisible: true,
        warrantyIssue: false,
        lastUpdated: new Date(now.getTime() - 4 * 60 * 60 * 1000).toISOString(),
        createdBy: 'tenant-2'
      },
      {
        id: 'maint-103',
        propertyId: 'prop-3',
        propertyName: 'Pine Terrace',
        propertyAddress: '789 Pine Rd, Unit 302',
        unitNumber: '302',
        tenantId: 'tenant-3',
        tenantName: 'Michael Johnson',
        tenantEmail: 'michael.j@email.com',
        tenantPhone: '+1 555-345-6789',
        title: 'Broken window lock',
        description: 'Lock on bedroom window is broken and window cannot be secured properly.',
        category: 'security',
        priority: 'high',
        status: 'submitted',
        urgency: 'urgent',
        location: 'Master Bedroom',
        reportedDate: new Date(now.getTime() - 1 * 24 * 60 * 60 * 1000).toISOString(),
        estimatedCost: 75,
        images: [],
        workOrders: [],
        notes: [],
        tenantVisible: true,
        warrantyIssue: false,
        lastUpdated: new Date(now.getTime() - 6 * 60 * 60 * 1000).toISOString(),
        createdBy: 'tenant-3'
      },
      {
        id: 'maint-104',
        propertyId: 'prop-1',
        propertyName: 'Maple Heights',
        propertyAddress: '123 Maple St, Unit 112',
        unitNumber: '112',
        tenantId: 'tenant-4',
        tenantName: 'Sarah Williams',
        tenantEmail: 'sarah.w@email.com',
        tenantPhone: '+1 555-456-7890',
        title: 'Water heater malfunction',
        description: 'No hot water since this morning. Water heater making strange noises.',
        category: 'plumbing',
        priority: 'urgent',
        status: 'submitted',
        urgency: 'emergency',
        location: 'Utility Closet',
        reportedDate: new Date(now.getTime() - 6 * 60 * 60 * 1000).toISOString(),
        estimatedCost: 500,
        images: [],
        workOrders: [],
        notes: [],
        tenantVisible: true,
        warrantyIssue: false,
        lastUpdated: new Date(now.getTime() - 6 * 60 * 60 * 1000).toISOString(),
        createdBy: 'tenant-4',
        emergencyContact: '+1 555-456-7890'
      },
      {
        id: 'maint-105',
        propertyId: 'prop-2',
        propertyName: 'Oak Gardens',
        propertyAddress: '456 Oak Ave, Unit 201',
        unitNumber: '201',
        tenantId: 'tenant-5',
        tenantName: 'Robert Brown',
        tenantEmail: 'robert.b@email.com',
        tenantPhone: '+1 555-567-8901',
        title: 'Garage door opener repair',
        description: 'Remote control for garage door opener stopped working. Replaced batteries but still not functioning.',
        category: 'appliance',
        priority: 'low',
        status: 'completed',
        urgency: 'routine',
        location: 'Garage',
        reportedDate: new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000).toISOString(),
        completedDate: new Date(now.getTime() - 2 * 24 * 60 * 60 * 1000).toISOString(),
        estimatedCost: 100,
        actualCost: 85,
        images: [],
        workOrders: [],
        notes: [],
        assignedContractorId: 'contractor-3',
        assignedContractorName: 'Home Fix Pro',
        tenantVisible: true,
        warrantyIssue: false,
        lastUpdated: new Date(now.getTime() - 2 * 24 * 60 * 60 * 1000).toISOString(),
        createdBy: 'tenant-5'
      }
    ]
  }

  private getMockWorkOrders(): AgencyWorkOrderListResponse {
    return {
      workOrders: [],
      pagination: {
        page: 1,
        limit: 25,
        total: 0,
        totalPages: 0
      }
    }
  }

  private getMockContractors(): ContractorListResponse {
    return {
      contractors: [
        {
          id: 'contractor-1',
          name: 'Mike Wilson',
          company: 'Quick Fix Plumbing',
          email: 'mike@quickfixplumbing.com',
          phone: '+1 555-111-2222',
          specialties: ['plumbing'],
          status: 'active',
          rating: 4.8,
          totalJobs: 156,
          completedJobs: 152,
          averageRating: 4.8,
          certifications: [],
          availability: {
            monday: true,
            tuesday: true,
            wednesday: true,
            thursday: true,
            friday: true,
            saturday: false,
            sunday: false,
            startTime: '08:00',
            endTime: '17:00',
            timeZone: 'America/New_York'
          },
          rates: {
            hourlyRate: 75,
            emergencyRate: 125,
            minimumCharge: 100
          },
          emergencyAvailable: true,
          insuranceInfo: {
            hasLiabilityInsurance: true,
            hasWorkerCompensation: true
          },
          documents: [],
          createdAt: '2023-01-15T00:00:00Z',
          updatedAt: '2024-11-01T00:00:00Z'
        },
        {
          id: 'contractor-2',
          name: 'James Thompson',
          company: 'Cool Air Services',
          email: 'james@coolair.com',
          phone: '+1 555-333-4444',
          specialties: ['hvac'],
          status: 'active',
          rating: 4.6,
          totalJobs: 89,
          completedJobs: 87,
          averageRating: 4.6,
          certifications: [],
          availability: {
            monday: true,
            tuesday: true,
            wednesday: true,
            thursday: true,
            friday: true,
            saturday: true,
            sunday: false,
            startTime: '07:00',
            endTime: '18:00',
            timeZone: 'America/New_York'
          },
          rates: {
            hourlyRate: 95,
            emergencyRate: 150,
            minimumCharge: 150
          },
          emergencyAvailable: true,
          insuranceInfo: {
            hasLiabilityInsurance: true,
            hasWorkerCompensation: true
          },
          documents: [],
          createdAt: '2023-03-20T00:00:00Z',
          updatedAt: '2024-10-15T00:00:00Z'
        }
      ],
      pagination: {
        page: 1,
        limit: 25,
        total: 2,
        totalPages: 1
      }
    }
  }

  private getMockContractorOptions(category: string): ContractorOption[] {
    const allOptions: ContractorOption[] = [
      {
        id: 'contractor-1',
        name: 'Mike Wilson',
        company: 'Quick Fix Plumbing',
        specialties: ['plumbing'],
        rating: 4.8,
        completedJobs: 152,
        availability: 'available',
        available: true,
        estimatedResponseTime: '2 hours',
        hourlyRate: 75,
        emergencyAvailable: true,
        matchScore: 95
      },
      {
        id: 'contractor-2',
        name: 'James Thompson',
        company: 'Cool Air Services',
        specialties: ['hvac'],
        rating: 4.6,
        completedJobs: 87,
        availability: 'available',
        available: true,
        estimatedResponseTime: '4 hours',
        hourlyRate: 95,
        emergencyAvailable: true,
        matchScore: 92
      },
      {
        id: 'contractor-3',
        name: 'David Martinez',
        company: 'Home Fix Pro',
        specialties: ['appliance', 'general', 'carpentry'],
        rating: 4.4,
        completedJobs: 203,
        availability: 'busy',
        available: false,
        estimatedResponseTime: '1 day',
        hourlyRate: 65,
        emergencyAvailable: false,
        matchScore: 78
      },
      {
        id: 'contractor-4',
        name: 'Robert Chen',
        company: 'Bright Spark Electrical',
        specialties: ['electrical', 'general'],
        rating: 4.7,
        completedJobs: 134,
        availability: 'available',
        available: true,
        estimatedResponseTime: '3 hours',
        hourlyRate: 85,
        emergencyAvailable: true,
        matchScore: 90
      }
    ]

    return allOptions.filter(c =>
      c.specialties.includes(category as any) ||
      c.specialties.includes('general')
    )
  }
}

export const maintenanceAgencyApi = new MaintenanceAgencyApiService()
export default maintenanceAgencyApi
