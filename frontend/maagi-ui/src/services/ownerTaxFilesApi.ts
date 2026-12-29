/** The owner portal's tax files and the file of a verified receipt (P0.4d). Amounts are minor units of the file's currency. */
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

export type OwnerReceiptStatus = 'missing' | 'received' | 'verified' | 'statement'

export interface OwnerTaxPayment {
  id: string
  date: string
  amount: number
  source: string
  instalment_number?: number
  receipt_status: OwnerReceiptStatus
  /** Present only when the receipt is verified. */
  receipt_id?: string
}

export interface OwnerTaxFile {
  id: string
  fiscal_year: number
  asset_label: string
  property_label: string
  currency: string
  assessed: number
  paid: { from_reserve: number; by_owner: number; renter_withholding: number; statement: number; total: number }
  remaining: number
  next_due?: { due_date: string; amount: number } | null
  payments: OwnerTaxPayment[]
}

export const ownerTaxFilesApi = {
  async files(fiscalYear?: number): Promise<OwnerTaxFile[]> {
    const response = await apiClient.get<ApiResponse<OwnerTaxFile[] | null>>('/owners/me/tax/files', {
      params: fiscalYear ? { fiscal_year: fiscalYear } : undefined
    })
    return (handleApiResponse(response) ?? []).map((f) => ({ ...f, payments: f.payments ?? [] }))
  },

  /** The link to the file of a verified receipt. */
  async receiptUrl(receiptId: string): Promise<string> {
    const response = await apiClient.get<ApiResponse<{ url?: string }>>(`/owners/me/tax/receipts/${receiptId}/file`)
    return handleApiResponse(response)?.url ?? ''
  }
}
