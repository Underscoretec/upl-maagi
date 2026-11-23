package services

import (
	"context"
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Mock implementations for financial tracking service

type MockRevenueRepository struct {
	revenues         map[sharedDomain.ID]*domain.Revenue
	shouldFailGet    bool
}

func NewMockRevenueRepository() *MockRevenueRepository {
	return &MockRevenueRepository{
		revenues: make(map[sharedDomain.ID]*domain.Revenue),
	}
}

func (m *MockRevenueRepository) Create(ctx context.Context, revenue *domain.Revenue) error {
	m.revenues[revenue.ID] = revenue
	return nil
}

func (m *MockRevenueRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Revenue, error) {
	revenue, exists := m.revenues[id]
	if !exists {
		return nil, sharedDomain.NewDomainError("not_found", "Revenue not found")
	}
	return revenue, nil
}

func (m *MockRevenueRepository) Update(ctx context.Context, revenue *domain.Revenue) error {
	m.revenues[revenue.ID] = revenue
	return nil
}

func (m *MockRevenueRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	delete(m.revenues, id)
	return nil
}

func (m *MockRevenueRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Revenue, int64, error) {
	var result []*domain.Revenue
	for _, revenue := range m.revenues {
		if revenue.TenantID == tenantID {
			result = append(result, revenue)
		}
	}
	return result, int64(len(result)), nil
}

func (m *MockRevenueRepository) GetByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, limit, offset int) ([]*domain.Revenue, int64, error) {
	return nil, 0, nil
}

func (m *MockRevenueRepository) GetBySource(ctx context.Context, source string, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Revenue, int64, error) {
	return nil, 0, nil
}

func (m *MockRevenueRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) ([]*domain.Revenue, error) {
	return nil, nil
}

func (m *MockRevenueRepository) GetRevenueStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.RevenueStats, error) {
	if m.shouldFailGet {
		return nil, sharedDomain.NewDomainError("get_failed", "Failed to get revenue stats")
	}
	
	return &domain.RevenueStats{
		TenantID:       tenantID,
		Period:         "test",
		TotalRevenue:   sharedDomain.Money{Amount: 5000000, Currency: "XOF"}, // 50K XOF
		RevenueGrowth:  12.5,
		ByCategory:     make(map[string]sharedDomain.Money),
		BySource:       make(map[string]sharedDomain.Money),
		MonthlyRevenue: make([]domain.MonthlyRevenue, 0),
	}, nil
}

func (m *MockRevenueRepository) GetRevenueByCategory(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.CategoryRevenue, error) {
	return nil, nil
}

func (m *MockRevenueRepository) GetRevenueGrowth(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time, period string) ([]*domain.RevenueGrowth, error) {
	if m.shouldFailGet {
		return nil, sharedDomain.NewDomainError("get_failed", "Failed to get revenue growth")
	}
	
	return []*domain.RevenueGrowth{
		{
			Period:     "2024-01",
			Amount:     sharedDomain.Money{Amount: 2000000, Currency: "XOF"},
			GrowthRate: 10.5,
			PrevAmount: sharedDomain.Money{Amount: 1800000, Currency: "XOF"},
		},
		{
			Period:     "2024-02",
			Amount:     sharedDomain.Money{Amount: 2500000, Currency: "XOF"},
			GrowthRate: 25.0,
			PrevAmount: sharedDomain.Money{Amount: 2000000, Currency: "XOF"},
		},
		{
			Period:     "2024-03",
			Amount:     sharedDomain.Money{Amount: 3000000, Currency: "XOF"},
			GrowthRate: 20.0,
			PrevAmount: sharedDomain.Money{Amount: 2500000, Currency: "XOF"},
		},
	}, nil
}

func (m *MockRevenueRepository) GetProjectedRevenue(ctx context.Context, tenantID sharedDomain.ID, months int) ([]*domain.RevenueProjection, error) {
	return nil, nil
}

func (m *MockRevenueRepository) GetRevenueByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, from, to time.Time) ([]*domain.RevenueData, error) {
	return []*domain.RevenueData{
		{
			Period: "2024-01",
			Amount: sharedDomain.Money{Amount: 2000000, Currency: "XOF"},
			Count:  10,
		},
		{
			Period: "2024-02",
			Amount: sharedDomain.Money{Amount: 2500000, Currency: "XOF"},
			Count:  15,
		},
		{
			Period: "2024-03",
			Amount: sharedDomain.Money{Amount: 3000000, Currency: "XOF"},
			Count:  18,
		},
	}, nil
}

// Test setup helper for financial tracking service
func setupFinancialTrackingService() (*FinancialTrackingService, *MockTransactionRepository, *MockPaymentRepository, *MockCommissionRepository, *MockRevenueRepository, *MockEventBus, *MockLogger) {
	transactionRepo := NewMockTransactionRepository()
	paymentRepo := NewMockPaymentRepository()
	commissionRepo := NewMockCommissionRepository()
	revenueRepo := NewMockRevenueRepository()
	eventBus := NewMockEventBus()
	logger := NewMockLogger()

	config := FinancialTrackingConfig{
		DefaultCurrency:        "XOF",
		ReportingTimezone:      "UTC",
		CacheExpiryMinutes:     30,
		EnableRealTimeTracking: true,
		AlertThresholds: AlertThresholds{
			LowPaymentSuccessRate:  85.0,
			HighFailureRate:        15.0,
			LargeTransactionAmount: 10000000, // 100K XOF
			UnusualCommissionRate:  20.0,
			OverdueCommissionDays:  45,
		},
	}

	service := NewFinancialTrackingService(transactionRepo, paymentRepo, commissionRepo, revenueRepo, eventBus, logger, config)
	return service, transactionRepo, paymentRepo, commissionRepo, revenueRepo, eventBus, logger
}

func TestFinancialTrackingService_GetFinancialSummary(t *testing.T) {
	service, transactionRepo, paymentRepo, commissionRepo, _, _, logger := setupFinancialTrackingService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	from := time.Now().AddDate(0, -1, 0) // 1 month ago
	to := time.Now()

	// Setup mock data
	setupMockDataForSummary(transactionRepo, paymentRepo, commissionRepo, tenantID)

	summary, err := service.GetFinancialSummary(ctx, tenantID, from, to)

	if err != nil {
		t.Errorf("GetFinancialSummary() unexpected error = %v", err)
		return
	}

	if summary == nil {
		t.Fatal("GetFinancialSummary() returned nil summary")
	}

	if summary.TenantID != tenantID {
		t.Errorf("GetFinancialSummary() tenantID = %v, want %v", summary.TenantID, tenantID)
	}

	if summary.TotalRevenue.Amount <= 0 {
		t.Errorf("GetFinancialSummary() totalRevenue = %v, want > 0", summary.TotalRevenue.Amount)
	}

	if summary.PaymentSuccessRate < 0 || summary.PaymentSuccessRate > 100 {
		t.Errorf("GetFinancialSummary() paymentSuccessRate = %v, want between 0-100", summary.PaymentSuccessRate)
	}

	if summary.GeneratedAt.IsZero() {
		t.Error("GetFinancialSummary() generatedAt should be set")
	}

	// Check that logs were created
	if len(logger.logs) == 0 {
		t.Error("GetFinancialSummary() no logs were created")
	}
}

func TestFinancialTrackingService_GetPaymentMethodAnalytics(t *testing.T) {
	service, _, paymentRepo, _, _, _, _ := setupFinancialTrackingService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	from := time.Now().AddDate(0, -1, 0)
	to := time.Now()

	// Setup mock payment stats
	setupMockPaymentStats(paymentRepo, tenantID)

	analytics, err := service.GetPaymentMethodAnalytics(ctx, tenantID, from, to)

	if err != nil {
		t.Errorf("GetPaymentMethodAnalytics() unexpected error = %v", err)
		return
	}

	if analytics == nil {
		t.Fatal("GetPaymentMethodAnalytics() returned nil analytics")
	}

	// Should have payment method data
	if len(analytics) == 0 {
		t.Error("GetPaymentMethodAnalytics() returned empty analytics")
	}

	// Check if analytics are sorted by amount (descending)
	for i := 1; i < len(analytics); i++ {
		if analytics[i-1].TotalAmount.Amount < analytics[i].TotalAmount.Amount {
			t.Error("GetPaymentMethodAnalytics() results should be sorted by amount descending")
			break
		}
	}
}

func TestFinancialTrackingService_GetRevenueTimeSeries(t *testing.T) {
	service, _, _, _, _, _, _ := setupFinancialTrackingService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	from := time.Now().AddDate(0, -3, 0) // 3 months ago
	to := time.Now()
	interval := "month"

	timeSeries, err := service.GetRevenueTimeSeries(ctx, tenantID, from, to, interval)

	if err != nil {
		t.Errorf("GetRevenueTimeSeries() unexpected error = %v", err)
		return
	}

	if timeSeries == nil {
		t.Fatal("GetRevenueTimeSeries() returned nil time series")
	}

	if len(timeSeries) == 0 {
		t.Error("GetRevenueTimeSeries() returned empty time series")
	}

	// Check time series data structure
	for _, data := range timeSeries {
		if data.Timestamp.IsZero() {
			t.Error("GetRevenueTimeSeries() timestamp should be set")
		}
		if data.Amount.Amount < 0 {
			t.Error("GetRevenueTimeSeries() amount should be non-negative")
		}
		if data.Count < 0 {
			t.Error("GetRevenueTimeSeries() count should be non-negative")
		}
	}
}

func TestFinancialTrackingService_GetAgentPerformanceRanking(t *testing.T) {
	service, transactionRepo, _, _, _, _, _ := setupFinancialTrackingService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	from := time.Now().AddDate(0, -1, 0)
	to := time.Now()
	limit := 5

	// Setup mock agent performance data
	setupMockAgentPerformance(transactionRepo, tenantID)

	ranking, err := service.GetAgentPerformanceRanking(ctx, tenantID, from, to, limit)

	if err != nil {
		t.Errorf("GetAgentPerformanceRanking() unexpected error = %v", err)
		return
	}

	if ranking == nil {
		t.Fatal("GetAgentPerformanceRanking() returned nil ranking")
	}

	if len(ranking) > limit {
		t.Errorf("GetAgentPerformanceRanking() returned %d results, want max %d", len(ranking), limit)
	}

	// Check if ranking is sorted by total value (descending)
	for i := 1; i < len(ranking); i++ {
		if ranking[i-1].TotalValue.Amount < ranking[i].TotalValue.Amount {
			t.Error("GetAgentPerformanceRanking() results should be sorted by total value descending")
			break
		}
	}
}

func TestFinancialTrackingService_DetectAnomalies(t *testing.T) {
	service, transactionRepo, paymentRepo, commissionRepo, _, _, _ := setupFinancialTrackingService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	from := time.Now().AddDate(0, -1, 0)
	to := time.Now()

	// Setup mock data with anomalies
	setupMockDataWithAnomalies(transactionRepo, paymentRepo, commissionRepo, tenantID)

	anomalies, err := service.DetectAnomalies(ctx, tenantID, from, to)

	if err != nil {
		t.Errorf("DetectAnomalies() unexpected error = %v", err)
		return
	}

	if anomalies == nil {
		t.Fatal("DetectAnomalies() returned nil anomalies")
	}

	// Should detect at least one anomaly with our mock data
	if len(anomalies) == 0 {
		t.Error("DetectAnomalies() should detect anomalies with mock data")
	}

	// Check anomaly structure
	for _, anomaly := range anomalies {
		if anomaly.Type == "" {
			t.Error("DetectAnomalies() anomaly type should be set")
		}
		if anomaly.Description == "" {
			t.Error("DetectAnomalies() anomaly description should be set")
		}
		if anomaly.Severity == "" {
			t.Error("DetectAnomalies() anomaly severity should be set")
		}
		if anomaly.DetectedAt.IsZero() {
			t.Error("DetectAnomalies() anomaly detected_at should be set")
		}
	}
}

func TestFinancialTrackingService_GenerateFinancialReport(t *testing.T) {
	service, transactionRepo, paymentRepo, commissionRepo, _, _, _ := setupFinancialTrackingService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	reportType := "monthly"
	from := time.Now().AddDate(0, -1, 0)
	to := time.Now()

	// Setup comprehensive mock data
	setupMockDataForSummary(transactionRepo, paymentRepo, commissionRepo, tenantID)
	setupMockPaymentStats(paymentRepo, tenantID)
	setupMockAgentPerformance(transactionRepo, tenantID)

	report, err := service.GenerateFinancialReport(ctx, tenantID, reportType, from, to)

	if err != nil {
		t.Errorf("GenerateFinancialReport() unexpected error = %v", err)
		return
	}

	if report == nil {
		t.Fatal("GenerateFinancialReport() returned nil report")
	}

	if report.TenantID != tenantID {
		t.Errorf("GenerateFinancialReport() tenantID = %v, want %v", report.TenantID, tenantID)
	}

	if report.ReportType != reportType {
		t.Errorf("GenerateFinancialReport() reportType = %v, want %v", report.ReportType, reportType)
	}

	if report.Summary == nil {
		t.Error("GenerateFinancialReport() summary should be included")
	}

	if report.PaymentMethodAnalytics == nil {
		t.Error("GenerateFinancialReport() payment method analytics should be included")
	}

	if report.CommissionAnalytics == nil {
		t.Error("GenerateFinancialReport() commission analytics should be included")
	}

	if report.TopAgents == nil {
		t.Error("GenerateFinancialReport() top agents should be included")
	}

	if report.GeneratedAt.IsZero() {
		t.Error("GenerateFinancialReport() generatedAt should be set")
	}
}

func TestFinancialTrackingService_Repository_Failures(t *testing.T) {
	service, transactionRepo, _, _, _, _, _ := setupFinancialTrackingService()

	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	from := time.Now().AddDate(0, -1, 0)
	to := time.Now()

	// Test transaction repository failure
	transactionRepo.shouldFailGet = true

	_, err := service.GetFinancialSummary(ctx, tenantID, from, to)
	if err == nil {
		t.Error("GetFinancialSummary() expected error for repository failure but got none")
	}
}

// Helper functions to setup mock data

func setupMockDataForSummary(transactionRepo *MockTransactionRepository, paymentRepo *MockPaymentRepository, commissionRepo *MockCommissionRepository, tenantID sharedDomain.ID) {
	// Create some mock transactions
	for i := 0; i < 5; i++ {
		transaction := domain.NewTransaction(
			"property_sale",
			"Test transaction",
			sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			tenantID,
			sharedDomain.NewID(),
			"Test Client",
			"Test Agent",
			"Test Property",
		)
		transactionRepo.transactions[transaction.ID] = transaction
	}

	// Create some mock payments
	for i := 0; i < 3; i++ {
		payment := domain.NewPayment(
			sharedDomain.Money{Amount: 500000, Currency: "XOF"},
			"Test payment",
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			tenantID,
			domain.PaymentMethodCard,
			"stripe",
			domain.PaymentTypeRent,
		)
		paymentRepo.payments[payment.ID] = payment
	}

	// Create some mock commissions
	for i := 0; i < 3; i++ {
		commission := domain.NewCommission(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			tenantID,
			"Test Agent",
			sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
			5.0,
		)
		commissionRepo.commissions[commission.ID] = commission
	}
}

func setupMockPaymentStats(paymentRepo *MockPaymentRepository, tenantID sharedDomain.ID) {
	// Create some mock payments for stats
	payments := []*domain.Payment{
		domain.NewPayment(
			sharedDomain.Money{Amount: 100000, Currency: "XOF"},
			"Card payment 1",
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			tenantID,
			domain.PaymentMethodCard,
			"stripe",
			domain.PaymentTypeRent,
		),
		domain.NewPayment(
			sharedDomain.Money{Amount: 150000, Currency: "XOF"},
			"Orange Money payment",
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			tenantID,
			domain.PaymentMethodOrangeMoney,
			"orange",
			domain.PaymentTypeRent,
		),
		domain.NewPayment(
			sharedDomain.Money{Amount: 200000, Currency: "XOF"},
			"Card payment 2",
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			tenantID,
			domain.PaymentMethodCard,
			"stripe",
			domain.PaymentTypeCommission,
		),
	}
	
	// Set payment statuses
	payments[0].Status = domain.PaymentStatusCompleted
	payments[1].Status = domain.PaymentStatusCompleted  
	payments[2].Status = domain.PaymentStatusFailed
	
	// Add to mock repository
	for _, payment := range payments {
		paymentRepo.payments[payment.ID] = payment
	}
}

func setupMockAgentPerformance(transactionRepo *MockTransactionRepository, tenantID sharedDomain.ID) {
	// Mock agent performance data is handled in the mock implementation
}

func setupMockDataWithAnomalies(transactionRepo *MockTransactionRepository, paymentRepo *MockPaymentRepository, commissionRepo *MockCommissionRepository, tenantID sharedDomain.ID) {
	// Create a large transaction to trigger anomaly
	largeTransaction := domain.NewTransaction(
		"property_sale",
		"Large transaction",
		sharedDomain.Money{Amount: 15000000, Currency: "XOF"}, // 150K XOF - above threshold
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		sharedDomain.NewID(),
		tenantID,
		sharedDomain.NewID(),
		"High Value Client",
		"Premium Agent",
		"Luxury Property",
	)
	transactionRepo.transactions[largeTransaction.ID] = largeTransaction

	// Create failed payments to trigger low success rate
	for i := 0; i < 5; i++ {
		payment := domain.NewPayment(
			sharedDomain.Money{Amount: 100000, Currency: "XOF"},
			"Failed payment",
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			tenantID,
			domain.PaymentMethodCard,
			"stripe",
			domain.PaymentTypeRent,
		)
		payment.Status = domain.PaymentStatusFailed
		paymentRepo.payments[payment.ID] = payment
	}
}