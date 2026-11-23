package dto

import (
	"encoding/json"
	"time"

	"maagi/internal/shared/domain/scheduling"
)

// ============================================================================
// Schedule Definition DTOs
// ============================================================================

// ScheduleDefinitionResponse represents a schedule definition in HTTP responses
type ScheduleDefinitionResponse struct {
	ID                string                    `json:"id"`
	ScheduleType      string                    `json:"schedule_type"`
	Name              string                    `json:"name"`
	Description       string                    `json:"description"`
	Category          string                    `json:"category"`
	EventType         string                    `json:"event_type"`
	EventStream       string                    `json:"event_stream"`
	IsActive          bool                      `json:"is_active"`
	DefaultSchedule   *string                   `json:"default_schedule,omitempty"`
	DefaultTimezone   string                    `json:"default_timezone"`
	ConfigSchema      map[string]interface{}    `json:"config_schema,omitempty"`
	AvailableChannels []string                  `json:"available_channels,omitempty"`
	RequiredFields    []FieldDefinitionResponse `json:"required_fields,omitempty"`
	OptionalFields    []FieldDefinitionResponse `json:"optional_fields,omitempty"`
	Metadata          map[string]interface{}    `json:"metadata,omitempty"`
	CreatedAt         time.Time                 `json:"created_at"`
	UpdatedAt         time.Time                 `json:"updated_at"`
}

// FieldDefinitionResponse represents a field definition
type FieldDefinitionResponse struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Required    bool     `json:"required"`
	Description string   `json:"description,omitempty"`
	Default     *string  `json:"default_value,omitempty"`
	Options     []string `json:"options,omitempty"`
}

// FromScheduleDefinition converts domain model to DTO
func FromScheduleDefinition(def *scheduling.ScheduleDefinition) *ScheduleDefinitionResponse {
	if def == nil {
		return nil
	}

	dto := &ScheduleDefinitionResponse{
		ID:           def.ID.String(),
		ScheduleType: def.ScheduleType,
		Name:         def.Name,
		Description:  def.Description,
		Category:     def.Category,
		EventType:    def.EventType,
		EventStream:  def.EventStream,
		IsActive:     def.IsActive,
		CreatedAt:    def.CreatedAt.Time(),
		UpdatedAt:    def.UpdatedAt.Time(),
	}

	// Handle DefaultCronExpression
	if def.DefaultCronExpression != "" {
		dto.DefaultSchedule = &def.DefaultCronExpression
	}

	// No default timezone in domain model, set empty string
	dto.DefaultTimezone = ""

	// Parse JSONB fields
	var metadata map[string]interface{}
	if len(def.Metadata) > 0 && string(def.Metadata) != "{}" {
		if err := json.Unmarshal([]byte(def.Metadata), &metadata); err == nil {
			dto.Metadata = metadata
		}
	}

	var channels []string
	if len(def.AvailableChannels) > 0 && string(def.AvailableChannels) != "[]" {
		if err := json.Unmarshal([]byte(def.AvailableChannels), &channels); err == nil {
			dto.AvailableChannels = channels
		}
	}

	var configFields map[string]interface{}
	if len(def.ConfigurableFields) > 0 && string(def.ConfigurableFields) != "{}" {
		if err := json.Unmarshal([]byte(def.ConfigurableFields), &configFields); err == nil {
			dto.ConfigSchema = configFields
		}
	}

	return dto
}

// ListScheduleDefinitionsResponse represents a list of schedule definitions
type ListScheduleDefinitionsResponse struct {
	Definitions []ScheduleDefinitionResponse `json:"definitions"`
	Total       int                          `json:"total"`
}

// ============================================================================
// Tenant Schedule DTOs
// ============================================================================

// CreateScheduleRequest represents a request to create a new schedule
type CreateScheduleRequest struct {
	DefinitionID   string                 `json:"definition_id" binding:"required"`
	Name           string                 `json:"name" binding:"required"`
	Description    string                 `json:"description,omitempty"`
	CronExpression string                 `json:"cron_expression,omitempty"` // Required for recurring, optional for one-time
	Timezone       string                 `json:"timezone,omitempty"`
	Config         map[string]interface{} `json:"config,omitempty"`
	StartDate      *time.Time             `json:"start_date,omitempty"`
	EndDate        *time.Time             `json:"end_date,omitempty"`
	OccurrenceType string                 `json:"occurrence_type,omitempty"`  // "one_time" or "recurring", defaults to "recurring"
	EventStartTime *time.Time             `json:"event_start_time,omitempty"` // Required for one-time events
	EventEndTime   *time.Time             `json:"event_end_time,omitempty"`   // Optional end time for one-time events
}

// UpdateScheduleRequest represents a request to update a schedule
type UpdateScheduleRequest struct {
	Name           *string                `json:"name,omitempty"`
	Description    *string                `json:"description,omitempty"`
	CronExpression *string                `json:"cron_expression,omitempty"`
	Timezone       *string                `json:"timezone,omitempty"`
	Config         map[string]interface{} `json:"config,omitempty"`
	StartDate      *time.Time             `json:"start_date,omitempty"`
	EndDate        *time.Time             `json:"end_date,omitempty"`
}

// TenantScheduleResponse represents a tenant schedule in HTTP responses
type TenantScheduleResponse struct {
	ID                   string                 `json:"id"`
	TenantID             string                 `json:"tenant_id"`
	ScheduleDefinitionID string                 `json:"schedule_definition_id"`
	ScheduleType         string                 `json:"schedule_type,omitempty"`
	Name                 string                 `json:"name"`
	Description          string                 `json:"description,omitempty"`
	CronExpression       string                 `json:"cron_expression"`
	Timezone             string                 `json:"timezone"`
	Status               string                 `json:"status"`
	Config               map[string]interface{} `json:"config,omitempty"`
	StartDate            *time.Time             `json:"start_date,omitempty"`
	EndDate              *time.Time             `json:"end_date,omitempty"`
	NextRunAt            *time.Time             `json:"next_run_at,omitempty"`
	LastRunAt            *time.Time             `json:"last_run_at,omitempty"`
	LastSuccessAt        *time.Time             `json:"last_success_at,omitempty"`
	LastFailureAt        *time.Time             `json:"last_failure_at,omitempty"`
	TotalExecutions      int                    `json:"total_executions"`
	SuccessfulExecutions int                    `json:"successful_executions"`
	FailedExecutions     int                    `json:"failed_executions"`
	ConsecutiveFailures  int                    `json:"consecutive_failures"`
	ConsecutiveSuccesses int                    `json:"consecutive_successes"`
	SuccessRate          float64                `json:"success_rate"`
	FailureRate          float64                `json:"failure_rate"`
	Version              int                    `json:"version"`
	CreatedBy            string                 `json:"created_by"`
	CreatedAt            time.Time              `json:"created_at"`
	UpdatedAt            time.Time              `json:"updated_at"`
}

// FromTenantSchedule converts domain model to DTO
func FromTenantSchedule(schedule *scheduling.TenantSchedule) *TenantScheduleResponse {
	if schedule == nil {
		return nil
	}

	// Calculate success/failure rates
	successRate := 0.0
	failureRate := 0.0
	if schedule.TotalRuns > 0 {
		successRate = float64(schedule.SuccessfulRuns) / float64(schedule.TotalRuns) * 100
		failureRate = float64(schedule.FailedRuns) / float64(schedule.TotalRuns) * 100
	}

	dto := &TenantScheduleResponse{
		ID:                   schedule.ID.String(),
		TenantID:             schedule.TenantID.String(),
		ScheduleDefinitionID: schedule.ScheduleDefinitionID.String(),
		Name:                 schedule.Name,
		Description:          schedule.Description,
		CronExpression:       schedule.CronExpression,
		Timezone:             schedule.Timezone,
		Status:               string(schedule.Status),
		TotalExecutions:      schedule.TotalRuns,
		SuccessfulExecutions: schedule.SuccessfulRuns,
		FailedExecutions:     schedule.FailedRuns,
		ConsecutiveFailures:  schedule.ConsecutiveFailures,
		ConsecutiveSuccesses: 0, // Not tracked in domain model
		SuccessRate:          successRate,
		FailureRate:          failureRate,
		Version:              schedule.Version,
		CreatedBy:            schedule.CreatedBy.String(),
		CreatedAt:            schedule.CreatedAt.Time(),
		UpdatedAt:            schedule.UpdatedAt.Time(),
	}

	// Convert config from JSONB
	var config map[string]interface{}
	if len(schedule.Config) > 0 && string(schedule.Config) != "{}" {
		if err := json.Unmarshal([]byte(schedule.Config), &config); err == nil {
			dto.Config = config
		}
	}

	// Optional time fields
	if schedule.StartDate != nil {
		dto.StartDate = schedule.StartDate
	}

	if schedule.EndDate != nil {
		dto.EndDate = schedule.EndDate
	}

	if schedule.NextRunAt != nil {
		dto.NextRunAt = schedule.NextRunAt
	}

	if schedule.LastRunAt != nil {
		dto.LastRunAt = schedule.LastRunAt
	}

	// These fields don't exist in domain model, set to nil
	dto.LastSuccessAt = nil
	dto.LastFailureAt = nil

	return dto
}

// ListSchedulesResponse represents a list of schedules
type ListSchedulesResponse struct {
	Schedules []TenantScheduleResponse `json:"schedules"`
	Total     int64                    `json:"total"`
	Limit     int                      `json:"limit,omitempty"`
	Offset    int                      `json:"offset,omitempty"`
}

// ============================================================================
// Schedule Execution DTOs
// ============================================================================

// ScheduleExecutionResponse represents a schedule execution in HTTP responses
type ScheduleExecutionResponse struct {
	ID               string              `json:"id"`
	TenantScheduleID string              `json:"tenant_schedule_id"`
	EventID          *string             `json:"event_id,omitempty"`
	EventType        string              `json:"event_type"`
	Status           string              `json:"status"`
	ItemsProcessed   int                 `json:"items_processed"`
	ItemsSuccessful  int                 `json:"items_successful"`
	ItemsFailed      int                 `json:"items_failed"`
	DurationMs       int                 `json:"duration_ms,omitempty"`
	ErrorMessage     string              `json:"error_message,omitempty"`
	Errors           []ExecutionErrorDTO `json:"errors,omitempty"`
	SuccessRate      float64             `json:"success_rate"`
	ExecutedAt       time.Time           `json:"executed_at"`
	StartedAt        *time.Time          `json:"started_at,omitempty"`
	CompletedAt      *time.Time          `json:"completed_at,omitempty"`
	FailedAt         *time.Time          `json:"failed_at,omitempty"`
}

// ExecutionErrorDTO represents an execution error
type ExecutionErrorDTO struct {
	Code       string                 `json:"code"`
	Message    string                 `json:"message"`
	Details    map[string]interface{} `json:"details,omitempty"`
	ItemID     *string                `json:"item_id,omitempty"`
	Retryable  bool                   `json:"retryable"`
	OccurredAt time.Time              `json:"occurred_at"`
}

// FromScheduleExecution converts domain model to DTO
func FromScheduleExecution(execution *scheduling.ScheduleExecution) *ScheduleExecutionResponse {
	if execution == nil {
		return nil
	}

	// Calculate success rate
	successRate := 0.0
	if execution.ItemsProcessed > 0 {
		successRate = float64(execution.ItemsSuccessful) / float64(execution.ItemsProcessed) * 100
	}

	// Get duration
	durationMs := 0
	if execution.DurationMs != nil {
		durationMs = *execution.DurationMs
	}

	dto := &ScheduleExecutionResponse{
		ID:               execution.ID.String(),
		TenantScheduleID: execution.TenantScheduleID.String(),
		EventType:        execution.EventType,
		Status:           string(execution.Status),
		ItemsProcessed:   execution.ItemsProcessed,
		ItemsSuccessful:  execution.ItemsSuccessful,
		ItemsFailed:      execution.ItemsFailed,
		DurationMs:       durationMs,
		ErrorMessage:     execution.ErrorMessage,
		SuccessRate:      successRate,
		ExecutedAt:       execution.ExecutedAt,
	}

	if execution.EventID != nil {
		eventID := execution.EventID.String()
		dto.EventID = &eventID
	}

	// StartedAt doesn't exist in domain model - use ExecutedAt
	dto.StartedAt = &execution.ExecutedAt

	if execution.CompletedAt != nil {
		dto.CompletedAt = execution.CompletedAt
	}

	// FailedAt doesn't exist - set to CompletedAt if status is failed
	if execution.Status == scheduling.ExecutionStatusFailed && execution.CompletedAt != nil {
		dto.FailedAt = execution.CompletedAt
	}

	// Convert errors from JSONB
	var executionErrors []scheduling.ExecutionError
	if len(execution.ExecutionErrors) > 0 && string(execution.ExecutionErrors) != "[]" {
		if err := json.Unmarshal([]byte(execution.ExecutionErrors), &executionErrors); err == nil {
			dto.Errors = make([]ExecutionErrorDTO, 0, len(executionErrors))
			for _, execErr := range executionErrors {
				errorDTO := ExecutionErrorDTO{
					Code:       "",
					Message:    execErr.Error,
					Retryable:  execErr.Retryable,
					OccurredAt: time.Now(), // Timestamp is string in domain, parse if needed
				}
				if execErr.ItemID != "" {
					errorDTO.ItemID = &execErr.ItemID
				}
				dto.Errors = append(dto.Errors, errorDTO)
			}
		}
	}

	return dto
}

// ExecutionHistoryResponse represents execution history for a schedule
type ExecutionHistoryResponse struct {
	Executions []ScheduleExecutionResponse `json:"executions"`
	Total      int64                       `json:"total"`
	Limit      int                         `json:"limit,omitempty"`
	Offset     int                         `json:"offset,omitempty"`
}

// ExecutionStatisticsResponse represents execution statistics
type ExecutionStatisticsResponse struct {
	TotalExecutions      int        `json:"total_executions"`
	SuccessfulExecutions int        `json:"successful_executions"`
	FailedExecutions     int        `json:"failed_executions"`
	TotalItemsProcessed  int        `json:"total_items_processed"`
	SuccessRate          float64    `json:"success_rate"`
	FailureRate          float64    `json:"failure_rate"`
	AverageDurationMs    float64    `json:"average_duration_ms"`
	MinDurationMs        int        `json:"min_duration_ms"`
	MaxDurationMs        int        `json:"max_duration_ms"`
	MedianDurationMs     float64    `json:"median_duration_ms"`
	P95DurationMs        float64    `json:"p95_duration_ms"`
	LastExecutionAt      *time.Time `json:"last_execution_at,omitempty"`
	LastSuccessAt        *time.Time `json:"last_success_at,omitempty"`
	LastFailureAt        *time.Time `json:"last_failure_at,omitempty"`
	ConsecutiveSuccesses int        `json:"consecutive_successes"`
	ConsecutiveFailures  int        `json:"consecutive_failures"`
}

// FromExecutionStatistics converts domain model to DTO
func FromExecutionStatistics(stats *scheduling.ExecutionStatistics) *ExecutionStatisticsResponse {
	if stats == nil {
		return nil
	}

	dto := &ExecutionStatisticsResponse{
		TotalExecutions:      int(stats.TotalExecutions),
		SuccessfulExecutions: int(stats.SuccessfulExecutions),
		FailedExecutions:     int(stats.FailedExecutions),
		TotalItemsProcessed:  int(stats.TotalItemsProcessed),
		SuccessRate:          stats.SuccessRate,
		FailureRate:          stats.FailureRate,
		AverageDurationMs:    float64(stats.AverageDurationMs),
		MinDurationMs:        int(stats.MinDurationMs),
		MaxDurationMs:        int(stats.MaxDurationMs),
		MedianDurationMs:     float64(stats.MedianDurationMs),
		P95DurationMs:        float64(stats.P95DurationMs),
		ConsecutiveSuccesses: stats.ConsecutiveSuccesses,
		ConsecutiveFailures:  stats.ConsecutiveFailures,
	}

	if stats.LastExecutionAt != nil {
		dto.LastExecutionAt = stats.LastExecutionAt
	}

	// LastSuccessAt and LastFailureAt don't exist in domain model
	dto.LastSuccessAt = nil
	dto.LastFailureAt = nil

	return dto
}

// ============================================================================
// Other DTOs
// ============================================================================

// UpcomingSchedulesResponse represents upcoming schedule executions
type UpcomingSchedulesResponse struct {
	Schedules []UpcomingScheduleDTO `json:"schedules"`
	Total     int                   `json:"total"`
}

// UpcomingScheduleDTO represents a single upcoming schedule
type UpcomingScheduleDTO struct {
	ScheduleID   string    `json:"schedule_id"`
	ScheduleName string    `json:"schedule_name"`
	ScheduleType string    `json:"schedule_type"`
	NextRunAt    time.Time `json:"next_run_at"`
	TimeUntilRun string    `json:"time_until_run"`
}

// TestNotificationRequest represents a request to test a notification schedule
type TestNotificationRequest struct {
	TestRecipients []string               `json:"test_recipients" binding:"required"`
	OverrideConfig map[string]interface{} `json:"override_config,omitempty"`
}

// TestNotificationResponse represents the result of a test notification
type TestNotificationResponse struct {
	TestExecutionID string                 `json:"test_execution_id"`
	Status          string                 `json:"status"`
	SentTo          []string               `json:"sent_to"`
	Results         []TestNotificationItem `json:"results"`
	Message         string                 `json:"message"`
}

// TestNotificationItem represents a single test result
type TestNotificationItem struct {
	Recipient string `json:"recipient"`
	Channel   string `json:"channel"`
	Success   bool   `json:"success"`
	Error     string `json:"error,omitempty"`
}

// ============================================================================
// Calendar Event DTOs
// ============================================================================

// CreateCalendarEventRequest represents a request to create a one-time calendar event
type CreateCalendarEventRequest struct {
	DefinitionID          string                   `json:"definition_id" binding:"required"`
	CalendarEventType     string                   `json:"calendar_event_type" binding:"required"` // interview, viewing, follow_up, etc.
	EventTitle            string                   `json:"event_title" binding:"required"`
	EventDescription      string                   `json:"event_description,omitempty"`
	EventLocation         string                   `json:"event_location,omitempty"`
	EventStartTime        *time.Time               `json:"event_start_time" binding:"required"`
	EventEndTime          *time.Time               `json:"event_end_time,omitempty"`
	EventAttendees        []map[string]interface{} `json:"event_attendees,omitempty"`
	EventReminderMinutes  *int                     `json:"event_reminder_minutes,omitempty"`
	IsAllDay              bool                     `json:"is_all_day,omitempty"`
	Timezone              string                   `json:"timezone,omitempty"`
	Config                map[string]interface{}   `json:"config,omitempty"`
	CalendarEventMetadata map[string]interface{}   `json:"calendar_event_metadata,omitempty"`
}
