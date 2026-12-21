/**
 * Expense API client — all methods hit real endpoints.
 * No mock fallbacks.
 */

import { createApiClient, handleApiResponse, buildQueryParams } from '@/services/apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse, PaginatedResponse } from '@/types/api'
import type {
  Expense,
  CreateExpenseRequest,
  UpdateExpenseRequest,
  RejectExpenseRequest,
  MarkExpensePaidRequest,
  VoidExpenseRequest,
  AttachReceiptRequest,
  ExpenseStatisticsResponse,
  ExpenseFilter,
  ExpenseListResponse,
} from '../types/expense'

class ExpenseApiClient {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({ timeout: 20000 })
  }

  /** GET /api/v1/expenses */
  async listExpenses(
    filters: ExpenseFilter = {},
    page = 1,
    limit = 20
  ): Promise<ExpenseListResponse> {
    const params = buildQueryParams({ ...filters, page, limit })
    const response = await this.client.get<ApiResponse<PaginatedResponse<Expense>>>(
      `/expenses?${params}`
    )
    const data = handleApiResponse(response)
    // The total of every matching expense (minor units), sent beside the page.
    const extra = data as unknown as { amount_total?: unknown; currency?: string }
    // The backend returns a flat paginated shape: { items, total, page, page_size, ... }
    // handleApiResponse unwraps the outer { success, data } envelope, so `data` here
    // is already the paginated object — NOT nested { data: [...], meta: {...} }.
    return {
      expenses: data.items ?? data.data ?? [],
      total: data.total ?? data.meta?.total ?? 0,
      page: data.page ?? data.meta?.page ?? page,
      limit: data.page_size ?? data.meta?.limit ?? limit,
      has_more: data.has_next ?? data.meta?.hasNext ?? false,
      amount_total: typeof extra.amount_total === 'number' ? extra.amount_total : undefined,
      currency: extra.currency,
    }
  }

  /** GET /api/v1/expenses/:id */
  async getExpense(id: string): Promise<Expense> {
    const response = await this.client.get<ApiResponse<Expense>>(`/expenses/${id}`)
    return handleApiResponse(response)
  }

  /** POST /api/v1/expenses */
  async createExpense(payload: CreateExpenseRequest): Promise<Expense> {
    const response = await this.client.post<ApiResponse<Expense>>('/expenses', payload)
    return handleApiResponse(response)
  }

  /** PATCH /api/v1/expenses/:id */
  async updateExpense(id: string, payload: UpdateExpenseRequest): Promise<Expense> {
    const response = await this.client.patch<ApiResponse<Expense>>(`/expenses/${id}`, payload)
    return handleApiResponse(response)
  }

  /** DELETE /api/v1/expenses/:id */
  async deleteExpense(id: string): Promise<void> {
    const response = await this.client.delete<ApiResponse<void>>(`/expenses/${id}`)
    handleApiResponse(response)
  }

  // Expense state transitions go through the canonical PATCH-with-action endpoint
  // (PATCH /expenses/:id { action }); the POST /:id/{action} verb routes are deprecated.

  /** PATCH /api/v1/expenses/:id { action: submit } */
  async submitExpense(id: string): Promise<Expense> {
    const response = await this.client.patch<ApiResponse<Expense>>(`/expenses/${id}`, { action: 'submit' })
    return handleApiResponse(response)
  }

  /** PATCH /api/v1/expenses/:id { action: approve } */
  async approveExpense(id: string): Promise<Expense> {
    const response = await this.client.patch<ApiResponse<Expense>>(`/expenses/${id}`, { action: 'approve' })
    return handleApiResponse(response)
  }

  /** PATCH /api/v1/expenses/:id { action: reject } */
  async rejectExpense(id: string, reason: string): Promise<Expense> {
    const payload: RejectExpenseRequest & { action: string } = { action: 'reject', reason }
    const response = await this.client.patch<ApiResponse<Expense>>(`/expenses/${id}`, payload)
    return handleApiResponse(response)
  }

  /** PATCH /api/v1/expenses/:id { action: mark-paid } */
  async markExpensePaid(
    id: string,
    paidAt: string,
    details: Omit<MarkExpensePaidRequest, 'paid_at'> = {}
  ): Promise<Expense> {
    const payload: MarkExpensePaidRequest & { action: string } = {
      action: 'mark-paid',
      paid_at: paidAt,
      ...details,
    }
    const response = await this.client.patch<ApiResponse<Expense>>(`/expenses/${id}`, payload)
    return handleApiResponse(response)
  }

  /** PATCH /api/v1/expenses/:id { action: void } */
  async voidExpense(id: string, reason: string): Promise<Expense> {
    const payload: VoidExpenseRequest & { action: string } = { action: 'void', reason }
    const response = await this.client.patch<ApiResponse<Expense>>(`/expenses/${id}`, payload)
    return handleApiResponse(response)
  }

  /** POST /api/v1/expenses/:id/receipts */
  async attachReceipt(id: string, fileId: string): Promise<Expense> {
    const payload: AttachReceiptRequest = { file_id: fileId }
    const response = await this.client.post<ApiResponse<Expense>>(
      `/expenses/${id}/receipts`,
      payload
    )
    return handleApiResponse(response)
  }

  /** DELETE /api/v1/expenses/:id/receipts/:file_id */
  async removeReceipt(id: string, fileId: string): Promise<Expense> {
    const response = await this.client.delete<ApiResponse<Expense>>(
      `/expenses/${id}/receipts/${fileId}`
    )
    return handleApiResponse(response)
  }

  /** GET /api/v1/expenses/statistics */
  async getStatistics(): Promise<ExpenseStatisticsResponse> {
    const response = await this.client.get<ApiResponse<ExpenseStatisticsResponse>>(
      '/expenses/statistics'
    )
    return handleApiResponse(response)
  }
}

export const expensesApiClient = new ExpenseApiClient()
