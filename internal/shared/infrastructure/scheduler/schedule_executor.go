package scheduler

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
)

// ScheduleExecutorImpl implements the ScheduleExecutor interface
type ScheduleExecutorImpl struct {
	tenantScheduleRepo scheduling.TenantScheduleRepository
	executionRepo      scheduling.ScheduleExecutionRepository
	scheduleDefRepo    scheduling.ScheduleDefinitionRepository
	eventPublisher     EventPublisher

	// Optional per-schedule-type action handlers to execute work directly
	actionHandlers map[string]ScheduleActionHandler
}

// EventPublisher defines the interface for publishing events
type EventPublisher interface {
	Publish(ctx context.Context, event interface{}) error
}

// NewScheduleExecutor creates a new schedule executor
func NewScheduleExecutor(
	tenantScheduleRepo scheduling.TenantScheduleRepository,
	executionRepo scheduling.ScheduleExecutionRepository,
	scheduleDefRepo scheduling.ScheduleDefinitionRepository,
	eventPublisher EventPublisher,
) *ScheduleExecutorImpl {
	return &ScheduleExecutorImpl{
		tenantScheduleRepo: tenantScheduleRepo,
		executionRepo:      executionRepo,
		scheduleDefRepo:    scheduleDefRepo,
		eventPublisher:     eventPublisher,
		actionHandlers:     make(map[string]ScheduleActionHandler),
	}
}

// ScheduleActionHandler handles a specific schedule type by performing the
// scheduled work directly (e.g., generating documents) when the cron triggers.
// Returning nil indicates success; a non-nil error will be recorded as a failure.
type ScheduleActionHandler interface {
	Handle(ctx context.Context, schedule *scheduling.TenantSchedule, definition *scheduling.ScheduleDefinition, execution *scheduling.ScheduleExecution) error
}

// RegisterActionHandler registers a handler for a given schedule type.
func (e *ScheduleExecutorImpl) RegisterActionHandler(scheduleType string, handler ScheduleActionHandler) {
	if e.actionHandlers == nil {
		e.actionHandlers = make(map[string]ScheduleActionHandler)
	}
	e.actionHandlers[scheduleType] = handler
}

// ExecuteSchedule triggers the execution of a schedule
// This is called by the cron scheduler when a schedule's cron expression matches
func (e *ScheduleExecutorImpl) ExecuteSchedule(scheduleID domain.ID) error {
	// The tenant schedule repo resolves the tenant itself (cross-tenant load for
	// this trusted background trigger, then tenant-scoped writes keyed off the
	// loaded schedule's tenant), so no ambient system context is needed here.
	return e.executeScheduleInner(context.Background(), scheduleID)
}

func (e *ScheduleExecutorImpl) executeScheduleInner(ctx context.Context, scheduleID domain.ID) error {
	// Retrieve the schedule
	schedule, err := e.tenantScheduleRepo.FindByID(ctx, scheduleID)
	if err != nil {
		return fmt.Errorf("failed to find schedule %s: %w", scheduleID, err)
	}

	// Verify schedule can run
	if !schedule.CanRun() {
		// Schedule might have been paused or completed since cron was registered
		// This is not an error - just skip execution
		return nil
	}

	// Get schedule definition for event details
	definition, err := e.scheduleDefRepo.FindByID(ctx, schedule.ScheduleDefinitionID)
	if err != nil {
		return fmt.Errorf("failed to find schedule definition: %w", err)
	}

	// Create execution record
	execution := scheduling.NewScheduleExecution(
		scheduleID,
		nil, // EventID will be set by the event handler
		definition.EventType,
	)

	if err := e.executionRepo.Create(ctx, execution); err != nil {
		return fmt.Errorf("failed to create execution record: %w", err)
	}

	// Update schedule execution counter
	schedule.RecordExecution()
	if err := e.tenantScheduleRepo.Update(ctx, schedule); err != nil {
		// Log error but don't fail - execution record is already created
		_ = err
	}

	// If a direct action handler is registered for this schedule type,
	// execute it now. We will still publish the event afterwards for
	// backward compatibility with other consumers.
	if handler, ok := e.actionHandlers[definition.ScheduleType]; ok {
		// Mark execution as processing
		_ = execution.StartProcessing()
		_ = e.executionRepo.Update(ctx, execution)

		// Run handler
		if err := handler.Handle(ctx, schedule, definition, execution); err != nil {
			// Failure path
			_ = execution.Fail(err.Error())
			_ = e.executionRepo.Update(ctx, execution)

			// Update schedule with failure (simple backoff: schedule next as-is)
			schedule.RecordFailure(err.Error(), schedule.NextRunAt)
			_ = e.tenantScheduleRepo.Update(ctx, schedule)
		} else {
			// Success path
			_ = execution.Complete()
			_ = e.executionRepo.Update(ctx, execution)

			// For recurring schedules, NextRunAt will be recalculated by cron; keep as-is
			schedule.RecordSuccess(schedule.NextRunAt)
			_ = e.tenantScheduleRepo.Update(ctx, schedule)
		}
	}

	// Publish schedule execution event for other consumers
	event := ScheduleTriggeredEvent{
		ExecutionID:  execution.ID,
		ScheduleID:   schedule.ID,
		TenantID:     schedule.TenantID,
		DefinitionID: schedule.ScheduleDefinitionID,
		ScheduleType: definition.ScheduleType,
		EventType:    definition.EventType,
		EventStream:  definition.EventStream,
		Config:       schedule.Config,
		TriggeredAt:  time.Now().UTC(),
		TriggeredBy:  "cron_scheduler",
	}

	if err := e.eventPublisher.Publish(ctx, event); err != nil {
		// Mark execution as failed if we can't publish the event
		_ = execution.Fail(fmt.Sprintf("Failed to publish event: %v", err))
		_ = e.executionRepo.Update(ctx, execution)
		return fmt.Errorf("failed to publish schedule event: %w", err)
	}

	return nil
}

// ExecuteScheduleNow triggers execution immediately, bypassing eligibility checks (CanRun).
// Intended for admin/test invocations like "run now". It still records execution
// and success/failure like a normal run.
func (e *ScheduleExecutorImpl) ExecuteScheduleNow(scheduleID domain.ID) error {
	return e.executeScheduleNowInner(context.Background(), scheduleID)
}

func (e *ScheduleExecutorImpl) executeScheduleNowInner(ctx context.Context, scheduleID domain.ID) error {
	// Retrieve schedule
	schedule, err := e.tenantScheduleRepo.FindByID(ctx, scheduleID)
	if err != nil {
		return fmt.Errorf("failed to find schedule %s: %w", scheduleID, err)
	}

	// Get definition for event details
	definition, err := e.scheduleDefRepo.FindByID(ctx, schedule.ScheduleDefinitionID)
	if err != nil {
		return fmt.Errorf("failed to find schedule definition: %w", err)
	}

	// Create execution record
	execution := scheduling.NewScheduleExecution(
		scheduleID,
		nil,
		definition.EventType,
	)
	if err := e.executionRepo.Create(ctx, execution); err != nil {
		return fmt.Errorf("failed to create execution record: %w", err)
	}

	// Update schedule execution counter
	schedule.RecordExecution()
	if err := e.tenantScheduleRepo.Update(ctx, schedule); err != nil {
		_ = err
	}

	// Optional direct action handler
	if handler, ok := e.actionHandlers[definition.ScheduleType]; ok {
		_ = execution.StartProcessing()
		_ = e.executionRepo.Update(ctx, execution)

		if err := handler.Handle(ctx, schedule, definition, execution); err != nil {
			_ = execution.Fail(err.Error())
			_ = e.executionRepo.Update(ctx, execution)

			schedule.RecordFailure(err.Error(), schedule.NextRunAt)
			_ = e.tenantScheduleRepo.Update(ctx, schedule)
		} else {
			_ = execution.Complete()
			_ = e.executionRepo.Update(ctx, execution)

			schedule.RecordSuccess(schedule.NextRunAt)
			_ = e.tenantScheduleRepo.Update(ctx, schedule)
		}
	}

	// Publish schedule execution event
	event := ScheduleTriggeredEvent{
		ExecutionID:  execution.ID,
		ScheduleID:   schedule.ID,
		TenantID:     schedule.TenantID,
		DefinitionID: schedule.ScheduleDefinitionID,
		ScheduleType: definition.ScheduleType,
		EventType:    definition.EventType,
		EventStream:  definition.EventStream,
		Config:       schedule.Config,
		TriggeredAt:  time.Now().UTC(),
		TriggeredBy:  "run_now",
	}
	if err := e.eventPublisher.Publish(ctx, event); err != nil {
		_ = execution.Fail(fmt.Sprintf("Failed to publish event: %v", err))
		_ = e.executionRepo.Update(ctx, execution)
		return fmt.Errorf("failed to publish schedule event: %w", err)
	}

	return nil
}

// ExecuteSchedulesNow finds and executes all schedules that are due for execution
// This is useful for catching up on missed executions (e.g., after server restart)
func (e *ScheduleExecutorImpl) ExecuteSchedulesNow(ctx context.Context) (int, error) {
	// Find all schedules due for execution
	schedules, err := e.tenantScheduleRepo.FindActiveSchedulesDueForExecution(ctx, time.Now())
	if err != nil {
		return 0, fmt.Errorf("failed to find due schedules: %w", err)
	}

	executedCount := 0
	for _, schedule := range schedules {
		if err := e.ExecuteSchedule(schedule.ID); err != nil {
			// Log error but continue with other schedules
			_ = err
			continue
		}
		executedCount++
	}

	return executedCount, nil
}

// RecoverMissedExecutions executes schedules that were missed during downtime
// This should be called on application startup
func (e *ScheduleExecutorImpl) RecoverMissedExecutions(ctx context.Context, downtimeSince time.Time) (int, error) {
	// Find all schedules that should have run during downtime
	schedules, err := e.tenantScheduleRepo.FindActiveSchedulesDueForExecution(ctx, time.Now())
	if err != nil {
		return 0, fmt.Errorf("failed to find missed schedules: %w", err)
	}

	recoveredCount := 0
	for _, schedule := range schedules {
		// Only recover if next_run_at is before now and after downtime start
		if schedule.NextRunAt != nil &&
			schedule.NextRunAt.Before(time.Now()) &&
			schedule.NextRunAt.After(downtimeSince) {

			if err := e.ExecuteSchedule(schedule.ID); err != nil {
				_ = err // Log but continue
				continue
			}
			recoveredCount++
		}
	}

	return recoveredCount, nil
}

// ============================================================================
// Domain Events
// ============================================================================

// ScheduleTriggeredEvent is published when a schedule is triggered by the cron scheduler
type ScheduleTriggeredEvent struct {
	ExecutionID  domain.ID
	ScheduleID   domain.ID
	TenantID     domain.ID
	DefinitionID domain.ID
	ScheduleType string
	EventType    string
	EventStream  string
	Config       []byte // JSONB config from the schedule
	TriggeredAt  time.Time
	TriggeredBy  string
}
