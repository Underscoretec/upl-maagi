package scheduling

import (
	"encoding/json"
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ScheduleStatus defines the current state of a tenant schedule
type ScheduleStatus string

const (
	StatusActive    ScheduleStatus = "active"
	StatusPaused    ScheduleStatus = "paused"
	StatusCompleted ScheduleStatus = "completed"
	StatusCancelled ScheduleStatus = "cancelled"
)

// OccurrenceType defines whether a schedule is one-time or recurring
type OccurrenceType string

const (
	OccurrenceTypeOneTime   OccurrenceType = "one_time"
	OccurrenceTypeRecurring OccurrenceType = "recurring"
)

// MaxConsecutiveFailures is the threshold for auto-pausing a schedule
const MaxConsecutiveFailures = 5

// TenantSchedule represents a per-tenant instance of a schedule definition.
// It contains the runtime state, configuration, and execution history for
// a specific tenant's schedule.
//
// Lifecycle: active → paused → active (resume)
//
//	active → completed (max runs reached or end date passed)
//	active/paused → cancelled (permanent)
type TenantSchedule struct {
	// Primary key
	ID sharedDomain.ID `json:"id"`

	// Tenant isolation
	TenantID sharedDomain.ID `json:"tenant_id"`

	// Schedule definition reference
	ScheduleDefinitionID sharedDomain.ID `json:"schedule_definition_id"`

	// Instance metadata
	Name        string `json:"name"`
	Description string `json:"description"`

	// Scheduling configuration
	Timezone       string         `json:"timezone"`
	CronExpression string         `json:"cron_expression"`
	OccurrenceType OccurrenceType `json:"occurrence_type"`

	// Schedule-specific configuration (JSONB for flexibility)
	Config json.RawMessage `json:"config"`

	// Calendar Event Fields (for calendar events)
	CalendarEventType     string          `json:"calendar_event_type,omitempty"`
	EventTitle            string          `json:"event_title,omitempty"`
	EventDescription      string          `json:"event_description,omitempty"`
	EventLocation         string          `json:"event_location,omitempty"`
	EventStartTime        *time.Time      `json:"event_start_time,omitempty"`
	EventEndTime          *time.Time      `json:"event_end_time,omitempty"`
	EventAttendees        json.RawMessage `json:"event_attendees,omitempty"`
	EventReminderMinutes  int             `json:"event_reminder_minutes"`
	IsAllDay              bool            `json:"is_all_day"`
	IsCalendarEvent       bool            `json:"is_calendar_event"`
	CalendarEventMetadata json.RawMessage `json:"calendar_event_metadata,omitempty"`

	// Status tracking (pattern from import_jobs)
	IsActive bool           `json:"is_active"`
	Status   ScheduleStatus `json:"status"`

	// Execution tracking
	NextRunAt *time.Time `json:"next_run_at,omitempty"`
	LastRunAt *time.Time `json:"last_run_at,omitempty"`

	// Statistics (pattern from import_jobs)
	TotalRuns      int `json:"total_runs"`
	SuccessfulRuns int `json:"successful_runs"`
	FailedRuns     int `json:"failed_runs"`

	// Error tracking (pattern from import_jobs)
	LastError           string `json:"last_error,omitempty"`
	ConsecutiveFailures int    `json:"consecutive_failures"`

	// Limits
	MaxRuns   *int       `json:"max_runs,omitempty"`   // Null = unlimited
	StartDate *time.Time `json:"start_date,omitempty"` // Schedule start date
	EndDate   *time.Time `json:"end_date,omitempty"`   // Schedule end date

	// Metadata
	Tags     json.RawMessage `json:"tags"`
	Metadata json.RawMessage `json:"metadata"`

	// Audit fields
	CreatedAt sharedDomain.Timestamp  `json:"created_at"`
	UpdatedAt sharedDomain.Timestamp  `json:"updated_at"`
	DeletedAt *sharedDomain.Timestamp `json:"deleted_at,omitempty"`
	CreatedBy sharedDomain.ID         `json:"created_by"`
	UpdatedBy *sharedDomain.ID        `json:"updated_by,omitempty"`
	Version   int                     `json:"version"` // Optimistic locking
}

// NewTenantSchedule creates a new tenant schedule instance
func NewTenantSchedule(
	tenantID, definitionID, createdBy sharedDomain.ID,
	name, timezone, cronExpression string,
	config map[string]interface{},
) (*TenantSchedule, error) {
	configJSON, err := json.Marshal(config)
	if err != nil {
		return nil, sharedDomain.NewDomainError("invalid_config", "Failed to serialize schedule config")
	}

	schedule := &TenantSchedule{
		ID:                    sharedDomain.NewID(),
		TenantID:              tenantID,
		ScheduleDefinitionID:  definitionID,
		Name:                  name,
		Timezone:              timezone,
		CronExpression:        cronExpression,
		OccurrenceType:        OccurrenceTypeRecurring, // Default to recurring
		Config:                json.RawMessage(configJSON),
		IsActive:              true,
		Status:                StatusActive,
		TotalRuns:             0,
		SuccessfulRuns:        0,
		FailedRuns:            0,
		ConsecutiveFailures:   0,
		EventAttendees:        json.RawMessage("[]"),
		EventReminderMinutes:  30,
		IsAllDay:              false,
		IsCalendarEvent:       false,
		CalendarEventMetadata: json.RawMessage("{}"),
		Tags:                  json.RawMessage("[]"),
		Metadata:              json.RawMessage("{}"),
		CreatedAt:             sharedDomain.NewTimestamp(),
		UpdatedAt:             sharedDomain.NewTimestamp(),
		CreatedBy:             createdBy,
		Version:               1,
	}

	return schedule, nil
}

// TableName returns the table name for GORM
func (TenantSchedule) TableName() string {
	return "messaging.tenant_schedules"
}

// ============================================================================
// Validation Methods
// ============================================================================

// IsValid validates the tenant schedule
func (ts *TenantSchedule) IsValid() error {
	if ts.Name == "" {
		return sharedDomain.NewDomainError("invalid_name", "Schedule name cannot be empty")
	}

	if ts.Timezone == "" {
		return sharedDomain.NewDomainError("invalid_timezone", "Timezone cannot be empty")
	}

	if !ts.IsValidStatus() {
		return sharedDomain.NewDomainError("invalid_status", fmt.Sprintf("Invalid status: %s", ts.Status))
	}

	if !ts.IsValidOccurrenceType() {
		return sharedDomain.NewDomainError("invalid_occurrence_type", fmt.Sprintf("Invalid occurrence type: %s", ts.OccurrenceType))
	}

	// Validate occurrence type-specific fields
	if err := ts.ValidateOccurrenceTypeFields(); err != nil {
		return err
	}

	// Validate calendar event fields if this is a calendar event
	if ts.IsCalendarEvent {
		if err := ts.ValidateCalendarEventFields(); err != nil {
			return err
		}
	}

	// Validate date range if both are set
	if ts.StartDate != nil && ts.EndDate != nil && ts.EndDate.Before(*ts.StartDate) {
		return sharedDomain.NewDomainError("invalid_date_range", "End date cannot be before start date")
	}

	// Validate event time range for calendar events
	if ts.EventStartTime != nil && ts.EventEndTime != nil && ts.EventEndTime.Before(*ts.EventStartTime) {
		return sharedDomain.NewDomainError("invalid_event_time_range", "Event end time cannot be before start time")
	}

	// Validate run limits
	if ts.MaxRuns != nil && *ts.MaxRuns < 1 {
		return sharedDomain.NewDomainError("invalid_max_runs", "Max runs must be at least 1 if specified")
	}

	// Validate counters are non-negative
	if ts.TotalRuns < 0 || ts.SuccessfulRuns < 0 || ts.FailedRuns < 0 {
		return sharedDomain.NewDomainError("invalid_counters", "Run counters cannot be negative")
	}

	// Validate counter integrity
	if ts.TotalRuns < (ts.SuccessfulRuns + ts.FailedRuns) {
		return sharedDomain.NewDomainError("invalid_counters", "Total runs must be >= (successful + failed)")
	}

	return nil
}

// IsValidStatus checks if the status is one of the allowed values
func (ts *TenantSchedule) IsValidStatus() bool {
	validStatuses := map[ScheduleStatus]bool{
		StatusActive:    true,
		StatusPaused:    true,
		StatusCompleted: true,
		StatusCancelled: true,
	}

	return validStatuses[ts.Status]
}

// IsValidOccurrenceType checks if the occurrence type is one of the allowed values
func (ts *TenantSchedule) IsValidOccurrenceType() bool {
	return ts.OccurrenceType == OccurrenceTypeOneTime || ts.OccurrenceType == OccurrenceTypeRecurring
}

// ValidateOccurrenceTypeFields validates fields based on occurrence type
func (ts *TenantSchedule) ValidateOccurrenceTypeFields() error {
	switch ts.OccurrenceType {
	case OccurrenceTypeOneTime:
		// One-time events require event_start_time
		if ts.EventStartTime == nil {
			return sharedDomain.NewDomainError("missing_event_start_time",
				"One-time events must have an event_start_time")
		}
		// CronExpression is optional for one-time events (empty string is valid)
		// No cron validation needed for one-time events

	case OccurrenceTypeRecurring:
		// Recurring events require valid cron_expression
		if ts.CronExpression == "" {
			return sharedDomain.NewDomainError("invalid_cron",
				"Recurring schedules must have a valid cron expression")
		}
		// TODO: Add cron expression validation with robfig/cron/v3 parser

	default:
		return sharedDomain.NewDomainError("invalid_occurrence_type",
			fmt.Sprintf("Unknown occurrence type: %s", ts.OccurrenceType))
	}

	return nil
}

// ValidateCalendarEventFields validates calendar event-specific fields
func (ts *TenantSchedule) ValidateCalendarEventFields() error {
	// Calendar events should have a type
	if ts.CalendarEventType == "" {
		return sharedDomain.NewDomainError("missing_calendar_event_type",
			"Calendar events must have a calendar_event_type")
	}

	// Calendar events should have a title (can use Name as fallback)
	if ts.EventTitle == "" && ts.Name == "" {
		return sharedDomain.NewDomainError("missing_event_title",
			"Calendar events must have either event_title or name")
	}

	// Validate reminder minutes
	if ts.EventReminderMinutes < 0 {
		return sharedDomain.NewDomainError("invalid_reminder_minutes",
			"Event reminder minutes cannot be negative")
	}

	return nil
}

// IsOneTime returns true if this is a one-time event
func (ts *TenantSchedule) IsOneTime() bool {
	return ts.OccurrenceType == OccurrenceTypeOneTime
}

// IsRecurring returns true if this is a recurring schedule
func (ts *TenantSchedule) IsRecurring() bool {
	return ts.OccurrenceType == OccurrenceTypeRecurring
}

// ShouldRegisterWithCron returns true if this schedule should be registered with the cron scheduler
// Only recurring events register with cron, one-time events are handled differently
func (ts *TenantSchedule) ShouldRegisterWithCron() bool {
	return ts.IsRecurring() && ts.IsActive && ts.Status == StatusActive
}

// ============================================================================
// Lifecycle Methods
// ============================================================================

// Pause pauses the schedule
func (ts *TenantSchedule) Pause(updatedBy sharedDomain.ID) error {
	if ts.Status != StatusActive {
		return sharedDomain.NewDomainError("invalid_transition",
			fmt.Sprintf("Can only pause active schedules (current status: %s)", ts.Status))
	}

	ts.Status = StatusPaused
	ts.IsActive = false
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	ts.UpdatedBy = &updatedBy
	// Version increment handled by repository layer for optimistic locking

	return nil
}

// Resume resumes a paused schedule
func (ts *TenantSchedule) Resume(updatedBy sharedDomain.ID) error {
	if ts.Status != StatusPaused {
		return sharedDomain.NewDomainError("invalid_transition",
			fmt.Sprintf("Can only resume paused schedules (current status: %s)", ts.Status))
	}

	ts.Status = StatusActive
	ts.IsActive = true
	ts.ConsecutiveFailures = 0
	ts.LastError = ""
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	ts.UpdatedBy = &updatedBy
	// Version increment handled by repository layer for optimistic locking

	return nil
}

// Complete marks the schedule as completed (max runs reached or end date passed)
func (ts *TenantSchedule) Complete(reason string, updatedBy sharedDomain.ID) error {
	if ts.Status == StatusCompleted {
		return sharedDomain.NewDomainError("already_completed", "Schedule is already completed")
	}

	if ts.Status == StatusCancelled {
		return sharedDomain.NewDomainError("invalid_transition", "Cannot complete a cancelled schedule")
	}

	ts.Status = StatusCompleted
	ts.IsActive = false
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	ts.UpdatedBy = &updatedBy
	// Version increment handled by repository layer for optimistic locking

	// Store completion reason in metadata
	metadata, _ := ts.GetMetadata()
	metadata["completion_reason"] = reason
	metadata["completed_at"] = time.Now().UTC().Format(time.RFC3339)
	_ = ts.SetMetadata(metadata)

	return nil
}

// Cancel cancels the schedule permanently
func (ts *TenantSchedule) Cancel(reason string, updatedBy sharedDomain.ID) error {
	if ts.Status == StatusCancelled {
		return sharedDomain.NewDomainError("already_cancelled", "Schedule is already cancelled")
	}

	if ts.Status == StatusCompleted {
		return sharedDomain.NewDomainError("invalid_transition", "Cannot cancel a completed schedule")
	}

	ts.Status = StatusCancelled
	ts.IsActive = false
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	ts.UpdatedBy = &updatedBy
	// Version increment handled by repository layer for optimistic locking

	// Store cancellation reason in metadata
	metadata, _ := ts.GetMetadata()
	metadata["cancellation_reason"] = reason
	metadata["cancelled_at"] = time.Now().UTC().Format(time.RFC3339)
	_ = ts.SetMetadata(metadata)

	return nil
}

// SoftDelete performs a soft delete
func (ts *TenantSchedule) SoftDelete(updatedBy sharedDomain.ID) error {
	if ts.DeletedAt != nil {
		return sharedDomain.NewDomainError("already_deleted", "Schedule is already deleted")
	}

	now := sharedDomain.NewTimestamp()
	ts.DeletedAt = &now
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	ts.UpdatedBy = &updatedBy
	ts.Version++

	return nil
}

// ============================================================================
// Execution Tracking Methods
// ============================================================================

// CanRun checks if the schedule can run now
func (ts *TenantSchedule) CanRun() bool {
	// Must be active status
	if ts.Status != StatusActive || !ts.IsActive {
		return false
	}

	// Check if it's time to run
	if ts.NextRunAt != nil && ts.NextRunAt.After(time.Now().UTC()) {
		return false
	}

	// Check if max runs reached
	if ts.MaxRuns != nil && ts.TotalRuns >= *ts.MaxRuns {
		return false
	}

	// Check if past end date
	if ts.EndDate != nil && time.Now().UTC().After(*ts.EndDate) {
		return false
	}

	// Check if before start date
	if ts.StartDate != nil && time.Now().UTC().Before(*ts.StartDate) {
		return false
	}

	return true
}

// RecordExecution records that an execution has started
func (ts *TenantSchedule) RecordExecution() {
	now := time.Now().UTC()
	ts.LastRunAt = &now
	ts.TotalRuns++
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	ts.Version++
}

// RecordSuccess records a successful execution
func (ts *TenantSchedule) RecordSuccess(nextRunAt *time.Time) {
	ts.SuccessfulRuns++
	ts.ConsecutiveFailures = 0
	ts.LastError = ""
	ts.NextRunAt = nextRunAt
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	ts.Version++

	// Auto-complete if max runs reached
	if ts.MaxRuns != nil && ts.TotalRuns >= *ts.MaxRuns {
		ts.Status = StatusCompleted
		ts.IsActive = false
	}

	// Auto-complete if past end date
	if ts.EndDate != nil && nextRunAt != nil && nextRunAt.After(*ts.EndDate) {
		ts.Status = StatusCompleted
		ts.IsActive = false
	}
}

// RecordFailure records a failed execution
func (ts *TenantSchedule) RecordFailure(errorMsg string, nextRunAt *time.Time) {
	ts.FailedRuns++
	ts.ConsecutiveFailures++
	ts.LastError = errorMsg
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	ts.Version++

	// Auto-pause if too many consecutive failures
	if ts.ConsecutiveFailures >= MaxConsecutiveFailures {
		ts.Status = StatusPaused
		ts.IsActive = false

		// Store auto-pause reason in metadata
		metadata, _ := ts.GetMetadata()
		metadata["auto_paused_at"] = time.Now().UTC().Format(time.RFC3339)
		metadata["auto_pause_reason"] = fmt.Sprintf("Too many consecutive failures (%d)", ts.ConsecutiveFailures)
		_ = ts.SetMetadata(metadata)
	} else {
		// Schedule retry (could be customized based on failure count)
		ts.NextRunAt = nextRunAt
	}
}

// GetProgress calculates the execution progress percentage
func (ts *TenantSchedule) GetProgress() float64 {
	if ts.MaxRuns == nil || *ts.MaxRuns == 0 {
		return 0.0 // Unlimited runs
	}

	return (float64(ts.TotalRuns) / float64(*ts.MaxRuns)) * 100.0
}

// GetSuccessRate calculates the success rate percentage
func (ts *TenantSchedule) GetSuccessRate() float64 {
	if ts.TotalRuns == 0 {
		return 0.0
	}

	return (float64(ts.SuccessfulRuns) / float64(ts.TotalRuns)) * 100.0
}

// ============================================================================
// Configuration Methods
// ============================================================================

// GetConfig returns the schedule configuration as a map
func (ts *TenantSchedule) GetConfig() (map[string]interface{}, error) {
	var config map[string]interface{}
	if len(ts.Config) == 0 || string(ts.Config) == "{}" {
		return make(map[string]interface{}), nil
	}

	err := json.Unmarshal(ts.Config, &config)
	if err != nil {
		return nil, sharedDomain.NewDomainError("invalid_config", "Failed to parse schedule config")
	}

	return config, nil
}

// SetConfig sets the schedule configuration
func (ts *TenantSchedule) SetConfig(config map[string]interface{}) error {
	configJSON, err := json.Marshal(config)
	if err != nil {
		return sharedDomain.NewDomainError("invalid_config", "Failed to serialize config")
	}

	ts.Config = json.RawMessage(configJSON)
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	ts.Version++
	return nil
}

// UpdateConfig updates specific fields in the configuration
func (ts *TenantSchedule) UpdateConfig(updates map[string]interface{}) error {
	config, err := ts.GetConfig()
	if err != nil {
		return err
	}

	// Merge updates into existing config
	for key, value := range updates {
		config[key] = value
	}

	return ts.SetConfig(config)
}

// GetMetadata returns the metadata as a map
func (ts *TenantSchedule) GetMetadata() (map[string]interface{}, error) {
	var metadata map[string]interface{}
	if len(ts.Metadata) == 0 || string(ts.Metadata) == "{}" {
		return make(map[string]interface{}), nil
	}

	err := json.Unmarshal(ts.Metadata, &metadata)
	if err != nil {
		return nil, sharedDomain.NewDomainError("invalid_metadata", "Failed to parse metadata")
	}

	return metadata, nil
}

// SetMetadata sets the metadata
func (ts *TenantSchedule) SetMetadata(metadata map[string]interface{}) error {
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return sharedDomain.NewDomainError("invalid_metadata", "Failed to serialize metadata")
	}

	ts.Metadata = json.RawMessage(metadataJSON)
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	return nil
}

// GetTags returns the tags as a slice
func (ts *TenantSchedule) GetTags() ([]string, error) {
	var tags []string
	if len(ts.Tags) == 0 || string(ts.Tags) == "[]" {
		return []string{}, nil
	}

	err := json.Unmarshal(ts.Tags, &tags)
	if err != nil {
		return nil, sharedDomain.NewDomainError("invalid_tags", "Failed to parse tags")
	}

	return tags, nil
}

// SetTags sets the tags
func (ts *TenantSchedule) SetTags(tags []string) error {
	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		return sharedDomain.NewDomainError("invalid_tags", "Failed to serialize tags")
	}

	ts.Tags = json.RawMessage(tagsJSON)
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	return nil
}

// GetEventAttendees returns the event attendees as a slice
func (ts *TenantSchedule) GetEventAttendees() ([]map[string]interface{}, error) {
	var attendees []map[string]interface{}
	if len(ts.EventAttendees) == 0 || string(ts.EventAttendees) == "[]" {
		return []map[string]interface{}{}, nil
	}

	err := json.Unmarshal(ts.EventAttendees, &attendees)
	if err != nil {
		return nil, sharedDomain.NewDomainError("invalid_attendees", "Failed to parse event attendees")
	}

	return attendees, nil
}

// SetEventAttendees sets the event attendees
func (ts *TenantSchedule) SetEventAttendees(attendees []map[string]interface{}) error {
	attendeesJSON, err := json.Marshal(attendees)
	if err != nil {
		return sharedDomain.NewDomainError("invalid_attendees", "Failed to serialize event attendees")
	}

	ts.EventAttendees = json.RawMessage(attendeesJSON)
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	return nil
}

// GetCalendarEventMetadata returns the calendar event metadata as a map
func (ts *TenantSchedule) GetCalendarEventMetadata() (map[string]interface{}, error) {
	var metadata map[string]interface{}
	if len(ts.CalendarEventMetadata) == 0 || string(ts.CalendarEventMetadata) == "{}" {
		return make(map[string]interface{}), nil
	}

	err := json.Unmarshal(ts.CalendarEventMetadata, &metadata)
	if err != nil {
		return nil, sharedDomain.NewDomainError("invalid_calendar_metadata", "Failed to parse calendar event metadata")
	}

	return metadata, nil
}

// SetCalendarEventMetadata sets the calendar event metadata
func (ts *TenantSchedule) SetCalendarEventMetadata(metadata map[string]interface{}) error {
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return sharedDomain.NewDomainError("invalid_calendar_metadata", "Failed to serialize calendar event metadata")
	}

	ts.CalendarEventMetadata = json.RawMessage(metadataJSON)
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	return nil
}

// ============================================================================
// Update Methods
// ============================================================================

// UpdateCronExpression updates the cron expression
func (ts *TenantSchedule) UpdateCronExpression(cronExpr string, updatedBy sharedDomain.ID) error {
	if cronExpr == "" {
		return sharedDomain.NewDomainError("invalid_cron", "Cron expression cannot be empty")
	}

	// TODO: Add cron expression validation with robfig/cron/v3 when integrated

	ts.CronExpression = cronExpr
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	ts.UpdatedBy = &updatedBy
	ts.Version++

	return nil
}

// UpdateName updates the schedule name
func (ts *TenantSchedule) UpdateName(name string, updatedBy sharedDomain.ID) error {
	if name == "" {
		return sharedDomain.NewDomainError("invalid_name", "Schedule name cannot be empty")
	}

	ts.Name = name
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	ts.UpdatedBy = &updatedBy
	ts.Version++

	return nil
}

// UpdateDescription updates the schedule description
func (ts *TenantSchedule) UpdateDescription(description string, updatedBy sharedDomain.ID) {
	ts.Description = description
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	ts.UpdatedBy = &updatedBy
	ts.Version++
}

// SetNextRunAt sets the next run time
func (ts *TenantSchedule) SetNextRunAt(nextRunAt *time.Time) {
	ts.NextRunAt = nextRunAt
	ts.UpdatedAt = sharedDomain.NewTimestamp()
	ts.Version++
}

// ============================================================================
// Helper Functions
// ============================================================================

// ParseScheduleStatus parses a string into ScheduleStatus
func ParseScheduleStatus(status string) (ScheduleStatus, error) {
	switch status {
	case "active":
		return StatusActive, nil
	case "paused":
		return StatusPaused, nil
	case "completed":
		return StatusCompleted, nil
	case "cancelled":
		return StatusCancelled, nil
	default:
		return "", sharedDomain.NewDomainError("invalid_status",
			fmt.Sprintf("Invalid schedule status: %s", status))
	}
}

// ParseOccurrenceType parses a string into OccurrenceType
func ParseOccurrenceType(occurrenceType string) (OccurrenceType, error) {
	switch occurrenceType {
	case "one_time":
		return OccurrenceTypeOneTime, nil
	case "recurring":
		return OccurrenceTypeRecurring, nil
	default:
		return "", sharedDomain.NewDomainError("invalid_occurrence_type",
			fmt.Sprintf("Invalid occurrence type: %s (expected: one_time or recurring)", occurrenceType))
	}
}
