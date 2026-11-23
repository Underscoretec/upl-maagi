package services

import (
	"context"
	"errors"
	"fmt"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// CreateMaintenanceRequest creates a new maintenance request
func (s *MaintenanceRequestService) CreateMaintenanceRequest(ctx context.Context, req *CreateMaintenanceRequestRequest, tenantID domain.ID) (*MaintenanceRequestResponse, error) {
	// Validate request
	if err := s.validateCreateRequest(req); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMaintenanceRequestData, err)
	}

	// Validate unit belongs to property if unit is specified
	if req.UnitID != nil && !req.UnitID.IsEmpty() && s.unitValidator != nil {
		if err := s.unitValidator.ValidateUnitBelongsToProperty(ctx, *req.UnitID, req.PropertyID); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUnitNotBelongsToProperty, err)
		}
	}

	// Check if the rental engagement for this property is closed.
	// Closed engagements block new maintenance requests.
	// Paused engagements still allow requests (duty of care for existing tenants).
	if s.engagementChecker != nil {
		closed, err := s.engagementChecker.IsEngagementClosed(ctx, req.PropertyID, tenantID, "rental")
		if err != nil {
			// Non-fatal: if we can't check, allow the request (fail open for maintenance)
			fmt.Printf("Warning: failed to check engagement status for maintenance request: %v\n", err)
		} else if closed {
			return nil, ErrEngagementClosed
		}
	}

	// Create maintenance request entity. createdBy = the authenticated user (set on the context by the
	// auth middleware), else the requestor. It used to be a random id, so every request and its
	// maintenance.request.created event named an author that did not exist, and the real-time
	// streams (which match the event's user_id) dropped them.
	createdBy := req.RequestorID
	if uid, err := domain.ParseID(database.UserIDFromContext(ctx)); err == nil && !uid.IsEmpty() {
		createdBy = uid
	}
	request := &maintenanceDomain.MaintenanceRequest{
		AggregateRoot:       domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy),
		PropertyID:          req.PropertyID,
		UnitID:              req.UnitID,
		RequestorID:         req.RequestorID,
		RequestorType:       req.RequestorType,
		Title:               req.Title,
		Description:         req.Description,
		Category:            req.Category,
		Priority:            req.Priority,
		Status:              maintenanceDomain.MaintenanceRequestStatusSubmitted,
		LocationType:        req.LocationType,
		CostAllocation:      req.CostAllocation,
		Location:            req.Location,
		AccessInstructions:  req.AccessInstructions,
		ContactInfo:         req.ContactInfo,
		PreferredDate:       req.PreferredDate,
		PreferredTimeSlot:   req.PreferredTimeSlot,
		UrgentBy:            req.UrgentBy,
		BeforeImages:        req.BeforeImages,
		IsRecurring:         req.IsRecurring,
		RecurrencePattern:   req.RecurrencePattern,
		IsWarrantyClaim:     req.IsWarrantyClaim,
		OriginalWorkOrderID: req.OriginalWorkOrderID,
	}

	// Set default location type if not specified
	if request.LocationType == "" {
		request.LocationType = maintenanceDomain.LocationTypeUnit
	}

	// Set default cost allocation if not specified
	if request.CostAllocation == "" {
		request.CostAllocation = maintenanceDomain.CostAllocationOwner
	}

	// Validate the domain entity
	if err := request.IsValid(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMaintenanceRequestData, err)
	}

	// Determine if approval is required (high priority or high cost requests)
	if req.Priority == maintenanceDomain.MaintenancePriorityHigh ||
		req.Priority == maintenanceDomain.MaintenancePriorityUrgent {
		request.ApprovalRequired = true
	}

	// Save to repository
	if err := s.requestRepo.Create(ctx, request); err != nil {
		return nil, fmt.Errorf("failed to create maintenance request: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		event := maintenanceDomain.NewMaintenanceRequestCreatedEvent(
			request.ID, tenantID, createdBy, request.PropertyID, request.RequestorID,
			request.Category, request.Priority, request.IsEmergency(),
		)
		if err := s.eventPublisher.PublishEvent(ctx, &event); err != nil {
			// Log error but don't fail the request creation
			// The outbox processor will retry failed events
			fmt.Printf("Warning: failed to publish maintenance request created event: %v\n", err)
		}
	}

	// Automatically create work order for the request (unless approval required)
	// This enables immediate KPI tracking and dashboard updates
	var workOrder *maintenanceDomain.WorkOrder

	if !request.ApprovalRequired {
		// Auto-create work order for requests that don't require approval
		// If creation fails, the work order can be created later via assignment
		workOrder, _ = s.createWorkOrderForRequest(ctx, request, tenantID)
	}

	// Return response with work order if created
	response := s.toResponse(request)
	response.WorkOrder = workOrder
	return response, nil
}

// UpdateMaintenanceRequest updates an existing maintenance request
func (s *MaintenanceRequestService) UpdateMaintenanceRequest(ctx context.Context, requestID domain.ID, req *UpdateMaintenanceRequestRequest, tenantID domain.ID) (*MaintenanceRequestResponse, error) {
	// Retrieve existing request
	request, err := s.requestRepo.GetByIDWithTenant(ctx, requestID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrMaintenanceRequestNotFound
		}
		return nil, fmt.Errorf("failed to get maintenance request: %w", err)
	}

	// Check if request can be updated
	if request.Status == maintenanceDomain.MaintenanceRequestStatusCompleted ||
		request.Status == maintenanceDomain.MaintenanceRequestStatusCancelled {
		return nil, ErrMaintenanceRequestAlreadyCompleted
	}

	// Validate unit belongs to property if unit is being changed
	if req.UnitID != nil && !req.UnitID.IsEmpty() && s.unitValidator != nil {
		if err := s.unitValidator.ValidateUnitBelongsToProperty(ctx, *req.UnitID, request.PropertyID); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUnitNotBelongsToProperty, err)
		}
	}

	// Validate location type if provided
	if req.LocationType != nil && !maintenanceDomain.IsValidLocationType(*req.LocationType) {
		return nil, fmt.Errorf("%w: invalid location type", ErrInvalidMaintenanceRequestData)
	}

	// Validate cost allocation if provided
	if req.CostAllocation != nil && !maintenanceDomain.IsValidCostAllocation(*req.CostAllocation) {
		return nil, fmt.Errorf("%w: invalid cost allocation", ErrInvalidMaintenanceRequestData)
	}

	// Apply updates
	if req.Title != nil {
		request.Title = *req.Title
	}
	if req.Description != nil {
		request.Description = *req.Description
	}
	if req.Category != nil {
		request.Category = *req.Category
	}
	if req.Priority != nil {
		request.Priority = *req.Priority
	}
	if req.UnitID != nil {
		request.UnitID = req.UnitID
	}
	if req.LocationType != nil {
		request.LocationType = *req.LocationType
	}
	if req.CostAllocation != nil {
		request.CostAllocation = *req.CostAllocation
	}
	if req.Location != nil {
		request.Location = *req.Location
	}
	if req.AccessInstructions != nil {
		request.AccessInstructions = *req.AccessInstructions
	}
	if req.PreferredDate != nil {
		request.PreferredDate = req.PreferredDate
	}
	if req.PreferredTimeSlot != nil {
		request.PreferredTimeSlot = req.PreferredTimeSlot
	}
	if req.UrgentBy != nil {
		request.UrgentBy = req.UrgentBy
	}
	if req.BeforeImages != nil {
		request.BeforeImages = req.BeforeImages
	}

	// Validate updated entity
	if err := request.IsValid(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMaintenanceRequestData, err)
	}

	// Save changes
	if err := s.requestRepo.Update(ctx, request); err != nil {
		return nil, fmt.Errorf("failed to update maintenance request: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		updatedBy := domain.NewID() // Placeholder - should be from authenticated user
		event := maintenanceDomain.NewMaintenanceRequestUpdatedEvent(
			request.ID, tenantID, updatedBy,
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	resp := s.toResponse(request)

	// Enrich with property name
	if lookup, ok := s.requestRepo.(PropertyNameLookup); ok {
		if names, err := lookup.GetPropertyNames(ctx, []domain.ID{request.PropertyID}); err == nil {
			if name, ok := names[request.PropertyID]; ok {
				resp.PropertyName = name
			}
		}
	}

	// Enrich with unit number
	if request.UnitID != nil && !request.UnitID.IsEmpty() {
		if lookup, ok := s.requestRepo.(UnitNumberLookup); ok {
			if numbers, err := lookup.GetUnitNumbers(ctx, []domain.ID{*request.UnitID}); err == nil {
				if number, ok := numbers[*request.UnitID]; ok {
					resp.UnitNumber = number
				}
			}
		}
	}

	return resp, nil
}

// ApproveMaintenanceRequest approves a maintenance request
func (s *MaintenanceRequestService) ApproveMaintenanceRequest(ctx context.Context, requestID domain.ID, req *ApproveMaintenanceRequestRequest, tenantID domain.ID) (*MaintenanceRequestResponse, error) {
	// Retrieve existing request
	request, err := s.requestRepo.GetByIDWithTenant(ctx, requestID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrMaintenanceRequestNotFound
		}
		return nil, fmt.Errorf("failed to get maintenance request: %w", err)
	}

	// Approve the request
	if err := request.Approve(req.ApprovedBy, req.EstimatedCost); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidApprovalData, err)
	}

	// Save changes
	if err := s.requestRepo.Update(ctx, request); err != nil {
		return nil, fmt.Errorf("failed to approve maintenance request: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		approvedByUser := domain.NewID() // Placeholder - should be from authenticated user
		event := maintenanceDomain.NewMaintenanceRequestApprovedEvent(
			request.ID, tenantID, approvedByUser, req.ApprovedBy,
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	return s.toResponse(request), nil
}

// RejectMaintenanceRequest rejects a maintenance request
func (s *MaintenanceRequestService) RejectMaintenanceRequest(ctx context.Context, requestID domain.ID, req *RejectMaintenanceRequestRequest, tenantID domain.ID) (*MaintenanceRequestResponse, error) {
	// Retrieve existing request
	request, err := s.requestRepo.GetByIDWithTenant(ctx, requestID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrMaintenanceRequestNotFound
		}
		return nil, fmt.Errorf("failed to get maintenance request: %w", err)
	}

	// Reject the request
	if err := request.Reject(req.RejectedBy, req.Reason); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidApprovalData, err)
	}

	// Save changes
	if err := s.requestRepo.Update(ctx, request); err != nil {
		return nil, fmt.Errorf("failed to reject maintenance request: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		rejectedByUser := domain.NewID() // Placeholder - should be from authenticated user
		event := maintenanceDomain.NewMaintenanceRequestRejectedEvent(
			request.ID, tenantID, rejectedByUser, req.RejectedBy, req.Reason,
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	return s.toResponse(request), nil
}

// AssignMaintenanceRequest assigns a maintenance request to a worker/contractor
func (s *MaintenanceRequestService) AssignMaintenanceRequest(ctx context.Context, requestID domain.ID, req *AssignMaintenanceRequestRequest, tenantID domain.ID) (*MaintenanceRequestResponse, error) {
	// Retrieve existing request
	request, err := s.requestRepo.GetByIDWithTenant(ctx, requestID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrMaintenanceRequestNotFound
		}
		return nil, fmt.Errorf("failed to get maintenance request: %w", err)
	}

	// Assign the request
	if err := request.Assign(req.AssignedTo, req.AssignedBy); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidAssignmentData, err)
	}

	// Update estimated cost if provided
	if req.EstimatedCost != nil {
		request.EstimatedCost = req.EstimatedCost
	}

	// Save changes
	if err := s.requestRepo.Update(ctx, request); err != nil {
		return nil, fmt.Errorf("failed to assign maintenance request: %w", err)
	}

	var workOrder *maintenanceDomain.WorkOrder
	// Create work order if requested
	if req.CreateWorkOrder {
		workOrder, err = s.createWorkOrderForRequest(ctx, request, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to create work order: %w", err)
		}
	}

	// Publish domain event
	if s.eventPublisher != nil {
		assignedByUser := domain.NewID() // Placeholder - should be from authenticated user
		event := maintenanceDomain.NewMaintenanceRequestAssignedEvent(
			request.ID, tenantID, assignedByUser, req.AssignedTo, req.AssignedBy,
			func() *domain.ID {
				if workOrder != nil {
					return &workOrder.ID
				}
				return nil
			}(),
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	response := s.toResponse(request)
	response.WorkOrder = workOrder
	return response, nil
}

// CompleteMaintenanceRequest marks a maintenance request as completed
func (s *MaintenanceRequestService) CompleteMaintenanceRequest(ctx context.Context, requestID domain.ID, req *CompleteMaintenanceRequestRequest, tenantID domain.ID) (*MaintenanceRequestResponse, error) {
	// Retrieve existing request
	request, err := s.requestRepo.GetByIDWithTenant(ctx, requestID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrMaintenanceRequestNotFound
		}
		return nil, fmt.Errorf("failed to get maintenance request: %w", err)
	}

	// Complete the request
	if err := request.Complete(req.CompletionNotes, req.ActualCost); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidRequestCompletionData, err)
	}

	// Add after images if provided
	if len(req.AfterImages) > 0 {
		request.AfterImages = req.AfterImages
	}

	// Save changes
	if err := s.requestRepo.Update(ctx, request); err != nil {
		return nil, fmt.Errorf("failed to complete maintenance request: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		completedByUser := domain.NewID() // Placeholder - should be from authenticated user
		event := maintenanceDomain.NewMaintenanceRequestCompletedEvent(
			request.ID, tenantID, completedByUser, *request.CompletedAt, req.ActualCost,
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	return s.toResponse(request), nil
}

// CancelMaintenanceRequest cancels a maintenance request
func (s *MaintenanceRequestService) CancelMaintenanceRequest(ctx context.Context, requestID domain.ID, reason string, tenantID domain.ID) (*MaintenanceRequestResponse, error) {
	// Retrieve existing request
	request, err := s.requestRepo.GetByIDWithTenant(ctx, requestID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrMaintenanceRequestNotFound
		}
		return nil, fmt.Errorf("failed to get maintenance request: %w", err)
	}

	// Cancel the request
	if err := request.Cancel(reason); err != nil {
		return nil, fmt.Errorf("failed to cancel maintenance request: %w", err)
	}

	// Save changes
	if err := s.requestRepo.Update(ctx, request); err != nil {
		return nil, fmt.Errorf("failed to cancel maintenance request: %w", err)
	}

	// Publish domain event
	if s.eventPublisher != nil {
		cancelledByUser := domain.NewID() // Placeholder - should be from authenticated user
		event := maintenanceDomain.NewMaintenanceRequestCancelledEvent(
			request.ID, tenantID, cancelledByUser, reason,
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	return s.toResponse(request), nil
}

// SetSatisfactionRating sets customer satisfaction rating for a completed request
func (s *MaintenanceRequestService) SetSatisfactionRating(ctx context.Context, requestID domain.ID, req *SetSatisfactionRatingRequest, tenantID domain.ID) (*MaintenanceRequestResponse, error) {
	// Retrieve existing request
	request, err := s.requestRepo.GetByIDWithTenant(ctx, requestID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrMaintenanceRequestNotFound
		}
		return nil, fmt.Errorf("failed to get maintenance request: %w", err)
	}

	// Set satisfaction rating
	if err := request.SetSatisfactionRating(req.Rating, req.Feedback); err != nil {
		return nil, fmt.Errorf("failed to set satisfaction rating: %w", err)
	}

	// Save changes
	if err := s.requestRepo.Update(ctx, request); err != nil {
		return nil, fmt.Errorf("failed to update satisfaction rating: %w", err)
	}

	return s.toResponse(request), nil
}

// TransitionMaintenanceRequest performs a status transition using the unified transition API
// This method consolidates all status transitions into a single endpoint
func (s *MaintenanceRequestService) TransitionMaintenanceRequest(ctx context.Context, requestID domain.ID, req *TransitionMaintenanceRequestRequest, userID, tenantID domain.ID) (*MaintenanceRequestResponse, error) {
	// Retrieve existing request
	request, err := s.requestRepo.GetByIDWithTenant(ctx, requestID, tenantID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, ErrMaintenanceRequestNotFound
		}
		return nil, fmt.Errorf("failed to get maintenance request: %w", err)
	}

	// Pre-validate: verify the requested action is allowed by the tenant's workflow config.
	// This ensures that if a tenant has disabled certain stages, transitions into those
	// stages are rejected before the switch dispatch even runs.
	available := s.GetAvailableTransitions(ctx, request.Status, tenantID)
	if !containsTransitionAction(available, req.Action) {
		return nil, fmt.Errorf("%w: action '%s' not available from status '%s'",
			ErrInvalidMaintenanceRequestTransition, req.Action, request.Status)
	}

	var workOrder *maintenanceDomain.WorkOrder

	// Execute the requested action
	switch req.Action {
	case TransitionActionStartReview:
		if err := request.StartReview(userID); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidMaintenanceRequestTransition, err)
		}

	case TransitionActionStartAssessment:
		if err := request.StartAssessment(userID); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidMaintenanceRequestTransition, err)
		}

	case TransitionActionPutOnHold:
		if req.Reason == "" {
			return nil, fmt.Errorf("%w: reason is required for put_on_hold action", ErrInvalidMaintenanceRequestData)
		}
		if err := request.PutOnHold(req.Reason); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidMaintenanceRequestTransition, err)
		}

	case TransitionActionResume:
		if err := request.Resume(); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidMaintenanceRequestTransition, err)
		}

	case TransitionActionRequireFollowUp:
		if req.Reason == "" {
			return nil, fmt.Errorf("%w: reason is required for require_follow_up action", ErrInvalidMaintenanceRequestData)
		}
		if err := request.RequireFollowUp(req.Reason); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidMaintenanceRequestTransition, err)
		}

	case TransitionActionStartWork:
		if err := request.StartWork(); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidMaintenanceRequestTransition, err)
		}

	case TransitionActionApprove:
		if err := request.Approve(userID, req.EstimatedCost); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidApprovalData, err)
		}

	case TransitionActionReject:
		if req.Reason == "" {
			return nil, fmt.Errorf("%w: reason is required for reject action", ErrInvalidMaintenanceRequestData)
		}
		if err := request.Reject(userID, req.Reason); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidApprovalData, err)
		}

	case TransitionActionAssign:
		if req.AssignedTo == nil || req.AssignedTo.IsEmpty() {
			return nil, fmt.Errorf("%w: assigned_to is required for assign action", ErrInvalidAssignmentData)
		}
		if err := request.Assign(*req.AssignedTo, userID); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidAssignmentData, err)
		}
		if req.EstimatedCost != nil {
			request.EstimatedCost = req.EstimatedCost
		}
		// Create work order if requested
		if req.CreateWorkOrder {
			workOrder, err = s.createWorkOrderForRequest(ctx, request, tenantID)
			if err != nil {
				return nil, fmt.Errorf("failed to create work order: %w", err)
			}
		}

	case TransitionActionComplete:
		if req.CompletionNotes == "" {
			return nil, fmt.Errorf("%w: completion_notes is required for complete action", ErrInvalidRequestCompletionData)
		}
		if err := request.Complete(req.CompletionNotes, req.ActualCost); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidRequestCompletionData, err)
		}
		if len(req.AfterImages) > 0 {
			request.AfterImages = req.AfterImages
		}

	case TransitionActionCancel:
		if req.Reason == "" {
			return nil, fmt.Errorf("%w: reason is required for cancel action", ErrInvalidMaintenanceRequestData)
		}
		if err := request.Cancel(req.Reason); err != nil {
			return nil, fmt.Errorf("failed to cancel maintenance request: %w", err)
		}

	default:
		return nil, fmt.Errorf("%w: unknown action '%s'", ErrInvalidMaintenanceRequestData, req.Action)
	}

	// Save changes
	if err := s.requestRepo.Update(ctx, request); err != nil {
		return nil, fmt.Errorf("failed to update maintenance request: %w", err)
	}

	// Publish domain event based on action (simplified - can be expanded per action)
	if s.eventPublisher != nil {
		event := maintenanceDomain.NewMaintenanceRequestUpdatedEvent(
			request.ID, tenantID, userID,
		)
		s.eventPublisher.PublishEvent(ctx, &event)
	}

	response := s.toResponse(request)
	response.WorkOrder = workOrder
	return response, nil
}
