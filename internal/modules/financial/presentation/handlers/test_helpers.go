package handlers

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// AssertSuccessResponse checks if response is successful
func AssertSuccessResponse(t *testing.T, recorder *httptest.ResponseRecorder, expectedStatus int) map[string]interface{} {
	assert.Equal(t, expectedStatus, recorder.Code)

	var response map[string]interface{}
	err := json.Unmarshal(recorder.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))

	return response
}

// AssertErrorResponse checks if response is an error
func AssertErrorResponse(t *testing.T, recorder *httptest.ResponseRecorder, expectedStatus int, expectedError string) {
	assert.Equal(t, expectedStatus, recorder.Code)

	var response map[string]interface{}
	err := json.Unmarshal(recorder.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Contains(t, response["message"], expectedError)
}

// CreateTestInvoice creates a test invoice
func CreateTestInvoice(tenantID, clientID sharedDomain.ID) *domain.Invoice {
	dueDate := time.Now().AddDate(0, 0, 30) // 30 days from now
	invoice := domain.NewInvoice(
		clientID,
		tenantID,
		sharedDomain.NewID(), // createdBy
		"Test Client",
		"Test Invoice",
		dueDate,
		"XOF",
		domain.InvoiceTypeRental,
	)

	invoice.AddItem(
		"Test Item",
		1.0,
		sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		10.0,
	)

	return invoice
}

// CreateTestPayment creates a test payment
func CreateTestPayment(tenantID, payerID, payeeID sharedDomain.ID) *domain.Payment {
	payment := domain.NewPayment(
		sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		"Test Payment",
		payerID,
		payeeID,
		tenantID,
		domain.PaymentMethodCard,
		"stripe",
		domain.PaymentTypeRent,
	)

	return payment
}

// CreateTestRevenue creates a test revenue record
func CreateTestRevenue(tenantID sharedDomain.ID) *domain.Revenue {
	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2024, 1, 31, 23, 59, 59, 0, time.UTC)
	revenue := domain.NewRevenue(
		"property_sale",
		"rental_income",
		"2024-01",
		sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		startDate,
		endDate,
		tenantID,
	)

	return revenue
}

// CreateTestTransaction creates a test transaction
func CreateTestTransaction(tenantID, propertyID, buyerID, sellerID sharedDomain.ID) *domain.Transaction {
	transaction := domain.NewTransaction(
		"sale",             // transactionType
		"Test Transaction", // description
		sharedDomain.Money{Amount: 10000000, Currency: "XOF"},
		buyerID,  // clientID
		sellerID, // agentID
		propertyID,
		tenantID,
		sharedDomain.NewID(), // createdBy
		"Test Client",        // clientName
		"Test Agent",         // agentName
		"Test Property",      // propertyTitle
	)

	return transaction
}

// Mock implementations

type MockInvoiceRepository struct {
	invoices             []*domain.Invoice
	invoice              *domain.Invoice
	totalCount           int64
	stats                *domain.InvoiceStats
	processOverdueResult *services.ProcessOverdueResult
	error                error
}

func (m *MockInvoiceRepository) SetInvoices(invoices []*domain.Invoice)     { m.invoices = invoices }
func (m *MockInvoiceRepository) SetInvoice(invoice *domain.Invoice)         { m.invoice = invoice }
func (m *MockInvoiceRepository) SetTotalCount(count int64)                  { m.totalCount = count }
func (m *MockInvoiceRepository) SetInvoiceStats(stats *domain.InvoiceStats) { m.stats = stats }
func (m *MockInvoiceRepository) SetProcessOverdueResult(result *services.ProcessOverdueResult) {
	m.processOverdueResult = result
}
func (m *MockInvoiceRepository) SetError(err error) { m.error = err }
func (m *MockInvoiceRepository) Reset() {
	m.error = nil
	m.invoice = nil
	m.invoices = nil
	m.totalCount = 0
	m.stats = nil
	m.processOverdueResult = nil
}

func (m *MockInvoiceRepository) FirstInvoiceExists(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (bool, error) {
	return false, nil
}

func (m *MockInvoiceRepository) RecurringInvoiceExists(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (bool, error) {
	return false, nil
}

func (m *MockInvoiceRepository) Create(ctx context.Context, invoice *domain.Invoice) error {
	return m.error
}
func (m *MockInvoiceRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Invoice, error) {
	if m.error != nil {
		return nil, m.error
	}
	return m.invoice, nil
}
func (m *MockInvoiceRepository) Update(ctx context.Context, invoice *domain.Invoice) error {
	return m.error
}
func (m *MockInvoiceRepository) Delete(ctx context.Context, id sharedDomain.ID) error { return m.error }
func (m *MockInvoiceRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	if m.error != nil {
		return nil, 0, m.error
	}
	return m.invoices, m.totalCount, nil
}
func (m *MockInvoiceRepository) GetByNumber(ctx context.Context, invoiceNumber string, tenantID sharedDomain.ID) (*domain.Invoice, error) {
	return m.invoice, m.error
}
func (m *MockInvoiceRepository) GetByClient(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return m.invoices, m.totalCount, m.error
}
func (m *MockInvoiceRepository) GetBySearch(ctx context.Context, tenantID sharedDomain.ID, query string, limit, offset int) ([]*domain.Invoice, int64, error) {
	return m.invoices, m.totalCount, m.error
}
func (m *MockInvoiceRepository) GetByStatus(ctx context.Context, status domain.InvoiceStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return m.invoices, m.totalCount, m.error
}
func (m *MockInvoiceRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Invoice, int64, error) {
	return m.invoices, m.totalCount, m.error
}
func (m *MockInvoiceRepository) GetOverdueInvoices(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	return m.invoices, m.totalCount, m.error
}
func (m *MockInvoiceRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.Invoice, error) {
	return m.invoices, m.error
}
func (m *MockInvoiceRepository) GetByDocumentID(ctx context.Context, documentID, tenantID sharedDomain.ID) (*domain.Invoice, error) {
	return m.invoice, m.error
}
func (m *MockInvoiceRepository) GetInvoiceStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.InvoiceStats, error) {
	if m.error != nil {
		return nil, m.error
	}
	return m.stats, nil
}
func (m *MockInvoiceRepository) GetOutstandingAmount(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return sharedDomain.Money{}, m.error
}
func (m *MockInvoiceRepository) GetRevenueByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, from, to time.Time) ([]*domain.RevenueData, error) {
	return []*domain.RevenueData{}, m.error
}
func (m *MockInvoiceRepository) BulkUpdateStatus(ctx context.Context, invoiceIDs []sharedDomain.ID, status domain.InvoiceStatus) error {
	return m.error
}
func (m *MockInvoiceRepository) BulkSend(ctx context.Context, invoiceIDs []sharedDomain.ID, sentBy sharedDomain.ID) error {
	return m.error
}

type MockRevenueRepository struct {
	revenue          *domain.Revenue
	stats            *domain.RevenueStats
	growthAnalysis   *services.RevenueGrowthAnalysis
	categoryReport   *services.RevenueCategoryReport
	projectionReport *services.RevenueProjectionReport
	revenueReport    *services.RevenueReport
	timeSeriesData   []*domain.RevenueGrowth
	error            error
}

func (m *MockRevenueRepository) SetRevenue(revenue *domain.Revenue)         { m.revenue = revenue }
func (m *MockRevenueRepository) SetRevenueStats(stats *domain.RevenueStats) { m.stats = stats }
func (m *MockRevenueRepository) SetGrowthAnalysis(analysis *services.RevenueGrowthAnalysis) {
	m.growthAnalysis = analysis
}
func (m *MockRevenueRepository) SetCategoryReport(report *services.RevenueCategoryReport) {
	m.categoryReport = report
}
func (m *MockRevenueRepository) SetProjectionReport(report *services.RevenueProjectionReport) {
	m.projectionReport = report
}
func (m *MockRevenueRepository) SetRevenueReport(report *services.RevenueReport) {
	m.revenueReport = report
}
func (m *MockRevenueRepository) SetTimeSeriesData(data []*domain.RevenueGrowth) {
	m.timeSeriesData = data
}
func (m *MockRevenueRepository) SetError(err error) { m.error = err }

func (m *MockRevenueRepository) Create(ctx context.Context, revenue *domain.Revenue) error {
	return m.error
}
func (m *MockRevenueRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Revenue, error) {
	return m.revenue, m.error
}
func (m *MockRevenueRepository) Update(ctx context.Context, revenue *domain.Revenue) error {
	return m.error
}
func (m *MockRevenueRepository) Delete(ctx context.Context, id sharedDomain.ID) error { return m.error }
func (m *MockRevenueRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Revenue, int64, error) {
	return []*domain.Revenue{}, 0, m.error
}
func (m *MockRevenueRepository) GetByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, limit, offset int) ([]*domain.Revenue, int64, error) {
	return []*domain.Revenue{}, 0, m.error
}
func (m *MockRevenueRepository) GetBySource(ctx context.Context, source string, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Revenue, int64, error) {
	return []*domain.Revenue{}, 0, m.error
}
func (m *MockRevenueRepository) GetByType(ctx context.Context, revenueType string, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Revenue, int64, error) {
	return []*domain.Revenue{}, 0, m.error
}
func (m *MockRevenueRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) ([]*domain.Revenue, error) {
	return []*domain.Revenue{}, m.error
}
func (m *MockRevenueRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.Revenue, error) {
	return []*domain.Revenue{}, m.error
}
func (m *MockRevenueRepository) GetRevenueStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.RevenueStats, error) {
	if m.error != nil {
		return nil, m.error
	}
	return m.stats, nil
}
func (m *MockRevenueRepository) GetRevenueGrowth(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time, period string) ([]*domain.RevenueGrowth, error) {
	if m.error != nil {
		return nil, m.error
	}
	return m.timeSeriesData, nil
}
func (m *MockRevenueRepository) GetRevenueByCategory(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.CategoryRevenue, error) {
	return []*domain.CategoryRevenue{}, m.error
}
func (m *MockRevenueRepository) GetProjectedRevenue(ctx context.Context, tenantID sharedDomain.ID, months int) ([]*domain.RevenueProjection, error) {
	return []*domain.RevenueProjection{}, m.error
}
func (m *MockRevenueRepository) GetRecurringRevenue(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Revenue, error) {
	return []*domain.Revenue{}, m.error
}

type MockPaymentRepository struct {
	payment         *domain.Payment
	payments        []*domain.Payment
	totalCount      int64
	stats           *domain.PaymentStats
	methodAnalytics []*services.PaymentMethodAnalytics
	// webhookResult removed for now
	error error
	// created records every payment passed to Create, in call order, so tests
	// can assert on what InitiatePayment persisted (e.g. ContractID/PropertyID).
	created []*domain.Payment
}

// LastCreated returns the most recently Create()-d payment, or nil if none.
func (m *MockPaymentRepository) LastCreated() *domain.Payment {
	if len(m.created) == 0 {
		return nil
	}
	return m.created[len(m.created)-1]
}

func (m *MockPaymentRepository) SetPayment(payment *domain.Payment)         { m.payment = payment }
func (m *MockPaymentRepository) SetPayments(payments []*domain.Payment)     { m.payments = payments }
func (m *MockPaymentRepository) SetTotalCount(count int64)                  { m.totalCount = count }
func (m *MockPaymentRepository) SetPaymentStats(stats *domain.PaymentStats) { m.stats = stats }
func (m *MockPaymentRepository) SetPaymentMethodAnalytics(analytics []*services.PaymentMethodAnalytics) {
	m.methodAnalytics = analytics
}

// SetWebhookResult removed for now
func (m *MockPaymentRepository) SetError(err error) { m.error = err }
func (m *MockPaymentRepository) Reset() {
	m.payment = nil
	m.payments = nil
	m.totalCount = 0
	m.stats = nil
	m.methodAnalytics = nil
	m.error = nil
	m.created = nil
}

func (m *MockPaymentRepository) Create(ctx context.Context, payment *domain.Payment) error {
	if m.error == nil {
		m.created = append(m.created, payment)
	}
	return m.error
}
func (m *MockPaymentRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Payment, error) {
	if m.error != nil {
		return nil, m.error
	}
	return m.payment, nil
}
func (m *MockPaymentRepository) Update(ctx context.Context, payment *domain.Payment) error {
	return m.error
}
func (m *MockPaymentRepository) UpdateCtx(ctx context.Context, payment *domain.Payment) error {
	return m.error
}
func (m *MockPaymentRepository) Delete(ctx context.Context, id sharedDomain.ID) error { return m.error }
func (m *MockPaymentRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	if m.error != nil {
		return nil, 0, m.error
	}
	return m.payments, m.totalCount, nil
}
func (m *MockPaymentRepository) GetByExternalReference(ctx context.Context, externalRef string) (*domain.Payment, error) {
	return m.payment, m.error
}
func (m *MockPaymentRepository) GetByPayer(ctx context.Context, payerID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return m.payments, m.totalCount, m.error
}
func (m *MockPaymentRepository) GetByPayee(ctx context.Context, payeeID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return m.payments, m.totalCount, m.error
}
func (m *MockPaymentRepository) GetByStatus(ctx context.Context, status domain.PaymentStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Payment, int64, error) {
	return m.payments, m.totalCount, m.error
}
func (m *MockPaymentRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Payment, int64, error) {
	return m.payments, m.totalCount, m.error
}
func (m *MockPaymentRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return m.payments, m.error
}
func (m *MockPaymentRepository) GetByContract(ctx context.Context, contractID, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return m.payments, m.error
}
func (m *MockPaymentRepository) GetByInvoice(ctx context.Context, invoiceID, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return m.payments, m.error
}
func (m *MockPaymentRepository) GetPendingPayments(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*domain.Payment, error) {
	return m.payments, m.error
}
func (m *MockPaymentRepository) GetFailedPayments(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*domain.Payment, error) {
	return m.payments, m.error
}
func (m *MockPaymentRepository) GetRetryablePayments(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return m.payments, m.error
}
func (m *MockPaymentRepository) GetExpiredPayments(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Payment, error) {
	return m.payments, m.error
}
func (m *MockPaymentRepository) GetPaymentStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.PaymentStats, error) {
	if m.error != nil {
		return nil, m.error
	}
	return m.stats, nil
}
func (m *MockPaymentRepository) GetPaymentVolumeByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, from, to time.Time) ([]*domain.PaymentVolume, error) {
	return []*domain.PaymentVolume{}, m.error
}
func (m *MockPaymentRepository) GetCommissionPayments(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Payment, error) {
	return m.payments, m.error
}
func (m *MockPaymentRepository) BulkUpdateStatus(ctx context.Context, paymentIDs []sharedDomain.ID, status domain.PaymentStatus, reason string) error {
	return m.error
}
func (m *MockPaymentRepository) BulkCancel(ctx context.Context, paymentIDs []sharedDomain.ID, reason string, cancelledBy sharedDomain.ID) error {
	return m.error
}
func (m *MockPaymentRepository) DeleteOldPayments(ctx context.Context, olderThan time.Time, limit int) (int64, error) {
	return 0, m.error
}

type MockTransactionRepository struct {
	financialSummary        *services.FinancialSummary
	financialReport         *services.FinancialReport
	agentPerformanceRanking *services.AgentPerformanceRanking
	anomalies               []services.FinancialAnomaly
	transactionStats        *services.TransactionStats
	error                   error
}

func (m *MockTransactionRepository) SetFinancialSummary(summary *services.FinancialSummary) {
	m.financialSummary = summary
}
func (m *MockTransactionRepository) SetFinancialReport(report *services.FinancialReport) {
	m.financialReport = report
}
func (m *MockTransactionRepository) SetAgentPerformanceRanking(ranking *services.AgentPerformanceRanking) {
	m.agentPerformanceRanking = ranking
}
func (m *MockTransactionRepository) SetAnomalies(anomalies []services.FinancialAnomaly) {
	m.anomalies = anomalies
}
func (m *MockTransactionRepository) SetTransactionStats(stats *services.TransactionStats) {
	m.transactionStats = stats
}
func (m *MockTransactionRepository) SetError(err error) { m.error = err }

func (m *MockTransactionRepository) Create(ctx context.Context, transaction *domain.Transaction) error {
	return m.error
}
func (m *MockTransactionRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Transaction, error) {
	return nil, m.error
}
func (m *MockTransactionRepository) Update(ctx context.Context, transaction *domain.Transaction) error {
	return m.error
}
func (m *MockTransactionRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return m.error
}
func (m *MockTransactionRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return []*domain.Transaction{}, 0, m.error
}
func (m *MockTransactionRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return []*domain.Transaction{}, 0, m.error
}
func (m *MockTransactionRepository) GetByAgent(ctx context.Context, agentID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return []*domain.Transaction{}, 0, m.error
}
func (m *MockTransactionRepository) GetByClient(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return []*domain.Transaction{}, 0, m.error
}
func (m *MockTransactionRepository) GetByType(ctx context.Context, transactionType string, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return []*domain.Transaction{}, 0, m.error
}
func (m *MockTransactionRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Transaction, int64, error) {
	return []*domain.Transaction{}, 0, m.error
}
func (m *MockTransactionRepository) GetCommissionTransactions(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Transaction, error) {
	return []*domain.Transaction{}, m.error
}
func (m *MockTransactionRepository) GetUnpaidCommissions(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Transaction, error) {
	return []*domain.Transaction{}, m.error
}
func (m *MockTransactionRepository) GetTransactionStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.TransactionStats, error) {
	if m.error != nil {
		return nil, m.error
	}
	// Convert services.TransactionStats to domain.TransactionStats
	if m.transactionStats == nil {
		return nil, nil
	}
	return &domain.TransactionStats{
		TenantID:            m.transactionStats.TenantID,
		TotalTransactions:   m.transactionStats.TotalTransactions,
		TotalValue:          m.transactionStats.TotalValue,
		TotalCommissions:    m.transactionStats.TotalCommissions,
		AvgTransactionValue: m.transactionStats.AvgTransactionValue,
		AvgCommissionRate:   m.transactionStats.AvgCommissionRate,
	}, nil
}
func (m *MockTransactionRepository) GetAgentPerformance(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.AgentPerformance, error) {
	return []*domain.AgentPerformance{}, m.error
}

func (m *MockTransactionRepository) FindByPropertyOwnerDate(ctx context.Context, propertyID, ownerID sharedDomain.ID, date time.Time, tenantID sharedDomain.ID) (*domain.Transaction, error) {
	return nil, m.error
}

func (m *MockTransactionRepository) FindByIdempotencyKey(_ context.Context, _ sharedDomain.ID, _ string) (*domain.Transaction, error) {
	return nil, m.error
}

type MockCommissionRepository struct {
	stats *services.CommissionStats
	error error
}

func (m *MockCommissionRepository) SetCommissionStats(stats *services.CommissionStats) {
	m.stats = stats
}
func (m *MockCommissionRepository) SetError(err error) { m.error = err }

func (m *MockCommissionRepository) Create(ctx context.Context, commission *domain.Commission) error {
	return m.error
}
func (m *MockCommissionRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Commission, error) {
	return nil, m.error
}
func (m *MockCommissionRepository) Update(ctx context.Context, commission *domain.Commission) error {
	return m.error
}
func (m *MockCommissionRepository) CreateCtx(ctx context.Context, commission *domain.Commission) error {
	return m.error
}
func (m *MockCommissionRepository) UpdateCtx(ctx context.Context, commission *domain.Commission) error {
	return m.error
}
func (m *MockCommissionRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return m.error
}
func (m *MockCommissionRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	return []*domain.Commission{}, 0, m.error
}
func (m *MockCommissionRepository) GetByAgent(ctx context.Context, agentID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	return []*domain.Commission{}, 0, m.error
}
func (m *MockCommissionRepository) GetByTransaction(ctx context.Context, transactionID sharedDomain.ID) (*domain.Commission, error) {
	return nil, m.error
}
func (m *MockCommissionRepository) GetByStatus(ctx context.Context, status domain.CommissionStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	return []*domain.Commission{}, 0, m.error
}
func (m *MockCommissionRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Commission, int64, error) {
	return []*domain.Commission{}, 0, m.error
}
func (m *MockCommissionRepository) GetUnpaidCommissions(ctx context.Context, agentID, tenantID sharedDomain.ID) ([]*domain.Commission, error) {
	return []*domain.Commission{}, m.error
}
func (m *MockCommissionRepository) GetOverdueCommissions(ctx context.Context, tenantID sharedDomain.ID, daysPastDue int) ([]*domain.Commission, error) {
	return []*domain.Commission{}, m.error
}
func (m *MockCommissionRepository) GetPaidCommissions(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Commission, error) {
	return []*domain.Commission{}, m.error
}
func (m *MockCommissionRepository) GetCommissionStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.CommissionStats, error) {
	if m.error != nil {
		return nil, m.error
	}
	// Convert services.CommissionStats to domain.CommissionStats
	if m.stats == nil {
		return nil, nil
	}
	return &domain.CommissionStats{
		TenantID:          m.stats.TenantID,
		TotalCommissions:  m.stats.TotalCommissions,
		PaidCommissions:   m.stats.PaidCommissions,
		UnpaidCommissions: m.stats.DueCommissions,
		AvgCommissionRate: 5.0, // Default for tests
	}, nil
}
func (m *MockCommissionRepository) GetAgentCommissionSummary(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) (*domain.AgentCommissionSummary, error) {
	return &domain.AgentCommissionSummary{}, m.error
}
func (m *MockCommissionRepository) BulkMarkAsPaid(ctx context.Context, commissionIDs []sharedDomain.ID, paymentID sharedDomain.ID) error {
	return m.error
}
func (m *MockCommissionRepository) BulkUpdateStatus(ctx context.Context, commissionIDs []sharedDomain.ID, status domain.CommissionStatus) error {
	return m.error
}
func (m *MockCommissionRepository) BulkPay(ctx context.Context, commissionIDs []sharedDomain.ID, paidBy sharedDomain.ID) error {
	return m.error
}

// MockTenantRepository is a minimal TenantRepository stub used by handler
// tests that need a regulatory profile without a real database connection.
// It always returns a tenant whose Settings.RegulatoryProfile equals the
// configured regulatoryProfile field.
type MockTenantRepository struct {
	regulatoryProfile string
	error             error
}

func (m *MockTenantRepository) Create(ctx context.Context, tenant *tenantDomain.Tenant) error {
	return m.error
}
func (m *MockTenantRepository) Update(ctx context.Context, tenant *tenantDomain.Tenant) error {
	return m.error
}
func (m *MockTenantRepository) FindByID(ctx context.Context, id sharedDomain.ID) (*tenantDomain.Tenant, error) {
	if m.error != nil {
		return nil, m.error
	}
	t := &tenantDomain.Tenant{
		Settings: tenantDomain.TenantSettings{
			RegulatoryProfile: m.regulatoryProfile,
		},
	}
	return t, nil
}
func (m *MockTenantRepository) FindByDomain(ctx context.Context, domainName string) (*tenantDomain.Tenant, error) {
	return nil, m.error
}
func (m *MockTenantRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return m.error
}
func (m *MockTenantRepository) FindAll(ctx context.Context, limit, offset int) ([]*tenantDomain.Tenant, int64, error) {
	return nil, 0, m.error
}
func (m *MockTenantRepository) FindByStatus(ctx context.Context, status tenantDomain.TenantStatus, limit, offset int) ([]*tenantDomain.Tenant, int64, error) {
	return nil, 0, m.error
}
func (m *MockTenantRepository) FindActive(ctx context.Context) ([]*tenantDomain.Tenant, error) {
	return nil, m.error
}
func (m *MockTenantRepository) FindByOnboardingStage(ctx context.Context, stage tenantDomain.OnboardingStage) ([]*tenantDomain.Tenant, error) {
	return nil, m.error
}
func (m *MockTenantRepository) SearchTenants(ctx context.Context, query string, limit, offset int) ([]*tenantDomain.Tenant, int64, error) {
	return nil, 0, m.error
}
func (m *MockTenantRepository) ExistsByDomain(ctx context.Context, domainName string) (bool, error) {
	return false, m.error
}
func (m *MockTenantRepository) ExistsByDomainExcludingID(ctx context.Context, domainName string, excludeID sharedDomain.ID) (bool, error) {
	return false, m.error
}
func (m *MockTenantRepository) CountByStatus(ctx context.Context, status tenantDomain.TenantStatus) (int64, error) {
	return 0, m.error
}
func (m *MockTenantRepository) CountTotal(ctx context.Context) (int64, error) {
	return 0, m.error
}
func (m *MockTenantRepository) GetOwnerStatementAttributionMode(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
	return "clearance", nil
}

func (m *MockTenantRepository) UpdateOwnerStatementAttributionMode(ctx context.Context, tenantID sharedDomain.ID, mode string) error {
	return nil
}

func (m *MockTenantRepository) GetCountry(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
	return "", nil
}

func (m *MockTenantRepository) GetPrimaryLanguage(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
	return "", nil
}

func (m *MockTenantRepository) GetTenantCurrency(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
	return "XOF", nil
}

func (m *MockTenantRepository) GetRegulatoryProfile(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
	// Mirror FindByID's configured tenant so handler reads are consistent whether
	// they use the resolver getter or the struct (config reorg axis A1).
	if m.error != nil {
		return "", m.error
	}
	return m.regulatoryProfile, nil
}

func (m *MockTenantRepository) GetRenterPaymentPolicy(ctx context.Context, tenantID sharedDomain.ID) (bool, bool, error) {
	if m.error != nil {
		return true, true, m.error
	}
	return true, true, nil
}

func (m *MockTenantRepository) GetLeaseDefaults(ctx context.Context, tenantID sharedDomain.ID) (tenantDomain.LeaseDefaults, error) {
	return tenantDomain.LeaseDefaults{}, nil
}

func (m *MockTenantRepository) UpdateLeaseDefaults(ctx context.Context, tenantID sharedDomain.ID, defaults tenantDomain.LeaseDefaults) error {
	return nil
}

func (m *MockTenantRepository) UpdateTemporalEnabled(ctx context.Context, tenantID sharedDomain.ID, enabled bool) error {
	return nil
}

type MockEventBus struct {
	error error
}

func (m *MockEventBus) SetError(err error) { m.error = err }
func (m *MockEventBus) Publish(ctx context.Context, event sharedDomain.DomainEvent) error {
	return m.error
}
func (m *MockEventBus) Close() error { return m.error }
func (m *MockEventBus) Subscribe(topic string, handler sharedDomain.EventHandler) error {
	return m.error
}

type MockLogger struct{}

func (m *MockLogger) Debug(message string, fields ...sharedDomain.Field)    {}
func (m *MockLogger) Info(message string, fields ...sharedDomain.Field)     {}
func (m *MockLogger) Warn(message string, fields ...sharedDomain.Field)     {}
func (m *MockLogger) Error(message string, fields ...sharedDomain.Field)    {}
func (m *MockLogger) Fatal(message string, fields ...sharedDomain.Field)    {}
func (m *MockLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return m }

// noopPropertyOwnerResolver satisfies PaymentService's property-owner resolver
// for handler tests (in-memory sqlite has no property.properties table). It
// returns an empty ID so the payment auto-ledger path skips — the same outcome
// the previous sqlite-backed GORM lookup produced (query error → skip).
type noopPropertyOwnerResolver struct{}

func (noopPropertyOwnerResolver) OwnerIDForProperty(context.Context, sharedDomain.ID, sharedDomain.ID) (sharedDomain.ID, error) {
	return sharedDomain.ID{}, nil
}

// inlineTxManager is a persistence.TxManager for handler tests: it runs fn
// inline with the caller's ctx (no real transaction). Handler tests only
// exercise commission READS, so the write unit-of-work is never entered; this
// just satisfies the constructor.
type inlineTxManager struct{}

func (inlineTxManager) WithinTenantTx(ctx context.Context, _ string, fn func(context.Context) error) error {
	return fn(ctx)
}
