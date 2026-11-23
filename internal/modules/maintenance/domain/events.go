package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// Maintenance Request Events

// MaintenanceRequestCreatedEvent is published when a maintenance request is created
type MaintenanceRequestCreatedEvent struct {
	domain.BaseDomainEvent
	PropertyID    domain.ID                 `json:"property_id"`
	RequestorID   domain.ID                 `json:"requestor_id"`
	Category      MaintenanceCategory       `json:"category"`
	Priority      MaintenancePriority       `json:"priority"`
	IsEmergency   bool                      `json:"is_emergency"`
}

// MaintenanceRequestUpdatedEvent is published when a maintenance request is updated
type MaintenanceRequestUpdatedEvent struct {
	domain.BaseDomainEvent
}

// MaintenanceRequestApprovedEvent is published when a maintenance request is approved
type MaintenanceRequestApprovedEvent struct {
	domain.BaseDomainEvent
	ApprovedBy domain.ID `json:"approved_by"`
}

// MaintenanceRequestRejectedEvent is published when a maintenance request is rejected
type MaintenanceRequestRejectedEvent struct {
	domain.BaseDomainEvent
	RejectedBy domain.ID `json:"rejected_by"`
	Reason     string    `json:"reason"`
}

// MaintenanceRequestAssignedEvent is published when a maintenance request is assigned
type MaintenanceRequestAssignedEvent struct {
	domain.BaseDomainEvent
	AssignedTo  domain.ID  `json:"assigned_to"`
	AssignedBy  domain.ID  `json:"assigned_by"`
	WorkOrderID *domain.ID `json:"work_order_id,omitempty"`
}

// MaintenanceRequestCompletedEvent is published when a maintenance request is completed
type MaintenanceRequestCompletedEvent struct {
	domain.BaseDomainEvent
	CompletedAt time.Time     `json:"completed_at"`
	ActualCost  *domain.Money `json:"actual_cost,omitempty"`
}

// MaintenanceRequestCancelledEvent is published when a maintenance request is cancelled
type MaintenanceRequestCancelledEvent struct {
	domain.BaseDomainEvent
	Reason     string    `json:"reason"`
}

// Work Order Events

// WorkOrderCreatedEvent is published when a work order is created
type WorkOrderCreatedEvent struct {
	domain.BaseDomainEvent
	MaintenanceRequestID *domain.ID                `json:"maintenance_request_id,omitempty"`
	PropertyID           domain.ID                 `json:"property_id"`
	Category             MaintenanceCategory       `json:"category"`
	Priority             MaintenancePriority       `json:"priority"`
	Type                 WorkOrderType             `json:"type"`
}

// WorkOrderUpdatedEvent is published when a work order is updated
type WorkOrderUpdatedEvent struct {
	domain.BaseDomainEvent
}

// WorkOrderAssignedEvent is published when a work order is assigned to a contractor
type WorkOrderAssignedEvent struct {
	domain.BaseDomainEvent
	ContractorID domain.ID `json:"contractor_id"`
	AssignedBy   domain.ID `json:"assigned_by"`
}

// WorkOrderScheduledEvent is published when a work order is scheduled
type WorkOrderScheduledEvent struct {
	domain.BaseDomainEvent
	ScheduledStartDate time.Time `json:"scheduled_start_date"`
	ScheduledEndDate   time.Time `json:"scheduled_end_date"`
}

// WorkOrderStartedEvent is published when work begins on a work order
type WorkOrderStartedEvent struct {
	domain.BaseDomainEvent
	StartedBy   domain.ID `json:"started_by"`
	StartedAt   time.Time `json:"started_at"`
}

// WorkOrderCompletedEvent is published when a work order is completed.
// Phase 4 (Maintenance → Expense): the financial module subscribes to this event
// to create a matching pending-approval Expense row automatically.
type WorkOrderCompletedEvent struct {
	domain.BaseDomainEvent
	WorkOrderID     domain.ID           `json:"work_order_id"`
	PropertyID      domain.ID           `json:"property_id"`
	ContractorID    *domain.ID          `json:"contractor_id,omitempty"`
	ActualCost      *domain.Money       `json:"actual_cost,omitempty"`
	NextWorkOrderID *domain.ID          `json:"next_work_order_id,omitempty"`
	CompletedAt     time.Time           `json:"completed_at"`
	CompletedBy     domain.ID           `json:"completed_by"`
	Title           string              `json:"title"`
	Category        MaintenanceCategory `json:"category"`
}

// WorkOrderCancelledEvent is published when a work order is cancelled
type WorkOrderCancelledEvent struct {
	domain.BaseDomainEvent
	ContractorID *domain.ID `json:"contractor_id,omitempty"`
	Reason       string     `json:"reason"`
}

// WorkOrderStatusChangedEvent is published when work order status changes
// This event is used for KPI tracking and status transition monitoring
type WorkOrderStatusChangedEvent struct {
	domain.BaseDomainEvent
	WorkOrderID  domain.ID       `json:"work_order_id"`
	PropertyID   domain.ID       `json:"property_id"`
	OldStatus    WorkOrderStatus `json:"old_status"`
	NewStatus    WorkOrderStatus `json:"new_status"`
	ChangedBy    domain.ID       `json:"changed_by"`
	ChangeReason string          `json:"change_reason"`
}

// WorkOrderOnHoldEvent is published when a work order is put on hold
type WorkOrderOnHoldEvent struct {
	domain.BaseDomainEvent
	Reason      string    `json:"reason"`
}

// WorkOrderResumedEvent is published when a work order is resumed from hold
type WorkOrderResumedEvent struct {
	domain.BaseDomainEvent
}

// Contractor Events

// ContractorCreatedEvent is published when a contractor is created
type ContractorCreatedEvent struct {
	domain.BaseDomainEvent
	CompanyName  string                      `json:"company_name"`
	Email        string                      `json:"email"`
	Specialties  []MaintenanceCategory       `json:"specialties"`
}

// ContractorUpdatedEvent is published when a contractor is updated
type ContractorUpdatedEvent struct {
	domain.BaseDomainEvent
}

// ContractorActivatedEvent is published when a contractor is activated
type ContractorActivatedEvent struct {
	domain.BaseDomainEvent
}

// ContractorDeactivatedEvent is published when a contractor is deactivated
type ContractorDeactivatedEvent struct {
	domain.BaseDomainEvent
	Reason       string    `json:"reason"`
}

// ContractorSuspendedEvent is published when a contractor is suspended
type ContractorSuspendedEvent struct {
	domain.BaseDomainEvent
	Reason       string    `json:"reason"`
}

// ContractorBlacklistedEvent is published when a contractor is blacklisted
type ContractorBlacklistedEvent struct {
	domain.BaseDomainEvent
	Reason       string    `json:"reason"`
}

// ContractorRatingUpdatedEvent is published when a contractor's rating is updated
type ContractorRatingUpdatedEvent struct {
	ContractorID  domain.ID `json:"contractor_id"`
	TenantID      domain.ID `json:"tenant_id"`
	NewRating     float64   `json:"new_rating"`
	TotalReviews  int       `json:"total_reviews"`
	OccurredAt    time.Time `json:"occurred_at"`
}

// ContractorInsuranceExpiringEvent is published when contractor insurance is expiring soon
type ContractorInsuranceExpiringEvent struct {
	ContractorID domain.ID `json:"contractor_id"`
	TenantID     domain.ID `json:"tenant_id"`
	CompanyName  string    `json:"company_name"`
	ExpiryDate   time.Time `json:"expiry_date"`
	DaysLeft     int       `json:"days_left"`
	OccurredAt   time.Time `json:"occurred_at"`
}

// ContractorCertificationExpiringEvent is published when contractor certification is expiring soon
type ContractorCertificationExpiringEvent struct {
	ContractorID      domain.ID `json:"contractor_id"`
	TenantID          domain.ID `json:"tenant_id"`
	CompanyName       string    `json:"company_name"`
	CertificationName string    `json:"certification_name"`
	ExpiryDate        time.Time `json:"expiry_date"`
	DaysLeft          int       `json:"days_left"`
	OccurredAt        time.Time `json:"occurred_at"`
}

// System Events

// MaintenanceScheduleGeneratedEvent is published when preventive maintenance is scheduled
type MaintenanceScheduleGeneratedEvent struct {
	TenantID          domain.ID                 `json:"tenant_id"`
	PropertyID        domain.ID                 `json:"property_id"`
	Category          MaintenanceCategory       `json:"category"`
	ScheduledDate     time.Time                 `json:"scheduled_date"`
	WorkOrderID       domain.ID                 `json:"work_order_id"`
	OccurredAt        time.Time                 `json:"occurred_at"`
}

// MaintenanceReportGeneratedEvent is published when a maintenance report is generated
type MaintenanceReportGeneratedEvent struct {
	TenantID       domain.ID `json:"tenant_id"`
	ReportType     string    `json:"report_type"`
	ReportPeriod   string    `json:"report_period"`
	GeneratedBy    domain.ID `json:"generated_by"`
	ReportURL      string    `json:"report_url"`
	OccurredAt     time.Time `json:"occurred_at"`
}

// MaintenanceBudgetExceededEvent is published when maintenance costs exceed budget
type MaintenanceBudgetExceededEvent struct {
	TenantID        domain.ID     `json:"tenant_id"`
	PropertyID      *domain.ID    `json:"property_id,omitempty"`
	Category        *MaintenanceCategory `json:"category,omitempty"`
	Period          string        `json:"period"`
	BudgetAmount    domain.Money  `json:"budget_amount"`
	ActualAmount    domain.Money  `json:"actual_amount"`
	ExcessAmount    domain.Money  `json:"excess_amount"`
	ExcessPercent   float64       `json:"excess_percent"`
	OccurredAt      time.Time     `json:"occurred_at"`
}

// EmergencyMaintenanceAlertEvent is published for emergency maintenance requests
type EmergencyMaintenanceAlertEvent struct {
	RequestID       domain.ID                 `json:"request_id"`
	TenantID        domain.ID                 `json:"tenant_id"`
	PropertyID      domain.ID                 `json:"property_id"`
	Category        MaintenanceCategory       `json:"category"`
	Priority        MaintenancePriority       `json:"priority"`
	Description     string                    `json:"description"`
	RequestorID     domain.ID                 `json:"requestor_id"`
	RequestorType   RequestorType             `json:"requestor_type"`
	ContactInfo     RequestorContactInfo      `json:"contact_info"`
	UrgentBy        *time.Time                `json:"urgent_by,omitempty"`
	OccurredAt      time.Time                 `json:"occurred_at"`
}

// OverdueMaintenanceAlertEvent is published when maintenance becomes overdue
type OverdueMaintenanceAlertEvent struct {
	RequestID       domain.ID                 `json:"request_id"`
	TenantID        domain.ID                 `json:"tenant_id"`
	PropertyID      domain.ID                 `json:"property_id"`
	Category        MaintenanceCategory       `json:"category"`
	Priority        MaintenancePriority       `json:"priority"`
	RequestedAt     time.Time                 `json:"requested_at"`
	DaysOverdue     int                       `json:"days_overdue"`
	AssignedTo      *domain.ID                `json:"assigned_to,omitempty"`
	OccurredAt      time.Time                 `json:"occurred_at"`
}

// Event type constants for event routing
const (
	EventTypeMaintenanceRequestCreated       = "maintenance.request.created"
	EventTypeMaintenanceRequestUpdated       = "maintenance.request.updated"
	EventTypeMaintenanceRequestApproved      = "maintenance.request.approved"
	EventTypeMaintenanceRequestRejected      = "maintenance.request.rejected"
	EventTypeMaintenanceRequestAssigned      = "maintenance.request.assigned"
	EventTypeMaintenanceRequestCompleted     = "maintenance.request.completed"
	EventTypeMaintenanceRequestCancelled     = "maintenance.request.cancelled"

	EventTypeWorkOrderCreated                = "maintenance.workorder.created"
	EventTypeWorkOrderUpdated                = "maintenance.workorder.updated"
	EventTypeWorkOrderStatusChanged          = "maintenance.workorder.status_changed"
	EventTypeWorkOrderAssigned               = "maintenance.workorder.assigned"
	EventTypeWorkOrderScheduled              = "maintenance.workorder.scheduled"
	EventTypeWorkOrderStarted                = "maintenance.workorder.started"
	EventTypeWorkOrderCompleted              = "maintenance.workorder.completed"
	EventTypeWorkOrderCancelled              = "maintenance.workorder.cancelled"
	EventTypeWorkOrderOnHold                 = "maintenance.workorder.onhold"
	EventTypeWorkOrderResumed                = "maintenance.workorder.resumed"

	EventTypeContractorCreated               = "maintenance.contractor.created"
	EventTypeContractorUpdated               = "maintenance.contractor.updated"
	EventTypeContractorActivated             = "maintenance.contractor.activated"
	EventTypeContractorDeactivated           = "maintenance.contractor.deactivated"
	EventTypeContractorSuspended             = "maintenance.contractor.suspended"
	EventTypeContractorBlacklisted           = "maintenance.contractor.blacklisted"
	EventTypeContractorRatingUpdated         = "maintenance.contractor.rating_updated"
	EventTypeContractorInsuranceExpiring     = "maintenance.contractor.insurance_expiring"
	EventTypeContractorCertificationExpiring = "maintenance.contractor.certification_expiring"

	EventTypeMaintenanceScheduleGenerated    = "maintenance.schedule.generated"
	EventTypeMaintenanceReportGenerated      = "maintenance.report.generated"
	EventTypeMaintenanceBudgetExceeded       = "maintenance.budget.exceeded"
	EventTypeEmergencyMaintenanceAlert       = "maintenance.emergency.alert"
	EventTypeOverdueMaintenanceAlert         = "maintenance.overdue.alert"
)

// Event constructors

func NewContractorCreatedEvent(contractorID, tenantID, userID domain.ID, companyName, email string, specialties []MaintenanceCategory) ContractorCreatedEvent {
	return ContractorCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeContractorCreated, contractorID, "Contractor", userID, tenantID),
		CompanyName:     companyName,
		Email:           email,
		Specialties:     specialties,
	}
}

func NewContractorUpdatedEvent(contractorID, tenantID, userID domain.ID) ContractorUpdatedEvent {
	return ContractorUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeContractorUpdated, contractorID, "Contractor", userID, tenantID),
	}
}

func NewContractorActivatedEvent(contractorID, tenantID, userID domain.ID) ContractorActivatedEvent {
	return ContractorActivatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeContractorActivated, contractorID, "Contractor", userID, tenantID),
	}
}

func NewContractorDeactivatedEvent(contractorID, tenantID, userID domain.ID, reason string) ContractorDeactivatedEvent {
	return ContractorDeactivatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeContractorDeactivated, contractorID, "Contractor", userID, tenantID),
		Reason:          reason,
	}
}

func NewContractorSuspendedEvent(contractorID, tenantID, userID domain.ID, reason string) ContractorSuspendedEvent {
	return ContractorSuspendedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeContractorSuspended, contractorID, "Contractor", userID, tenantID),
		Reason:          reason,
	}
}

func NewContractorBlacklistedEvent(contractorID, tenantID, userID domain.ID, reason string) ContractorBlacklistedEvent {
	return ContractorBlacklistedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeContractorBlacklisted, contractorID, "Contractor", userID, tenantID),
		Reason:          reason,
	}
}

func NewMaintenanceRequestCreatedEvent(requestID, tenantID, userID, propertyID, requestorID domain.ID, category MaintenanceCategory, priority MaintenancePriority, isEmergency bool) MaintenanceRequestCreatedEvent {
	return MaintenanceRequestCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeMaintenanceRequestCreated, requestID, "MaintenanceRequest", userID, tenantID),
		PropertyID:      propertyID,
		RequestorID:     requestorID,
		Category:        category,
		Priority:        priority,
		IsEmergency:     isEmergency,
	}
}

func NewMaintenanceRequestUpdatedEvent(requestID, tenantID, userID domain.ID) MaintenanceRequestUpdatedEvent {
	return MaintenanceRequestUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeMaintenanceRequestUpdated, requestID, "MaintenanceRequest", userID, tenantID),
	}
}

func NewMaintenanceRequestApprovedEvent(requestID, tenantID, userID, approvedBy domain.ID) MaintenanceRequestApprovedEvent {
	return MaintenanceRequestApprovedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeMaintenanceRequestApproved, requestID, "MaintenanceRequest", userID, tenantID),
		ApprovedBy:      approvedBy,
	}
}

func NewMaintenanceRequestRejectedEvent(requestID, tenantID, userID, rejectedBy domain.ID, reason string) MaintenanceRequestRejectedEvent {
	return MaintenanceRequestRejectedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeMaintenanceRequestRejected, requestID, "MaintenanceRequest", userID, tenantID),
		RejectedBy:      rejectedBy,
		Reason:          reason,
	}
}

func NewMaintenanceRequestAssignedEvent(requestID, tenantID, userID, assignedTo, assignedBy domain.ID, workOrderID *domain.ID) MaintenanceRequestAssignedEvent {
	return MaintenanceRequestAssignedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeMaintenanceRequestAssigned, requestID, "MaintenanceRequest", userID, tenantID),
		AssignedTo:      assignedTo,
		AssignedBy:      assignedBy,
		WorkOrderID:     workOrderID,
	}
}

func NewMaintenanceRequestCompletedEvent(requestID, tenantID, userID domain.ID, completedAt time.Time, actualCost *domain.Money) MaintenanceRequestCompletedEvent {
	return MaintenanceRequestCompletedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeMaintenanceRequestCompleted, requestID, "MaintenanceRequest", userID, tenantID),
		CompletedAt:     completedAt,
		ActualCost:      actualCost,
	}
}

func NewMaintenanceRequestCancelledEvent(requestID, tenantID, userID domain.ID, reason string) MaintenanceRequestCancelledEvent {
	return MaintenanceRequestCancelledEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeMaintenanceRequestCancelled, requestID, "MaintenanceRequest", userID, tenantID),
		Reason:          reason,
	}
}

// Work Order Event constructors

func NewWorkOrderCreatedEvent(workOrderID, tenantID, userID domain.ID, maintenanceRequestID *domain.ID, propertyID domain.ID, category MaintenanceCategory, priority MaintenancePriority, workOrderType WorkOrderType) WorkOrderCreatedEvent {
	return WorkOrderCreatedEvent{
		BaseDomainEvent:      domain.NewBaseDomainEvent(EventTypeWorkOrderCreated, workOrderID, "WorkOrder", userID, tenantID),
		MaintenanceRequestID: maintenanceRequestID,
		PropertyID:           propertyID,
		Category:             category,
		Priority:             priority,
		Type:                 workOrderType,
	}
}

func NewWorkOrderUpdatedEvent(workOrderID, tenantID, userID domain.ID) WorkOrderUpdatedEvent {
	return WorkOrderUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeWorkOrderUpdated, workOrderID, "WorkOrder", userID, tenantID),
	}
}

func NewWorkOrderStatusChangedEvent(
	workOrderID, tenantID, propertyID, changedBy domain.ID,
	oldStatus, newStatus WorkOrderStatus,
	changeReason string,
) WorkOrderStatusChangedEvent {
	event := WorkOrderStatusChangedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeWorkOrderStatusChanged, workOrderID, "WorkOrder", changedBy, tenantID),
		WorkOrderID:     workOrderID,
		PropertyID:      propertyID,
		OldStatus:       oldStatus,
		NewStatus:       newStatus,
		ChangedBy:       changedBy,
		ChangeReason:    changeReason,
	}

	// Populate payload for event consumers (KPI tracking, etc.)
	event.Payload["work_order_id"] = workOrderID.String()
	event.Payload["property_id"] = propertyID.String()
	event.Payload["old_status"] = string(oldStatus)
	event.Payload["new_status"] = string(newStatus)
	event.Payload["change_reason"] = changeReason
	event.Payload["changed_by"] = changedBy.String()

	return event
}

func NewWorkOrderAssignedEvent(workOrderID, tenantID, userID, contractorID, assignedBy domain.ID) WorkOrderAssignedEvent {
	return WorkOrderAssignedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeWorkOrderAssigned, workOrderID, "WorkOrder", userID, tenantID),
		ContractorID:    contractorID,
		AssignedBy:      assignedBy,
	}
}

func NewWorkOrderScheduledEvent(workOrderID, tenantID, userID domain.ID, scheduledStartDate, scheduledEndDate time.Time) WorkOrderScheduledEvent {
	return WorkOrderScheduledEvent{
		BaseDomainEvent:    domain.NewBaseDomainEvent(EventTypeWorkOrderScheduled, workOrderID, "WorkOrder", userID, tenantID),
		ScheduledStartDate: scheduledStartDate,
		ScheduledEndDate:   scheduledEndDate,
	}
}

func NewWorkOrderStartedEvent(workOrderID, tenantID, userID, startedBy domain.ID, startedAt time.Time) WorkOrderStartedEvent {
	return WorkOrderStartedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeWorkOrderStarted, workOrderID, "WorkOrder", userID, tenantID),
		StartedBy:       startedBy,
		StartedAt:       startedAt,
	}
}

// NewWorkOrderCompletedEvent creates a WorkOrderCompletedEvent.
// propertyID, title, and category are required for Phase 4 expense auto-creation.
// completedBy is the user who triggered the completion (userID and completedBy are the same actor).
func NewWorkOrderCompletedEvent(
	workOrderID, tenantID, userID domain.ID,
	contractorID *domain.ID,
	completedAt time.Time,
	actualCost *domain.Money,
	nextWorkOrderID *domain.ID,
	propertyID domain.ID,
	title string,
	category MaintenanceCategory,
) WorkOrderCompletedEvent {
	e := WorkOrderCompletedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeWorkOrderCompleted, workOrderID, "WorkOrder", userID, tenantID),
		WorkOrderID:     workOrderID,
		PropertyID:      propertyID,
		ContractorID:    contractorID,
		ActualCost:      actualCost,
		NextWorkOrderID: nextWorkOrderID,
		CompletedAt:     completedAt,
		CompletedBy:     userID,
		Title:           title,
		Category:        category,
	}
	// Populate Payload for event consumers that only have access to the generic map
	// (e.g. outbox relay, KPI tracking).
	e.Payload["work_order_id"] = workOrderID.String()
	e.Payload["property_id"] = propertyID.String()
	e.Payload["title"] = title
	e.Payload["category"] = string(category)
	e.Payload["completed_by"] = userID.String()
	if contractorID != nil {
		e.Payload["contractor_id"] = contractorID.String()
	}
	if actualCost != nil {
		e.Payload["actual_cost_amount"] = actualCost.Amount
		e.Payload["actual_cost_currency"] = actualCost.Currency
	}
	return e
}

func NewWorkOrderCancelledEvent(workOrderID, tenantID, userID domain.ID, contractorID *domain.ID, reason string) WorkOrderCancelledEvent {
	return WorkOrderCancelledEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeWorkOrderCancelled, workOrderID, "WorkOrder", userID, tenantID),
		ContractorID:    contractorID,
		Reason:          reason,
	}
}

func NewWorkOrderOnHoldEvent(workOrderID, tenantID, userID domain.ID, reason string) WorkOrderOnHoldEvent {
	return WorkOrderOnHoldEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeWorkOrderOnHold, workOrderID, "WorkOrder", userID, tenantID),
		Reason:          reason,
	}
}

func NewWorkOrderResumedEvent(workOrderID, tenantID, userID domain.ID) WorkOrderResumedEvent {
	return WorkOrderResumedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(EventTypeWorkOrderResumed, workOrderID, "WorkOrder", userID, tenantID),
	}
}