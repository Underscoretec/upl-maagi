/**
 * Expense API service — all methods hit real `/expenses` endpoints.
 * Uses maagi-ui-final's shared apiClient (axios instance with auth interceptors).
 *
 * This replaces the legacy property-scoped expense service that targeted
 * `/properties/:id/expenses` (endpoints no longer exist on the backend).
 */

import { apiClient, on403Return } from './apiClient'
import type {
  Expense,
  CreateExpenseRequest,
  UpdateExpenseRequest,
  ExpenseStatisticsResponse,
  ExpenseFilter,
  ExpenseListResponse,
} from '@/types/expense'

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

/**
 * Build URL query string from an ExpenseFilter, omitting undefined/empty values.
 */
function buildExpenseParams(filters: ExpenseFilter = {}, page = 1, limit = 20): string {
  const params = new URLSearchParams()
  const entries = { ...filters, page, limit } as Record<string, unknown>
  for (const [key, value] of Object.entries(entries)) {
    if (value !== undefined && value !== null && value !== '') {
      params.set(key, String(value))
    }
  }
  return params.toString()
}

/**
 * Unwrap the API response envelope.
 * Backend returns `{ success: true, data: <payload> }`.
 */
function unwrap<T>(response: { data: { data?: T; success?: boolean } & T }): T {
  // Standard envelope: { success, data }
  if (response.data && typeof response.data === 'object' && 'data' in response.data && response.data.data !== undefined) {
    return response.data.data as T
  }
  // Flat response (no envelope)
  return response.data as T
}

// ---------------------------------------------------------------------------
// Expense API
// ---------------------------------------------------------------------------

/** GET /api/v1/expenses */
async function listExpenses(
  filters: ExpenseFilter = {},
  page = 1,
  limit = 20,
): Promise<ExpenseListResponse> {
  const qs = buildExpenseParams(filters, page, limit)
  const response = await apiClient.get(`/expenses?${qs}`)
  const data = unwrap(response)
  // Backend may return different paginated shapes; normalize
  const raw = data as Record<string, unknown>
  return {
    expenses: (raw.items ?? raw.expenses ?? raw.data ?? []) as Expense[],
    total: Number(raw.total ?? (raw as { meta?: { total?: number } }).meta?.total ?? 0),
    page: Number(raw.page ?? (raw as { meta?: { page?: number } }).meta?.page ?? page),
    limit: Number(raw.page_size ?? raw.limit ?? (raw as { meta?: { limit?: number } }).meta?.limit ?? limit),
    has_more: Boolean(raw.has_next ?? raw.has_more ?? (raw as { meta?: { hasNext?: boolean } }).meta?.hasNext ?? false),
  }
}

/** GET /api/v1/expenses/:id */
async function getExpense(id: string): Promise<Expense> {
  const response = await apiClient.get(`/expenses/${id}`)
  return unwrap(response)
}

/** POST /api/v1/expenses */
async function createExpense(payload: CreateExpenseRequest): Promise<Expense> {
  const response = await apiClient.post('/expenses', payload)
  return unwrap(response)
}

/** PATCH /api/v1/expenses/:id */
async function updateExpense(id: string, payload: UpdateExpenseRequest): Promise<Expense> {
  const response = await apiClient.patch(`/expenses/${id}`, payload)
  return unwrap(response)
}

/** DELETE /api/v1/expenses/:id */
async function deleteExpense(id: string): Promise<void> {
  await apiClient.delete(`/expenses/${id}`)
}

/** POST /api/v1/expenses/:id/submit — move draft → pending_approval */
async function submitExpense(id: string): Promise<Expense> {
  const response = await apiClient.post(`/expenses/${id}/submit`)
  return unwrap(response)
}

/** POST /api/v1/expenses/:id/approve */
async function approveExpense(id: string): Promise<Expense> {
  const response = await apiClient.post(`/expenses/${id}/approve`)
  return unwrap(response)
}

/** POST /api/v1/expenses/:id/reject */
async function rejectExpense(id: string, reason: string): Promise<Expense> {
  const response = await apiClient.post(`/expenses/${id}/reject`, { reason })
  return unwrap(response)
}

/** POST /api/v1/expenses/:id/mark-paid */
async function markExpensePaid(id: string, paidAt: string): Promise<Expense> {
  const response = await apiClient.post(`/expenses/${id}/mark-paid`, { paid_at: paidAt })
  return unwrap(response)
}

/** POST /api/v1/expenses/:id/void */
async function voidExpense(id: string, reason: string): Promise<Expense> {
  const response = await apiClient.post(`/expenses/${id}/void`, { reason })
  return unwrap(response)
}

/** POST /api/v1/expenses/:id/receipts */
async function attachReceipt(id: string, fileId: string): Promise<Expense> {
  const response = await apiClient.post(`/expenses/${id}/receipts`, { file_id: fileId })
  return unwrap(response)
}

/** DELETE /api/v1/expenses/:id/receipts/:file_id */
async function removeReceipt(id: string, fileId: string): Promise<Expense> {
  const response = await apiClient.delete(`/expenses/${id}/receipts/${fileId}`)
  return unwrap(response)
}

/** GET /api/v1/expenses/statistics */
async function getStatistics(): Promise<ExpenseStatisticsResponse> {
  try {
    const response = await apiClient.get('/expenses/statistics')
    return unwrap(response)
  } catch (err) {
    return on403Return(err, 'financial:read', {
      total_count: 0,
      count_by_status: {} as ExpenseStatisticsResponse['count_by_status'],
      total_amount_by_category: {} as ExpenseStatisticsResponse['total_amount_by_category'],
      total_amount_by_status: {} as ExpenseStatisticsResponse['total_amount_by_status'],
      total_amount_by_bearer: {} as ExpenseStatisticsResponse['total_amount_by_bearer'],
      monthly_trend: [],
      top_vendors_by_amount: [],
      pending_approval_count: 0,
      pending_approval_amount: { amount: 0, amount_major: 0, currency: 'XOF' },
    })
  }
}

// ---------------------------------------------------------------------------
// Public API (singleton export — matches project convention)
// ---------------------------------------------------------------------------

export const expenseApi = {
  listExpenses,
  getExpense,
  createExpense,
  updateExpense,
  deleteExpense,
  submitExpense,
  approveExpense,
  rejectExpense,
  markExpensePaid,
  voidExpense,
  attachReceipt,
  removeReceipt,
  getStatistics,
}
