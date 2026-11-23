package dto

import (
	"time"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
)

// CreateRevenueRequest represents the request to create a revenue record
type CreateRevenueRequest struct {
	RevenueType   string                     `json:"revenue_type" binding:"required"`
	Source        string                     `json:"source" binding:"required"`
	Amount        int64                      `json:"amount" binding:"required,min=1"` // Amount in cents
	Currency      string                     `json:"currency" binding:"required,len=3"`
	Period        string                     `json:"period" binding:"required"`
	StartDate     time.Time                  `json:"start_date" binding:"required"`
	EndDate       time.Time                  `json:"end_date" binding:"required"`
	PropertyID    *string                    `json:"property_id,omitempty" validate:"omitempty,uuid4"`
	TransactionID *string                    `json:"transaction_id,omitempty" validate:"omitempty,uuid4"`
	Description   string                     `json:"description,omitempty"`
	Category      string                     `json:"category,omitempty"`
	Tags          []string                   `json:"tags,omitempty"`
	Metadata      map[string]interface{}     `json:"metadata,omitempty"`
}

// RevenueResponse represents a revenue record in the response
type RevenueResponse struct {
	ID            string                     `json:"id"`
	RevenueNumber string                     `json:"revenue_number"`
	RevenueType   string                     `json:"revenue_type"`
	Source        string                     `json:"source"`
	Amount        int64                      `json:"amount"`
	Currency      string                     `json:"currency"`
	Period        string                     `json:"period"`
	StartDate     time.Time                  `json:"start_date"`
	EndDate       time.Time                  `json:"end_date"`
	RecordedAt    time.Time                  `json:"recorded_at"`
	PropertyID    *string                    `json:"property_id,omitempty"`
	TransactionID *string                    `json:"transaction_id,omitempty"`
	AgentID       *string                    `json:"agent_id,omitempty"`
	Category      string                     `json:"category,omitempty"`
	Subcategory   string                     `json:"subcategory,omitempty"`
	Notes         string                     `json:"notes,omitempty"`
	Metadata      map[string]interface{}     `json:"metadata,omitempty"`
	CreatedAt     time.Time                  `json:"created_at"`
	UpdatedAt     time.Time                  `json:"updated_at"`
	TenantID      string                     `json:"tenant_id"`
	CreatedBy     string                     `json:"created_by"`
}

// RevenueStatsResponse represents revenue statistics
type RevenueStatsResponse struct {
	TenantID       string                    `json:"tenant_id"`
	Period         string                    `json:"period"`
	TotalRevenue   int64                     `json:"total_revenue"`
	RevenueGrowth  float64                   `json:"revenue_growth"`
	ByCategory     map[string]int64          `json:"by_category"`
	BySource       map[string]int64          `json:"by_source"`
	MonthlyRevenue []MonthlyRevenueResponse  `json:"monthly_revenue"`
	Currency       string                    `json:"currency"`
}

// MonthlyRevenueResponse represents monthly revenue data
type MonthlyRevenueResponse struct {
	Month  string `json:"month"`
	Amount int64  `json:"amount"`
	Count  int64  `json:"count"`
}

// RevenueGrowthAnalysisResponse represents comprehensive growth analysis
type RevenueGrowthAnalysisResponse struct {
	TenantID           string                      `json:"tenant_id"`
	Period             string                      `json:"period"`
	AnalysisPeriod     string                      `json:"analysis_period"`
	GeneratedAt        time.Time                   `json:"generated_at"`
	GrowthData         []RevenueGrowthDataResponse `json:"growth_data"`
	TotalRevenue       int64                       `json:"total_revenue"`
	AverageGrowthRate  float64                     `json:"average_growth_rate"`
	BestPeriod         string                      `json:"best_period"`
	WorstPeriod        string                      `json:"worst_period"`
	Trend              string                      `json:"trend"`
	IsTargetMet        bool                        `json:"is_target_met"`
	Currency           string                      `json:"currency"`
}

// RevenueGrowthDataResponse represents individual growth data point
type RevenueGrowthDataResponse struct {
	Period      string  `json:"period"`
	Amount      int64   `json:"amount"`
	GrowthRate  float64 `json:"growth_rate"`
	PrevAmount  int64   `json:"prev_amount"`
}

// RevenueCategoryReportResponse provides revenue breakdown by category
type RevenueCategoryReportResponse struct {
	TenantID       string                        `json:"tenant_id"`
	ReportPeriod   string                        `json:"report_period"`
	GeneratedAt    time.Time                     `json:"generated_at"`
	Categories     []CategoryRevenueResponse     `json:"categories"`
	TotalRevenue   int64                         `json:"total_revenue"`
	TopCategory    string                        `json:"top_category"`
	CategoryCount  int                           `json:"category_count"`
	Currency       string                        `json:"currency"`
}

// CategoryRevenueResponse represents revenue data by category
type CategoryRevenueResponse struct {
	Category string `json:"category"`
	Amount   int64  `json:"amount"`
	Count    int64  `json:"count"`
}

// RevenueProjectionReportResponse provides revenue projections
type RevenueProjectionReportResponse struct {
	TenantID           string                        `json:"tenant_id"`
	ProjectionMonths   int                           `json:"projection_months"`
	GeneratedAt        time.Time                     `json:"generated_at"`
	Projections        []RevenueProjectionResponse   `json:"projections"`
	TotalProjected     int64                         `json:"total_projected"`
	AverageMonthly     int64                         `json:"average_monthly"`
	AverageConfidence  float64                       `json:"average_confidence"`
	Currency           string                        `json:"currency"`
}

// RevenueProjectionResponse represents individual projection data
type RevenueProjectionResponse struct {
	Month           string   `json:"month"`
	ProjectedAmount int64    `json:"projected_amount"`
	Confidence      float64  `json:"confidence"`
	Factors         []string `json:"factors"`
}

// RevenueReportResponse represents a comprehensive revenue report
type RevenueReportResponse struct {
	TenantID          string                             `json:"tenant_id"`
	ReportType        string                             `json:"report_type"`
	Period            string                             `json:"period"`
	GeneratedAt       time.Time                          `json:"generated_at"`
	Stats             *RevenueStatsResponse              `json:"stats"`
	GrowthAnalysis    *RevenueGrowthAnalysisResponse     `json:"growth_analysis,omitempty"`
	CategoryReport    *RevenueCategoryReportResponse     `json:"category_report,omitempty"`
	ProjectionReport  *RevenueProjectionReportResponse   `json:"projection_report,omitempty"`
}

// RevenueTimeSeriesResponse represents time-series revenue data
type RevenueTimeSeriesResponse struct {
	Period     string  `json:"period"`
	Amount     int64   `json:"amount"`
	GrowthRate float64 `json:"growth_rate"`
	PrevAmount int64   `json:"prev_amount"`
}

// Helper functions to convert between domain and DTO

// ToRevenueResponse converts a domain revenue to response DTO
func ToRevenueResponse(revenue *domain.Revenue) RevenueResponse {
	response := RevenueResponse{
		ID:            revenue.ID.String(),
		RevenueNumber: revenue.RevenueNumber,
		RevenueType:   revenue.RevenueType,
		Source:        revenue.Source,
		Amount:        revenue.Amount.Amount,
		Currency:      revenue.Currency,
		Period:        revenue.Period,
		StartDate:     revenue.StartDate,
		EndDate:       revenue.EndDate,
		RecordedAt:    revenue.RecordedAt,
		Category:      revenue.Category,
		Subcategory:   revenue.Subcategory,
		Notes:         revenue.Notes,
		Metadata:      convertJSONToMap(revenue.Metadata),
		CreatedAt:     revenue.CreatedAt,
		UpdatedAt:     revenue.UpdatedAt,
		TenantID:      revenue.TenantID.String(),
		CreatedBy:     revenue.CreatedBy.String(),
	}

	// Convert property and transaction IDs
	if revenue.PropertyID != nil {
		propertyID := revenue.PropertyID.String()
		response.PropertyID = &propertyID
	}
	if revenue.TransactionID != nil {
		transactionID := revenue.TransactionID.String()
		response.TransactionID = &transactionID
	}
	if revenue.AgentID != nil {
		agentID := revenue.AgentID.String()
		response.AgentID = &agentID
	}

	return response
}

// ToRevenueStatsResponse converts domain revenue stats to response DTO
func ToRevenueStatsResponse(stats *domain.RevenueStats) RevenueStatsResponse {
	response := RevenueStatsResponse{
		TenantID:      stats.TenantID.String(),
		Period:        stats.Period,
		TotalRevenue:  stats.TotalRevenue.Amount,
		RevenueGrowth: stats.RevenueGrowth,
		Currency:      stats.TotalRevenue.Currency,
		ByCategory:    make(map[string]int64),
		BySource:      make(map[string]int64),
	}

	// Convert category breakdown
	for category, amount := range stats.ByCategory {
		response.ByCategory[category] = amount.Amount
	}

	// Convert source breakdown
	for source, amount := range stats.BySource {
		response.BySource[source] = amount.Amount
	}

	// Convert monthly revenue
	response.MonthlyRevenue = make([]MonthlyRevenueResponse, len(stats.MonthlyRevenue))
	for i, monthly := range stats.MonthlyRevenue {
		response.MonthlyRevenue[i] = MonthlyRevenueResponse{
			Month:  monthly.Month,
			Amount: monthly.Amount.Amount,
			Count:  monthly.Count,
		}
	}

	return response
}

// ToRevenueGrowthAnalysisResponse converts service growth analysis to response DTO
func ToRevenueGrowthAnalysisResponse(analysis *services.RevenueGrowthAnalysis) RevenueGrowthAnalysisResponse {
	response := RevenueGrowthAnalysisResponse{
		TenantID:           analysis.TenantID.String(),
		Period:             analysis.Period,
		AnalysisPeriod:     analysis.AnalysisPeriod,
		GeneratedAt:        analysis.GeneratedAt,
		TotalRevenue:       analysis.TotalRevenue.Amount,
		AverageGrowthRate:  analysis.AverageGrowthRate,
		BestPeriod:         analysis.BestPeriod,
		WorstPeriod:        analysis.WorstPeriod,
		Trend:              analysis.Trend,
		IsTargetMet:        analysis.IsTargetMet,
		Currency:           analysis.TotalRevenue.Currency,
	}

	// Convert growth data
	response.GrowthData = make([]RevenueGrowthDataResponse, len(analysis.GrowthData))
	for i, data := range analysis.GrowthData {
		response.GrowthData[i] = RevenueGrowthDataResponse{
			Period:     data.Period,
			Amount:     data.Amount.Amount,
			GrowthRate: data.GrowthRate,
			PrevAmount: data.PrevAmount.Amount,
		}
	}

	return response
}

// ToRevenueCategoryReportResponse converts service category report to response DTO
func ToRevenueCategoryReportResponse(report *services.RevenueCategoryReport) RevenueCategoryReportResponse {
	response := RevenueCategoryReportResponse{
		TenantID:       report.TenantID.String(),
		ReportPeriod:   report.ReportPeriod,
		GeneratedAt:    report.GeneratedAt,
		TotalRevenue:   report.TotalRevenue.Amount,
		TopCategory:    report.TopCategory,
		CategoryCount:  report.CategoryCount,
		Currency:       report.TotalRevenue.Currency,
	}

	// Convert categories
	response.Categories = make([]CategoryRevenueResponse, len(report.Categories))
	for i, category := range report.Categories {
		response.Categories[i] = CategoryRevenueResponse{
			Category: category.Category,
			Amount:   category.Amount.Amount,
			Count:    category.Count,
		}
	}

	return response
}

// ToRevenueProjectionReportResponse converts service projection report to response DTO
func ToRevenueProjectionReportResponse(report *services.RevenueProjectionReport) RevenueProjectionReportResponse {
	response := RevenueProjectionReportResponse{
		TenantID:          report.TenantID.String(),
		ProjectionMonths:  report.ProjectionMonths,
		GeneratedAt:       report.GeneratedAt,
		TotalProjected:    report.TotalProjected.Amount,
		AverageMonthly:    report.AverageMonthly.Amount,
		AverageConfidence: report.AverageConfidence,
		Currency:          report.TotalProjected.Currency,
	}

	// Convert projections
	response.Projections = make([]RevenueProjectionResponse, len(report.Projections))
	for i, projection := range report.Projections {
		response.Projections[i] = RevenueProjectionResponse{
			Month:           projection.Month,
			ProjectedAmount: projection.ProjectedAmount.Amount,
			Confidence:      projection.Confidence,
			Factors:         projection.Factors,
		}
	}

	return response
}

// ToRevenueReportResponse converts service revenue report to response DTO
func ToRevenueReportResponse(report *services.RevenueReport) RevenueReportResponse {
	response := RevenueReportResponse{
		TenantID:    report.TenantID.String(),
		ReportType:  report.ReportType,
		Period:      report.Period,
		GeneratedAt: report.GeneratedAt,
	}

	// Convert stats
	if report.Stats != nil {
		stats := ToRevenueStatsResponse(report.Stats)
		response.Stats = &stats
	}

	// Convert growth analysis
	if report.GrowthAnalysis != nil {
		growthAnalysis := ToRevenueGrowthAnalysisResponse(report.GrowthAnalysis)
		response.GrowthAnalysis = &growthAnalysis
	}

	// Convert category report
	if report.CategoryReport != nil {
		categoryReport := ToRevenueCategoryReportResponse(report.CategoryReport)
		response.CategoryReport = &categoryReport
	}

	// Convert projection report
	if report.ProjectionReport != nil {
		projectionReport := ToRevenueProjectionReportResponse(report.ProjectionReport)
		response.ProjectionReport = &projectionReport
	}

	return response
}

// ToRevenueTimeSeriesResponse converts domain revenue growth to time series response
func ToRevenueTimeSeriesResponse(growthData []*domain.RevenueGrowth) []RevenueTimeSeriesResponse {
	response := make([]RevenueTimeSeriesResponse, len(growthData))
	for i, data := range growthData {
		response[i] = RevenueTimeSeriesResponse{
			Period:     data.Period,
			Amount:     data.Amount.Amount,
			GrowthRate: data.GrowthRate,
			PrevAmount: data.PrevAmount.Amount,
		}
	}
	return response
}

