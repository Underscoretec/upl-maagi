import { apiClient } from './apiClient'

interface ApiResponse<T> {
  success: boolean
  message: string
  data: T
}

// Maintenance Request Types
export interface MaintenanceRequest {
  id: string
  property_id: string
  title: string
  description: string
  priority: 'low' | 'medium' | 'high' | 'emergency'
  status:
    | 'pending'
    | 'submitted'
    | 'reviewing'
    | 'assessing'
    | 'approved'
    | 'rejected'
    | 'assigned'
    | 'scheduled'
    | 'in_progress'
    | 'on_hold'
    | 'completed'
    | 'cancelled'
    | 'follow_up'
  reported_by?: string
  assigned_to?: string
  contractor_id?: string
  estimated_cost?: number
  actual_cost?: number
  requested_date?: string
  requested_at?: string // Backend uses requested_at
  scheduled_date?: string
  completed_date?: string
  satisfaction_rating?: number
  notes?: string
  created_at: string
  updated_at: string
  // Additional optional fields from backend
  category?: string
  requestor_id?: string
  requestor_type?: 'tenant' | 'owner' | 'property_manager' | 'agent' | 'system' | 'contractor'
  location?: string
  access_instructions?: string
  contact_info?: {
    name?: string
    email?: string
    phone?: string
    preferred_contact?: 'email' | 'phone'
  }
  preferred_time_slot?: {
    start_time?: string
    end_time?: string
  }
  approval_required?: boolean
  is_overdue?: boolean
  work_order_id?: string
  is_recurring?: boolean
  recurrence_pattern?: {
    frequency?: 'daily' | 'weekly' | 'monthly' | 'quarterly' | 'yearly'
    interval?: number
    ends_on?: string
  }
  is_warranty_claim?: boolean
  warranty_details?: {
    warranty_type?: string
    warranty_provider?: string
    warranty_expiry?: string
    claim_number?: string
    claim_reason?: string
  }
  initial_assessment?: {
    severity?: string
    urgency?: string
    urgency_level?: string
    estimated_duration?: string
    requires_inspection?: boolean
    notes?: string
    safety_considerations?: string
  }
  completion_notes?: string
  customer_feedback?: string
  before_images?: string[]
  after_images?: string[]
  document_urls?: string[]
  communication_log?: Array<{
    date: string
    created_at?: string
    type: string
    message: string
    sender?: string
    notes?: string
  }>
}

export interface CreateMaintenanceRequestInput {
  property_id: string
  title: string
  description: string
  priority: 'low' | 'medium' | 'high' | 'emergency'
  requested_date?: string
  estimated_cost?: number
  notes?: string
  requestor_id?: string
  requestor_type?: 'tenant' | 'owner' | 'property_manager' | 'agent' | 'system' | 'contractor'
  category?: string
}

// Work Order Types
export interface WorkOrder {
  id: string
  request_id?: string
  property_id: string
  contractor_id?: string
  title: string
  description: string
  status: 'pending' | 'scheduled' | 'in_progress' | 'completed' | 'cancelled' | 'suspended'
  priority: 'low' | 'medium' | 'high' | 'emergency'
  budget?: number
  estimated_completion_date?: string
  scheduled_date?: string
  started_date?: string
  completed_date?: string
  actual_cost?: number
  quality_rating?: number
  notes?: string
  created_at: string
  updated_at: string
}

export interface CreateWorkOrderInput {
  request_id?: string
  property_id: string
  title: string
  description: string
  priority: 'low' | 'medium' | 'high' | 'emergency'
  budget?: number
  estimated_completion_date?: string
  scheduled_date?: string
  notes?: string
  contractor_id?: string
}

// Contractor Types
export interface Contractor {
  id: string
  name: string
  email: string
  phone: string
  company?: string
  specialization?: string
  status: 'active' | 'inactive' | 'suspended' | 'blacklisted'
  rating?: number
  availability_status?: 'available' | 'busy' | 'unavailable'
  insurance_expiry?: string
  certifications?: string[]
  created_at: string
  updated_at: string
}

export interface CreateContractorInput {
  name: string
  email: string
  phone: string
  company?: string
  specialization?: string
  insurance_expiry?: string
  certifications?: string[]
}

class MaintenanceApiService {
  private client = apiClient

  // Maintenance Requests
  async createRequest(data: CreateMaintenanceRequestInput): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
        '/maintenance/requests',
        data,
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: { message?: string } } }
      console.error('Failed to create maintenance request:', error)
      throw new Error(axiosError?.response?.data?.message || 'Failed to create maintenance request')
    }
  }

  async listRequests(filters?: {
    status?: string
    property_id?: string
    page?: number
    page_size?: number
  }): Promise<{ requests: MaintenanceRequest[]; total: number }> {
    try {
      const params = {
        page: filters?.page || 1,
        page_size: filters?.page_size || 10,
        ...(filters?.status && { status: filters.status }),
        ...(filters?.property_id && { property_id: filters.property_id }),
      }
      const response = await this.client.get<
        ApiResponse<
          | MaintenanceRequest[]
          | {
              items?: MaintenanceRequest[]
              requests?: MaintenanceRequest[]
              total?: number
              total_count?: number
            }
        >
      >('/maintenance/requests', { params })

      // Handle three response shapes the backend has used over time:
      // 1. Array directly:                 { data: MaintenanceRequest[] }
      // 2. Paginated with `items`:         { data: { items: [...], total } }   ← current
      // 3. Legacy paginated with `requests`: { data: { requests: [...], total } }
      const responseData = response.data.data

      if (Array.isArray(responseData)) {
        return {
          requests: responseData,
          total: responseData.length,
        }
      }
      const items = responseData.items ?? responseData.requests ?? []
      const total = responseData.total ?? responseData.total_count ?? items.length
      return { requests: items, total }
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: { message?: string } } }
      console.error('Failed to list maintenance requests:', error)
      throw new Error(axiosError?.response?.data?.message || 'Failed to list maintenance requests')
    }
  }

  async getRequest(id: string): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.get<ApiResponse<MaintenanceRequest>>(
        `/maintenance/requests/${id}`,
      )
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: { message?: string } } }
      console.error('Failed to get maintenance request:', error)
      throw new Error(axiosError?.response?.data?.message || 'Failed to get maintenance request')
    }
  }

  async updateRequest(
    id: string,
    data: Partial<CreateMaintenanceRequestInput>,
  ): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.put<ApiResponse<MaintenanceRequest>>(
        `/maintenance/requests/${id}`,
        data,
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to update maintenance request:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to update maintenance request')
    }
  }

  async approveRequest(
    id: string,
    data?: { estimated_cost?: { amount: number; currency: string }; notes?: string },
  ): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
        `/maintenance/requests/${id}/approve`,
        data || {},
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to approve maintenance request:', error)
      const axiosError = error as { response?: { data?: { message?: string; details?: string } } }
      const data = axiosError?.response?.data
      const message = data?.details || data?.message
      throw new Error(
        message || 'Failed to approve maintenance request',
      )
    }
  }

  async rejectRequest(id: string, reason?: string): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
        `/maintenance/requests/${id}/reject`,
        { reason },
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to reject maintenance request:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to reject maintenance request')
    }
  }

  async assignRequest(
    id: string,
    contractorId: string,
    assignedBy?: string,
    createWorkOrder?: boolean,
  ): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
        `/maintenance/requests/${id}/assign`,
        {
          contractor_id: contractorId,
          assigned_by: assignedBy,
          create_work_order: createWorkOrder,
        },
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to assign maintenance request:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to assign maintenance request')
    }
  }

  async completeRequest(
    id: string,
    data: { completion_notes: string; actual_cost?: { amount: number; currency: string } },
  ): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
        `/maintenance/requests/${id}/complete`,
        {
          completion_notes: data.completion_notes,
          ...(data.actual_cost != null && {
            actual_cost: {
              amount: Math.round(data.actual_cost.amount),
              currency: data.actual_cost.currency || 'XOF',
            },
          }),
        },
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to complete maintenance request:', error)
      const axiosError = error as { response?: { data?: { message?: string; details?: string } } }
      const msg = axiosError?.response?.data?.details || axiosError?.response?.data?.message
      throw new Error(msg || 'Failed to complete maintenance request')
    }
  }

  async cancelRequest(id: string, reason?: string): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
        `/maintenance/requests/${id}/cancel`,
        { reason },
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to cancel maintenance request:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to cancel maintenance request')
    }
  }

  async setSatisfactionRating(
    id: string,
    rating: number,
    feedback?: string,
  ): Promise<MaintenanceRequest> {
    try {
      const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
        `/maintenance/requests/${id}/rating`,
        { rating, feedback },
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to set satisfaction rating:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to set satisfaction rating')
    }
  }

  /** Get allowed transitions for current status (matches backend domain lifecycle). */
  async getAvailableTransitions(
    id: string,
  ): Promise<{ current_status: string; transitions: string[] }> {
    const response = await this.client.get<
      ApiResponse<{ current_status: string; transitions: string[] }>
    >(`/maintenance/requests/${id}/transitions`)
    return response.data.data
  }

  /**
   * Unified status transition (start_review, start_assessment, approve, reject, assign, complete, cancel, put_on_hold, resume, start_work, require_follow_up).
   * Use action-specific methods (approveRequest, assignRequest, etc.) when you need their payloads; use this for simple transitions.
   */
  async transitionRequest(
    id: string,
    body: {
      action: string
      reason?: string
      estimated_cost?: { amount: number; currency: string }
      assigned_to?: string
      create_work_order?: boolean
      completion_notes?: string
      actual_cost?: { amount: number; currency: string }
      after_images?: string[]
    },
  ): Promise<MaintenanceRequest> {
    const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
      `/maintenance/requests/${id}/transition`,
      body,
    )
    return response.data.data
  }

  async getOverdueRequests(): Promise<MaintenanceRequest[]> {
    try {
      const response = await this.client.get<ApiResponse<MaintenanceRequest[]>>(
        '/maintenance/requests/overdue',
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to get overdue requests:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to get overdue requests')
    }
  }

  async getEmergencyRequests(): Promise<MaintenanceRequest[]> {
    try {
      const response = await this.client.get<ApiResponse<MaintenanceRequest[]>>(
        '/maintenance/requests/emergency',
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to get emergency requests:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to get emergency requests')
    }
  }

  // Work Orders
  async createWorkOrder(data: CreateWorkOrderInput): Promise<WorkOrder> {
    try {
      const response = await this.client.post<ApiResponse<WorkOrder>>(
        '/maintenance/work-orders',
        data,
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to create work order:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to create work order')
    }
  }

  async listWorkOrders(filters?: {
    status?: string
    property_id?: string
    page?: number
    page_size?: number
  }): Promise<{ work_orders: WorkOrder[]; total: number }> {
    try {
      const params = {
        page: filters?.page || 1,
        page_size: filters?.page_size || 10,
        ...(filters?.status && { status: filters.status }),
        ...(filters?.property_id && { property_id: filters.property_id }),
      }
      const response = await this.client.get<
        ApiResponse<{ work_orders: WorkOrder[]; total: number }>
      >('/maintenance/work-orders', { params })
      return response.data.data
    } catch (error: any) {
      console.error('Failed to list work orders:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to list work orders')
    }
  }

  async getWorkOrder(id: string): Promise<WorkOrder> {
    try {
      const response = await this.client.get<ApiResponse<WorkOrder>>(
        `/maintenance/work-orders/${id}`,
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to get work order:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to get work order')
    }
  }

  async updateWorkOrder(id: string, data: Partial<CreateWorkOrderInput>): Promise<WorkOrder> {
    try {
      const response = await this.client.put<ApiResponse<WorkOrder>>(
        `/maintenance/work-orders/${id}`,
        data,
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to update work order:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to update work order')
    }
  }

  async assignWorkOrder(id: string, contractorId: string): Promise<WorkOrder> {
    try {
      const response = await this.client.post<ApiResponse<WorkOrder>>(
        `/maintenance/work-orders/${id}/assign`,
        { contractor_id: contractorId },
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to assign work order:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to assign work order')
    }
  }

  async scheduleWorkOrder(id: string, scheduledDate: string): Promise<WorkOrder> {
    try {
      const response = await this.client.post<ApiResponse<WorkOrder>>(
        `/maintenance/work-orders/${id}/schedule`,
        { scheduled_date: scheduledDate },
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to schedule work order:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to schedule work order')
    }
  }

  async startWorkOrder(id: string): Promise<WorkOrder> {
    try {
      const response = await this.client.post<ApiResponse<WorkOrder>>(
        `/maintenance/work-orders/${id}/start`,
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to start work order:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to start work order')
    }
  }

  async completeWorkOrder(id: string, actualCost?: number): Promise<WorkOrder> {
    try {
      const response = await this.client.post<ApiResponse<WorkOrder>>(
        `/maintenance/work-orders/${id}/complete`,
        { actual_cost: actualCost },
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to complete work order:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to complete work order')
    }
  }

  async cancelWorkOrder(id: string, reason?: string): Promise<WorkOrder> {
    try {
      const response = await this.client.post<ApiResponse<WorkOrder>>(
        `/maintenance/work-orders/${id}/cancel`,
        { reason },
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to cancel work order:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to cancel work order')
    }
  }

  async getOverdueWorkOrders(): Promise<WorkOrder[]> {
    try {
      const response = await this.client.get<ApiResponse<WorkOrder[]>>(
        '/maintenance/work-orders/overdue',
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to get overdue work orders:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to get overdue work orders')
    }
  }

  // Contractors
  async createContractor(data: CreateContractorInput): Promise<Contractor> {
    try {
      const response = await this.client.post<ApiResponse<Contractor>>(
        '/maintenance/contractors',
        data,
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to create contractor:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to create contractor')
    }
  }

  async listContractors(filters?: {
    status?: string
    specialization?: string
    page?: number
    page_size?: number
  }): Promise<{ contractors: Contractor[]; total: number }> {
    try {
      const params = {
        page: filters?.page || 1,
        page_size: filters?.page_size || 10,
        ...(filters?.status && { status: filters.status }),
        ...(filters?.specialization && { specialization: filters.specialization }),
      }
      const response = await this.client.get<
        ApiResponse<{ contractors: Contractor[]; total: number }>
      >('/maintenance/contractors', { params })
      return response.data.data
    } catch (error: any) {
      console.error('Failed to list contractors:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to list contractors')
    }
  }

  async getContractor(id: string): Promise<Contractor> {
    try {
      const response = await this.client.get<ApiResponse<Contractor>>(
        `/maintenance/contractors/${id}`,
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to get contractor:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to get contractor')
    }
  }

  async updateContractor(id: string, data: Partial<CreateContractorInput>): Promise<Contractor> {
    try {
      const response = await this.client.put<ApiResponse<Contractor>>(
        `/maintenance/contractors/${id}`,
        data,
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to update contractor:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to update contractor')
    }
  }

  async activateContractor(id: string): Promise<Contractor> {
    try {
      const response = await this.client.post<ApiResponse<Contractor>>(
        `/maintenance/contractors/${id}/activate`,
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to activate contractor:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to activate contractor')
    }
  }

  async findAvailableContractors(specialization?: string): Promise<Contractor[]> {
    try {
      const params = specialization ? { specialization } : {}
      const response = await this.client.get<ApiResponse<Contractor[]>>(
        '/maintenance/contractors/available',
        { params },
      )
      return response.data.data
    } catch (error: any) {
      console.error('Failed to find available contractors:', error)
      const axiosError = error as { response?: { data?: { message?: string } } }
      throw new Error(axiosError?.response?.data?.message || 'Failed to find available contractors')
    }
  }

  /**
   * Export a maintenance report in the given format.
   * Backend: POST /maintenance/reports/:report_id/export?format=pdf|excel|csv|json
   */
  async exportReport(
    reportId: string,
    format: 'pdf' | 'excel' | 'csv' | 'json',
  ): Promise<{
    report_id: string
    format: string
    file_name: string
    file_size?: number
    generated_at?: string
    download_url?: string
    expires_at?: string
  }> {
    try {
      const response = await this.client.post<
        ApiResponse<{
          report_id: string
          format: string
          file_name: string
          file_size?: number
          generated_at?: string
          download_url?: string
          expires_at?: string
        }>
      >(`/maintenance/reports/${reportId}/export`, null, {
        params: { format },
      })
      return response.data.data
    } catch (error: unknown) {
      const axiosError = error as { response?: { data?: { message?: string } } }
      console.error('Failed to export report:', error)
      throw new Error(
        axiosError?.response?.data?.message || 'Failed to export maintenance report',
      )
    }
  }

  /**
   * Client-side export: fetch maintenance requests and download as CSV.
   * Use when backend does not provide /maintenance/requests/export.
   */
  async exportRequestsAsCsv(filters?: {
    status?: string
    property_id?: string
    page?: number
    page_size?: number
  }): Promise<void> {
    const { requests } = await this.listRequests({ ...filters, page_size: 5000 })
    const headers = [
      'id',
      'title',
      'description',
      'priority',
      'status',
      'property_id',
      'requested_at',
      'scheduled_date',
      'completed_date',
      'created_at',
    ]
    const rows = requests.map((r) =>
      [
        r.id,
        r.title,
        r.description ?? '',
        r.priority ?? '',
        r.status ?? '',
        r.property_id ?? '',
        r.requested_at ?? r.requested_date ?? '',
        r.scheduled_date ?? '',
        r.completed_date ?? '',
        r.created_at ?? '',
      ]
        .map((v) => {
          const s = v == null ? '' : String(v)
          return s.includes(',') || s.includes('"') || s.includes('\n') ? `"${s.replace(/"/g, '""')}"` : s
        })
        .join(','),
    )
    const csv = [headers.join(','), ...rows].join('\n')
    const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `maintenance-requests-${new Date().toISOString().slice(0, 10)}.csv`
    a.click()
    URL.revokeObjectURL(url)
  }
}

export const maintenanceApi = new MaintenanceApiService()
