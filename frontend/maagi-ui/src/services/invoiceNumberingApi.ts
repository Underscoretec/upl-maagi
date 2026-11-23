import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

export interface InvoiceNumberingScheme {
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

export interface UpdateInvoiceNumberingSchemeRequest {
  template: string
  prefix: string
  seq_reset_mode: 'yearly' | 'monthly' | 'never'
  seq_padding: number
  starting_number?: number
}

export interface PreviewInvoiceNumberingRequest {
  template: string
  prefix: string
  seq_reset_mode: 'yearly' | 'monthly' | 'never'
  seq_padding: number
}

export interface PreviewInvoiceNumberingResponse {
  samples: string[]
}

// Generic, document-type-keyed numbering endpoint. This service is the invoice
// binding (document_type = invoice); the same backend serves lease/receipt/…
const BASE_PATH = '/numbering/invoice'

class InvoiceNumberingApiService {
  async getActiveScheme(): Promise<InvoiceNumberingScheme> {
    const response = await apiClient.get<ApiResponse<InvoiceNumberingScheme>>(BASE_PATH)
    return handleApiResponse(response)
  }

  async updateScheme(req: UpdateInvoiceNumberingSchemeRequest): Promise<InvoiceNumberingScheme> {
    const response = await apiClient.put<ApiResponse<InvoiceNumberingScheme>>(BASE_PATH, req)
    return handleApiResponse(response)
  }

  async getSchemeHistory(): Promise<InvoiceNumberingScheme[]> {
    const response = await apiClient.get<ApiResponse<InvoiceNumberingScheme[]>>(`${BASE_PATH}/history`)
    return handleApiResponse(response)
  }

  async previewScheme(req: PreviewInvoiceNumberingRequest): Promise<PreviewInvoiceNumberingResponse> {
    const response = await apiClient.post<ApiResponse<PreviewInvoiceNumberingResponse>>(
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

export const invoiceNumberingApi = new InvoiceNumberingApiService()
