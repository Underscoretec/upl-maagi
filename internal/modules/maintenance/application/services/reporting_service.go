package services

import (
	"context"
	"fmt"
	"sort"
	"time"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// ReportingService handles maintenance reporting and analytics
type ReportingService struct {
	maintenanceRequestRepo maintenanceDomain.MaintenanceRequestRepository
	workOrderRepo         maintenanceDomain.WorkOrderRepository
	contractorRepo        maintenanceDomain.ContractorRepository
	eventPublisher        domain.EventPublisher
}

// NewReportingService creates a new reporting service
func NewReportingService(
	maintenanceRequestRepo maintenanceDomain.MaintenanceRequestRepository,
	workOrderRepo maintenanceDomain.WorkOrderRepository,
	contractorRepo maintenanceDomain.ContractorRepository,
	eventPublisher domain.EventPublisher,
) *ReportingService {
	return &ReportingService{
		maintenanceRequestRepo: maintenanceRequestRepo,
		workOrderRepo:         workOrderRepo,
		contractorRepo:        contractorRepo,
		eventPublisher:        eventPublisher,
	}
}

// GenerateMaintenanceReport generates comprehensive maintenance reports
func (s *ReportingService) GenerateMaintenanceReport(
	ctx context.Context,
	request *GenerateReportRequest,
	tenantID domain.ID,
) (*MaintenanceReport, error) {
	// Get data for the specified date range
	requests, err := s.maintenanceRequestRepo.FindByDateRange(ctx, request.StartDate, request.EndDate, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get maintenance requests: %w", err)
	}

	workOrders, err := s.workOrderRepo.FindByDateRange(ctx, request.StartDate, request.EndDate, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get work orders: %w", err)
	}

	contractors, err := s.contractorRepo.FindActive(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get contractors: %w", err)
	}

	report := &MaintenanceReport{
		ReportID:    domain.NewID(),
		TenantID:    tenantID,
		ReportType:  request.ReportType,
		StartDate:   request.StartDate,
		EndDate:     request.EndDate,
		GeneratedAt: time.Now(),
		GeneratedBy: request.GeneratedBy,
	}

	// Generate different sections based on report type
	switch request.ReportType {
	case ReportTypeComprehensive:
		s.generateComprehensiveReport(report, requests, workOrders, contractors)
	case ReportTypeFinancial:
		s.generateFinancialReport(report, requests, workOrders)
	case ReportTypePerformance:
		s.generatePerformanceReport(report, requests, workOrders, contractors)
	case ReportTypePropertyBased:
		s.generatePropertyBasedReport(report, requests, workOrders, request.PropertyIDs)
	case ReportTypeContractorBased:
		s.generateContractorBasedReport(report, workOrders, contractors, request.ContractorIDs)
	default:
		s.generateComprehensiveReport(report, requests, workOrders, contractors)
	}

	return report, nil
}

// GetMaintenanceAnalytics gets real-time maintenance analytics
func (s *ReportingService) GetMaintenanceAnalytics(
	ctx context.Context,
	request *AnalyticsRequest,
	tenantID domain.ID,
) (*MaintenanceAnalytics, error) {
	analytics := &MaintenanceAnalytics{
		TenantID:      tenantID,
		DateRange:     DateRange{Start: request.StartDate, End: request.EndDate},
		GeneratedAt:   time.Now(),
	}

	// Get data for analytics
	requests, err := s.maintenanceRequestRepo.FindByDateRange(ctx, request.StartDate, request.EndDate, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get maintenance requests: %w", err)
	}

	workOrders, err := s.workOrderRepo.FindByDateRange(ctx, request.StartDate, request.EndDate, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get work orders: %w", err)
	}

	// Calculate analytics metrics
	analytics.RequestMetrics = s.calculateRequestMetrics(requests)
	analytics.CostMetrics = s.calculateCostMetrics(workOrders)
	analytics.PerformanceMetrics = s.calculatePerformanceMetrics(requests, workOrders)
	analytics.TrendAnalysis = s.calculateTrendAnalysis(requests, workOrders, request.StartDate, request.EndDate)
	analytics.CategoryBreakdown = s.calculateCategoryBreakdown(requests, workOrders)
	analytics.ContractorMetrics = s.calculateContractorMetrics(workOrders)

	return analytics, nil
}

// GetMaintenanceDashboard gets dashboard data for maintenance overview
func (s *ReportingService) GetMaintenanceDashboard(
	ctx context.Context,
	tenantID domain.ID,
) (*MaintenanceDashboard, error) {
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	startOfYear := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())

	// Get current month data (for monthly metrics and "Completed This Month")
	monthlyRequests, err := s.maintenanceRequestRepo.FindByDateRange(ctx, startOfMonth, now, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get monthly requests: %w", err)
	}

	monthlyWorkOrders, err := s.workOrderRepo.FindByDateRange(ctx, startOfMonth, now, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get monthly work orders: %w", err)
	}

	// Get year-to-date data
	yearlyRequests, err := s.maintenanceRequestRepo.FindByDateRange(ctx, startOfYear, now, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get yearly requests: %w", err)
	}

	yearlyWorkOrders, err := s.workOrderRepo.FindByDateRange(ctx, startOfYear, now, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get yearly work orders: %w", err)
	}

	// Get ALL pending/active requests for KPI counts (not limited to current month)
	// This ensures "Open Requests" and "In Progress" show accurate counts
	pendingRequests, _ := s.maintenanceRequestRepo.FindPendingRequests(ctx, tenantID)
	overdueRequests, _ := s.maintenanceRequestRepo.FindOverdueRequests(ctx, tenantID)

	// Get active contractors count
	activeContractors, err := s.contractorRepo.FindActive(ctx, tenantID)
	activeContractorCount := 0
	if err == nil {
		activeContractorCount = len(activeContractors)
	}

	// Calculate quick stats using ALL active requests (not just monthly)
	quickStats := s.calculateQuickStatsFromAllRequests(ctx, tenantID, monthlyRequests, pendingRequests, overdueRequests, activeContractorCount)

	// Collect all active requests for category breakdown (not just monthly)
	// This provides a meaningful chart even at the start of a new month
	allActiveRequests := s.collectAllActiveRequests(ctx, tenantID)

	dashboard := &MaintenanceDashboard{
		TenantID:    tenantID,
		GeneratedAt: now,
		CurrentMonth: DashboardPeriod{
			StartDate: startOfMonth,
			EndDate:   now,
			Metrics:   s.calculateDashboardMetrics(monthlyRequests, monthlyWorkOrders),
		},
		YearToDate: DashboardPeriod{
			StartDate: startOfYear,
			EndDate:   now,
			Metrics:   s.calculateDashboardMetrics(yearlyRequests, yearlyWorkOrders),
		},
		RecentActivities:   s.getRecentActivities(monthlyRequests, monthlyWorkOrders),
		UpcomingScheduled:  s.getUpcomingScheduled(ctx, tenantID),
		AlertsAndWarnings:  s.getAlertsAndWarnings(pendingRequests, monthlyWorkOrders),
		QuickStats:         quickStats,
		CategoryBreakdown:  s.calculateDashboardCategoryBreakdown(allActiveRequests),
	}

	return dashboard, nil
}

// calculateDashboardCategoryBreakdown calculates category breakdown for dashboard charts
func (s *ReportingService) calculateDashboardCategoryBreakdown(requests []*maintenanceDomain.MaintenanceRequest) []DashboardCategoryItem {
	categoryCount := make(map[string]int)
	totalCount := len(requests)

	// Count requests by category
	for _, req := range requests {
		category := string(req.Category)
		if category == "" {
			category = "general"
		}
		categoryCount[category]++
	}

	// Convert to slice with percentages
	items := make([]DashboardCategoryItem, 0, len(categoryCount))
	for category, count := range categoryCount {
		percentage := 0.0
		if totalCount > 0 {
			percentage = float64(count) / float64(totalCount) * 100
		}
		items = append(items, DashboardCategoryItem{
			Category:   category,
			Count:      count,
			Percentage: percentage,
		})
	}

	// Sort by count descending
	sort.Slice(items, func(i, j int) bool {
		return items[i].Count > items[j].Count
	})

	return items
}

// GetRecentActivity returns recent maintenance activity for a tenant
func (s *ReportingService) GetRecentActivity(
	ctx context.Context,
	tenantID domain.ID,
	limit int,
) ([]RecentActivity, error) {
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	// Get recent requests
	requests, err := s.maintenanceRequestRepo.FindByDateRange(ctx, startOfMonth, now, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get maintenance requests: %w", err)
	}

	// Get recent work orders
	workOrders, err := s.workOrderRepo.FindByDateRange(ctx, startOfMonth, now, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get work orders: %w", err)
	}

	activities := s.getRecentActivities(requests, workOrders)

	// Apply limit
	if limit > 0 && len(activities) > limit {
		activities = activities[:limit]
	}

	return activities, nil
}

// ExportReport exports a report in the specified format
func (s *ReportingService) ExportReport(
	ctx context.Context,
	reportID domain.ID,
	format ExportFormat,
	tenantID domain.ID,
) (*ExportedReport, error) {
	// In a real implementation, this would:
	// 1. Retrieve the report data
	// 2. Format it according to the export format (PDF, Excel, CSV)
	// 3. Store the file or return the data

	export := &ExportedReport{
		ReportID:     reportID,
		Format:       format,
		FileName:     fmt.Sprintf("maintenance_report_%s.%s", reportID.String()[:8], string(format)),
		GeneratedAt:  time.Now(),
		DownloadURL:  fmt.Sprintf("/api/v1/maintenance/reports/%s/download", reportID.String()),
		ExpiresAt:    time.Now().AddDate(0, 0, 7), // Expires in 7 days
	}

	return export, nil
}

// Helper methods for report generation

func (s *ReportingService) generateComprehensiveReport(
	report *MaintenanceReport,
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
	contractors []*maintenanceDomain.Contractor,
) {
	report.Summary = ReportSummary{
		TotalRequests:     len(requests),
		TotalWorkOrders:   len(workOrders),
		TotalCost:         s.calculateTotalCost(workOrders),
		AverageResolutionTime: s.calculateAverageResolutionTime(workOrders),
		CompletionRate:    s.calculateCompletionRate(workOrders),
	}

	report.RequestBreakdown = s.calculateRequestBreakdown(requests)
	report.CostAnalysis = s.calculateCostAnalysis(workOrders)
	report.ContractorPerformance = s.calculateContractorPerformanceReport(workOrders, contractors)
	report.TrendAnalysis = s.calculateTrendAnalysis(requests, workOrders, report.StartDate, report.EndDate)
	report.Recommendations = s.generateRecommendations(requests, workOrders)
}

func (s *ReportingService) generateFinancialReport(
	report *MaintenanceReport,
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
) {
	report.Summary = ReportSummary{
		TotalRequests:   len(requests),
		TotalWorkOrders: len(workOrders),
		TotalCost:       s.calculateTotalCost(workOrders),
	}

	report.CostAnalysis = s.calculateDetailedCostAnalysis(workOrders)
	report.BudgetAnalysis = s.calculateBudgetAnalysis(workOrders)
	report.CostTrends = s.calculateCostTrends(workOrders, report.StartDate, report.EndDate)
}

func (s *ReportingService) generatePerformanceReport(
	report *MaintenanceReport,
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
	contractors []*maintenanceDomain.Contractor,
) {
	report.Summary = ReportSummary{
		TotalRequests:         len(requests),
		TotalWorkOrders:       len(workOrders),
		AverageResolutionTime: s.calculateAverageResolutionTime(workOrders),
		CompletionRate:        s.calculateCompletionRate(workOrders),
	}

	report.PerformanceMetrics = s.calculateDetailedPerformanceMetrics(requests, workOrders)
	report.ContractorPerformance = s.calculateContractorPerformanceReport(workOrders, contractors)
	report.EfficiencyAnalysis = s.calculateEfficiencyAnalysis(workOrders)
}

func (s *ReportingService) generatePropertyBasedReport(
	report *MaintenanceReport,
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
	propertyIDs []domain.ID,
) {
	// Filter data by properties
	filteredRequests := s.filterRequestsByProperties(requests, propertyIDs)
	filteredWorkOrders := s.filterWorkOrdersByProperties(workOrders, propertyIDs)

	report.Summary = ReportSummary{
		TotalRequests:   len(filteredRequests),
		TotalWorkOrders: len(filteredWorkOrders),
		TotalCost:       s.calculateTotalCost(filteredWorkOrders),
	}

	report.PropertyAnalysis = s.calculatePropertyAnalysis(filteredRequests, filteredWorkOrders, propertyIDs)
}

func (s *ReportingService) generateContractorBasedReport(
	report *MaintenanceReport,
	workOrders []*maintenanceDomain.WorkOrder,
	contractors []*maintenanceDomain.Contractor,
	contractorIDs []domain.ID,
) {
	// Filter data by contractors
	filteredWorkOrders := s.filterWorkOrdersByContractors(workOrders, contractorIDs)
	filteredContractors := s.filterContractors(contractors, contractorIDs)

	report.Summary = ReportSummary{
		TotalWorkOrders: len(filteredWorkOrders),
		TotalCost:       s.calculateTotalCost(filteredWorkOrders),
	}

	report.ContractorPerformance = s.calculateContractorPerformanceReport(filteredWorkOrders, filteredContractors)
}

// Analytics calculation methods

func (s *ReportingService) calculateRequestMetrics(requests []*maintenanceDomain.MaintenanceRequest) RequestMetrics {
	metrics := RequestMetrics{
		TotalRequests: len(requests),
	}

	statusCounts := make(map[maintenanceDomain.MaintenanceRequestStatus]int)
	priorityCounts := make(map[maintenanceDomain.MaintenancePriority]int)
	categoryCounts := make(map[maintenanceDomain.MaintenanceCategory]int)

	for _, req := range requests {
		statusCounts[req.Status]++
		priorityCounts[req.Priority]++
		categoryCounts[req.Category]++
	}

	metrics.PendingRequests = statusCounts[maintenanceDomain.MaintenanceRequestStatusSubmitted]
	metrics.InProgressRequests = statusCounts[maintenanceDomain.MaintenanceRequestStatusInProgress]
	metrics.CompletedRequests = statusCounts[maintenanceDomain.MaintenanceRequestStatusCompleted]
	metrics.CancelledRequests = statusCounts[maintenanceDomain.MaintenanceRequestStatusCancelled]

	metrics.CriticalRequests = priorityCounts[maintenanceDomain.MaintenancePriorityEmergency]
	metrics.HighPriorityRequests = priorityCounts[maintenanceDomain.MaintenancePriorityHigh]
	metrics.MediumPriorityRequests = priorityCounts[maintenanceDomain.MaintenancePriorityMedium]
	metrics.LowPriorityRequests = priorityCounts[maintenanceDomain.MaintenancePriorityLow]

	return metrics
}

func (s *ReportingService) calculateCostMetrics(workOrders []*maintenanceDomain.WorkOrder) CostMetrics {
	metrics := CostMetrics{}

	totalEstimated := int64(0)
	totalActual := int64(0)
	validEstimated := 0
	validActual := 0

	for _, wo := range workOrders {
		if wo.EstimatedCost.Amount > 0 {
			totalEstimated += wo.EstimatedCost.Amount
			validEstimated++
		}
		if wo.ActualCost != nil && wo.ActualCost.Amount > 0 {
			totalActual += wo.ActualCost.Amount
			validActual++
		}
	}

	if validEstimated > 0 {
		metrics.TotalEstimatedCost = domain.Money{Amount: totalEstimated, Currency: "XOF"}
		metrics.AverageEstimatedCost = domain.Money{Amount: totalEstimated / int64(validEstimated), Currency: "XOF"}
	}

	if validActual > 0 {
		metrics.TotalActualCost = domain.Money{Amount: totalActual, Currency: "XOF"}
		metrics.AverageActualCost = domain.Money{Amount: totalActual / int64(validActual), Currency: "XOF"}
	}

	if validEstimated > 0 && validActual > 0 {
		variance := float64(totalActual-totalEstimated) / float64(totalEstimated) * 100
		metrics.CostVariancePercentage = variance
	}

	return metrics
}

func (s *ReportingService) calculatePerformanceMetrics(
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
) PerformanceMetrics {
	metrics := PerformanceMetrics{}

	// Calculate completion rate
	completedWorkOrders := 0
	for _, wo := range workOrders {
		if wo.Status == maintenanceDomain.WorkOrderStatusCompleted {
			completedWorkOrders++
		}
	}

	if len(workOrders) > 0 {
		metrics.CompletionRate = float64(completedWorkOrders) / float64(len(workOrders)) * 100
	}

	// Calculate average resolution time
	totalResolutionTime := time.Duration(0)
	resolvedCount := 0

	for _, wo := range workOrders {
		if wo.ActualEndDate != nil {
			duration := wo.ActualEndDate.Sub(wo.CreatedAt)
			totalResolutionTime += duration
			resolvedCount++
		}
	}

	if resolvedCount > 0 {
		metrics.AverageResolutionTime = totalResolutionTime / time.Duration(resolvedCount)
	}

	// Calculate on-time completion rate
	onTimeCount := 0
	scheduledCount := 0

	for _, wo := range workOrders {
		if wo.ScheduledEndDate != nil && wo.ActualEndDate != nil {
			scheduledCount++
			if wo.ActualEndDate.Before(*wo.ScheduledEndDate) || wo.ActualEndDate.Equal(*wo.ScheduledEndDate) {
				onTimeCount++
			}
		}
	}

	if scheduledCount > 0 {
		metrics.OnTimeCompletionRate = float64(onTimeCount) / float64(scheduledCount) * 100
	}

	return metrics
}

func (s *ReportingService) calculateTrendAnalysis(
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
	startDate, endDate time.Time,
) TrendAnalysis {
	analysis := TrendAnalysis{}

	// Monthly trends
	monthlyData := make(map[string]MonthlyTrend)
	
	for d := startDate; d.Before(endDate); d = d.AddDate(0, 1, 0) {
		monthKey := d.Format("2006-01")
		monthStart := time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, d.Location())
		monthEnd := monthStart.AddDate(0, 1, 0).Add(-time.Second)

		monthlyRequests := s.filterRequestsByDateRange(requests, monthStart, monthEnd)
		monthlyWorkOrders := s.filterWorkOrdersByDateRange(workOrders, monthStart, monthEnd)

		trend := MonthlyTrend{
			Month:        monthKey,
			RequestCount: len(monthlyRequests),
			WorkOrderCount: len(monthlyWorkOrders),
			TotalCost:    s.calculateTotalCost(monthlyWorkOrders),
		}

		monthlyData[monthKey] = trend
	}

	// Convert map to sorted slice
	for _, trend := range monthlyData {
		analysis.MonthlyTrends = append(analysis.MonthlyTrends, trend)
	}

	sort.Slice(analysis.MonthlyTrends, func(i, j int) bool {
		return analysis.MonthlyTrends[i].Month < analysis.MonthlyTrends[j].Month
	})

	return analysis
}

func (s *ReportingService) calculateCategoryBreakdown(
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
) CategoryBreakdown {
	breakdown := CategoryBreakdown{
		Categories: make([]CategoryMetrics, 0),
	}

	categoryData := make(map[maintenanceDomain.MaintenanceCategory]CategoryMetrics)

	// Process requests
	for _, req := range requests {
		metrics := categoryData[req.Category]
		metrics.Category = req.Category
		metrics.RequestCount++
		categoryData[req.Category] = metrics
	}

	// Process work orders
	for _, wo := range workOrders {
		metrics := categoryData[wo.Category]
		metrics.Category = wo.Category
		metrics.WorkOrderCount++
		
		if wo.ActualCost != nil {
			metrics.TotalCost.Amount += wo.ActualCost.Amount
			metrics.TotalCost.Currency = wo.ActualCost.Currency
		} else {
			metrics.TotalCost.Amount += wo.EstimatedCost.Amount
			metrics.TotalCost.Currency = wo.EstimatedCost.Currency
		}
		
		categoryData[wo.Category] = metrics
	}

	// Convert to slice
	for _, metrics := range categoryData {
		breakdown.Categories = append(breakdown.Categories, metrics)
	}

	return breakdown
}

func (s *ReportingService) calculateContractorMetrics(workOrders []*maintenanceDomain.WorkOrder) ContractorMetrics {
	metrics := ContractorMetrics{
		TotalContractors: 0,
		ContractorPerformance: make([]ContractorPerformanceMetrics, 0),
	}

	contractorData := make(map[domain.ID]ContractorPerformanceMetrics)

	for _, wo := range workOrders {
		if wo.ContractorID != nil {
			perf := contractorData[*wo.ContractorID]
			perf.ContractorID = *wo.ContractorID
			perf.TotalWorkOrders++
			
			if wo.Status == maintenanceDomain.WorkOrderStatusCompleted {
				perf.CompletedWorkOrders++
			}
			
			if wo.ActualCost != nil {
				perf.TotalCost.Amount += wo.ActualCost.Amount
				perf.TotalCost.Currency = wo.ActualCost.Currency
			}
			
			contractorData[*wo.ContractorID] = perf
		}
	}

	// Calculate completion rates
	for contractorID, perf := range contractorData {
		if perf.TotalWorkOrders > 0 {
			perf.CompletionRate = float64(perf.CompletedWorkOrders) / float64(perf.TotalWorkOrders) * 100
		}
		contractorData[contractorID] = perf
		metrics.ContractorPerformance = append(metrics.ContractorPerformance, perf)
	}

	metrics.TotalContractors = len(contractorData)

	return metrics
}

// Utility methods

func (s *ReportingService) calculateTotalCost(workOrders []*maintenanceDomain.WorkOrder) domain.Money {
	total := int64(0)
	currency := "XOF"

	for _, wo := range workOrders {
		if wo.ActualCost != nil {
			total += wo.ActualCost.Amount
			currency = wo.ActualCost.Currency
		} else {
			total += wo.EstimatedCost.Amount
			currency = wo.EstimatedCost.Currency
		}
	}

	return domain.Money{Amount: total, Currency: currency}
}

func (s *ReportingService) calculateAverageResolutionTime(workOrders []*maintenanceDomain.WorkOrder) time.Duration {
	totalDuration := time.Duration(0)
	count := 0

	for _, wo := range workOrders {
		if wo.ActualEndDate != nil {
			duration := wo.ActualEndDate.Sub(wo.CreatedAt)
			totalDuration += duration
			count++
		}
	}

	if count == 0 {
		return 0
	}

	return totalDuration / time.Duration(count)
}

func (s *ReportingService) calculateCompletionRate(workOrders []*maintenanceDomain.WorkOrder) float64 {
	if len(workOrders) == 0 {
		return 0
	}

	completed := 0
	for _, wo := range workOrders {
		if wo.Status == maintenanceDomain.WorkOrderStatusCompleted {
			completed++
		}
	}

	return float64(completed) / float64(len(workOrders)) * 100
}

func (s *ReportingService) filterRequestsByDateRange(
	requests []*maintenanceDomain.MaintenanceRequest,
	start, end time.Time,
) []*maintenanceDomain.MaintenanceRequest {
	filtered := make([]*maintenanceDomain.MaintenanceRequest, 0)
	for _, req := range requests {
		if req.CreatedAt.After(start) && req.CreatedAt.Before(end) {
			filtered = append(filtered, req)
		}
	}
	return filtered
}

func (s *ReportingService) filterWorkOrdersByDateRange(
	workOrders []*maintenanceDomain.WorkOrder,
	start, end time.Time,
) []*maintenanceDomain.WorkOrder {
	filtered := make([]*maintenanceDomain.WorkOrder, 0)
	for _, wo := range workOrders {
		if wo.CreatedAt.After(start) && wo.CreatedAt.Before(end) {
			filtered = append(filtered, wo)
		}
	}
	return filtered
}

func (s *ReportingService) filterRequestsByProperties(
	requests []*maintenanceDomain.MaintenanceRequest,
	propertyIDs []domain.ID,
) []*maintenanceDomain.MaintenanceRequest {
	propertySet := make(map[domain.ID]bool)
	for _, id := range propertyIDs {
		propertySet[id] = true
	}

	filtered := make([]*maintenanceDomain.MaintenanceRequest, 0)
	for _, req := range requests {
		if propertySet[req.PropertyID] {
			filtered = append(filtered, req)
		}
	}
	return filtered
}

func (s *ReportingService) filterWorkOrdersByProperties(
	workOrders []*maintenanceDomain.WorkOrder,
	propertyIDs []domain.ID,
) []*maintenanceDomain.WorkOrder {
	propertySet := make(map[domain.ID]bool)
	for _, id := range propertyIDs {
		propertySet[id] = true
	}

	filtered := make([]*maintenanceDomain.WorkOrder, 0)
	for _, wo := range workOrders {
		if propertySet[wo.PropertyID] {
			filtered = append(filtered, wo)
		}
	}
	return filtered
}

func (s *ReportingService) filterWorkOrdersByContractors(
	workOrders []*maintenanceDomain.WorkOrder,
	contractorIDs []domain.ID,
) []*maintenanceDomain.WorkOrder {
	contractorSet := make(map[domain.ID]bool)
	for _, id := range contractorIDs {
		contractorSet[id] = true
	}

	filtered := make([]*maintenanceDomain.WorkOrder, 0)
	for _, wo := range workOrders {
		if wo.ContractorID != nil && contractorSet[*wo.ContractorID] {
			filtered = append(filtered, wo)
		}
	}
	return filtered
}

func (s *ReportingService) filterContractors(
	contractors []*maintenanceDomain.Contractor,
	contractorIDs []domain.ID,
) []*maintenanceDomain.Contractor {
	contractorSet := make(map[domain.ID]bool)
	for _, id := range contractorIDs {
		contractorSet[id] = true
	}

	filtered := make([]*maintenanceDomain.Contractor, 0)
	for _, contractor := range contractors {
		if contractorSet[contractor.ID] {
			filtered = append(filtered, contractor)
		}
	}
	return filtered
}

// Additional placeholder methods for comprehensive functionality
func (s *ReportingService) calculateRequestBreakdown(requests []*maintenanceDomain.MaintenanceRequest) interface{} {
	// Implementation for request breakdown analysis
	return nil
}

func (s *ReportingService) calculateCostAnalysis(workOrders []*maintenanceDomain.WorkOrder) interface{} {
	// Implementation for cost analysis
	return nil
}

func (s *ReportingService) calculateContractorPerformanceReport(
	workOrders []*maintenanceDomain.WorkOrder,
	contractors []*maintenanceDomain.Contractor,
) interface{} {
	// Implementation for contractor performance reporting
	return nil
}

func (s *ReportingService) generateRecommendations(
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
) interface{} {
	// Implementation for generating recommendations
	return nil
}

func (s *ReportingService) calculateDetailedCostAnalysis(workOrders []*maintenanceDomain.WorkOrder) interface{} {
	return nil
}

func (s *ReportingService) calculateBudgetAnalysis(workOrders []*maintenanceDomain.WorkOrder) interface{} {
	return nil
}

func (s *ReportingService) calculateCostTrends(workOrders []*maintenanceDomain.WorkOrder, startDate, endDate time.Time) interface{} {
	return nil
}

func (s *ReportingService) calculateDetailedPerformanceMetrics(
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
) interface{} {
	return nil
}

func (s *ReportingService) calculateEfficiencyAnalysis(workOrders []*maintenanceDomain.WorkOrder) interface{} {
	return nil
}

func (s *ReportingService) calculatePropertyAnalysis(
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
	propertyIDs []domain.ID,
) interface{} {
	return nil
}

func (s *ReportingService) calculateDashboardMetrics(
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
) DashboardMetrics {
	metrics := DashboardMetrics{
		TotalRequests:   len(requests),
		TotalWorkOrders: len(workOrders),
		TotalCost:       s.calculateTotalCost(workOrders),
		CompletionRate:  s.calculateCompletionRate(workOrders),
	}

	// Count emergency and overdue requests
	for _, req := range requests {
		if req.Priority == maintenanceDomain.MaintenancePriorityEmergency {
			metrics.EmergencyRequests++
		}
		// Check for overdue requests (submitted more than 7 days ago and not completed)
		if req.Status == maintenanceDomain.MaintenanceRequestStatusSubmitted &&
			time.Since(req.CreatedAt) > 7*24*time.Hour {
			metrics.OverdueRequests++
		}
	}

	return metrics
}

// calculateQuickStats calculates quick statistics for the dashboard
func (s *ReportingService) calculateQuickStats(
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
	activeContractorCount int,
) QuickStats {
	stats := QuickStats{
		AvailableContractors: activeContractorCount,
	}

	// Get current month boundaries for "completed this month"
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	// Count requests by status
	for _, req := range requests {
		switch req.Status {
		case maintenanceDomain.MaintenanceRequestStatusSubmitted,
			maintenanceDomain.MaintenanceRequestStatusReviewing,
			maintenanceDomain.MaintenanceRequestStatusAssessing:
			// Open requests (not yet approved or in progress)
			stats.OpenRequests++
			stats.PendingRequests++
		case maintenanceDomain.MaintenanceRequestStatusApproved,
			maintenanceDomain.MaintenanceRequestStatusScheduled,
			maintenanceDomain.MaintenanceRequestStatusInProgress:
			// In progress requests
			stats.InProgressRequests++
		case maintenanceDomain.MaintenanceRequestStatusCompleted:
			// Check if completed this month
			if req.CompletedAt != nil && req.CompletedAt.After(startOfMonth) {
				stats.CompletedThisMonth++
			}
		}

		// Check for overdue items
		if req.Status != maintenanceDomain.MaintenanceRequestStatusCompleted &&
			req.Status != maintenanceDomain.MaintenanceRequestStatusCancelled &&
			time.Since(req.CreatedAt) > 7*24*time.Hour {
			stats.OverdueItems++
		}
	}

	// Count active work orders and calculate monthly spend
	totalSpend := int64(0)
	for _, wo := range workOrders {
		if wo.Status != maintenanceDomain.WorkOrderStatusCompleted &&
			wo.Status != maintenanceDomain.WorkOrderStatusCancelled {
			stats.ActiveWorkOrders++
		}
		// Add to monthly spend
		if wo.ActualCost != nil {
			totalSpend += wo.ActualCost.Amount
		} else {
			totalSpend += wo.EstimatedCost.Amount
		}
	}
	stats.MonthlySpend = domain.Money{Amount: totalSpend, Currency: "XOF"}

	return stats
}

// calculateQuickStatsFromAllRequests calculates quick statistics using ALL active requests
// This ensures KPIs like "Open Requests" and "In Progress" reflect the true count across all dates
func (s *ReportingService) calculateQuickStatsFromAllRequests(
	ctx context.Context,
	tenantID domain.ID,
	monthlyRequests []*maintenanceDomain.MaintenanceRequest,
	pendingRequests []*maintenanceDomain.MaintenanceRequest,
	overdueRequests []*maintenanceDomain.MaintenanceRequest,
	activeContractorCount int,
) QuickStats {
	stats := QuickStats{
		AvailableContractors: activeContractorCount,
		OverdueItems:         len(overdueRequests),
	}

	// Get current month boundaries for "completed this month"
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	// Count "Completed This Month" from monthly requests only
	for _, req := range monthlyRequests {
		if req.Status == maintenanceDomain.MaintenanceRequestStatusCompleted {
			if req.CompletedAt != nil && req.CompletedAt.After(startOfMonth) {
				stats.CompletedThisMonth++
			}
		}
	}

	// Get ALL requests by status for accurate KPI counts
	// Open requests (submitted, reviewing, assessing)
	submittedRequests, _ := s.maintenanceRequestRepo.FindByStatus(ctx, maintenanceDomain.MaintenanceRequestStatusSubmitted, tenantID)
	reviewingRequests, _ := s.maintenanceRequestRepo.FindByStatus(ctx, maintenanceDomain.MaintenanceRequestStatusReviewing, tenantID)
	assessingRequests, _ := s.maintenanceRequestRepo.FindByStatus(ctx, maintenanceDomain.MaintenanceRequestStatusAssessing, tenantID)

	stats.OpenRequests = len(submittedRequests) + len(reviewingRequests) + len(assessingRequests)
	stats.PendingRequests = stats.OpenRequests

	// In Progress requests (approved, scheduled, assigned, in_progress)
	approvedRequests, _ := s.maintenanceRequestRepo.FindByStatus(ctx, maintenanceDomain.MaintenanceRequestStatusApproved, tenantID)
	scheduledRequests, _ := s.maintenanceRequestRepo.FindByStatus(ctx, maintenanceDomain.MaintenanceRequestStatusScheduled, tenantID)
	assignedRequests, _ := s.maintenanceRequestRepo.FindByStatus(ctx, maintenanceDomain.MaintenanceRequestStatusAssigned, tenantID)
	inProgressRequests, _ := s.maintenanceRequestRepo.FindByStatus(ctx, maintenanceDomain.MaintenanceRequestStatusInProgress, tenantID)
	onHoldRequests, _ := s.maintenanceRequestRepo.FindByStatus(ctx, maintenanceDomain.MaintenanceRequestStatusOnHold, tenantID)
	followUpRequests, _ := s.maintenanceRequestRepo.FindByStatus(ctx, maintenanceDomain.MaintenanceRequestStatusFollowUp, tenantID)

	stats.InProgressRequests = len(approvedRequests) + len(scheduledRequests) + len(assignedRequests) +
		len(inProgressRequests) + len(onHoldRequests) + len(followUpRequests)

	return stats
}

// collectAllActiveRequests collects ALL active (non-completed, non-cancelled) requests for dashboard charts
// This ensures charts like "Requests by Category" show meaningful data even at the start of a new month
func (s *ReportingService) collectAllActiveRequests(ctx context.Context, tenantID domain.ID) []*maintenanceDomain.MaintenanceRequest {
	allRequests := make([]*maintenanceDomain.MaintenanceRequest, 0)

	// Collect all active statuses
	activeStatuses := []maintenanceDomain.MaintenanceRequestStatus{
		maintenanceDomain.MaintenanceRequestStatusSubmitted,
		maintenanceDomain.MaintenanceRequestStatusReviewing,
		maintenanceDomain.MaintenanceRequestStatusAssessing,
		maintenanceDomain.MaintenanceRequestStatusApproved,
		maintenanceDomain.MaintenanceRequestStatusScheduled,
		maintenanceDomain.MaintenanceRequestStatusAssigned,
		maintenanceDomain.MaintenanceRequestStatusInProgress,
		maintenanceDomain.MaintenanceRequestStatusOnHold,
		maintenanceDomain.MaintenanceRequestStatusFollowUp,
	}

	for _, status := range activeStatuses {
		requests, err := s.maintenanceRequestRepo.FindByStatus(ctx, status, tenantID)
		if err == nil {
			allRequests = append(allRequests, requests...)
		}
	}

	return allRequests
}

func (s *ReportingService) getRecentActivities(
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
) []RecentActivity {
	activities := make([]RecentActivity, 0)
	
	// Add recent requests
	for _, req := range requests {
		if time.Since(req.CreatedAt) <= 7*24*time.Hour { // Last 7 days
			activities = append(activities, RecentActivity{
				Type:        "maintenance_request",
				Description: fmt.Sprintf("New maintenance request: %s", req.Title),
				Timestamp:   req.CreatedAt,
			})
		}
	}
	
	// Add recent work orders
	for _, wo := range workOrders {
		if time.Since(wo.CreatedAt) <= 7*24*time.Hour { // Last 7 days
			activities = append(activities, RecentActivity{
				Type:        "work_order",
				Description: fmt.Sprintf("Work order created: %s", wo.Title),
				Timestamp:   wo.CreatedAt,
			})
		}
	}
	
	// Sort by timestamp (most recent first)
	sort.Slice(activities, func(i, j int) bool {
		return activities[i].Timestamp.After(activities[j].Timestamp)
	})
	
	// Return only the 10 most recent
	if len(activities) > 10 {
		activities = activities[:10]
	}
	
	return activities
}

func (s *ReportingService) getUpcomingScheduled(ctx context.Context, tenantID domain.ID) []UpcomingMaintenance {
	// In a real implementation, this would query for scheduled maintenance
	return make([]UpcomingMaintenance, 0)
}

func (s *ReportingService) getAlertsAndWarnings(
	requests []*maintenanceDomain.MaintenanceRequest,
	workOrders []*maintenanceDomain.WorkOrder,
) []MaintenanceAlert {
	alerts := make([]MaintenanceAlert, 0)
	
	// Check for overdue requests
	overdueCount := 0
	for _, req := range requests {
		if req.Status == maintenanceDomain.MaintenanceRequestStatusSubmitted &&
		   time.Since(req.CreatedAt) > 7*24*time.Hour {
			overdueCount++
		}
	}
	
	if overdueCount > 0 {
		alerts = append(alerts, MaintenanceAlert{
			Type:        "overdue_requests",
			Severity:    "high",
			Message:     fmt.Sprintf("%d maintenance requests are overdue", overdueCount),
			Count:       overdueCount,
		})
	}
	
	// Check for budget overruns
	budgetOverruns := 0
	for _, wo := range workOrders {
		if wo.ActualCost != nil && wo.ActualCost.Amount > int64(float64(wo.EstimatedCost.Amount)*1.2) {
			budgetOverruns++
		}
	}
	
	if budgetOverruns > 0 {
		alerts = append(alerts, MaintenanceAlert{
			Type:        "budget_overrun",
			Severity:    "medium",
			Message:     fmt.Sprintf("%d work orders exceeded budget by 20%%", budgetOverruns),
			Count:       budgetOverruns,
		})
	}
	
	return alerts
}