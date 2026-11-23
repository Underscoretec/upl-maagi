// Schedule Definition (Read-only template)
export interface ScheduleDefinition {
  id: string
  schedule_type: string
  name: string
  description: string
  category: 'notification' | 'financial' | 'reporting' | 'maintenance' | 'system'
  event_type: string
  event_stream: string
  is_active: boolean
  default_schedule: string // Cron expression
  default_timezone: string
  config_schema: Record<string, unknown>
  available_channels: string[]
  required_fields: string[]
  optional_fields: string[]
  metadata?: Record<string, unknown>
  created_at: string
  updated_at: string
}

// Tenant Schedule (Actual instance)
export interface TenantSchedule {
  id: string
  tenant_id: string
  schedule_definition_id: string
  schedule_type: string
  name: string
  description?: string
  cron_expression?: string
  timezone: string
  occurrence_type: 'recurring' | 'one_time'
  status: 'active' | 'paused' | 'completed' | 'cancelled'
  config: Record<string, unknown>
  start_date?: string | null
  end_date?: string | null
  next_run_at?: string | null
  last_run_at?: string | null
  last_success_at?: string | null
  last_failure_at?: string | null
  total_executions: number
  successful_executions: number
  failed_executions: number
  consecutive_failures: number
  consecutive_successes: number
  success_rate: number
  failure_rate: number
  version: number
  created_by: string
  created_at: string
  updated_at: string
  // Calendar event fields
  calendar_event_type?: string | null
  event_title?: string | null
  event_description?: string | null
  event_location?: string | null
  event_start_time?: string | null
  event_end_time?: string | null
  is_all_day: boolean
  is_calendar_event: boolean
  event_attendees?: string[]
  event_reminder_minutes?: number | null
}

// Create Schedule Request
export interface CreateScheduleRequest {
  definition_id: string
  name: string
  description?: string
  cron_expression?: string
  timezone?: string
  occurrence_type: 'recurring' | 'one_time'
  config?: Record<string, unknown>
  start_date?: string
  end_date?: string
  // Calendar event fields
  calendar_event_type?: string
  event_title?: string
  event_description?: string
  event_location?: string
  event_start_time?: string
  event_end_time?: string
  is_all_day?: boolean
  event_attendees?: string[]
  event_reminder_minutes?: number
}

// Update Schedule Request
export interface UpdateScheduleRequest {
  name?: string
  description?: string
  cron_expression?: string
  timezone?: string
  config?: Record<string, unknown>
  start_date?: string
  end_date?: string
}

// Schedule Execution
export interface ScheduleExecution {
  id: string
  tenant_schedule_id: string
  event_id: string
  event_type: string
  status: 'triggered' | 'processing' | 'completed' | 'failed'
  items_processed: number
  items_successful: number
  items_failed: number
  duration_ms: number
  error_message?: string | null
  errors?: ExecutionError[]
  success_rate: number
  executed_at: string
  started_at?: string | null
  completed_at?: string | null
  failed_at?: string | null
}

export interface ExecutionError {
  code: string
  message: string
  details?: Record<string, unknown>
  item_id?: string
  retryable: boolean
  occurred_at: string
}

// Upcoming Schedule
export interface UpcomingSchedule {
  schedule_id: string
  schedule_name: string
  schedule_type: string
  next_run_at: string
  time_until_run: string
}

// Calendar Event Response
export interface CalendarEvent {
  id: string
  title: string
  description?: string
  start_time: string
  end_time?: string
  is_all_day: boolean
  location?: string
  event_type?: string
  attendees?: string[]
  reminder_minutes?: number
  status: 'active' | 'paused' | 'completed' | 'cancelled'
  schedule_id: string
}

// Create Calendar Event Request
export interface CreateCalendarEventRequest {
  definition_id?: string
  /** Required by backend for schedule configuration validation */
  start_date: string
  end_date?: string
  event_title: string
  event_description?: string
  event_location?: string
  event_start_time: string
  event_end_time?: string
  is_all_day?: boolean
  event_attendees?: string[]
  event_reminder_minutes?: number
  calendar_event_type?: string
  config?: Record<string, unknown> // For required fields like recipients
}

// Test Execution
export interface TestExecutionRequest {
  test_recipients?: string[]
  override_config?: Record<string, unknown>
}

export interface TestExecutionResponse {
  test_execution_id: string
  status: string
  sent_to: string[]
  results?: unknown[]
  message: string
}

// Cron Status
export interface CronStatus {
  registered_jobs_count: number
  is_healthy: boolean
  last_health_check: string
  error?: string | null
}

// API Response Types
export interface ScheduleListResponse {
  success: boolean
  message: string
  data: {
    schedules: TenantSchedule[]
    total: number
    limit: number
    offset: number
  }
}

export interface ScheduleDefinitionListResponse {
  success: boolean
  message: string
  data: {
    definitions: ScheduleDefinition[]
    total: number
  }
}

export interface ScheduleDetailResponse {
  success: boolean
  message: string
  data: TenantSchedule
}

export interface ScheduleDefinitionResponse {
  success: boolean
  message: string
  data: ScheduleDefinition
}

export interface ExecutionHistoryResponse {
  success: boolean
  message: string
  data: {
    executions: ScheduleExecution[]
    total: number
    limit: number
    offset: number
  }
}

export interface UpcomingSchedulesResponse {
  success: boolean
  message: string
  data: {
    schedules: UpcomingSchedule[]
    total: number
  }
}

export interface CalendarEventsResponse {
  success: boolean
  message: string
  data: CalendarEvent[]
}

export interface CronStatusResponse {
  success: boolean
  message: string
  data: CronStatus
}

// Filters
export interface ScheduleFilters {
  status?: 'active' | 'paused' | 'completed' | 'cancelled'
  limit?: number
  offset?: number
}

export interface ScheduleDefinitionFilters {
  category?: 'notification' | 'financial' | 'reporting' | 'maintenance' | 'system'
  active_only?: boolean
}

