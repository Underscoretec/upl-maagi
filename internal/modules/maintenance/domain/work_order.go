package domain

import (
	"errors"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// WorkOrder represents a maintenance work order
type WorkOrder struct {
	domain.AggregateRoot

	// Basic Information
	WorkOrderNumber      string    `json:"work_order_number"`
	MaintenanceRequestID domain.ID `json:"maintenance_request_id"`
	PropertyID           domain.ID `json:"property_id"`

	// Work Details
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Category    MaintenanceCategory `json:"category"`
	Priority    MaintenancePriority `json:"priority"`
	Status      WorkOrderStatus     `json:"status"`
	Type        WorkOrderType       `json:"type"` // reactive, preventive, emergency

	// Assignment
	ContractorID *domain.ID `json:"contractor_id,omitempty"`
	AssignedAt   *time.Time `json:"assigned_at,omitempty"`
	AssignedBy   *domain.ID `json:"assigned_by,omitempty"`

	// Scheduling
	ScheduledStartDate *time.Time `json:"scheduled_start_date,omitempty"`
	ScheduledEndDate   *time.Time `json:"scheduled_end_date,omitempty"`
	ActualStartDate    *time.Time `json:"actual_start_date,omitempty"`
	ActualEndDate      *time.Time `json:"actual_end_date,omitempty"`

	// Cost Management
	EstimatedCost  domain.Money  `json:"estimated_cost"`
	ActualCost     *domain.Money `json:"actual_cost,omitempty"`
	BudgetApproved bool          `json:"budget_approved"`
	ApprovedBy     *domain.ID    `json:"approved_by,omitempty"`
	ApprovedAt     *time.Time    `json:"approved_at,omitempty"`

	// Location and Access
	Location           string `json:"location"`            // specific location within property
	AccessInstructions string `json:"access_instructions"` // how to access the area
	ContactPerson      string `json:"contact_person"`      // on-site contact
	ContactPhone       string `json:"contact_phone"`

	// Completion Details
	WorkPerformed   string              `json:"work_performed"`
	MaterialsUsed   []WorkOrderMaterial `json:"materials_used"`
	CompletionNotes string              `json:"completion_notes"`

	// Quality and Follow-up
	QualityRating    *int       `json:"quality_rating,omitempty"` // 1-5 scale
	QualityNotes     string     `json:"quality_notes"`
	FollowUpRequired bool       `json:"follow_up_required"`
	FollowUpDate     *time.Time `json:"follow_up_date,omitempty"`
	FollowUpNotes    string     `json:"follow_up_notes"`

	// Warranty
	WarrantyPeriod *int       `json:"warranty_period,omitempty"` // days
	WarrantyExpiry *time.Time `json:"warranty_expiry,omitempty"`
	WarrantyNotes  string     `json:"warranty_notes"`

	// Images and Documents
	BeforeImages []string `json:"before_images"`
	AfterImages  []string `json:"after_images"`
	DocumentURLs []string `json:"document_urls"`

	// Recurring Work Orders
	IsRecurring       bool               `json:"is_recurring"`
	RecurrencePattern *RecurrencePattern `json:"recurrence_pattern,omitempty"`
	NextScheduledDate *time.Time         `json:"next_scheduled_date,omitempty"`
	ParentWorkOrderID *domain.ID         `json:"parent_work_order_id,omitempty"`
}

// WorkOrderMaterial represents materials used in a work order
type WorkOrderMaterial struct {
	Name       string       `json:"name"`
	Quantity   float64      `json:"quantity"`
	Unit       string       `json:"unit"`
	UnitCost   domain.Money `json:"unit_cost"`
	TotalCost  domain.Money `json:"total_cost"`
	Supplier   string       `json:"supplier,omitempty"`
	PartNumber string       `json:"part_number,omitempty"`
}

// RecurrencePattern represents the pattern for recurring maintenance
type RecurrencePattern struct {
	Frequency      RecurrenceFrequency `json:"frequency"`
	Interval       int                 `json:"interval"`                // e.g., every 3 months
	DayOfWeek      *int                `json:"day_of_week,omitempty"`   // 0=Sunday
	DayOfMonth     *int                `json:"day_of_month,omitempty"`  // 1-31
	MonthOfYear    *int                `json:"month_of_year,omitempty"` // 1-12
	EndDate        *time.Time          `json:"end_date,omitempty"`
	MaxOccurrences *int                `json:"max_occurrences,omitempty"`
}

// WorkOrderStatus represents the status of a work order
type WorkOrderStatus string

const (
	WorkOrderStatusPending    WorkOrderStatus = "pending"
	WorkOrderStatusAssigned   WorkOrderStatus = "assigned"
	WorkOrderStatusScheduled  WorkOrderStatus = "scheduled"
	WorkOrderStatusInProgress WorkOrderStatus = "in_progress"
	WorkOrderStatusOnHold     WorkOrderStatus = "on_hold"
	WorkOrderStatusCompleted  WorkOrderStatus = "completed"
	WorkOrderStatusCancelled  WorkOrderStatus = "cancelled"
	WorkOrderStatusRejected   WorkOrderStatus = "rejected"
)

// WorkOrderType represents the type of work order
type WorkOrderType string

const (
	WorkOrderTypeReactive   WorkOrderType = "reactive"   // response to a maintenance request
	WorkOrderTypePreventive WorkOrderType = "preventive" // scheduled preventive maintenance
	WorkOrderTypeEmergency  WorkOrderType = "emergency"  // urgent/emergency repair
	WorkOrderTypeInspection WorkOrderType = "inspection" // routine inspection
	WorkOrderTypeUpgrade    WorkOrderType = "upgrade"    // improvement/upgrade work
)

// MaintenanceCategory represents categories of maintenance work
type MaintenanceCategory string

const (
	MaintenanceCategoryPlumbing    MaintenanceCategory = "plumbing"
	MaintenanceCategoryElectrical  MaintenanceCategory = "electrical"
	MaintenanceCategoryHVAC        MaintenanceCategory = "hvac"
	MaintenanceCategoryCarpentry   MaintenanceCategory = "carpentry"
	MaintenanceCategoryPainting    MaintenanceCategory = "painting"
	MaintenanceCategoryFlooring    MaintenanceCategory = "flooring"
	MaintenanceCategoryRoofing     MaintenanceCategory = "roofing"
	MaintenanceCategoryLandscaping MaintenanceCategory = "landscaping"
	MaintenanceCategoryAppliance   MaintenanceCategory = "appliance"
	MaintenanceCategorySecurity    MaintenanceCategory = "security"
	MaintenanceCategoryCleaning    MaintenanceCategory = "cleaning"
	MaintenanceCategoryGeneral     MaintenanceCategory = "general"
	MaintenanceCategoryEmergency   MaintenanceCategory = "emergency"
)

// MaintenancePriority represents the priority level
type MaintenancePriority string

const (
	MaintenancePriorityLow       MaintenancePriority = "low"
	MaintenancePriorityMedium    MaintenancePriority = "medium"
	MaintenancePriorityHigh      MaintenancePriority = "high"
	MaintenancePriorityUrgent    MaintenancePriority = "urgent"
	MaintenancePriorityEmergency MaintenancePriority = "emergency"
)

// RecurrenceFrequency represents how often maintenance recurs
type RecurrenceFrequency string

const (
	RecurrenceFrequencyDaily     RecurrenceFrequency = "daily"
	RecurrenceFrequencyWeekly    RecurrenceFrequency = "weekly"
	RecurrenceFrequencyMonthly   RecurrenceFrequency = "monthly"
	RecurrenceFrequencyQuarterly RecurrenceFrequency = "quarterly"
	RecurrenceFrequencyYearly    RecurrenceFrequency = "yearly"
)

// NewWorkOrder creates a new work order
func NewWorkOrder(
	maintenanceRequestID domain.ID,
	propertyID domain.ID,
	category MaintenanceCategory,
	priority MaintenancePriority,
	workOrderType WorkOrderType,
	title string,
	description string,
	estimatedCost *domain.Money,
	contractorID *domain.ID,
	tenantID domain.ID,
	createdBy domain.ID,
) (*WorkOrder, error) {
	// Validation
	if maintenanceRequestID.IsEmpty() {
		return nil, errors.New("maintenance request ID is required")
	}
	if propertyID.IsEmpty() {
		return nil, errors.New("property ID is required")
	}
	if title == "" {
		return nil, errors.New("title is required")
	}

	// Generate unique work order number
	workOrderNumber := generateWorkOrderNumber()

	// Create aggregate root
	aggregateRoot := domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy)

	// Set default estimated cost if not provided
	defaultCost := domain.Money{Amount: 0, Currency: "USD"}
	if estimatedCost != nil {
		defaultCost = *estimatedCost
	}

	return &WorkOrder{
		AggregateRoot:        aggregateRoot,
		WorkOrderNumber:      workOrderNumber,
		MaintenanceRequestID: maintenanceRequestID,
		PropertyID:           propertyID,
		Title:                title,
		Description:          description,
		Category:             category,
		Priority:             priority,
		Status:               WorkOrderStatusPending,
		Type:                 workOrderType,
		ContractorID:         contractorID,
		EstimatedCost:        defaultCost,
		MaterialsUsed:        make([]WorkOrderMaterial, 0),
	}, nil
}

// generateWorkOrderNumber generates a unique work order number
func generateWorkOrderNumber() string {
	// Simple implementation - in production this should be more sophisticated
	return fmt.Sprintf("WO-%d", time.Now().Unix())
}

// Domain methods

// TableName returns the table name for GORM
func (WorkOrder) TableName() string {
	return "maintenance.work_orders"
}

// IsValid validates the work order
func (wo *WorkOrder) IsValid() error {
	if wo.Title == "" {
		return errors.New("work order title is required")
	}
	if wo.Description == "" {
		return errors.New("work order description is required")
	}
	if wo.Category == "" {
		return errors.New("work order category is required")
	}
	if wo.Priority == "" {
		return errors.New("work order priority is required")
	}
	if wo.Type == "" {
		return errors.New("work order type is required")
	}
	if wo.EstimatedCost.Amount < 0 {
		return errors.New("estimated cost cannot be negative")
	}
	return nil
}

// CanBeAssigned checks if the work order can be assigned
func (wo *WorkOrder) CanBeAssigned() bool {
	return wo.Status == WorkOrderStatusPending || wo.Status == WorkOrderStatusRejected
}

// CanBeStarted checks if the work order can be started
func (wo *WorkOrder) CanBeStarted() bool {
	return wo.Status == WorkOrderStatusAssigned || wo.Status == WorkOrderStatusScheduled
}

// CanBeCompleted checks if the work order can be completed
func (wo *WorkOrder) CanBeCompleted() bool {
	return wo.Status == WorkOrderStatusInProgress
}

// CanBeCancelled checks if the work order can be cancelled
func (wo *WorkOrder) CanBeCancelled() bool {
	return wo.Status != WorkOrderStatusCompleted && wo.Status != WorkOrderStatusCancelled
}

// Assign assigns the work order to a contractor
func (wo *WorkOrder) Assign(contractorID domain.ID, assignedBy domain.ID) error {
	if !wo.CanBeAssigned() {
		return errors.New("work order cannot be assigned in current status")
	}

	wo.ContractorID = &contractorID
	wo.AssignedBy = &assignedBy
	wo.AssignedAt = &[]time.Time{time.Now()}[0]
	wo.Status = WorkOrderStatusAssigned

	return nil
}

// Schedule schedules the work order
func (wo *WorkOrder) Schedule(startDate, endDate time.Time) error {
	if wo.Status != WorkOrderStatusAssigned && wo.Status != WorkOrderStatusPending {
		return errors.New("work order must be assigned before scheduling")
	}

	if startDate.After(endDate) {
		return errors.New("start date cannot be after end date")
	}

	wo.ScheduledStartDate = &startDate
	wo.ScheduledEndDate = &endDate
	wo.Status = WorkOrderStatusScheduled

	return nil
}

// AssignToContractor assigns the work order to a contractor
func (wo *WorkOrder) AssignToContractor(contractorID, assignedBy domain.ID, notes string, scheduledStart, scheduledEnd *time.Time) error {
	if wo.Status != WorkOrderStatusPending {
		return errors.New("can only assign pending work orders")
	}

	wo.ContractorID = &contractorID
	wo.AssignedBy = &assignedBy
	now := time.Now()
	wo.AssignedAt = &now
	wo.Status = WorkOrderStatusAssigned

	// Optionally set schedule dates if provided
	if scheduledStart != nil && scheduledEnd != nil {
		wo.ScheduledStartDate = scheduledStart
		wo.ScheduledEndDate = scheduledEnd
		wo.Status = WorkOrderStatusScheduled
	}

	return nil
}

// Start starts the work order
func (wo *WorkOrder) Start() error {
	if !wo.CanBeStarted() {
		return errors.New("work order cannot be started in current status")
	}

	now := time.Now()
	wo.ActualStartDate = &now
	wo.Status = WorkOrderStatusInProgress

	return nil
}

// Complete completes the work order
func (wo *WorkOrder) Complete(workPerformed string, materialsUsed []WorkOrderMaterial, actualCost *domain.Money) error {
	if !wo.CanBeCompleted() {
		return errors.New("work order cannot be completed in current status")
	}

	now := time.Now()
	wo.ActualEndDate = &now
	wo.WorkPerformed = workPerformed
	wo.MaterialsUsed = materialsUsed
	wo.ActualCost = actualCost
	wo.Status = WorkOrderStatusCompleted

	// Set warranty expiry if warranty period is specified
	if wo.WarrantyPeriod != nil && *wo.WarrantyPeriod > 0 {
		warrantyExpiry := now.AddDate(0, 0, *wo.WarrantyPeriod)
		wo.WarrantyExpiry = &warrantyExpiry
	}

	return nil
}

// Cancel cancels the work order
func (wo *WorkOrder) Cancel(reason string) error {
	if !wo.CanBeCancelled() {
		return errors.New("work order cannot be cancelled in current status")
	}

	wo.Status = WorkOrderStatusCancelled
	wo.CompletionNotes = reason

	return nil
}

// PutOnHold puts the work order on hold
func (wo *WorkOrder) PutOnHold(reason string) error {
	if wo.Status != WorkOrderStatusInProgress && wo.Status != WorkOrderStatusScheduled {
		return errors.New("only in-progress or scheduled work orders can be put on hold")
	}

	wo.Status = WorkOrderStatusOnHold
	wo.CompletionNotes = reason

	return nil
}

// Resume resumes the work order from hold
func (wo *WorkOrder) Resume() error {
	if wo.Status != WorkOrderStatusOnHold {
		return errors.New("only work orders on hold can be resumed")
	}

	// Resume to the appropriate previous status
	if wo.ActualStartDate != nil {
		wo.Status = WorkOrderStatusInProgress
	} else if wo.ScheduledStartDate != nil {
		wo.Status = WorkOrderStatusScheduled
	} else {
		wo.Status = WorkOrderStatusAssigned
	}

	return nil
}

// ApproveBudget approves the budget for the work order
func (wo *WorkOrder) ApproveBudget(approvedBy domain.ID) error {
	if wo.BudgetApproved {
		return errors.New("budget is already approved")
	}

	wo.BudgetApproved = true
	wo.ApprovedBy = &approvedBy
	wo.ApprovedAt = &[]time.Time{time.Now()}[0]

	return nil
}

// SetQualityRating sets the quality rating after completion
func (wo *WorkOrder) SetQualityRating(rating int, notes string) error {
	if wo.Status != WorkOrderStatusCompleted {
		return errors.New("quality rating can only be set for completed work orders")
	}

	if rating < 1 || rating > 5 {
		return errors.New("quality rating must be between 1 and 5")
	}

	wo.QualityRating = &rating
	wo.QualityNotes = notes

	return nil
}

// CalculateDuration calculates the actual duration of the work
func (wo *WorkOrder) CalculateDuration() *time.Duration {
	if wo.ActualStartDate != nil && wo.ActualEndDate != nil {
		duration := wo.ActualEndDate.Sub(*wo.ActualStartDate)
		return &duration
	}
	return nil
}

// IsOverdue checks if the work order is overdue
func (wo *WorkOrder) IsOverdue() bool {
	if wo.Status == WorkOrderStatusCompleted || wo.Status == WorkOrderStatusCancelled {
		return false
	}

	now := time.Now()

	// Check against scheduled end date
	if wo.ScheduledEndDate != nil {
		return now.After(*wo.ScheduledEndDate)
	}

	return false
}

// GetNextRecurringDate calculates the next occurrence for recurring work orders
func (wo *WorkOrder) GetNextRecurringDate() *time.Time {
	if !wo.IsRecurring || wo.RecurrencePattern == nil {
		return nil
	}

	baseDate := time.Now()
	if wo.NextScheduledDate != nil {
		baseDate = *wo.NextScheduledDate
	}

	pattern := wo.RecurrencePattern
	var nextDate time.Time

	switch pattern.Frequency {
	case RecurrenceFrequencyDaily:
		nextDate = baseDate.AddDate(0, 0, pattern.Interval)
	case RecurrenceFrequencyWeekly:
		nextDate = baseDate.AddDate(0, 0, 7*pattern.Interval)
	case RecurrenceFrequencyMonthly:
		nextDate = baseDate.AddDate(0, pattern.Interval, 0)
	case RecurrenceFrequencyQuarterly:
		nextDate = baseDate.AddDate(0, 3*pattern.Interval, 0)
	case RecurrenceFrequencyYearly:
		nextDate = baseDate.AddDate(pattern.Interval, 0, 0)
	default:
		return nil
	}

	// Check if end date has been reached
	if pattern.EndDate != nil && nextDate.After(*pattern.EndDate) {
		return nil
	}

	return &nextDate
}

// GenerateWorkOrderNumber generates a unique work order number
func GenerateWorkOrderNumber(category MaintenanceCategory, sequence int) string {
	prefix := map[MaintenanceCategory]string{
		MaintenanceCategoryPlumbing:    "PLB",
		MaintenanceCategoryElectrical:  "ELC",
		MaintenanceCategoryHVAC:        "HVC",
		MaintenanceCategoryCarpentry:   "CRP",
		MaintenanceCategoryPainting:    "PNT",
		MaintenanceCategoryFlooring:    "FLR",
		MaintenanceCategoryRoofing:     "ROF",
		MaintenanceCategoryLandscaping: "LND",
		MaintenanceCategoryAppliance:   "APL",
		MaintenanceCategorySecurity:    "SEC",
		MaintenanceCategoryCleaning:    "CLN",
		MaintenanceCategoryGeneral:     "GEN",
		MaintenanceCategoryEmergency:   "EMR",
	}

	categoryPrefix, exists := prefix[category]
	if !exists {
		categoryPrefix = "GEN"
	}

	return fmt.Sprintf("WO-%s-%04d-%s", categoryPrefix, sequence, time.Now().Format("060102"))
}

// Helper functions for validation

// IsValidWorkOrderStatus checks if the status is valid
func IsValidWorkOrderStatus(status WorkOrderStatus) bool {
	validStatuses := []WorkOrderStatus{
		WorkOrderStatusPending,
		WorkOrderStatusAssigned,
		WorkOrderStatusScheduled,
		WorkOrderStatusInProgress,
		WorkOrderStatusOnHold,
		WorkOrderStatusCompleted,
		WorkOrderStatusCancelled,
		WorkOrderStatusRejected,
	}

	for _, validStatus := range validStatuses {
		if status == validStatus {
			return true
		}
	}
	return false
}

// IsValidWorkOrderType checks if the type is valid
func IsValidWorkOrderType(workOrderType WorkOrderType) bool {
	validTypes := []WorkOrderType{
		WorkOrderTypeReactive,
		WorkOrderTypePreventive,
		WorkOrderTypeEmergency,
		WorkOrderTypeInspection,
		WorkOrderTypeUpgrade,
	}

	for _, validType := range validTypes {
		if workOrderType == validType {
			return true
		}
	}
	return false
}

// IsValidMaintenanceCategory checks if the category is valid
func IsValidMaintenanceCategory(category MaintenanceCategory) bool {
	validCategories := []MaintenanceCategory{
		MaintenanceCategoryPlumbing,
		MaintenanceCategoryElectrical,
		MaintenanceCategoryHVAC,
		MaintenanceCategoryCarpentry,
		MaintenanceCategoryPainting,
		MaintenanceCategoryFlooring,
		MaintenanceCategoryRoofing,
		MaintenanceCategoryLandscaping,
		MaintenanceCategoryAppliance,
		MaintenanceCategorySecurity,
		MaintenanceCategoryCleaning,
		MaintenanceCategoryGeneral,
		MaintenanceCategoryEmergency,
	}

	for _, validCategory := range validCategories {
		if category == validCategory {
			return true
		}
	}
	return false
}

// IsValidMaintenancePriority checks if the priority is valid
func IsValidMaintenancePriority(priority MaintenancePriority) bool {
	validPriorities := []MaintenancePriority{
		MaintenancePriorityLow,
		MaintenancePriorityMedium,
		MaintenancePriorityHigh,
		MaintenancePriorityUrgent,
		MaintenancePriorityEmergency,
	}

	for _, validPriority := range validPriorities {
		if priority == validPriority {
			return true
		}
	}
	return false
}
