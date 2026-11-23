package services

import (
	"context"
	"fmt"
	"sort"
	"time"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// ContractorPerformanceService monitors and analyzes contractor performance
type ContractorPerformanceService struct {
	contractorRepo maintenanceDomain.ContractorRepository
	workOrderRepo  maintenanceDomain.WorkOrderRepository
}

// NewContractorPerformanceService creates a new contractor performance service
func NewContractorPerformanceService(
	contractorRepo maintenanceDomain.ContractorRepository,
	workOrderRepo maintenanceDomain.WorkOrderRepository,
) *ContractorPerformanceService {
	return &ContractorPerformanceService{
		contractorRepo: contractorRepo,
		workOrderRepo:  workOrderRepo,
	}
}

// PerformanceReportRequest defines criteria for performance reports
type PerformanceReportRequest struct {
	StartDate        time.Time                              `json:"start_date"`
	EndDate          time.Time                              `json:"end_date"`
	Category         *maintenanceDomain.MaintenanceCategory `json:"category,omitempty"`
	MinimumJobs      int                                    `json:"minimum_jobs"`
	IncludeInactive  bool                                   `json:"include_inactive"`
}

// ContractorPerformanceReport contains comprehensive performance analysis
type ContractorPerformanceReport struct {
	GeneratedAt       time.Time                    `json:"generated_at"`
	ReportPeriod      string                       `json:"report_period"`
	TotalContractors  int                          `json:"total_contractors"`
	ActiveContractors int                          `json:"active_contractors"`
	TopPerformers     []*ContractorPerformanceMetrics `json:"top_performers"`
	UnderPerformers   []*ContractorPerformanceMetrics `json:"under_performers"`
	CategoryBreakdown map[string]*CategoryStats    `json:"category_breakdown"`
	Summary           *PerformanceSummary          `json:"summary"`
}

// CategoryStats represents performance statistics for a category
type CategoryStats struct {
	Category               string  `json:"category"`
	TotalContractors       int     `json:"total_contractors"`
	AverageRating          float64 `json:"average_rating"`
	AverageCompletionRate  float64 `json:"average_completion_rate"`
	AverageResponseTime    float64 `json:"average_response_time"`
	TotalWorkOrders        int     `json:"total_work_orders"`
}

// PerformanceSummary provides overall performance insights
type PerformanceSummary struct {
	OverallAverageRating     float64 `json:"overall_average_rating"`
	OverallCompletionRate    float64 `json:"overall_completion_rate"`
	OverallOnTimeRate        float64 `json:"overall_on_time_rate"`
	TotalWorkOrdersCompleted int     `json:"total_work_orders_completed"`
	ContractorsNeedingReview int     `json:"contractors_needing_review"`
	EmergencyResponseTime    float64 `json:"emergency_response_time"`
}

// ContractorAlert represents an alert about contractor performance
type ContractorAlert struct {
	ContractorID   domain.ID                   `json:"contractor_id"`
	ContractorName string                      `json:"contractor_name"`
	AlertType      ContractorAlertType         `json:"alert_type"`
	Severity       ContractorAlertSeverity     `json:"severity"`
	Message        string                      `json:"message"`
	CreatedAt      time.Time                   `json:"created_at"`
	Details        map[string]interface{}      `json:"details"`
}

// ContractorAlertType represents different types of contractor alerts
type ContractorAlertType string

const (
	AlertTypePerformanceDecline     ContractorAlertType = "performance_decline"
	AlertTypeLowRating             ContractorAlertType = "low_rating"
	AlertTypeExcessiveDelays       ContractorAlertType = "excessive_delays"
	AlertTypeBudgetOverruns        ContractorAlertType = "budget_overruns"
	AlertTypeInsuranceExpiring     ContractorAlertType = "insurance_expiring"
	AlertTypeCertificationExpiring ContractorAlertType = "certification_expiring"
	AlertTypeInactive              ContractorAlertType = "inactive"
	AlertTypeLowWorkVolume         ContractorAlertType = "low_work_volume"
)

// ContractorAlertSeverity represents alert severity levels
type ContractorAlertSeverity string

const (
	AlertSeverityLow      ContractorAlertSeverity = "low"
	AlertSeverityMedium   ContractorAlertSeverity = "medium"
	AlertSeverityHigh     ContractorAlertSeverity = "high"
	AlertSeverityCritical ContractorAlertSeverity = "critical"
)

// GeneratePerformanceReport creates a comprehensive performance report
func (s *ContractorPerformanceService) GeneratePerformanceReport(
	ctx context.Context,
	request PerformanceReportRequest,
	tenantID domain.ID,
) (*ContractorPerformanceReport, error) {
	// Get all contractors based on criteria
	var contractors []*maintenanceDomain.Contractor
	var err error

	if request.Category != nil {
		contractors, err = s.contractorRepo.FindBySpecialty(ctx, *request.Category, tenantID)
	} else {
		contractors, err = s.contractorRepo.List(ctx, tenantID, 0, 1000) // Get all contractors
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get contractors: %w", err)
	}

	// Filter contractors if needed
	if !request.IncludeInactive {
		activeContractors := make([]*maintenanceDomain.Contractor, 0)
		for _, contractor := range contractors {
			if contractor.Status == maintenanceDomain.ContractorStatusActive {
				activeContractors = append(activeContractors, contractor)
			}
		}
		contractors = activeContractors
	}

	// Get performance metrics for each contractor
	performanceMetrics := make([]*ContractorPerformanceMetrics, 0, len(contractors))
	categoryStats := make(map[string]*CategoryStats)
	totalRating := 0.0
	totalCompletionRate := 0.0
	totalOnTimeRate := 0.0
	totalCompletedOrders := 0
	contractorsWithData := 0

	for _, contractor := range contractors {
		metrics, err := s.getContractorMetricsForPeriod(ctx, contractor, request.StartDate, request.EndDate)
		if err != nil {
			continue // Skip contractors with errors
		}

		// Filter by minimum jobs requirement
		if metrics.CompletedWorkOrders < request.MinimumJobs {
			continue
		}

		performanceMetrics = append(performanceMetrics, metrics)

		// Accumulate overall stats
		if metrics.CompletedWorkOrders > 0 {
			totalRating += metrics.AverageRating
			totalCompletionRate += metrics.CompletionRate
			totalOnTimeRate += metrics.OnTimeRate
			totalCompletedOrders += metrics.CompletedWorkOrders
			contractorsWithData++
		}

		// Update category stats
		for _, specialty := range contractor.Specialties {
			categoryKey := string(specialty)
			if _, exists := categoryStats[categoryKey]; !exists {
				categoryStats[categoryKey] = &CategoryStats{
					Category: categoryKey,
				}
			}
			
			stats := categoryStats[categoryKey]
			stats.TotalContractors++
			stats.AverageRating = (stats.AverageRating*float64(stats.TotalContractors-1) + metrics.AverageRating) / float64(stats.TotalContractors)
			stats.AverageCompletionRate = (stats.AverageCompletionRate*float64(stats.TotalContractors-1) + metrics.CompletionRate) / float64(stats.TotalContractors)
			stats.AverageResponseTime = (stats.AverageResponseTime*float64(stats.TotalContractors-1) + metrics.AverageResolutionTime.Hours()) / float64(stats.TotalContractors)
			stats.TotalWorkOrders += metrics.CompletedWorkOrders
		}
	}

	// Sort by performance score
	sort.Slice(performanceMetrics, func(i, j int) bool {
		return s.calculatePerformanceScore(performanceMetrics[i]) > s.calculatePerformanceScore(performanceMetrics[j])
	})

	// Identify top and under performers
	topPerformers := make([]*ContractorPerformanceMetrics, 0)
	underPerformers := make([]*ContractorPerformanceMetrics, 0)

	for _, metrics := range performanceMetrics {
		score := s.calculatePerformanceScore(metrics)
		if score >= 80 {
			topPerformers = append(topPerformers, metrics)
		} else if score < 60 {
			underPerformers = append(underPerformers, metrics)
		}
	}

	// Limit to top 10 for each category
	if len(topPerformers) > 10 {
		topPerformers = topPerformers[:10]
	}
	if len(underPerformers) > 10 {
		underPerformers = underPerformers[:10]
	}

	// Calculate overall summary
	summary := &PerformanceSummary{
		TotalWorkOrdersCompleted: totalCompletedOrders,
	}

	if contractorsWithData > 0 {
		summary.OverallAverageRating = totalRating / float64(contractorsWithData)
		summary.OverallCompletionRate = totalCompletionRate / float64(contractorsWithData)
		summary.OverallOnTimeRate = totalOnTimeRate / float64(contractorsWithData)
	}

	// Count contractors needing review (performance score < 60)
	summary.ContractorsNeedingReview = len(underPerformers)

	activeContractorCount := 0
	for _, contractor := range contractors {
		if contractor.Status == maintenanceDomain.ContractorStatusActive {
			activeContractorCount++
		}
	}

	report := &ContractorPerformanceReport{
		GeneratedAt:       time.Now(),
		ReportPeriod:      fmt.Sprintf("%s to %s", request.StartDate.Format("2006-01-02"), request.EndDate.Format("2006-01-02")),
		TotalContractors:  len(contractors),
		ActiveContractors: activeContractorCount,
		TopPerformers:     topPerformers,
		UnderPerformers:   underPerformers,
		CategoryBreakdown: categoryStats,
		Summary:           summary,
	}

	return report, nil
}

// getContractorMetricsForPeriod calculates metrics for a specific time period
func (s *ContractorPerformanceService) getContractorMetricsForPeriod(
	ctx context.Context,
	contractor *maintenanceDomain.Contractor,
	startDate, endDate time.Time,
) (*ContractorPerformanceMetrics, error) {
	workOrders, err := s.workOrderRepo.FindByContractor(ctx, contractor.ID, contractor.TenantID)
	if err != nil {
		return nil, err
	}

	// Filter work orders by date range
	filteredWorkOrders := make([]*maintenanceDomain.WorkOrder, 0)
	for _, wo := range workOrders {
		if wo.CreatedAt.After(startDate) && wo.CreatedAt.Before(endDate.AddDate(0, 0, 1)) {
			filteredWorkOrders = append(filteredWorkOrders, wo)
		}
	}

	// Use the existing calculation method but with filtered work orders
	selectionService := NewContractorSelectionService(s.contractorRepo, s.workOrderRepo)
	return selectionService.calculatePerformanceMetrics(contractor, filteredWorkOrders), nil
}

// calculatePerformanceScore calculates a composite performance score
func (s *ContractorPerformanceService) calculatePerformanceScore(metrics *ContractorPerformanceMetrics) float64 {
	// Weighted performance score calculation
	ratingWeight := 0.3
	completionWeight := 0.25
	onTimeWeight := 0.25
	budgetWeight := 0.2

	score := (metrics.AverageRating/5.0)*ratingWeight*100 +
		metrics.CompletionRate*completionWeight +
		metrics.OnTimeRate*onTimeWeight +
		0.8*budgetWeight // Default budget accuracy of 80%

	return score
}

// GenerateContractorAlerts identifies contractors that need attention
func (s *ContractorPerformanceService) GenerateContractorAlerts(
	ctx context.Context,
	tenantID domain.ID,
) ([]*ContractorAlert, error) {
	alerts := make([]*ContractorAlert, 0)

	// Get all active contractors
	contractors, err := s.contractorRepo.FindByStatus(ctx, maintenanceDomain.ContractorStatusActive, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active contractors: %w", err)
	}

	for _, contractor := range contractors {
		contractorAlerts := s.checkContractorForAlerts(ctx, contractor)
		alerts = append(alerts, contractorAlerts...)
	}

	// Check for contractors with expiring insurance
	expiringInsurance, err := s.contractorRepo.FindWithExpiringInsurance(ctx, 30, tenantID)
	if err == nil {
		for _, contractor := range expiringInsurance {
			alert := &ContractorAlert{
				ContractorID:   contractor.ID,
				ContractorName: contractor.CompanyName,
				AlertType:      AlertTypeInsuranceExpiring,
				Severity:       AlertSeverityHigh,
				Message:        "Insurance expires within 30 days",
				CreatedAt:      time.Now(),
				Details: map[string]interface{}{
					"expiry_date": contractor.InsuranceInfo.ExpiryDate,
					"provider":    contractor.InsuranceInfo.Provider,
					"policy_number": contractor.InsuranceInfo.PolicyNumber,
				},
			}
			alerts = append(alerts, alert)
		}
	}

	// Check for contractors with expiring certifications
	expiringCerts, err := s.contractorRepo.FindWithExpiringCertifications(ctx, 60, tenantID)
	if err == nil {
		for _, contractor := range expiringCerts {
			alert := &ContractorAlert{
				ContractorID:   contractor.ID,
				ContractorName: contractor.CompanyName,
				AlertType:      AlertTypeCertificationExpiring,
				Severity:       AlertSeverityMedium,
				Message:        "One or more certifications expire within 60 days",
				CreatedAt:      time.Now(),
				Details: map[string]interface{}{
					"certifications": contractor.Certifications,
				},
			}
			alerts = append(alerts, alert)
		}
	}

	// Sort alerts by severity (critical first)
	sort.Slice(alerts, func(i, j int) bool {
		severityOrder := map[ContractorAlertSeverity]int{
			AlertSeverityCritical: 4,
			AlertSeverityHigh:     3,
			AlertSeverityMedium:   2,
			AlertSeverityLow:      1,
		}
		return severityOrder[alerts[i].Severity] > severityOrder[alerts[j].Severity]
	})

	return alerts, nil
}

// checkContractorForAlerts analyzes a contractor for potential issues
func (s *ContractorPerformanceService) checkContractorForAlerts(
	ctx context.Context,
	contractor *maintenanceDomain.Contractor,
) []*ContractorAlert {
	alerts := make([]*ContractorAlert, 0)

	// Get recent performance metrics (last 3 months)
	endDate := time.Now()
	startDate := endDate.AddDate(0, -3, 0)
	
	metrics, err := s.getContractorMetricsForPeriod(ctx, contractor, startDate, endDate)
	if err != nil {
		return alerts
	}

	// Check for low rating
	if metrics.AverageRating < 3.0 && metrics.CompletedWorkOrders >= 3 {
		alert := &ContractorAlert{
			ContractorID:   contractor.ID,
			ContractorName: contractor.CompanyName,
			AlertType:      AlertTypeLowRating,
			Severity:       AlertSeverityHigh,
			Message:        fmt.Sprintf("Low average rating: %.1f/5.0", metrics.AverageRating),
			CreatedAt:      time.Now(),
			Details: map[string]interface{}{
				"average_rating":       metrics.AverageRating,
				"completed_work_orders": metrics.CompletedWorkOrders,
			},
		}
		alerts = append(alerts, alert)
	}

	// Check for low completion rate
	if metrics.CompletionRate < 80.0 && metrics.TotalWorkOrders >= 5 {
		severity := AlertSeverityMedium
		if metrics.CompletionRate < 60.0 {
			severity = AlertSeverityHigh
		}

		alert := &ContractorAlert{
			ContractorID:   contractor.ID,
			ContractorName: contractor.CompanyName,
			AlertType:      AlertTypePerformanceDecline,
			Severity:       severity,
			Message:        fmt.Sprintf("Low completion rate: %.1f%%", metrics.CompletionRate),
			CreatedAt:      time.Now(),
			Details: map[string]interface{}{
				"completion_rate":      metrics.CompletionRate,
				"total_work_orders":    metrics.TotalWorkOrders,
				"completed_work_orders": metrics.CompletedWorkOrders,
			},
		}
		alerts = append(alerts, alert)
	}

	// Check for excessive delays
	if metrics.OnTimeRate < 70.0 && metrics.CompletedWorkOrders >= 3 {
		alert := &ContractorAlert{
			ContractorID:   contractor.ID,
			ContractorName: contractor.CompanyName,
			AlertType:      AlertTypeExcessiveDelays,
			Severity:       AlertSeverityMedium,
			Message:        fmt.Sprintf("Poor on-time delivery: %.1f%%", metrics.OnTimeRate),
			CreatedAt:      time.Now(),
			Details: map[string]interface{}{
				"on_time_rate":          metrics.OnTimeRate,
				"completed_work_orders": metrics.CompletedWorkOrders,
			},
		}
		alerts = append(alerts, alert)
	}

	// Budget overrun checks would go here if we had budget accuracy data
	// Currently not available in ContractorPerformanceMetrics

	// Check for inactivity (using UpdatedAt from contractor as proxy)
	daysSinceLastActive := time.Since(contractor.UpdatedAt).Hours() / 24
	if daysSinceLastActive > 60 {
		severity := AlertSeverityLow
		if daysSinceLastActive > 120 {
			severity = AlertSeverityMedium
		}

		alert := &ContractorAlert{
			ContractorID:   contractor.ID,
			ContractorName: contractor.CompanyName,
			AlertType:      AlertTypeInactive,
			Severity:       severity,
			Message:        fmt.Sprintf("No activity for %.0f days", daysSinceLastActive),
			CreatedAt:      time.Now(),
			Details: map[string]interface{}{
				"days_since_last_active": int(daysSinceLastActive),
				"last_updated":           contractor.UpdatedAt,
			},
		}
		alerts = append(alerts, alert)
	}

	// Check for low work volume (for established contractors)
	if contractor.CreatedAt.Before(time.Now().AddDate(0, -6, 0)) && metrics.TotalWorkOrders < 5 {
		alert := &ContractorAlert{
			ContractorID:   contractor.ID,
			ContractorName: contractor.CompanyName,
			AlertType:      AlertTypeLowWorkVolume,
			Severity:       AlertSeverityLow,
			Message:        fmt.Sprintf("Low work volume: %d jobs in 3 months", metrics.TotalWorkOrders),
			CreatedAt:      time.Now(),
			Details: map[string]interface{}{
				"total_work_orders": metrics.TotalWorkOrders,
				"period_months":     3,
			},
		}
		alerts = append(alerts, alert)
	}

	return alerts
}