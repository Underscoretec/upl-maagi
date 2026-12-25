/** Scheduling API shapes, snake_case as sent (docs/SCHEDULES_CALENDAR_PLAN.md §2). */

export interface ApiConfigField {
  /** "string", "integer", "boolean", "date", "array" or "object". */
  type: string
  description?: string
  default?: unknown
  required?: boolean
  validation?: Record<string, unknown> | null
}

export interface ApiScheduleDefinition {
  id: string
  schedule_type: string
  name: string
  description?: string
  category: string
  is_active: boolean
  /** The type's usual cron expression. */
  default_schedule?: string | null
  config_schema?: Record<string, ApiConfigField> | null
}

export const SCHEDULE_STATUSES = ['active', 'paused'] as const
export type ScheduleStatusFilter = (typeof SCHEDULE_STATUSES)[number]

export interface ApiSchedule {
  id: string
  schedule_definition_id: string
  name: string
  description?: string
  /** Empty for a one-time schedule. */
  cron_expression: string
  timezone: string
  /** active, paused, completed or cancelled. */
  status: string
  config?: Record<string, unknown> | null
  start_date?: string | null
  end_date?: string | null
  next_run_at?: string | null
  last_run_at?: string | null
  total_executions: number
  successful_executions: number
  failed_executions: number
  consecutive_failures: number
  /** Already a percentage, 0 to 100. */
  success_rate: number
  created_at: string
  updated_at: string
}

export interface ApiExecution {
  id: string
  status: string
  items_processed: number
  items_successful: number
  items_failed: number
  duration_ms?: number
  error_message?: string
  executed_at: string
}

export interface ScheduleListFilters {
  /** Matched by the server against name and description. */
  search?: string
  page: number
  status?: ScheduleStatusFilter
}

export interface CreateSchedulePayload {
  definition_id: string
  name: string
  description?: string
  occurrence_type: 'recurring' | 'one_time'
  cron_expression?: string
  timezone: string
  config?: Record<string, unknown>
  start_date?: string
  end_date?: string
  event_start_time?: string
  event_end_time?: string
}

export type UpdateSchedulePayload = Partial<
  Pick<
    CreateSchedulePayload,
    'name' | 'description' | 'cron_expression' | 'timezone' | 'config' | 'start_date' | 'end_date'
  >
>
