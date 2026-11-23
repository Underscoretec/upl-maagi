import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

export interface RenterStatementNumberingScheme {
  id: string
  document_type: string
  template: string
  prefix: string
  seq_reset_mode: 'yearly' | 'monthly' | 'never'
  seq_padding: number
  effective_from: string
  replaced_at?: string
  confirmed: boolean
  samples?: string[]
}

export interface UpdateRenterStatementNumberingSchemeRequest {
  template: string
  prefix: string
  seq_reset_mode: 'yearly' | 'monthly' | 'never'
  seq_padding: number
  starting_number?: number
}

export interface PreviewRenterStatementNumberingRequest {
  template: string
  prefix: string
  seq_reset_mode: 'yearly' | 'monthly' | 'never'
  seq_padding: number
}

export interface PreviewRenterStatementNumberingResponse {
  samples: string[]
}

// Generic, document-type-keyed numbering endpoint. This service is the renter
// statement binding (document_type = renter_statement); the same backend serves
// invoice/lease/receipt/…
const BASE_PATH = '/numbering/renter_statement'

class RenterStatementNumberingApiService {
  async getActiveScheme(): Promise<RenterStatementNumberingScheme> {
    const response = await apiClient.get<ApiResponse<RenterStatementNumberingScheme>>(BASE_PATH)
    return handleApiResponse(response)
  }

  async updateScheme(req: UpdateRenterStatementNumberingSchemeRequest): Promise<RenterStatementNumberingScheme> {
    const response = await apiClient.put<ApiResponse<RenterStatementNumberingScheme>>(BASE_PATH, req)
    return handleApiResponse(response)
  }

  async getSchemeHistory(): Promise<RenterStatementNumberingScheme[]> {
    const response = await apiClient.get<ApiResponse<RenterStatementNumberingScheme[]>>(`${BASE_PATH}/history`)
    return handleApiResponse(response)
  }

  async previewScheme(req: PreviewRenterStatementNumberingRequest): Promise<PreviewRenterStatementNumberingResponse> {
    const response = await apiClient.post<ApiResponse<PreviewRenterStatementNumberingResponse>>(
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

export const renterStatementNumberingApi = new RenterStatementNumberingApiService()
