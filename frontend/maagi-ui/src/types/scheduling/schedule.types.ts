/**
 * Schedule-related TypeScript types and interfaces
 * Matches backend DTOs from internal/modules/configuration/interfaces/http/dto/schedule_dto.go
 */

// ============================================================================
// Enums
// ============================================================================

export enum ScheduleCategory {
  NOTIFICATION = 'notification',
  FINANCIAL = 'financial',
  REPORTING = 'reporting',
}

export enum ScheduleStatus {
  ACTIVE = 'active',
  PAUSED = 'paused',
  COMPLETED = 'completed',
  CANCELLED = 'cancelled',
}

export enum ExecutionStatus {
  TRIGGERED = 'triggered',
  PROCESSING = 'processing',
  COMPLETED = 'completed',
  FAILED = 'failed',
}

export enum OccurrenceType {
  ONE_TIME = 'one_time',
  RECURRING = 'recurring',
}

// ============================================================================
// Schedule Definition Types
// ============================================================================

export interface FieldDefinition {
  name: string
  type: string
  required: boolean
  description?: string
  default_value?: string
  options?: string[]
}

export interface ScheduleDefinition {
  id: string
  schedule_type: string
  name: string
  description: string
  category: ScheduleCategory
  event_type: string
  event_stream: string
  is_active: boolean
  default_schedule?: string
  default_cron_expression?: string // Default cron expression for this schedule type
  default_timezone: string
  config_schema?: Record<string, unknown>
  available_channels?: string[]
  required_fields?: FieldDefinition[]
  optional_fields?: FieldDefinition[]
  metadata?: Record<string, unknown>
  created_at: string
  updated_at: string
}

export interface ListScheduleDefinitionsResponse {
  definitions: ScheduleDefinition[]
  total: number
}

// ============================================================================
// Tenant Schedule Types
// ============================================================================

export interface CreateScheduleRequest {
  definition_id: string
  name: string
  description?: string
  cron_expression: string
  timezone?: string
  config?: Record<string, unknown>
  start_date?: string
  end_date?: string
  occurrence_type?: string // 'one_time' or 'recurring'
  event_start_time?: string // For one-time events
  event_end_time?: string // For one-time events
}

export interface UpdateScheduleRequest {
  name?: string
  description?: string
  cron_expression?: string
  timezone?: string
  config?: Record<string, unknown>
  start_date?: string
  end_date?: string
}

export interface TenantSchedule {
  id: string
  tenant_id: string
  schedule_definition_id: string
  schedule_type?: string
  name: string
  description?: string
  cron_expression: string
  timezone: string
  status: ScheduleStatus
  config?: Record<string, unknown>
  start_date?: string
  end_date?: string
  next_run_at?: string
  last_run_at?: string
  last_success_at?: string
  last_failure_at?: string
  last_error?: string
  occurrence_type?: string // 'one_time' or 'recurring'
  total_executions: number
  successful_executions: number
  failed_executions: number
  total_runs: number // Alias for total_executions
  successful_runs: number // Alias for successful_executions
  failed_runs: number // Alias for failed_executions
  consecutive_failures: number
  consecutive_successes: number
  success_rate: number
  failure_rate: number
  version: number
  created_by: string
  created_at: string
  updated_at: string
}

// Type alias for easier usage
export type Schedule = TenantSchedule

export interface ListSchedulesResponse {
  schedules: TenantSchedule[]
  total: number
  limit?: number
  offset?: number
}

// ============================================================================
// Schedule Execution Types
// ============================================================================

export interface ExecutionError {
  code: string
  message: string
  details?: Record<string, unknown>
  item_id?: string
  retryable: boolean
  occurred_at: string
}

export interface ScheduleExecution {
  id: string
  tenant_schedule_id: string
  event_id?: string
  event_type: string
  status: ExecutionStatus
  items_processed: number
  items_successful: number
  items_failed: number
  duration_ms?: number
  error_message?: string
  errors?: ExecutionError[]
  execution_errors?: unknown[] // Array of detailed execution errors
  metadata?: Record<string, unknown> // Additional metadata
  success_rate: number
  executed_at: string
  started_at?: string
  completed_at?: string
  failed_at?: string
}

export interface ExecutionHistoryResponse {
  executions: ScheduleExecution[]
  total: number
  limit?: number
  offset?: number
}

export interface ExecutionStatistics {
  total_executions: number
  successful_executions: number
  failed_executions: number
  total_items_processed: number
  success_rate: number
  failure_rate: number
  average_duration_ms: number
  min_duration_ms: number
  max_duration_ms: number
  median_duration_ms: number
  p95_duration_ms: number
  last_execution_at?: string
  last_success_at?: string
  last_failure_at?: string
  consecutive_successes: number
  consecutive_failures: number
}

// ============================================================================
// Upcoming Schedules Types
// ============================================================================

export interface UpcomingSchedule {
  schedule_id: string
  schedule_name: string
  schedule_type: string
  next_run_at: string
  time_until_run: string
}

export interface UpcomingSchedulesResponse {
  schedules: UpcomingSchedule[]
  total: number
}

// ============================================================================
// Test Notification Types
// ============================================================================

export interface TestNotificationRequest {
  test_recipients: string[]
  override_config?: Record<string, unknown>
}

export interface TestNotificationItem {
  recipient: string
  channel: string
  success: boolean
  error?: string
}

export interface TestNotificationResponse {
  test_execution_id: string
  status: string
  sent_to: string[]
  results: TestNotificationItem[]
  message: string
}

// ============================================================================
// Filter Types
// ============================================================================

export interface ScheduleListFilter {
  status?: ScheduleStatus
  schedule_type?: string
  limit?: number
  offset?: number
}

export interface ExecutionHistoryFilter {
  status?: ExecutionStatus
  limit?: number
  offset?: number
}

// ============================================================================
// API Response Types
// ============================================================================

export interface APISuccessResponse<T> {
  success: true
  message: string
  data: T
}

export interface APIErrorResponse {
  success: false
  error: string
  message: string
  details?: string | string[]
  code?: string
}

export type APIResponse<T> = APISuccessResponse<T> | APIErrorResponse

// ============================================================================
// UI State Types
// ============================================================================

export interface ScheduleFormData {
  definition_id: string
  name: string
  description: string
  cron_expression: string
  timezone: string
  config: Record<string, unknown>
  start_date?: Date
  end_date?: Date
  occurrence_type?: string // 'one_time' or 'recurring'
}

export interface ScheduleCardData extends TenantSchedule {
  definition?: ScheduleDefinition
  statusColor: string
  statusIcon: string
  nextRunRelative?: string
}

// ============================================================================
// Validation Types
// ============================================================================

export interface ScheduleValidationError {
  field: string
  message: string
}

export interface ScheduleValidationResult {
  valid: boolean
  errors: ScheduleValidationError[]
}

// ============================================================================
// Helper Types
// ============================================================================

export type ScheduleAction = 'pause' | 'resume' | 'delete' | 'test' | 'edit'

export interface ScheduleActionResult {
  success: boolean
  message: string
  schedule?: TenantSchedule
}

// ============================================================================
// Calendar Event Types
// ============================================================================

export interface CalendarEvent {
  id: string
  name: string
  description?: string
  schedule_type: string
  event_start_time: string
  event_end_time?: string
  occurrence_type: OccurrenceType
  status: ScheduleStatus
  color: string
  tenant_id: string
  cron_expression?: string
  timezone: string
}

export interface CalendarEventsResponse {
  events: CalendarEvent[]
  total: number
}
