import { createApiClient, handleApiResponse, buildQueryParams, uploadFiles } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'
import type {
  MaintenanceRequest,
  MaintenanceCategory,
  MaintenancePriority,
  MaintenanceStatus,
  MaintenanceUrgency,
  MaintenanceImage,
  MaintenanceNote,
  CreateMaintenanceRequest,
  UpdateMaintenanceRequest,
  MaintenanceFilters,
  MaintenanceStatistics,
  MaintenanceAssignment,
  MaintenanceBulkUpdate,
  MaintenanceReport
} from '@/types/maintenance'

export interface MaintenanceListResponse {
  requests: MaintenanceRequest[]
  total: number
  page: number
  limit: number
  hasMore: boolean
}

class MaintenanceApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  /**
   * Get maintenance requests with filtering and pagination
   */
  async getMaintenanceRequests(filters?: MaintenanceFilters): Promise<MaintenanceListResponse> {
    const queryParams = buildQueryParams(filters || {})
    const response = await this.client.get<ApiResponse<any>>(
      `/maintenance/requests?${queryParams}`
    )
    const data = handleApiResponse(response)

    // Backend returns { items: [...] } (new) or { requests: [...], page, limit, has_next, has_previous } (legacy)
    const rawRequests: any[] = data.items || data.requests || data.data || []
    return {
      requests: rawRequests.map(this.transformBackendRequest),
      total: data.total || data.meta?.total || rawRequests.length,
      page: data.page || data.meta?.page || 1,
      limit: data.page_size || data.limit || data.meta?.limit || 10,
      hasMore: data.has_next || data.meta?.hasNext || false
    }
  }

  /**
   * Get a single maintenance request by ID
   */
  async getMaintenanceRequest(id: string): Promise<MaintenanceRequest> {
    const response = await this.client.get<ApiResponse<MaintenanceRequest>>(`/maintenance/requests/${id}`)
    return handleApiResponse(response)
  }

  /**
   * Create a new maintenance request
   */
  async createMaintenanceRequest(requestData: CreateMaintenanceRequest): Promise<MaintenanceRequest> {
    const { images, ...data } = requestData

    if (images && images.length > 0) {
      // Create FormData for multipart upload
      const formData = new FormData()

      // Add maintenance data
      Object.entries(data).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          if (Array.isArray(value)) {
            formData.append(key, JSON.stringify(value))
          } else {
            formData.append(key, value.toString())
          }
        }
      })

      // Add images
      images.forEach((file, index) => {
        formData.append(`images[${index}]`, file)
      })

      const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
        '/maintenance/requests',
        formData,
        {
          headers: {
            'Content-Type': 'multipart/form-data',
          },
          timeout: 60000
        }
      )
      return handleApiResponse(response)
    } else {
      const response = await this.client.post<ApiResponse<MaintenanceRequest>>('/maintenance/requests', data)
      return handleApiResponse(response)
    }
  }

  /**
   * Update an existing maintenance request
   */
  async updateMaintenanceRequest(id: string, updates: UpdateMaintenanceRequest): Promise<MaintenanceRequest> {
    const response = await this.client.patch<ApiResponse<MaintenanceRequest>>(
      `/maintenance/requests/${id}`,
      updates
    )
    return handleApiResponse(response)
  }

  /**
   * Delete a maintenance request
   */
  async deleteMaintenanceRequest(id: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(`/maintenance/requests/${id}`)
      handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to delete maintenance request')
    }
  }

  /**
   * Assign maintenance request to contractor
   */
  async assignMaintenanceRequest(assignment: MaintenanceAssignment): Promise<MaintenanceRequest> {
    const response = await this.client.post<ApiResponse<MaintenanceRequest>>(
      `/maintenance/requests/${assignment.maintenanceRequestId}/assign`,
      assignment
    )
    return handleApiResponse(response)
  }

  /**
   * Upload images to maintenance request
   */
  async uploadMaintenanceImages(
    requestId: string,
    files: File[],
    onProgress?: (progress: { loaded: number; total: number; percentage: number }) => void
  ): Promise<MaintenanceImage[]> {
    const response = await uploadFiles(
      this.client,
      `/maintenance/requests/${requestId}/images`,
      files,
      {
        allowedTypes: ['image/jpeg', 'image/png', 'image/gif', 'image/webp'],
        maxSize: 10 * 1024 * 1024, // 10MB per image
        onProgress
      }
    )
    return handleApiResponse(response)
  }

  /**
   * Delete a maintenance request image
   */
  async deleteMaintenanceImage(requestId: string, imageId: string): Promise<void> {
    const response = await this.client.delete<ApiResponse<void>>(
      `/maintenance/requests/${requestId}/images/${imageId}`
    )
    handleApiResponse(response)
  }

  /**
   * Add note to maintenance request
   */
  async addMaintenanceNote(
    requestId: string,
    content: string,
    isInternal: boolean = false
  ): Promise<MaintenanceNote> {
    const response = await this.client.post<ApiResponse<MaintenanceNote>>(
      `/maintenance/requests/${requestId}/notes`,
      { content, isInternal }
    )
    return handleApiResponse(response)
  }

  /**
   * Get maintenance request notes
   */
  async getMaintenanceNotes(requestId: string): Promise<MaintenanceNote[]> {
    const response = await this.client.get<ApiResponse<MaintenanceNote[]>>(
      `/maintenance/requests/${requestId}/notes`
    )
    return handleApiResponse(response)
  }

  /**
   * Update maintenance request status
   */
  async updateMaintenanceStatus(id: string, status: MaintenanceStatus, notes?: string): Promise<MaintenanceRequest> {
    const response = await this.client.patch<ApiResponse<MaintenanceRequest>>(
      `/maintenance/requests/${id}/status`,
      { status, notes }
    )
    return handleApiResponse(response)
  }

  /**
   * Bulk update maintenance requests
   */
  async bulkUpdateMaintenanceRequests(bulkUpdate: MaintenanceBulkUpdate): Promise<{ updated: number; failed: number }> {
    const response = await this.client.patch<ApiResponse<{ updated: number; failed: number }>>(
      '/maintenance/requests/bulk',
      bulkUpdate
    )
    return handleApiResponse(response)
  }

  /**
   * Get maintenance statistics
   */
  async getMaintenanceStatistics(dateFrom?: string, dateTo?: string): Promise<MaintenanceStatistics> {
    const queryParams = buildQueryParams({ dateFrom, dateTo })
    const response = await this.client.get<ApiResponse<MaintenanceStatistics>>(
      `/maintenance/statistics?${queryParams}`
    )
    return handleApiResponse(response)
  }

  /**
   * Get overdue maintenance requests
   */
  async getOverdueMaintenanceRequests(): Promise<MaintenanceRequest[]> {
    const response = await this.client.get<ApiResponse<MaintenanceRequest[]>>('/maintenance/requests/overdue')
    return handleApiResponse(response)
  }

  /**
   * Get urgent maintenance requests
   */
  async getUrgentMaintenanceRequests(): Promise<MaintenanceRequest[]> {
    const response = await this.client.get<ApiResponse<MaintenanceRequest[]>>('/maintenance/requests/urgent')
    return handleApiResponse(response)
  }

  /**
   * Generate maintenance report
   */
  async generateMaintenanceReport(
    period: 'week' | 'month' | 'quarter' | 'year',
    startDate?: string,
    endDate?: string
  ): Promise<MaintenanceReport> {
    const queryParams = buildQueryParams({ period, startDate, endDate })
    const response = await this.client.get<ApiResponse<MaintenanceReport>>(
      `/maintenance/reports?${queryParams}`
    )
    return handleApiResponse(response)
  }

  /**
   * Export maintenance requests
   */
  async exportMaintenanceRequests(
    format: 'csv' | 'excel' | 'pdf',
    filters?: MaintenanceFilters
  ): Promise<void> {
    const queryParams = buildQueryParams({ format, ...filters })
    const response = await this.client.get(`/maintenance/requests/export?${queryParams}`, {
      responseType: 'blob'
    })

    const blob = response.data
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `maintenance-requests-${Date.now()}.${format}`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  }

  // Transform backend snake_case response to frontend camelCase
  private transformBackendRequest(raw: any): MaintenanceRequest {
    return {
      id: raw.id,
      propertyId: raw.property_id || raw.propertyId,
      propertyName: raw.property_name || raw.propertyName,
      propertyAddress: raw.property_address || raw.propertyAddress,
      unitId: raw.unit_id || raw.unitId,
      unitNumber: raw.unit_number || raw.unitNumber,
      tenantId: raw.tenant_id || raw.tenantId,
      tenantName: raw.tenant_name || raw.tenantName,
      tenantEmail: raw.tenant_email || raw.tenantEmail,
      tenantPhone: raw.tenant_phone || raw.tenantPhone,
      title: raw.title,
      description: raw.description,
      category: raw.category,
      priority: raw.priority,
      status: raw.status,
      urgency: raw.urgency || raw.priority,
      location: raw.location || '',
      reportedDate: raw.reported_date || raw.reportedDate || raw.requested_at || raw.created_at,
      preferredDate: raw.preferred_date || raw.preferredDate,
      estimatedCost: raw.estimated_cost || raw.estimatedCost,
      actualCost: raw.actual_cost || raw.actualCost,
      images: raw.images || [],
      workOrders: raw.work_orders || raw.workOrders || [],
      notes: raw.notes || [],
      tags: raw.tags,
      assignedContractorId: raw.assigned_contractor_id || raw.assignedContractorId,
      assignedContractorName: raw.assigned_contractor_name || raw.assignedContractorName || raw.contact_info?.name,
      scheduledDate: raw.scheduled_date || raw.scheduledDate,
      completedDate: raw.completed_date || raw.completedDate,
      createdAt: raw.created_at || raw.createdAt,
      updatedAt: raw.updated_at || raw.updatedAt,
    } as unknown as MaintenanceRequest
  }

}

export const maintenanceApi = new MaintenanceApiService()

// Legacy compatibility - keep static interface for backward compatibility
export const MaintenanceService = {
  getMaintenanceRequests: (filters?: MaintenanceFilters) => maintenanceApi.getMaintenanceRequests(filters),
  getMaintenanceRequest: (id: string) => maintenanceApi.getMaintenanceRequest(id),
  createMaintenanceRequest: (data: CreateMaintenanceRequest) => maintenanceApi.createMaintenanceRequest(data),
  updateMaintenanceRequest: (id: string, updates: UpdateMaintenanceRequest) => 
    maintenanceApi.updateMaintenanceRequest(id, updates),
  deleteMaintenanceRequest: (id: string) => maintenanceApi.deleteMaintenanceRequest(id),
  assignMaintenanceRequest: (assignment: MaintenanceAssignment) => 
    maintenanceApi.assignMaintenanceRequest(assignment),
  uploadMaintenanceImages: (requestId: string, files: File[], onProgress?: any) => 
    maintenanceApi.uploadMaintenanceImages(requestId, files, onProgress),
  addMaintenanceNote: (requestId: string, content: string, isInternal?: boolean) => 
    maintenanceApi.addMaintenanceNote(requestId, content, isInternal),
  getMaintenanceNotes: (requestId: string) => maintenanceApi.getMaintenanceNotes(requestId),
  updateMaintenanceStatus: (id: string, status: MaintenanceStatus, notes?: string) => 
    maintenanceApi.updateMaintenanceStatus(id, status, notes),
  bulkUpdateMaintenanceRequests: (bulkUpdate: MaintenanceBulkUpdate) => 
    maintenanceApi.bulkUpdateMaintenanceRequests(bulkUpdate),
  getMaintenanceStatistics: (dateFrom?: string, dateTo?: string) => 
    maintenanceApi.getMaintenanceStatistics(dateFrom, dateTo),
  getOverdueMaintenanceRequests: () => maintenanceApi.getOverdueMaintenanceRequests(),
  getUrgentMaintenanceRequests: () => maintenanceApi.getUrgentMaintenanceRequests(),
  generateMaintenanceReport: (period: 'week' | 'month' | 'quarter' | 'year', startDate?: string, endDate?: string) => 
    maintenanceApi.generateMaintenanceReport(period, startDate, endDate),
  exportMaintenanceRequests: (format: 'csv' | 'excel' | 'pdf', filters?: MaintenanceFilters) => 
    maintenanceApi.exportMaintenanceRequests(format, filters)
}