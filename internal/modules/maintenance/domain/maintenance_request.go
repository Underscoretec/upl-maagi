package domain

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// MaintenanceRequest represents an enhanced maintenance request (extends the property module's basic request)
type MaintenanceRequest struct {
	domain.AggregateRoot

	// Basic Information (similar to property module's MaintenanceRequest)
	PropertyID    domain.ID     `json:"property_id"`
	UnitID        *domain.ID    `json:"unit_id,omitempty"` // Unit ID for multi-unit properties
	RequestorID   domain.ID     `json:"requestor_id"`
	RequestorType RequestorType `json:"requestor_type"`

	// Location Classification (for multi-unit properties)
	LocationType   LocationType   `json:"location_type"`   // unit, common_area, exterior, building_system
	CostAllocation CostAllocation `json:"cost_allocation"` // owner, tenant, shared, hoa

	// Request Details
	Title          string                   `json:"title"`
	Description    string                   `json:"description"`
	Category       MaintenanceCategory      `json:"category"`
	Priority       MaintenancePriority      `json:"priority"`
	Status         MaintenanceRequestStatus `json:"status"`
	PreviousStatus MaintenanceRequestStatus `json:"previous_status,omitempty"` // Used for on_hold resumption

	// Location and Access
	Location           string               `json:"location"`            // specific location within property
	AccessInstructions string               `json:"access_instructions"` // how to access the area
	ContactInfo        RequestorContactInfo `json:"contact_info"`

	// Scheduling
	RequestedAt       time.Time  `json:"requested_at"`
	PreferredDate     *time.Time `json:"preferred_date,omitempty"`
	PreferredTimeSlot *TimeSlot  `json:"preferred_time_slot,omitempty"`
	UrgentBy          *time.Time `json:"urgent_by,omitempty"` // must be completed by this date

	// Assessment
	InitialAssessment *InitialAssessment `json:"initial_assessment,omitempty"`
	EstimatedCost     *domain.Money      `json:"estimated_cost,omitempty"`
	ApprovalRequired  bool               `json:"approval_required"`
	ApprovedBy        *domain.ID         `json:"approved_by,omitempty"`
	ApprovedAt        *time.Time         `json:"approved_at,omitempty"`
	RejectionReason   string             `json:"rejection_reason,omitempty"`

	// Assignment
	AssignedTo *domain.ID `json:"assigned_to,omitempty"` // staff member or contractor
	AssignedAt *time.Time `json:"assigned_at,omitempty"`
	AssignedBy *domain.ID `json:"assigned_by,omitempty"`

	// Work Order Generation
	WorkOrderID        *domain.ID `json:"work_order_id,omitempty"`
	WorkOrderCreatedAt *time.Time `json:"work_order_created_at,omitempty"`

	// Completion
	CompletedAt     *time.Time    `json:"completed_at,omitempty"`
	CompletionNotes string        `json:"completion_notes"`
	ActualCost      *domain.Money `json:"actual_cost,omitempty"`

	// Customer Satisfaction
	SatisfactionRating *int       `json:"satisfaction_rating,omitempty"` // 1-5 scale
	CustomerFeedback   string     `json:"customer_feedback"`
	FeedbackDate       *time.Time `json:"feedback_date,omitempty"`

	// Images and Documents
	BeforeImages []string `json:"before_images"`
	AfterImages  []string `json:"after_images"`
	DocumentURLs []string `json:"document_urls"`

	// Communication Log
	CommunicationLog CommunicationLog `json:"communication_log"`

	// Recurring Requests
	IsRecurring       bool               `json:"is_recurring"`
	RecurrencePattern *RecurrencePattern `json:"recurrence_pattern,omitempty"`
	ParentRequestID   *domain.ID         `json:"parent_request_id,omitempty"`

	// Warranty Claims
	IsWarrantyClaim     bool             `json:"is_warranty_claim"`
	OriginalWorkOrderID *domain.ID       `json:"original_work_order_id,omitempty"`
	WarrantyDetails     *WarrantyDetails `json:"warranty_details,omitempty"`
}

// NewMaintenanceRequest creates a new maintenance request
func NewMaintenanceRequest(
	propertyID domain.ID,
	requestorID domain.ID,
	requestorType RequestorType,
	contactInfo RequestorContactInfo,
	category MaintenanceCategory,
	priority MaintenancePriority,
	title string,
	description string,
	approvalRequired bool,
	tenantID domain.ID,
) (*MaintenanceRequest, error) {
	// Validation
	if propertyID.IsEmpty() {
		return nil, errors.New("property ID is required")
	}
	if requestorID.IsEmpty() {
		return nil, errors.New("requestor ID is required")
	}
	if title == "" {
		return nil, errors.New("title is required")
	}
	if description == "" {
		return nil, errors.New("description is required")
	}

	// Create aggregate root
	aggregateRoot := domain.NewAggregateRoot(domain.NewID(), tenantID, requestorID)

	return &MaintenanceRequest{
		AggregateRoot:    aggregateRoot,
		PropertyID:       propertyID,
		RequestorID:      requestorID,
		RequestorType:    requestorType,
		Title:            title,
		Description:      description,
		Category:         category,
		Priority:         priority,
		Status:           MaintenanceRequestStatusSubmitted,
		ContactInfo:      contactInfo,
		RequestedAt:      time.Now(),
		ApprovalRequired: approvalRequired,
		CommunicationLog: make(CommunicationLog, 0),
	}, nil
}

// RequestorContactInfo contains contact information for the requestor
type RequestorContactInfo struct {
	Name             string        `json:"name"`
	Email            string        `json:"email"`
	Phone            string        `json:"phone"`
	AlternatePhone   string        `json:"alternate_phone,omitempty"`
	PreferredContact ContactMethod `json:"preferred_contact"`
	AvailableFrom    string        `json:"available_from,omitempty"` // time format HH:MM
	AvailableTo      string        `json:"available_to,omitempty"`   // time format HH:MM
}

// TimeSlot represents a preferred time slot
type TimeSlot struct {
	StartTime string `json:"start_time"` // HH:MM format
	EndTime   string `json:"end_time"`   // HH:MM format
}

// InitialAssessment contains initial assessment details
type InitialAssessment struct {
	AssessedBy           domain.ID    `json:"assessed_by"`
	AssessedAt           time.Time    `json:"assessed_at"`
	Severity             Severity     `json:"severity"`
	UrgencyLevel         UrgencyLevel `json:"urgency_level"`
	EstimatedDuration    float64      `json:"estimated_duration"` // hours
	RequiredSkills       []string     `json:"required_skills"`
	SafetyConsiderations string       `json:"safety_considerations"`
	Notes                string       `json:"notes"`
}

// CommunicationEntry represents a communication log entry
type CommunicationEntry struct {
	Timestamp   time.Time         `json:"timestamp"`
	Type        CommunicationType `json:"type"`
	From        string            `json:"from"` // name or ID
	To          string            `json:"to"`   // name or ID
	Method      ContactMethod     `json:"method"`
	Subject     string            `json:"subject,omitempty"`
	Message     string            `json:"message"`
	Attachments []string          `json:"attachments,omitempty"`
	IsInternal  bool              `json:"is_internal"` // internal communication vs customer-facing
}

// CommunicationLog is a slice of CommunicationEntry with GORM JSON serialization support
type CommunicationLog []CommunicationEntry

// Value implements driver.Valuer interface for GORM JSON storage
func (c CommunicationLog) Value() (driver.Value, error) {
	if c == nil {
		return nil, nil
	}
	return json.Marshal(c)
}

// Scan implements sql.Scanner interface for GORM JSON retrieval
func (c *CommunicationLog) Scan(value interface{}) error {
	if value == nil {
		*c = make(CommunicationLog, 0)
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into CommunicationLog", value)
	}
	return json.Unmarshal(bytes, c)
}

// WarrantyDetails contains warranty claim information
type WarrantyDetails struct {
	OriginalWorkDate time.Time  `json:"original_work_date"`
	WarrantyPeriod   int        `json:"warranty_period"` // days
	WarrantyExpiry   time.Time  `json:"warranty_expiry"`
	ContractorID     domain.ID  `json:"contractor_id"`
	WarrantyType     string     `json:"warranty_type"` // parts, labor, full
	ClaimReason      string     `json:"claim_reason"`
	IsValidClaim     *bool      `json:"is_valid_claim,omitempty"`
	ClaimReviewedBy  *domain.ID `json:"claim_reviewed_by,omitempty"`
	ClaimReviewedAt  *time.Time `json:"claim_reviewed_at,omitempty"`
	ClaimNotes       string     `json:"claim_notes"`
}

// Enums

// MaintenanceRequestStatus represents the status of a maintenance request
type MaintenanceRequestStatus string

const (
	MaintenanceRequestStatusSubmitted  MaintenanceRequestStatus = "submitted"
	MaintenanceRequestStatusReviewing  MaintenanceRequestStatus = "reviewing"
	MaintenanceRequestStatusAssessing  MaintenanceRequestStatus = "assessing"
	MaintenanceRequestStatusApproved   MaintenanceRequestStatus = "approved"
	MaintenanceRequestStatusRejected   MaintenanceRequestStatus = "rejected"
	MaintenanceRequestStatusAssigned   MaintenanceRequestStatus = "assigned"
	MaintenanceRequestStatusScheduled  MaintenanceRequestStatus = "scheduled"
	MaintenanceRequestStatusInProgress MaintenanceRequestStatus = "in_progress"
	MaintenanceRequestStatusOnHold     MaintenanceRequestStatus = "on_hold"
	MaintenanceRequestStatusCompleted  MaintenanceRequestStatus = "completed"
	MaintenanceRequestStatusCancelled  MaintenanceRequestStatus = "cancelled"
	MaintenanceRequestStatusFollowUp   MaintenanceRequestStatus = "follow_up"
)

// RequestorType represents who is making the request
type RequestorType string

const (
	RequestorTypeTenant          RequestorType = "tenant"
	RequestorTypeOwner           RequestorType = "owner"
	RequestorTypePropertyManager RequestorType = "property_manager"
	RequestorTypeAgent           RequestorType = "agent"
	RequestorTypeSystem          RequestorType = "system"     // system-generated requests
	RequestorTypeContractor      RequestorType = "contractor" // contractor reporting additional issues
)

// Severity represents how severe the issue is
type Severity string

const (
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

// UrgencyLevel represents how urgent the repair is
type UrgencyLevel string

const (
	UrgencyLevelLow       UrgencyLevel = "low"       // can wait weeks
	UrgencyLevelMedium    UrgencyLevel = "medium"    // within a few days
	UrgencyLevelHigh      UrgencyLevel = "high"      // within 24 hours
	UrgencyLevelEmergency UrgencyLevel = "emergency" // immediate attention
)

// LocationType represents where within the property the maintenance issue is located
type LocationType string

const (
	LocationTypeUnit           LocationType = "unit"            // Within a specific rental unit
	LocationTypeCommonArea     LocationType = "common_area"     // Common areas (lobby, hallways, shared facilities)
	LocationTypeExterior       LocationType = "exterior"        // Building exterior (roof, facade, parking)
	LocationTypeBuildingSystem LocationType = "building_system" // Building systems (HVAC, plumbing mains, electrical)
)

// IsValidLocationType checks if the location type is valid
func IsValidLocationType(locationType LocationType) bool {
	validTypes := []LocationType{
		LocationTypeUnit,
		LocationTypeCommonArea,
		LocationTypeExterior,
		LocationTypeBuildingSystem,
	}
	for _, validType := range validTypes {
		if locationType == validType {
			return true
		}
	}
	return false
}

// CostAllocation represents who is responsible for the maintenance cost
type CostAllocation string

const (
	CostAllocationOwner  CostAllocation = "owner"  // Property owner pays
	CostAllocationTenant CostAllocation = "tenant" // Tenant is responsible
	CostAllocationShared CostAllocation = "shared" // Split between parties
	CostAllocationHOA    CostAllocation = "hoa"    // HOA/Condo association pays
)

// IsValidCostAllocation checks if the cost allocation is valid
func IsValidCostAllocation(costAllocation CostAllocation) bool {
	validAllocations := []CostAllocation{
		CostAllocationOwner,
		CostAllocationTenant,
		CostAllocationShared,
		CostAllocationHOA,
	}
	for _, validAlloc := range validAllocations {
		if costAllocation == validAlloc {
			return true
		}
	}
	return false
}

// CommunicationType represents the type of communication
type CommunicationType string

const (
	CommunicationTypeInbound  CommunicationType = "inbound"  // from customer/requestor
	CommunicationTypeOutbound CommunicationType = "outbound" // to customer/requestor
	CommunicationTypeInternal CommunicationType = "internal" // internal team communication
	CommunicationTypeSystem   CommunicationType = "system"   // system-generated
	CommunicationTypeUpdate   CommunicationType = "update"   // status update
	CommunicationTypeReminder CommunicationType = "reminder" // reminder notification
)

// Domain methods

// TableName returns the table name for GORM
func (MaintenanceRequest) TableName() string {
	return domain.GetTableName("maintenance.maintenance_requests", "maintenance_requests")
}

// IsValid validates the maintenance request
func (mr *MaintenanceRequest) IsValid() error {
	if mr.Title == "" {
		return errors.New("title is required")
	}
	if mr.Description == "" {
		return errors.New("description is required")
	}
	if mr.Category == "" {
		return errors.New("category is required")
	}
	if mr.Priority == "" {
		return errors.New("priority is required")
	}
	if mr.PropertyID.IsEmpty() {
		return errors.New("property ID is required")
	}
	if mr.RequestorID.IsEmpty() {
		return errors.New("requestor ID is required")
	}

	// Validate category
	if !IsValidMaintenanceCategory(mr.Category) {
		return errors.New("invalid category")
	}

	// Validate priority
	if !IsValidMaintenancePriority(mr.Priority) {
		return errors.New("invalid priority")
	}

	// Validate requestor type
	if !IsValidRequestorType(mr.RequestorType) {
		return errors.New("invalid requestor type")
	}

	return nil
}

// CanBeApproved checks if the request can be approved.
//
// Deprecated: Pre-transition validation has moved to the application service layer via
// GetAvailableTransitions (backed by WorkflowConfigService). This method is retained for
// legacy per-action endpoints (POST /:id/approve) that call Approve() directly without
// going through the unified TransitionMaintenanceRequest path. Do not add new call sites.
func (mr *MaintenanceRequest) CanBeApproved() bool {
	return mr.Status == MaintenanceRequestStatusReviewing ||
		mr.Status == MaintenanceRequestStatusAssessing
}

// CanBeRejected checks if the request can be rejected.
//
// Deprecated: Pre-transition validation has moved to the application service layer via
// GetAvailableTransitions (backed by WorkflowConfigService). This method is retained for
// legacy per-action endpoints (POST /:id/reject) that call Reject() directly without
// going through the unified TransitionMaintenanceRequest path. Do not add new call sites.
func (mr *MaintenanceRequest) CanBeRejected() bool {
	return mr.Status == MaintenanceRequestStatusSubmitted ||
		mr.Status == MaintenanceRequestStatusReviewing ||
		mr.Status == MaintenanceRequestStatusAssessing
}

// CanBeAssigned checks if the request can be assigned.
//
// Deprecated: Pre-transition validation has moved to the application service layer via
// GetAvailableTransitions (backed by WorkflowConfigService). This method is retained for
// legacy per-action endpoints (POST /:id/assign) that call Assign() directly without
// going through the unified TransitionMaintenanceRequest path. Do not add new call sites.
func (mr *MaintenanceRequest) CanBeAssigned() bool {
	return mr.Status == MaintenanceRequestStatusApproved ||
		(mr.Status == MaintenanceRequestStatusSubmitted && !mr.ApprovalRequired)
}

// CanBeCancelled checks if the request can be cancelled.
//
// Deprecated: Pre-transition validation has moved to the application service layer via
// GetAvailableTransitions (backed by WorkflowConfigService). This method is retained for
// legacy per-action endpoints (POST /:id/cancel) that call Cancel() directly without
// going through the unified TransitionMaintenanceRequest path. Do not add new call sites.
func (mr *MaintenanceRequest) CanBeCancelled() bool {
	return mr.Status != MaintenanceRequestStatusCompleted &&
		mr.Status != MaintenanceRequestStatusCancelled
}

// IsEmergency checks if this is an emergency request
func (mr *MaintenanceRequest) IsEmergency() bool {
	return mr.Priority == MaintenancePriorityEmergency ||
		(mr.InitialAssessment != nil && mr.InitialAssessment.UrgencyLevel == UrgencyLevelEmergency)
}

// IsOverdue checks if the request is overdue
func (mr *MaintenanceRequest) IsOverdue() bool {
	if mr.Status == MaintenanceRequestStatusCompleted || mr.Status == MaintenanceRequestStatusCancelled {
		return false
	}

	now := time.Now()

	// Check against urgent by date
	if mr.UrgentBy != nil {
		return now.After(*mr.UrgentBy)
	}

	// Check based on priority and elapsed time
	elapsed := now.Sub(mr.RequestedAt)

	switch mr.Priority {
	case MaintenancePriorityEmergency:
		return elapsed > 4*time.Hour
	case MaintenancePriorityUrgent:
		return elapsed > 24*time.Hour
	case MaintenancePriorityHigh:
		return elapsed > 3*24*time.Hour // 3 days
	case MaintenancePriorityMedium:
		return elapsed > 7*24*time.Hour // 1 week
	case MaintenancePriorityLow:
		return elapsed > 30*24*time.Hour // 1 month
	default:
		return false
	}
}

// Approve approves the maintenance request
func (mr *MaintenanceRequest) Approve(approvedBy domain.ID, estimatedCost *domain.Money) error {
	if !mr.CanBeApproved() {
		return errors.New("request cannot be approved in current status")
	}

	mr.Status = MaintenanceRequestStatusApproved
	mr.ApprovedBy = &approvedBy
	now := time.Now()
	mr.ApprovedAt = &now
	mr.EstimatedCost = estimatedCost

	// Add communication log entry
	mr.AddCommunicationEntry(CommunicationEntry{
		Timestamp:  now,
		Type:       CommunicationTypeSystem,
		From:       "System",
		To:         mr.RequestorID.String(),
		Method:     ContactMethodEmail,
		Subject:    "Maintenance Request Approved",
		Message:    "Your maintenance request has been approved and will be scheduled soon.",
		IsInternal: false,
	})

	return nil
}

// Reject rejects the maintenance request
func (mr *MaintenanceRequest) Reject(rejectedBy domain.ID, reason string) error {
	if !mr.CanBeRejected() {
		return errors.New("request cannot be rejected in current status")
	}

	mr.Status = MaintenanceRequestStatusRejected
	mr.RejectionReason = reason

	// Add communication log entry
	now := time.Now()
	mr.AddCommunicationEntry(CommunicationEntry{
		Timestamp:  now,
		Type:       CommunicationTypeSystem,
		From:       "System",
		To:         mr.RequestorID.String(),
		Method:     ContactMethodEmail,
		Subject:    "Maintenance Request Rejected",
		Message:    "Your maintenance request has been rejected. Reason: " + reason,
		IsInternal: false,
	})

	return nil
}

// StartReview transitions the request to reviewing status
func (mr *MaintenanceRequest) StartReview(reviewedBy domain.ID) error {
	if mr.Status != MaintenanceRequestStatusSubmitted {
		return errors.New("only submitted requests can be put under review")
	}

	mr.Status = MaintenanceRequestStatusReviewing

	// Add communication log entry
	now := time.Now()
	mr.AddCommunicationEntry(CommunicationEntry{
		Timestamp:  now,
		Type:       CommunicationTypeSystem,
		From:       "System",
		To:         mr.RequestorID.String(),
		Method:     ContactMethodEmail,
		Subject:    "Maintenance Request Under Review",
		Message:    "Your maintenance request is now being reviewed by our team.",
		IsInternal: false,
	})

	return nil
}

// StartAssessment transitions the request to assessing status
func (mr *MaintenanceRequest) StartAssessment(assessedBy domain.ID) error {
	if mr.Status != MaintenanceRequestStatusReviewing && mr.Status != MaintenanceRequestStatusSubmitted {
		return errors.New("only submitted or reviewing requests can be assessed")
	}

	mr.Status = MaintenanceRequestStatusAssessing

	// Add communication log entry
	now := time.Now()
	mr.AddCommunicationEntry(CommunicationEntry{
		Timestamp:  now,
		Type:       CommunicationTypeSystem,
		From:       "System",
		To:         mr.RequestorID.String(),
		Method:     ContactMethodEmail,
		Subject:    "Maintenance Request Being Assessed",
		Message:    "Your maintenance request is being assessed for scope and cost estimation.",
		IsInternal: false,
	})

	return nil
}

// PutOnHold puts the maintenance request on hold
func (mr *MaintenanceRequest) PutOnHold(reason string) error {
	// Can only put on hold if request is in an active status
	if mr.Status == MaintenanceRequestStatusCompleted ||
		mr.Status == MaintenanceRequestStatusCancelled ||
		mr.Status == MaintenanceRequestStatusRejected ||
		mr.Status == MaintenanceRequestStatusOnHold {
		return errors.New("request cannot be put on hold in current status")
	}

	// Store previous status for resumption
	mr.PreviousStatus = mr.Status
	mr.Status = MaintenanceRequestStatusOnHold

	// Add communication log entry
	now := time.Now()
	mr.AddCommunicationEntry(CommunicationEntry{
		Timestamp:  now,
		Type:       CommunicationTypeSystem,
		From:       "System",
		To:         mr.RequestorID.String(),
		Method:     ContactMethodEmail,
		Subject:    "Maintenance Request On Hold",
		Message:    "Your maintenance request has been put on hold. Reason: " + reason,
		IsInternal: false,
	})

	return nil
}

// Resume resumes a maintenance request that was on hold
func (mr *MaintenanceRequest) Resume() error {
	if mr.Status != MaintenanceRequestStatusOnHold {
		return errors.New("only on-hold requests can be resumed")
	}

	// Restore previous status, defaulting to submitted if not set
	if mr.PreviousStatus != "" {
		mr.Status = mr.PreviousStatus
	} else {
		mr.Status = MaintenanceRequestStatusSubmitted
	}
	mr.PreviousStatus = ""

	// Add communication log entry
	now := time.Now()
	mr.AddCommunicationEntry(CommunicationEntry{
		Timestamp:  now,
		Type:       CommunicationTypeSystem,
		From:       "System",
		To:         mr.RequestorID.String(),
		Method:     ContactMethodEmail,
		Subject:    "Maintenance Request Resumed",
		Message:    "Your maintenance request has been resumed and is back in progress.",
		IsInternal: false,
	})

	return nil
}

// RequireFollowUp marks a completed request as requiring follow-up
func (mr *MaintenanceRequest) RequireFollowUp(reason string) error {
	if mr.Status != MaintenanceRequestStatusCompleted {
		return errors.New("only completed requests can be marked for follow-up")
	}

	mr.Status = MaintenanceRequestStatusFollowUp

	// Add communication log entry
	now := time.Now()
	mr.AddCommunicationEntry(CommunicationEntry{
		Timestamp:  now,
		Type:       CommunicationTypeSystem,
		From:       "System",
		To:         mr.RequestorID.String(),
		Method:     ContactMethodEmail,
		Subject:    "Maintenance Request Requires Follow-Up",
		Message:    "Your maintenance request requires additional follow-up. Reason: " + reason,
		IsInternal: false,
	})

	return nil
}

// Assign assigns the maintenance request
func (mr *MaintenanceRequest) Assign(assignedTo, assignedBy domain.ID) error {
	if !mr.CanBeAssigned() {
		return errors.New("request cannot be assigned in current status")
	}

	mr.AssignedTo = &assignedTo
	mr.AssignedBy = &assignedBy
	now := time.Now()
	mr.AssignedAt = &now
	mr.Status = MaintenanceRequestStatusAssigned

	// Add communication log entry
	mr.AddCommunicationEntry(CommunicationEntry{
		Timestamp:  now,
		Type:       CommunicationTypeSystem,
		From:       "System",
		To:         mr.RequestorID.String(),
		Method:     ContactMethodEmail,
		Subject:    "Maintenance Request Assigned",
		Message:    "Your maintenance request has been assigned and will be scheduled.",
		IsInternal: false,
	})

	return nil
}

// Complete completes the maintenance request
func (mr *MaintenanceRequest) Complete(completionNotes string, actualCost *domain.Money) error {
	if mr.Status != MaintenanceRequestStatusInProgress {
		return errors.New("only in-progress requests can be completed")
	}

	now := time.Now()
	mr.CompletedAt = &now
	mr.CompletionNotes = completionNotes
	mr.ActualCost = actualCost
	mr.Status = MaintenanceRequestStatusCompleted

	// Add communication log entry
	mr.AddCommunicationEntry(CommunicationEntry{
		Timestamp:  now,
		Type:       CommunicationTypeSystem,
		From:       "System",
		To:         mr.RequestorID.String(),
		Method:     ContactMethodEmail,
		Subject:    "Maintenance Request Completed",
		Message:    "Your maintenance request has been completed. " + completionNotes,
		IsInternal: false,
	})

	return nil
}

// Cancel cancels the maintenance request
func (mr *MaintenanceRequest) Cancel(reason string) error {
	if !mr.CanBeCancelled() {
		return errors.New("request cannot be cancelled in current status")
	}

	mr.Status = MaintenanceRequestStatusCancelled
	mr.CompletionNotes = reason

	// Add communication log entry
	now := time.Now()
	mr.AddCommunicationEntry(CommunicationEntry{
		Timestamp:  now,
		Type:       CommunicationTypeSystem,
		From:       "System",
		To:         mr.RequestorID.String(),
		Method:     ContactMethodEmail,
		Subject:    "Maintenance Request Cancelled",
		Message:    "Your maintenance request has been cancelled. " + reason,
		IsInternal: false,
	})

	return nil
}

// SetSatisfactionRating sets customer satisfaction rating
func (mr *MaintenanceRequest) SetSatisfactionRating(rating int, feedback string) error {
	if mr.Status != MaintenanceRequestStatusCompleted {
		return errors.New("satisfaction rating can only be set for completed requests")
	}

	if rating < 1 || rating > 5 {
		return errors.New("rating must be between 1 and 5")
	}

	mr.SatisfactionRating = &rating
	mr.CustomerFeedback = feedback
	now := time.Now()
	mr.FeedbackDate = &now

	return nil
}

// AddCommunicationEntry adds a communication log entry
func (mr *MaintenanceRequest) AddCommunicationEntry(entry CommunicationEntry) {
	if mr.CommunicationLog == nil {
		mr.CommunicationLog = make(CommunicationLog, 0)
	}
	mr.CommunicationLog = append(mr.CommunicationLog, entry)
}

// GetCommunicationHistory returns communication history filtered by type
func (mr *MaintenanceRequest) GetCommunicationHistory(communicationType *CommunicationType, limit int) []CommunicationEntry {
	filtered := make([]CommunicationEntry, 0)

	for i := len(mr.CommunicationLog) - 1; i >= 0; i-- {
		entry := mr.CommunicationLog[i]

		if communicationType == nil || entry.Type == *communicationType {
			filtered = append(filtered, entry)
			if len(filtered) >= limit && limit > 0 {
				break
			}
		}
	}

	return filtered
}

// CreateWorkOrder creates a work order from this maintenance request
func (mr *MaintenanceRequest) CreateWorkOrder(workOrderID domain.ID) error {
	if mr.Status != MaintenanceRequestStatusAssigned && mr.Status != MaintenanceRequestStatusApproved {
		return errors.New("work order can only be created for assigned or approved requests")
	}

	mr.WorkOrderID = &workOrderID
	now := time.Now()
	mr.WorkOrderCreatedAt = &now
	mr.Status = MaintenanceRequestStatusScheduled

	return nil
}

// StartWork transitions the maintenance request to in_progress status
func (mr *MaintenanceRequest) StartWork() error {
	if mr.Status != MaintenanceRequestStatusScheduled && mr.Status != MaintenanceRequestStatusAssigned {
		return errors.New("work can only be started for scheduled or assigned requests")
	}

	mr.Status = MaintenanceRequestStatusInProgress

	// Add communication log entry
	now := time.Now()
	mr.AddCommunicationEntry(CommunicationEntry{
		Timestamp:  now,
		Type:       CommunicationTypeSystem,
		From:       "System",
		To:         mr.RequestorID.String(),
		Method:     ContactMethodEmail,
		Subject:    "Maintenance Work Started",
		Message:    "Work has started on your maintenance request.",
		IsInternal: false,
	})

	return nil
}

// Helper functions

// IsValidMaintenanceRequestStatus checks if the status is valid
func IsValidMaintenanceRequestStatus(status MaintenanceRequestStatus) bool {
	validStatuses := []MaintenanceRequestStatus{
		MaintenanceRequestStatusSubmitted,
		MaintenanceRequestStatusReviewing,
		MaintenanceRequestStatusAssessing,
		MaintenanceRequestStatusApproved,
		MaintenanceRequestStatusRejected,
		MaintenanceRequestStatusAssigned,
		MaintenanceRequestStatusScheduled,
		MaintenanceRequestStatusInProgress,
		MaintenanceRequestStatusOnHold,
		MaintenanceRequestStatusCompleted,
		MaintenanceRequestStatusCancelled,
		MaintenanceRequestStatusFollowUp,
	}

	for _, validStatus := range validStatuses {
		if status == validStatus {
			return true
		}
	}
	return false
}

// IsValidRequestorType checks if the requestor type is valid
func IsValidRequestorType(requestorType RequestorType) bool {
	validTypes := []RequestorType{
		RequestorTypeTenant,
		RequestorTypeOwner,
		RequestorTypePropertyManager,
		RequestorTypeAgent,
		RequestorTypeSystem,
		RequestorTypeContractor,
	}

	for _, validType := range validTypes {
		if requestorType == validType {
			return true
		}
	}
	return false
}

// IsValidSeverity checks if the severity is valid
func IsValidSeverity(severity Severity) bool {
	validSeverities := []Severity{
		SeverityLow,
		SeverityMedium,
		SeverityHigh,
		SeverityCritical,
	}

	for _, validSeverity := range validSeverities {
		if severity == validSeverity {
			return true
		}
	}
	return false
}

// IsValidUrgencyLevel checks if the urgency level is valid
func IsValidUrgencyLevel(urgency UrgencyLevel) bool {
	validUrgencies := []UrgencyLevel{
		UrgencyLevelLow,
		UrgencyLevelMedium,
		UrgencyLevelHigh,
		UrgencyLevelEmergency,
	}

	for _, validUrgency := range validUrgencies {
		if urgency == validUrgency {
			return true
		}
	}
	return false
}
