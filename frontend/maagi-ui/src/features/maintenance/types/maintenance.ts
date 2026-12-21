// Agency-specific maintenance types
// Extends the core maintenance types for agency dashboard use cases

import type {
  MaintenanceRequest,
  MaintenanceCategory,
  MaintenancePriority,
  MaintenanceStatus,
  MaintenanceUrgency,
  WorkOrder,
  Contractor,
  MaintenanceCommunication
} from '@/types/maintenance'

// Re-export common types for convenience
export type {
  MaintenanceRequest,
  MaintenanceCategory,
  MaintenancePriority,
  MaintenanceStatus,
  MaintenanceUrgency,
  WorkOrder,
  Contractor,
  MaintenanceCommunication
}

// Agency-specific dashboard statistics
export interface AgencyMaintenanceDashboardStats {
  // Summary counts
  totalRequests: number
  openRequests: number
  inProgressRequests: number
  inProgress: number // Alias for dashboard display
  assignedCount: number
  completedThisMonth: number
  overdueRequests: number
  emergencyRequests: number
  pendingApproval: number

  // Time-based metrics
  averageResolutionTimeHours: number
  averageResolutionTime: number // Alias in hours
  averageResponseTimeHours: number

  // Trend percentages
  openRequestsTrend: number // % change vs last period
  completedTrend: number // % change vs last period
  resolutionTimeTrend: number // % change vs last period

  // Cost metrics
  totalCostThisMonth: number
  totalCostThisYear: number
  averageCostPerRequest: number

  // Satisfaction
  averageSatisfactionRating: number
  satisfactionRating: number // Alias for display
  totalRatingsReceived: number

  // Breakdown data
  requestsByStatus: StatusBreakdown[]
  requestsByCategory: CategoryBreakdown[]
  requestsByPriority: PriorityBreakdown[]
  requestsByProperty: PropertyBreakdown[]
}

export interface StatusBreakdown {
  status: MaintenanceStatus
  count: number
  percentage: number
}

export interface CategoryBreakdown {
  category: MaintenanceCategory
  count: number
  percentage: number
}

export interface PriorityBreakdown {
  priority: MaintenancePriority
  count: number
  percentage: number
}

export interface PropertyBreakdown {
  propertyId: string
  propertyName: string
  propertyAddress: string
  requestCount: number
  openCount: number
  overdueCount: number
}

// Extended MaintenanceRequest with agency-specific fields
export interface AgencyMaintenanceRequest extends MaintenanceRequest {
  // Additional fields for agency display
  propertyName: string
  propertyAddress: string
  tenantName?: string
  tenantSalutation?: string
  tenantEmail?: string
  tenantPhone?: string
  assignedContractorId?: string
  assignedContractorName?: string
  scheduledDate?: string
  dueDate?: string
  isOverdue?: boolean
  isEmergency?: boolean
  estimatedCost?: number
  actualCost?: number
  lastUpdated: string
  unitNumber?: string
}

// Agency-specific filters (more comprehensive than renter filters)
export interface AgencyMaintenanceFilters {
  // Core filters (can be array or single value for component compatibility)
  status?: MaintenanceStatus[] | string | string[]
  category?: MaintenanceCategory[] | string | string[]
  priority?: MaintenancePriority[] | string | string[]
  urgency?: MaintenanceUrgency[]

  // Entity filters
  propertyId?: string
  propertyIds?: string[]
  tenantId?: string
  contractorId?: string
  assignedTo?: string

  // Date filters
  dateFrom?: string
  dateTo?: string
  scheduledFrom?: string
  scheduledTo?: string
  completedFrom?: string
  completedTo?: string

  // Status flags
  isEmergency?: boolean
  isOverdue?: boolean
  isPendingApproval?: boolean
  isAssigned?: boolean
  isUnassigned?: boolean

  // Simplified boolean flags for components
  emergencyOnly?: boolean
  overdueOnly?: boolean
  unassignedOnly?: boolean

  // Search
  search?: string

  // Pagination
  page?: number
  limit?: number

  // Sorting
  sortBy?: 'reportedDate' | 'priority' | 'status' | 'scheduledDate' | 'completedDate' | 'estimatedCost'
  sortOrder?: 'asc' | 'desc'
}

// Agency action payloads
export interface ApproveRequestPayload {
  requestId: string
  notes?: string
  estimatedCost?: number
  priorityOverride?: MaintenancePriority
  files?: File[]
}

export interface RejectRequestPayload {
  requestId: string
  reason: string
  suggestedAction?: string
  files?: File[]
}

export interface AssignRequestPayload {
  requestId: string
  contractorId: string
  scheduledDate?: string
  scheduledTimeSlot?: string
  notes?: string
  urgentAssignment?: boolean
  estimatedCost?: number
}

export interface CompleteRequestPayload {
  requestId: string
  completionNotes: string
  actualCost?: number
  afterImages?: string[]
  requiresFollowUp?: boolean
  followUpNotes?: string
  resolutionType?: string
  satisfactionRating?: number
}

export interface CancelRequestPayload {
  requestId: string
  reason: string
  refundRequired?: boolean
}

// Activity feed item
export interface MaintenanceActivityItem {
  id: string
  requestId: string
  requestTitle: string
  title: string // Display title
  propertyName: string
  activityType: MaintenanceActivityType
  type: string // Short type for display
  description: string
  performedBy: string
  performedByName: string
  performedAt: string
  timestamp: string // Alias for performedAt
  category?: MaintenanceCategory
  priority?: MaintenancePriority
  isEmergency?: boolean
  metadata?: Record<string, any>
}

export type MaintenanceActivityType =
  | 'request_created'
  | 'request_approved'
  | 'request_rejected'
  | 'request_assigned'
  | 'request_started'
  | 'request_completed'
  | 'request_cancelled'
  | 'request_updated'
  | 'contractor_assigned'
  | 'work_order_created'
  | 'communication_added'
  | 'status_changed'
  | 'priority_changed'
  | 'rating_received'

// Chart data types for dashboard
export interface ChartDataPoint {
  label: string
  value: number
  color?: string
}

export interface TrendDataPoint {
  date: string
  value: number
  label?: string
}

export interface MaintenanceTrendData {
  period: 'day' | 'week' | 'month'
  requestVolume: TrendDataPoint[]
  resolutionTimes: TrendDataPoint[]
  costs: TrendDataPoint[]
}

// Contractor selection for assignment
export interface ContractorOption {
  id: string
  name: string
  company?: string
  specialties: MaintenanceCategory[]
  rating: number
  completedJobs: number
  availability: 'available' | 'busy' | 'unavailable'
  available: boolean // Simplified availability flag
  estimatedResponseTime?: string
  hourlyRate: number
  emergencyAvailable: boolean
  matchScore?: number // For smart matching
}

// Paginated response types
export interface AgencyMaintenanceListResponse {
  requests: MaintenanceRequest[]
  pagination: {
    page: number
    limit: number
    total: number
    totalPages: number
    hasNext: boolean
    hasPrev: boolean
  }
  appliedFilters: AgencyMaintenanceFilters
  summary?: {
    totalCount: number
    emergencyCount: number
    overdueCount: number
  }
}

export interface AgencyWorkOrderListResponse {
  workOrders: WorkOrder[]
  pagination: {
    page: number
    limit: number
    total: number
    totalPages: number
  }
}

export interface ContractorListResponse {
  contractors: Contractor[]
  pagination: {
    page: number
    limit: number
    total: number
    totalPages: number
  }
}

// Report types
export interface AgencyMaintenanceReport {
  reportType: 'summary' | 'detailed' | 'cost_analysis' | 'contractor_performance'
  period: {
    startDate: string
    endDate: string
    periodLabel: string
  }
  summary: AgencyMaintenanceDashboardStats
  trends: MaintenanceTrendData
  topIssues: {
    category: MaintenanceCategory
    count: number
    totalCost: number
    averageResolutionTime: number
  }[]
  contractorPerformance?: {
    contractorId: string
    contractorName: string
    jobsAssigned: number
    jobsCompleted: number
    averageRating: number
    averageCompletionTime: number
    totalRevenue: number
  }[]
  propertyBreakdown: PropertyBreakdown[]
}

// Error types
export interface MaintenanceApiError {
  code: string
  message: string
  details?: Record<string, any>
  fieldErrors?: Record<string, string[]>
}

// Component state types
export interface MaintenanceViewState {
  viewMode: 'list' | 'kanban' | 'calendar'
  selectedRequests: string[]
  expandedFilters: boolean
  savedFilterPresets: SavedFilterPreset[]
}

export interface SavedFilterPreset {
  id: string
  name: string
  filters: AgencyMaintenanceFilters
  isDefault?: boolean
  createdAt: string
}

// Bulk action types
export interface BulkActionPayload {
  requestIds: string[]
  action: 'assign' | 'change_priority' | 'change_status' | 'export'
  data?: {
    contractorId?: string
    priority?: MaintenancePriority
    status?: MaintenanceStatus
    exportFormat?: 'csv' | 'pdf' | 'excel'
  }
}

export interface BulkActionResult {
  successful: string[]
  failed: { id: string; error: string }[]
  totalProcessed: number
}

// Unified Transition System
export type TransitionAction =
  | 'start_review'
  | 'start_assessment'
  | 'put_on_hold'
  | 'resume'
  | 'require_follow_up'
  | 'start_work'
  | 'approve'
  | 'reject'
  | 'assign'
  | 'complete'
  | 'cancel'

export interface TransitionRequest {
  action: TransitionAction
  reason?: string // for reject, put_on_hold, cancel, require_follow_up
  estimated_cost?: { amount: number; currency: string } // for approve
  assigned_to?: string // UUID for assign
  create_work_order?: boolean // for assign
  completion_notes?: string // for complete
  actual_cost?: { amount: number; currency: string } // for complete
  after_images?: string[] // for complete
}

export interface AvailableTransitionsResponse {
  available_actions: TransitionAction[]
}

// Specific transition payload types
export interface StartReviewPayload {
  requestId: string
}

export interface StartAssessmentPayload {
  requestId: string
}

export interface PutOnHoldPayload {
  requestId: string
  reason: string
}

export interface ResumePayload {
  requestId: string
}

export interface RequireFollowUpPayload {
  requestId: string
  reason: string
}

export interface StartWorkPayload {
  requestId: string
}
