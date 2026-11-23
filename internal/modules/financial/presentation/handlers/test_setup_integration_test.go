//go:build integration

package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/events"
	"maagi/internal/shared/infrastructure/logger"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// TestSetup holds test dependencies for the financial HTTP handler tests. The
// repositories are in-memory mocks; the only real dependency is the transactional
// outbox, backed by the package testcontainer's pgx pool (see main_test.go) —
// the services require a concrete *outbox.OutboxStore.
type TestSetup struct {
	router             *gin.Engine
	invoiceService     *services.InvoiceService
	revenueService     *services.RevenueService
	paymentService     *services.PaymentService
	trackingService    *services.FinancialTrackingService
	transactionService *services.TransactionService
	commissionService  *services.CommissionService

	// Mock repositories (read paths + payment/revenue/transaction/commission).
	invoiceRepo     *MockInvoiceRepository
	revenueRepo     *MockRevenueRepository
	paymentRepo     *MockPaymentRepository
	transactionRepo *MockTransactionRepository
	commissionRepo  *MockCommissionRepository

	// invoiceWriter is the REAL pgx invoice repository wired as the invoice
	// service's write path (createInvoiceOnPgx / updateInvoiceAndEventsOnPgx).
	// Invoice WRITE handler tests seed their fixture row through it (seedInvoice)
	// so the pgx UPDATE finds the row; invoice READ handler tests keep using the
	// mock invoiceRepo above.
	invoiceWriter *repositories.InvoiceRepository

	// Common test data
	tenantID      sharedDomain.ID
	userID        sharedDomain.ID
	testInvoiceID sharedDomain.ID
}

// NewTestSetup creates a new test setup with all services and handlers configured.
func NewTestSetup(t *testing.T) *TestSetup {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create router
	router := gin.New()

	// Create mock repositories
	invoiceRepo := &MockInvoiceRepository{}
	revenueRepo := &MockRevenueRepository{}
	paymentRepo := &MockPaymentRepository{}
	transactionRepo := &MockTransactionRepository{}
	commissionRepo := &MockCommissionRepository{}

	// Create real event bus and logger for more realistic testing
	domainLogger := logger.NewTestDomainLogger()
	eventBusFactory := events.NewEventBusFactory(domainLogger)
	eventBusConfig := events.EventBusConfig{
		Type: events.EventBusTypeInMemory,
	}
	eventBus := eventBusFactory.MustCreateEventBus(eventBusConfig)

	// The transactional outbox is the only real DB dependency — back it with the
	// package testcontainer's pgx pool (matching production's pgx OutboxStore
	// backend). The messaging.event_outbox table is created by the embedded Goose
	// migrations TestMain runs.
	if sharedOutboxPool == nil {
		t.Fatal("sharedOutboxPool is nil — TestMain did not provision the testcontainer")
	}
	outboxStore := outbox.NewOutboxStorePgx(sharedOutboxPool)

	// Invoice service: READS go through the mock repo (List/Get/stats/overdue);
	// WRITES go through the real pgx path (createInvoiceOnPgx /
	// updateInvoiceAndEventsOnPgx) against the testcontainer pool — the GORM/mock
	// create+update path was retired. Write handler tests seed their fixture row
	// in the real DB via ts.seedInvoice so the pgx UPDATE affects a row.
	invoiceService := services.NewInvoiceService(invoiceRepo, nil, eventBus, domainLogger, outboxStore)
	invoiceWriter, _ := repositories.NewInvoiceRepository(sharedOutboxPool).(*repositories.InvoiceRepository)
	invoiceService.WithSQLCPilot(database.NewPgxTxManager(sharedOutboxPool), invoiceWriter)
	invoiceService.SetNumberer(services.NewInvoiceNumberer())

	revenueService := services.NewRevenueService(
		revenueRepo, transactionRepo, invoiceRepo, paymentRepo, eventBus, domainLogger,
		services.RevenueConfig{
			DefaultCurrency:     "XOF",
			ReportingTimezone:   "UTC",
			RecognitionMethods:  []string{"accrual", "cash"},
			DefaultReportFormat: "monthly",
			EnableProjections:   true,
			ProjectionMonths:    6,
			GrowthTargetPercent: 10.0,
		},
		nil, // kpiTracker - not needed for tests
	)

	paymentService := services.NewPaymentService(paymentRepo, eventBus, domainLogger, noopPropertyOwnerResolver{}, outboxStore)

	transactionService := services.NewTransactionService(
		transactionRepo, commissionRepo, paymentRepo, eventBus, domainLogger,
		services.TransactionConfig{
			DefaultCommissionRate: 5.0,
			CommissionDueDays:     30,
			AutoApproveThreshold:  1000000, // 10,000 XOF
			RequireApprovalAbove:  5000000, // 50,000 XOF
			MaxCommissionRate:     30.0,
			EnableAutoCalculation: true,
		},
		outboxStore,
	)

	commissionService := services.NewCommissionService(
		commissionRepo, transactionRepo, paymentRepo, eventBus, domainLogger,
		services.CommissionConfig{
			DefaultDueDays:        30,
			AutoApproveThreshold:  1000000, // 10,000 XOF
			MaxCommissionRate:     30.0,
			EnableAutoCalculation: true,
		},
		inlineTxManager{}, outboxStore,
	)

	trackingService := services.NewFinancialTrackingService(
		transactionRepo, paymentRepo, commissionRepo, revenueRepo, eventBus, domainLogger,
		services.FinancialTrackingConfig{
			DefaultCurrency:        "XOF",
			ReportingTimezone:      "UTC",
			CacheExpiryMinutes:     60,
			EnableRealTimeTracking: true,
			AlertThresholds: services.AlertThresholds{
				LowPaymentSuccessRate:  85.0,
				HighFailureRate:        15.0,
				LargeTransactionAmount: 5000000, // 50,000 XOF
				UnusualCommissionRate:  20.0,
				OverdueCommissionDays:  45,
			},
		},
	)

	// Load the payment method catalog from the embedded YAML. We use a real
	// catalog so that the handler-level tests exercise the actual validation
	// path (including rejecting "invalid_method" codes).
	// A nil catalog is also supported: handler falls back to nil-safe mode.
	catalog, _ := services.NewPaymentMethodCatalog()

	// Provide a mock tenant repository that returns a west_africa regulatory
	// profile. This ensures that region-specific payment methods like
	// orange_money and moov_money are accepted in the handler tests, while
	// completely unknown codes (e.g. "invalid_method") are still rejected.
	mockTenantRepo := &MockTenantRepository{
		regulatoryProfile: "west_africa",
	}

	// Create handlers
	invoiceHandler := NewInvoiceHandler(invoiceService, nil)
	revenueHandler := NewRevenueHandler(revenueService)
	paymentHandler := NewPaymentHandler(paymentService, catalog, mockTenantRepo)
	reportingHandler := NewReportingHandler(trackingService, transactionService, commissionService)

	// Parse tenant and user IDs first (using valid UUID4 format)
	tenantID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	userID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440002")
	testInvoiceID, _ := sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440003")

	// Seed the tenant org + actor user so the pgx invoice-write path's FKs resolve
	// (financial.invoice_items.created_by -> identity.users(id); users.tenant_id
	// -> tenant.organizations(id)). Idempotent across NewTestSetup calls.
	seedTenantAndActor(t, tenantID, userID)

	// Setup routes with test middleware
	api := router.Group("/api/v1")

	// Add test authentication middleware
	api.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Next()
	})

	// Invoice routes
	invoiceRoutes := api.Group("/invoices")
	{
		invoiceRoutes.POST("", invoiceHandler.CreateInvoice)
		invoiceRoutes.GET("", invoiceHandler.ListInvoices)
		invoiceRoutes.GET("/:id", invoiceHandler.GetInvoice)
		invoiceRoutes.PUT("/:id/status", invoiceHandler.UpdateInvoiceStatus)
		invoiceRoutes.PATCH("/:id", invoiceHandler.PatchInvoice)
		invoiceRoutes.POST("/:id/send", invoiceHandler.SendInvoice)
		invoiceRoutes.POST("/:id/mark-paid", invoiceHandler.MarkInvoicePaid)
		invoiceRoutes.POST("/:id/cancel", invoiceHandler.CancelInvoice)
		invoiceRoutes.GET("/stats", invoiceHandler.GetInvoiceStats)
		invoiceRoutes.POST("/process-overdue", invoiceHandler.ProcessOverdueInvoices)
	}

	// Revenue routes
	revenueRoutes := api.Group("/revenue")
	{
		revenueRoutes.POST("", revenueHandler.CreateRevenue)
		revenueRoutes.GET("/stats", revenueHandler.GetRevenueStats)
		revenueRoutes.GET("/growth-analysis", revenueHandler.GetRevenueGrowthAnalysis)
		revenueRoutes.GET("/category-report", revenueHandler.GetRevenueByCategoryReport)
		revenueRoutes.GET("/projections", revenueHandler.GetRevenueProjections)
		revenueRoutes.GET("/report", revenueHandler.GenerateRevenueReport)
		revenueRoutes.GET("/time-series", revenueHandler.GetRevenueTimeSeries)
	}

	// Payment routes
	paymentRoutes := api.Group("/payments")
	{
		paymentRoutes.POST("", paymentHandler.InitiatePayment)
		paymentRoutes.GET("", paymentHandler.ListPayments)
		paymentRoutes.GET("/:id", paymentHandler.GetPayment)
		paymentRoutes.POST("/:id/refund", paymentHandler.RefundPayment)
		paymentRoutes.GET("/stats", paymentHandler.GetPaymentStats)
		paymentRoutes.GET("/method-analytics", paymentHandler.GetPaymentMethodAnalytics)
	}

	// Webhook routes (no auth)
	webhookRoutes := router.Group("/api/v1/payments/webhooks")
	{
		webhookRoutes.POST("/:provider", paymentHandler.HandleWebhook)
	}

	// Reporting routes
	reportingRoutes := api.Group("/reporting")
	{
		reportingRoutes.GET("/financial-summary", reportingHandler.GetFinancialSummary)
		reportingRoutes.GET("/financial-report", reportingHandler.GenerateFinancialReport)
		reportingRoutes.GET("/agent-performance", reportingHandler.GetAgentPerformanceRanking)
		reportingRoutes.GET("/anomalies", reportingHandler.DetectAnomalies)
		reportingRoutes.GET("/transaction-stats", reportingHandler.GetTransactionStats)
		reportingRoutes.GET("/commission-stats", reportingHandler.GetCommissionStats)
	}

	return &TestSetup{
		router:             router,
		invoiceService:     invoiceService,
		revenueService:     revenueService,
		paymentService:     paymentService,
		trackingService:    trackingService,
		transactionService: transactionService,
		commissionService:  commissionService,
		invoiceRepo:        invoiceRepo,
		revenueRepo:        revenueRepo,
		paymentRepo:        paymentRepo,
		transactionRepo:    transactionRepo,
		commissionRepo:     commissionRepo,
		invoiceWriter:      invoiceWriter,
		tenantID:           tenantID,
		userID:             userID,
		testInvoiceID:      testInvoiceID,
	}
}

// seedTenantAndActor inserts the minimal tenant.organizations + identity.users
// rows the pgx invoice-write path depends on for FK resolution. Idempotent
// (ON CONFLICT DO NOTHING), run under the superuser pool (RLS bypassed).
func seedTenantAndActor(t *testing.T, tenantID, userID sharedDomain.ID) {
	t.Helper()
	ctx := context.Background()
	tid := tenantID.String()
	_, err := sharedOutboxPool.Exec(ctx, `
		INSERT INTO tenant.organizations
			(id, tenant_id, name, slug, agency_type, status,
			 subscription, onboarding_state, company_info,
			 billing_info, payment_methods, localization, integrations,
			 created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $1::uuid, $2, $3, 'independent_agency', 'active',
			 '{}'::jsonb,'{}'::jsonb,'{}'::jsonb,
			 '{}'::jsonb,'[]'::jsonb,'{}'::jsonb,'[]'::jsonb,
			 $1::uuid, $1::uuid, NOW(), NOW())
		ON CONFLICT (id) DO NOTHING`,
		tid, "Test Org "+tid, "org-"+tid)
	require.NoError(t, err, "seed tenant.organizations")
	_, err = sharedOutboxPool.Exec(ctx, `
		INSERT INTO identity.users
			(id, tenant_id, email, password_hash, first_name, last_name, status)
		VALUES ($1::uuid, $2::uuid, $3, 'test-hash', 'Test', 'Actor', 'active')
		ON CONFLICT (id) DO NOTHING`,
		userID.String(), tid, "actor-"+userID.String()+"@test.local")
	require.NoError(t, err, "seed identity.users")
}

// seedInvoice persists the given invoice into the real testcontainer DB through
// the pgx write path, so invoice WRITE handler tests (mark-paid / cancel / send /
// patch) have a row for the service's pgx UPDATE to hit. The mock invoiceRepo
// still backs the service's GetByID precondition read, so write tests seed BOTH
// (mock for the read, real DB for the update). Tenant scoping comes from the
// invoice's TenantID (CreateInvoice opens its own InTenantTx).
func (ts *TestSetup) seedInvoice(t *testing.T, invoice *domain.Invoice) {
	t.Helper()
	require.NotNil(t, ts.invoiceWriter, "invoiceWriter not wired")
	// CreateTestInvoice stamps a random createdBy; rewrite the invoice's and its
	// line items' created_by to the seeded actor so the FK
	// (invoice_items.created_by -> identity.users) resolves.
	invoice.CreatedBy = ts.userID
	invoice.UpdatedBy = ts.userID
	for i := range invoice.Items {
		invoice.Items[i].CreatedBy = ts.userID
		invoice.Items[i].UpdatedBy = ts.userID
	}
	require.NoError(t, ts.invoiceWriter.CreateInvoice(context.Background(), invoice))
}

// MakeRequest performs an HTTP request against the test router and returns the
// response recorder.
func (ts *TestSetup) MakeRequest(t *testing.T, method, path string, body interface{}) *httptest.ResponseRecorder {
	var reqBody bytes.Buffer
	if body != nil {
		err := json.NewEncoder(&reqBody).Encode(body)
		require.NoError(t, err)
	}

	req, err := http.NewRequest(method, path, &reqBody)
	require.NoError(t, err)

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	recorder := httptest.NewRecorder()
	ts.router.ServeHTTP(recorder, req)

	return recorder
}
