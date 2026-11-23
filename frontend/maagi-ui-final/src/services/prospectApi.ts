import type { AxiosInstance } from 'axios'
import { apiClient } from './apiClient'
import { eventBus } from '@/utils/event-bus'
import { toast } from '@/utils/toast'

interface ApiResponse<T> {
  success: boolean
  message: string
  data: T
}

export interface Prospect {
  id: string
  first_name: string
  last_name: string
  email: string
  phone?: string
  phone_number?: string // Backend uses phone_number
  PhoneNumber?: string // Alternative field name
  status:
    | 'prospect'
    | 'applicant'
    | 'application_submitted'
    | 'in_vetting'
    | 'approved'
    | 'rejected'
    | 'renter'
  created_at: string
  updated_at: string
  renter_profile_id?: string | null
  converted_to_renter_at?: string | null
  property_id?: string
  lease_id?: string
  status_history?: Array<{
    from_status: string | null
    to_status: string
    transition_at: string
    transition_by: string
    reason: string
  }>
  interested_properties?: string[]
  desired_move_date?: string
  budget_range?: {
    min?: { amount?: number; currency?: string }
    max?: { amount?: number; currency?: string }
    currency: string
  }
  source?: string
  source_details?: Record<string, unknown>
  personal_info?: Record<string, unknown>
  employment_info?: Record<string, unknown>
  references?: Array<unknown>
  documents?: Array<unknown>
  tags?: string[]
  metadata?: Record<string, unknown>
  [key: string]: any
}

export interface Money {
  amount: number
  currency: string
}

export interface BudgetRange {
  min?: Money
  max?: Money
  currency: string
}

/** Reference for submit-application (backend requires at least one) */
export interface ApplicationReference {
  name: string
  relationship: string
  phone: string
  email?: string
  years_known?: number
}

/** Payload for POST /rental/prospects/:id/submit-application */
export interface SubmitApplicationPayload {
  personal_info: Record<string, unknown> & { date_of_birth?: string }
  employment_info: Record<string, unknown> & { employment_status?: string }
  references?: ApplicationReference[]
  documents?: Array<Record<string, unknown>>
  consent_credit_check: boolean
}

/** Response from GET /rental/prospects/:id/vetting-status */
export interface VettingStatusResponse {
  prospect_id: string
  vetting_workflow_id?: string
  status: string
  overall_score?: number
  pass_threshold?: number
  completed_steps: number
  total_steps: number
  started_at?: string
  completed_at?: string
  passed?: boolean
  failure_reasons?: string[]
}

export interface CreateProspectInput {
  first_name: string
  last_name: string
  email: string
  phone_number: string // Backend expects phone_number, not phone
  interested_properties?: string[] // Array of property UUIDs (replaces single property_id)
  /** Assigned property — the one we're actively working on for this prospect.
   *  Defaults from `interested_properties[0]` at create time so the proforma
   *  assembler has a real property block. Distinct from the array because
   *  multiple properties may interest the prospect but only one is the
   *  current focus. */
  property_id?: string
  desired_move_date?: string // ISO 8601 date string
  budget_range?: BudgetRange
  source?:
    | 'website'
    | 'agent'
    | 'referral'
    | 'walk_in'
    | 'social_media'
    | 'advertisement'
    | 'unknown'
  source_details?: Record<string, unknown>
  referrer_id?: string // UUID of referring prospect/user
  notes?: string
  tags?: string[]
}

export interface ProspectListResponse {
  success: boolean
  message: string
  data: {
    prospects: Prospect[]
    total: number
    page: number
    page_size: number
  }
}

class ProspectApiService {
  private client: AxiosInstance

  constructor() {
    this.client = apiClient
  }

  /**
   * Get all prospects with optional filters
   */
  async getProspects(filters?: {
    status?: string
    page?: number
    page_size?: number
    search?: string
  }): Promise<ProspectListResponse> {
    try {
      const response = await this.client.get<unknown>('/rental/prospects', {
        params: filters,
      })

      const responseData = response.data as Record<string, unknown>

      if (responseData.data && typeof responseData.data === 'object') {
        const nestedData = responseData.data as ProspectListResponse['data']
        return {
          success: true,
          message: 'Prospects retrieved successfully',
          data: nestedData,
        }
      }

      // Fallback format
      const prospects = (
        Array.isArray(responseData.prospects) ? responseData.prospects : []
      ) as Prospect[]
      return {
        success: true,
        message: 'Prospects retrieved successfully',
        data: {
          prospects,
          total: (responseData.total as number) || 0,
          page: (responseData.page as number) || 1,
          page_size: (responseData.page_size as number) || 10,
        },
      }
    } catch (error: unknown) {
      console.error('Failed to fetch prospects:', error)
      const err = error as {
        response?: { status?: number; data?: { message?: string } }
        message?: string
      }
      throw new Error(err.response?.data?.message || err.message || 'Failed to fetch prospects')
    }
  }

  /**
   * Get a single prospect by ID
   */
  async getProspectById(id: string): Promise<Prospect> {
    try {
      const response = await this.client.get<ApiResponse<{ prospect: Prospect } | Prospect>>(
        `/rental/prospects/${id}`,
      )
      // Handle nested response structure: { data: { prospect: {...} } }
      const responseData = response.data.data as { prospect?: Prospect } & Prospect
      let prospect: Prospect
      if (responseData?.prospect) {
        prospect = responseData.prospect
      } else {
        // Fallback: assume it's already the prospect object
        prospect = (responseData as Prospect) || response.data
      }

      // If property_id is missing but interested_properties has items, use the first one
      if (
        !prospect.property_id &&
        prospect.interested_properties &&
        prospect.interested_properties.length > 0
      ) {
        prospect.property_id = prospect.interested_properties[0]
      }

      return prospect
    } catch (error: unknown) {
      console.error('Failed to fetch prospect:', error instanceof Error ? error.message : error)
      throw error
    }
  }

  /**
   * Create a new prospect
   */
  async createProspect(data: CreateProspectInput): Promise<Prospect> {
    try {
      // Build payload - convert property_id to interested_properties if needed
      const payload: Record<string, unknown> = {
        email: data.email,
        first_name: data.first_name,
        last_name: data.last_name,
        phone_number: data.phone_number,
      }

      // Handle interested_properties (array) - prefer array over single property_id
      if (data.interested_properties && data.interested_properties.length > 0) {
        payload.interested_properties = data.interested_properties
        // Backend stores `interested_properties` and `property_id` as separate
        // fields. The proforma assembler at `approved` reads `property_id`, so
        // without this the proforma's property block comes back empty
        // (matches issue #512). Default the assigned property to the first
        // interested one — same pattern the PoC uses on its create form.
        if (!payload.property_id) {
          payload.property_id = data.interested_properties[0]
        }
      }

      // Add optional fields
      if (data.desired_move_date) {
        payload.desired_move_date = data.desired_move_date
      }
      if (data.budget_range) {
        payload.budget_range = data.budget_range
      }
      if (data.source) {
        payload.source = data.source
      }
      if (data.source_details) {
        payload.source_details = data.source_details
      }
      if (data.referrer_id) {
        payload.referrer_id = data.referrer_id
      }
      if (data.notes) {
        payload.notes = data.notes
      }
      if (data.tags && data.tags.length > 0) {
        payload.tags = data.tags
      }

      const response = await this.client.post<ApiResponse<Prospect>>('/rental/prospects', payload)
      const prospect = response.data.data || response.data

      eventBus.emit('prospect:created', { prospectId: prospect.id, prospect })
      eventBus.emit('data:refresh:prospects', {})

      toast.success(
        {
          key: 'toasts.prospect.created',
          fallback: 'Prospect created successfully',
        },
        { timeout: 4000 },
      )

      return prospect
    } catch (error: unknown) {
      console.error('Failed to create prospect:', error instanceof Error ? error.message : error)
      const err = error as {
        response?: { status?: number; data?: { message?: string; details?: string } }
      }
      const status = err?.response?.status
      const backendMsg = err?.response?.data?.message || err?.response?.data?.details || ''
      const isEmailConflict =
        status === 409 && /email/i.test(backendMsg) && /(use|exist|taken|duplicate)/i.test(backendMsg)
      const isPhoneConflict =
        status === 409 && /phone/i.test(backendMsg) && /(use|exist|taken|duplicate)/i.test(backendMsg)

      if (isEmailConflict) {
        toast.error(
          { key: 'toasts.prospect.emailInUse', fallback: 'A prospect with this email already exists.' },
          { timeout: 6000 },
        )
      } else if (isPhoneConflict) {
        toast.error(
          { key: 'toasts.prospect.phoneInUse', fallback: 'A prospect with this phone number already exists.' },
          { timeout: 6000 },
        )
      } else if (status === 409 && backendMsg) {
        toast.error(backendMsg, { timeout: 6000 })
      } else {
        toast.error(
          { key: 'toasts.prospect.createFailed', fallback: 'Failed to create prospect' },
          { timeout: 5000 },
        )
      }
      throw error
    }
  }

  /**
   * Update a prospect
   */
  async updateProspect(
    id: string,
    data: Partial<CreateProspectInput & { interested_properties?: string[] }>,
  ): Promise<Prospect> {
    try {
      const response = await this.client.put<ApiResponse<{ prospect: Prospect } | Prospect>>(
        `/rental/prospects/${id}`,
        data,
      )

      // Handle nested response structure: { data: { prospect: {...} } }
      const responseData = response.data.data as { prospect?: Prospect } & Prospect
      let prospect: Prospect
      if (responseData?.prospect) {
        prospect = responseData.prospect
      } else {
        prospect = (responseData as Prospect) || response.data
      }

      // If property_id is missing but interested_properties has items, use the first one
      if (
        !prospect.property_id &&
        prospect.interested_properties &&
        prospect.interested_properties.length > 0
      ) {
        prospect.property_id = prospect.interested_properties[0]
      }

      eventBus.emit('prospect:updated', { prospectId: id, prospect })
      eventBus.emit('data:refresh:prospects', {})

      toast.success(
        {
          key: 'toasts.prospect.updated',
          fallback: 'Prospect updated successfully',
        },
        { timeout: 4000 },
      )

      return prospect
    } catch (error: unknown) {
      console.error('Failed to update prospect:', error instanceof Error ? error.message : error)
      toast.error(
        {
          key: 'toasts.prospect.updateFailed',
          fallback: 'Failed to update prospect',
        },
        { timeout: 5000 },
      )
      throw error
    }
  }

  /**
   * Delete a prospect (soft delete).
   * Backend: DELETE /rental/prospects/:id
   * Cannot delete if status is renter or in_vetting.
   */
  async deleteProspect(id: string): Promise<void> {
    try {
      await this.client.delete(`/rental/prospects/${id}`)
      eventBus.emit('prospect:deleted', { prospectId: id })
      eventBus.emit('data:refresh:prospects', {})
      toast.success(
        {
          key: 'toasts.prospect.deleted',
          fallback: 'Prospect deleted successfully',
        },
        { timeout: 4000 },
      )
    } catch (error: unknown) {
      console.error('Failed to delete prospect:', error instanceof Error ? error.message : error)
      const err = error as {
        response?: { status?: number; data?: { message?: string } }
        message?: string
      }
      const message =
        err.response?.data?.message ||
        err.message ||
        (err.response?.status === 409
          ? 'Cannot delete prospect (e.g. already converted to renter or in vetting)'
          : 'Failed to delete prospect')
      toast.error(
        {
          key: 'toasts.prospect.deleteFailed',
          fallback: message,
        },
        { timeout: 6000 },
      )
      throw error
    }
  }

  /**
   * Submit application (prospect → application_submitted / in_vetting)
   * Backend: POST /rental/prospects/:id/submit-application
   */
  async submitApplication(id: string): Promise<Prospect> {
    return this.submitApplicationWithPayload(id, {
      personal_info: {} as SubmitApplicationPayload['personal_info'],
      employment_info: {} as SubmitApplicationPayload['employment_info'],
      references: [],
      documents: [],
      consent_credit_check: false,
    })
  }

  /**
   * Submit application with full payload (personal, employment, references, documents)
   */
  async submitApplicationWithPayload(
    id: string,
    payload: SubmitApplicationPayload,
  ): Promise<Prospect> {
    try {
      const response = await this.client.post<ApiResponse<{ prospect: Prospect } | Prospect>>(
        `/rental/prospects/${id}/submit-application`,
        payload,
      )
      const data = response.data.data as { prospect?: Prospect } | Prospect
      const prospect =
        data && typeof data === 'object' && 'prospect' in data
          ? (data as { prospect: Prospect }).prospect
          : (data as Prospect)

      eventBus.emit('prospect:application_submitted', { prospectId: id, prospect })
      eventBus.emit('data:refresh:prospects', {})

      toast.success(
        {
          key: 'toasts.prospect.applicationSubmitted',
          fallback: 'Application submitted successfully',
        },
        { timeout: 4000 },
      )

      return prospect
    } catch (error: unknown) {
      console.error('Failed to submit application:', error instanceof Error ? error.message : error)
      throw error
    }
  }

  /**
   * Get vetting workflow status for a prospect
   */
  async getVettingStatus(prospectId: string): Promise<VettingStatusResponse> {
    const response = await this.client.get<ApiResponse<VettingStatusResponse>>(
      `/rental/prospects/${prospectId}/vetting-status`,
    )
    const data = response.data.data
    if (!data) {
      throw new Error('No vetting status in response')
    }
    return data
  }

  /**
   * Convert an approvable-stage prospect into a renter. Atomic on the backend:
   * creates the RenterProfile from the prospect, links it to the draft lease
   * (if one exists), transitions the prospect status to `renter`, and
   * publishes a `RenterActivatedEvent`.
   *
   * Backend: POST /api/v1/rental/prospects/:id/convert-to-renter
   * Service guard accepts these statuses:
   *   approved, lease_created, payment_received, pre_delivery, delivering,
   *   keys_handed_over (see prospect_service.go `convertibleStatuses`).
   */
  async convertToRenter(
    prospectId: string,
    data: { property_id: string; move_in_date: string; lease_id?: string; notes?: string },
  ): Promise<Prospect> {
    const response = await this.client.post<ApiResponse<{ prospect: Prospect } | Prospect>>(
      `/rental/prospects/${prospectId}/convert-to-renter`,
      data,
    )
    const resData = response.data.data as { prospect?: Prospect } | Prospect
    const prospect =
      resData && typeof resData === 'object' && 'prospect' in resData
        ? (resData as { prospect: Prospect }).prospect
        : (resData as Prospect)

    eventBus.emit('prospect:converted', { prospectId, prospect })
    eventBus.emit('data:refresh:prospects', {})

    toast.success(
      { key: 'toasts.prospect.convertedToRenter', fallback: 'Prospect converted to renter' },
      { timeout: 4000 },
    )

    return prospect
  }

  /**
   * Get the workflow transitions currently available for a prospect. Backend
   * is config-driven (per-tenant overrides honored) — the same source of
   * truth as the maagi-ui PoC. Returned `transitions` is a flat list of
   * action strings such as `record_payment`, `advance_to_pre_delivery`,
   * `convert_to_renter`, etc.
   *
   * Backend: GET /api/v1/rental/prospects/:id/transitions
   */
  async getAvailableTransitions(
    id: string,
  ): Promise<{ current_status: string; workflow_type: string; transitions: string[] }> {
    const response = await this.client.get<
      ApiResponse<{ current_status: string; workflow_type: string; transitions: string[] }>
    >(`/rental/prospects/${id}/transitions`)
    return response.data.data
  }

  /**
   * Start the vetting workflow for an applicant (PoC parity).
   * Transitions the prospect from `applicant` → `in_vetting` and creates a
   * vetting_workflow record. When `auto_approve: true`, backend will
   * auto-transition to `approved` if every configured check passes.
   *
   * Backend: POST /api/v1/rental/prospects/:id/start-vetting
   */
  async startVetting(
    id: string,
    data?: { workflow_type?: 'standard' | 'expedited'; auto_approve?: boolean },
  ): Promise<Prospect> {
    const response = await this.client.post<ApiResponse<{ prospect: Prospect } | Prospect>>(
      `/rental/prospects/${id}/start-vetting`,
      data ?? {},
    )
    const resData = response.data.data as { prospect?: Prospect } | Prospect
    const prospect =
      resData && typeof resData === 'object' && 'prospect' in resData
        ? (resData as { prospect: Prospect }).prospect
        : (resData as Prospect)
    eventBus.emit('prospect:vetting_started', { prospectId: id })
    eventBus.emit('data:refresh:prospects', {})
    return prospect
  }

  /**
   * Perform a workflow-driven status transition on a prospect. Used for
   * post-approval stages (record_payment, advance_to_pre_delivery, etc.)
   * that don't have dedicated endpoints.
   *
   * Backend: POST /api/v1/rental/prospects/:id/transition
   */
  async transitionProspect(
    id: string,
    data: { action: string; reason?: string },
  ): Promise<Prospect> {
    const response = await this.client.post<ApiResponse<Prospect>>(
      `/rental/prospects/${id}/transition`,
      data,
    )
    return response.data.data || response.data
  }

  /**
   * Approve prospect (applicant → approved)
   */
  async approveProspect(
    id: string,
    data: { reason?: string; auto_convert?: boolean } = {},
  ): Promise<Prospect> {
    try {
      // Backend requires a JSON body, so always send at least an empty object
      // Even if all fields are optional, the body must be present
      const requestBody = data || {}

      if (import.meta.env.DEV) {
      }

      const response = await this.client.post<ApiResponse<Prospect>>(
        `/rental/prospects/${id}/approve`,
        requestBody,
      )
      const prospect = response.data.data || response.data

      eventBus.emit('prospect:approved', { prospectId: id })
      eventBus.emit('data:refresh:prospects', {})

      toast.success(
        {
          key: 'toasts.prospect.approved',
          fallback: 'Prospect approved successfully',
        },
        { timeout: 4000 },
      )

      return prospect
    } catch (error: unknown) {
      console.error('Failed to approve prospect:', error instanceof Error ? error.message : error)
      throw error
    }
  }

  /**
   * Reject prospect
   */
  async rejectProspect(id: string, reason?: string): Promise<Prospect> {
    try {
      const response = await this.client.post<ApiResponse<Prospect>>(
        `/rental/prospects/${id}/reject`,
        { reason },
      )
      const prospect = response.data.data || response.data

      eventBus.emit('prospect:rejected', { prospectId: id })
      eventBus.emit('data:refresh:prospects', {})

      return prospect
    } catch (error: unknown) {
      console.error('Failed to reject prospect:', error instanceof Error ? error.message : error)
      throw error
    }
  }

  /**
   * Bulk import prospects from CSV
   */
  async bulkImportProspects(file: File): Promise<{
    job_id: string
    status: string
    message: string
  }> {
    try {
      const formData = new FormData()
      formData.append('file', file)
      formData.append('job_type', 'prospects') // Use job_type with plural form (prospects, owners, properties)

      const response = await this.client.post<
        ApiResponse<{
          id: string
          job_type: string
          status: string
          file_name: string
          total_records: number
          processed_count: number
          success_count: number
          error_count: number
        }>
      >('/imports/jobs', formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      })

      const jobData = response.data.data || response.data

      toast.success(
        {
          key: 'toasts.prospect.importStarted',
          fallback: 'Prospect import started successfully',
        },
        { timeout: 4000 },
      )

      // Return job_id for compatibility with existing code
      return {
        job_id: jobData.id || (jobData as any).job_id,
        status: jobData.status || 'pending',
        message: 'Import job created successfully',
      }
    } catch (error: unknown) {
      console.error(
        'Failed to bulk import prospects:',
        error instanceof Error ? error.message : error,
      )
      toast.error(
        {
          key: 'toasts.prospect.importFailed',
          fallback: 'Failed to start prospect import',
        },
        { timeout: 5000 },
      )
      throw error
    }
  }

  /**
   * Get import job status
   */
  async getImportJobStatus(jobId: string): Promise<{
    id: string
    status: string
    progress: number
    total_rows: number
    processed_rows: number
    successful_rows: number
    failed_rows: number
  }> {
    try {
      const response = await this.client.get<
        ApiResponse<{
          id: string
          status: string
          progress: number
          total_rows: number
          processed_rows: number
          successful_rows: number
          failed_rows: number
        }>
      >(`/imports/jobs/${jobId}`)
      return response.data.data || response.data
    } catch (error: unknown) {
      console.error(
        'Failed to get import job status:',
        error instanceof Error ? error.message : error,
      )
      throw error
    }
  }

  /**
   * Capture visit result (interested/not interested)
   */
  async captureVisitResult(
    prospectId: string,
    visitId: string,
    data: {
      interested: boolean
      interest_level?: string
      reasons?: string
      comments?: string
    },
  ): Promise<void> {
    try {
      // TODO: Replace with actual API endpoint when backend is ready
      // await this.client.post(`/rental/prospects/${prospectId}/visits/${visitId}/result`, data)

      // Mock for now

      // If not interested, we might want to close the prospect or update status
      if (!data.interested && data.reasons) {
        // Could trigger prospect closure workflow here
      }
    } catch (error: any) {
      console.error('Failed to capture visit result:', error)
      throw new Error(
        error?.response?.data?.message || error?.message || 'Failed to capture visit result',
      )
    }
  }

  /**
   * Get visit history for a prospect
   */
  async getVisitHistory(prospectId: string): Promise<
    Array<{
      id: string
      property_id: string
      property_name?: string
      scheduled_at: string
      completed_at?: string
      status: 'scheduled' | 'completed' | 'cancelled' | 'no_show'
      interest_level?: string
      interested?: boolean
      reasons?: string
      notes?: string
    }>
  > {
    try {
      // TODO: Replace with actual API endpoint when backend is ready
      // const response = await this.client.get(`/rental/prospects/${prospectId}/visits`)
      // return response.data.data || response.data.visits || []

      // Mock response for now
      return []
    } catch (error: any) {
      console.error('Failed to get visit history:', error)
      return []
    }
  }
}

export const prospectApi = new ProspectApiService()
