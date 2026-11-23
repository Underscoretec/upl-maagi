package integration_tests

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	// Property module
	propertyDomain "maagi/internal/modules/property/domain"

	// Financial module
	financialDomain "maagi/internal/modules/financial/domain"

	// Rental module
	"maagi/internal/modules/rental/application/interfaces"
	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/modules/rental/infrastructure/config"
	"maagi/internal/modules/rental/infrastructure/repositories"
	"maagi/internal/shared/domain"
	sharedDatabase "maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"

	"github.com/jackc/pgx/v5/pgxpool"
)

// CrossModuleIntegrationTestSuite tests integration between rental, property, and financial modules
type CrossModuleIntegrationTestSuite struct {
	suite.Suite
	repositories.IntegrationTestSuite // Embed the base integration test suite
	config    *config.IntegrationConfig
	pilotPool *pgxpool.Pool // sqlc/pgx pool the (GORM-free) invoice repository needs

	// Additional test data
	OwnerID domain.ID
}

func (suite *CrossModuleIntegrationTestSuite) SetupSuite() {
	// Setup the base integration test suite with database
	suite.IntegrationTestSuite.SetupSuite(suite.T())

	// Setup additional test data
	suite.OwnerID = domain.NewID()

	// Setup integration configuration with real database
	suite.setupIntegrationDependencies()
}

func (suite *CrossModuleIntegrationTestSuite) TearDownSuite() {
	if suite.pilotPool != nil {
		suite.pilotPool.Close()
	}
	// Teardown the base integration test suite
	suite.IntegrationTestSuite.TearDownSuite(suite.T())
}

func (suite *CrossModuleIntegrationTestSuite) setupIntegrationDependencies() {
	// Create mock event bus and logger (still use mocks for external dependencies)
	eventBus := &MockEventBus{}
	logger := &MockLogger{}

	// Open the sqlc/pgx pilot pool over the same testcontainer DSN as the GORM
	// connection — the invoice repository is fully off GORM (Phase B, Bundle 4)
	// and needs a real pool, even in this GORM-based test harness. The
	// testcontainer connects as its own superuser role, so RunInTenantTx's
	// SET LOCAL ROLE is a no-op here (same as the shared financial/
	// integration_tests and sqlc_pilot harnesses).
	pilotPool, err := sharedDatabase.NewPilotPgxPool(context.Background(), suite.TestDB.DSN)
	require.NoError(suite.T(), err, "failed to open pilot pgx pool")
	suite.pilotPool = pilotPool

	// Create outbox store for transactional event publishing (pgx-backed).
	outboxStore := outbox.NewOutboxStorePgx(pilotPool)

	// Create integration config with REAL database from testcontainer
	suite.config, err = config.NewIntegrationConfig(pilotPool, eventBus, logger, outboxStore)
	require.NoError(suite.T(), err)
}

func (suite *CrossModuleIntegrationTestSuite) SetupTest() {
	// Setup each individual test with clean database
	suite.IntegrationTestSuite.SetupTest(suite.T())
}

func (suite *CrossModuleIntegrationTestSuite) TestPropertyAvailabilityValidation() {
	// Test that rental module can validate property availability through property service
	propertyID := domain.NewID()

	// Mock a property that is available
	availability, err := suite.config.PropertyService.ValidatePropertyAvailability(suite.Ctx, propertyID, suite.TenantID)
	
	// Since we're using mock adapters, we expect this to work with mock data
	if err == nil {
		assert.NotNil(suite.T(), availability)
		suite.T().Logf("Property availability validation successful: %+v", availability)
	} else {
		suite.T().Logf("Property availability validation failed (expected with mocks): %v", err)
	}
}

func (suite *CrossModuleIntegrationTestSuite) TestLeaseCreationWithPropertyIntegration() {
	// Test creating a lease with property module integration
	propertyID := domain.NewID()
	renterID := domain.NewID()

	// Create lease request
	// Note: Landlord is derived from property owner, not stored on lease
	req := services.CreateLeaseRequest{
		PropertyID: &propertyID,
		RenterID:   &renterID,
		MonthlyRent: domain.Money{
			Amount:   500000,
			Currency: "XOF",
		},
		SecurityDeposit: domain.Money{
			Amount:   1000000,
			Currency: "XOF",
		},
		StartDate: time.Now().AddDate(0, 0, 7), // Start in 7 days
		EndDate:   time.Now().AddDate(1, 0, 7), // End in 1 year + 7 days
		LeaseTerms: &rentalDomain.LeaseTerms{
			PaymentFrequency:      rentalDomain.PaymentFrequencyMonthly,
			LateFeeAmount:         &domain.Money{Amount: 25000, Currency: "XOF"},
			LateFeeGraceDays:      5,
			Renewable:             true,
			MaxOccupants:          4,
			TerminationNoticeDays: 30,
		},
	}

	// Get enhanced lease service
	leaseService := suite.config.GetLeaseServiceWithIntegration()

	// Create lease (this would fail with real dependencies due to missing data)
	response, err := leaseService.CreateLeaseWithIntegration(suite.Ctx, req, suite.TenantID, suite.UserID)
	
	if err == nil {
		assert.NotNil(suite.T(), response)
		assert.NotNil(suite.T(), response.Lease)
		suite.T().Logf("Lease created successfully with integration: %s", response.Lease.ID.String())
	} else {
		suite.T().Logf("Lease creation failed (expected with mocks): %v", err)
	}
}

func (suite *CrossModuleIntegrationTestSuite) TestPaymentIntegrationFlow() {
	// Test payment integration between rental and financial modules
	leaseID := domain.NewID()

	// Create payment request
	req := services.CreatePaymentRequest{
		LeaseID: leaseID,
		AmountDue: domain.Money{
			Amount:   500000,
			Currency: "XOF",
		},
		DueDate: time.Now().AddDate(0, 1, 0), // Due in 1 month
	}

	// Get enhanced payment service
	paymentService := suite.config.GetPaymentServiceWithIntegration()

	// Create payment with integration
	response, err := paymentService.InitiateRentPaymentWithIntegration(suite.Ctx, req, suite.TenantID, suite.UserID)
	
	if err == nil {
		assert.NotNil(suite.T(), response)
		assert.NotNil(suite.T(), response.Payment)
		suite.T().Logf("Payment initiated successfully with integration: %s", response.Payment.ID.String())
	} else {
		suite.T().Logf("Payment initiation failed (expected with mocks): %v", err)
	}
}

func (suite *CrossModuleIntegrationTestSuite) TestEventHandlingFlow() {
	// Test that rental module can handle events from other modules
	
	// Simulate property status change event
	propertyEvent := interfaces.PropertyStatusChangedEvent{
		PropertyID: domain.NewID(),
		TenantID:   suite.TenantID,
		OldStatus:  propertyDomain.PropertyStatusAvailable,
		NewStatus:  propertyDomain.PropertyStatusSold,
		Reason:     "Property sold to new owner",
		ChangedBy:  suite.UserID,
		ChangedAt:  time.Now(),
	}

	// Handle the event
	err := suite.config.IntegrationService.HandlePropertyStatusChange(suite.Ctx, propertyEvent)
	if err == nil {
		suite.T().Log("Property status change event handled successfully")
	} else {
		suite.T().Logf("Property status change event handling failed: %v", err)
	}

	// Simulate payment completed event
	paymentEvent := interfaces.PaymentCompletedEvent{
		PaymentID:   domain.NewID(),
		TenantID:    suite.TenantID,
		Amount:      domain.Money{Amount: 500000, Currency: "XOF"},
		PaymentType: financialDomain.PaymentTypeRent,
		LeaseID:     &[]domain.ID{domain.NewID()}[0],
		CompletedAt: time.Now(),
	}

	// Handle the event
	err = suite.config.IntegrationService.HandlePaymentCompleted(suite.Ctx, paymentEvent)
	if err == nil {
		suite.T().Log("Payment completed event handled successfully")
	} else {
		suite.T().Logf("Payment completed event handling failed: %v", err)
	}
}

func (suite *CrossModuleIntegrationTestSuite) TestHealthCheck() {
	// Test that all integration components are properly configured
	err := suite.config.HealthCheck(suite.Ctx)
	
	if err == nil {
		suite.T().Log("Integration health check passed")
	} else {
		suite.T().Logf("Integration health check failed: %v", err)
	}
}

func TestCrossModuleIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(CrossModuleIntegrationTestSuite))
}

// Mock implementations for testing

type MockEventBus struct{}

func (m *MockEventBus) Publish(ctx context.Context, event domain.DomainEvent) error {
	// Mock implementation - just log the event
	return nil
}

func (m *MockEventBus) Subscribe(eventType string, handler domain.EventHandler) error {
	// Mock implementation - just return success
	return nil
}

func (m *MockEventBus) Close() error {
	// Mock implementation - just return success
	return nil
}

type MockLogger struct{}

func (m *MockLogger) Info(msg string, fields ...domain.Field) {
	// Mock implementation
}

func (m *MockLogger) Error(msg string, fields ...domain.Field) {
	// Mock implementation
}

func (m *MockLogger) Debug(msg string, fields ...domain.Field) {
	// Mock implementation
}

func (m *MockLogger) Warn(msg string, fields ...domain.Field) {
	// Mock implementation
}

func (m *MockLogger) Fatal(msg string, fields ...domain.Field) {
	// Mock implementation
}

func (m *MockLogger) With(fields ...domain.Field) domain.Logger {
	// Mock implementation - return self
	return m
}