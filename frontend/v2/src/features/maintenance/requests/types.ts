/** The statuses of the old app; a real request starts at "submitted". */
export const REQUEST_STATUSES = [
  'submitted',
  'reviewing',
  'assessing',
  'approved',
  'assigned',
  'scheduled',
  'in_progress',
  'on_hold',
  'completed',
  'follow_up',
  'rejected',
  'cancelled',
] as const

/** The old list's sort fields, besides the reported date. */
export const REQUEST_SORTS = ['priority', 'status'] as const
export const REQUEST_PRIORITIES = ['low', 'medium', 'high', 'emergency'] as const

/** The status tabs. "In review" is both review steps. */
export const REQUEST_TABS = [
  { id: 'all', status: undefined },
  { id: 'submitted', status: 'submitted' },
  { id: 'inReview', status: 'reviewing,assessing' },
  { id: 'approved', status: 'approved' },
  { id: 'completed', status: 'completed' },
] as const

export type RequestTabId = (typeof REQUEST_TABS)[number]['id']

/** A row as GET /maintenance/requests sends it (fields seen on dev). */
export interface ApiRequestRow {
  id?: string
  title?: string
  property_name?: string
  unit_number?: string | null
  contact_info?: { name?: string } | null
  category?: string
  priority?: string
  status?: string
  requested_at?: string
  created_at?: string
}

/**
 * The list answers in two shapes: `items` + `page_size` with no filter or sort,
 * `requests` + `limit` with one (docs/MAINTENANCE_REQUESTS_PLAN.md).
 */
export interface ApiRequestList {
  items?: ApiRequestRow[] | null
  requests?: ApiRequestRow[] | null
  total?: number
  page_size?: number
  limit?: number
  total_pages?: number
}

export interface RequestRow {
  id: string
  title: string
  property: string
  unit: string
  requester: string
  category: string
  priority: string
  status: string
  /** Empty when the server gave no date that can be read. */
  reportedAt: string
}

export interface RequestPage {
  rows: RequestRow[]
  total: number
  pageSize: number
  totalPages: number
}

export interface RequestFilters {
  page: number
  pageSize: number
  /** One status, or several joined by commas. */
  status?: string
  /** The API takes one priority and one category. */
  priority?: string
  category?: string
  search?: string
  /** Only emergencies. */
  emergency?: boolean
  /** Only requests past their date. */
  overdue?: boolean
  unassigned?: boolean
  /** Newest first, unless this is set. */
  /** Newest reported first unless asked. */
  sortBy?: (typeof REQUEST_SORTS)[number]
  ascending?: boolean
}

export type RequestCounts = Record<RequestTabId, number>

/** The choices of "Group by", as the old list had them. */
export const REQUEST_GROUPS = ['none', 'property', 'renter'] as const
export type RequestGroup = (typeof REQUEST_GROUPS)[number]

export interface ApproveRequestPayload {
  action: 'approve'
  approved_by?: string
  notes?: string
  estimated_cost?: { amount: number; currency: string }
}

/** GET /maintenance/requests/{id} (fields seen on dev; the rest may be absent). */
export interface ApiRequestDetail extends ApiRequestRow {
  description?: string
  property_id?: string
  unit_id?: string | null
  previous_status?: string
  location?: string
  access_instructions?: string
  preferred_date?: string | null
  preferred_time_slot?: string
  updated_at?: string
  approved_at?: string | null
  completed_at?: string | null
  estimated_cost?: { amount?: number; currency?: string } | null
  actual_cost?: { amount?: number; currency?: string } | null
  rejection_reason?: string
  completion_notes?: string
  /** The contractor's id; all zeros when none was recorded. */
  assigned_to?: string | null
  contact_info?: { name?: string; email?: string; phone?: string } | null
  communication_log?:
    | {
        timestamp?: string
        subject?: string
        message?: string
        method?: string
        is_internal?: boolean
      }[]
    | null
}

export interface RequestMessage {
  subject: string
  message: string
  sentAt: string
  method: string
  internal: boolean
}

export interface RequestDetail extends RequestRow {
  description: string
  propertyId: string
  unitId: string
  previousStatus: string
  location: string
  accessInstructions: string
  email: string
  phone: string
  preferredDate: string
  preferredTime: string
  updatedAt: string
  approvedAt: string
  completedAt: string
  estimatedCost: { amount: number; currency: string } | null
  actualCost: { amount: number; currency: string } | null
  rejectionReason: string
  completionNotes: string
  contractorId: string
  /** Newest first. */
  messages: RequestMessage[]
}

/**
 * The changes this screen makes, in the order their buttons show. Not
 * "schedule": the server lists it, then refuses it as an unknown action.
 */
export const REQUEST_ACTIONS = [
  'start_review',
  'start_assessment',
  'approve',
  'assign',
  'start_work',
  'complete',
  'resume',
  'require_follow_up',
  'put_on_hold',
  'reject',
  'cancel',
] as const
export type RequestAction = (typeof REQUEST_ACTIONS)[number]
/** The actions that only confirm, or ask why. The others have their own dialog. */
export type SimpleAction = Exclude<RequestAction, 'approve' | 'assign' | 'complete'>

export interface Contractor {
  id: string
  company: string
  contact: string
  status: string
  specialties: string[]
  /** 0 when nobody rated them yet. */
  rating: number
  businessType: string
  email: string
  phone: string
  emergency: boolean
  completedJobs: number
  notes: string
  createdAt: string
}
