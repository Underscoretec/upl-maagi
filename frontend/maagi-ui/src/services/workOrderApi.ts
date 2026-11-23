import { createApiClient, handleApiResponse, buildQueryParams, uploadFiles, type MAAGIApiError } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse, PaginatedResponse } from '@/types/api'
import type {
  WorkOrder,
  WorkOrderStatus,
  WorkOrderMaterial,
  LaborCost,
  MaintenancePriority,
  CreateWorkOrderRequest,
  UpdateWorkOrderRequest,
  MaintenanceImage
} from '@/types/maintenance'

export interface WorkOrderFilters {
  maintenanceRequestId?: string
  contractorId?: string
  status?: WorkOrderStatus | WorkOrderStatus[]
  priority?: MaintenancePriority | MaintenancePriority[]
  scheduledDateFrom?: string
  scheduledDateTo?: string
  completedDateFrom?: string
  completedDateTo?: string
  requiresApproval?: boolean
  approvedOnly?: boolean
  search?: string
  page?: number
  limit?: number
  sortBy?: 'createdAt' | 'scheduledDate' | 'priority' | 'estimatedCost' | 'status'
  sortOrder?: 'asc' | 'desc'
}

export interface WorkOrderListResponse {
  workOrders: WorkOrder[]
  total: number
  page: number
  limit: number
  hasMore: boolean
}

export interface WorkOrderStatistics {
  total: number
  byStatus: Record<WorkOrderStatus, number>
  byPriority: Record<MaintenancePriority, number>
  averageCompletionTime: number
  totalCostThisMonth: number
  averageCost: number
  completedThisMonth: number
  overdueCount: number
  pendingApprovalCount: number
}

class WorkOrderApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  /**
   * Get work orders with filtering and pagination
   */
  async getWorkOrders(filters?: WorkOrderFilters): Promise<WorkOrderListResponse> {
    try {
      const queryParams = buildQueryParams(filters || {})
      const response = await this.client.get<ApiResponse<PaginatedResponse<WorkOrder>>>(
        `/work-orders?${queryParams}`
      )
      const data = handleApiResponse(response)

      // New format: data.items, data.total, data.page, data.page_size, data.has_next
      // Legacy format: data.data (array), data.meta.{total, page, limit, hasNext}
      const workOrderList = data.items || data.data || []
      return {
        workOrders: workOrderList,
        total: data.total || data.meta?.total || 0,
        page: data.page || data.meta?.page || 1,
        limit: data.page_size || data.meta?.limit || 10,
        hasMore: data.has_next || data.meta?.hasNext || false
      }
    } catch (error: any) {
      console.warn('Work orders API call failed, returning mock data for demo:', error.message)
      return this.getMockWorkOrders(filters)
    }
  }

  /**
   * Get a single work order by ID
   */
  async getWorkOrder(id: string): Promise<WorkOrder> {
    try {
      const response = await this.client.get<ApiResponse<WorkOrder>>(`/work-orders/${id}`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Work order API call failed, returning mock data for demo:', error.message)
      return this.getMockWorkOrder(id)
    }
  }

  /**
   * Create a new work order
   */
  async createWorkOrder(workOrderData: CreateWorkOrderRequest): Promise<WorkOrder> {
    try {
      const response = await this.client.post<ApiResponse<WorkOrder>>('/work-orders', workOrderData)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Create work order API call failed, returning mock data for demo:', error.message)
      return this.getMockCreatedWorkOrder(workOrderData)
    }
  }

  /**
   * Update an existing work order
   */
  async updateWorkOrder(id: string, updates: UpdateWorkOrderRequest): Promise<WorkOrder> {
    try {
      const response = await this.client.patch<ApiResponse<WorkOrder>>(`/work-orders/${id}`, updates)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update work order API call failed, returning mock data for demo:', error.message)
      return this.getMockWorkOrder(id)
    }
  }

  /**
   * Delete a work order
   */
  async deleteWorkOrder(id: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(`/work-orders/${id}`)
      handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to delete work order')
    }
  }

  /**
   * Assign work order to contractor
   */
  async assignWorkOrder(workOrderId: string, contractorId: string, scheduledDate?: string): Promise<WorkOrder> {
    try {
      const response = await this.client.patch<ApiResponse<WorkOrder>>(
        `/work-orders/${workOrderId}`,
        { action: 'assign', contractorId, scheduledDate }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Assign work order API call failed, returning mock data for demo:', error.message)
      return this.getMockWorkOrder(workOrderId)
    }
  }

  /**
   * Start work order
   */
  async startWorkOrder(id: string): Promise<WorkOrder> {
    try {
      const response = await this.client.patch<ApiResponse<WorkOrder>>(`/work-orders/${id}`, { action: 'start' })
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Start work order API call failed, returning mock data for demo:', error.message)
      return this.getMockWorkOrder(id)
    }
  }

  /**
   * Complete work order
   */
  async completeWorkOrder(
    id: string,
    completionData: {
      actualHours?: number
      actualCost?: number
      notes?: string[]
      followUpRequired?: boolean
    }
  ): Promise<WorkOrder> {
    try {
      const response = await this.client.patch<ApiResponse<WorkOrder>>(
        `/work-orders/${id}`,
        { action: 'complete', ...completionData }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Complete work order API call failed, returning mock data for demo:', error.message)
      return this.getMockWorkOrder(id)
    }
  }

  /**
   * Approve work order
   */
  async approveWorkOrder(id: string, approvalNotes?: string): Promise<WorkOrder> {
    try {
      const response = await this.client.post<ApiResponse<WorkOrder>>(
        `/work-orders/${id}/approve`,
        { notes: approvalNotes }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Approve work order API call failed, returning mock data for demo:', error.message)
      return this.getMockWorkOrder(id)
    }
  }

  /**
   * Add materials to work order
   */
  async addMaterials(workOrderId: string, materials: Omit<WorkOrderMaterial, 'id'>[]): Promise<WorkOrderMaterial[]> {
    try {
      const response = await this.client.post<ApiResponse<WorkOrderMaterial[]>>(
        `/work-orders/${workOrderId}/materials`,
        { materials }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Add materials API call failed, returning mock data for demo:', error.message)
      return this.getMockMaterials(workOrderId)
    }
  }

  /**
   * Update material
   */
  async updateMaterial(workOrderId: string, materialId: string, updates: Partial<WorkOrderMaterial>): Promise<WorkOrderMaterial> {
    try {
      const response = await this.client.patch<ApiResponse<WorkOrderMaterial>>(
        `/work-orders/${workOrderId}/materials/${materialId}`,
        updates
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update material API call failed, returning mock data for demo:', error.message)
      return this.getMockMaterial()
    }
  }

  /**
   * Delete material
   */
  async deleteMaterial(workOrderId: string, materialId: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(
        `/work-orders/${workOrderId}/materials/${materialId}`
      )
      handleApiResponse(response)
    } catch (error: any) {
      console.warn('Delete material API call failed:', error.message)
    }
  }

  /**
   * Add labor cost
   */
  async addLaborCost(workOrderId: string, laborCost: Omit<LaborCost, 'id'>): Promise<LaborCost> {
    try {
      const response = await this.client.post<ApiResponse<LaborCost>>(
        `/work-orders/${workOrderId}/labor-costs`,
        laborCost
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Add labor cost API call failed, returning mock data for demo:', error.message)
      return this.getMockLaborCost()
    }
  }

  /**
   * Upload images to work order
   */
  async uploadWorkOrderImages(
    workOrderId: string,
    files: File[],
    onProgress?: (progress: { loaded: number; total: number; percentage: number }) => void
  ): Promise<MaintenanceImage[]> {
    try {
      const response = await uploadFiles(
        this.client,
        `/work-orders/${workOrderId}/images`,
        files,
        {
          allowedTypes: ['image/jpeg', 'image/png', 'image/gif', 'image/webp'],
          maxSize: 10 * 1024 * 1024, // 10MB per image
          onProgress
        }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Upload images API call failed, returning mock data for demo:', error.message)
      return this.getMockImages(workOrderId, files)
    }
  }

  /**
   * Get work order statistics
   */
  async getWorkOrderStatistics(dateFrom?: string, dateTo?: string): Promise<WorkOrderStatistics> {
    try {
      const queryParams = buildQueryParams({ dateFrom, dateTo })
      const response = await this.client.get<ApiResponse<WorkOrderStatistics>>(
        `/work-orders/statistics?${queryParams}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get work order statistics API call failed, returning mock data for demo:', error.message)
      return this.getMockStatistics()
    }
  }

  /**
   * Get overdue work orders
   */
  async getOverdueWorkOrders(): Promise<WorkOrder[]> {
    try {
      const response = await this.client.get<ApiResponse<WorkOrder[]>>('/work-orders/overdue')
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get overdue work orders API call failed, returning mock data for demo:', error.message)
      return this.getMockOverdueWorkOrders()
    }
  }

  /**
   * Get work orders pending approval
   */
  async getPendingApprovalWorkOrders(): Promise<WorkOrder[]> {
    try {
      const response = await this.client.get<ApiResponse<WorkOrder[]>>('/work-orders/pending-approval')
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get pending approval work orders API call failed, returning mock data for demo:', error.message)
      return this.getMockPendingApprovalWorkOrders()
    }
  }

  /**
   * Export work orders
   */
  async exportWorkOrders(format: 'csv' | 'excel' | 'pdf', filters?: WorkOrderFilters): Promise<void> {
    try {
      const queryParams = buildQueryParams({ format, ...filters })
      const response = await this.client.get(`/work-orders/export?${queryParams}`, {
        responseType: 'blob'
      })
      
      const blob = response.data
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `work-orders-${Date.now()}.${format}`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
    } catch (error: any) {
      console.warn('Export work orders API call failed, creating mock export for demo:', error.message)
      this.createMockExport(format, filters)
    }
  }

  // Mock data methods for demo purposes
  private getMockWorkOrders(filters?: WorkOrderFilters): WorkOrderListResponse {
    const mockWorkOrders = this.getAllMockWorkOrders()
    
    let filtered = mockWorkOrders
    if (filters?.status) {
      const statuses = Array.isArray(filters.status) ? filters.status : [filters.status]
      filtered = filtered.filter(wo => statuses.includes(wo.status))
    }
    if (filters?.contractorId) {
      filtered = filtered.filter(wo => wo.contractorId === filters.contractorId)
    }
    if (filters?.maintenanceRequestId) {
      filtered = filtered.filter(wo => wo.maintenanceRequestId === filters.maintenanceRequestId)
    }
    if (filters?.priority) {
      const priorities = Array.isArray(filters.priority) ? filters.priority : [filters.priority]
      filtered = filtered.filter(wo => priorities.includes(wo.priority))
    }
    
    const page = filters?.page || 1
    const limit = filters?.limit || 10
    const start = (page - 1) * limit
    const paginated = filtered.slice(start, start + limit)
    
    return {
      workOrders: paginated,
      total: filtered.length,
      page,
      limit,
      hasMore: start + limit < filtered.length
    }
  }

  private getMockWorkOrder(id: string): WorkOrder {
    const workOrders = this.getAllMockWorkOrders()
    return workOrders.find(wo => wo.id === id) || workOrders[0]
  }

  private getMockCreatedWorkOrder(data: CreateWorkOrderRequest): WorkOrder {
    return {
      id: `wo-${Date.now()}`,
      maintenanceRequestId: data.maintenanceRequestId,
      title: data.title,
      description: data.description,
      contractorId: data.contractorId,
      contractorName: 'Mock Contractor',
      status: 'draft',
      priority: data.priority,
      scheduledDate: data.scheduledDate,
      estimatedHours: data.estimatedHours,
      estimatedCost: data.estimatedCost,
      materials: data.materials?.map((mat, index) => ({
        id: `mat-${Date.now()}-${index}`,
        ...mat
      })) || [],
      laborCosts: [],
      notes: [],
      images: [],
      requiresApproval: data.requiresApproval || false,
      warrantyPeriod: data.warrantyPeriod,
      followUpRequired: data.followUpRequired || false,
      createdBy: 'current-user',
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
  }

  private getMockMaterials(workOrderId: string): WorkOrderMaterial[] {
    return [
      {
        id: 'mat-1',
        name: 'PVC Pipe',
        description: '1/2 inch PVC pipe',
        quantity: 10,
        unit: 'feet',
        unitCost: 2.50,
        totalCost: 25.00,
        supplier: 'Home Depot',
        partNumber: 'PVC-12-10'
      }
    ]
  }

  private getMockMaterial(): WorkOrderMaterial {
    return {
      id: `mat-${Date.now()}`,
      name: 'Material',
      quantity: 1,
      unit: 'each',
      unitCost: 10.00,
      totalCost: 10.00
    }
  }

  private getMockLaborCost(): LaborCost {
    return {
      id: `labor-${Date.now()}`,
      description: 'Plumbing repair work',
      hours: 2,
      hourlyRate: 75,
      totalCost: 150,
      date: new Date().toISOString()
    }
  }

  private getMockImages(workOrderId: string, files: File[]): MaintenanceImage[] {
    return files.map((file, index) => ({
      id: `img-${Date.now()}-${index}`,
      filename: file.name,
      url: `https://mock-storage.example.com/${file.name}`,
      thumbnailUrl: `https://mock-storage.example.com/thumb-${file.name}`,
      caption: `Work order image ${index + 1}`,
      uploadedAt: new Date().toISOString(),
      uploadedBy: 'current-user',
      size: file.size,
      mimeType: file.type
    }))
  }

  private getMockStatistics(): WorkOrderStatistics {
    return {
      total: 89,
      byStatus: {
        'draft': 5,
        'pending_approval': 8,
        'approved': 12,
        'scheduled': 15,
        'in_progress': 18,
        'completed': 28,
        'cancelled': 2,
        'on_hold': 1
      },
      byPriority: {
        'low': 25,
        'medium': 40,
        'high': 18,
        'urgent': 6
      },
      averageCompletionTime: 48, // hours
      totalCostThisMonth: 12500,
      averageCost: 450,
      completedThisMonth: 18,
      overdueCount: 3,
      pendingApprovalCount: 8
    }
  }

  private getMockOverdueWorkOrders(): WorkOrder[] {
    const workOrders = this.getAllMockWorkOrders()
    return workOrders.filter(wo => wo.status === 'in_progress' || wo.status === 'scheduled').slice(0, 3)
  }

  private getMockPendingApprovalWorkOrders(): WorkOrder[] {
    const workOrders = this.getAllMockWorkOrders()
    return workOrders.filter(wo => wo.status === 'pending_approval').slice(0, 5)
  }

  private createMockExport(format: string, filters?: WorkOrderFilters): void {
    const workOrders = this.getMockWorkOrders(filters).workOrders
    const data = JSON.stringify(workOrders, null, 2)
    const blob = new Blob([data], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `work-orders-export-${Date.now()}.json`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  }

  private getAllMockWorkOrders(): WorkOrder[] {
    const now = new Date()
    const yesterday = new Date(now.getTime() - 24 * 60 * 60 * 1000)
    const lastWeek = new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000)
    const tomorrow = new Date(now.getTime() + 24 * 60 * 60 * 1000)
    
    return [
      {
        id: 'wo-1',
        maintenanceRequestId: 'maint-1',
        title: 'Fix Kitchen Sink Leak',
        description: 'Replace faulty faucet and repair under-sink plumbing connections',
        contractorId: 'contractor-1',
        contractorName: 'ABC Plumbing',
        status: 'scheduled',
        priority: 'medium',
        scheduledDate: tomorrow.toISOString(),
        estimatedHours: 3,
        estimatedCost: 250,
        materials: [
          {
            id: 'mat-1',
            name: 'Kitchen Faucet',
            description: 'Single handle pull-out faucet',
            quantity: 1,
            unit: 'each',
            unitCost: 120,
            totalCost: 120,
            supplier: 'Home Depot',
            partNumber: 'FAUCET-KS-120'
          }
        ],
        laborCosts: [
          {
            id: 'labor-1',
            description: 'Plumbing repair',
            hours: 3,
            hourlyRate: 75,
            totalCost: 225,
            contractorId: 'contractor-1',
            date: tomorrow.toISOString()
          }
        ],
        notes: ['Customer prefers morning appointment'],
        images: [],
        requiresApproval: false,
        warrantyPeriod: 12,
        followUpRequired: false,
        createdBy: 'user-1',
        createdAt: yesterday.toISOString(),
        updatedAt: yesterday.toISOString()
      },
      {
        id: 'wo-2',
        maintenanceRequestId: 'maint-2',
        title: 'HVAC System Repair',
        description: 'Replace faulty thermostat and clean air ducts',
        contractorId: 'contractor-2',
        contractorName: 'Climate Control Pro',
        status: 'in_progress',
        priority: 'urgent',
        scheduledDate: lastWeek.toISOString(),
        startDate: yesterday.toISOString(),
        estimatedHours: 6,
        actualHours: 4,
        estimatedCost: 800,
        actualCost: 650,
        materials: [
          {
            id: 'mat-2',
            name: 'Digital Thermostat',
            description: 'Programmable digital thermostat',
            quantity: 1,
            unit: 'each',
            unitCost: 150,
            totalCost: 150,
            supplier: 'HVAC Supply Co',
            partNumber: 'THERM-DIG-150'
          }
        ],
        laborCosts: [
          {
            id: 'labor-2',
            description: 'HVAC repair and maintenance',
            hours: 4,
            hourlyRate: 85,
            totalCost: 340,
            contractorId: 'contractor-2',
            date: yesterday.toISOString()
          }
        ],
        notes: ['System restored to normal operation', 'Recommended annual maintenance'],
        images: [],
        requiresApproval: true,
        approvedBy: 'manager-1',
        approvedDate: yesterday.toISOString(),
        warrantyPeriod: 24,
        followUpRequired: true,
        createdBy: 'user-1',
        createdAt: lastWeek.toISOString(),
        updatedAt: new Date(now.getTime() - 2 * 60 * 60 * 1000).toISOString()
      }
    ]
  }
}

export const workOrderApi = new WorkOrderApiService()

// Legacy compatibility - keep static interface for backward compatibility
export const WorkOrderService = {
  getWorkOrders: (filters?: WorkOrderFilters) => workOrderApi.getWorkOrders(filters),
  getWorkOrder: (id: string) => workOrderApi.getWorkOrder(id),
  createWorkOrder: (data: CreateWorkOrderRequest) => workOrderApi.createWorkOrder(data),
  updateWorkOrder: (id: string, updates: UpdateWorkOrderRequest) => workOrderApi.updateWorkOrder(id, updates),
  deleteWorkOrder: (id: string) => workOrderApi.deleteWorkOrder(id),
  assignWorkOrder: (workOrderId: string, contractorId: string, scheduledDate?: string) => 
    workOrderApi.assignWorkOrder(workOrderId, contractorId, scheduledDate),
  startWorkOrder: (id: string) => workOrderApi.startWorkOrder(id),
  completeWorkOrder: (id: string, completionData: any) => workOrderApi.completeWorkOrder(id, completionData),
  approveWorkOrder: (id: string, approvalNotes?: string) => workOrderApi.approveWorkOrder(id, approvalNotes),
  addMaterials: (workOrderId: string, materials: Omit<WorkOrderMaterial, 'id'>[]) => 
    workOrderApi.addMaterials(workOrderId, materials),
  updateMaterial: (workOrderId: string, materialId: string, updates: Partial<WorkOrderMaterial>) => 
    workOrderApi.updateMaterial(workOrderId, materialId, updates),
  addLaborCost: (workOrderId: string, laborCost: Omit<LaborCost, 'id'>) => 
    workOrderApi.addLaborCost(workOrderId, laborCost),
  uploadWorkOrderImages: (workOrderId: string, files: File[], onProgress?: any) => 
    workOrderApi.uploadWorkOrderImages(workOrderId, files, onProgress),
  getWorkOrderStatistics: (dateFrom?: string, dateTo?: string) => 
    workOrderApi.getWorkOrderStatistics(dateFrom, dateTo),
  getOverdueWorkOrders: () => workOrderApi.getOverdueWorkOrders(),
  getPendingApprovalWorkOrders: () => workOrderApi.getPendingApprovalWorkOrders(),
  exportWorkOrders: (format: 'csv' | 'excel' | 'pdf', filters?: WorkOrderFilters) => 
    workOrderApi.exportWorkOrders(format, filters)
}