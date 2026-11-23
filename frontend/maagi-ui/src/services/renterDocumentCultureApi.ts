import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

// RenterDocumentCulture mirrors the backend customizations.RenterDocumentCulture
// enum: whether the tenant's periodic renter billing document is presented as a
// "Rent Notice" (avis, notice-first — FR/OHADA default) or an "Invoice"
// (invoice-first — Anglo). Resolved L0 (code default: notice_first) → L1 (country
// pack) → L2 (tenant override) by the backend; GET returns the resolved value.
export type RenterDocumentCulture = 'notice_first' | 'invoice_first'

export interface RenterDocumentCultureResult {
  culture: RenterDocumentCulture
  /** Which layer it resolved from: 'tenant' | 'country' | 'default'. */
  source: string
}

interface GetRenterDocumentCultureResponse {
  renter_document_culture?: string
  source?: string
}

class RenterDocumentCultureApiService {
  async get(): Promise<RenterDocumentCultureResult> {
    const response = await apiClient.get<ApiResponse<GetRenterDocumentCultureResponse>>(
      '/settings/renter-document-culture',
    )
    const data = handleApiResponse(response)
    const raw = data?.renter_document_culture
    return {
      // Default to notice_first (the backend L0 default) for any unexpected/empty value.
      culture: raw === 'invoice_first' ? 'invoice_first' : 'notice_first',
      source: data?.source ?? 'default',
    }
  }
}

export const renterDocumentCultureApi = new RenterDocumentCultureApiService()
