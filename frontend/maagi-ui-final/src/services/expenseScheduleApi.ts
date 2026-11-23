/**
 * Recurring Expense Schedule API service — `/api/v1/expenses/schedules/*`.
 *
 * Backend routes (see financial_routes.go):
 *   POST   /expenses/schedules/run-now            Force a dry-run across all schedules
 *   GET    /expenses/schedules                    List with filters
 *   POST   /expenses/schedules                    Create
 *   GET    /expenses/schedules/:id                Detail
 *   PATCH  /expenses/schedules/:id                Update
 *   DELETE /expenses/schedules/:id                Delete
 *   POST   /expenses/schedules/:id/pause          active → paused
 *   POST   /expenses/schedules/:id/resume         paused → active
 *   POST   /expenses/schedules/:id/cancel         any → cancelled
 */

import { apiClient } from './apiClient'
import type {
  ExpenseSchedule,
  CreateExpenseScheduleRequest,
  UpdateExpenseScheduleRequest,
  PauseScheduleRequest,
  CancelScheduleRequest,
  ExpenseScheduleListParams,
  ExpenseScheduleListResponse,
} from '@/types/expenseSchedule'

function unwrap<T>(response: { data: { data?: T } & T }): T {
  if (response.data && typeof response.data === 'object' && 'data' in response.data && response.data.data !== undefined) {
    return response.data.data as T
  }
  return response.data as T
}

function buildParams(params: Record<string, unknown>): string {
  const qs = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== '') qs.set(k, String(v))
  }
  return qs.toString()
}

async function list(
  params: ExpenseScheduleListParams = {},
): Promise<ExpenseScheduleListResponse> {
  const qs = buildParams({
    status: params.status,
    frequency: params.frequency,
    page: params.page ?? 1,
    page_size: params.page_size ?? 20,
  })
  const response = await apiClient.get(`/expenses/schedules?${qs}`)
  const raw = unwrap<ExpenseScheduleListResponse | ExpenseSchedule[]>(response)

  if (Array.isArray(raw)) {
    return { items: raw, total: raw.length, page: 1, page_size: raw.length }
  }
  return raw
}

async function getOne(id: string): Promise<ExpenseSchedule> {
  const response = await apiClient.get(`/expenses/schedules/${id}`)
  return unwrap<ExpenseSchedule>(response)
}

async function create(
  body: CreateExpenseScheduleRequest,
): Promise<ExpenseSchedule> {
  const response = await apiClient.post('/expenses/schedules', body)
  return unwrap<ExpenseSchedule>(response)
}

async function update(
  id: string,
  body: UpdateExpenseScheduleRequest,
): Promise<ExpenseSchedule> {
  const response = await apiClient.patch(`/expenses/schedules/${id}`, body)
  return unwrap<ExpenseSchedule>(response)
}

async function remove(id: string): Promise<void> {
  await apiClient.delete(`/expenses/schedules/${id}`)
}

async function pause(
  id: string,
  body: PauseScheduleRequest,
): Promise<ExpenseSchedule> {
  const response = await apiClient.post(`/expenses/schedules/${id}/pause`, body)
  return unwrap<ExpenseSchedule>(response)
}

async function resume(id: string): Promise<ExpenseSchedule> {
  const response = await apiClient.post(`/expenses/schedules/${id}/resume`)
  return unwrap<ExpenseSchedule>(response)
}

async function cancel(
  id: string,
  body: CancelScheduleRequest,
): Promise<ExpenseSchedule> {
  const response = await apiClient.post(`/expenses/schedules/${id}/cancel`, body)
  return unwrap<ExpenseSchedule>(response)
}

/** POST /expenses/schedules/run-now — force generation across due schedules. */
async function runNow(): Promise<{ generated: number }> {
  const response = await apiClient.post('/expenses/schedules/run-now')
  return unwrap<{ generated: number }>(response)
}

export const expenseScheduleApi = {
  list,
  getOne,
  create,
  update,
  remove,
  pause,
  resume,
  cancel,
  runNow,
}
