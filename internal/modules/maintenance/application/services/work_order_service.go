package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	reportingServices "maagi/internal/modules/reporting/application/services"
	"maagi/internal/shared/domain"
)

var (
	ErrWorkOrderNotFound           = errors.New("work order not found")
	ErrWorkOrderAlreadyExists      = errors.New("work order already exists")
	ErrInvalidWorkOrderData        = errors.New("invalid work order data")
	ErrUnauthorizedWorkOrderAccess = errors.New("unauthorized access to work order")
	ErrWorkOrderCannotBeDeleted    = errors.New("work order cannot be deleted")
	ErrWorkOrderNotPending         = errors.New("work order is not pending")
	ErrWorkOrderAlreadyCompleted   = errors.New("work order is already completed")
	ErrWorkOrderAlreadyAssigned    = errors.New("work order is already assigned")
	ErrWorkOrderAlreadyStarted     = errors.New("work order is already started")
	ErrWorkOrderNotStarted         = errors.New("work order is not started")
	ErrInvalidWorkOrderTransition  = errors.New("invalid work order status transition")
	ErrInvalidScheduleData         = errors.New("invalid schedule data")
	ErrInvalidCompletionData       = errors.New("invalid completion data")
	ErrInvalidBudgetData           = errors.New("invalid budget data")
	ErrContractorNotAvailable      = errors.New("contractor is not available")
)

type WorkOrderService struct {
	workOrderRepo  maintenanceDomain.WorkOrderRepository
	requestRepo    maintenanceDomain.MaintenanceRequestRepository
	contractorRepo maintenanceDomain.ContractorRepository
	eventPublisher domain.EventPublisher
	kpiTracker     *reportingServices.KPITrackerService
}

// NewWorkOrderService creates a new work order service
func NewWorkOrderService(
	workOrderRepo maintenanceDomain.WorkOrderRepository,
	requestRepo maintenanceDomain.MaintenanceRequestRepository,
	contractorRepo maintenanceDomain.ContractorRepository,
	eventPublisher domain.EventPublisher,
	kpiTracker *reportingServices.KPITrackerService,
) *WorkOrderService {
	return &WorkOrderService{
		workOrderRepo:  workOrderRepo,
		requestRepo:    requestRepo,
		contractorRepo: contractorRepo,
		eventPublisher: eventPublisher,
		kpiTracker:     kpiTracker,
	}
}

// Request/Response DTOs

type CreateWorkOrderRequest struct {
	MaintenanceRequestID *domain.ID                            `json:"maintenance_request_id,omitempty"`
	PropertyID           domain.ID                             `json:"property_id" binding:"required"`
	Title                string                                `json:"title" binding:"required"`
	Description          string                                `json:"description" binding:"required"`
	Category             maintenanceDomain.MaintenanceCategory `json:"category" binding:"required"`
	Priority             maintenanceDomain.MaintenancePriority `json:"priority" binding:"required"`
	Type                 maintenanceDomain.WorkOrderType       `json:"type" binding:"required"`
	Location             string                                `json:"location,omitempty"`
	AccessInstructions   string                                `json:"access_instructions,omitempty"`
	ContactPerson        string                                `json:"contact_person,omitempty"`
	ContactPhone         string                                `json:"contact_phone,omitempty"`
	EstimatedCost        domain.Money                          `json:"estimated_cost"`
	IsRecurring          bool                                  `json:"is_recurring"`
	RecurrencePattern    *maintenanceDomain.RecurrencePattern  `json:"recurrence_pattern,omitempty"`
	ParentWorkOrderID    *domain.ID                            `json:"parent_work_order_id,omitempty"`
	WarrantyPeriod       *int                                  `json:"warranty_period,omitempty"`
	WarrantyNotes        string                                `json:"warranty_notes,omitempty"`
}

type UpdateWorkOrderRequest struct {
	Title              *string                                `json:"title,omitempty"`
	Description        *string                                `json:"description,omitempty"`
	Category           *maintenanceDomain.MaintenanceCategory `json:"category,omitempty"`
	Priority           *maintenanceDomain.MaintenancePriority `json:"priority,omitempty"`
	Location           *string                                `json:"location,omitempty"`
	AccessInstructions *string                                `json:"access_instructions,omitempty"`
	ContactPerson      *string                                `json:"contact_person,omitempty"`
	ContactPhone       *string                                `json:"contact_phone,omitempty"`
	EstimatedCost      *domain.Money                          `json:"estimated_cost,omitempty"`
	WarrantyPeriod     *int                                   `json:"warranty_period,omitempty"`
	WarrantyNotes      *string                                `json:"warranty_notes,omitempty"`
}

type AssignWorkOrderRequest struct {
	ContractorID domain.ID `json:"contractor_id" binding:"required"`
	AssignedBy   domain.ID `json:"assigned_by" binding:"required"`
	Notes        string    `json:"notes,omitempty"`
}

type ScheduleWorkOrderRequest struct {
	ScheduledStartDate time.Time `json:"scheduled_start_date" binding:"required"`
	ScheduledEndDate   time.Time `json:"scheduled_end_date" binding:"required"`
	Notes              string    `json:"notes,omitempty"`
}

type StartWorkOrderRequest struct {
	StartedBy domain.ID `json:"started_by" binding:"required"`
	Notes     string    `json:"notes,omitempty"`
}

type CompleteWorkOrderRequest struct {
	WorkPerformed     string                              `json:"work_performed" binding:"required"`
	MaterialsUsed     []maintenanceDomain.WorkOrderMaterial `json:"materials_used,omitempty"`
	ActualCost        *domain.Money                       `json:"actual_cost,omitempty"`
	CompletionNotes   string                              `json:"completion_notes"`
	AfterImages       []string                            `json:"after_images,omitempty"`
	DocumentURLs      []string                            `json:"document_urls,omitempty"`
	FollowUpRequired  bool                                `json:"follow_up_required"`
	FollowUpDate      *time.Time                          `json:"follow_up_date,omitempty"`
	FollowUpNotes     string                              `json:"follow_up_notes,omitempty"`
}

type SetQualityRatingRequest struct {
	Rating int    `json:"rating" binding:"required,min=1,max=5"`
	Notes  string `json:"notes"`
}

type ApproveBudgetRequest struct {
	ApprovedBy domain.ID `json:"approved_by" binding:"required"`
	Notes      string    `json:"notes,omitempty"`
}

type WorkOrderResponse struct {
	*maintenanceDomain.WorkOrder
	IsOverdue           bool                                      `json:"is_overdue"`
	MaintenanceRequest  *maintenanceDomain.MaintenanceRequest    `json:"maintenance_request,omitempty"`
	Contractor          *maintenanceDomain.Contractor            `json:"contractor,omitempty"`
	Duration            *time.Duration                           `json:"duration,omitempty"`
	NextRecurrenceDate  *time.Time                               `json:"next_recurrence_date,omitempty"`
}

// Core service methods

// CreateWorkOrder creates a new work order
func (s *WorkOrderService) CreateWorkOrder(ctx context.Context, req *CreateWorkOrderRequest, tenantID domain.ID) (*WorkOrderResponse, error) {
	// Validate request
	if err := s.validateCreateRequest(req); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidWorkOrderData, err)
	}

	// Generate work order number
	sequence, err := s.workOrderRepo.GetNextSequenceNumber(ctx, req.Category, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get work order sequence: %w", err)
	}

	workOrderNumber := maintenanceDomain.GenerateWorkOrderNumber(req.Category, sequence)

	// Create work order entity
	// Note: In a real implementation, createdBy should be extracted from the authenticated user context
	createdBy := domain.NewID() // Placeholder - should be from authenticated user
	workOrder := &maintenanceDomain.WorkOrder{
		AggregateRoot:        domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy),
		WorkOrderNumber:      workOrderNumber,
		MaintenanceRequestID: func() domain.ID { if req.MaintenanceRequestID != nil { return *req.MaintenanceRequestID } ; return domain.ID{} }(),
		PropertyID:           req.PropertyID,
		Title:                req.Title,
		Description:          req.Description,
		Category:             req.Category,
		Priority:             req.Priority,
		Status:               maintenanceDomain.WorkOrderStatusPending,
		Type:                 req.Type,
		Location:             req.Location,
		AccessInstructions:   req.AccessInstructions,
		ContactPerson:        req.ContactPerson,
		ContactPhone:         req.ContactPhone,
		EstimatedCost:        req.EstimatedCost,
		IsRecurring:          req.IsRecurring,
		RecurrencePattern:    req.RecurrencePattern,
		ParentWorkOrderID:    req.ParentWorkOrderID,
		WarrantyPeriod:       req.WarrantyPeriod,
		WarrantyNotes:        req.WarrantyNotes,
	}

	// Set next scheduled date for recurring work orders
	if req.IsRecurring && req.RecurrencePattern != nil {
		nextDate := workOrder.GetNextRecurringDate()
		workOrder.NextScheduledDate = nextDate
	}

	// Validate the domain entity
	if err := workOrder.IsValid(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidWorkOrderData, err)
	}

	// Save to repository
	if err := s.workOrderRepo.Create(ctx, workOrder); err != nil {
		return nil, fmt.Errorf("failed to create work order: %w", err)
	}

	// Track KPI change for real-time dashboard updates
	if s.kpiTracker != nil {
		if err := s.kpiTracker.TrackMaintenanceCount(ctx, tenantID, string(workOrder.Status), "work_order_created"); err != nil {
			// Log error but don't fail the operation
			// TODO: Add proper logging when logger is available
		}
	}

	// Update maintenance request if provided
	if req.MaintenanceRequestID != nil && !req.MaintenanceRequestID.IsEmpty() {
		if err := s.linkWorkOrderToRequest(ctx, workOrder, *req.MaintenanceRequestID, tenantID); err != nil {
			return nil, fmt.Errorf("failed to link work order to maintenance request: %w", err)
		}
	}

	// Publish domain event
	if s.eventPublisher != nil {
		event := maintenanceDomain.NewWorkOrderCreatedEvent(
			workOrder.ID, tenantID, createdBy,
			req.MaintenanceRequestID, workOrder.PropertyID,
			workOrder.Category, workOrder.Priority, workOrder.Type,
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	return s.toResponse(workOrder), nil
}

// GetWorkOrder retrieves a work order by ID
func (s *WorkOrderService) GetWorkOrder(ctx context.Context, workOrderID, tenantID domain.ID) (*WorkOrderResponse, error) {
	workOrder, err := s.workOrderRepo.GetByIDWithTenant(ctx, workOrderID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrWorkOrderNotFound
		}
		return nil, fmt.Errorf("failed to get work order: %w", err)
	}

	return s.toResponseWithDetails(ctx, workOrder, tenantID)
}

// UpdateWorkOrder updates an existing work order
func (s *WorkOrderService) UpdateWorkOrder(ctx context.Context, workOrderID domain.ID, req *UpdateWorkOrderRequest, tenantID domain.ID) (*WorkOrderResponse, error) {
	// Retrieve existing work order
	workOrder, err := s.workOrderRepo.GetByIDWithTenant(ctx, workOrderID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrWorkOrderNotFound
		}
		return nil, fmt.Errorf("failed to get work order: %w", err)
	}

	// Check if work order can be updated
	if workOrder.Status == maintenanceDomain.WorkOrderStatusCompleted ||
	   workOrder.Status == maintenanceDomain.WorkOrderStatusCancelled {
		return nil, ErrWorkOrderAlreadyCompleted
	}

	// Apply updates
	if req.Title != nil {
		workOrder.Title = *req.Title
	}
	if req.Description != nil {
		workOrder.Description = *req.Description
	}
	if req.Category != nil {
		workOrder.Category = *req.Category
	}
	if req.Priority != nil {
		workOrder.Priority = *req.Priority
	}
	if req.Location != nil {
		workOrder.Location = *req.Location
	}
	if req.AccessInstructions != nil {
		workOrder.AccessInstructions = *req.AccessInstructions
	}
	if req.ContactPerson != nil {
		workOrder.ContactPerson = *req.ContactPerson
	}
	if req.ContactPhone != nil {
		workOrder.ContactPhone = *req.ContactPhone
	}
	if req.EstimatedCost != nil {
		workOrder.EstimatedCost = *req.EstimatedCost
	}
	if req.WarrantyPeriod != nil {
		workOrder.WarrantyPeriod = req.WarrantyPeriod
	}
	if req.WarrantyNotes != nil {
		workOrder.WarrantyNotes = *req.WarrantyNotes
	}

	// Validate updated entity
	if err := workOrder.IsValid(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidWorkOrderData, err)
	}

	// Save changes
	if err := s.workOrderRepo.Update(ctx, workOrder); err != nil {
		return nil, fmt.Errorf("failed to update work order: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		updatedBy := domain.NewID() // Placeholder - should be from authenticated user
		event := maintenanceDomain.NewWorkOrderUpdatedEvent(workOrder.ID, tenantID, updatedBy)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	return s.toResponse(workOrder), nil
}

// AssignWorkOrder assigns a work order to a contractor
func (s *WorkOrderService) AssignWorkOrder(ctx context.Context, workOrderID domain.ID, req *AssignWorkOrderRequest, tenantID domain.ID) (*WorkOrderResponse, error) {
	// Retrieve existing work order
	workOrder, err := s.workOrderRepo.GetByIDWithTenant(ctx, workOrderID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrWorkOrderNotFound
		}
		return nil, fmt.Errorf("failed to get work order: %w", err)
	}

	// Verify contractor exists and is available
	contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, req.ContractorID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, errors.New("contractor not found")
		}
		return nil, fmt.Errorf("failed to get contractor: %w", err)
	}

	// Check contractor availability
	if !contractor.CanAcceptJobs() {
		return nil, ErrContractorNotAvailable
	}

	// Check contractor has required specialty
	if !contractor.HasSpecialty(workOrder.Category) {
		return nil, fmt.Errorf("contractor does not have required specialty: %s", workOrder.Category)
	}

	// Capture old status for KPI tracking
	oldStatus := workOrder.Status

	// Assign the work order
	if err := workOrder.Assign(req.ContractorID, req.AssignedBy); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidWorkOrderData, err)
	}

	// Update contractor workload
	contractor.IncrementWorkload()
	if err := s.contractorRepo.Update(ctx, contractor); err != nil {
		return nil, fmt.Errorf("failed to update contractor workload: %w", err)
	}

	// Save changes
	if err := s.workOrderRepo.Update(ctx, workOrder); err != nil {
		return nil, fmt.Errorf("failed to assign work order: %w", err)
	}

	// Publish domain events
	if s.eventPublisher != nil {
		// Publish WorkOrderAssignedEvent (for workflow/notifications)
		assignedEvent := maintenanceDomain.NewWorkOrderAssignedEvent(
			workOrder.ID, tenantID, req.AssignedBy,
			req.ContractorID, req.AssignedBy,
		)
		s.eventPublisher.PublishEvent(ctx, &assignedEvent)

		// Publish WorkOrderStatusChangedEvent (for KPI tracking)
		statusChangedEvent := maintenanceDomain.NewWorkOrderStatusChangedEvent(
			workOrder.ID,
			tenantID,
			workOrder.PropertyID,
			req.AssignedBy,
			oldStatus,
			workOrder.Status, // now "assigned"
			"work_order_assigned",
		)
		s.eventPublisher.PublishEvent(ctx, &statusChangedEvent)
	}

	return s.toResponse(workOrder), nil
}

// ScheduleWorkOrder schedules a work order
func (s *WorkOrderService) ScheduleWorkOrder(ctx context.Context, workOrderID domain.ID, req *ScheduleWorkOrderRequest, tenantID domain.ID) (*WorkOrderResponse, error) {
	// Retrieve existing work order
	workOrder, err := s.workOrderRepo.GetByIDWithTenant(ctx, workOrderID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrWorkOrderNotFound
		}
		return nil, fmt.Errorf("failed to get work order: %w", err)
	}

	// Validate schedule data
	if req.ScheduledStartDate.After(req.ScheduledEndDate) {
		return nil, fmt.Errorf("%w: start date cannot be after end date", ErrInvalidScheduleData)
	}
	if req.ScheduledStartDate.Before(time.Now().Truncate(24 * time.Hour)) {
		return nil, fmt.Errorf("%w: cannot schedule in the past", ErrInvalidScheduleData)
	}

	// Check contractor availability if work order is assigned
	if workOrder.ContractorID != nil {
		contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, *workOrder.ContractorID, tenantID)
		if err == nil {
			if !contractor.IsAvailableOnDate(req.ScheduledStartDate) {
				return nil, fmt.Errorf("contractor is not available on %s", req.ScheduledStartDate.Format("2006-01-02"))
			}
		}
	}

	// Schedule the work order
	if err := workOrder.Schedule(req.ScheduledStartDate, req.ScheduledEndDate); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidScheduleData, err)
	}

	// Save changes
	if err := s.workOrderRepo.Update(ctx, workOrder); err != nil {
		return nil, fmt.Errorf("failed to schedule work order: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		scheduledBy := domain.NewID() // Placeholder - should be from authenticated user
		event := maintenanceDomain.NewWorkOrderScheduledEvent(
			workOrder.ID, tenantID, scheduledBy,
			req.ScheduledStartDate, req.ScheduledEndDate,
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	return s.toResponse(workOrder), nil
}

// StartWorkOrder starts a work order
func (s *WorkOrderService) StartWorkOrder(ctx context.Context, workOrderID domain.ID, req *StartWorkOrderRequest, tenantID domain.ID) (*WorkOrderResponse, error) {
	// Retrieve existing work order
	workOrder, err := s.workOrderRepo.GetByIDWithTenant(ctx, workOrderID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrWorkOrderNotFound
		}
		return nil, fmt.Errorf("failed to get work order: %w", err)
	}

	// Capture old status for KPI tracking
	oldStatus := workOrder.Status

	// Start the work order
	if err := workOrder.Start(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidWorkOrderTransition, err)
	}

	// Save changes
	if err := s.workOrderRepo.Update(ctx, workOrder); err != nil {
		return nil, fmt.Errorf("failed to start work order: %w", err)
	}

	// Update the linked maintenance request to in_progress status
	maintenanceRequest, err := s.requestRepo.GetByIDWithTenant(ctx, workOrder.MaintenanceRequestID, tenantID)
	if err != nil {
		// Log but don't fail - work order is already started
		fmt.Printf("warning: failed to get maintenance request %s: %v\n", workOrder.MaintenanceRequestID, err)
	} else {
		if err := maintenanceRequest.StartWork(); err != nil {
			// Log but don't fail - work order is already started
			fmt.Printf("warning: failed to start work on maintenance request %s: %v\n", workOrder.MaintenanceRequestID, err)
		} else {
			if err := s.requestRepo.Update(ctx, maintenanceRequest); err != nil {
				fmt.Printf("warning: failed to update maintenance request %s: %v\n", workOrder.MaintenanceRequestID, err)
			}
		}
	}

	// Publish domain events
	if s.eventPublisher != nil {
		// Publish WorkOrderStartedEvent (for workflow/notifications)
		startedEvent := maintenanceDomain.NewWorkOrderStartedEvent(
			workOrder.ID, tenantID, req.StartedBy,
			req.StartedBy, *workOrder.ActualStartDate,
		)
		s.eventPublisher.PublishEvent(ctx, &startedEvent)

		// Publish WorkOrderStatusChangedEvent (for KPI tracking)
		statusChangedEvent := maintenanceDomain.NewWorkOrderStatusChangedEvent(
			workOrder.ID,
			tenantID,
			workOrder.PropertyID,
			req.StartedBy,
			oldStatus,
			workOrder.Status, // now "in_progress"
			"work_order_started",
		)
		s.eventPublisher.PublishEvent(ctx, &statusChangedEvent)
	}

	return s.toResponse(workOrder), nil
}

// CompleteWorkOrder completes a work order
func (s *WorkOrderService) CompleteWorkOrder(ctx context.Context, workOrderID domain.ID, req *CompleteWorkOrderRequest, tenantID domain.ID) (*WorkOrderResponse, error) {
	// Retrieve existing work order
	workOrder, err := s.workOrderRepo.GetByIDWithTenant(ctx, workOrderID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrWorkOrderNotFound
		}
		return nil, fmt.Errorf("failed to get work order: %w", err)
	}

	// Capture old status for KPI tracking
	oldStatus := workOrder.Status

	// Complete the work order
	if err := workOrder.Complete(req.WorkPerformed, req.MaterialsUsed, req.ActualCost); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidCompletionData, err)
	}

	// Add additional completion details
	if req.CompletionNotes != "" {
		workOrder.CompletionNotes = req.CompletionNotes
	}
	if len(req.AfterImages) > 0 {
		workOrder.AfterImages = req.AfterImages
	}
	if len(req.DocumentURLs) > 0 {
		workOrder.DocumentURLs = req.DocumentURLs
	}
	if req.FollowUpRequired {
		workOrder.FollowUpRequired = req.FollowUpRequired
		workOrder.FollowUpDate = req.FollowUpDate
		workOrder.FollowUpNotes = req.FollowUpNotes
	}

	// Update contractor workload and performance
	if workOrder.ContractorID != nil {
		contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, *workOrder.ContractorID, tenantID)
		if err == nil {
			contractor.DecrementWorkload()
			contractor.UpdateLastJobDate()
			if err := s.contractorRepo.Update(ctx, contractor); err != nil {
				// Log error but don't fail the completion
			}
		}
	}

	// Create next occurrence for recurring work orders
	var nextWorkOrder *maintenanceDomain.WorkOrder
	if workOrder.IsRecurring {
		nextWorkOrder, err = s.createNextRecurrence(ctx, workOrder, tenantID)
		if err != nil {
			// Log error but don't fail the completion
		}
	}

	// Save changes
	if err := s.workOrderRepo.Update(ctx, workOrder); err != nil {
		return nil, fmt.Errorf("failed to complete work order: %w", err)
	}

	// Track KPI change for real-time dashboard updates
	if s.kpiTracker != nil {
		if err := s.kpiTracker.TrackMaintenanceCount(ctx, tenantID, string(workOrder.Status), "work_order_completed"); err != nil {
			// Log error but don't fail the operation
			// TODO: Add proper logging when logger is available
		}
	}

	// Update related maintenance request if exists
	if !workOrder.MaintenanceRequestID.IsEmpty() {
		if err := s.completeRelatedMaintenanceRequest(ctx, workOrder, tenantID); err != nil {
			// Log error but don't fail the work order completion
		}
	}

	// Publish domain events
	if s.eventPublisher != nil {
		completedBy := domain.NewID() // Placeholder - should be from authenticated user
		nextWorkOrderID := func() *domain.ID { if nextWorkOrder != nil { return &nextWorkOrder.ID } ; return nil }()

		// Publish WorkOrderCompletedEvent (Phase 4: financial module subscribes to
		// auto-create a pending-approval Expense when ActualCost is set).
		completedEvent := maintenanceDomain.NewWorkOrderCompletedEvent(
			workOrder.ID, tenantID, completedBy,
			workOrder.ContractorID, *workOrder.ActualEndDate,
			req.ActualCost, nextWorkOrderID,
			workOrder.PropertyID,
			workOrder.Title,
			workOrder.Category,
		)
		s.eventPublisher.PublishEvent(ctx, &completedEvent)

		// Publish WorkOrderStatusChangedEvent (for KPI tracking)
		statusChangedEvent := maintenanceDomain.NewWorkOrderStatusChangedEvent(
			workOrder.ID,
			tenantID,
			workOrder.PropertyID,
			completedBy,
			oldStatus,
			workOrder.Status, // now "completed"
			"work_order_completed",
		)
		s.eventPublisher.PublishEvent(ctx, &statusChangedEvent)
	}

	return s.toResponse(workOrder), nil
}

// CancelWorkOrder cancels a work order
func (s *WorkOrderService) CancelWorkOrder(ctx context.Context, workOrderID domain.ID, reason string, tenantID domain.ID) (*WorkOrderResponse, error) {
	// Retrieve existing work order
	workOrder, err := s.workOrderRepo.GetByIDWithTenant(ctx, workOrderID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrWorkOrderNotFound
		}
		return nil, fmt.Errorf("failed to get work order: %w", err)
	}

	// Capture old status for KPI tracking
	oldStatus := workOrder.Status

	// Cancel the work order
	if err := workOrder.Cancel(reason); err != nil {
		return nil, fmt.Errorf("failed to cancel work order: %w", err)
	}

	// Update contractor workload if assigned
	if workOrder.ContractorID != nil {
		contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, *workOrder.ContractorID, tenantID)
		if err == nil {
			contractor.DecrementWorkload()
			s.contractorRepo.Update(ctx, contractor)
		}
	}

	// Save changes
	if err := s.workOrderRepo.Update(ctx, workOrder); err != nil {
		return nil, fmt.Errorf("failed to cancel work order: %w", err)
	}

	// Publish domain events
	if s.eventPublisher != nil {
		cancelledBy := domain.NewID() // Placeholder - should be from authenticated user

		// Publish WorkOrderCancelledEvent (for workflow/notifications)
		cancelledEvent := maintenanceDomain.NewWorkOrderCancelledEvent(
			workOrder.ID, tenantID, cancelledBy,
			workOrder.ContractorID, reason,
		)
		s.eventPublisher.PublishEvent(ctx, &cancelledEvent)

		// Publish WorkOrderStatusChangedEvent (for KPI tracking)
		statusChangedEvent := maintenanceDomain.NewWorkOrderStatusChangedEvent(
			workOrder.ID,
			tenantID,
			workOrder.PropertyID,
			cancelledBy,
			oldStatus,
			workOrder.Status, // now "cancelled"
			"work_order_cancelled",
		)
		s.eventPublisher.PublishEvent(ctx, &statusChangedEvent)
	}

	return s.toResponse(workOrder), nil
}

// SetQualityRating sets quality rating for a completed work order
func (s *WorkOrderService) SetQualityRating(ctx context.Context, workOrderID domain.ID, req *SetQualityRatingRequest, tenantID domain.ID) (*WorkOrderResponse, error) {
	// Retrieve existing work order
	workOrder, err := s.workOrderRepo.GetByIDWithTenant(ctx, workOrderID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrWorkOrderNotFound
		}
		return nil, fmt.Errorf("failed to get work order: %w", err)
	}

	// Set quality rating
	if err := workOrder.SetQualityRating(req.Rating, req.Notes); err != nil {
		return nil, fmt.Errorf("failed to set quality rating: %w", err)
	}

	// Update contractor rating if assigned
	if workOrder.ContractorID != nil {
		contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, *workOrder.ContractorID, tenantID)
		if err == nil {
			// Update contractor rating (simplified - in real implementation, would track separate dimensions)
			contractor.UpdateRating(float64(req.Rating), float64(req.Rating), float64(req.Rating), float64(req.Rating))
			s.contractorRepo.Update(ctx, contractor)
		}
	}

	// Save changes
	if err := s.workOrderRepo.Update(ctx, workOrder); err != nil {
		return nil, fmt.Errorf("failed to update quality rating: %w", err)
	}

	return s.toResponse(workOrder), nil
}

// ApproveBudget approves the budget for a work order
func (s *WorkOrderService) ApproveBudget(ctx context.Context, workOrderID domain.ID, req *ApproveBudgetRequest, tenantID domain.ID) (*WorkOrderResponse, error) {
	// Retrieve existing work order
	workOrder, err := s.workOrderRepo.GetByIDWithTenant(ctx, workOrderID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrWorkOrderNotFound
		}
		return nil, fmt.Errorf("failed to get work order: %w", err)
	}

	// Approve budget
	if err := workOrder.ApproveBudget(req.ApprovedBy); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidBudgetData, err)
	}

	// Save changes
	if err := s.workOrderRepo.Update(ctx, workOrder); err != nil {
		return nil, fmt.Errorf("failed to approve budget: %w", err)
	}

	return s.toResponse(workOrder), nil
}

// Query methods

// ListWorkOrders retrieves work orders with pagination
func (s *WorkOrderService) ListWorkOrders(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*WorkOrderResponse, error) {
	workOrders, err := s.workOrderRepo.List(ctx, tenantID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list work orders: %w", err)
	}

	var responses []*WorkOrderResponse
	for _, workOrder := range workOrders {
		responses = append(responses, s.toResponse(workOrder))
	}

	return responses, nil
}

// SearchWorkOrders searches for work orders based on criteria
func (s *WorkOrderService) SearchWorkOrders(ctx context.Context, criteria maintenanceDomain.WorkOrderSearchCriteria) ([]*WorkOrderResponse, error) {
	workOrders, err := s.workOrderRepo.Search(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search work orders: %w", err)
	}

	var responses []*WorkOrderResponse
	for _, workOrder := range workOrders {
		responses = append(responses, s.toResponse(workOrder))
	}

	return responses, nil
}

// GetOverdueWorkOrders retrieves overdue work orders
func (s *WorkOrderService) GetOverdueWorkOrders(ctx context.Context, tenantID domain.ID) ([]*WorkOrderResponse, error) {
	workOrders, err := s.workOrderRepo.FindOverdueWorkOrders(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get overdue work orders: %w", err)
	}

	var responses []*WorkOrderResponse
	for _, workOrder := range workOrders {
		responses = append(responses, s.toResponse(workOrder))
	}

	return responses, nil
}

// Helper methods

func (s *WorkOrderService) validateCreateRequest(req *CreateWorkOrderRequest) error {
	if req.PropertyID.IsEmpty() {
		return errors.New("property ID is required")
	}
	if req.Title == "" {
		return errors.New("title is required")
	}
	if req.Description == "" {
		return errors.New("description is required")
	}
	if !maintenanceDomain.IsValidMaintenanceCategory(req.Category) {
		return errors.New("invalid category")
	}
	if !maintenanceDomain.IsValidMaintenancePriority(req.Priority) {
		return errors.New("invalid priority")
	}
	if !maintenanceDomain.IsValidWorkOrderType(req.Type) {
		return errors.New("invalid work order type")
	}

	return nil
}

func (s *WorkOrderService) linkWorkOrderToRequest(ctx context.Context, workOrder *maintenanceDomain.WorkOrder, requestID, tenantID domain.ID) error {
	request, err := s.requestRepo.GetByIDWithTenant(ctx, requestID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get maintenance request: %w", err)
	}

	if err := request.CreateWorkOrder(workOrder.ID); err != nil {
		return fmt.Errorf("failed to link work order to request: %w", err)
	}

	return s.requestRepo.Update(ctx, request)
}

func (s *WorkOrderService) completeRelatedMaintenanceRequest(ctx context.Context, workOrder *maintenanceDomain.WorkOrder, tenantID domain.ID) error {
	if workOrder.MaintenanceRequestID.IsEmpty() {
		return nil
	}

	request, err := s.requestRepo.GetByIDWithTenant(ctx, workOrder.MaintenanceRequestID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get maintenance request: %w", err)
	}

	// Only complete if not already completed
	if request.Status != maintenanceDomain.MaintenanceRequestStatusCompleted {
		if err := request.Complete(workOrder.CompletionNotes, workOrder.ActualCost); err != nil {
			return fmt.Errorf("failed to complete maintenance request: %w", err)
		}

		if err := s.requestRepo.Update(ctx, request); err != nil {
			return fmt.Errorf("failed to update maintenance request: %w", err)
		}
	}

	return nil
}

func (s *WorkOrderService) createNextRecurrence(ctx context.Context, workOrder *maintenanceDomain.WorkOrder, tenantID domain.ID) (*maintenanceDomain.WorkOrder, error) {
	if !workOrder.IsRecurring || workOrder.RecurrencePattern == nil {
		return nil, nil
	}

	nextDate := workOrder.GetNextRecurringDate()
	if nextDate == nil {
		return nil, nil
	}

	// Create next work order
	sequence, err := s.workOrderRepo.GetNextSequenceNumber(ctx, workOrder.Category, tenantID)
	if err != nil {
		return nil, err
	}

	nextWorkOrderNumber := maintenanceDomain.GenerateWorkOrderNumber(workOrder.Category, sequence)

	nextCreatedBy := domain.NewID() // Placeholder - should be from authenticated user
	nextWorkOrder := &maintenanceDomain.WorkOrder{
		AggregateRoot:        domain.NewAggregateRoot(domain.NewID(), tenantID, nextCreatedBy),
		WorkOrderNumber:      nextWorkOrderNumber,
		PropertyID:           workOrder.PropertyID,
		Title:                workOrder.Title,
		Description:          workOrder.Description,
		Category:             workOrder.Category,
		Priority:             workOrder.Priority,
		Status:               maintenanceDomain.WorkOrderStatusPending,
		Type:                 workOrder.Type,
		Location:             workOrder.Location,
		AccessInstructions:   workOrder.AccessInstructions,
		ContactPerson:        workOrder.ContactPerson,
		ContactPhone:         workOrder.ContactPhone,
		EstimatedCost:        workOrder.EstimatedCost,
		IsRecurring:          workOrder.IsRecurring,
		RecurrencePattern:    workOrder.RecurrencePattern,
		ParentWorkOrderID:    &workOrder.ID,
		WarrantyPeriod:       workOrder.WarrantyPeriod,
		WarrantyNotes:        workOrder.WarrantyNotes,
		NextScheduledDate:    nextDate,
	}

	if err := s.workOrderRepo.Create(ctx, nextWorkOrder); err != nil {
		return nil, err
	}

	return nextWorkOrder, nil
}

func (s *WorkOrderService) toResponse(workOrder *maintenanceDomain.WorkOrder) *WorkOrderResponse {
	response := &WorkOrderResponse{
		WorkOrder: workOrder,
		IsOverdue: workOrder.IsOverdue(),
		Duration:  workOrder.CalculateDuration(),
	}

	if workOrder.IsRecurring {
		response.NextRecurrenceDate = workOrder.GetNextRecurringDate()
	}

	return response
}

func (s *WorkOrderService) toResponseWithDetails(ctx context.Context, workOrder *maintenanceDomain.WorkOrder, tenantID domain.ID) (*WorkOrderResponse, error) {
	response := s.toResponse(workOrder)

	// Load maintenance request if exists
	if !workOrder.MaintenanceRequestID.IsEmpty() {
		request, err := s.requestRepo.GetByIDWithTenant(ctx, workOrder.MaintenanceRequestID, tenantID)
		if err == nil {
			response.MaintenanceRequest = request
		}
	}

	// Load contractor if assigned
	if workOrder.ContractorID != nil {
		contractor, err := s.contractorRepo.GetByIDWithTenant(ctx, *workOrder.ContractorID, tenantID)
		if err == nil {
			response.Contractor = contractor
		}
	}

	return response, nil
}