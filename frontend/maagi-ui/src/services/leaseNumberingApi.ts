import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

export interface LeaseNumberingScheme {
  id: string
  template: string
  prefix: string
  seq_reset_mode: 'yearly' | 'monthly' | 'never'
  seq_padding: number
  effective_from: string
  replaced_at?: string
  confirmed: boolean
  samples?: string[]
  available_tokens?: { token: string; context: boolean; applies_to: string[] }[]
}

export interface UpdateLeaseNumberingSchemeRequest {
  template: string
  prefix: string
  seq_reset_mode: 'yearly' | 'monthly' | 'never'
  seq_padding: number
  starting_number?: number
}

export interface PreviewLeaseNumberingRequest {
  template: string
  prefix: string
  seq_reset_mode: 'yearly' | 'monthly' | 'never'
  seq_padding: number
  starting_number?: number
}

export interface PreviewLeaseNumberingResponse {
  samples: string[]
  conflicts: string[]
}

const BASE_PATH = '/tenants/current/lease-numbering'

class LeaseNumberingApiService {
  async getActiveScheme(): Promise<LeaseNumberingScheme> {
    const response = await apiClient.get<ApiResponse<LeaseNumberingScheme>>(BASE_PATH)
    return handleApiResponse(response)
  }

  async updateScheme(req: UpdateLeaseNumberingSchemeRequest): Promise<LeaseNumberingScheme> {
    const response = await apiClient.put<ApiResponse<LeaseNumberingScheme>>(BASE_PATH, req)
    return handleApiResponse(response)
  }

  async getSchemeHistory(): Promise<LeaseNumberingScheme[]> {
    const response = await apiClient.get<ApiResponse<LeaseNumberingScheme[]>>(`${BASE_PATH}/history`)
    return handleApiResponse(response)
  }

  async previewScheme(req: PreviewLeaseNumberingRequest): Promise<PreviewLeaseNumberingResponse> {
    const response = await apiClient.post<ApiResponse<PreviewLeaseNumberingResponse>>(
      `${BASE_PATH}/preview`,
      req
    )
    return handleApiResponse(response)
  }

  async confirmScheme(): Promise<void> {
    const response = await apiClient.post<ApiResponse<void>>(`${BASE_PATH}/confirm`, {})
    handleApiResponse(response)
  }
}

export const leaseNumberingApi = new LeaseNumberingApiService()
