/**
 * Vendor API client — all methods hit real endpoints.
 * No mock fallbacks.
 */

import { createApiClient, handleApiResponse, buildQueryParams } from '@/services/apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse, PaginatedResponse } from '@/types/api'
import type {
  Vendor,
  VendorAccount,
  CreateVendorRequest,
  UpdateVendorRequest,
  VendorFilter,
  VendorListResponse,
} from '../types/vendor'
import type { Expense, ExpenseListResponse } from '../types/expense'

class VendorApiClient {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({ timeout: 20000 })
  }

  /** GET /api/v1/vendors */
  async listVendors(
    filters: VendorFilter = {},
    page = 1,
    limit = 20
  ): Promise<VendorListResponse> {
    const params = buildQueryParams({ ...filters, page, limit })
    const response = await this.client.get<ApiResponse<PaginatedResponse<Vendor>>>(
      `/vendors?${params}`
    )
    const data = handleApiResponse(response)
    // Backend returns flat paginated shape: { items, total, page, page_size, ... }
    return {
      vendors: data.items ?? data.data ?? [],
      total: data.total ?? data.meta?.total ?? 0,
      page: data.page ?? data.meta?.page ?? page,
      limit: data.page_size ?? data.meta?.limit ?? limit,
      has_more: data.has_next ?? data.meta?.hasNext ?? false,
    }
  }

  /** GET /api/v1/vendors/:id */
  async getVendor(id: string): Promise<Vendor> {
    const response = await this.client.get<ApiResponse<Vendor>>(`/vendors/${id}`)
    return handleApiResponse(response)
  }

  /** POST /api/v1/vendors */
  async createVendor(payload: CreateVendorRequest): Promise<Vendor> {
    const response = await this.client.post<ApiResponse<Vendor>>('/vendors', payload)
    return handleApiResponse(response)
  }

  /** PATCH /api/v1/vendors/:id */
  async updateVendor(id: string, payload: UpdateVendorRequest): Promise<Vendor> {
    const response = await this.client.patch<ApiResponse<Vendor>>(`/vendors/${id}`, payload)
    return handleApiResponse(response)
  }

  /** GET /api/v1/vendors/:id/account */
  async getVendorAccount(id: string): Promise<VendorAccount> {
    const response = await this.client.get<ApiResponse<VendorAccount>>(`/vendors/${id}/account`)
    return handleApiResponse(response)
  }

  /** GET /api/v1/vendors/:id/expenses */
  async getVendorExpenses(id: string, page = 1, limit = 20): Promise<ExpenseListResponse> {
    const params = buildQueryParams({ page, limit })
    const response = await this.client.get<ApiResponse<PaginatedResponse<Expense>>>(
      `/vendors/${id}/expenses?${params}`
    )
    const data = handleApiResponse(response)
    return {
      expenses: data.data ?? [],
      total: data.meta?.total ?? 0,
      page: data.meta?.page ?? page,
      limit: data.meta?.limit ?? limit,
      has_more: data.meta?.hasNext ?? false,
    }
  }
}

export const vendorsApiClient = new VendorApiClient()
