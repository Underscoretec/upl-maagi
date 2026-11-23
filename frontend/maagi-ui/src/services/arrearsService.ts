/**
 * Arrears (Impayés) case-queue API — read-only per-lease aggregation of
 * overdue, still-outstanding invoices.
 *
 * Backend: GET /api/v1/arrears
 * (internal/modules/financial/presentation/handlers/arrears_handler.go).
 * Permission: collections:view.
 */

import type { AxiosResponse } from 'axios'
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type {
  ArrearsResponse,
  CreatePromiseRequest,
  ListPromisesResponse,
  PaymentPromise,
  PromiseStatus,
} from '@/types/arrears'
import { EMPTY_ARREARS_SUMMARY } from '@/types/arrears'

export interface ListArrearsParams {
  search?: string
  /** "YYYY-MM"; omitted → current month. */
  month?: string
  page?: number
  pageSize?: number
}

export class ArrearsService {
  private readonly baseUrl = '/arrears'

  async list(params: ListArrearsParams = {}): Promise<ArrearsResponse> {
    const response: AxiosResponse<ApiResponse<ArrearsResponse>> = await apiClient.get(this.baseUrl, {
      params: {
        search: params.search || undefined,
        month: params.month || undefined,
        page: params.page ?? 1,
        page_size: params.pageSize ?? 20,
      },
    })
    const data = handleApiResponse(response)
    // Go nil slices serialize as JSON null — coalesce defensively.
    return {
      summary: data?.summary ?? EMPTY_ARREARS_SUMMARY,
      cases: data?.cases ?? [],
      total: data?.total ?? 0,
      page: data?.page ?? 1,
      page_size: data?.page_size ?? 20,
      month: data?.month ?? '',
    }
  }

  // ── Payment promises (arrears case management) ─────────────────────────────

  /** List a renter's payment promises (read: collections:view). */
  async listPromises(renterId: string, status?: PromiseStatus): Promise<PaymentPromise[]> {
    const response: AxiosResponse<ApiResponse<ListPromisesResponse>> = await apiClient.get(
      `${this.baseUrl}/promises`,
      { params: { renter_id: renterId, status: status || undefined, page_size: 50 } },
    )
    const data = handleApiResponse(response)
    return data?.promises ?? []
  }

  /** Record a payment promise (write: collections:manage). */
  async createPromise(req: CreatePromiseRequest): Promise<PaymentPromise> {
    const response: AxiosResponse<ApiResponse<PaymentPromise>> = await apiClient.post(
      `${this.baseUrl}/promises`,
      req,
    )
    return handleApiResponse(response) as PaymentPromise
  }

  /** Mark a promise kept (write: collections:manage). */
  async markPromiseKept(id: string): Promise<PaymentPromise> {
    const response: AxiosResponse<ApiResponse<PaymentPromise>> = await apiClient.patch(
      `${this.baseUrl}/promises/${id}`,
      { action: 'mark_kept' },
    )
    return handleApiResponse(response) as PaymentPromise
  }

  /** Cancel a promise (write: collections:manage). */
  async cancelPromise(id: string): Promise<PaymentPromise> {
    const response: AxiosResponse<ApiResponse<PaymentPromise>> = await apiClient.patch(
      `${this.baseUrl}/promises/${id}`,
      { action: 'cancel' },
    )
    return handleApiResponse(response) as PaymentPromise
  }
}

export const arrearsService = new ArrearsService()
