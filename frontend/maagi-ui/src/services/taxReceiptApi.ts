/**
 * DGI receipts (quittances) and the payments they prove (P0.4d). Wire is snake_case, amounts are minor units.
 */
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type { Paged } from '@/features/property-tax/utils/taxFiles'
import { normalizeReceipt, type Receipt, type ReceiptCandidate } from '@/features/property-tax/utils/taxReceipts'

export interface ReceiptFilters {
  accounting_post?: string
  status?: string
  /** true: receipts without their file; false: with it. */
  file_missing?: boolean
  taxpayer_profile_id?: string
  date_from?: string
  date_to?: string
  search?: string
  page?: number
  page_size?: number
}

export interface ReceiptCandidateFilters {
  accounting_post?: string
  from?: string
  to?: string
  dossier_id?: string
}

export interface ReceiptPaymentInput {
  allocation_id?: string
  payment_id?: string
  amount: number
  article_number?: string
}

export interface ReceiptFieldsBody {
  number?: string
  receipt_date?: string
  accounting_post?: string
  amount?: number
  currency?: string
  payment_mode?: string
  payment_reference?: string
  payer_name?: string
  taxpayer_profile_id?: string
  file_id?: string
  notes?: string
  payments?: ReceiptPaymentInput[]
}

export const taxReceiptApi = {
  async list(filters: ReceiptFilters = {}): Promise<Paged<Receipt>> {
    const params: Record<string, string | number | boolean> = {}
    for (const [k, v] of Object.entries(filters)) if (v !== undefined && v !== '') params[k] = v as string | number | boolean
    const response = await apiClient.get<ApiResponse<Paged<Receipt>>>('/tax/receipts', { params })
    const data = handleApiResponse(response)
    return { ...data, items: (data?.items ?? []).map(normalizeReceipt) }
  },

  async get(id: string): Promise<Receipt> {
    const response = await apiClient.get<ApiResponse<Receipt>>(`/tax/receipts/${id}`)
    return normalizeReceipt(handleApiResponse(response))
  },

  async create(body: ReceiptFieldsBody): Promise<Receipt> {
    const response = await apiClient.post<ApiResponse<Receipt>>('/tax/receipts', body)
    return normalizeReceipt(handleApiResponse(response))
  },

  /** Edits a receipt that is not verified: what is given replaces what is stored, payments replace all the lines. */
  async update(id: string, body: ReceiptFieldsBody): Promise<Receipt> {
    const response = await apiClient.patch<ApiResponse<Receipt>>(`/tax/receipts/${id}`, body)
    return normalizeReceipt(handleApiResponse(response))
  },

  async attachFile(id: string, fileId: string): Promise<Receipt> {
    const response = await apiClient.patch<ApiResponse<Receipt>>(`/tax/receipts/${id}`, { action: 'attach_file', file_id: fileId })
    return normalizeReceipt(handleApiResponse(response))
  },

  async verify(id: string): Promise<Receipt> {
    const response = await apiClient.patch<ApiResponse<Receipt>>(`/tax/receipts/${id}`, { action: 'verify' })
    return normalizeReceipt(handleApiResponse(response))
  },

  async unverify(id: string): Promise<Receipt> {
    const response = await apiClient.patch<ApiResponse<Receipt>>(`/tax/receipts/${id}`, { action: 'unverify' })
    return normalizeReceipt(handleApiResponse(response))
  },

  async remove(id: string): Promise<void> {
    const response = await apiClient.delete<ApiResponse<unknown>>(`/tax/receipts/${id}`)
    handleApiResponse(response)
  },

  /** The payments no receipt proves yet. */
  async candidates(filters: ReceiptCandidateFilters = {}): Promise<ReceiptCandidate[]> {
    const params: Record<string, string> = {}
    for (const [k, v] of Object.entries(filters)) if (v) params[k] = v
    const response = await apiClient.get<ApiResponse<ReceiptCandidate[] | null>>('/tax/receipts/candidates', { params })
    return handleApiResponse(response) ?? []
  },

  async fileUrl(fileId: string): Promise<string> {
    const response = await apiClient.get<ApiResponse<{ url?: string } | string>>(`/files/${fileId}/url`)
    const data = handleApiResponse(response)
    return typeof data === 'string' ? data : data?.url || ''
  }
}

export default taxReceiptApi
