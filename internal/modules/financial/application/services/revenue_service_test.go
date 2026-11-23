package services

import (
	"context"
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Test setup helper for revenue service
func setupRevenueService() (*RevenueService, *MockRevenueRepository, *MockTransactionRepository, *MockInvoiceRepository, *MockPaymentRepository, *MockEventBus, *MockLogger) {
	revenueRepo := NewMockRevenueRepository()
	transactionRepo := NewMockTransactionRepository()
	invoiceRepo := NewMockInvoiceRepository()
	paymentRepo := NewMockPaymentRepository()
	eventBus := NewMockEventBus()
	logger := NewMockLogger()

	config := RevenueConfig{
		DefaultCurrency:     "XOF",
		ReportingTimezone:   "UTC",
		RecognitionMethods:  []string{"accrual", "cash"},
		DefaultReportFormat: "monthly",
		EnableProjections:   true,
		ProjectionMonths:    6,
		GrowthTargetPercent: 10.0,
	}

	service := NewRevenueService(revenueRepo, transactionRepo, invoiceRepo, paymentRepo, eventBus, logger, config, nil)
	return service, revenueRepo, transactionRepo, invoiceRepo, paymentRepo, eventBus, logger
}

func TestRevenueService_CreateRevenue(t *testing.T) {
	service, revenueRepo, _, _, _, _, logger := setupRevenueService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	request := CreateRevenueRequest{
		RevenueType: "property_sale",
		Source:      "rental_income",
		Amount:      sharedDomain.Money{Amount: 500000, Currency: "XOF"}, // 5000 XOF
		Period:      "2024-01",
		StartDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:     time.Date(2024, 1, 31, 23, 59, 59, 0, time.UTC),
		Description: "Monthly rental income from Property ABC",
		Category:    "rental",
		Tags:        []string{"property", "rental", "monthly"},
		Metadata:    map[string]interface{}{"property_type": "residential"},
	}

	revenue, err := service.CreateRevenue(ctx, request, tenantID, createdBy)

	if err != nil {
		t.Errorf("CreateRevenue() unexpected error = %v", err)
		return
	}

	if revenue == nil {
		t.Fatal("CreateRevenue() returned nil revenue")
	}

	if revenue.RevenueType != request.RevenueType {
		t.Errorf("CreateRevenue() revenueType = %v, want %v", revenue.RevenueType, request.RevenueType)
	}

	if revenue.Source != request.Source {
		t.Errorf("CreateRevenue() source = %v, want %v", revenue.Source, request.Source)
	}

	if revenue.Amount.Amount != request.Amount.Amount {
		t.Errorf("CreateRevenue() amount = %v, want %v", revenue.Amount.Amount, request.Amount.Amount)
	}

	if revenue.Period != request.Period {
		t.Errorf("CreateRevenue() period = %v, want %v", revenue.Period, request.Period)
	}

	if revenue.TenantID != tenantID {
		t.Errorf("CreateRevenue() tenantID = %v, want %v", revenue.TenantID, tenantID)
	}

	if revenue.CreatedBy != createdBy {
		t.Errorf("CreateRevenue() createdBy = %v, want %v", revenue.CreatedBy, createdBy)
	}

	if revenue.Notes != request.Description {
		t.Errorf("CreateRevenue() notes = %v, want %v", revenue.Notes, request.Description)
	}

	// Check that revenue was saved
	savedRevenue, exists := revenueRepo.revenues[revenue.ID]
	if !exists {
		t.Error("CreateRevenue() revenue was not saved to repository")
	}

	if savedRevenue.ID != revenue.ID {
		t.Errorf("CreateRevenue() saved revenue ID = %v, want %v", savedRevenue.ID, revenue.ID)
	}

	// Check that logs were created
	if len(logger.logs) == 0 {
		t.Error("CreateRevenue() no logs were created")
	}
}

func TestRevenueService_CreateRevenue_ValidationErrors(t *testing.T) {
	service, _, _, _, _, _, _ := setupRevenueService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	tests := []struct {
		name    string
		request CreateRevenueRequest
		wantErr bool
	}{
		{
			name: "missing_revenue_type",
			request: CreateRevenueRequest{
				Source: "rental",
				Amount: sharedDomain.Money{Amount: 100000, Currency: "XOF"},
				Period: "2024-01",
				StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			},
			wantErr: true,
		},
		{
			name: "missing_source",
			request: CreateRevenueRequest{
				RevenueType: "property_sale",
				Amount: sharedDomain.Money{Amount: 100000, Currency: "XOF"},
				Period: "2024-01",
				StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			},
			wantErr: true,
		},
		{
			name: "invalid_amount",
			request: CreateRevenueRequest{
				RevenueType: "property_sale",
				Source: "rental",
				Amount: sharedDomain.Money{Amount: 0, Currency: "XOF"},
				Period: "2024-01",
				StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			},
			wantErr: true,
		},
		{
			name: "missing_period",
			request: CreateRevenueRequest{
				RevenueType: "property_sale",
				Source: "rental",
				Amount: sharedDomain.Money{Amount: 100000, Currency: "XOF"},
				StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			},
			wantErr: true,
		},
		{
			name: "invalid_date_range",
			request: CreateRevenueRequest{
				RevenueType: "property_sale",
				Source: "rental",
				Amount: sharedDomain.Money{Amount: 100000, Currency: "XOF"},
				Period: "2024-01",
				StartDate: time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), // End before start
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.CreateRevenue(ctx, tt.request, tenantID, createdBy)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateRevenue() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRevenueService_GetRevenueStats(t *testing.T) {
	service, revenueRepo, _, _, _, _, _ := setupRevenueService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	from := time.Now().AddDate(0, -1, 0) // 1 month ago
	to := time.Now()

	// Setup mock data
	setupMockRevenueData(revenueRepo, tenantID)

	stats, err := service.GetRevenueStats(ctx, tenantID, from, to)

	if err != nil {
		t.Errorf("GetRevenueStats() unexpected error = %v", err)
		return
	}

	if stats == nil {
		t.Fatal("GetRevenueStats() returned nil stats")
	}

	if stats.TenantID != tenantID {
		t.Errorf("GetRevenueStats() tenantID = %v, want %v", stats.TenantID, tenantID)
	}

	if stats.TotalRevenue.Amount <= 0 {
		t.Errorf("GetRevenueStats() totalRevenue = %v, want > 0", stats.TotalRevenue.Amount)
	}

	if stats.RevenueGrowth < 0 {
		t.Errorf("GetRevenueStats() revenueGrowth = %v, want >= 0", stats.RevenueGrowth)
	}
}

func TestRevenueService_GetRevenueGrowthAnalysis(t *testing.T) {
	service, revenueRepo, _, _, _, _, _ := setupRevenueService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	from := time.Now().AddDate(0, -3, 0) // 3 months ago
	to := time.Now()
	period := "month"

	// Setup mock data
	setupMockRevenueData(revenueRepo, tenantID)

	analysis, err := service.GetRevenueGrowthAnalysis(ctx, tenantID, from, to, period)

	if err != nil {
		t.Errorf("GetRevenueGrowthAnalysis() unexpected error = %v", err)
		return
	}

	if analysis == nil {
		t.Fatal("GetRevenueGrowthAnalysis() returned nil analysis")
	}

	if analysis.TenantID != tenantID {
		t.Errorf("GetRevenueGrowthAnalysis() tenantID = %v, want %v", analysis.TenantID, tenantID)
	}

	if analysis.Period != period {
		t.Errorf("GetRevenueGrowthAnalysis() period = %v, want %v", analysis.Period, period)
	}

	if len(analysis.GrowthData) == 0 {
		t.Error("GetRevenueGrowthAnalysis() should have growth data")
	}

	if analysis.GeneratedAt.IsZero() {
		t.Error("GetRevenueGrowthAnalysis() generatedAt should be set")
	}

	if analysis.Trend == "" {
		t.Error("GetRevenueGrowthAnalysis() trend should be set")
	}
}

func TestRevenueService_GetRevenueByCategoryReport(t *testing.T) {
	service, revenueRepo, _, _, _, _, _ := setupRevenueService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	from := time.Now().AddDate(0, -1, 0)
	to := time.Now()

	// Setup mock data
	setupMockRevenueData(revenueRepo, tenantID)

	report, err := service.GetRevenueByCategoryReport(ctx, tenantID, from, to)

	if err != nil {
		t.Errorf("GetRevenueByCategoryReport() unexpected error = %v", err)
		return
	}

	if report == nil {
		t.Fatal("GetRevenueByCategoryReport() returned nil report")
	}

	if report.TenantID != tenantID {
		t.Errorf("GetRevenueByCategoryReport() tenantID = %v, want %v", report.TenantID, tenantID)
	}

	if report.GeneratedAt.IsZero() {
		t.Error("GetRevenueByCategoryReport() generatedAt should be set")
	}

	if report.CategoryCount < 0 {
		t.Error("GetRevenueByCategoryReport() categoryCount should be non-negative")
	}

	if report.TotalRevenue.Amount < 0 {
		t.Error("GetRevenueByCategoryReport() totalRevenue should be non-negative")
	}
}

func TestRevenueService_GetRevenueProjections(t *testing.T) {
	service, revenueRepo, _, _, _, _, _ := setupRevenueService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	months := 6

	// Setup mock data
	setupMockRevenueData(revenueRepo, tenantID)

	report, err := service.GetRevenueProjections(ctx, tenantID, months)

	if err != nil {
		t.Errorf("GetRevenueProjections() unexpected error = %v", err)
		return
	}

	if report == nil {
		t.Fatal("GetRevenueProjections() returned nil report")
	}

	if report.TenantID != tenantID {
		t.Errorf("GetRevenueProjections() tenantID = %v, want %v", report.TenantID, tenantID)
	}

	if report.ProjectionMonths != months {
		t.Errorf("GetRevenueProjections() projectionMonths = %v, want %v", report.ProjectionMonths, months)
	}

	if report.GeneratedAt.IsZero() {
		t.Error("GetRevenueProjections() generatedAt should be set")
	}

	if report.AverageConfidence < 0 || report.AverageConfidence > 100 {
		t.Error("GetRevenueProjections() averageConfidence should be between 0-100")
	}
}

func TestRevenueService_GenerateRevenueReport(t *testing.T) {
	service, revenueRepo, _, _, _, _, _ := setupRevenueService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	reportType := "monthly"
	from := time.Now().AddDate(0, -1, 0)
	to := time.Now()

	// Setup mock data
	setupMockRevenueData(revenueRepo, tenantID)

	report, err := service.GenerateRevenueReport(ctx, tenantID, reportType, from, to)

	if err != nil {
		t.Errorf("GenerateRevenueReport() unexpected error = %v", err)
		return
	}

	if report == nil {
		t.Fatal("GenerateRevenueReport() returned nil report")
	}

	if report.TenantID != tenantID {
		t.Errorf("GenerateRevenueReport() tenantID = %v, want %v", report.TenantID, tenantID)
	}

	if report.ReportType != reportType {
		t.Errorf("GenerateRevenueReport() reportType = %v, want %v", report.ReportType, reportType)
	}

	if report.Stats == nil {
		t.Error("GenerateRevenueReport() stats should be included")
	}

	if report.GeneratedAt.IsZero() {
		t.Error("GenerateRevenueReport() generatedAt should be set")
	}

	// Growth analysis should be included
	if report.GrowthAnalysis == nil {
		t.Error("GenerateRevenueReport() growthAnalysis should be included")
	}

	// Category report should be included
	if report.CategoryReport == nil {
		t.Error("GenerateRevenueReport() categoryReport should be included")
	}

	// Projection report should be included (since projections are enabled)
	if report.ProjectionReport == nil {
		t.Error("GenerateRevenueReport() projectionReport should be included")
	}
}

func TestRevenueService_GetRevenueTimeSeries(t *testing.T) {
	service, revenueRepo, _, _, _, _, _ := setupRevenueService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	from := time.Now().AddDate(0, -3, 0) // 3 months ago
	to := time.Now()
	interval := "month"

	// Setup mock data
	setupMockRevenueData(revenueRepo, tenantID)

	timeSeries, err := service.GetRevenueTimeSeries(ctx, tenantID, from, to, interval)

	if err != nil {
		t.Errorf("GetRevenueTimeSeries() unexpected error = %v", err)
		return
	}

	if timeSeries == nil {
		t.Fatal("GetRevenueTimeSeries() returned nil time series")
	}

	// Check time series data structure (RevenueGrowth objects)
	for _, data := range timeSeries {
		if data.Period == "" {
			t.Error("GetRevenueTimeSeries() period should be set")
		}
		if data.Amount.Amount < 0 {
			t.Error("GetRevenueTimeSeries() amount should be non-negative")
		}
	}
}

func TestRevenueService_Repository_Failures(t *testing.T) {
	service, revenueRepo, _, _, _, _, _ := setupRevenueService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	from := time.Now().AddDate(0, -1, 0)
	to := time.Now()

	// Test revenue stats failure
	revenueRepo.shouldFailGet = true

	_, err := service.GetRevenueStats(ctx, tenantID, from, to)
	if err == nil {
		t.Error("GetRevenueStats() expected error for repository failure but got none")
	}

	// Reset failure flag
	revenueRepo.shouldFailGet = false

	// Test growth analysis failure
	revenueRepo.shouldFailGet = true

	_, err = service.GetRevenueGrowthAnalysis(ctx, tenantID, from, to, "month")
	if err == nil {
		t.Error("GetRevenueGrowthAnalysis() expected error for repository failure but got none")
	}
}

// Helper functions

func setupMockRevenueData(revenueRepo *MockRevenueRepository, tenantID sharedDomain.ID) {
	// Create some mock revenue records
	revenues := []*domain.Revenue{
		domain.NewRevenue(
			"property_sale",
			"rental_income",
			"2024-01",
			sharedDomain.Money{Amount: 500000, Currency: "XOF"},
			time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			tenantID,
		),
		domain.NewRevenue(
			"property_sale",
			"commission",
			"2024-02",
			sharedDomain.Money{Amount: 750000, Currency: "XOF"},
			time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2024, 2, 28, 0, 0, 0, 0, time.UTC),
			tenantID,
		),
		domain.NewRevenue(
			"subscription",
			"platform_fee",
			"2024-03",
			sharedDomain.Money{Amount: 300000, Currency: "XOF"},
			time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2024, 3, 31, 0, 0, 0, 0, time.UTC),
			tenantID,
		),
	}

	// Set categories for testing
	revenues[0].Category = "rental"
	revenues[1].Category = "sales"
	revenues[2].Category = "subscription"

	// Add to mock repository
	for _, revenue := range revenues {
		revenueRepo.revenues[revenue.ID] = revenue
	}
}