package services

import (
	"context"
	"fmt"
	"sort"
	"time"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// PreventiveMaintenanceService handles preventive maintenance scheduling and management
type PreventiveMaintenanceService struct {
	workOrderRepo      maintenanceDomain.WorkOrderRepository
	contractorRepo     maintenanceDomain.ContractorRepository
	// schedulerService   *WorkOrderSchedulerService  // Temporarily disabled
	eventPublisher     domain.EventPublisher
}

// NewPreventiveMaintenanceService creates a new preventive maintenance service
func NewPreventiveMaintenanceService(
	workOrderRepo maintenanceDomain.WorkOrderRepository,
	contractorRepo maintenanceDomain.ContractorRepository,
	// schedulerService *WorkOrderSchedulerService,  // Temporarily disabled
	eventPublisher domain.EventPublisher,
) *PreventiveMaintenanceService {
	return &PreventiveMaintenanceService{
		workOrderRepo:    workOrderRepo,
		contractorRepo:   contractorRepo,
		// schedulerService: schedulerService,  // Temporarily disabled
		eventPublisher:   eventPublisher,
	}
}

// PreventiveMaintenanceSchedule represents a schedule for preventive maintenance
type PreventiveMaintenanceSchedule struct {
	ID                     domain.ID                             `json:"id"`
	TenantID               domain.ID                             `json:"tenant_id"`
	Name                   string                                `json:"name"`
	Description            string                                `json:"description"`
	PropertyIDs            []domain.ID                           `json:"property_ids"`
	Category               maintenanceDomain.MaintenanceCategory `json:"category"`
	Priority               maintenanceDomain.MaintenancePriority `json:"priority"`
	RecurrencePattern      maintenanceDomain.RecurrencePattern   `json:"recurrence_pattern"`
	EstimatedDuration      time.Duration                         `json:"estimated_duration"`
	EstimatedCost          domain.Money                          `json:"estimated_cost"`
	PreferredContractorIDs []domain.ID                           `json:"preferred_contractor_ids"`
	Instructions           string                                `json:"instructions"`
	RequiredMaterials      []PreventiveMaterial                  `json:"required_materials"`
	SafetyRequirements     []string                              `json:"safety_requirements"`
	QualityChecklist       []QualityCheckItem                    `json:"quality_checklist"`
	IsActive               bool                                  `json:"is_active"`
	CreatedBy              domain.ID                             `json:"created_by"`
	CreatedAt              time.Time                             `json:"created_at"`
	UpdatedAt              time.Time                             `json:"updated_at"`
	NextScheduledDate      time.Time                             `json:"next_scheduled_date"`
	LastExecutedDate       *time.Time                            `json:"last_executed_date,omitempty"`
	ExecutionHistory       []PreventiveExecutionRecord           `json:"execution_history"`
}

// PreventiveMaterial represents materials required for preventive maintenance
type PreventiveMaterial struct {
	Name              string        `json:"name" binding:"required"`
	Description       string        `json:"description"`
	Quantity          int           `json:"quantity" binding:"min=1"`
	Unit              string        `json:"unit"`
	EstimatedCost     *domain.Money `json:"estimated_cost"`
	PartNumber        string        `json:"part_number"`
	Supplier          string        `json:"supplier"`
	CriticalityLevel  string        `json:"criticality_level"` // critical, high, medium, low
}

// QualityCheckItem represents a quality check item in preventive maintenance
type QualityCheckItem struct {
	ID               string                    `json:"id"`
	Description      string                    `json:"description" binding:"required"`
	Category         QualityCheckCategory      `json:"category"`
	CheckType        QualityCheckType          `json:"check_type"`
	AcceptanceCriteria string                  `json:"acceptance_criteria"`
	IsRequired       bool                      `json:"is_required"`
	SortOrder        int                       `json:"sort_order"`
}

// QualityCheckCategory represents categories of quality checks
type QualityCheckCategory string

const (
	QualityCheckCategorySafety       QualityCheckCategory = "safety"
	QualityCheckCategoryFunctional   QualityCheckCategory = "functional"
	QualityCheckCategoryVisual       QualityCheckCategory = "visual"
	QualityCheckCategoryPerformance  QualityCheckCategory = "performance"
	QualityCheckCategoryCompliance   QualityCheckCategory = "compliance"
)

// QualityCheckType represents types of quality checks
type QualityCheckType string

const (
	QualityCheckTypeVisualInspection QualityCheckType = "visual_inspection"
	QualityCheckTypeMeasurement      QualityCheckType = "measurement"
	QualityCheckTypeFunctionalTest   QualityCheckType = "functional_test"
	QualityCheckTypeDocumentReview   QualityCheckType = "document_review"
	QualityCheckTypePhotographic     QualityCheckType = "photographic"
)

// PreventiveExecutionRecord represents a record of preventive maintenance execution
type PreventiveExecutionRecord struct {
	ID                 domain.ID                     `json:"id"`
	ScheduleID         domain.ID                     `json:"schedule_id"`
	WorkOrderID        domain.ID                     `json:"work_order_id"`
	ExecutionDate      time.Time                     `json:"execution_date"`
	ContractorID       domain.ID                     `json:"contractor_id"`
	ActualDuration     time.Duration                 `json:"actual_duration"`
	ActualCost         domain.Money                  `json:"actual_cost"`
	QualityResults     []QualityCheckResult          `json:"quality_results"`
	IssuesFound        []MaintenanceIssue            `json:"issues_found"`
	RecommendedActions []RecommendedAction           `json:"recommended_actions"`
	CompletionStatus   PreventiveCompletionStatus    `json:"completion_status"`
	Notes              string                        `json:"notes"`
	NextRecommendedDate *time.Time                   `json:"next_recommended_date,omitempty"`
}

// QualityCheckResult represents the result of a quality check
type QualityCheckResult struct {
	CheckItemID      string                    `json:"check_item_id"`
	Status           QualityCheckStatus        `json:"status"`
	ActualValue      string                    `json:"actual_value"`
	ExpectedValue    string                    `json:"expected_value"`
	Notes            string                    `json:"notes"`
	Images           []string                  `json:"images"`
	CompletedBy      domain.ID                 `json:"completed_by"`
	CompletedAt      time.Time                 `json:"completed_at"`
}

// QualityCheckStatus represents the status of a quality check
type QualityCheckStatus string

const (
	QualityCheckStatusPassed       QualityCheckStatus = "passed"
	QualityCheckStatusFailed       QualityCheckStatus = "failed"
	QualityCheckStatusPartialPass  QualityCheckStatus = "partial_pass"
	QualityCheckStatusNotApplicable QualityCheckStatus = "not_applicable"
	QualityCheckStatusPending      QualityCheckStatus = "pending"
)

// MaintenanceIssue represents an issue found during preventive maintenance
type MaintenanceIssue struct {
	ID          string                 `json:"id"`
	Description string                 `json:"description"`
	Severity    MaintenanceIssueSeverity `json:"severity"`
	Category    string                 `json:"category"`
	Location    string                 `json:"location"`
	Images      []string               `json:"images"`
	ReportedBy  domain.ID              `json:"reported_by"`
	ReportedAt  time.Time              `json:"reported_at"`
}

// MaintenanceIssueSeverity represents the severity of maintenance issues
type MaintenanceIssueSeverity string

const (
	IssueSeverityLow      MaintenanceIssueSeverity = "low"
	IssueSeverityMedium   MaintenanceIssueSeverity = "medium"
	IssueSeverityHigh     MaintenanceIssueSeverity = "high"
	IssueSeverityCritical MaintenanceIssueSeverity = "critical"
)

// RecommendedAction represents a recommended action from preventive maintenance
type RecommendedAction struct {
	ID               string                       `json:"id"`
	Description      string                       `json:"description"`
	Priority         maintenanceDomain.MaintenancePriority `json:"priority"`
	EstimatedCost    *domain.Money                `json:"estimated_cost"`
	RecommendedBy    time.Time                    `json:"recommended_by_date"`
	Category         string                       `json:"category"`
	RequiredSkills   []string                     `json:"required_skills"`
}

// PreventiveCompletionStatus represents the completion status of preventive maintenance
type PreventiveCompletionStatus string

const (
	CompletionStatusCompleted      PreventiveCompletionStatus = "completed"
	CompletionStatusPartial        PreventiveCompletionStatus = "partial"
	CompletionStatusDeferred       PreventiveCompletionStatus = "deferred"
	CompletionStatusCancelled      PreventiveCompletionStatus = "cancelled"
	CompletionStatusRequiresFollowup PreventiveCompletionStatus = "requires_followup"
)

// MaintenanceCalendar represents a calendar view of maintenance activities
type MaintenanceCalendar struct {
	StartDate              time.Time                    `json:"start_date"`
	EndDate                time.Time                    `json:"end_date"`
	ScheduledActivities    []CalendarActivity           `json:"scheduled_activities"`
	WorkloadAnalysis       WorkloadAnalysis             `json:"workload_analysis"`
	ResourceUtilization    ResourceUtilization          `json:"resource_utilization"`
	ConflictAlerts         []ScheduleConflict           `json:"conflict_alerts"`
}

// CalendarActivity represents an activity in the maintenance calendar
type CalendarActivity struct {
	ID                   domain.ID                             `json:"id"`
	Type                 CalendarActivityType                  `json:"type"`
	Title                string                                `json:"title"`
	Description          string                                `json:"description"`
	StartDate            time.Time                             `json:"start_date"`
	EndDate              time.Time                             `json:"end_date"`
	PropertyID           domain.ID                             `json:"property_id"`
	PropertyName         string                                `json:"property_name"`
	Category             maintenanceDomain.MaintenanceCategory `json:"category"`
	Priority             maintenanceDomain.MaintenancePriority `json:"priority"`
	AssignedContractorID *domain.ID                            `json:"assigned_contractor_id,omitempty"`
	ContractorName       string                                `json:"contractor_name"`
	EstimatedCost        domain.Money                          `json:"estimated_cost"`
	Status               string                                `json:"status"`
}

// CalendarActivityType represents the type of calendar activity
type CalendarActivityType string

const (
	ActivityTypePreventive CalendarActivityType = "preventive"
	ActivityTypeReactive   CalendarActivityType = "reactive"
	ActivityTypeEmergency  CalendarActivityType = "emergency"
	ActivityTypeInspection CalendarActivityType = "inspection"
)

// WorkloadAnalysis provides workload analysis for the calendar period
type WorkloadAnalysis struct {
	TotalActivities       int                            `json:"total_activities"`
	ActivitiesByCategory  map[string]int                 `json:"activities_by_category"`
	ActivitiesByPriority  map[string]int                 `json:"activities_by_priority"`
	PeakDays              []WorkloadDay                  `json:"peak_days"`
	LightDays             []WorkloadDay                  `json:"light_days"`
	TotalEstimatedCost    domain.Money                   `json:"total_estimated_cost"`
	TotalEstimatedHours   float64                        `json:"total_estimated_hours"`
}

// WorkloadDay represents workload information for a specific day
type WorkloadDay struct {
	Date            time.Time `json:"date"`
	ActivityCount   int       `json:"activity_count"`
	EstimatedHours  float64   `json:"estimated_hours"`
	EstimatedCost   domain.Money `json:"estimated_cost"`
}

// ResourceUtilization provides resource utilization analysis
type ResourceUtilization struct {
	ContractorUtilization []ContractorUtilization `json:"contractor_utilization"`
	CategoryDistribution  []CategoryDistribution   `json:"category_distribution"`
	CapacityAnalysis      CapacityAnalysis         `json:"capacity_analysis"`
}

// ContractorUtilization represents utilization for a specific contractor
type ContractorUtilization struct {
	ContractorID     domain.ID `json:"contractor_id"`
	ContractorName   string    `json:"contractor_name"`
	AssignedHours    float64   `json:"assigned_hours"`
	UtilizationRate  float64   `json:"utilization_rate_percent"`
	AssignedActivities int     `json:"assigned_activities"`
}

// CategoryDistribution represents distribution across maintenance categories
type CategoryDistribution struct {
	Category     string  `json:"category"`
	ActivityCount int    `json:"activity_count"`
	Percentage   float64 `json:"percentage"`
	EstimatedCost domain.Money `json:"estimated_cost"`
}

// CapacityAnalysis provides capacity planning analysis
type CapacityAnalysis struct {
	TotalCapacityHours   float64 `json:"total_capacity_hours"`
	UtilizedCapacityHours float64 `json:"utilized_capacity_hours"`
	CapacityUtilizationRate float64 `json:"capacity_utilization_rate_percent"`
	OverBookedDays       []time.Time `json:"over_booked_days"`
	UnderUtilizedDays    []time.Time `json:"under_utilized_days"`
}

// ScheduleConflict represents a scheduling conflict
type ScheduleConflict struct {
	ID            domain.ID            `json:"id"`
	Type          ConflictType         `json:"type"`
	Severity      ConflictSeverity     `json:"severity"`
	Description   string               `json:"description"`
	AffectedActivities []domain.ID     `json:"affected_activities"`
	ContractorID  *domain.ID           `json:"contractor_id,omitempty"`
	PropertyID    *domain.ID           `json:"property_id,omitempty"`
	ConflictDate  time.Time            `json:"conflict_date"`
	Suggestions   []ConflictSuggestion `json:"suggestions"`
}

// ConflictType represents different types of scheduling conflicts
type ConflictType string

const (
	ConflictTypeContractorOverBooked ConflictType = "contractor_over_booked"
	ConflictTypePropertyUnavailable  ConflictType = "property_unavailable"
	ConflictTypeResourceConflict     ConflictType = "resource_conflict"
	ConflictTypeTimeOverlap          ConflictType = "time_overlap"
)

// ConflictSeverity represents the severity of scheduling conflicts
type ConflictSeverity string

const (
	ConflictSeverityLow      ConflictSeverity = "low"
	ConflictSeverityMedium   ConflictSeverity = "medium"
	ConflictSeverityHigh     ConflictSeverity = "high"
	ConflictSeverityCritical ConflictSeverity = "critical"
)

// ConflictSuggestion represents a suggestion to resolve a scheduling conflict
type ConflictSuggestion struct {
	Description        string    `json:"description"`
	SuggestedStartDate time.Time `json:"suggested_start_date"`
	SuggestedEndDate   time.Time `json:"suggested_end_date"`
	AlternativeContractor *domain.ID `json:"alternative_contractor,omitempty"`
	ImpactAssessment   string    `json:"impact_assessment"`
}

// CreatePreventiveMaintenanceSchedule creates a new preventive maintenance schedule
func (s *PreventiveMaintenanceService) CreatePreventiveMaintenanceSchedule(
	ctx context.Context,
	schedule *PreventiveMaintenanceSchedule,
	tenantID domain.ID,
) (*PreventiveMaintenanceSchedule, error) {
	// Set defaults
	schedule.ID = domain.NewID()
	schedule.TenantID = tenantID
	schedule.IsActive = true
	schedule.CreatedAt = time.Now()
	schedule.UpdatedAt = time.Now()
	schedule.ExecutionHistory = make([]PreventiveExecutionRecord, 0)

	// Calculate next scheduled date
	schedule.NextScheduledDate = s.calculateNextScheduledDate(time.Now(), schedule.RecurrencePattern)

	// Validate schedule
	if err := s.validateSchedule(schedule); err != nil {
		return nil, fmt.Errorf("invalid preventive maintenance schedule: %w", err)
	}

	// In a real implementation, save to database
	// For now, return the created schedule
	return schedule, nil
}

// GeneratePreventiveWorkOrders generates work orders for due preventive maintenance
func (s *PreventiveMaintenanceService) GeneratePreventiveWorkOrders(
	ctx context.Context,
	tenantID domain.ID,
	lookAheadDays int,
) ([]domain.ID, error) {
	// In a real implementation, fetch active schedules from database
	// For now, return empty slice
	generatedWorkOrderIDs := make([]domain.ID, 0)

	// This would:
	// 1. Find all active preventive maintenance schedules
	// 2. Check which ones are due within the look-ahead period
	// 3. Create work orders for due maintenance
	// 4. Update the schedule's next execution date
	// 5. Return the generated work order IDs

	return generatedWorkOrderIDs, nil
}

// GetMaintenanceCalendar retrieves a maintenance calendar for a specified period
func (s *PreventiveMaintenanceService) GetMaintenanceCalendar(
	ctx context.Context,
	startDate, endDate time.Time,
	tenantID domain.ID,
) (*MaintenanceCalendar, error) {
	calendar := &MaintenanceCalendar{
		StartDate:           startDate,
		EndDate:             endDate,
		ScheduledActivities: make([]CalendarActivity, 0),
		ConflictAlerts:      make([]ScheduleConflict, 0),
	}

	// Get all work orders in the date range
	workOrders, err := s.workOrderRepo.FindByDateRange(ctx, startDate, endDate, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get work orders: %w", err)
	}

	// Convert work orders to calendar activities
	for _, wo := range workOrders {
		activity := CalendarActivity{
			ID:           wo.ID,
			Type:         s.getActivityType(wo),
			Title:        wo.Title,
			Description:  wo.Description,
			PropertyID:   wo.PropertyID,
			Category:     wo.Category,
			Priority:     wo.Priority,
			EstimatedCost: wo.EstimatedCost,
			Status:       string(wo.Status),
		}

		if wo.ScheduledStartDate != nil {
			activity.StartDate = *wo.ScheduledStartDate
		} else {
			activity.StartDate = wo.CreatedAt
		}

		if wo.ScheduledEndDate != nil {
			activity.EndDate = *wo.ScheduledEndDate
		} else {
			activity.EndDate = activity.StartDate.Add(4 * time.Hour) // Default 4 hours
		}

		if wo.ContractorID != nil && !wo.ContractorID.IsEmpty() {
			activity.AssignedContractorID = wo.ContractorID
			// In real implementation, fetch contractor name
			activity.ContractorName = "Contractor Name"
		}

		calendar.ScheduledActivities = append(calendar.ScheduledActivities, activity)
	}

	// Calculate workload analysis
	calendar.WorkloadAnalysis = s.calculateWorkloadAnalysis(calendar.ScheduledActivities)

	// Calculate resource utilization
	calendar.ResourceUtilization = s.calculateResourceUtilization(ctx, calendar.ScheduledActivities, tenantID)

	// Detect conflicts
	calendar.ConflictAlerts = s.detectScheduleConflicts(calendar.ScheduledActivities)

	return calendar, nil
}

// ExecutePreventiveMaintenance records the execution of preventive maintenance
func (s *PreventiveMaintenanceService) ExecutePreventiveMaintenance(
	ctx context.Context,
	scheduleID domain.ID,
	executionRecord *PreventiveExecutionRecord,
	tenantID domain.ID,
) (*PreventiveExecutionRecord, error) {
	// Set defaults
	executionRecord.ID = domain.NewID()
	executionRecord.ScheduleID = scheduleID
	executionRecord.ExecutionDate = time.Now()

	// Validate execution record
	if err := s.validateExecutionRecord(executionRecord); err != nil {
		return nil, fmt.Errorf("invalid execution record: %w", err)
	}

	// In a real implementation:
	// 1. Save execution record to database
	// 2. Update schedule's last executed date
	// 3. Calculate and update next scheduled date
	// 4. Generate follow-up work orders if needed
	// 5. Update performance metrics

	return executionRecord, nil
}

// AnalyzeMaintenanceEffectiveness analyzes the effectiveness of preventive maintenance
func (s *PreventiveMaintenanceService) AnalyzeMaintenanceEffectiveness(
	ctx context.Context,
	scheduleID domain.ID,
	tenantID domain.ID,
) (*MaintenanceEffectivenessReport, error) {
	// In real implementation, fetch execution history and analyze trends
	report := &MaintenanceEffectivenessReport{
		ScheduleID:        scheduleID,
		AnalysisPeriod:    "Last 12 months",
		TotalExecutions:   12,
		OnTimeCompletionRate: 85.5,
		AverageCostPerExecution: domain.Money{Amount: 150000, Currency: "XOF"},
		EffectivenessScore: 78.5,
		Recommendations: []string{
			"Consider extending maintenance intervals for low-wear components",
			"Improve material procurement process to reduce costs",
			"Increase contractor training for complex procedures",
		},
	}

	return report, nil
}

// MaintenanceEffectivenessReport represents an effectiveness analysis report
type MaintenanceEffectivenessReport struct {
	ScheduleID               domain.ID     `json:"schedule_id"`
	AnalysisPeriod          string        `json:"analysis_period"`
	TotalExecutions         int           `json:"total_executions"`
	OnTimeCompletionRate    float64       `json:"on_time_completion_rate_percent"`
	AverageCostPerExecution domain.Money  `json:"average_cost_per_execution"`
	CostTrend               string        `json:"cost_trend"`
	EffectivenessScore      float64       `json:"effectiveness_score"`
	IssuesPrevented         int           `json:"issues_prevented"`
	CostSavings             domain.Money  `json:"cost_savings"`
	Recommendations         []string      `json:"recommendations"`
	GeneratedAt             time.Time     `json:"generated_at"`
}

// Helper methods

// validateSchedule validates a preventive maintenance schedule
func (s *PreventiveMaintenanceService) validateSchedule(schedule *PreventiveMaintenanceSchedule) error {
	if schedule.Name == "" {
		return fmt.Errorf("schedule name is required")
	}

	if len(schedule.PropertyIDs) == 0 {
		return fmt.Errorf("at least one property is required")
	}

	if schedule.RecurrencePattern.Frequency == "" {
		return fmt.Errorf("recurrence pattern is required")
	}

	if schedule.EstimatedDuration <= 0 {
		return fmt.Errorf("estimated duration must be positive")
	}

	return nil
}

// validateExecutionRecord validates an execution record
func (s *PreventiveMaintenanceService) validateExecutionRecord(record *PreventiveExecutionRecord) error {
	if record.WorkOrderID.IsEmpty() {
		return fmt.Errorf("work order ID is required")
	}

	if record.ContractorID.IsEmpty() {
		return fmt.Errorf("contractor ID is required")
	}

	if record.CompletionStatus == "" {
		return fmt.Errorf("completion status is required")
	}

	return nil
}

// calculateNextScheduledDate calculates the next scheduled date based on recurrence pattern
func (s *PreventiveMaintenanceService) calculateNextScheduledDate(
	from time.Time,
	pattern maintenanceDomain.RecurrencePattern,
) time.Time {
	switch pattern.Frequency {
	case maintenanceDomain.RecurrenceFrequencyDaily:
		return from.AddDate(0, 0, pattern.Interval)
	case maintenanceDomain.RecurrenceFrequencyWeekly:
		return from.AddDate(0, 0, pattern.Interval*7)
	case maintenanceDomain.RecurrenceFrequencyMonthly:
		return from.AddDate(0, pattern.Interval, 0)
	case maintenanceDomain.RecurrenceFrequencyQuarterly:
		return from.AddDate(0, pattern.Interval*3, 0)
	case maintenanceDomain.RecurrenceFrequencyYearly:
		return from.AddDate(pattern.Interval, 0, 0)
	default:
		return from.AddDate(0, 1, 0) // Default to monthly
	}
}

// getActivityType determines the activity type based on work order
func (s *PreventiveMaintenanceService) getActivityType(wo *maintenanceDomain.WorkOrder) CalendarActivityType {
	if wo.Type == maintenanceDomain.WorkOrderTypePreventive {
		return ActivityTypePreventive
	}
	
	if wo.Priority == maintenanceDomain.MaintenancePriorityEmergency {
		return ActivityTypeEmergency
	}

	return ActivityTypeReactive
}

// calculateWorkloadAnalysis calculates workload analysis for calendar activities
func (s *PreventiveMaintenanceService) calculateWorkloadAnalysis(activities []CalendarActivity) WorkloadAnalysis {
	analysis := WorkloadAnalysis{
		TotalActivities:      len(activities),
		ActivitiesByCategory: make(map[string]int),
		ActivitiesByPriority: make(map[string]int),
		PeakDays:             make([]WorkloadDay, 0),
		LightDays:            make([]WorkloadDay, 0),
		TotalEstimatedCost:   domain.Money{Amount: 0, Currency: "XOF"},
	}

	// Count by category and priority
	for _, activity := range activities {
		analysis.ActivitiesByCategory[string(activity.Category)]++
		analysis.ActivitiesByPriority[string(activity.Priority)]++
		analysis.TotalEstimatedCost.Amount += activity.EstimatedCost.Amount

		// Estimate hours based on category
		estimatedHours := s.estimateActivityHours(activity.Category)
		analysis.TotalEstimatedHours += estimatedHours
	}

	return analysis
}

// calculateResourceUtilization calculates resource utilization
func (s *PreventiveMaintenanceService) calculateResourceUtilization(
	ctx context.Context,
	activities []CalendarActivity,
	tenantID domain.ID,
) ResourceUtilization {
	utilization := ResourceUtilization{
		ContractorUtilization: make([]ContractorUtilization, 0),
		CategoryDistribution:  make([]CategoryDistribution, 0),
	}

	// Calculate contractor utilization
	contractorWorkload := make(map[domain.ID]*ContractorUtilization)
	for _, activity := range activities {
		if activity.AssignedContractorID != nil {
			if _, exists := contractorWorkload[*activity.AssignedContractorID]; !exists {
				contractorWorkload[*activity.AssignedContractorID] = &ContractorUtilization{
					ContractorID:   *activity.AssignedContractorID,
					ContractorName: activity.ContractorName,
				}
			}
			
			contractor := contractorWorkload[*activity.AssignedContractorID]
			contractor.AssignedHours += s.estimateActivityHours(activity.Category)
			contractor.AssignedActivities++
		}
	}

	for _, contractor := range contractorWorkload {
		// Assume 40-hour work week capacity
		contractor.UtilizationRate = (contractor.AssignedHours / 40.0) * 100
		utilization.ContractorUtilization = append(utilization.ContractorUtilization, *contractor)
	}

	return utilization
}

// detectScheduleConflicts detects scheduling conflicts
func (s *PreventiveMaintenanceService) detectScheduleConflicts(activities []CalendarActivity) []ScheduleConflict {
	conflicts := make([]ScheduleConflict, 0)

	// Sort activities by start date
	sort.Slice(activities, func(i, j int) bool {
		return activities[i].StartDate.Before(activities[j].StartDate)
	})

	// Check for overlapping activities with same contractor
	contractorActivities := make(map[domain.ID][]CalendarActivity)
	for _, activity := range activities {
		if activity.AssignedContractorID != nil {
			contractorActivities[*activity.AssignedContractorID] = append(
				contractorActivities[*activity.AssignedContractorID], activity)
		}
	}

	for contractorID, contractorActivities := range contractorActivities {
		for i := 0; i < len(contractorActivities)-1; i++ {
			current := contractorActivities[i]
			next := contractorActivities[i+1]

			if s.activitiesOverlap(current, next) {
				conflict := ScheduleConflict{
					ID:                 domain.NewID(),
					Type:               ConflictTypeContractorOverBooked,
					Severity:           ConflictSeverityHigh,
					Description:        "Contractor has overlapping assignments",
					AffectedActivities: []domain.ID{current.ID, next.ID},
					ContractorID:       &contractorID,
					ConflictDate:       current.StartDate,
					Suggestions:        s.generateConflictSuggestions(current, next),
				}
				conflicts = append(conflicts, conflict)
			}
		}
	}

	return conflicts
}

// activitiesOverlap checks if two activities overlap in time
func (s *PreventiveMaintenanceService) activitiesOverlap(a1, a2 CalendarActivity) bool {
	return a1.StartDate.Before(a2.EndDate) && a2.StartDate.Before(a1.EndDate)
}

// generateConflictSuggestions generates suggestions to resolve conflicts
func (s *PreventiveMaintenanceService) generateConflictSuggestions(a1, a2 CalendarActivity) []ConflictSuggestion {
	suggestions := make([]ConflictSuggestion, 0)

	// Suggest rescheduling the second activity
	suggestions = append(suggestions, ConflictSuggestion{
		Description:        "Reschedule second activity after first completes",
		SuggestedStartDate: a1.EndDate.Add(1 * time.Hour),
		SuggestedEndDate:   a1.EndDate.Add(1*time.Hour).Add(a2.EndDate.Sub(a2.StartDate)),
		ImpactAssessment:   "Minimal delay, maintains contractor continuity",
	})

	return suggestions
}

// estimateActivityHours estimates hours required for an activity based on category
func (s *PreventiveMaintenanceService) estimateActivityHours(category maintenanceDomain.MaintenanceCategory) float64 {
	switch category {
	case maintenanceDomain.MaintenanceCategoryPlumbing:
		return 3.0
	case maintenanceDomain.MaintenanceCategoryElectrical:
		return 4.0
	case maintenanceDomain.MaintenanceCategoryHVAC:
		return 6.0
	case maintenanceDomain.MaintenanceCategoryCarpentry:
		return 8.0
	case maintenanceDomain.MaintenanceCategoryPainting:
		return 6.0
	case maintenanceDomain.MaintenanceCategoryAppliance:
		return 2.0
	case maintenanceDomain.MaintenanceCategoryLandscaping:
		return 4.0
	case maintenanceDomain.MaintenanceCategoryCleaning:
		return 2.0
	default:
		return 4.0 // Default estimate
	}
}