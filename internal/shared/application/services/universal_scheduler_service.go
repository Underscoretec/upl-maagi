package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
)

// CronScheduler defines the interface for cron job management
type CronScheduler interface {
	// RegisterJob registers a new cron job
	RegisterJob(scheduleID domain.ID, cronExpression string, timezone string) error

	// UnregisterJob removes a cron job
	UnregisterJob(scheduleID domain.ID) error

	// UpdateJob updates an existing cron job
	UpdateJob(scheduleID domain.ID, cronExpression string, timezone string) error

	// IsRegistered checks if a job is registered
	IsRegistered(scheduleID domain.ID) bool

	// GetJobCount returns the number of registered jobs
	GetJobCount() int

	// ListJobs returns all registered job IDs
	ListJobs() []domain.ID

	// GetNextRun returns the next scheduled run time for a job
	GetNextRun(scheduleID domain.ID) (*time.Time, error)

	// HealthCheck performs a health check on the cron scheduler
	HealthCheck() error
}

// EventPublisher defines the interface for publishing domain events
type EventPublisher interface {
	// Publish publishes an event to the event stream
	Publish(ctx context.Context, event interface{}) error
}

// UniversalSchedulerService manages schedule lifecycle and cron job registration
type UniversalSchedulerService struct {
	scheduleDefRepo    scheduling.ScheduleDefinitionRepository
	tenantScheduleRepo scheduling.TenantScheduleRepository
	cronScheduler      CronScheduler
	eventPublisher     EventPublisher
}

// NewUniversalSchedulerService creates a new universal scheduler service
func NewUniversalSchedulerService(
	scheduleDefRepo scheduling.ScheduleDefinitionRepository,
	tenantScheduleRepo scheduling.TenantScheduleRepository,
	cronScheduler CronScheduler,
	eventPublisher EventPublisher,
) *UniversalSchedulerService {
	return &UniversalSchedulerService{
		scheduleDefRepo:    scheduleDefRepo,
		tenantScheduleRepo: tenantScheduleRepo,
		cronScheduler:      cronScheduler,
		eventPublisher:     eventPublisher,
	}
}

// ============================================================================
// Schedule Lifecycle Operations
// ============================================================================

// CreateScheduleRequest contains parameters for creating a new schedule
type CreateScheduleRequest struct {
	TenantID       domain.ID
	DefinitionID   domain.ID
	Name           string
	Description    string
	CronExpression string
	Timezone       string
	OccurrenceType scheduling.OccurrenceType // one_time or recurring
	Config         map[string]interface{}
	StartDate      *time.Time
	EndDate        *time.Time
	MaxRuns        *int
	CreatedBy      domain.ID

	// Calendar Event Fields (optional, for calendar events)
	CalendarEventType     string
	EventTitle            string
	EventDescription      string
	EventLocation         string
	EventStartTime        *time.Time
	EventEndTime          *time.Time
	EventAttendees        []map[string]interface{}
	EventReminderMinutes  *int
	IsAllDay              bool
	IsCalendarEvent       bool
	CalendarEventMetadata map[string]interface{}
}

// CreateSchedule creates a new tenant schedule and registers it with the cron scheduler
func (s *UniversalSchedulerService) CreateSchedule(ctx context.Context, req CreateScheduleRequest) (*scheduling.TenantSchedule, error) {
	// Validate schedule definition exists and is active
	definition, err := s.scheduleDefRepo.FindByID(ctx, req.DefinitionID)
	if err != nil {
		return nil, fmt.Errorf("schedule definition not found: %w", err)
	}

	if !definition.IsActive {
		return nil, domain.NewDomainError("inactive_definition", "Cannot create schedule from inactive definition")
	}

	// Validate configuration against definition rules
	if err := definition.ValidateConfig(req.Config); err != nil {
		return nil, fmt.Errorf("invalid schedule configuration: %w", err)
	}

	// Check for duplicate schedule (same tenant + definition)
	// Skip this check for one-time events as users can create multiple calendar events
	if req.OccurrenceType != scheduling.OccurrenceTypeOneTime {
		if definition.ScheduleType == "invoice_generation" {
			leaseID := extractLeaseIDFromScheduleConfig(req.Config)
			if leaseID != "" {
				exists, err := s.existsRecurringInvoiceScheduleForLease(ctx, req.TenantID, req.DefinitionID, leaseID)
				if err != nil {
					return nil, fmt.Errorf("failed to check for existing lease schedule: %w", err)
				}
				if exists {
					return nil, domain.NewDomainError("duplicate_schedule", "Schedule already exists for this tenant, definition, and lease")
				}
			} else {
				exists, err := s.tenantScheduleRepo.ExistsByTenantAndDefinition(ctx, req.TenantID, req.DefinitionID)
				if err != nil {
					return nil, fmt.Errorf("failed to check for existing schedule: %w", err)
				}
				if exists {
					return nil, domain.NewDomainError("duplicate_schedule", "Schedule already exists for this tenant and definition")
				}
			}
		} else {
			exists, err := s.tenantScheduleRepo.ExistsByTenantAndDefinition(ctx, req.TenantID, req.DefinitionID)
			if err != nil {
				return nil, fmt.Errorf("failed to check for existing schedule: %w", err)
			}
			if exists {
				return nil, domain.NewDomainError("duplicate_schedule", "Schedule already exists for this tenant and definition")
			}
		}
	}

	// Set timezone (use default if not provided)
	timezone := req.Timezone
	if timezone == "" {
		timezone = "America/New_York"
	}

	// Handle cron_expression for one-time events
	cronExpression := req.CronExpression
	if req.OccurrenceType == scheduling.OccurrenceTypeOneTime {
		// For one-time events, use placeholder cron that won't be used
		// Empty string is stored to indicate no cron scheduling
		cronExpression = ""
	}

	// Create the schedule
	schedule, err := scheduling.NewTenantSchedule(
		req.TenantID,
		req.DefinitionID,
		req.CreatedBy,
		req.Name,
		timezone,
		cronExpression,
		req.Config,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create tenant schedule: %w", err)
	}

	// Set optional fields
	if req.Description != "" {
		schedule.Description = req.Description
	}
	if req.StartDate != nil {
		schedule.StartDate = req.StartDate
	}
	if req.EndDate != nil {
		schedule.EndDate = req.EndDate
	}
	if req.MaxRuns != nil {
		schedule.MaxRuns = req.MaxRuns
	}

	// Set occurrence type (default to recurring if not specified)
	if req.OccurrenceType != "" {
		schedule.OccurrenceType = req.OccurrenceType
	}

	// Set event start/end time for one-time events (required for validation)
	if req.OccurrenceType == scheduling.OccurrenceTypeOneTime {
		schedule.EventStartTime = req.EventStartTime
		schedule.EventEndTime = req.EventEndTime
	}

	// Set calendar event fields if provided
	if req.IsCalendarEvent {
		schedule.IsCalendarEvent = true
		schedule.CalendarEventType = req.CalendarEventType
		schedule.EventTitle = req.EventTitle
		schedule.EventDescription = req.EventDescription
		schedule.EventLocation = req.EventLocation
		schedule.EventStartTime = req.EventStartTime
		schedule.EventEndTime = req.EventEndTime
		schedule.IsAllDay = req.IsAllDay

		if req.EventReminderMinutes != nil {
			schedule.EventReminderMinutes = *req.EventReminderMinutes
		}

		// Set event attendees
		if len(req.EventAttendees) > 0 {
			if err := schedule.SetEventAttendees(req.EventAttendees); err != nil {
				return nil, fmt.Errorf("failed to set event attendees: %w", err)
			}
		}

		// Set calendar event metadata
		if len(req.CalendarEventMetadata) > 0 {
			if err := schedule.SetCalendarEventMetadata(req.CalendarEventMetadata); err != nil {
				return nil, fmt.Errorf("failed to set calendar event metadata: %w", err)
			}
		}
	}

	// Set configuration
	if err := schedule.SetConfig(req.Config); err != nil {
		return nil, fmt.Errorf("failed to set schedule configuration: %w", err)
	}

	// Calculate next run time
	var nextRunAt *time.Time
	if schedule.OccurrenceType == scheduling.OccurrenceTypeOneTime {
		// For one-time events, use event_start_time as next_run_at
		if schedule.EventStartTime != nil {
			nextRunAt = schedule.EventStartTime
		}
	} else {
		// For recurring schedules, calculate from cron expression
		calculatedNext, err := s.calculateNextRun(schedule.CronExpression, schedule.Timezone, time.Now())
		if err != nil {
			return nil, fmt.Errorf("invalid cron expression: %w", err)
		}
		nextRunAt = calculatedNext
	}
	schedule.NextRunAt = nextRunAt

	// Persist to database
	if err := s.tenantScheduleRepo.Create(ctx, schedule); err != nil {
		return nil, fmt.Errorf("failed to create schedule: %w", err)
	}

	// Register with cron scheduler (only if recurring)
	if schedule.ShouldRegisterWithCron() {
		if err := s.cronScheduler.RegisterJob(schedule.ID, schedule.CronExpression, schedule.Timezone); err != nil {
			// Rollback: delete the schedule
			_ = s.tenantScheduleRepo.Delete(ctx, schedule.ID)
			return nil, fmt.Errorf("failed to register cron job: %w", err)
		}
	}

	// Publish ScheduleCreated event
	event := ScheduleCreatedEvent{
		ScheduleID:     schedule.ID,
		TenantID:       schedule.TenantID,
		DefinitionID:   schedule.ScheduleDefinitionID,
		ScheduleType:   definition.ScheduleType,
		CronExpression: schedule.CronExpression,
		NextRunAt:      schedule.NextRunAt,
		CreatedAt:      time.Now().UTC(),
		CreatedBy:      req.CreatedBy,
	}

	if err := s.eventPublisher.Publish(ctx, event); err != nil {
		// Log error but don't fail (event publishing is async)
		// In production, you'd want proper logging here
		_ = err
	}

	return schedule, nil
}

func (s *UniversalSchedulerService) existsRecurringInvoiceScheduleForLease(
	ctx context.Context,
	tenantID, definitionID domain.ID,
	leaseID string,
) (bool, error) {
	filter := &scheduling.TenantScheduleFilter{
		TenantID:     &tenantID,
		DefinitionID: &definitionID,
	}

	schedules, err := s.tenantScheduleRepo.FindAll(ctx, filter)
	if err != nil {
		return false, err
	}

	for _, existing := range schedules {
		cfg, cfgErr := existing.GetConfig()
		if cfgErr != nil {
			continue
		}

		existingLeaseID := extractLeaseIDFromScheduleConfig(cfg)
		if existingLeaseID == leaseID {
			return true, nil
		}
	}

	return false, nil
}

func extractLeaseIDFromScheduleConfig(cfg map[string]interface{}) string {
	if cfg == nil {
		return ""
	}

	if leaseID, ok := cfg["lease_id"].(string); ok && strings.TrimSpace(leaseID) != "" {
		return strings.TrimSpace(leaseID)
	}

	if leaseID, ok := cfg["leaseId"].(string); ok && strings.TrimSpace(leaseID) != "" {
		return strings.TrimSpace(leaseID)
	}

	if relatedEntity, ok := cfg["related_entity"].(string); ok {
		relatedEntity = strings.TrimSpace(relatedEntity)
		if strings.HasPrefix(relatedEntity, "lease:") {
			return strings.TrimPrefix(relatedEntity, "lease:")
		}
	}

	if entityRef, ok := cfg["entity_ref"].(string); ok {
		entityRef = strings.TrimSpace(entityRef)
		if strings.HasPrefix(entityRef, "lease:") {
			return strings.TrimPrefix(entityRef, "lease:")
		}
	}

	if entityType, ok := cfg["entity_type"].(string); ok && strings.TrimSpace(entityType) == "lease" {
		if entityID, idOk := cfg["entity_id"].(string); idOk && strings.TrimSpace(entityID) != "" {
			return strings.TrimSpace(entityID)
		}
	}

	if data, ok := cfg["data"].(map[string]interface{}); ok {
		if leaseID, dataOk := data["lease_id"].(string); dataOk && strings.TrimSpace(leaseID) != "" {
			return strings.TrimSpace(leaseID)
		}
		if leaseID, dataOk := data["leaseId"].(string); dataOk && strings.TrimSpace(leaseID) != "" {
			return strings.TrimSpace(leaseID)
		}
	}

	return ""
}

// UpdateScheduleRequest contains parameters for updating a schedule
type UpdateScheduleRequest struct {
	ScheduleID     domain.ID
	TenantID       domain.ID
	Name           *string
	Description    *string
	CronExpression *string
	Timezone       *string
	Config         map[string]interface{}
	StartDate      *time.Time
	EndDate        *time.Time
	MaxRuns        *int
	UpdatedBy      domain.ID
}

// UpdateSchedule updates an existing schedule and reloads the cron job
func (s *UniversalSchedulerService) UpdateSchedule(ctx context.Context, req UpdateScheduleRequest) (*scheduling.TenantSchedule, error) {
	// Retrieve existing schedule with tenant isolation
	schedule, err := s.tenantScheduleRepo.FindByIDAndTenant(ctx, req.ScheduleID, req.TenantID)
	if err != nil {
		return nil, err
	}

	// Cannot update completed or cancelled schedules
	if schedule.Status == scheduling.StatusCompleted || schedule.Status == scheduling.StatusCancelled {
		return nil, domain.NewDomainError("invalid_status", fmt.Sprintf("Cannot update schedule in %s status", schedule.Status))
	}

	// Get definition for validation
	definition, err := s.scheduleDefRepo.FindByID(ctx, schedule.ScheduleDefinitionID)
	if err != nil {
		return nil, fmt.Errorf("schedule definition not found: %w", err)
	}

	cronChanged := false
	timezoneChanged := false

	// Apply updates
	if req.Name != nil {
		schedule.Name = *req.Name
	}
	if req.Description != nil {
		schedule.Description = *req.Description
	}
	if req.CronExpression != nil {
		schedule.CronExpression = *req.CronExpression
		cronChanged = true
	}
	if req.Timezone != nil {
		schedule.Timezone = *req.Timezone
		timezoneChanged = true
	}
	if req.StartDate != nil {
		schedule.StartDate = req.StartDate
	}
	if req.EndDate != nil {
		schedule.EndDate = req.EndDate
	}
	if req.MaxRuns != nil {
		schedule.MaxRuns = req.MaxRuns
	}

	// Update configuration if provided
	if req.Config != nil {
		// Validate configuration
		if err := definition.ValidateConfig(req.Config); err != nil {
			return nil, fmt.Errorf("invalid schedule configuration: %w", err)
		}

		if err := schedule.SetConfig(req.Config); err != nil {
			return nil, fmt.Errorf("failed to set schedule configuration: %w", err)
		}

		// Sync calendar event date columns from config when present.
		// The calendar view reads event_start_time/event_end_time for positioning;
		// these must stay in sync with config.start_date/config.end_date.
		if startDateRaw, ok := req.Config["start_date"]; ok {
			if parsed, pErr := tryParseTime(startDateRaw); pErr == nil {
				schedule.EventStartTime = &parsed
				schedule.NextRunAt = &parsed
			}
		}
		if endDateRaw, ok := req.Config["end_date"]; ok {
			if parsed, pErr := tryParseTime(endDateRaw); pErr == nil {
				schedule.EventEndTime = &parsed
			}
		}
	}

	// Also sync event times from root-level StartDate/EndDate when they're
	// updated directly (not via config) for calendar events.
	if schedule.IsCalendarEvent {
		if req.StartDate != nil && schedule.EventStartTime == nil {
			schedule.EventStartTime = req.StartDate
			schedule.NextRunAt = req.StartDate
		}
		if req.EndDate != nil && schedule.EventEndTime == nil {
			schedule.EventEndTime = req.EndDate
		}
	}

	// Recalculate next run if cron or timezone changed
	if cronChanged || timezoneChanged {
		nextRunAt, err := s.calculateNextRun(schedule.CronExpression, schedule.Timezone, time.Now())
		if err != nil {
			return nil, fmt.Errorf("invalid cron expression: %w", err)
		}
		schedule.NextRunAt = nextRunAt

		// Update cron job registration
		if schedule.IsActive && schedule.Status == scheduling.StatusActive {
			if err := s.cronScheduler.UpdateJob(schedule.ID, schedule.CronExpression, schedule.Timezone); err != nil {
				return nil, fmt.Errorf("failed to update cron job: %w", err)
			}
		}
	}

	schedule.UpdatedBy = &req.UpdatedBy

	// Persist changes with optimistic locking
	if err := s.tenantScheduleRepo.UpdateWithOptimisticLock(ctx, schedule); err != nil {
		return nil, err
	}

	// Publish ScheduleUpdated event
	event := ScheduleUpdatedEvent{
		ScheduleID:     schedule.ID,
		TenantID:       schedule.TenantID,
		CronExpression: schedule.CronExpression,
		NextRunAt:      schedule.NextRunAt,
		UpdatedAt:      time.Now().UTC(),
		UpdatedBy:      req.UpdatedBy,
	}

	if err := s.eventPublisher.Publish(ctx, event); err != nil {
		_ = err // Log but don't fail
	}

	return schedule, nil
}

// PauseSchedule pauses a schedule and stops its cron job
func (s *UniversalSchedulerService) PauseSchedule(ctx context.Context, scheduleID, tenantID, updatedBy domain.ID) error {
	// Retrieve schedule with tenant isolation
	schedule, err := s.tenantScheduleRepo.FindByIDAndTenant(ctx, scheduleID, tenantID)
	if err != nil {
		return err
	}

	// Pause the schedule (domain logic)
	if err := schedule.Pause(updatedBy); err != nil {
		return err
	}

	// Persist changes
	if err := s.tenantScheduleRepo.UpdateWithOptimisticLock(ctx, schedule); err != nil {
		return err
	}

	// Unregister from cron scheduler
	if s.cronScheduler.IsRegistered(schedule.ID) {
		if err := s.cronScheduler.UnregisterJob(schedule.ID); err != nil {
			// Log error but schedule is already paused in DB
			_ = err
		}
	}

	// Publish SchedulePaused event
	event := SchedulePausedEvent{
		ScheduleID: schedule.ID,
		TenantID:   schedule.TenantID,
		PausedAt:   time.Now().UTC(),
		PausedBy:   updatedBy,
	}

	if err := s.eventPublisher.Publish(ctx, event); err != nil {
		_ = err
	}

	return nil
}

// ResumeSchedule resumes a paused schedule and restarts its cron job
func (s *UniversalSchedulerService) ResumeSchedule(ctx context.Context, scheduleID, tenantID, updatedBy domain.ID) error {
	// Retrieve schedule with tenant isolation
	schedule, err := s.tenantScheduleRepo.FindByIDAndTenant(ctx, scheduleID, tenantID)
	if err != nil {
		return err
	}

	// Resume the schedule (domain logic)
	if err := schedule.Resume(updatedBy); err != nil {
		return err
	}

	// Recalculate next run time
	nextRunAt, err := s.calculateNextRun(schedule.CronExpression, schedule.Timezone, time.Now())
	if err != nil {
		return fmt.Errorf("invalid cron expression: %w", err)
	}
	schedule.NextRunAt = nextRunAt

	// Persist changes
	if err := s.tenantScheduleRepo.UpdateWithOptimisticLock(ctx, schedule); err != nil {
		return err
	}

	// Re-register with cron scheduler
	if err := s.cronScheduler.RegisterJob(schedule.ID, schedule.CronExpression, schedule.Timezone); err != nil {
		// Rollback: pause the schedule again
		_ = schedule.Pause(updatedBy)
		_ = s.tenantScheduleRepo.UpdateWithOptimisticLock(ctx, schedule)
		return fmt.Errorf("failed to register cron job: %w", err)
	}

	// Publish ScheduleResumed event
	event := ScheduleResumedEvent{
		ScheduleID: schedule.ID,
		TenantID:   schedule.TenantID,
		NextRunAt:  schedule.NextRunAt,
		ResumedAt:  time.Now().UTC(),
		ResumedBy:  updatedBy,
	}

	if err := s.eventPublisher.Publish(ctx, event); err != nil {
		_ = err
	}

	return nil
}

// DeleteSchedule deletes a schedule and unregisters its cron job
func (s *UniversalSchedulerService) DeleteSchedule(ctx context.Context, scheduleID, tenantID, deletedBy domain.ID) error {
	// Retrieve schedule with tenant isolation
	schedule, err := s.tenantScheduleRepo.FindByIDAndTenant(ctx, scheduleID, tenantID)
	if err != nil {
		return err
	}

	// Soft delete the schedule
	if err := s.tenantScheduleRepo.SoftDelete(ctx, scheduleID, deletedBy); err != nil {
		return err
	}

	// Unregister from cron scheduler
	if s.cronScheduler.IsRegistered(schedule.ID) {
		if err := s.cronScheduler.UnregisterJob(schedule.ID); err != nil {
			// Log error but schedule is already deleted in DB
			_ = err
		}
	}

	// Publish ScheduleDeleted event
	event := ScheduleDeletedEvent{
		ScheduleID: schedule.ID,
		TenantID:   schedule.TenantID,
		DeletedAt:  time.Now().UTC(),
		DeletedBy:  deletedBy,
	}

	if err := s.eventPublisher.Publish(ctx, event); err != nil {
		_ = err
	}

	return nil
}

// ============================================================================
// Query Operations
// ============================================================================

// GetSchedule retrieves a schedule by ID with tenant isolation
func (s *UniversalSchedulerService) GetSchedule(ctx context.Context, scheduleID, tenantID domain.ID) (*scheduling.TenantSchedule, error) {
	return s.tenantScheduleRepo.FindByIDAndTenant(ctx, scheduleID, tenantID)
}

// ListSchedules retrieves schedules for a tenant with optional filtering
func (s *UniversalSchedulerService) ListSchedules(ctx context.Context, tenantID domain.ID, filter *scheduling.TenantScheduleFilter) ([]*scheduling.TenantSchedule, error) {
	// Ensure tenant ID is set in filter for security
	if filter == nil {
		filter = scheduling.NewTenantScheduleFilter(tenantID)
	} else {
		filter.TenantID = &tenantID
	}

	return s.tenantScheduleRepo.FindAll(ctx, filter)
}

// CountSchedules returns the count of schedules matching the filter
func (s *UniversalSchedulerService) CountSchedules(ctx context.Context, tenantID domain.ID, filter *scheduling.TenantScheduleFilter) (int64, error) {
	// Ensure tenant ID is set in filter for security
	if filter == nil {
		filter = scheduling.NewTenantScheduleFilter(tenantID)
	} else {
		filter.TenantID = &tenantID
	}

	return s.tenantScheduleRepo.Count(ctx, filter)
}

// GetScheduleDefinition retrieves a schedule definition by ID
func (s *UniversalSchedulerService) GetScheduleDefinition(ctx context.Context, definitionID domain.ID) (*scheduling.ScheduleDefinition, error) {
	return s.scheduleDefRepo.FindByID(ctx, definitionID)
}

// ListScheduleDefinitions retrieves all available schedule definitions
func (s *UniversalSchedulerService) ListScheduleDefinitions(ctx context.Context, filter *scheduling.ScheduleDefinitionFilter) ([]*scheduling.ScheduleDefinition, error) {
	// Only return active definitions by default
	if filter == nil {
		filter = scheduling.NewScheduleDefinitionFilter()
		isActive := true
		filter.IsActive = &isActive
	}

	return s.scheduleDefRepo.FindAll(ctx, filter)
}

// ============================================================================
// Helper Methods
// ============================================================================

// calculateNextRun calculates the next run time based on cron expression.
// Supports both 5-field (standard) and 6-field (with seconds) cron formats,
// and respects the provided timezone for schedule evaluation.
func (s *UniversalSchedulerService) calculateNextRun(cronExpression, timezone string, fromTime time.Time) (*time.Time, error) {
	// Delegate to the shared domain helper so the River schedule dispatcher and this
	// service derive next_run_at identically (single cron parser + tz semantics).
	return scheduling.NextRunAt(cronExpression, timezone, fromTime)
}

// ============================================================================
// Calendar Event Methods
// ============================================================================

// CalendarEventView represents a calendar event for display in the UI
type CalendarEventView struct {
	ID                   domain.ID                `json:"id"`
	TenantID             domain.ID                `json:"tenant_id"`
	OccurrenceType       string                   `json:"occurrence_type"` // one_time or recurring
	IsCalendarEvent      bool                     `json:"is_calendar_event"`
	CalendarEventType    string                   `json:"calendar_event_type,omitempty"`
	Name                 string                   `json:"name"`
	EventTitle           string                   `json:"event_title,omitempty"`
	EventDescription     string                   `json:"event_description,omitempty"`
	EventLocation        string                   `json:"event_location,omitempty"`
	EventStartTime       *time.Time               `json:"event_start_time,omitempty"`
	EventEndTime         *time.Time               `json:"event_end_time,omitempty"`
	IsAllDay             bool                     `json:"is_all_day"`
	EventReminderMinutes int                      `json:"event_reminder_minutes"`
	EventAttendees       []map[string]interface{} `json:"event_attendees,omitempty"`
	NextRunAt            *time.Time               `json:"next_run_at,omitempty"` // For recurring events
	Status               string                   `json:"status"`
	IsActive             bool                     `json:"is_active"`
	CreatedAt            time.Time                `json:"created_at"`
}

// GetCalendarEvents retrieves all calendar events (one-time and recurring) for a date range
func (s *UniversalSchedulerService) GetCalendarEvents(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) ([]*CalendarEventView, error) {
	// Retrieve events from repository
	schedules, err := s.tenantScheduleRepo.FindCalendarEventsByDateRange(ctx, tenantID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get calendar events: %w", err)
	}

	// Convert to view models
	events := make([]*CalendarEventView, 0, len(schedules))
	for _, schedule := range schedules {
		event := &CalendarEventView{
			ID:                   schedule.ID,
			TenantID:             schedule.TenantID,
			OccurrenceType:       string(schedule.OccurrenceType),
			IsCalendarEvent:      schedule.IsCalendarEvent,
			CalendarEventType:    schedule.CalendarEventType,
			Name:                 schedule.Name,
			EventTitle:           schedule.EventTitle,
			EventDescription:     schedule.EventDescription,
			EventLocation:        schedule.EventLocation,
			EventStartTime:       schedule.EventStartTime,
			EventEndTime:         schedule.EventEndTime,
			IsAllDay:             schedule.IsAllDay,
			EventReminderMinutes: schedule.EventReminderMinutes,
			NextRunAt:            schedule.NextRunAt,
			Status:               string(schedule.Status),
			IsActive:             schedule.IsActive,
			CreatedAt:            time.Time(schedule.CreatedAt),
		}

		// Parse attendees if available
		if len(schedule.EventAttendees) > 0 {
			attendees, err := schedule.GetEventAttendees()
			if err == nil {
				event.EventAttendees = attendees
			}
		}

		events = append(events, event)
	}

	return events, nil
}

// GetUpcomingEvents retrieves the next N upcoming one-time events
func (s *UniversalSchedulerService) GetUpcomingEvents(ctx context.Context, tenantID domain.ID, limit int) ([]*CalendarEventView, error) {
	// Get events from now until far future (1 year)
	startDate := time.Now().UTC()
	endDate := startDate.AddDate(1, 0, 0) // 1 year from now

	schedules, err := s.tenantScheduleRepo.FindOneTimeEventsByDateRange(ctx, tenantID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get upcoming events: %w", err)
	}

	// Apply limit
	if limit > 0 && len(schedules) > limit {
		schedules = schedules[:limit]
	}

	// Convert to view models
	events := make([]*CalendarEventView, 0, len(schedules))
	for _, schedule := range schedules {
		event := &CalendarEventView{
			ID:                   schedule.ID,
			TenantID:             schedule.TenantID,
			OccurrenceType:       string(schedule.OccurrenceType),
			IsCalendarEvent:      schedule.IsCalendarEvent,
			CalendarEventType:    schedule.CalendarEventType,
			Name:                 schedule.Name,
			EventTitle:           schedule.EventTitle,
			EventDescription:     schedule.EventDescription,
			EventLocation:        schedule.EventLocation,
			EventStartTime:       schedule.EventStartTime,
			EventEndTime:         schedule.EventEndTime,
			IsAllDay:             schedule.IsAllDay,
			EventReminderMinutes: schedule.EventReminderMinutes,
			Status:               string(schedule.Status),
			IsActive:             schedule.IsActive,
			CreatedAt:            time.Time(schedule.CreatedAt),
		}

		// Parse attendees
		if len(schedule.EventAttendees) > 0 {
			attendees, err := schedule.GetEventAttendees()
			if err == nil {
				event.EventAttendees = attendees
			}
		}

		events = append(events, event)
	}

	return events, nil
}

// CreateOneTimeCalendarEvent creates a one-time calendar event
func (s *UniversalSchedulerService) CreateOneTimeCalendarEvent(ctx context.Context, req CreateScheduleRequest) (*scheduling.TenantSchedule, error) {
	// Force occurrence_type to one_time
	req.OccurrenceType = scheduling.OccurrenceTypeOneTime
	req.IsCalendarEvent = true

	// Validate that event_start_time is provided
	if req.EventStartTime == nil {
		return nil, domain.NewDomainError("invalid_request", "event_start_time is required for one-time events")
	}

	// Clear cron_expression for one-time events (not needed)
	req.CronExpression = ""

	return s.CreateSchedule(ctx, req)
}

// CreateRecurringSchedule creates a recurring schedule
func (s *UniversalSchedulerService) CreateRecurringSchedule(ctx context.Context, req CreateScheduleRequest) (*scheduling.TenantSchedule, error) {
	// Force occurrence_type to recurring
	req.OccurrenceType = scheduling.OccurrenceTypeRecurring

	// Validate that cron_expression is provided
	if req.CronExpression == "" {
		return nil, domain.NewDomainError("invalid_request", "cron_expression is required for recurring schedules")
	}

	return s.CreateSchedule(ctx, req)
}

// ============================================================================
// Monitoring & Debug Methods
// ============================================================================

// CronStatusInfo contains information about the cron scheduler status
type CronStatusInfo struct {
	RegisteredJobsCount int                 `json:"registered_jobs_count"`
	IsHealthy           bool                `json:"is_healthy"`
	HealthError         string              `json:"health_error,omitempty"`
	RegisteredJobs      []RegisteredJobInfo `json:"registered_jobs"`
}

// RegisteredJobInfo contains information about a single registered job
type RegisteredJobInfo struct {
	ScheduleID string     `json:"schedule_id"`
	NextRunAt  *time.Time `json:"next_run_at,omitempty"`
	IsActive   bool       `json:"is_active"`
}

// GetCronStatus returns the current scheduler status. The in-process cron engine was
// retired (River dispatcher-sweep is the only engine), so this reports the DB-backed
// state the dispatcher actually acts on: active schedules that have a next_run_at.
// Calendar events (is_calendar_event) and rows without a next_run_at are excluded —
// they are not dispatcher jobs, so listing them here would misrepresent "what will
// run". The response shape is kept for the existing /schedules/debug/cron-status endpoint.
func (s *UniversalSchedulerService) GetCronStatus(ctx context.Context) (*CronStatusInfo, error) {
	active, err := s.tenantScheduleRepo.FindAllActive(ctx)
	if err != nil {
		return &CronStatusInfo{IsHealthy: false, HealthError: err.Error(), RegisteredJobs: []RegisteredJobInfo{}}, nil
	}
	jobs := make([]RegisteredJobInfo, 0, len(active))
	for _, sch := range active {
		if sch.IsCalendarEvent || sch.NextRunAt == nil {
			continue // calendar entries + un-scheduled rows are not dispatcher jobs
		}
		jobs = append(jobs, RegisteredJobInfo{
			ScheduleID: sch.ID.String(),
			NextRunAt:  sch.NextRunAt,
			IsActive:   true,
		})
	}
	return &CronStatusInfo{
		RegisteredJobsCount: len(jobs),
		IsHealthy:           true,
		RegisteredJobs:      jobs,
	}, nil
}

// ============================================================================
// Domain Events
// ============================================================================

// ScheduleCreatedEvent is published when a schedule is created
type ScheduleCreatedEvent struct {
	ScheduleID     domain.ID
	TenantID       domain.ID
	DefinitionID   domain.ID
	ScheduleType   string
	CronExpression string
	NextRunAt      *time.Time
	CreatedAt      time.Time
	CreatedBy      domain.ID
}

// ScheduleUpdatedEvent is published when a schedule is updated
type ScheduleUpdatedEvent struct {
	ScheduleID     domain.ID
	TenantID       domain.ID
	CronExpression string
	NextRunAt      *time.Time
	UpdatedAt      time.Time
	UpdatedBy      domain.ID
}

// SchedulePausedEvent is published when a schedule is paused
type SchedulePausedEvent struct {
	ScheduleID domain.ID
	TenantID   domain.ID
	PausedAt   time.Time
	PausedBy   domain.ID
}

// ScheduleResumedEvent is published when a schedule is resumed
type ScheduleResumedEvent struct {
	ScheduleID domain.ID
	TenantID   domain.ID
	NextRunAt  *time.Time
	ResumedAt  time.Time
	ResumedBy  domain.ID
}

// ScheduleDeletedEvent is published when a schedule is deleted
type ScheduleDeletedEvent struct {
	ScheduleID domain.ID
	TenantID   domain.ID
	DeletedAt  time.Time
	DeletedBy  domain.ID
}

// tryParseTime attempts to parse a time value from various representations
// (string in RFC3339/ISO8601, or already a time.Time).
func tryParseTime(v interface{}) (time.Time, error) {
	switch val := v.(type) {
	case time.Time:
		return val, nil
	case string:
		for _, layout := range []string{
			time.RFC3339,
			time.RFC3339Nano,
			"2006-01-02T15:04:05Z",
			"2006-01-02T15:04:05.000Z",
			"2006-01-02",
		} {
			if t, err := time.Parse(layout, val); err == nil {
				return t, nil
			}
		}
		return time.Time{}, fmt.Errorf("unsupported time format: %s", val)
	default:
		return time.Time{}, fmt.Errorf("unsupported time type: %T", v)
	}
}
