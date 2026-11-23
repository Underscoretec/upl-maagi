/**
 * Recurring Expense Schedule DTOs — mirror the backend shape in
 * `internal/modules/financial/domain/recurring_expense_schedule.go` and
 * `internal/modules/financial/presentation/handlers/recurring_expense_schedule_handler.go`.
 *
 * Lifecycle: active ↔ paused → cancelled | completed
 */

import type { MoneyResponseDTO, ExpenseCategory, ExpenseBearerType } from './expense'

export type RecurringExpenseScheduleStatus =
  | 'active'
  | 'paused'
  | 'completed'
  | 'cancelled'

export type RecurringFrequency =
  | 'weekly'
  | 'biweekly'
  | 'monthly'
  | 'quarterly'
  | 'semiannual'
  | 'annually'

export interface ExpenseSchedule {
  id: string
  tenant_id: string
  name: string
  description: string
  category: ExpenseCategory
  bearer_type: ExpenseBearerType
  bearer_id?: string
  property_id?: string
  vendor_id?: string
  amount: MoneyResponseDTO
  tax_amount?: MoneyResponseDTO
  frequency: RecurringFrequency
  start_date: string
  end_date?: string
  next_generation_date: string
  last_generated_at?: string
  last_generated_expense_id?: string
  auto_approve: boolean
  status: RecurringExpenseScheduleStatus
  failure_count: number
  last_failure_at?: string
  last_failure_reason?: string
  paused_at?: string
  paused_reason?: string
  generated_count: number
  metadata?: Record<string, unknown>
  created_at: string
  updated_at: string
  created_by: string
}

/** POST /api/v1/expenses/schedules */
export interface CreateExpenseScheduleRequest {
  name: string
  description: string
  category: ExpenseCategory
  bearer_type: ExpenseBearerType
  bearer_id?: string
  property_id?: string
  vendor_id?: string
  amount: { amount: number; currency: string }
  tax_amount?: { amount: number; currency: string }
  frequency: RecurringFrequency
  /** YYYY-MM-DD */
  start_date: string
  /** YYYY-MM-DD */
  end_date?: string
  auto_approve?: boolean
  metadata?: Record<string, unknown>
}

export interface UpdateExpenseScheduleRequest {
  name?: string
  description?: string
  amount?: { amount: number; currency: string }
  tax_amount?: { amount: number; currency: string }
  end_date?: string
  auto_approve?: boolean
  vendor_id?: string
  property_id?: string
  bearer_id?: string
  metadata?: Record<string, unknown>
}

export interface PauseScheduleRequest {
  reason: string
}

export interface CancelScheduleRequest {
  reason: string
}

export interface ExpenseScheduleListParams {
  status?: RecurringExpenseScheduleStatus
  frequency?: RecurringFrequency
  page?: number
  page_size?: number
}

export interface ExpenseScheduleListResponse {
  items: ExpenseSchedule[]
  total: number
  page: number
  page_size: number
}
