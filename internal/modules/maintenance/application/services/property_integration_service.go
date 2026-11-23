package services

import (
	"context"
	"fmt"
	"time"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// PropertyIntegrationService handles integration between maintenance and property modules
type PropertyIntegrationService struct {
	maintenanceRequestRepo maintenanceDomain.MaintenanceRequestRepository
	workOrderRepo         maintenanceDomain.WorkOrderRepository
	propertyServiceAdapter PropertyServiceAdapter
	eventPublisher        domain.EventPublisher
}

// PropertyServiceAdapter defines the interface for property service integration
type PropertyServiceAdapter interface {
	GetProperty(ctx context.Context, propertyID, tenantID domain.ID) (*PropertyInfo, error)
	GetPropertiesByOwner(ctx context.Context, ownerID, tenantID domain.ID) ([]*PropertyInfo, error)
	ValidatePropertyAccess(ctx context.Context, propertyID, userID, tenantID domain.ID) error
	GetPropertyMaintenance(ctx context.Context, propertyID, tenantID domain.ID) (*PropertyMaintenanceInfo, error)
	UpdatePropertyMaintenanceScore(ctx context.Context, propertyID, tenantID domain.ID, score float64) error
}

// PropertyInfo represents essential property information for maintenance
type PropertyInfo struct {
	ID              domain.ID              `json:"id"`
	Title           string                 `json:"title"`
	Description     string                 `json:"description"`
	PropertyType    PropertyType           `json:"property_type"`
	Address         PropertyAddress        `json:"address"`
	OwnerID         domain.ID              `json:"owner_id"`
	ManagerID       *domain.ID             `json:"manager_id,omitempty"`
	Characteristics PropertyCharacteristics `json:"characteristics"`
	Status          PropertyStatus         `json:"status"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
}

// PropertyType represents different types of properties
type PropertyType string

const (
	PropertyTypeResidential PropertyType = "residential"
	PropertyTypeCommercial  PropertyType = "commercial"
	PropertyTypeIndustrial  PropertyType = "industrial"
	PropertyTypeLand        PropertyType = "land"
	PropertyTypeMixed       PropertyType = "mixed"
)

// PropertyStatus represents the status of a property
type PropertyStatus string

const (
	PropertyStatusAvailable PropertyStatus = "available"
	PropertyStatusOccupied  PropertyStatus = "occupied"
	PropertyStatusRented    PropertyStatus = "rented"
	PropertyStatusSold      PropertyStatus = "sold"
	PropertyStatusUnderConstruction PropertyStatus = "under_construction"
	PropertyStatusMaintenance PropertyStatus = "maintenance"
)

// PropertyAddress represents property address information
type PropertyAddress struct {
	Street      string  `json:"street"`
	City        string  `json:"city"`
	Region      string  `json:"region"`
	Country     string  `json:"country"`
	PostalCode  string  `json:"postal_code"`
	Latitude    *float64 `json:"latitude,omitempty"`
	Longitude   *float64 `json:"longitude,omitempty"`
}

// PropertyCharacteristics represents property characteristics
type PropertyCharacteristics struct {
	Bedrooms         int     `json:"bedrooms"`
	Bathrooms        int     `json:"bathrooms"`
	TotalArea        float64 `json:"total_area"`
	LivingArea       float64 `json:"living_area"`
	LotSize          float64 `json:"lot_size"`
	YearBuilt        int     `json:"year_built"`
	Floors           int     `json:"floors"`
	ParkingSpaces    int     `json:"parking_spaces"`
	HasGarden        bool    `json:"has_garden"`
	HasBalcony       bool    `json:"has_balcony"`
	HasElevator      bool    `json:"has_elevator"`
	HasAirConditioning bool  `json:"has_air_conditioning"`
	HasHeating       bool    `json:"has_heating"`
}

// PropertyMaintenanceInfo represents maintenance-specific property information
type PropertyMaintenanceInfo struct {
	PropertyID              domain.ID                       `json:"property_id"`
	MaintenanceScore        float64                         `json:"maintenance_score"`
	LastMaintenanceDate     *time.Time                      `json:"last_maintenance_date,omitempty"`
	TotalMaintenanceRequests int                            `json:"total_maintenance_requests"`
	PendingRequestsCount    int                             `json:"pending_requests_count"`
	AverageResolutionTime   time.Duration                   `json:"average_resolution_time"`
	MaintenanceHistory      []MaintenanceHistoryEntry       `json:"maintenance_history"`
	PreventiveSchedules     []PropertyPreventiveSchedule    `json:"preventive_schedules"`
	CommonIssues           []MaintenanceIssueCategory       `json:"common_issues"`
}

// MaintenanceHistoryEntry represents a maintenance history entry
type MaintenanceHistoryEntry struct {
	ID               domain.ID                             `json:"id"`
	Type             string                                `json:"type"` // request or work_order
	Category         maintenanceDomain.MaintenanceCategory `json:"category"`
	Priority         maintenanceDomain.MaintenancePriority `json:"priority"`
	Title            string                                `json:"title"`
	Status           string                                `json:"status"`
	Cost             *domain.Money                         `json:"cost,omitempty"`
	CreatedAt        time.Time                             `json:"created_at"`
	CompletedAt      *time.Time                            `json:"completed_at,omitempty"`
	Duration         *time.Duration                        `json:"duration,omitempty"`
}

// PropertyPreventiveSchedule represents preventive maintenance schedules for a property
type PropertyPreventiveSchedule struct {
	ID                domain.ID                             `json:"id"`
	Name              string                                `json:"name"`
	Category          maintenanceDomain.MaintenanceCategory `json:"category"`
	Frequency         string                                `json:"frequency"`
	NextScheduledDate time.Time                             `json:"next_scheduled_date"`
	LastExecutedDate  *time.Time                            `json:"last_executed_date,omitempty"`
	IsActive          bool                                  `json:"is_active"`
}

// MaintenanceIssueCategory represents common maintenance issues for a property
type MaintenanceIssueCategory struct {
	Category    maintenanceDomain.MaintenanceCategory `json:"category"`
	Count       int                                   `json:"count"`
	AverageCost domain.Money                          `json:"average_cost"`
	LastOccurrence *time.Time                        `json:"last_occurrence,omitempty"`
}

// PropertyMaintenanceInsight provides insights about property maintenance
type PropertyMaintenanceInsight struct {
	PropertyID              domain.ID                    `json:"property_id"`
	PropertyTitle           string                       `json:"property_title"`
	MaintenanceScore        float64                      `json:"maintenance_score"`
	MonthlyMaintenanceCost  domain.Money                 `json:"monthly_maintenance_cost"`
	YearlyMaintenanceCost   domain.Money                 `json:"yearly_maintenance_cost"`
	MaintenanceTrend        MaintenanceTrend             `json:"maintenance_trend"`
	PredictedIssues         []PredictedMaintenanceIssue  `json:"predicted_issues"`
	Recommendations         []MaintenanceRecommendation  `json:"recommendations"`
	ROIAnalysis             MaintenanceROIAnalysis       `json:"roi_analysis"`
	ComplianceStatus        ComplianceStatus             `json:"compliance_status"`
	WarrantyStatus          []WarrantyInfo               `json:"warranty_status"`
}

// MaintenanceTrend represents the trend in maintenance costs and frequency
type MaintenanceTrend string

const (
	TrendImproving MaintenanceTrend = "improving"
	TrendStable    MaintenanceTrend = "stable"
	TrendDeclining MaintenanceTrend = "declining"
	TrendVolatile  MaintenanceTrend = "volatile"
)

// PredictedMaintenanceIssue represents a predicted maintenance issue
type PredictedMaintenanceIssue struct {
	Category           maintenanceDomain.MaintenanceCategory `json:"category"`
	Description        string                                `json:"description"`
	Probability        float64                               `json:"probability_percent"`
	EstimatedCost      domain.Money                          `json:"estimated_cost"`
	RecommendedAction  string                                `json:"recommended_action"`
	TimeFrame          string                                `json:"time_frame"`
}

// MaintenanceRecommendation represents a maintenance recommendation
type MaintenanceRecommendation struct {
	Type            RecommendationType `json:"type"`
	Priority        Priority          `json:"priority"`
	Description     string            `json:"description"`
	EstimatedCost   domain.Money      `json:"estimated_cost"`
	EstimatedSavings domain.Money     `json:"estimated_savings"`
	Timeframe       string            `json:"timeframe"`
}

// RecommendationType represents types of maintenance recommendations
type RecommendationType string

const (
	RecommendationTypePreventive   RecommendationType = "preventive"
	RecommendationTypeCostSaving   RecommendationType = "cost_saving"
	RecommendationTypeUpgrade      RecommendationType = "upgrade"
	RecommendationTypeCompliance   RecommendationType = "compliance"
	RecommendationTypeEmergency    RecommendationType = "emergency"
)

// Priority represents recommendation priority
type Priority string

const (
	PriorityLow      Priority = "low"
	PriorityMedium   Priority = "medium"
	PriorityHigh     Priority = "high"
	PriorityCritical Priority = "critical"
)

// MaintenanceROIAnalysis represents ROI analysis for maintenance
type MaintenanceROIAnalysis struct {
	TotalInvestment      domain.Money `json:"total_investment"`
	PropertyValueIncrease domain.Money `json:"property_value_increase"`
	RentalIncomeIncrease domain.Money `json:"rental_income_increase"`
	CostSavings          domain.Money `json:"cost_savings"`
	ROIPercentage        float64      `json:"roi_percentage"`
	PaybackPeriod        string       `json:"payback_period"`
}

// ComplianceStatus represents compliance with maintenance standards
type ComplianceStatus struct {
	OverallScore        float64                `json:"overall_score"`
	SafetyCompliance    float64                `json:"safety_compliance"`
	LegalCompliance     float64                `json:"legal_compliance"`
	InsuranceCompliance float64                `json:"insurance_compliance"`
	NonCompliantAreas   []ComplianceIssue      `json:"non_compliant_areas"`
}

// ComplianceIssue represents a compliance issue
type ComplianceIssue struct {
	Area        string    `json:"area"`
	Description string    `json:"description"`
	Severity    string    `json:"severity"`
	Deadline    *time.Time `json:"deadline,omitempty"`
}

// WarrantyInfo represents warranty information for property components
type WarrantyInfo struct {
	Component       string     `json:"component"`
	WarrantyProvider string    `json:"warranty_provider"`
	StartDate       time.Time  `json:"start_date"`
	EndDate         time.Time  `json:"end_date"`
	IsActive        bool       `json:"is_active"`
	CoverageDetails string     `json:"coverage_details"`
}

// NewPropertyIntegrationService creates a new property integration service
func NewPropertyIntegrationService(
	maintenanceRequestRepo maintenanceDomain.MaintenanceRequestRepository,
	workOrderRepo maintenanceDomain.WorkOrderRepository,
	propertyServiceAdapter PropertyServiceAdapter,
	eventPublisher domain.EventPublisher,
) *PropertyIntegrationService {
	return &PropertyIntegrationService{
		maintenanceRequestRepo: maintenanceRequestRepo,
		workOrderRepo:         workOrderRepo,
		propertyServiceAdapter: propertyServiceAdapter,
		eventPublisher:        eventPublisher,
	}
}

// GetPropertyMaintenanceInsights generates comprehensive maintenance insights for a property
func (s *PropertyIntegrationService) GetPropertyMaintenanceInsights(
	ctx context.Context,
	propertyID, tenantID domain.ID,
) (*PropertyMaintenanceInsight, error) {
	// Get property information
	property, err := s.propertyServiceAdapter.GetProperty(ctx, propertyID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property: %w", err)
	}

	// Get maintenance history
	maintenanceRequests, err := s.maintenanceRequestRepo.FindByProperty(ctx, propertyID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get maintenance requests: %w", err)
	}

	workOrders, err := s.workOrderRepo.FindByProperty(ctx, propertyID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get work orders: %w", err)
	}

	// Calculate maintenance metrics
	insights := &PropertyMaintenanceInsight{
		PropertyID:    propertyID,
		PropertyTitle: property.Title,
	}

	// Calculate maintenance score (0-100)
	insights.MaintenanceScore = s.calculateMaintenanceScore(maintenanceRequests, workOrders, property)

	// Calculate costs
	insights.MonthlyMaintenanceCost = s.calculateMonthlyMaintenanceCost(workOrders)
	insights.YearlyMaintenanceCost = domain.Money{
		Amount:   insights.MonthlyMaintenanceCost.Amount * 12,
		Currency: insights.MonthlyMaintenanceCost.Currency,
	}

	// Determine trend
	insights.MaintenanceTrend = s.analyzeMaintenanceTrend(workOrders)

	// Generate predictions
	insights.PredictedIssues = s.predictMaintenanceIssues(maintenanceRequests, workOrders, property)

	// Generate recommendations
	insights.Recommendations = s.generateMaintenanceRecommendations(insights, property, maintenanceRequests, workOrders)

	// Calculate ROI
	insights.ROIAnalysis = s.calculateMaintenanceROI(workOrders, property)

	// Check compliance
	insights.ComplianceStatus = s.assessComplianceStatus(property, maintenanceRequests, workOrders)

	// Check warranties
	insights.WarrantyStatus = s.getWarrantyStatus(property)

	return insights, nil
}

// CreateMaintenanceRequestFromProperty creates a maintenance request for a property
func (s *PropertyIntegrationService) CreateMaintenanceRequestFromProperty(
	ctx context.Context,
	propertyID domain.ID,
	request *CreateMaintenanceRequestFromPropertyRequest,
	tenantID domain.ID,
) (*maintenanceDomain.MaintenanceRequest, error) {
	// Validate property access
	err := s.propertyServiceAdapter.ValidatePropertyAccess(ctx, propertyID, request.RequestedBy, tenantID)
	if err != nil {
		return nil, fmt.Errorf("property access validation failed: %w", err)
	}

	// Get property information
	property, err := s.propertyServiceAdapter.GetProperty(ctx, propertyID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get property: %w", err)
	}

	// Create contact info
	contactInfo := maintenanceDomain.RequestorContactInfo{
		Name:  "Property Request", // Default name
		Email: request.ContactEmail,
		Phone: request.ContactPhone,
		PreferredContact: maintenanceDomain.ContactMethodEmail,
	}

	// Create maintenance request
	maintenanceRequest, err := maintenanceDomain.NewMaintenanceRequest(
		propertyID,
		request.RequestedBy,
		maintenanceDomain.RequestorTypeOwner, // Default to owner
		contactInfo,
		request.Category,
		request.Priority,
		request.Title,
		request.Description,
		false, // Default to no approval required
		tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create maintenance request: %w", err)
	}

	// Set additional property-specific information
	maintenanceRequest.Location = request.Location
	maintenanceRequest.AccessInstructions = request.AccessInstructions
	if property.ManagerID != nil {
		maintenanceRequest.AssignedTo = property.ManagerID
	}

	// Save to repository
	if err := s.maintenanceRequestRepo.Create(ctx, maintenanceRequest); err != nil {
		return nil, fmt.Errorf("failed to save maintenance request: %w", err)
	}

	// Update property maintenance score
	s.updatePropertyMaintenanceScore(ctx, propertyID, tenantID)

	return maintenanceRequest, nil
}

// CreateMaintenanceRequestFromPropertyRequest represents request to create maintenance from property
type CreateMaintenanceRequestFromPropertyRequest struct {
	Title              string                                `json:"title" binding:"required"`
	Description        string                                `json:"description" binding:"required"`
	Category           maintenanceDomain.MaintenanceCategory `json:"category" binding:"required"`
	Priority           maintenanceDomain.MaintenancePriority `json:"priority" binding:"required"`
	RequestedBy        domain.ID                             `json:"requested_by" binding:"required"`
	ContactEmail       string                                `json:"contact_email"`
	ContactPhone       string                                `json:"contact_phone"`
	Location           string                                `json:"location"`
	AccessInstructions string                                `json:"access_instructions"`
	ImageURLs          []string                              `json:"image_urls"`
}

// GetPropertiesMaintenanceOverview gets maintenance overview for multiple properties
func (s *PropertyIntegrationService) GetPropertiesMaintenanceOverview(
	ctx context.Context,
	ownerID, tenantID domain.ID,
) ([]*PropertyMaintenanceOverview, error) {
	// Get properties for owner
	properties, err := s.propertyServiceAdapter.GetPropertiesByOwner(ctx, ownerID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get properties: %w", err)
	}

	overview := make([]*PropertyMaintenanceOverview, 0, len(properties))

	for _, property := range properties {
		// Get maintenance data for each property
		maintenanceRequests, err := s.maintenanceRequestRepo.FindByProperty(ctx, property.ID, tenantID)
		if err != nil {
			continue // Skip properties with errors
		}

		workOrders, err := s.workOrderRepo.FindByProperty(ctx, property.ID, tenantID)
		if err != nil {
			continue // Skip properties with errors
		}

		propertyOverview := &PropertyMaintenanceOverview{
			PropertyID:            property.ID,
			PropertyTitle:         property.Title,
			PropertyType:          property.PropertyType,
			MaintenanceScore:      s.calculateMaintenanceScore(maintenanceRequests, workOrders, property),
			PendingRequestsCount:  s.countPendingRequests(maintenanceRequests),
			MonthlyMaintenanceCost: s.calculateMonthlyMaintenanceCost(workOrders),
			LastMaintenanceDate:   s.getLastMaintenanceDate(workOrders),
			NextScheduledMaintenance: s.getNextScheduledMaintenance(property.ID, tenantID),
			MaintenanceTrend:      s.analyzeMaintenanceTrend(workOrders),
		}

		overview = append(overview, propertyOverview)
	}

	return overview, nil
}

// PropertyMaintenanceOverview represents maintenance overview for a property
type PropertyMaintenanceOverview struct {
	PropertyID               domain.ID        `json:"property_id"`
	PropertyTitle            string           `json:"property_title"`
	PropertyType             PropertyType     `json:"property_type"`
	MaintenanceScore         float64          `json:"maintenance_score"`
	PendingRequestsCount     int              `json:"pending_requests_count"`
	MonthlyMaintenanceCost   domain.Money     `json:"monthly_maintenance_cost"`
	LastMaintenanceDate      *time.Time       `json:"last_maintenance_date,omitempty"`
	NextScheduledMaintenance *time.Time       `json:"next_scheduled_maintenance,omitempty"`
	MaintenanceTrend         MaintenanceTrend `json:"maintenance_trend"`
}

// Helper methods

// calculateMaintenanceScore calculates a maintenance score for a property
func (s *PropertyIntegrationService) calculateMaintenanceScore(
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
	property *PropertyInfo,
) float64 {
	if len(workOrders) == 0 {
		return 100.0 // No maintenance history means perfect score
	}

	score := 100.0

	// Deduct points for pending/overdue requests
	pendingCount := s.countPendingRequests(requests)
	score -= float64(pendingCount) * 5.0

	// Consider work order completion rate
	completedCount := 0
	for _, wo := range workOrders {
		if wo.Status == maintenanceDomain.WorkOrderStatusCompleted {
			completedCount++
		}
	}

	completionRate := float64(completedCount) / float64(len(workOrders))
	score = score * completionRate

	// Consider property age (older properties naturally have more maintenance)
	if property.Characteristics.YearBuilt > 0 {
		age := time.Now().Year() - property.Characteristics.YearBuilt
		if age > 20 {
			ageDeduction := float64(age-20) * 0.5
			score -= ageDeduction
		}
	}

	// Ensure score is between 0 and 100
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return score
}

// calculateMonthlyMaintenanceCost calculates average monthly maintenance cost
func (s *PropertyIntegrationService) calculateMonthlyMaintenanceCost(workOrders []*maintenanceDomain.WorkOrder) domain.Money {
	if len(workOrders) == 0 {
		return domain.Money{Amount: 0, Currency: "XOF"}
	}

	totalCost := int64(0)
	currency := "XOF"
	validOrders := 0

	for _, wo := range workOrders {
		if wo.ActualCost != nil && wo.ActualCost.Amount > 0 {
			totalCost += wo.ActualCost.Amount
			currency = wo.ActualCost.Currency
			validOrders++
		} else if wo.EstimatedCost.Amount > 0 {
			totalCost += wo.EstimatedCost.Amount
			currency = wo.EstimatedCost.Currency
			validOrders++
		}
	}

	if validOrders == 0 {
		return domain.Money{Amount: 0, Currency: currency}
	}

	// Calculate monthly average (assuming data spans multiple months)
	monthsSpan := s.calculateMonthsSpan(workOrders)
	if monthsSpan == 0 {
		monthsSpan = 1
	}

	monthlyAverage := totalCost / int64(monthsSpan)
	return domain.Money{Amount: monthlyAverage, Currency: currency}
}

// analyzeMaintenanceTrend analyzes the trend in maintenance
func (s *PropertyIntegrationService) analyzeMaintenanceTrend(workOrders []*maintenanceDomain.WorkOrder) MaintenanceTrend {
	if len(workOrders) < 3 {
		return TrendStable
	}

	// Simple trend analysis based on recent vs older costs
	recentCosts := make([]int64, 0)
	olderCosts := make([]int64, 0)

	cutoffDate := time.Now().AddDate(0, -6, 0) // 6 months ago

	for _, wo := range workOrders {
		cost := int64(0)
		if wo.ActualCost != nil {
			cost = wo.ActualCost.Amount
		} else {
			cost = wo.EstimatedCost.Amount
		}

		if wo.CreatedAt.After(cutoffDate) {
			recentCosts = append(recentCosts, cost)
		} else {
			olderCosts = append(olderCosts, cost)
		}
	}

	if len(recentCosts) == 0 || len(olderCosts) == 0 {
		return TrendStable
	}

	recentAvg := s.calculateAverageCost(recentCosts)
	olderAvg := s.calculateAverageCost(olderCosts)

	if recentAvg < olderAvg*0.8 {
		return TrendImproving
	} else if recentAvg > olderAvg*1.2 {
		return TrendDeclining
	} else {
		return TrendStable
	}
}

// predictMaintenanceIssues predicts potential maintenance issues
func (s *PropertyIntegrationService) predictMaintenanceIssues(
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
	property *PropertyInfo,
) []PredictedMaintenanceIssue {
	predictions := make([]PredictedMaintenanceIssue, 0)

	// Analyze historical patterns
	categoryFrequency := make(map[maintenanceDomain.MaintenanceCategory]int)
	for _, req := range requests {
		categoryFrequency[req.Category]++
	}
	for _, wo := range workOrders {
		categoryFrequency[wo.Category]++
	}

	// Predict based on frequency and property age
	propertyAge := 0
	if property.Characteristics.YearBuilt > 0 {
		propertyAge = time.Now().Year() - property.Characteristics.YearBuilt
	}

	// Common age-related issues
	if propertyAge > 15 {
		predictions = append(predictions, PredictedMaintenanceIssue{
			Category:          maintenanceDomain.MaintenanceCategoryHVAC,
			Description:       "HVAC system may require major maintenance or replacement",
			Probability:       65.0,
			EstimatedCost:     domain.Money{Amount: 500000, Currency: "XOF"},
			RecommendedAction: "Schedule HVAC inspection and maintenance",
			TimeFrame:         "Next 12 months",
		})
	}

	if propertyAge > 20 {
		predictions = append(predictions, PredictedMaintenanceIssue{
			Category:          maintenanceDomain.MaintenanceCategoryPlumbing,
			Description:       "Plumbing fixtures and pipes may need replacement",
			Probability:       45.0,
			EstimatedCost:     domain.Money{Amount: 300000, Currency: "XOF"},
			RecommendedAction: "Conduct comprehensive plumbing inspection",
			TimeFrame:         "Next 18 months",
		})
	}

	return predictions
}

// generateMaintenanceRecommendations generates maintenance recommendations
func (s *PropertyIntegrationService) generateMaintenanceRecommendations(
	insights *PropertyMaintenanceInsight,
	property *PropertyInfo,
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
) []MaintenanceRecommendation {
	recommendations := make([]MaintenanceRecommendation, 0)

	// Low maintenance score recommendations
	if insights.MaintenanceScore < 60 {
		recommendations = append(recommendations, MaintenanceRecommendation{
			Type:            RecommendationTypePreventive,
			Priority:        PriorityHigh,
			Description:     "Implement comprehensive preventive maintenance program",
			EstimatedCost:   domain.Money{Amount: 200000, Currency: "XOF"},
			EstimatedSavings: domain.Money{Amount: 500000, Currency: "XOF"},
			Timeframe:       "Next 3 months",
		})
	}

	// Cost-based recommendations
	if insights.MonthlyMaintenanceCost.Amount > 100000 {
		recommendations = append(recommendations, MaintenanceRecommendation{
			Type:            RecommendationTypeCostSaving,
			Priority:        PriorityMedium,
			Description:     "Review maintenance contracts and negotiate better rates",
			EstimatedCost:   domain.Money{Amount: 50000, Currency: "XOF"},
			EstimatedSavings: domain.Money{Amount: 20000, Currency: "XOF"}, // Monthly
			Timeframe:       "Next month",
		})
	}

	return recommendations
}

// calculateMaintenanceROI calculates ROI for maintenance investments
func (s *PropertyIntegrationService) calculateMaintenanceROI(
	workOrders []*maintenanceDomain.WorkOrder,
	property *PropertyInfo,
) MaintenanceROIAnalysis {
	totalInvestment := int64(0)
	for _, wo := range workOrders {
		if wo.ActualCost != nil {
			totalInvestment += wo.ActualCost.Amount
		} else {
			totalInvestment += wo.EstimatedCost.Amount
		}
	}

	// Estimate property value increase (simplified)
	valueIncrease := totalInvestment / 2 // Assume 50% of maintenance cost adds to property value
	
	// Estimate rental income increase (simplified)
	rentalIncrease := totalInvestment / 10 // Monthly rental increase

	roi := float64(valueIncrease+rentalIncrease*12) / float64(totalInvestment) * 100

	return MaintenanceROIAnalysis{
		TotalInvestment:      domain.Money{Amount: totalInvestment, Currency: "XOF"},
		PropertyValueIncrease: domain.Money{Amount: valueIncrease, Currency: "XOF"},
		RentalIncomeIncrease: domain.Money{Amount: rentalIncrease, Currency: "XOF"},
		CostSavings:          domain.Money{Amount: 0, Currency: "XOF"},
		ROIPercentage:        roi,
		PaybackPeriod:        "24 months",
	}
}

// assessComplianceStatus assesses compliance with maintenance standards
func (s *PropertyIntegrationService) assessComplianceStatus(
	property *PropertyInfo,
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
) ComplianceStatus {
	// Simplified compliance assessment
	safetyCompliance := 85.0
	legalCompliance := 90.0
	insuranceCompliance := 95.0

	// Check for safety-related overdue maintenance
	overdueCount := 0
	for _, req := range requests {
		if req.Priority == maintenanceDomain.MaintenancePriorityEmergency &&
		   req.Status == maintenanceDomain.MaintenanceRequestStatusSubmitted {
			overdueCount++
		}
	}

	if overdueCount > 0 {
		safetyCompliance -= float64(overdueCount) * 10
	}

	overallScore := (safetyCompliance + legalCompliance + insuranceCompliance) / 3

	return ComplianceStatus{
		OverallScore:        overallScore,
		SafetyCompliance:    safetyCompliance,
		LegalCompliance:     legalCompliance,
		InsuranceCompliance: insuranceCompliance,
		NonCompliantAreas:   make([]ComplianceIssue, 0),
	}
}

// getWarrantyStatus gets warranty status for property components
func (s *PropertyIntegrationService) getWarrantyStatus(property *PropertyInfo) []WarrantyInfo {
	// Simplified warranty information
	warranties := make([]WarrantyInfo, 0)

	// Add some common warranties based on property age
	if property.Characteristics.YearBuilt > 2020 {
		warranties = append(warranties, WarrantyInfo{
			Component:        "HVAC System",
			WarrantyProvider: "Manufacturer Warranty",
			StartDate:        time.Date(property.Characteristics.YearBuilt, 1, 1, 0, 0, 0, 0, time.UTC),
			EndDate:          time.Date(property.Characteristics.YearBuilt+5, 1, 1, 0, 0, 0, 0, time.UTC),
			IsActive:         time.Now().Year() < property.Characteristics.YearBuilt+5,
			CoverageDetails:  "Parts and labor for HVAC system components",
		})
	}

	return warranties
}

// updatePropertyMaintenanceScore updates the maintenance score for a property
func (s *PropertyIntegrationService) updatePropertyMaintenanceScore(
	ctx context.Context,
	propertyID, tenantID domain.ID,
) {
	// This would be called asynchronously to update the property's maintenance score
	// For now, we'll just log that it should be updated
	go func() {
		// Get current maintenance data
		requests, _ := s.maintenanceRequestRepo.FindByProperty(ctx, propertyID, tenantID)
		workOrders, _ := s.workOrderRepo.FindByProperty(ctx, propertyID, tenantID)
		property, _ := s.propertyServiceAdapter.GetProperty(ctx, propertyID, tenantID)
		
		if property != nil {
			score := s.calculateMaintenanceScore(requests, workOrders, property)
			s.propertyServiceAdapter.UpdatePropertyMaintenanceScore(ctx, propertyID, tenantID, score)
		}
	}()
}

// Helper utility methods

func (s *PropertyIntegrationService) countPendingRequests(requests []*maintenanceDomain.MaintenanceRequest) int {
	count := 0
	for _, req := range requests {
		if req.Status == maintenanceDomain.MaintenanceRequestStatusSubmitted {
			count++
		}
	}
	return count
}

func (s *PropertyIntegrationService) getLastMaintenanceDate(workOrders []*maintenanceDomain.WorkOrder) *time.Time {
	var latest *time.Time
	for _, wo := range workOrders {
		if wo.ActualEndDate != nil {
			if latest == nil || wo.ActualEndDate.After(*latest) {
				latest = wo.ActualEndDate
			}
		}
	}
	return latest
}

func (s *PropertyIntegrationService) getNextScheduledMaintenance(propertyID, tenantID domain.ID) *time.Time {
	// In real implementation, this would query preventive maintenance schedules
	// For now, return nil
	return nil
}

func (s *PropertyIntegrationService) calculateMonthsSpan(workOrders []*maintenanceDomain.WorkOrder) int {
	if len(workOrders) == 0 {
		return 1
	}

	var earliest, latest time.Time
	for i, wo := range workOrders {
		if i == 0 {
			earliest = wo.CreatedAt
			latest = wo.CreatedAt
		} else {
			if wo.CreatedAt.Before(earliest) {
				earliest = wo.CreatedAt
			}
			if wo.CreatedAt.After(latest) {
				latest = wo.CreatedAt
			}
		}
	}

	months := int(latest.Sub(earliest).Hours() / (24 * 30))
	if months == 0 {
		return 1
	}
	return months
}

func (s *PropertyIntegrationService) calculateAverageCost(costs []int64) float64 {
	if len(costs) == 0 {
		return 0
	}

	total := int64(0)
	for _, cost := range costs {
		total += cost
	}

	return float64(total) / float64(len(costs))
}