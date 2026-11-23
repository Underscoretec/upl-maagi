package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// ---------------------------------------------------------------------------
// Request types
// ---------------------------------------------------------------------------

// CreateRecurringExpenseScheduleRequest carries all data needed to create a new schedule.
type CreateRecurringExpenseScheduleRequest struct {
	Name        string
	Description string
	Category    domain.ExpenseCategory
	BearerType  domain.ExpenseBearerType
	BearerID    *sharedDomain.ID
	PropertyID  *sharedDomain.ID
	VendorID    *sharedDomain.ID
	Amount      sharedDomain.Money
	TaxAmount   *sharedDomain.Money
	Frequency   domain.ExpenseFrequency
	StartDate   time.Time
	EndDate     *time.Time
	AutoApprove bool
	Metadata    sharedDomain.JSONMap
}

// UpdateRecurringExpenseScheduleRequest carries the fields that may be changed on an
// active or paused schedule. Nil pointer fields are treated as "no change".
type UpdateRecurringExpenseScheduleRequest struct {
	Name        *string
	Description *string
	Amount      *sharedDomain.Money
	TaxAmount   *sharedDomain.Money
	EndDate     *time.Time
	AutoApprove *bool
	VendorID    *sharedDomain.ID
	PropertyID  *sharedDomain.ID
	BearerID    *sharedDomain.ID
	Metadata    sharedDomain.JSONMap
}

// PauseRecurringExpenseScheduleRequest carries the reason for a pause transition.
type PauseRecurringExpenseScheduleRequest struct {
	Reason string
}

// CancelRecurringExpenseScheduleRequest carries the reason for a cancellation.
type CancelRecurringExpenseScheduleRequest struct {
	Reason string
}

// ---------------------------------------------------------------------------
// Interface
// ---------------------------------------------------------------------------

// RecurringExpenseScheduleServiceInterface is the mockable surface for the service.
type RecurringExpenseScheduleServiceInterface interface {
	Create(ctx context.Context, req CreateRecurringExpenseScheduleRequest, tenantID, actorID sharedDomain.ID) (*domain.RecurringExpenseSchedule, error)
	Update(ctx context.Context, id sharedDomain.ID, req UpdateRecurringExpenseScheduleRequest, tenantID, actorID sharedDomain.ID) (*domain.RecurringExpenseSchedule, error)
	Delete(ctx context.Context, id, tenantID, actorID sharedDomain.ID) error
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.RecurringExpenseSchedule, error)
	List(ctx context.Context, tenantID sharedDomain.ID, filter domain.RecurringExpenseScheduleFilter, page, limit int) ([]*domain.RecurringExpenseSchedule, int64, error)
	Pause(ctx context.Context, id sharedDomain.ID, req PauseRecurringExpenseScheduleRequest, tenantID, actorID sharedDomain.ID) (*domain.RecurringExpenseSchedule, error)
	Resume(ctx context.Context, id, tenantID, actorID sharedDomain.ID) (*domain.RecurringExpenseSchedule, error)
	Cancel(ctx context.Context, id sharedDomain.ID, req CancelRecurringExpenseScheduleRequest, tenantID, actorID sharedDomain.ID) (*domain.RecurringExpenseSchedule, error)
	GenerateDueExpenses(ctx context.Context, now time.Time) (generated int, failed int, err error)
}

// ---------------------------------------------------------------------------
// Implementation
// ---------------------------------------------------------------------------

// RecurringExpenseScheduleService implements RecurringExpenseScheduleServiceInterface.
type RecurringExpenseScheduleService struct {
	scheduleRepo   domain.RecurringExpenseScheduleRepository
	expenseService ExpenseServiceInterface
	eventBus       sharedDomain.EventBus
	logger         sharedDomain.Logger
	tx             persistence.TxManager
	outboxStore outbox.Writer
}

// NewRecurringExpenseScheduleService creates a new service instance. It depends
// on persistence.TxManager (not a *gorm.DB): schedule creation + outbox emission
// run as a driver-agnostic unit-of-work over ctx-only repositories.
func NewRecurringExpenseScheduleService(
	scheduleRepo domain.RecurringExpenseScheduleRepository,
	expenseService ExpenseServiceInterface,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	tx persistence.TxManager,
	outboxStore outbox.Writer,
) *RecurringExpenseScheduleService {
	return &RecurringExpenseScheduleService{
		scheduleRepo:   scheduleRepo,
		expenseService: expenseService,
		eventBus:       eventBus,
		logger:         logger,
		tx:             tx,
		outboxStore:    outboxStore,
	}
}

// Create validates and persists a new RecurringExpenseSchedule.
// NextGenerationDate is set to StartDate on initial save.
func (s *RecurringExpenseScheduleService) Create(
	ctx context.Context,
	req CreateRecurringExpenseScheduleRequest,
	tenantID, actorID sharedDomain.ID,
) (*domain.RecurringExpenseSchedule, error) {
	s.logger.Info("Creating recurring expense schedule",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "actor_id", Value: actorID},
		sharedDomain.Field{Key: "name", Value: req.Name},
	)

	schedule, err := domain.NewRecurringExpenseSchedule(
		tenantID,
		actorID,
		req.Name,
		req.Description,
		req.Category,
		req.BearerType,
		req.Amount,
		req.Frequency,
		req.StartDate,
	)
	if err != nil {
		return nil, err
	}

	// Apply optional fields.
	schedule.BearerID = req.BearerID
	schedule.PropertyID = req.PropertyID
	schedule.VendorID = req.VendorID
	schedule.TaxAmount = req.TaxAmount
	schedule.EndDate = req.EndDate
	schedule.AutoApprove = req.AutoApprove
	if req.Metadata != nil {
		schedule.Metadata = req.Metadata
	}

	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(txCtx context.Context) error {
		if err := s.scheduleRepo.Create(txCtx, schedule); err != nil {
			return fmt.Errorf("failed to persist schedule: %w", err)
		}
		for _, event := range schedule.GetEvents() {
			if err := s.outboxStore.SaveEventCtx(txCtx, event); err != nil {
				return fmt.Errorf("failed to save event to outbox: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return schedule, nil
}

// Update applies field-level updates to an active or paused schedule.
func (s *RecurringExpenseScheduleService) Update(
	ctx context.Context,
	id sharedDomain.ID,
	req UpdateRecurringExpenseScheduleRequest,
	tenantID, actorID sharedDomain.ID,
) (*domain.RecurringExpenseSchedule, error) {
	s.logger.Info("Updating recurring expense schedule",
		sharedDomain.Field{Key: "schedule_id", Value: id},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	schedule, err := s.scheduleRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if schedule.Status != domain.RecurringExpenseScheduleStatusActive &&
		schedule.Status != domain.RecurringExpenseScheduleStatusPaused {
		return nil, sharedDomain.NewDomainError(
			"schedule_not_editable",
			"only active or paused schedules can be updated",
		)
	}

	if req.Name != nil {
		schedule.Name = *req.Name
	}
	if req.Description != nil {
		schedule.Description = *req.Description
	}
	if req.Amount != nil {
		schedule.Amount = *req.Amount
	}
	if req.TaxAmount != nil {
		schedule.TaxAmount = req.TaxAmount
	}
	if req.EndDate != nil {
		schedule.EndDate = req.EndDate
	}
	if req.AutoApprove != nil {
		schedule.AutoApprove = *req.AutoApprove
	}
	if req.VendorID != nil {
		schedule.VendorID = req.VendorID
	}
	if req.PropertyID != nil {
		schedule.PropertyID = req.PropertyID
	}
	if req.BearerID != nil {
		schedule.BearerID = req.BearerID
	}
	if req.Metadata != nil {
		schedule.Metadata = req.Metadata
	}

	schedule.UpdatedBy = actorID
	schedule.IncrementVersion()
	schedule.AddEvent(domain.NewRecurringExpenseScheduleUpdatedEvent(schedule, actorID))

	if err := s.scheduleRepo.Update(ctx, schedule); err != nil {
		return nil, fmt.Errorf("failed to update schedule: %w", err)
	}

	return schedule, nil
}

// Delete removes a cancelled schedule. Returns an error for non-cancelled schedules.
func (s *RecurringExpenseScheduleService) Delete(
	ctx context.Context,
	id, tenantID, actorID sharedDomain.ID,
) error {
	s.logger.Info("Deleting recurring expense schedule",
		sharedDomain.Field{Key: "schedule_id", Value: id},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)

	schedule, err := s.scheduleRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return err
	}

	if schedule.Status != domain.RecurringExpenseScheduleStatusCancelled {
		return sharedDomain.NewDomainError(
			"schedule_not_deletable",
			"only cancelled schedules can be deleted",
		)
	}

	return s.scheduleRepo.Delete(ctx, id, tenantID)
}

// GetByID retrieves a schedule by ID scoped to tenantID.
func (s *RecurringExpenseScheduleService) GetByID(
	ctx context.Context,
	id, tenantID sharedDomain.ID,
) (*domain.RecurringExpenseSchedule, error) {
	return s.scheduleRepo.GetByID(ctx, id, tenantID)
}

// List returns a paginated slice of schedules with optional filtering.
func (s *RecurringExpenseScheduleService) List(
	ctx context.Context,
	tenantID sharedDomain.ID,
	filter domain.RecurringExpenseScheduleFilter,
	page, limit int,
) ([]*domain.RecurringExpenseSchedule, int64, error) {
	return s.scheduleRepo.List(ctx, tenantID, filter, page, limit)
}

// Pause transitions an active schedule to paused.
func (s *RecurringExpenseScheduleService) Pause(
	ctx context.Context,
	id sharedDomain.ID,
	req PauseRecurringExpenseScheduleRequest,
	tenantID, actorID sharedDomain.ID,
) (*domain.RecurringExpenseSchedule, error) {
	schedule, err := s.scheduleRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if err := schedule.Pause(req.Reason); err != nil {
		return nil, err
	}

	schedule.UpdatedBy = actorID
	if err := s.scheduleRepo.Update(ctx, schedule); err != nil {
		return nil, fmt.Errorf("failed to persist schedule pause: %w", err)
	}

	return schedule, nil
}

// Resume transitions a paused schedule back to active.
func (s *RecurringExpenseScheduleService) Resume(
	ctx context.Context,
	id, tenantID, actorID sharedDomain.ID,
) (*domain.RecurringExpenseSchedule, error) {
	schedule, err := s.scheduleRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if err := schedule.Resume(); err != nil {
		return nil, err
	}

	schedule.UpdatedBy = actorID
	if err := s.scheduleRepo.Update(ctx, schedule); err != nil {
		return nil, fmt.Errorf("failed to persist schedule resume: %w", err)
	}

	return schedule, nil
}

// Cancel permanently cancels an active or paused schedule.
func (s *RecurringExpenseScheduleService) Cancel(
	ctx context.Context,
	id sharedDomain.ID,
	req CancelRecurringExpenseScheduleRequest,
	tenantID, actorID sharedDomain.ID,
) (*domain.RecurringExpenseSchedule, error) {
	schedule, err := s.scheduleRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if err := schedule.Cancel(req.Reason); err != nil {
		return nil, err
	}

	schedule.UpdatedBy = actorID
	if err := s.scheduleRepo.Update(ctx, schedule); err != nil {
		return nil, fmt.Errorf("failed to persist schedule cancellation: %w", err)
	}

	return schedule, nil
}

// createDirect persists a schedule without a DB transaction. Used in unit tests
// where db is nil and the repository is a mock.
func (s *RecurringExpenseScheduleService) createDirect(
	ctx context.Context,
	req CreateRecurringExpenseScheduleRequest,
	tenantID, actorID sharedDomain.ID,
) (*domain.RecurringExpenseSchedule, error) {
	schedule, err := domain.NewRecurringExpenseSchedule(
		tenantID,
		actorID,
		req.Name,
		req.Description,
		req.Category,
		req.BearerType,
		req.Amount,
		req.Frequency,
		req.StartDate,
	)
	if err != nil {
		return nil, err
	}
	schedule.BearerID = req.BearerID
	schedule.PropertyID = req.PropertyID
	schedule.VendorID = req.VendorID
	schedule.TaxAmount = req.TaxAmount
	schedule.EndDate = req.EndDate
	schedule.AutoApprove = req.AutoApprove
	if req.Metadata != nil {
		schedule.Metadata = req.Metadata
	}
	if err := s.scheduleRepo.Create(ctx, schedule); err != nil {
		return nil, err
	}
	return schedule, nil
}

// GenerateDueExpenses is called by the financial recurring-expense-generation River
// job (jobs.FinancialSweepJobConfig). It runs cross-tenant (its reader uses
// RunInSystemTx + the list_due_recurring_expense_schedules SECDEF) and processes
// every active schedule whose NextGenerationDate <= now:
//
//  1. Builds a CreateExpenseRequest from the schedule's template fields.
//  2. Creates the Expense via expenseService.Create (using schedule.TenantID + CreatedBy).
//  3. On success: calls schedule.MarkGenerated + scheduleRepo.Update.
//  4. On failure: calls schedule.MarkFailed + scheduleRepo.Update; continues to next.
//  5. If AutoApprove=true: immediately calls expenseService.Submit to advance to pending_approval.
//
// The method NEVER returns early because of a single schedule failure — it always
// processes the full batch.
func (s *RecurringExpenseScheduleService) GenerateDueExpenses(
	ctx context.Context,
	now time.Time,
) (generated int, failed int, err error) {
	s.logger.Info("GenerateDueExpenses: starting cross-tenant generation sweep",
		sharedDomain.Field{Key: "now", Value: now.Format(time.RFC3339)},
	)

	schedules, queryErr := s.scheduleRepo.GetDueForGeneration(ctx, now, 200)
	if queryErr != nil {
		return 0, 0, fmt.Errorf("failed to query due schedules: %w", queryErr)
	}

	s.logger.Info("GenerateDueExpenses: schedules fetched",
		sharedDomain.Field{Key: "count", Value: len(schedules)},
	)

	for _, sched := range schedules {
		if genErr := s.generateOne(ctx, sched, now); genErr != nil {
			failed++
			s.logger.Error("GenerateDueExpenses: schedule generation failed",
				sharedDomain.Field{Key: "schedule_id", Value: sched.ID.String()},
				sharedDomain.Field{Key: "tenant_id", Value: sched.TenantID.String()},
				sharedDomain.Field{Key: "error", Value: genErr.Error()},
			)
		} else {
			generated++
		}
	}

	s.logger.Info("GenerateDueExpenses: sweep complete",
		sharedDomain.Field{Key: "generated", Value: generated},
		sharedDomain.Field{Key: "failed", Value: failed},
	)

	return generated, failed, nil
}

// generateOne handles the full lifecycle for a single schedule in one generation cycle.
func (s *RecurringExpenseScheduleService) generateOne(
	ctx context.Context,
	sched *domain.RecurringExpenseSchedule,
	now time.Time,
) error {
	// Double-check it is still due (another node may have raced us).
	if !sched.IsDueNow(now) {
		return nil
	}

	// Build CreateExpenseRequest from template fields.
	createReq := CreateExpenseRequest{
		Category:     sched.Category,
		Description:  sched.Description,
		Amount:       sched.Amount,
		TaxAmount:    sched.TaxAmount,
		BearerType:   sched.BearerType,
		BearerID:     sched.BearerID,
		PropertyID:   sched.PropertyID,
		VendorID:     sched.VendorID,
		IncurredDate: now.UTC(),
		Metadata:     sched.Metadata,
	}
	// Embed a reference back to the originating schedule so the Expense carries provenance.
	if createReq.Metadata == nil {
		createReq.Metadata = make(sharedDomain.JSONMap)
	}
	createReq.Metadata["recurring_schedule_id"] = sched.ID.String()

	// Create the expense using the schedule's tenant and original creator as actor.
	expense, createErr := s.expenseService.Create(ctx, createReq, sched.TenantID, sched.CreatedBy)
	if createErr != nil {
		// Record failure on the schedule aggregate and persist.
		sched.MarkFailed(createErr.Error())
		if updateErr := s.scheduleRepo.Update(ctx, sched); updateErr != nil {
			s.logger.Error("GenerateDueExpenses: failed to persist MarkFailed update",
				sharedDomain.Field{Key: "schedule_id", Value: sched.ID.String()},
				sharedDomain.Field{Key: "update_error", Value: updateErr.Error()},
			)
		}
		return createErr
	}

	// Link the expense back to the schedule for easy audit queries.
	expense.RecurringScheduleID = &sched.ID

	// Mark the schedule as having generated successfully and advance the window.
	sched.MarkGenerated(expense.ID, now)
	if updateErr := s.scheduleRepo.Update(ctx, sched); updateErr != nil {
		// Log but don't block — the expense was created; we'll retry the date-advance next tick.
		s.logger.Error("GenerateDueExpenses: failed to persist MarkGenerated update",
			sharedDomain.Field{Key: "schedule_id", Value: sched.ID.String()},
			sharedDomain.Field{Key: "update_error", Value: updateErr.Error()},
		)
	}

	// AutoApprove: submit the expense to pending_approval immediately.
	if sched.AutoApprove {
		if _, submitErr := s.expenseService.Submit(ctx, expense.ID, sched.TenantID, sched.CreatedBy); submitErr != nil {
			// Non-fatal: the expense exists as a draft; the reviewer can submit manually.
			s.logger.Error("GenerateDueExpenses: auto-approve submit failed",
				sharedDomain.Field{Key: "expense_id", Value: expense.ID.String()},
				sharedDomain.Field{Key: "error", Value: submitErr.Error()},
			)
		}
	}

	return nil
}
