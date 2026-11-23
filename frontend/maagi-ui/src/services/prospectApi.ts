import { apiClient } from './apiClient'
import { buildCreateLeasePayload } from './leaseApi'
import type { CreateLeaseRequest } from '@/types/lease'
import type {
  Prospect,
  ProspectListResponse,
  ProspectResponse,
  VettingStatusResponse,
  CreateProspectRequest,
  UpdateProspectRequest,
  SubmitApplicationRequest,
  ApproveProspectRequest,
  RejectProspectRequest,
} from '@/types/prospect'

const BASE_PATH = '/prospects'

export const prospectApi = {
  /**
   * List prospects with optional filtering
   */
  async listProspects(params?: {
    status?: string
    source?: string
    page?: number
    limit?: number
  }): Promise<ProspectListResponse> {
    const response = await apiClient.get<ProspectListResponse>(BASE_PATH, {
      params,
    })
    return response.data
  },

  /**
   * Get single prospect by ID
   */
  async getProspect(id: string): Promise<Prospect> {
    const response = await apiClient.get<ProspectResponse>(`${BASE_PATH}/${id}`)
    return response.data.data.prospect
  },

  /**
   * Create new prospect
   */
  async createProspect(data: CreateProspectRequest): Promise<Prospect> {
    const response = await apiClient.post<ProspectResponse>(BASE_PATH, data)
    return response.data.data.prospect
  },

  /**
   * Update prospect information
   */
  async updateProspect(id: string, data: UpdateProspectRequest): Promise<Prospect> {
    const response = await apiClient.put<ProspectResponse>(`${BASE_PATH}/${id}`, data)
    return response.data.data.prospect
  },

  /**
   * Delete prospect
   */
  async deleteProspect(id: string): Promise<void> {
    await apiClient.delete(`${BASE_PATH}/${id}`)
  },

  /**
   * Bulk import prospects from CSV file
   * Updated to use new NATS-based import system (2025-11-02)
   */
  async bulkImport(file: File): Promise<{ job_id: string; message: string }> {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('entity_type', 'prospects') // Changed from job_type to entity_type
    formData.append('skip_duplicates', 'true')
    formData.append('continue_on_error', 'true')

    const response = await apiClient.post<{
      success: boolean
      message: string
      data: {
        job: {
          id: string
          entity_type: string
          status: string
          total_rows: number
        }
        polling_url: string
      }
    }>(
      '/imports/jobs', // HTTP 202 Accepted - async processing
      formData,
      {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      },
    )
    return {
      job_id: response.data.data.job.id,
      message: response.data.message,
    }
  },

  /**
   * Get CSV template for prospect import
   */
  async getImportTemplate(): Promise<Blob> {
    const response = await apiClient.get('/imports/templates/prospects', {
      responseType: 'blob',
    })
    return response.data
  },

  /**
   * Submit application for prospect
   */
  async submitApplication(id: string, data: SubmitApplicationRequest): Promise<Prospect> {
    const response = await apiClient.patch<ProspectResponse>(`${BASE_PATH}/${id}`, {
      action: 'submit_application',
      ...data,
    })
    return response.data.data.prospect
  },

  /**
   * Get vetting status for prospect
   */
  async getVettingStatus(id: string): Promise<VettingStatusResponse> {
    const response = await apiClient.get<VettingStatusResponse>(`${BASE_PATH}/${id}/vetting-status`)
    return response.data
  },

  /**
   * Approve prospect
   */
  async approveProspect(id: string, data?: ApproveProspectRequest): Promise<Prospect> {
    const response = await apiClient.patch<ProspectResponse>(`${BASE_PATH}/${id}`, {
      action: 'approve',
      ...(data || {}),
    })
    return response.data.data.prospect
  },

  /**
   * Reject prospect
   */
  async rejectProspect(id: string, data: RejectProspectRequest): Promise<Prospect> {
    const response = await apiClient.patch<ProspectResponse>(`${BASE_PATH}/${id}`, {
      action: 'reject',
      ...data,
    })
    return response.data.data.prospect
  },

  /**
   * Start vetting process for an applicant prospect
   */
  async startVetting(
    id: string,
    data?: { workflow_type?: string; auto_approve?: boolean },
  ): Promise<Prospect> {
    const response = await apiClient.patch<ProspectResponse>(`${BASE_PATH}/${id}`, {
      action: 'start_vetting',
      ...(data || {}),
    })
    return response.data.data.prospect
  },

  /**
   * Convert an approved prospect to a renter
   */
  async convertToRenter(
    id: string,
    data: {
      property_id: string
      move_in_date: string
      lease_id?: string
      notes?: string
    },
  ): Promise<Prospect> {
    const response = await apiClient.patch<ProspectResponse>(`${BASE_PATH}/${id}`, {
      action: 'convert_to_renter',
      ...data,
    })
    return response.data.data.prospect
  },

  /**
   * Get available transitions for a prospect (config-driven, tenant-aware)
   */
  async getAvailableTransitions(
    id: string,
  ): Promise<{ current_status: string; workflow_type: string; transitions: string[] }> {
    const response = await apiClient.get(`${BASE_PATH}/${id}/transitions`)
    return response.data.data
  },

  /**
   * Transition prospect to next state via unified endpoint
   */
  async transitionProspect(
    id: string,
    data: { action: string; reason?: string; lease?: CreateLeaseRequest },
  ): Promise<Prospect> {
    // On a create_lease transition the operator's wizard inputs ride along as
    // `lease`, mapped to the backend snake_case shape shared with POST /leases.
    // The backend forces the unit (from the prospect), the renter (linked later
    // at conversion) and draft status; everything else is honoured.
    const body: Record<string, unknown> = { action: data.action, reason: data.reason }
    if (data.lease) {
      body.lease = buildCreateLeasePayload(data.lease)
    }
    const response = await apiClient.post<ProspectResponse>(`${BASE_PATH}/${id}/transition`, body)
    return response.data.data.prospect
  },
}
