package services

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"maagi/internal/modules/financial/domain"
	reportingServices "maagi/internal/modules/reporting/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// RevenueService provides comprehensive revenue management and reporting
type RevenueService struct {
	revenueRepo     domain.RevenueRepository
	transactionRepo domain.TransactionRepository
	invoiceRepo     domain.InvoiceRepository
	paymentRepo     domain.PaymentRepository
	eventBus        sharedDomain.EventBus
	logger          sharedDomain.Logger
	config          RevenueConfig
	kpiTracker      *reportingServices.KPITrackerService
}

// RevenueConfig holds configuration for revenue operations
type RevenueConfig struct {
	DefaultCurrency      string   `json:"default_currency"`
	ReportingTimezone    string   `json:"reporting_timezone"`
	RecognitionMethods   []string `json:"recognition_methods"` // ["accrual", "cash"]
	DefaultReportFormat  string   `json:"default_report_format"`
	EnableProjections    bool     `json:"enable_projections"`
	ProjectionMonths     int      `json:"projection_months"`
	GrowthTargetPercent  float64  `json:"growth_target_percent"`
}

// NewRevenueService creates a new revenue service
func NewRevenueService(
	revenueRepo domain.RevenueRepository,
	transactionRepo domain.TransactionRepository,
	invoiceRepo domain.InvoiceRepository,
	paymentRepo domain.PaymentRepository,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
	config RevenueConfig,
	kpiTracker *reportingServices.KPITrackerService,
) *RevenueService {
	return &RevenueService{
		revenueRepo:     revenueRepo,
		transactionRepo: transactionRepo,
		invoiceRepo:     invoiceRepo,
		paymentRepo:     paymentRepo,
		eventBus:        eventBus,
		logger:          logger,
		config:          config,
		kpiTracker:      kpiTracker,
	}
}

// CreateRevenueRequest represents the request to create a revenue record
type CreateRevenueRequest struct {
	RevenueType   string                     `json:"revenue_type"`
	Source        string                     `json:"source"`
	Amount        sharedDomain.Money               `json:"amount"`
	Period        string                     `json:"period"`
	StartDate     time.Time                  `json:"start_date"`
	EndDate       time.Time                  `json:"end_date"`
	PropertyID    *sharedDomain.ID           `json:"property_id,omitempty"`
	TransactionID *sharedDomain.ID           `json:"transaction_id,omitempty"`
	InvoiceID     *sharedDomain.ID           `json:"invoice_id,omitempty"`
	Description   string                     `json:"description,omitempty"`
	Category      string                     `json:"category,omitempty"`
	Tags          []string                   `json:"tags,omitempty"`
	Metadata      map[string]interface{}     `json:"metadata,omitempty"`
}

// CreateRevenue creates a new revenue record
func (s *RevenueService) CreateRevenue(
	ctx context.Context,
	request CreateRevenueRequest,
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
) (*domain.Revenue, error) {
	s.logger.Info("Creating new revenue record",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "revenue_type", Value: request.RevenueType},
		sharedDomain.Field{Key: "amount", Value: request.Amount.Amount},
	)

	// Validate request
	if err := s.validateCreateRequest(request); err != nil {
		return nil, err
	}

	// Create revenue record
	revenue := domain.NewRevenue(
		request.RevenueType,
		request.Source,
		request.Period,
		request.Amount,
		request.StartDate,
		request.EndDate,
		tenantID,
	)

	// Set the creator
	revenue.CreatedBy = createdBy

	// Set optional fields
	if request.Description != "" {
		revenue.Notes = request.Description // Use Notes field instead of Description
	}
	if request.Category != "" {
		revenue.Category = request.Category
	}
	if request.PropertyID != nil {
		revenue.PropertyID = request.PropertyID
	}
	if request.TransactionID != nil {
		revenue.TransactionID = request.TransactionID
	}
	// Note: InvoiceID and Tags are not available in Revenue entity
	if request.Metadata != nil {
		if jsonBytes, err := json.Marshal(request.Metadata); err == nil {
			revenue.Metadata = sharedDomain.JSONRaw(jsonBytes)
		}
	}

	// Save revenue record
	if err := s.revenueRepo.Create(ctx, revenue); err != nil {
		return nil, fmt.Errorf("failed to create revenue record: %w", err)
	}

	// Track revenue KPI (non-blocking)
	if s.kpiTracker != nil {
		month := revenue.StartDate.Format("2006-01")
		if err := s.kpiTracker.TrackRevenue(ctx, tenantID, month, nil, "revenue_created"); err != nil {
			// Log error but don't fail the operation
			s.logger.Warn("Failed to track revenue KPI",
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		}
	}

	s.logger.Info("Revenue record created successfully",
		sharedDomain.Field{Key: "revenue_id", Value: revenue.ID},
		sharedDomain.Field{Key: "revenue_number", Value: revenue.RevenueNumber},
		sharedDomain.Field{Key: "amount", Value: revenue.Amount.Amount},
	)

	return revenue, nil
}

// GetRevenueStats retrieves comprehensive revenue statistics
func (s *RevenueService) GetRevenueStats(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
) (*domain.RevenueStats, error) {
	return s.revenueRepo.GetRevenueStats(ctx, tenantID, from, to)
}

// GetRevenueGrowthAnalysis provides detailed growth analysis
func (s *RevenueService) GetRevenueGrowthAnalysis(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
	period string, // "month", "quarter", "year"
) (*RevenueGrowthAnalysis, error) {
	s.logger.Info("Generating revenue growth analysis",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "period", Value: period},
	)

	revenueGrowth, err := s.revenueRepo.GetRevenueGrowth(ctx, tenantID, from, to, period)
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue growth data: %w", err)
	}

	analysis := &RevenueGrowthAnalysis{
		TenantID:        tenantID,
		Period:          period,
		AnalysisPeriod:  fmt.Sprintf("%s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")),
		GeneratedAt:     time.Now().UTC(),
		GrowthData:      make([]domain.RevenueGrowth, len(revenueGrowth)),
		TotalRevenue:    sharedDomain.Money{Amount: 0, Currency: s.config.DefaultCurrency},
		AverageGrowthRate: 0,
		BestPeriod:      "",
		WorstPeriod:     "",
	}

	// Convert slice of pointers to slice of values and calculate metrics
	var totalGrowthRate float64
	var bestGrowthRate, worstGrowthRate float64 = -999, 999

	for i, rg := range revenueGrowth {
		analysis.GrowthData[i] = *rg
		analysis.TotalRevenue.Amount += rg.Amount.Amount
		totalGrowthRate += rg.GrowthRate

		if rg.GrowthRate > bestGrowthRate {
			bestGrowthRate = rg.GrowthRate
			analysis.BestPeriod = rg.Period
		}
		if rg.GrowthRate < worstGrowthRate {
			worstGrowthRate = rg.GrowthRate
			analysis.WorstPeriod = rg.Period
		}
	}

	if len(revenueGrowth) > 0 {
		analysis.AverageGrowthRate = totalGrowthRate / float64(len(revenueGrowth))
	}

	// Calculate trend analysis
	analysis.Trend = s.calculateTrend(revenueGrowth)
	analysis.IsTargetMet = analysis.AverageGrowthRate >= s.config.GrowthTargetPercent

	return analysis, nil
}

// GetRevenueByCategoryReport generates revenue breakdown by category
func (s *RevenueService) GetRevenueByCategoryReport(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
) (*RevenueCategoryReport, error) {
	categoryRevenues, err := s.revenueRepo.GetRevenueByCategory(ctx, tenantID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue by category: %w", err)
	}

	report := &RevenueCategoryReport{
		TenantID:       tenantID,
		ReportPeriod:   fmt.Sprintf("%s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")),
		GeneratedAt:    time.Now().UTC(),
		Categories:     make([]domain.CategoryRevenue, len(categoryRevenues)),
		TotalRevenue:   sharedDomain.Money{Amount: 0, Currency: s.config.DefaultCurrency},
		TopCategory:    "",
		CategoryCount:  len(categoryRevenues),
	}

	// Convert and calculate totals
	var topAmount int64
	for i, cr := range categoryRevenues {
		report.Categories[i] = *cr
		report.TotalRevenue.Amount += cr.Amount.Amount

		if cr.Amount.Amount > topAmount {
			topAmount = cr.Amount.Amount
			report.TopCategory = cr.Category
		}
	}

	// Sort by amount descending
	sort.Slice(report.Categories, func(i, j int) bool {
		return report.Categories[i].Amount.Amount > report.Categories[j].Amount.Amount
	})

	return report, nil
}

// GetRevenueProjections generates future revenue projections
func (s *RevenueService) GetRevenueProjections(
	ctx context.Context,
	tenantID sharedDomain.ID,
	months int,
) (*RevenueProjectionReport, error) {
	if !s.config.EnableProjections {
		return nil, sharedDomain.NewDomainError("projections_disabled", "Revenue projections are disabled")
	}

	s.logger.Info("Generating revenue projections",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "months", Value: months},
	)

	projections, err := s.revenueRepo.GetProjectedRevenue(ctx, tenantID, months)
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue projections: %w", err)
	}

	report := &RevenueProjectionReport{
		TenantID:        tenantID,
		ProjectionMonths: months,
		GeneratedAt:     time.Now().UTC(),
		Projections:     make([]domain.RevenueProjection, len(projections)),
		TotalProjected:  sharedDomain.Money{Amount: 0, Currency: s.config.DefaultCurrency},
		AverageMonthly:  sharedDomain.Money{Amount: 0, Currency: s.config.DefaultCurrency},
		AverageConfidence: 0,
	}

	// Convert and calculate metrics
	var totalConfidence float64
	for i, rp := range projections {
		report.Projections[i] = *rp
		report.TotalProjected.Amount += rp.ProjectedAmount.Amount
		totalConfidence += rp.Confidence
	}

	if len(projections) > 0 {
		report.AverageMonthly.Amount = report.TotalProjected.Amount / int64(len(projections))
		report.AverageConfidence = totalConfidence / float64(len(projections))
	}

	return report, nil
}

// GenerateRevenueReport creates a comprehensive revenue report
func (s *RevenueService) GenerateRevenueReport(
	ctx context.Context,
	tenantID sharedDomain.ID,
	reportType string, // "monthly", "quarterly", "annual"
	from, to time.Time,
) (*RevenueReport, error) {
	s.logger.Info("Generating comprehensive revenue report",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "report_type", Value: reportType},
	)

	report := &RevenueReport{
		TenantID:     tenantID,
		ReportType:   reportType,
		Period:       fmt.Sprintf("%s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")),
		GeneratedAt:  time.Now().UTC(),
	}

	// Get revenue statistics
	stats, err := s.GetRevenueStats(ctx, tenantID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue stats: %w", err)
	}
	report.Stats = stats

	// Get growth analysis
	growthAnalysis, err := s.GetRevenueGrowthAnalysis(ctx, tenantID, from, to, "month")
	if err != nil {
		s.logger.Warn("Failed to get growth analysis",
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	} else {
		report.GrowthAnalysis = growthAnalysis
	}

	// Get category report
	categoryReport, err := s.GetRevenueByCategoryReport(ctx, tenantID, from, to)
	if err != nil {
		s.logger.Warn("Failed to get category report",
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	} else {
		report.CategoryReport = categoryReport
	}

	// Get projections if enabled
	if s.config.EnableProjections {
		projectionReport, err := s.GetRevenueProjections(ctx, tenantID, s.config.ProjectionMonths)
		if err != nil {
			s.logger.Warn("Failed to get projections",
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		} else {
			report.ProjectionReport = projectionReport
		}
	}

	s.logger.Info("Revenue report generated successfully",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "total_revenue", Value: report.Stats.TotalRevenue.Amount},
	)

	return report, nil
}

// GetRevenueTimeSeries provides time-series revenue data for charts
func (s *RevenueService) GetRevenueTimeSeries(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
	interval string, // "day", "week", "month", "quarter"
) ([]*domain.RevenueGrowth, error) {
	// Use GetRevenueGrowth which provides time-series data
	return s.revenueRepo.GetRevenueGrowth(ctx, tenantID, from, to, interval)
}

// Helper types

// RevenueGrowthAnalysis provides comprehensive growth analysis
type RevenueGrowthAnalysis struct {
	TenantID           sharedDomain.ID           `json:"tenant_id"`
	Period             string                    `json:"period"`
	AnalysisPeriod     string                    `json:"analysis_period"`
	GeneratedAt        time.Time                 `json:"generated_at"`
	GrowthData         []domain.RevenueGrowth    `json:"growth_data"`
	TotalRevenue       sharedDomain.Money              `json:"total_revenue"`
	AverageGrowthRate  float64                   `json:"average_growth_rate"`
	BestPeriod         string                    `json:"best_period"`
	WorstPeriod        string                    `json:"worst_period"`
	Trend              string                    `json:"trend"` // "growing", "declining", "stable"
	IsTargetMet        bool                      `json:"is_target_met"`
}

// RevenueCategoryReport provides revenue breakdown by category
type RevenueCategoryReport struct {
	TenantID       sharedDomain.ID             `json:"tenant_id"`
	ReportPeriod   string                      `json:"report_period"`
	GeneratedAt    time.Time                   `json:"generated_at"`
	Categories     []domain.CategoryRevenue    `json:"categories"`
	TotalRevenue   sharedDomain.Money                `json:"total_revenue"`
	TopCategory    string                      `json:"top_category"`
	CategoryCount  int                         `json:"category_count"`
}

// RevenueProjectionReport provides revenue projections
type RevenueProjectionReport struct {
	TenantID           sharedDomain.ID              `json:"tenant_id"`
	ProjectionMonths   int                          `json:"projection_months"`
	GeneratedAt        time.Time                    `json:"generated_at"`
	Projections        []domain.RevenueProjection   `json:"projections"`
	TotalProjected     sharedDomain.Money                 `json:"total_projected"`
	AverageMonthly     sharedDomain.Money                 `json:"average_monthly"`
	AverageConfidence  float64                      `json:"average_confidence"`
}

// RevenueReport represents a comprehensive revenue report
type RevenueReport struct {
	TenantID          sharedDomain.ID            `json:"tenant_id"`
	ReportType        string                     `json:"report_type"`
	Period            string                     `json:"period"`
	GeneratedAt       time.Time                  `json:"generated_at"`
	Stats             *domain.RevenueStats       `json:"stats"`
	GrowthAnalysis    *RevenueGrowthAnalysis     `json:"growth_analysis,omitempty"`
	CategoryReport    *RevenueCategoryReport     `json:"category_report,omitempty"`
	ProjectionReport  *RevenueProjectionReport   `json:"projection_report,omitempty"`
}

// Helper methods

func (s *RevenueService) validateCreateRequest(request CreateRevenueRequest) error {
	if request.RevenueType == "" {
		return sharedDomain.NewDomainError("missing_revenue_type", "Revenue type is required")
	}
	if request.Source == "" {
		return sharedDomain.NewDomainError("missing_source", "Revenue source is required")
	}
	if request.Amount.Amount <= 0 {
		return sharedDomain.NewDomainError("invalid_amount", "Revenue amount must be greater than 0")
	}
	if request.Period == "" {
		return sharedDomain.NewDomainError("missing_period", "Revenue period is required")
	}
	if request.StartDate.IsZero() || request.EndDate.IsZero() {
		return sharedDomain.NewDomainError("invalid_dates", "Start date and end date are required")
	}
	if request.StartDate.After(request.EndDate) {
		return sharedDomain.NewDomainError("invalid_date_range", "Start date must be before end date")
	}

	return nil
}

func (s *RevenueService) calculateTrend(revenueGrowth []*domain.RevenueGrowth) string {
	if len(revenueGrowth) < 2 {
		return "insufficient_data"
	}

	var positiveCount, negativeCount int
	for _, rg := range revenueGrowth {
		if rg.GrowthRate > 0 {
			positiveCount++
		} else if rg.GrowthRate < 0 {
			negativeCount++
		}
	}

	if positiveCount > negativeCount {
		return "growing"
	} else if negativeCount > positiveCount {
		return "declining"
	}
	return "stable"
}