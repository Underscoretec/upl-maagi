/**
 * Renter Service
 *
 * API service for managing renters and applicants throughout their lifecycle
 */

import type { Renter, RenterFilters } from '@/types/renter'
import type { ApiResponse } from '@/types/api'
import { apiClient, handleApiResponse } from './apiClient'
import type {
  ListMoveEventsResponse,
  MoveEventDetail,
  MoveInspectionTemplate,
  ConditionReport,
  SaveConditionReportRequest,
  SignConditionReportRequest,
} from '@/types/moveEvent'

// Response types from backend
interface RenterProfileResponse {
  id: string
  user_id: string
  renter_type: string
  legal_form?: string | null
  first_name?: string
  last_name?: string
  company_name?: string
  registration_number?: string
  // Fiscal identifier (format from the country pack); null for a private individual or when unknown.
  tax_number?: string | null
  contact_person_name?: string
  // Title code (mr, mrs, miss, dr, me, pr): the renter's, or the contact person's for a company.
  salutation?: string | null
  email: string
  phone: string
  secondary_phone?: string
  date_of_birth?: string
  id_type?: string
  id_number?: string
  employer_name?: string
  job_title?: string
  monthly_income?: number
  income_currency?: string
  emergency_contact_name?: string
  emergency_contact_phone?: string
  emergency_contact_relationship?: string
  verification_status: string
  status: string
  renter_code?: string
  invitation_status?: string
  has_linked_user?: boolean
  created_at: string
  updated_at: string
  // Enriched by the agency renter-list endpoint (Slice 6 Renters tab).
  active_lease?: RenterActiveLease | null
  outstanding_balance?: MoneyAmount
}

export interface MoneyAmount {
  amount: number
  currency: string
}

export interface RenterActiveLease {
  lease_id: string
  property_name: string
  unit_label: string
  start_date: string
  end_date: string
  monthly_rent: MoneyAmount
  // Cadence-aware "what's due next cycle" (rent can be monthly/quarterly/etc.).
  payment_frequency?: string
  amount_due_next_cycle?: MoneyAmount
}

// Tenant-wide portfolio summary for the Renters tab KPI strip.
export interface RenterListSummary {
  total_renters: number
  active_renters: number
  former_renters: number
  with_outstanding: number
  total_outstanding: MoneyAmount
  total_monthly_rent_active: MoneyAmount
}

interface ListRentersResponse {
  renter_profiles: RenterProfileResponse[]
  total: number
  page: number
  page_size: number
}

export const renterService = {
  /**
   * Get all renters with pagination
   */
  async getRenters(page: number = 1, pageSize: number = 25, filters?: { search?: string, status?: string, type?: string }): Promise<{ renters: RenterProfileResponse[], total: number, page: number, pageSize: number, summary: RenterListSummary | null }> {
    const params = new URLSearchParams()
    params.set('page', String(page))
    params.set('page_size', String(pageSize))
    if (filters?.search) params.set('search', filters.search)
    if (filters?.status) params.set('status', filters.status)
    if (filters?.type) params.set('type', filters.type)

    const response = await apiClient.get(`/renters?${params.toString()}`)
    // The apiClient returns axios response where:
    // - response.data = { success, message, data } (API wrapper)
    // - response.data.data = { renters, total, page, page_size, summary } (actual payload)
    const wrapper = response.data as any
    const apiData = wrapper.data || wrapper // Handle both wrapped and unwrapped responses
    return {
      renters: apiData.items || apiData.renters || apiData.renter_profiles || [],
      total: apiData.total || 0,
      page: apiData.page || 1,
      pageSize: apiData.page_size || pageSize,
      summary: apiData.summary ?? null
    }
  },

  /**
   * Get renter profile by user ID
   */
  async getRenterByUserId(userId: string): Promise<RenterProfileResponse> {
    const response = await apiClient.get(`/renters/by-user/${userId}`)
    const wrapper = response.data as any
    const apiData = wrapper.data || wrapper
    return apiData.renter || apiData
  },

  /**
   * Get a single renter by ID
   */
  async getRenter(id: string): Promise<RenterProfileResponse> {
    const response = await apiClient.get(`/renters/${id}`)
    const wrapper = response.data as any
    // API returns { data: { renter: {...} } } - extract the renter object
    const apiData = wrapper.data || wrapper
    return apiData.renter || apiData
  },

  /**
   * Create a new renter/applicant
   */
  async createRenter(data: Partial<Renter>): Promise<Renter> {
    const response = await apiClient.post('/renters', data)
    const wrapper = response.data as any
    const apiData = wrapper.data || wrapper
    return apiData.renter || apiData
  },

  /**
   * Update renter information
   */
  async updateRenter(id: string, data: Partial<Renter>): Promise<Renter> {
    const response = await apiClient.put(`/renters/${id}`, data)
    const wrapper = response.data as any
    const apiData = wrapper.data || wrapper
    return apiData.renter || apiData
  },

  /**
   * Set (or, with {}, clear) a renter's postal address; every other field stays as it is.
   */
  async setPostalAddress(id: string, postalAddress: { fields: Record<string, string> } | Record<string, never>): Promise<void> {
    await apiClient.patch(`/renters/${id}`, { postal_address: postalAddress })
  },

  /**
   * Set (or, with "", clear) a renter's tax number; every other field stays as it is.
   */
  async setTaxNumber(id: string, taxNumber: string): Promise<void> {
    await apiClient.patch(`/renters/${id}`, { tax_number: taxNumber })
  },

  /**
   * Delete a renter
   */
  async deleteRenter(id: string): Promise<void> {
    await apiClient.delete(`/renters/${id}`)
  },

  /**
   * Cancel a renter's pending portal invitation
   */
  async cancelInvitation(renterId: string): Promise<void> {
    await apiClient.delete(`/renters/${renterId}/invite`)
  },

  /**
   * Resend a renter's portal invitation
   */
  async resendInvitation(renterId: string): Promise<void> {
    await apiClient.post(`/renters/${renterId}/invite/resend`)
  },

  /**
   * Export renters as CSV
   */
  async exportRenters(): Promise<Blob> {
    const response = await apiClient.get('/renters/export', {
      responseType: 'blob'
    })
    return response.data
  },

  /**
   * Get renters by lifecycle stage
   */
  async getRentersByStage(stage: string, filters?: RenterFilters): Promise<Renter[]> {
    const params = new URLSearchParams({ lifecycle_stage: stage })
    if (filters) {
      Object.entries(filters).forEach(([key, value]) => {
        if (value) params.append(key, value)
      })
    }

    const response = await apiClient.get(`/renters?${params.toString()}`)
    const wrapper = response.data as any
    const apiData = wrapper.data || wrapper
    return apiData.items || apiData.renters || apiData.renter_profiles || []
  },

  /**
   * Update application status
   */
  async updateApplicationStatus(id: string, status: string): Promise<Renter> {
    const response = await apiClient.patch(`/renters/${id}/application`, { status })
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },

  /**
   * Move renter to next lifecycle stage
   */
  async advanceLifecycleStage(id: string): Promise<Renter> {
    const response = await apiClient.post(`/renters/${id}/advance-stage`)
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },

  /**
   * Send portal invitation to renter
   */
  async sendInvitation(id: string): Promise<{ message: string; invitation_sent: boolean }> {
    const response = await apiClient.post(`/renters/${id}/invite`)
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },

  /**
   * Resend portal invitation to renter
   */
  async resendInvitation(id: string): Promise<{ message: string; invitation_sent: boolean }> {
    const response = await apiClient.post(`/renters/${id}/invite/resend`)
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },

  /**
   * Cancel pending portal invitation
   */
  async cancelInvitation(id: string): Promise<{ message: string }> {
    const response = await apiClient.delete(`/renters/${id}/invite`)
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },

  /**
   * Verify a renter's profile
   */
  async verifyRenter(id: string, notes?: string): Promise<RenterProfileResponse> {
    const response = await apiClient.patch(`/renters/${id}`, { action: 'verify', notes: notes || '' })
    const wrapper = response.data as any
    const apiData = wrapper.data || wrapper
    return apiData.renter || apiData
  },

  /**
   * Validate invitation token (public endpoint)
   */
  async validateInvitationToken(token: string): Promise<{
    renter_id?: string
    tenant_id?: string
    email?: string
    full_name?: string
    phone?: string
    renter_type?: string
    expires_at?: string
    is_expired?: boolean
  }> {
    const response = await apiClient.get(`/rental/invitations/${token}/validate`, {
      skipAuth: true,
      skipAuthRedirect: true,
    } as any)
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },

  /**
   * Accept invitation and create renter account (public endpoint)
   */
  async acceptInvitation(token: string, data: {
    password: string
    first_name?: string
    last_name?: string
    preferred_language?: string
  }): Promise<{
    message: string
    user_id: string
    access_token?: string
    refresh_token?: string
  }> {
    const response = await apiClient.post('/rental/invitations/accept', {
      token,
      ...data,
    }, {
      skipAuth: true,
      skipAuthRedirect: true,
    } as any)
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },

  // ========== /me Portal Endpoints ==========

  /**
   * Get the authenticated renter's profile
   */
  async getMyProfile(): Promise<RenterProfileResponse> {
    const response = await apiClient.get('/renters/me')
    const wrapper = response.data as any
    return wrapper.data?.renter || wrapper.data || wrapper
  },

  /**
   * Get aggregated dashboard data for the authenticated renter
   */
  async getMyHome(): Promise<{
    leases: any[]
    next_payment: any | null
    recent_payments: any[]
    active_maintenance_count: number
    unread_message_count: number
    urgency_banner: {
      type: string
      message: string
      amount?: number
      currency?: string
      due_date?: string
      days_left: number
      lease_id?: string
      total_outstanding?: number
      arrears_months?: number
    } | null
    account_summary: import('@/types/payments').AccountSummary | null
  }> {
    const response = await apiClient.get('/renters/me/home')
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },

  /**
   * Get the authenticated renter's leases
   */
  async getMyLeases(params?: { status?: string; page?: number; limit?: number }): Promise<{
    leases: any[]
    pagination: { page: number; limit: number; total: number; total_pages: number; has_next: boolean; has_previous: boolean }
  }> {
    const queryParams = new URLSearchParams()
    if (params?.status) queryParams.set('status', params.status)
    if (params?.page) queryParams.set('page', String(params.page))
    if (params?.limit) queryParams.set('limit', String(params.limit))
    const qs = queryParams.toString()
    const response = await apiClient.get(`/renters/me/leases${qs ? '?' + qs : ''}`)
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },

  /**
   * Get the authenticated renter's payment history
   */
  async getMyPayments(params?: { year?: number; lease_id?: string; status?: string; page?: number; limit?: number }): Promise<{
    payments: import('@/types/payments').RenterPaymentHistoryItem[]
    pagination: any
    summary: any
  }> {
    const queryParams = new URLSearchParams()
    if (params?.year) queryParams.set('year', String(params.year))
    if (params?.lease_id) queryParams.set('lease_id', params.lease_id)
    if (params?.status) queryParams.set('status', params.status)
    if (params?.page) queryParams.set('page', String(params.page))
    if (params?.limit) queryParams.set('limit', String(params.limit))
    const qs = queryParams.toString()
    const response = await apiClient.get(`/renters/me/payments${qs ? '?' + qs : ''}`)
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },

  /**
   * Get maintenance requests for the authenticated renter
   */
  async getMyMaintenance(params?: { property_id?: string; status?: string; page?: number; limit?: number }): Promise<{
    requests: any[]
    pagination: any
  }> {
    const queryParams = new URLSearchParams()
    if (params?.property_id) queryParams.set('property_id', params.property_id)
    if (params?.status) queryParams.set('status', params.status)
    if (params?.page) queryParams.set('page', String(params.page))
    if (params?.limit) queryParams.set('limit', String(params.limit))
    const qs = queryParams.toString()
    const response = await apiClient.get(`/renters/me/maintenance${qs ? '?' + qs : ''}`)
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },

  // ── Move-out exit inspection (renter self-service) ────────────────────────────

  /** The renter's own handovers (defaults to move-outs). */
  async getMyMoveEvents(params?: { direction?: string; status?: string; page?: number; limit?: number }): Promise<ListMoveEventsResponse> {
    const queryParams = new URLSearchParams()
    if (params?.direction) queryParams.set('direction', params.direction)
    if (params?.status) queryParams.set('status', params.status)
    if (params?.page) queryParams.set('page', String(params.page))
    if (params?.limit) queryParams.set('page_size', String(params.limit))
    const qs = queryParams.toString()
    const response = await apiClient.get<ApiResponse<ListMoveEventsResponse>>(`/renters/me/move-events${qs ? '?' + qs : ''}`)
    const d = handleApiResponse(response)
    return { items: d?.items ?? [], total: d?.total ?? 0, page: d?.page ?? 1, page_size: d?.page_size ?? 20 }
  },

  /** One of the renter's own handovers with its artifacts. */
  async getMyMoveEvent(id: string): Promise<MoveEventDetail> {
    const response = await apiClient.get<ApiResponse<MoveEventDetail>>(`/renters/me/move-events/${id}`)
    const d = handleApiResponse(response)
    d.condition_reports = d.condition_reports ?? []
    d.meter_readings = d.meter_readings ?? []
    d.key_custody = d.key_custody ?? []
    d.condition_reports.forEach((r) => { r.items = r.items ?? []; r.signatures = r.signatures ?? [] })
    return d
  },

  /** Resolved inspection template so the renter can render the checklist. */
  async getMyInspectionTemplate(furnished = false): Promise<MoveInspectionTemplate> {
    const response = await apiClient.get<ApiResponse<MoveInspectionTemplate>>(`/renters/me/move-events/inspection-template${furnished ? '?furnished=true' : ''}`)
    const d = handleApiResponse(response)
    return {
      furnished: d?.furnished ?? furnished,
      condition_scale: d?.condition_scale ?? [],
      meters: d?.meters ?? [],
      rooms: (d?.rooms ?? []).map((r) => ({ ...r, items: r.items ?? [] })),
    }
  },

  /** Record the renter's own inspection. */
  async saveMyConditionReport(id: string, req: SaveConditionReportRequest): Promise<ConditionReport> {
    const response = await apiClient.put<ApiResponse<ConditionReport>>(`/renters/me/move-events/${id}/condition-report`, req)
    return handleApiResponse(response)
  },

  /** Sign the renter's own inspection (role forced to renter server-side). */
  async signMyConditionReport(id: string, req: SignConditionReportRequest): Promise<ConditionReport> {
    const response = await apiClient.post<ApiResponse<ConditionReport>>(`/renters/me/move-events/${id}/condition-report/sign`, req)
    return handleApiResponse(response)
  },

  /**
   * Create a maintenance request for the authenticated renter
   */
  async createMyMaintenanceRequest(data: {
    property_id: string
    unit_id?: string
    title: string
    description: string
    category: string
    priority: string
  }): Promise<any> {
    const response = await apiClient.post('/renters/me/maintenance', data)
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },

  async getMyDocuments(params?: {
    lease_id?: string
    type?: string
    page?: number
    limit?: number
  }): Promise<any> {
    const response = await apiClient.get('/renters/me/documents', { params })
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },

  async downloadDocument(documentId: string, documentType: string): Promise<string> {
    const response = await apiClient.get(`/renters/me/documents/${documentId}/download`, {
      params: { type: documentType },
    })
    const wrapper = response.data as any
    const data = wrapper.data || wrapper
    return data.download_url
  },

  /**
   * Get messages between the authenticated renter and the agency
   */
  async getMyMessages(params?: { page?: number; limit?: number; unread?: boolean }): Promise<{
    messages: any[]
    pagination: any
  }> {
    const queryParams = new URLSearchParams()
    if (params?.page) queryParams.set('page', String(params.page))
    if (params?.limit) queryParams.set('limit', String(params.limit))
    if (params?.unread !== undefined) queryParams.set('unread', String(params.unread))
    const qs = queryParams.toString()
    const response = await apiClient.get(`/renters/me/messages${qs ? '?' + qs : ''}`)
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },

  /**
   * Send a message to the agency
   */
  async sendMyMessage(data: {
    topic: string
    message_text: string
    property_id?: string
  }): Promise<any> {
    const response = await apiClient.post('/renters/me/messages', data)
    const wrapper = response.data as any
    return wrapper.data || wrapper
  },
}
