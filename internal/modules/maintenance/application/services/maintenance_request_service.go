package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	sharedServices "maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
)

var (
	ErrMaintenanceRequestNotFound           = errors.New("maintenance request not found")
	ErrMaintenanceRequestAlreadyExists      = errors.New("maintenance request already exists")
	ErrInvalidMaintenanceRequestData        = errors.New("invalid maintenance request data")
	ErrUnauthorizedMaintenanceRequestAccess = errors.New("unauthorized access to maintenance request")
	ErrMaintenanceRequestCannotBeDeleted    = errors.New("maintenance request cannot be deleted")
	ErrMaintenanceRequestNotPending         = errors.New("maintenance request is not pending")
	ErrMaintenanceRequestAlreadyCompleted   = errors.New("maintenance request is already completed")
	ErrMaintenanceRequestAlreadyAssigned    = errors.New("maintenance request is already assigned")
	ErrInvalidMaintenanceRequestTransition  = errors.New("invalid maintenance request status transition")
	ErrMaintenanceRequestRequiresApproval   = errors.New("maintenance request requires approval")
	ErrInvalidApprovalData                  = errors.New("invalid approval data")
	ErrInvalidAssignmentData                = errors.New("invalid assignment data")
	ErrInvalidRequestCompletionData         = errors.New("invalid request completion data")
	ErrUnitNotBelongsToProperty             = errors.New("unit does not belong to the specified property")
	ErrUnitNotFound                         = errors.New("unit not found")
	ErrEngagementClosed                     = errors.New("rental engagement is closed for this property; new maintenance requests are not accepted")
)

// UnitValidator provides unit validation for maintenance requests
// This interface allows the maintenance service to validate unit-property relationships
// without tight coupling to the property module
type UnitValidator interface {
	// ValidateUnitBelongsToProperty checks if the specified unit belongs to the property
	ValidateUnitBelongsToProperty(ctx context.Context, unitID, propertyID domain.ID) error
}

// EngagementStatusChecker checks if a closed engagement blocks new maintenance requests.
// When a rental engagement is closed, new maintenance requests are not accepted.
// When paused, requests are still allowed (duty of care).
type EngagementStatusChecker interface {
	IsEngagementClosed(ctx context.Context, propertyID, tenantID domain.ID, engagementType string) (bool, error)
}

type MaintenanceRequestService struct {
	requestRepo       maintenanceDomain.MaintenanceRequestRepository
	workOrderRepo     maintenanceDomain.WorkOrderRepository
	contractorRepo    maintenanceDomain.ContractorRepository
	eventPublisher    domain.EventPublisher
	unitValidator     UnitValidator           // Optional: validates unit belongs to property
	engagementChecker EngagementStatusChecker // Optional: blocks requests for closed engagements
	workflowService   *sharedServices.WorkflowConfigService
}

// NewMaintenanceRequestService creates a new maintenance request service
func NewMaintenanceRequestService(
	requestRepo maintenanceDomain.MaintenanceRequestRepository,
	workOrderRepo maintenanceDomain.WorkOrderRepository,
	contractorRepo maintenanceDomain.ContractorRepository,
	eventPublisher domain.EventPublisher,
) *MaintenanceRequestService {
	return &MaintenanceRequestService{
		requestRepo:    requestRepo,
		workOrderRepo:  workOrderRepo,
		contractorRepo: contractorRepo,
		eventPublisher: eventPublisher,
	}
}

// WithWorkflowConfigService sets the workflow config service for config-driven transition logic.
// When set, GetAvailableTransitions uses the tenant's workflow configuration to determine
// which stages are active. When nil, the legacy hardcoded switch is used as fallback.
func (s *MaintenanceRequestService) WithWorkflowConfigService(svc *sharedServices.WorkflowConfigService) *MaintenanceRequestService {
	s.workflowService = svc
	return s
}

// WithUnitValidator sets the unit validator for the service
// This enables unit-property relationship validation when creating maintenance requests
func (s *MaintenanceRequestService) WithUnitValidator(validator UnitValidator) *MaintenanceRequestService {
	s.unitValidator = validator
	return s
}

// WithEngagementChecker sets the engagement checker for validating engagement status.
// When set, CreateMaintenanceRequest rejects requests for properties with closed rental engagements.
func (s *MaintenanceRequestService) WithEngagementChecker(checker EngagementStatusChecker) *MaintenanceRequestService {
	s.engagementChecker = checker
	return s
}

// Request/Response DTOs

type CreateMaintenanceRequestRequest struct {
	PropertyID          domain.ID                              `json:"property_id" binding:"required"`
	UnitID              *domain.ID                             `json:"unit_id,omitempty"` // Unit ID for multi-unit properties
	RequestorID         domain.ID                              `json:"requestor_id" binding:"required"`
	RequestorType       maintenanceDomain.RequestorType        `json:"requestor_type" binding:"required"`
	Title               string                                 `json:"title" binding:"required"`
	Description         string                                 `json:"description" binding:"required"`
	Category            maintenanceDomain.MaintenanceCategory  `json:"category" binding:"required"`
	Priority            maintenanceDomain.MaintenancePriority  `json:"priority" binding:"required"`
	LocationType        maintenanceDomain.LocationType         `json:"location_type,omitempty"`   // unit, common_area, exterior, building_system
	CostAllocation      maintenanceDomain.CostAllocation       `json:"cost_allocation,omitempty"` // owner, tenant, shared, hoa
	Location            string                                 `json:"location,omitempty"`
	AccessInstructions  string                                 `json:"access_instructions,omitempty"`
	ContactInfo         maintenanceDomain.RequestorContactInfo `json:"contact_info"`
	PreferredDate       *time.Time                             `json:"preferred_date,omitempty"`
	PreferredTimeSlot   *maintenanceDomain.TimeSlot            `json:"preferred_time_slot,omitempty"`
	UrgentBy            *time.Time                             `json:"urgent_by,omitempty"`
	BeforeImages        []string                               `json:"before_images,omitempty"`
	IsRecurring         bool                                   `json:"is_recurring"`
	RecurrencePattern   *maintenanceDomain.RecurrencePattern   `json:"recurrence_pattern,omitempty"`
	IsWarrantyClaim     bool                                   `json:"is_warranty_claim"`
	OriginalWorkOrderID *domain.ID                             `json:"original_work_order_id,omitempty"`
}

type UpdateMaintenanceRequestRequest struct {
	Title              *string                                `json:"title,omitempty"`
	Description        *string                                `json:"description,omitempty"`
	Category           *maintenanceDomain.MaintenanceCategory `json:"category,omitempty"`
	Priority           *maintenanceDomain.MaintenancePriority `json:"priority,omitempty"`
	UnitID             *domain.ID                             `json:"unit_id,omitempty"`         // Unit ID for multi-unit properties
	LocationType       *maintenanceDomain.LocationType        `json:"location_type,omitempty"`   // unit, common_area, exterior, building_system
	CostAllocation     *maintenanceDomain.CostAllocation      `json:"cost_allocation,omitempty"` // owner, tenant, shared, hoa
	Location           *string                                `json:"location,omitempty"`
	AccessInstructions *string                                `json:"access_instructions,omitempty"`
	PreferredDate      *time.Time                             `json:"preferred_date,omitempty"`
	PreferredTimeSlot  *maintenanceDomain.TimeSlot            `json:"preferred_time_slot,omitempty"`
	UrgentBy           *time.Time                             `json:"urgent_by,omitempty"`
	BeforeImages       []string                               `json:"before_images,omitempty"`
}

type ApproveMaintenanceRequestRequest struct {
	ApprovedBy    domain.ID     `json:"approved_by" binding:"required"`
	EstimatedCost *domain.Money `json:"estimated_cost,omitempty"`
	Notes         string        `json:"notes,omitempty"`
}

type RejectMaintenanceRequestRequest struct {
	RejectedBy domain.ID `json:"rejected_by" binding:"required"`
	Reason     string    `json:"reason" binding:"required"`
	Notes      string    `json:"notes,omitempty"`
}

type AssignMaintenanceRequestRequest struct {
	AssignedTo      domain.ID     `json:"assigned_to" binding:"required"`
	AssignedBy      domain.ID     `json:"assigned_by" binding:"required"`
	EstimatedCost   *domain.Money `json:"estimated_cost,omitempty"`
	Notes           string        `json:"notes,omitempty"`
	CreateWorkOrder bool          `json:"create_work_order"`
}

type CompleteMaintenanceRequestRequest struct {
	CompletionNotes string        `json:"completion_notes" binding:"required"`
	ActualCost      *domain.Money `json:"actual_cost,omitempty"`
	AfterImages     []string      `json:"after_images,omitempty"`
	WorkPerformed   string        `json:"work_performed,omitempty"`
}

type SetSatisfactionRatingRequest struct {
	Rating   int    `json:"rating" binding:"required,min=1,max=5"`
	Feedback string `json:"feedback"`
}

// TransitionAction represents the available status transition actions
type TransitionAction string

const (
	// New transitions
	TransitionActionStartReview     TransitionAction = "start_review"
	TransitionActionStartAssessment TransitionAction = "start_assessment"
	TransitionActionPutOnHold       TransitionAction = "put_on_hold"
	TransitionActionResume          TransitionAction = "resume"
	TransitionActionRequireFollowUp TransitionAction = "require_follow_up"
	TransitionActionStartWork       TransitionAction = "start_work"
	TransitionActionSchedule        TransitionAction = "schedule"

	// Existing transitions (for unified API)
	TransitionActionApprove  TransitionAction = "approve"
	TransitionActionReject   TransitionAction = "reject"
	TransitionActionAssign   TransitionAction = "assign"
	TransitionActionComplete TransitionAction = "complete"
	TransitionActionCancel   TransitionAction = "cancel"
)

// maintenanceStageToActionMap maps a target stage ID (as returned by the workflow engine)
// to the TransitionAction that triggers entry into that stage. This bridges the pipeline
// engine's stage-based language to the maintenance module's action-based API.
var maintenanceStageToActionMap = map[string]TransitionAction{
	"reviewing":   TransitionActionStartReview,
	"assessing":   TransitionActionStartAssessment,
	"approved":    TransitionActionApprove,
	"assigned":    TransitionActionAssign,
	"scheduled":   TransitionActionSchedule,
	"in_progress": TransitionActionStartWork,
	"completed":   TransitionActionComplete,
}

// TransitionMaintenanceRequestRequest is the unified request for status transitions
type TransitionMaintenanceRequestRequest struct {
	Action TransitionAction `json:"action" binding:"required"`
	Reason string           `json:"reason,omitempty"` // For reject, cancel, put_on_hold, require_follow_up

	// For approve action
	EstimatedCost *domain.Money `json:"estimated_cost,omitempty"`

	// For assign action
	AssignedTo      *domain.ID `json:"assigned_to,omitempty"`
	CreateWorkOrder bool       `json:"create_work_order,omitempty"`

	// For complete action
	CompletionNotes string        `json:"completion_notes,omitempty"`
	ActualCost      *domain.Money `json:"actual_cost,omitempty"`
	AfterImages     []string      `json:"after_images,omitempty"`
}

type MaintenanceRequestResponse struct {
	*maintenanceDomain.MaintenanceRequest
	IsOverdue    bool                         `json:"is_overdue"`
	PropertyName string                       `json:"property_name"`
	UnitNumber   string                       `json:"unit_number,omitempty"`
	WorkOrder    *maintenanceDomain.WorkOrder `json:"work_order,omitempty"`
}

// Core service methods

// computeConfigDrivenTransitions derives available actions from an EffectiveWorkflow.
// It implements the mapping described in the migration guide:
//  1. Forward transition — next active stage → mapped action.
//  2. Universal transitions (on_hold, reject, cancel) — from any non-terminal state.
//  3. Suspendable override — on_hold status yields resume + cancel only.
//  4. Follow-up loop override — follow_up status yields start_work + complete only.
func (s *MaintenanceRequestService) computeConfigDrivenTransitions(
	status maintenanceDomain.MaintenanceRequestStatus,
	workflow *domain.EffectiveWorkflow,
) []TransitionAction {
	// The on_hold status is a suspendable special case: resume or cancel only.
	if status == maintenanceDomain.MaintenanceRequestStatusOnHold {
		return []TransitionAction{TransitionActionResume, TransitionActionCancel}
	}

	// The follow_up status is a loop special case not modelled in the linear pipeline.
	if status == maintenanceDomain.MaintenanceRequestStatusFollowUp {
		return []TransitionAction{TransitionActionStartWork, TransitionActionComplete}
	}

	statusStr := string(status)

	// Terminal states have no transitions.
	if workflow.IsTerminal(statusStr) {
		return []TransitionAction{}
	}

	// The completed status can only lead to the follow_up loop, not back through the pipeline.
	// Check this before computing the forward stage so we don't include the pipeline's next
	// stage after "completed" (which would be "closed" in the workflow definition).
	if status == maintenanceDomain.MaintenanceRequestStatusCompleted {
		return []TransitionAction{TransitionActionRequireFollowUp}
	}

	var actions []TransitionAction

	// Forward transition: compute the next active stage and map it to an action.
	if next := workflow.NextActiveStage(statusStr); next != "" {
		if action, ok := maintenanceStageToActionMap[next]; ok {
			actions = append(actions, action)
		} else {
			// Fallback: use the stage ID directly as an action name.
			actions = append(actions, TransitionAction(next))
		}
	}

	// Universal transitions are available from any non-terminal state.
	// The workflow definition stores them as stage/state IDs (e.g. "rejected", "cancelled",
	// "on_hold"). Map them to their corresponding TransitionAction values.
	universalActionMap := map[string]TransitionAction{
		"rejected":  TransitionActionReject,
		"cancelled": TransitionActionCancel,
		"on_hold":   TransitionActionPutOnHold,
	}
	for _, ut := range workflow.UniversalTransitions {
		if action, ok := universalActionMap[ut]; ok {
			actions = append(actions, action)
		}
	}

	return actions
}

// hardcodedTransitions is the original ~70-line switch retained as a fallback when
// WorkflowConfigService is not configured or workflow resolution fails.
// Do not remove: it ensures backward compatibility in all deployment configurations.
func (s *MaintenanceRequestService) hardcodedTransitions(status maintenanceDomain.MaintenanceRequestStatus) []TransitionAction {
	switch status {
	case maintenanceDomain.MaintenanceRequestStatusSubmitted:
		return []TransitionAction{
			TransitionActionStartReview,
			TransitionActionStartAssessment,
			TransitionActionApprove,
			TransitionActionReject,
			TransitionActionPutOnHold,
			TransitionActionCancel,
		}
	case maintenanceDomain.MaintenanceRequestStatusReviewing:
		return []TransitionAction{
			TransitionActionStartAssessment,
			TransitionActionApprove,
			TransitionActionReject,
			TransitionActionPutOnHold,
			TransitionActionCancel,
		}
	case maintenanceDomain.MaintenanceRequestStatusAssessing:
		return []TransitionAction{
			TransitionActionApprove,
			TransitionActionReject,
			TransitionActionPutOnHold,
			TransitionActionCancel,
		}
	case maintenanceDomain.MaintenanceRequestStatusApproved:
		return []TransitionAction{
			TransitionActionAssign,
			TransitionActionPutOnHold,
			TransitionActionCancel,
		}
	case maintenanceDomain.MaintenanceRequestStatusAssigned:
		return []TransitionAction{
			TransitionActionStartWork,
			TransitionActionPutOnHold,
			TransitionActionCancel,
		}
	case maintenanceDomain.MaintenanceRequestStatusScheduled:
		return []TransitionAction{
			TransitionActionStartWork,
			TransitionActionPutOnHold,
			TransitionActionCancel,
		}
	case maintenanceDomain.MaintenanceRequestStatusInProgress:
		return []TransitionAction{
			TransitionActionComplete,
			TransitionActionPutOnHold,
			TransitionActionCancel,
		}
	case maintenanceDomain.MaintenanceRequestStatusOnHold:
		return []TransitionAction{
			TransitionActionResume,
			TransitionActionCancel,
		}
	case maintenanceDomain.MaintenanceRequestStatusCompleted:
		return []TransitionAction{
			TransitionActionRequireFollowUp,
		}
	case maintenanceDomain.MaintenanceRequestStatusFollowUp:
		return []TransitionAction{
			TransitionActionStartWork,
			TransitionActionComplete,
		}
	default:
		return []TransitionAction{}
	}
}

// containsTransitionAction reports whether action appears in the list.
func containsTransitionAction(list []TransitionAction, action TransitionAction) bool {
	for _, a := range list {
		if a == action {
			return true
		}
	}
	return false
}

// PropertyNameLookup is an interface for looking up property names
// This is optional functionality that some repositories may implement
type PropertyNameLookup interface {
	GetPropertyNames(ctx context.Context, propertyIDs []domain.ID) (map[domain.ID]string, error)
}

// UnitNumberLookup is an interface for looking up unit numbers
// This is optional functionality that some repositories may implement
type UnitNumberLookup interface {
	GetUnitNumbers(ctx context.Context, unitIDs []domain.ID) (map[domain.ID]string, error)
}

// Query methods

// enrichWithPropertyNames adds property names and unit numbers to maintenance request responses
func (s *MaintenanceRequestService) enrichWithPropertyNames(ctx context.Context, requests []*maintenanceDomain.MaintenanceRequest) ([]*MaintenanceRequestResponse, error) {
	// Collect property IDs and unit IDs for lookup
	propertyIDs := make([]domain.ID, 0, len(requests))
	unitIDs := make([]domain.ID, 0)
	for _, req := range requests {
		propertyIDs = append(propertyIDs, req.PropertyID)
		if req.UnitID != nil && !req.UnitID.IsEmpty() {
			unitIDs = append(unitIDs, *req.UnitID)
		}
	}

	// Try to lookup property names if repository supports it
	propertyNames := make(map[domain.ID]string)
	if lookup, ok := s.requestRepo.(PropertyNameLookup); ok && len(propertyIDs) > 0 {
		names, err := lookup.GetPropertyNames(ctx, propertyIDs)
		if err == nil {
			propertyNames = names
		}
	}

	// Try to lookup unit numbers if repository supports it
	unitNumbers := make(map[domain.ID]string)
	if lookup, ok := s.requestRepo.(UnitNumberLookup); ok && len(unitIDs) > 0 {
		numbers, err := lookup.GetUnitNumbers(ctx, unitIDs)
		if err == nil {
			unitNumbers = numbers
		}
	}

	// Initialize as empty array to avoid null in JSON response
	responses := make([]*MaintenanceRequestResponse, 0)
	for _, request := range requests {
		resp := s.toResponse(request)
		if name, ok := propertyNames[request.PropertyID]; ok {
			resp.PropertyName = name
		}
		if request.UnitID != nil && !request.UnitID.IsEmpty() {
			if number, ok := unitNumbers[*request.UnitID]; ok {
				resp.UnitNumber = number
			}
		}
		responses = append(responses, resp)
	}

	return responses, nil
}

// Helper methods

func (s *MaintenanceRequestService) validateCreateRequest(req *CreateMaintenanceRequestRequest) error {
	if req.PropertyID.IsEmpty() {
		return errors.New("property ID is required")
	}
	if req.RequestorID.IsEmpty() {
		return errors.New("requestor ID is required")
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
	if !maintenanceDomain.IsValidRequestorType(req.RequestorType) {
		return errors.New("invalid requestor type")
	}
	// Validate location type if provided
	if req.LocationType != "" && !maintenanceDomain.IsValidLocationType(req.LocationType) {
		return errors.New("invalid location type")
	}
	// Validate cost allocation if provided
	if req.CostAllocation != "" && !maintenanceDomain.IsValidCostAllocation(req.CostAllocation) {
		return errors.New("invalid cost allocation")
	}

	return nil
}

func (s *MaintenanceRequestService) createWorkOrderForRequest(ctx context.Context, request *maintenanceDomain.MaintenanceRequest, tenantID domain.ID) (*maintenanceDomain.WorkOrder, error) {
	// Generate work order number
	sequence, err := s.workOrderRepo.GetNextSequenceNumber(ctx, request.Category, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get work order sequence: %w", err)
	}

	workOrderNumber := maintenanceDomain.GenerateWorkOrderNumber(request.Category, sequence)

	// Create work order
	createdBy := domain.NewID() // Placeholder - should be from authenticated user
	workOrder := &maintenanceDomain.WorkOrder{
		AggregateRoot:        domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy),
		WorkOrderNumber:      workOrderNumber,
		MaintenanceRequestID: request.ID,
		PropertyID:           request.PropertyID,
		Title:                request.Title,
		Description:          request.Description,
		Category:             request.Category,
		Priority:             request.Priority,
		Status:               maintenanceDomain.WorkOrderStatusPending,
		// Type:                 maintenanceDomain.WorkOrderTypeReactive, // Commented out - database column doesn't exist yet
		Location:           request.Location,
		AccessInstructions: request.AccessInstructions,
		EstimatedCost:      domain.Money{Amount: 0, Currency: "XOF"}, // Default, will be updated
	}

	if request.EstimatedCost != nil {
		workOrder.EstimatedCost = *request.EstimatedCost
	}

	// Assign contractor if request is already assigned
	if request.AssignedTo != nil {
		workOrder.ContractorID = request.AssignedTo
		workOrder.AssignedBy = request.AssignedBy
		workOrder.AssignedAt = request.AssignedAt
		workOrder.Status = maintenanceDomain.WorkOrderStatusAssigned
	}

	// Save work order
	if err := s.workOrderRepo.Create(ctx, workOrder); err != nil {
		return nil, fmt.Errorf("failed to create work order: %w", err)
	}

	// Publish WorkOrderCreatedEvent for KPI tracking and other consumers
	if s.eventPublisher != nil {
		createdEvent := maintenanceDomain.NewWorkOrderCreatedEvent(
			workOrder.ID,
			tenantID,
			createdBy,
			&request.ID,
			workOrder.PropertyID,
			workOrder.Category,
			workOrder.Priority,
			maintenanceDomain.WorkOrderTypeReactive, // Default type for auto-created work orders
		)
		s.eventPublisher.PublishEvent(ctx, &createdEvent)

		// Publish WorkOrderStatusChangedEvent for KPI tracking
		// New work orders start with "pending" status (or "assigned" if contractor is already assigned)
		statusChangedEvent := maintenanceDomain.NewWorkOrderStatusChangedEvent(
			workOrder.ID,
			tenantID,
			workOrder.PropertyID,
			createdBy,
			"",               // oldStatus is empty for new work orders
			workOrder.Status, // newStatus is either pending or assigned
			"work_order_created",
		)
		s.eventPublisher.PublishEvent(ctx, &statusChangedEvent)

		// If the work order was immediately assigned, also publish WorkOrderAssignedEvent
		if workOrder.Status == maintenanceDomain.WorkOrderStatusAssigned {
			assignedEvent := maintenanceDomain.NewWorkOrderAssignedEvent(
				workOrder.ID,
				tenantID,
				createdBy,
				*workOrder.ContractorID,
				*workOrder.AssignedBy,
			)
			s.eventPublisher.PublishEvent(ctx, &assignedEvent)
		}
	}

	// Update request with work order ID
	if err := request.CreateWorkOrder(workOrder.ID); err != nil {
		return nil, fmt.Errorf("failed to link work order to request: %w", err)
	}

	if err := s.requestRepo.Update(ctx, request); err != nil {
		return nil, fmt.Errorf("failed to update request with work order: %w", err)
	}

	return workOrder, nil
}

func (s *MaintenanceRequestService) toResponse(request *maintenanceDomain.MaintenanceRequest) *MaintenanceRequestResponse {
	return &MaintenanceRequestResponse{
		MaintenanceRequest: request,
		IsOverdue:          request.IsOverdue(),
	}
}
