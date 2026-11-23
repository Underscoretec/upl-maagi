export interface MaintenanceRequest {
  id: string
  propertyId: string
  propertyName?: string
  propertyAddress?: string
  unitId?: string
  unitNumber?: string
  tenantId?: string
  tenantName?: string
  tenantEmail?: string
  tenantPhone?: string
  title: string
  description: string
  category: MaintenanceCategory
  priority: MaintenancePriority
  status: MaintenanceStatus
  urgency: MaintenanceUrgency
  location: string
  reportedDate: string
  preferredDate?: string
  estimatedCost?: number
  actualCost?: number
  images: MaintenanceImage[]
  workOrders: WorkOrder[]
  notes: MaintenanceNote[]
  tags?: string[]
  assignedContractorId?: string
  assignedContractorName?: string
  completedDate?: string
  scheduledDate?: string
  lastUpdated: string
  createdBy: string
  updatedBy?: string
  publicDescription?: string
  tenantVisible: boolean
  warrantyIssue: boolean
  emergencyContact?: string
  tenantRating?: number
  tenantFeedback?: string
}

export type MaintenanceCategory = 
  | 'plumbing'
  | 'electrical'
  | 'hvac'
  | 'appliance'
  | 'carpentry'
  | 'painting'
  | 'flooring'
  | 'roofing'
  | 'landscaping'
  | 'security'
  | 'cleaning'
  | 'general'
  | 'emergency'

export type MaintenancePriority = 
  | 'low'
  | 'medium'
  | 'high'
  | 'urgent'

export type MaintenanceUrgency = 
  | 'emergency'
  | 'urgent'
  | 'routine'
  | 'planned'

export type MaintenanceStatus = 
  | 'submitted'
  | 'acknowledged'
  | 'assigned'
  | 'in_progress'
  | 'waiting_parts'
  | 'waiting_approval'
  | 'completed'
  | 'closed'
  | 'cancelled'
  | 'on_hold'

export interface MaintenanceImage {
  id: string
  filename: string
  url: string
  thumbnailUrl?: string
  caption?: string
  uploadedAt: string
  uploadedBy: string
  size: number
  mimeType: string
}

export interface MaintenanceNote {
  id: string
  content: string
  author: string
  authorName: string
  createdAt: string
  isInternal: boolean
  attachments?: string[]
}

export interface WorkOrder {
  id: string
  maintenanceRequestId: string
  title: string
  description: string
  contractorId?: string
  contractorName?: string
  status: WorkOrderStatus
  priority: MaintenancePriority
  scheduledDate?: string
  startDate?: string
  completedDate?: string
  estimatedHours?: number
  actualHours?: number
  estimatedCost?: number
  actualCost?: number
  materials: WorkOrderMaterial[]
  laborCosts: LaborCost[]
  notes: string[]
  images: MaintenanceImage[]
  requiresApproval: boolean
  approvedBy?: string
  approvedDate?: string
  warrantyPeriod?: number
  followUpRequired: boolean
  createdBy: string
  createdAt: string
  updatedAt: string
}

export type WorkOrderStatus = 
  | 'draft'
  | 'pending_approval'
  | 'approved'
  | 'scheduled'
  | 'in_progress'
  | 'completed'
  | 'cancelled'
  | 'on_hold'

export interface WorkOrderMaterial {
  id: string
  name: string
  description?: string
  quantity: number
  unit: string
  unitCost: number
  totalCost: number
  supplier?: string
  partNumber?: string
  warrantyPeriod?: number
}

export interface LaborCost {
  id: string
  description: string
  hours: number
  hourlyRate: number
  totalCost: number
  contractorId?: string
  date: string
}

export interface Contractor {
  id: string
  // Backend field names (snake_case)
  company_name?: string
  contact_name?: string
  business_type?: string
  // Frontend field names (camelCase/legacy)
  name: string
  companyName?: string // Alias for company_name
  contactName?: string // Alias for contact_name
  businessType?: string // Alias for business_type
  company?: string
  email: string
  phone: string
  address?: string | ContractorAddress
  specialties: MaintenanceCategory[]
  status: ContractorStatus
  rating?: number
  totalJobs: number
  completedJobs: number
  averageRating: number
  certifications: ContractorCertification[]
  availability?: ContractorAvailability
  rates?: ContractorRates
  hourlyRate?: number  // Direct hourly rate from backend
  preferredAreas?: string[]
  emergencyAvailable: boolean
  insuranceInfo?: InsuranceInfo
  insuranceStatus?: string  // Backend computed field
  documents: ContractorDocument[]
  paymentTerms?: string
  notes?: string
  createdAt: string
  updatedAt: string
  lastActive?: string
  // Additional backend fields
  verified?: boolean
  preferredVendor?: boolean
}

export interface ContractorAddress {
  street?: string
  city?: string
  state?: string
  zip_code?: string
  country?: string
}

export type ContractorStatus =
  | 'active'
  | 'inactive'
  | 'suspended'
  | 'pending_approval'
  | 'pending'  // Backend uses 'pending' instead of 'pending_approval'
  | 'declined'
  | 'blacklisted'

export interface ContractorCertification {
  id: string
  name: string
  issuingBody: string
  issueDate: string
  expiryDate: string
  certificateNumber: string
  verified: boolean
}

export interface ContractorAvailability {
  monday: boolean
  tuesday: boolean
  wednesday: boolean
  thursday: boolean
  friday: boolean
  saturday: boolean
  sunday: boolean
  startTime: string
  endTime: string
  timeZone: string
  blackoutDates?: string[]
}

export interface ContractorRates {
  hourlyRate: number
  emergencyRate?: number
  minimumCharge?: number
  travelFee?: number
  materialMarkup?: number
}

export interface InsuranceInfo {
  hasLiabilityInsurance: boolean
  liabilityAmount?: number
  hasWorkerCompensation: boolean
  policyNumber?: string
  expiryDate?: string
  insuranceCompany?: string
}

export interface ContractorDocument {
  id: string
  name: string
  type: 'license' | 'insurance' | 'certification' | 'contract' | 'other'
  url: string
  uploadedAt: string
  expiryDate?: string
  verified: boolean
}

export interface CreateMaintenanceRequest {
  propertyId: string
  tenantId?: string
  title: string
  description: string
  category: MaintenanceCategory
  priority: MaintenancePriority
  urgency: MaintenanceUrgency
  location: string
  preferredDate?: string
  images?: File[]
  publicDescription?: string
  tenantVisible?: boolean
  warrantyIssue?: boolean
  emergencyContact?: string
  tags?: string[]
  RequestorType?: string // Backend requires this field
}

// Backend API structure (snake_case) - matches Go struct
export interface CreateMaintenanceRequestBackend {
  property_id: string
  /** The renter's unit on a multi-unit property. */
  unit_id?: string
  requestor_id: string
  requestor_type: 'tenant' | 'owner' | 'property_manager' | 'agent' | 'system' | 'contractor'
  title: string
  description: string
  category: MaintenanceCategory
  priority: MaintenancePriority
  location?: string
  access_instructions?: string
  contact_info: {
    name: string
    email: string
    phone: string
    preferred_contact: 'email' | 'phone' | 'sms'
  }
  preferred_date?: string // ISO timestamp
  preferred_time_slot?: {
    start_time: string // HH:MM format
    end_time: string   // HH:MM format
  }
  urgent_by?: string // ISO timestamp
  before_images?: string[] // Array of image URLs or File objects
  is_recurring: boolean
  recurrence_pattern?: any
  is_warranty_claim: boolean
  original_work_order_id?: string
}

export interface UpdateMaintenanceRequest {
  title?: string
  description?: string
  category?: MaintenanceCategory
  priority?: MaintenancePriority
  urgency?: MaintenanceUrgency
  location?: string
  status?: MaintenanceStatus
  preferredDate?: string
  assignedContractorId?: string
  estimatedCost?: number
  actualCost?: number
  publicDescription?: string
  tenantVisible?: boolean
  tags?: string[]
  scheduledDate?: string
  completedDate?: string
  unitId?: string | null
}

export interface MaintenanceFilters {
  propertyId?: string
  tenantId?: string
  contractorId?: string
  category?: MaintenanceCategory | MaintenanceCategory[]
  priority?: MaintenancePriority | MaintenancePriority[]
  status?: MaintenanceStatus | MaintenanceStatus[]
  urgency?: MaintenanceUrgency
  dateFrom?: string
  dateTo?: string
  assignedOnly?: boolean
  overdueOnly?: boolean
  search?: string
  tags?: string[]
  page?: number
  limit?: number
  sortBy?: 'reportedDate' | 'priority' | 'status' | 'scheduledDate' | 'completedDate'
  sortOrder?: 'asc' | 'desc'
}

export interface MaintenanceStatistics {
  total: number
  byStatus: Record<MaintenanceStatus, number>
  byCategory: Record<MaintenanceCategory, number>
  byPriority: Record<MaintenancePriority, number>
  averageResolutionTime: number
  overdueCount: number
  completedThisMonth: number
  totalCostThisMonth: number
  averageCost: number
  tenantSatisfactionRate?: number
}

export interface MaintenanceAssignment {
  maintenanceRequestId: string
  contractorId: string
  scheduledDate?: string
  estimatedCost?: number
  notes?: string
  urgentAssignment?: boolean
}

export interface MaintenanceBulkUpdate {
  requestIds: string[]
  updates: {
    status?: MaintenanceStatus
    priority?: MaintenancePriority
    assignedContractorId?: string
    scheduledDate?: string
    tags?: string[]
  }
}

export interface MaintenanceReport {
  period: 'week' | 'month' | 'quarter' | 'year'
  startDate: string
  endDate: string
  summary: MaintenanceStatistics
  trends: {
    requestVolume: Array<{ date: string; count: number }>
    resolutionTimes: Array<{ date: string; averageHours: number }>
    costs: Array<{ date: string; amount: number }>
    contractorPerformance: Array<{ 
      contractorId: string
      name: string
      jobsCompleted: number
      averageRating: number
      averageTime: number
    }>
  }
  topIssues: Array<{
    category: MaintenanceCategory
    count: number
    averageCost: number
    averageTime: number
  }>
}

export interface CreateWorkOrderRequest {
  maintenanceRequestId: string
  title: string
  description: string
  contractorId?: string
  priority: MaintenancePriority
  scheduledDate?: string
  estimatedHours?: number
  estimatedCost?: number
  materials?: Omit<WorkOrderMaterial, 'id'>[]
  requiresApproval?: boolean
  warrantyPeriod?: number
  followUpRequired?: boolean
}

export interface UpdateWorkOrderRequest {
  title?: string
  description?: string
  contractorId?: string
  priority?: MaintenancePriority
  status?: WorkOrderStatus
  scheduledDate?: string
  startDate?: string
  completedDate?: string
  estimatedHours?: number
  actualHours?: number
  estimatedCost?: number
  actualCost?: number
  notes?: string[]
  requiresApproval?: boolean
  approvedBy?: string
  followUpRequired?: boolean
}

export type BusinessType = 'individual' | 'sole_proprietorship' | 'partnership' | 'llc' | 'corporation'

export interface CreateContractorRequest {
  // Backend field names (snake_case) - required by API
  company_name: string
  contact_name: string
  business_type: BusinessType
  // Standard fields
  name?: string // Alias for contact_name (frontend compatibility)
  company?: string // Alias for company_name (frontend compatibility)
  businessType?: BusinessType // Alias for business_type (frontend compatibility)
  email: string
  phone: string
  address?: string
  specialties: MaintenanceCategory[]
  certifications?: Omit<ContractorCertification, 'id'>[]
  availability?: ContractorAvailability
  rates?: ContractorRates
  preferredAreas?: string[]
  emergencyAvailable?: boolean
  insuranceInfo?: InsuranceInfo
  paymentTerms?: string
  notes?: string
}

export interface UpdateContractorRequest {
  // Backend field names (snake_case)
  company_name?: string
  contact_name?: string
  business_type?: BusinessType
  // Standard fields
  name?: string
  company?: string
  businessType?: BusinessType
  email?: string
  phone?: string
  address?: string
  specialties?: MaintenanceCategory[]
  status?: ContractorStatus
  availability?: ContractorAvailability
  rates?: ContractorRates
  preferredAreas?: string[]
  emergencyAvailable?: boolean
  insuranceInfo?: InsuranceInfo
  paymentTerms?: string
  notes?: string
}

// Additional interfaces for comprehensive renter portal maintenance management

export interface MaintenanceContact {
  contact_method: 'phone' | 'email' | 'app_notification' | 'text'
  contact_value: string
  is_preferred: boolean
  availability_window?: {
    start_time: string
    end_time: string
    days_of_week: string[]
  }
}

export interface MaintenanceLocation {
  specific_location: string
  access_instructions?: string
  floor_level?: string
  room_or_area?: string
  additional_notes?: string
}

export interface Money {
  amount: number
  currency: string
}

export interface MaintenanceAttachment {
  id: string
  filename: string
  original_filename: string
  file_type: string
  file_size: number
  mime_type: string
  upload_date: string
  is_before_image: boolean
  is_after_image: boolean
  url: string
  thumbnail_url?: string
  description?: string
}

export interface MaintenanceCommunication {
  id: string
  maintenance_request_id: string
  sender_type: 'tenant' | 'property_manager' | 'contractor' | 'system'
  sender_name: string
  sender_email?: string
  message: string
  message_type: 'update' | 'question' | 'notification' | 'reminder'
  is_internal: boolean
  attachments: MaintenanceAttachment[]
  created_at: string
}

export interface MaintenanceEmergencyContact {
  id: string
  name: string
  role: string
  phone_number: string
  email?: string
  is_24_7_available: boolean
  specialties: MaintenanceCategory[]
  response_time_minutes: number
}

export interface MaintenanceRequestFormData {
  title: string
  description: string
  category: MaintenanceCategory
  priority: MaintenancePriority
  location: MaintenanceLocation
  contacts: MaintenanceContact[]
  availability_notes?: string
  is_emergency: boolean
  attachments?: File[]
  estimated_cost?: number
  currency?: string
}

export interface MaintenanceRequestFilters {
  status?: MaintenanceStatus[]
  category?: MaintenanceCategory[]
  priority?: MaintenancePriority[]
  property_id?: string
  date_from?: string
  date_to?: string
  is_emergency?: boolean
  assigned_contractor?: string
  page?: number
  limit?: number
  sort_by?: 'reportedDate' | 'priority' | 'status' | 'scheduledDate'
  sort_order?: 'asc' | 'desc'
}

export interface MaintenanceStats {
  total_requests: number
  pending_requests: number
  in_progress_requests: number
  completed_requests: number
  emergency_requests: number
  average_completion_time: number // in hours
  satisfaction_rating: number // 1-5 scale
  total_cost_this_month: Money
  total_cost_this_year: Money
  requests_by_category: {
    category: MaintenanceCategory
    count: number
    percentage: number
  }[]
  requests_by_status: {
    status: MaintenanceStatus
    count: number
    percentage: number
  }[]
  monthly_trends: {
    month: string
    year: number
    requests_count: number
    completed_count: number
    total_cost: Money
    average_rating: number
  }[]
}

// API Response types
export interface MaintenanceRequestListResponse {
  requests: MaintenanceRequest[]
  pagination: {
    page: number
    limit: number
    total: number
    total_pages: number
  }
  filters?: MaintenanceRequestFilters
}

export interface WorkOrderListResponse {
  work_orders: WorkOrder[]
  pagination: {
    page: number
    limit: number
    total: number
    total_pages: number
  }
}

// Error types
export interface MaintenanceError {
  code: string
  message: string
  details?: Record<string, any>
  field_errors?: Record<string, string[]>
}

// Component prop types
export interface MaintenanceComponentProps {
  loading?: boolean
  disabled?: boolean
  error?: MaintenanceError | null
  onSuccess?: (request: MaintenanceRequest) => void
  onError?: (error: MaintenanceError) => void
  onCancel?: () => void
}

// Store state types
export interface MaintenanceState {
  // Current user maintenance data
  requests: MaintenanceRequest[]
  work_orders: WorkOrder[]
  contractors: Contractor[]
  emergency_contacts: MaintenanceEmergencyContact[]
  maintenance_stats: MaintenanceStats | null
  requests_pagination: {
    page: number
    limit: number
    total: number
    total_pages: number
  }
  
  // Current request being viewed/edited
  current_request: MaintenanceRequest | null
  current_work_order: WorkOrder | null
  
  // UI state
  loading: boolean
  submitting: boolean
  error: MaintenanceError | null
  request_form_visible: boolean
  
  // Filters and search
  active_filters: MaintenanceRequestFilters
  search_query: string
  
  // Metadata
  last_updated: string | null
  has_loaded_initial_data: boolean
}

// Form validation types
export interface MaintenanceFormValidation {
  is_valid: boolean
  errors: Record<string, string[]>
  warnings: string[]
}