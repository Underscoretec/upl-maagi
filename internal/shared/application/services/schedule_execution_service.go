package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
)

// ScheduleExecutionService manages schedule execution tracking and lifecycle
type ScheduleExecutionService struct {
	executionRepo      scheduling.ScheduleExecutionRepository
	tenantScheduleRepo scheduling.TenantScheduleRepository
	eventPublisher     EventPublisher
}

// NewScheduleExecutionService creates a new schedule execution service
func NewScheduleExecutionService(
	executionRepo scheduling.ScheduleExecutionRepository,
	tenantScheduleRepo scheduling.TenantScheduleRepository,
	eventPublisher EventPublisher,
) *ScheduleExecutionService {
	return &ScheduleExecutionService{
		executionRepo:      executionRepo,
		tenantScheduleRepo: tenantScheduleRepo,
		eventPublisher:     eventPublisher,
	}
}

// ============================================================================
// Execution Lifecycle Operations
// ============================================================================

// StartExecutionRequest contains parameters for starting a new execution
type StartExecutionRequest struct {
	ScheduleID domain.ID
	EventID    *domain.ID
	EventType  string
}

// StartExecution creates a new execution record and updates the schedule
func (s *ScheduleExecutionService) StartExecution(ctx context.Context, req StartExecutionRequest) (*scheduling.ScheduleExecution, error) {
	// Retrieve the schedule
	schedule, err := s.tenantScheduleRepo.FindByID(ctx, req.ScheduleID)
	if err != nil {
		return nil, fmt.Errorf("schedule not found: %w", err)
	}

	// Check if schedule can run
	if !schedule.CanRun() {
		return nil, domain.NewDomainError("schedule_cannot_run", "Schedule is not eligible to run")
	}

	// Create execution record
	execution := scheduling.NewScheduleExecution(
		req.ScheduleID,
		req.EventID,
		req.EventType,
	)

	// Persist execution
	if err := s.executionRepo.Create(ctx, execution); err != nil {
		return nil, fmt.Errorf("failed to create execution: %w", err)
	}

	// Update schedule execution counter
	schedule.RecordExecution()
	if err := s.tenantScheduleRepo.Update(ctx, schedule); err != nil {
		// Log error but don't fail - execution is already created
		_ = err
	}

	// Publish ExecutionStarted event
	event := ExecutionStartedEvent{
		ExecutionID: execution.ID,
		ScheduleID:  req.ScheduleID,
		TenantID:    schedule.TenantID,
		EventID:     req.EventID,
		EventType:   req.EventType,
		StartedAt:   execution.ExecutedAt,
	}

	if err := s.eventPublisher.Publish(ctx, event); err != nil {
		_ = err // Log but don't fail
	}

	return execution, nil
}

// StartProcessing marks an execution as processing
func (s *ScheduleExecutionService) StartProcessing(ctx context.Context, executionID domain.ID) error {
	execution, err := s.executionRepo.FindByID(ctx, executionID)
	if err != nil {
		return err
	}

	if err := execution.StartProcessing(); err != nil {
		return err
	}

	return s.executionRepo.Update(ctx, execution)
}

// UpdateProgressRequest contains parameters for updating execution progress
type UpdateProgressRequest struct {
	ExecutionID     domain.ID
	ItemsProcessed  int
	ItemsSuccessful int
	ItemsFailed     int
	Errors          []scheduling.ExecutionError
}

// UpdateProgress updates the progress of a running execution
func (s *ScheduleExecutionService) UpdateProgress(ctx context.Context, req UpdateProgressRequest) error {
	execution, err := s.executionRepo.FindByID(ctx, req.ExecutionID)
	if err != nil {
		return err
	}

	// Update progress counters
	if err := execution.UpdateProgress(req.ItemsProcessed, req.ItemsSuccessful, req.ItemsFailed); err != nil {
		return err
	}

	// Add errors if provided
	for _, execError := range req.Errors {
		if err := execution.AddError(execError); err != nil {
			// Log error but continue
			_ = err
		}
	}

	// Persist changes
	if err := s.executionRepo.Update(ctx, execution); err != nil {
		return err
	}

	// Publish ExecutionProgressUpdated event for real-time updates
	event := ExecutionProgressUpdatedEvent{
		ExecutionID:     execution.ID,
		ScheduleID:      execution.TenantScheduleID,
		ItemsProcessed:  execution.ItemsProcessed,
		ItemsSuccessful: execution.ItemsSuccessful,
		ItemsFailed:     execution.ItemsFailed,
		ProgressPercent: execution.GetProgress(req.ItemsProcessed), // Assume total is current processed
		UpdatedAt:       time.Now().UTC(),
	}

	if err := s.eventPublisher.Publish(ctx, event); err != nil {
		_ = err
	}

	return nil
}

// CompleteExecutionRequest contains parameters for completing an execution
type CompleteExecutionRequest struct {
	ExecutionID domain.ID
	NextRunAt   *time.Time
}

// CompleteExecution marks an execution as completed successfully
func (s *ScheduleExecutionService) CompleteExecution(ctx context.Context, req CompleteExecutionRequest) error {
	execution, err := s.executionRepo.FindByID(ctx, req.ExecutionID)
	if err != nil {
		return err
	}

	// Mark execution as complete
	if err := execution.Complete(); err != nil {
		return err
	}

	// Persist execution changes
	if err := s.executionRepo.Update(ctx, execution); err != nil {
		return err
	}

	// Update schedule with success
	schedule, err := s.tenantScheduleRepo.FindByID(ctx, execution.TenantScheduleID)
	if err != nil {
		return fmt.Errorf("failed to find schedule: %w", err)
	}

	schedule.RecordSuccess(req.NextRunAt)

	// Use optimistic locking for concurrent safety
	if err := s.tenantScheduleRepo.UpdateWithOptimisticLock(ctx, schedule); err != nil {
		return fmt.Errorf("failed to update schedule: %w", err)
	}

	// Publish ExecutionCompleted event
	event := ExecutionCompletedEvent{
		ExecutionID:     execution.ID,
		ScheduleID:      execution.TenantScheduleID,
		TenantID:        schedule.TenantID,
		ItemsProcessed:  execution.ItemsProcessed,
		ItemsSuccessful: execution.ItemsSuccessful,
		ItemsFailed:     execution.ItemsFailed,
		DurationMs:      execution.GetDuration(),
		SuccessRate:     execution.GetSuccessRate(),
		CompletedAt:     time.Now().UTC(),
		NextRunAt:       req.NextRunAt,
	}

	if err := s.eventPublisher.Publish(ctx, event); err != nil {
		_ = err
	}

	return nil
}

// FailExecutionRequest contains parameters for failing an execution
type FailExecutionRequest struct {
	ExecutionID  domain.ID
	ErrorMessage string
	Errors       []scheduling.ExecutionError
	NextRunAt    *time.Time
	Retryable    bool
}

// FailExecution marks an execution as failed
func (s *ScheduleExecutionService) FailExecution(ctx context.Context, req FailExecutionRequest) error {
	execution, err := s.executionRepo.FindByID(ctx, req.ExecutionID)
	if err != nil {
		return err
	}

	// Add errors if provided
	for _, execError := range req.Errors {
		if err := execution.AddError(execError); err != nil {
			_ = err // Log but continue
		}
	}

	// Mark execution as failed
	if err := execution.Fail(req.ErrorMessage); err != nil {
		return err
	}

	// Persist execution changes
	if err := s.executionRepo.Update(ctx, execution); err != nil {
		return err
	}

	// Update schedule with failure
	schedule, err := s.tenantScheduleRepo.FindByID(ctx, execution.TenantScheduleID)
	if err != nil {
		return fmt.Errorf("failed to find schedule: %w", err)
	}

	schedule.RecordFailure(req.ErrorMessage, req.NextRunAt)

	// Use optimistic locking for concurrent safety
	if err := s.tenantScheduleRepo.UpdateWithOptimisticLock(ctx, schedule); err != nil {
		return fmt.Errorf("failed to update schedule: %w", err)
	}

	// Publish ExecutionFailed event
	event := ExecutionFailedEvent{
		ExecutionID:         execution.ID,
		ScheduleID:          execution.TenantScheduleID,
		TenantID:            schedule.TenantID,
		ErrorMessage:        req.ErrorMessage,
		ItemsProcessed:      execution.ItemsProcessed,
		ItemsFailed:         execution.ItemsFailed,
		DurationMs:          execution.GetDuration(),
		ConsecutiveFailures: schedule.ConsecutiveFailures,
		AutoPaused:          schedule.Status == scheduling.StatusPaused,
		FailedAt:            time.Now().UTC(),
		Retryable:           req.Retryable,
	}

	if err := s.eventPublisher.Publish(ctx, event); err != nil {
		_ = err
	}

	return nil
}

// ============================================================================
// Query Operations
// ============================================================================

// GetExecution retrieves an execution by ID
func (s *ScheduleExecutionService) GetExecution(ctx context.Context, executionID domain.ID) (*scheduling.ScheduleExecution, error) {
	return s.executionRepo.FindByID(ctx, executionID)
}

// ListExecutions retrieves executions for a schedule with optional filtering
func (s *ScheduleExecutionService) ListExecutions(ctx context.Context, scheduleID domain.ID, filter *scheduling.ScheduleExecutionFilter) ([]*scheduling.ScheduleExecution, error) {
	// Ensure schedule ID is set in filter
	if filter == nil {
		filter = scheduling.NewScheduleExecutionFilter(scheduleID)
	} else {
		filter.TenantScheduleID = &scheduleID
	}

	return s.executionRepo.FindByScheduleID(ctx, scheduleID, filter)
}

// GetLatestExecution retrieves the most recent execution for a schedule
func (s *ScheduleExecutionService) GetLatestExecution(ctx context.Context, scheduleID domain.ID) (*scheduling.ScheduleExecution, error) {
	return s.executionRepo.FindLatestByScheduleID(ctx, scheduleID)
}

// GetExecutionStatistics retrieves execution statistics for a schedule
func (s *ScheduleExecutionService) GetExecutionStatistics(ctx context.Context, scheduleID domain.ID) (*scheduling.ExecutionStatistics, error) {
	return s.executionRepo.GetStatisticsByScheduleID(ctx, scheduleID)
}

// CountExecutions returns the count of executions matching the filter
func (s *ScheduleExecutionService) CountExecutions(ctx context.Context, filter *scheduling.ScheduleExecutionFilter) (int64, error) {
	return s.executionRepo.Count(ctx, filter)
}

// ============================================================================
// Maintenance Operations
// ============================================================================

// CleanupOldExecutionsRequest contains parameters for cleanup
type CleanupOldExecutionsRequest struct {
	RetentionDays int
}

// CleanupOldExecutions deletes execution records older than the retention period
func (s *ScheduleExecutionService) CleanupOldExecutions(ctx context.Context, req CleanupOldExecutionsRequest) (int64, error) {
	if req.RetentionDays <= 0 {
		return 0, domain.NewDomainError("invalid_retention", "Retention days must be positive")
	}

	beforeDate := time.Now().AddDate(0, 0, -req.RetentionDays)
	deletedCount, err := s.executionRepo.DeleteOlderThan(ctx, beforeDate)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup old executions: %w", err)
	}

	// Publish ExecutionsCleanedUp event
	event := ExecutionsCleanedUpEvent{
		DeletedCount:  deletedCount,
		BeforeDate:    beforeDate,
		RetentionDays: req.RetentionDays,
		CleanedUpAt:   time.Now().UTC(),
	}

	if err := s.eventPublisher.Publish(ctx, event); err != nil {
		_ = err
	}

	return deletedCount, nil
}

// ============================================================================
// Batch Operations
// ============================================================================

// IncrementItemProcessed increments the processed counter for an execution
func (s *ScheduleExecutionService) IncrementItemProcessed(ctx context.Context, executionID domain.ID) error {
	execution, err := s.executionRepo.FindByID(ctx, executionID)
	if err != nil {
		return err
	}

	execution.IncrementProcessed()
	return s.executionRepo.Update(ctx, execution)
}

// IncrementItemSuccessful increments both processed and successful counters
func (s *ScheduleExecutionService) IncrementItemSuccessful(ctx context.Context, executionID domain.ID) error {
	execution, err := s.executionRepo.FindByID(ctx, executionID)
	if err != nil {
		return err
	}

	execution.IncrementSuccessful()
	return s.executionRepo.Update(ctx, execution)
}

// IncrementItemFailed increments both processed and failed counters
func (s *ScheduleExecutionService) IncrementItemFailed(ctx context.Context, executionID domain.ID, execError *scheduling.ExecutionError) error {
	execution, err := s.executionRepo.FindByID(ctx, executionID)
	if err != nil {
		return err
	}

	execution.IncrementFailed()

	// Add error details if provided
	if execError != nil {
		if err := execution.AddError(*execError); err != nil {
			_ = err // Log but continue
		}
	}

	return s.executionRepo.Update(ctx, execution)
}

// ============================================================================
// Domain Events
// ============================================================================

// ExecutionStartedEvent is published when an execution starts
type ExecutionStartedEvent struct {
	ExecutionID domain.ID
	ScheduleID  domain.ID
	TenantID    domain.ID
	EventID     *domain.ID
	EventType   string
	StartedAt   time.Time
}

// ExecutionProgressUpdatedEvent is published when execution progress is updated
type ExecutionProgressUpdatedEvent struct {
	ExecutionID     domain.ID
	ScheduleID      domain.ID
	ItemsProcessed  int
	ItemsSuccessful int
	ItemsFailed     int
	ProgressPercent float64
	UpdatedAt       time.Time
}

// ExecutionCompletedEvent is published when an execution completes successfully
type ExecutionCompletedEvent struct {
	ExecutionID     domain.ID
	ScheduleID      domain.ID
	TenantID        domain.ID
	ItemsProcessed  int
	ItemsSuccessful int
	ItemsFailed     int
	DurationMs      int
	SuccessRate     float64
	CompletedAt     time.Time
	NextRunAt       *time.Time
}

// ExecutionFailedEvent is published when an execution fails
type ExecutionFailedEvent struct {
	ExecutionID         domain.ID
	ScheduleID          domain.ID
	TenantID            domain.ID
	ErrorMessage        string
	ItemsProcessed      int
	ItemsFailed         int
	DurationMs          int
	ConsecutiveFailures int
	AutoPaused          bool
	FailedAt            time.Time
	Retryable           bool
}

// ExecutionsCleanedUpEvent is published when old executions are cleaned up
type ExecutionsCleanedUpEvent struct {
	DeletedCount  int64
	BeforeDate    time.Time
	RetentionDays int
	CleanedUpAt   time.Time
}
