import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

/**
 * Client for the generic, document-type-keyed numbering endpoints
 * (/numbering/{document_type}). The lease, invoice and rent-notice series keep
 * their own clients; newer series (e.g. engagement) use this one.
 */
export interface NumberingToken {
  token: string
  context: boolean
  applies_to: string[]
}

export interface NumberingScheme {
  document_type: string
  template: string
  prefix: string
  seq_reset_mode: 'yearly' | 'monthly' | 'never'
  seq_padding: number
  confirmed: boolean
  samples?: string[]
  /** Tokens usable in a template of this document type. */
  available_tokens?: NumberingToken[]
  /** The agency's effective code, the value of {TENANT_CODE}. */
  agency_code?: string
}

export interface NumberingSchemeInput {
  template: string
  prefix: string
  seq_reset_mode: NumberingScheme['seq_reset_mode']
  seq_padding: number
}

export function numberingApiFor(documentType: string) {
  const base = `/numbering/${documentType}`
  return {
    async getActiveScheme(): Promise<NumberingScheme> {
      return handleApiResponse(await apiClient.get<ApiResponse<NumberingScheme>>(base))
    },
    async updateScheme(req: NumberingSchemeInput): Promise<NumberingScheme> {
      return handleApiResponse(await apiClient.put<ApiResponse<NumberingScheme>>(base, req))
    },
    async previewScheme(req: NumberingSchemeInput): Promise<{ samples: string[] }> {
      return handleApiResponse(await apiClient.post<ApiResponse<{ samples: string[] }>>(`${base}/preview`, req))
    },
    async confirmScheme(): Promise<void> {
      handleApiResponse(await apiClient.post<ApiResponse<void>>(`${base}/confirm`, {}))
    },
  }
}

export const engagementNumberingApi = numberingApiFor('engagement')
export const receiptNumberingApi = numberingApiFor('receipt')
export const ownerStatementNumberingApi = numberingApiFor('owner_statement')

/** Sets (or clears, with an empty string) the agency code used by {TENANT_CODE}. */
export async function setAgencyCode(shortCode: string): Promise<void> {
  handleApiResponse(await apiClient.put<ApiResponse<unknown>>('/tenants/current/agency-code', { short_code: shortCode }))
}
