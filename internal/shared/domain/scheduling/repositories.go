package scheduling

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ============================================================================
// Repository Interfaces
// ============================================================================

// ScheduleDefinitionRepository defines the interface for schedule definition data access
type ScheduleDefinitionRepository interface {
	// Create creates a new schedule definition
	Create(ctx context.Context, definition *ScheduleDefinition) error

	// FindByID retrieves a schedule definition by its ID
	FindByID(ctx context.Context, id sharedDomain.ID) (*ScheduleDefinition, error)

	// FindByScheduleType retrieves a schedule definition by its type
	FindByScheduleType(ctx context.Context, scheduleType string) (*ScheduleDefinition, error)

	// FindAll retrieves all schedule definitions with optional filtering
	FindAll(ctx context.Context, filter *ScheduleDefinitionFilter) ([]*ScheduleDefinition, error)

	// Update updates an existing schedule definition
	Update(ctx context.Context, definition *ScheduleDefinition) error

	// Delete deletes a schedule definition
	Delete(ctx context.Context, id sharedDomain.ID) error

	// Count returns the total count of schedule definitions matching the filter
	Count(ctx context.Context, filter *ScheduleDefinitionFilter) (int64, error)

	// ExistsByScheduleType checks if a schedule definition exists with the given type
	ExistsByScheduleType(ctx context.Context, scheduleType string) (bool, error)
}

// TenantScheduleRepository defines the interface for tenant schedule data access
type TenantScheduleRepository interface {
	// Create creates a new tenant schedule
	Create(ctx context.Context, schedule *TenantSchedule) error

	// FindByID retrieves a tenant schedule by its ID
	FindByID(ctx context.Context, id sharedDomain.ID) (*TenantSchedule, error)

	// FindByIDAndTenant retrieves a tenant schedule by ID and tenant ID (for security)
	FindByIDAndTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*TenantSchedule, error)

	// FindAll retrieves tenant schedules with optional filtering
	FindAll(ctx context.Context, filter *TenantScheduleFilter) ([]*TenantSchedule, error)

	// FindActiveSchedulesDueForExecution retrieves active schedules that should run now or in the past
	FindActiveSchedulesDueForExecution(ctx context.Context, beforeTime time.Time) ([]*TenantSchedule, error)

	// ClaimDueSchedule atomically advances a due schedule's next_run_at to newNextRunAt (nil for a
	// one-time event) ONLY if next_run_at still equals the value on the passed schedule. Returns
	// true when THIS caller won the claim (exactly-once dispatch); false means another dispatcher
	// already advanced it. Used by the River schedule dispatcher.
	ClaimDueSchedule(ctx context.Context, schedule *TenantSchedule, newNextRunAt *time.Time) (bool, error)

	// FindAllActive retrieves all active schedules (not deleted, not paused, status = active)
	// This is used on application startup to register schedules with the cron scheduler
	FindAllActive(ctx context.Context) ([]*TenantSchedule, error)

	// Update updates an existing tenant schedule
	Update(ctx context.Context, schedule *TenantSchedule) error

	// UpdateWithOptimisticLock updates a schedule using optimistic locking
	UpdateWithOptimisticLock(ctx context.Context, schedule *TenantSchedule) error

	// Delete performs a hard delete of a tenant schedule
	Delete(ctx context.Context, id sharedDomain.ID) error

	// SoftDelete performs a soft delete of a tenant schedule
	SoftDelete(ctx context.Context, id sharedDomain.ID, deletedBy sharedDomain.ID) error

	// Count returns the total count of tenant schedules matching the filter
	Count(ctx context.Context, filter *TenantScheduleFilter) (int64, error)

	// ExistsByTenantAndDefinition checks if a schedule exists for a tenant and definition
	ExistsByTenantAndDefinition(ctx context.Context, tenantID, definitionID sharedDomain.ID) (bool, error)

	// FindCalendarEventsByDateRange retrieves calendar events (both one-time and recurring) within a date range
	// For one-time events: filters by event_start_time
	// For recurring events: includes all active recurring schedules
	FindCalendarEventsByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) ([]*TenantSchedule, error)

	// FindCalendarEventsByDateRangeForUser is the per-user variant of
	// FindCalendarEventsByDateRange (Home/My Work Phase 3, docs/proposals/agency/
	// home-and-leasing/home-and-leasing-consolidation-proposal.md §2): it applies
	// the same date-range/active-calendar-event filter, further restricted to
	// events where userID is either the creator (created_by) or listed in
	// event_attendees (attendee objects carry a "user_id" key).
	FindCalendarEventsByDateRangeForUser(ctx context.Context, tenantID, userID sharedDomain.ID, startDate, endDate time.Time) ([]*TenantSchedule, error)

	// FindOneTimeEventsByDateRange retrieves one-time calendar events within a date range
	FindOneTimeEventsByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) ([]*TenantSchedule, error)

	// FindRecurringSchedules retrieves all recurring schedules for a tenant
	FindRecurringSchedules(ctx context.Context, tenantID sharedDomain.ID, isActive *bool) ([]*TenantSchedule, error)

	// FindByOccurrenceType retrieves schedules by occurrence type
	FindByOccurrenceType(ctx context.Context, tenantID sharedDomain.ID, occurrenceType OccurrenceType) ([]*TenantSchedule, error)
}

// ScheduleExecutionRepository defines the interface for schedule execution data access
type ScheduleExecutionRepository interface {
	// Create creates a new schedule execution record
	Create(ctx context.Context, execution *ScheduleExecution) error

	// FindByID retrieves a schedule execution by its ID
	FindByID(ctx context.Context, id sharedDomain.ID) (*ScheduleExecution, error)

	// FindByScheduleID retrieves all executions for a specific schedule
	FindByScheduleID(ctx context.Context, scheduleID sharedDomain.ID, filter *ScheduleExecutionFilter) ([]*ScheduleExecution, error)

	// FindLatestByScheduleID retrieves the most recent execution for a schedule
	FindLatestByScheduleID(ctx context.Context, scheduleID sharedDomain.ID) (*ScheduleExecution, error)

	// FindAll retrieves schedule executions with optional filtering
	FindAll(ctx context.Context, filter *ScheduleExecutionFilter) ([]*ScheduleExecution, error)

	// Update updates an existing schedule execution
	Update(ctx context.Context, execution *ScheduleExecution) error

	// Delete deletes a schedule execution (for cleanup/maintenance)
	Delete(ctx context.Context, id sharedDomain.ID) error

	// DeleteOlderThan deletes executions older than the specified date (for data retention)
	DeleteOlderThan(ctx context.Context, beforeDate time.Time) (int64, error)

	// Count returns the total count of executions matching the filter
	Count(ctx context.Context, filter *ScheduleExecutionFilter) (int64, error)

	// GetStatisticsByScheduleID retrieves execution statistics for a schedule
	GetStatisticsByScheduleID(ctx context.Context, scheduleID sharedDomain.ID) (*ExecutionStatistics, error)
}

// ============================================================================
// Filter Specifications
// ============================================================================

// ScheduleDefinitionFilter defines filtering criteria for schedule definitions
type ScheduleDefinitionFilter struct {
	// Category filters
	Category *ScheduleCategory

	// Status filters
	IsActive *bool
	IsSystem *bool

	// Search
	SearchTerm string // Searches in name, description, schedule_type

	// Pagination
	Limit  int
	Offset int

	// Sorting
	SortBy    string // "name", "schedule_type", "category", "created_at"
	SortOrder string // "asc", "desc"
}

// TenantScheduleFilter defines filtering criteria for tenant schedules
type TenantScheduleFilter struct {
	// Required filters (for security)
	TenantID *sharedDomain.ID

	// Status filters
	Status   *ScheduleStatus
	IsActive *bool

	// Definition filters
	DefinitionID *sharedDomain.ID
	Category     *ScheduleCategory

	// Occurrence type filters
	OccurrenceType   *OccurrenceType // one_time or recurring
	IsCalendarEvent  *bool           // Filter by calendar event flag

	// Date filters
	NextRunBefore *time.Time // Schedules with next_run_at before this time
	NextRunAfter  *time.Time // Schedules with next_run_at after this time
	CreatedAfter  *time.Time
	CreatedBefore *time.Time

	// Calendar event date filters
	EventStartAfter  *time.Time // For one-time events: event_start_time after this time
	EventStartBefore *time.Time // For one-time events: event_start_time before this time

	// Execution filters
	MinSuccessRate *float64 // Minimum success rate (0-100)
	MaxFailureRate *float64 // Maximum failure rate (0-100)

	// Search
	SearchTerm string // Searches in name, description, event_title

	// Include deleted
	IncludeDeleted bool

	// Pagination
	Limit  int
	Offset int

	// Sorting
	SortBy    string // "name", "next_run_at", "last_run_at", "created_at", "total_runs", "event_start_time"
	SortOrder string // "asc", "desc"
}

// ScheduleExecutionFilter defines filtering criteria for schedule executions
type ScheduleExecutionFilter struct {
	// Schedule filter
	TenantScheduleID *sharedDomain.ID

	// Status filters
	Status *ExecutionStatus

	// Date filters
	ExecutedAfter  *time.Time
	ExecutedBefore *time.Time

	// Performance filters
	MinDuration *int // Minimum duration in milliseconds
	MaxDuration *int // Maximum duration in milliseconds

	// Success/failure filters
	OnlySuccessful bool
	OnlyFailed     bool

	// Pagination
	Limit  int
	Offset int

	// Sorting
	SortBy    string // "executed_at", "duration_ms", "items_processed"
	SortOrder string // "asc", "desc"
}

// ============================================================================
// Statistics & Aggregates
// ============================================================================

// ExecutionStatistics contains aggregated statistics for schedule executions
type ExecutionStatistics struct {
	// Counts
	TotalExecutions      int64 `json:"total_executions"`
	SuccessfulExecutions int64 `json:"successful_executions"`
	FailedExecutions     int64 `json:"failed_executions"`

	// Rates
	SuccessRate float64 `json:"success_rate"` // Percentage (0-100)
	FailureRate float64 `json:"failure_rate"` // Percentage (0-100)

	// Items processed
	TotalItemsProcessed  int64 `json:"total_items_processed"`
	TotalItemsSuccessful int64 `json:"total_items_successful"`
	TotalItemsFailed     int64 `json:"total_items_failed"`

	// Performance
	AverageDurationMs int64   `json:"average_duration_ms"`
	MinDurationMs     int64   `json:"min_duration_ms"`
	MaxDurationMs     int64   `json:"max_duration_ms"`
	TotalDurationMs   int64   `json:"total_duration_ms"`
	MedianDurationMs  int64   `json:"median_duration_ms,omitempty"`
	P95DurationMs     int64   `json:"p95_duration_ms,omitempty"` // 95th percentile

	// Dates
	LastExecutionAt  *time.Time `json:"last_execution_at,omitempty"`
	FirstExecutionAt *time.Time `json:"first_execution_at,omitempty"`

	// Trends
	RecentSuccessRate    float64 `json:"recent_success_rate,omitempty"`    // Last 10 executions
	TrendDirection       string  `json:"trend_direction,omitempty"`        // "improving", "stable", "degrading"
	ConsecutiveSuccesses int     `json:"consecutive_successes,omitempty"`
	ConsecutiveFailures  int     `json:"consecutive_failures,omitempty"`
}

// ============================================================================
// Helper Functions for Filters
// ============================================================================

// NewScheduleDefinitionFilter creates a new filter with default values
func NewScheduleDefinitionFilter() *ScheduleDefinitionFilter {
	return &ScheduleDefinitionFilter{
		Limit:     20,
		Offset:    0,
		SortBy:    "name",
		SortOrder: "asc",
	}
}

// NewTenantScheduleFilter creates a new filter with default values
func NewTenantScheduleFilter(tenantID sharedDomain.ID) *TenantScheduleFilter {
	return &TenantScheduleFilter{
		TenantID:       &tenantID,
		IncludeDeleted: false,
		Limit:          20,
		Offset:         0,
		SortBy:         "next_run_at",
		SortOrder:      "asc",
	}
}

// NewScheduleExecutionFilter creates a new filter with default values
func NewScheduleExecutionFilter(scheduleID sharedDomain.ID) *ScheduleExecutionFilter {
	return &ScheduleExecutionFilter{
		TenantScheduleID: &scheduleID,
		Limit:            50,
		Offset:           0,
		SortBy:           "executed_at",
		SortOrder:        "desc",
	}
}

// WithCategory adds category filter
func (f *ScheduleDefinitionFilter) WithCategory(category ScheduleCategory) *ScheduleDefinitionFilter {
	f.Category = &category
	return f
}

// WithActive filters by active status
func (f *ScheduleDefinitionFilter) WithActive(isActive bool) *ScheduleDefinitionFilter {
	f.IsActive = &isActive
	return f
}

// WithStatus adds status filter
func (f *TenantScheduleFilter) WithStatus(status ScheduleStatus) *TenantScheduleFilter {
	f.Status = &status
	return f
}

// WithActive filters by active status
func (f *TenantScheduleFilter) WithActive(isActive bool) *TenantScheduleFilter {
	f.IsActive = &isActive
	return f
}

// WithPagination sets pagination parameters
func (f *TenantScheduleFilter) WithPagination(limit, offset int) *TenantScheduleFilter {
	f.Limit = limit
	f.Offset = offset
	return f
}

// WithExecutionStatus adds status filter
func (f *ScheduleExecutionFilter) WithExecutionStatus(status ExecutionStatus) *ScheduleExecutionFilter {
	f.Status = &status
	return f
}

// WithDateRange filters executions within a date range
func (f *ScheduleExecutionFilter) WithDateRange(after, before time.Time) *ScheduleExecutionFilter {
	f.ExecutedAfter = &after
	f.ExecutedBefore = &before
	return f
}

// OnlySuccessfulExecutions filters to only successful executions
func (f *ScheduleExecutionFilter) OnlySuccessfulExecutions() *ScheduleExecutionFilter {
	f.OnlySuccessful = true
	f.OnlyFailed = false
	return f
}

// OnlyFailedExecutions filters to only failed executions
func (f *ScheduleExecutionFilter) OnlyFailedExecutions() *ScheduleExecutionFilter {
	f.OnlyFailed = true
	f.OnlySuccessful = false
	return f
}
