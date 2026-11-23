import { apiClient } from './apiClient'
import type { AxiosResponse } from 'axios'

/**
 * Lease numbering scheme — tenant-configurable template that controls how
 * lease numbers are generated. Ported from the maagi-ui PoC (`leaseNumberingApi.ts`).
 *
 * Backend: GET/PUT /api/v1/tenants/current/lease-numbering
 *          GET     /api/v1/tenants/current/lease-numbering/history
 *          POST    /api/v1/tenants/current/lease-numbering/preview
 *          POST    /api/v1/tenants/current/lease-numbering/confirm
 *
 * Snake_case keys match the backend JSON shape verbatim.
 */
export type SeqResetMode = 'yearly' | 'monthly' | 'never'

export interface LeaseNumberingScheme {
  id: string
  template: string
  prefix: string
  seq_reset_mode: SeqResetMode
  seq_padding: number
  effective_from: string
  replaced_at?: string
  confirmed: boolean
  samples?: string[]
}

export interface UpdateLeaseNumberingSchemeRequest {
  template: string
  prefix: string
  seq_reset_mode: SeqResetMode
  seq_padding: number
  starting_number?: number
}

export interface PreviewLeaseNumberingRequest {
  template: string
  prefix: string
  seq_reset_mode: SeqResetMode
  seq_padding: number
  starting_number?: number
}

export interface PreviewLeaseNumberingResponse {
  samples: string[]
  conflicts: string[]
}

interface ApiEnvelope<T> {
  success?: boolean
  data?: T
}

function unwrap<T>(response: AxiosResponse<ApiEnvelope<T> | T>): T {
  const body = response.data as ApiEnvelope<T> & T
  if (body && typeof body === 'object' && 'data' in body && body.data !== undefined) {
    return body.data as T
  }
  return body as T
}

const BASE_PATH = '/tenants/current/lease-numbering'

export const leaseNumberingApi = {
  async getActiveScheme(): Promise<LeaseNumberingScheme> {
    const response = await apiClient.get(BASE_PATH)
    return unwrap<LeaseNumberingScheme>(response)
  },

  async updateScheme(req: UpdateLeaseNumberingSchemeRequest): Promise<LeaseNumberingScheme> {
    const response = await apiClient.put(BASE_PATH, req)
    return unwrap<LeaseNumberingScheme>(response)
  },

  async getSchemeHistory(): Promise<LeaseNumberingScheme[]> {
    const response = await apiClient.get(`${BASE_PATH}/history`)
    return unwrap<LeaseNumberingScheme[]>(response) ?? []
  },

  async previewScheme(req: PreviewLeaseNumberingRequest): Promise<PreviewLeaseNumberingResponse> {
    const response = await apiClient.post(`${BASE_PATH}/preview`, req)
    return unwrap<PreviewLeaseNumberingResponse>(response)
  },

  async confirmScheme(): Promise<void> {
    await apiClient.post(`${BASE_PATH}/confirm`, {})
  },
}
