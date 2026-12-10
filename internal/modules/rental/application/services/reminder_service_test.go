package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	
	"maagi/internal/modules/rental/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// TestTimeProvider for controlled time in tests
type TestTimeProvider struct {
	fixedTime time.Time
}

func NewTestTimeProvider(fixedTime time.Time) *TestTimeProvider {
	return &TestTimeProvider{fixedTime: fixedTime}
}

func (p *TestTimeProvider) Now() time.Time {
	return p.fixedTime
}

// ReminderServiceTestSuite tests the reminder service
type ReminderServiceTestSuite struct {
	suite.Suite
	ctx                 context.Context
	service             *ReminderService
	leaseRepo           *MockLeaseRepository
	renterRepo          *MockRenterProfileRepository
	tenantRepo          *MockTenantRepository
	notificationService *MockNotificationService
	emailService        *MockEmailService
	eventBus            *MockEventBus
	logger              *MockLogger
	config              ReminderConfig
	
	testTenantID  sharedDomain.ID
	testUserID    sharedDomain.ID
	testLeaseID   sharedDomain.ID
	testPaymentID sharedDomain.ID
}

func (suite *ReminderServiceTestSuite) SetupSuite() {
	suite.ctx = context.Background()
	suite.testTenantID = sharedDomain.NewID()
	suite.testUserID = sharedDomain.NewID()
	suite.testLeaseID = sharedDomain.NewID()
	suite.testPaymentID = sharedDomain.NewID()
	
	suite.config = ReminderConfig{
		RentDueReminderDays:       []int{7, 3, 1},
		LeaseExpiryReminderDays:   []int{60, 30, 14, 7},
		OverdueReminderIntervalDays: 3,
		EnableEmailReminders:      true,
		EnableSMSReminders:        false,
		EnablePushNotifications:   false,
		DefaultTimezone:           "UTC",
		ReminderSendTime:          "09:00",
	}
}

func (suite *ReminderServiceTestSuite) SetupTest() {
	suite.leaseRepo = new(MockLeaseRepository)
	suite.renterRepo = new(MockRenterProfileRepository)
	suite.tenantRepo = new(MockTenantRepository)
	suite.notificationService = new(MockNotificationService)
	suite.emailService = new(MockEmailService)
	suite.eventBus = new(MockEventBus)
	suite.logger = new(MockLogger)
	
	// Create test time provider with fixed time
	baseTime := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	timeProvider := NewTestTimeProvider(baseTime)
	
	suite.service = NewReminderServiceWithTimeProvider(
		suite.leaseRepo,
		suite.renterRepo,
		suite.tenantRepo,
		suite.notificationService,
		suite.emailService,
		suite.eventBus,
		suite.logger,
		timeProvider,
		suite.config,
	)
	
	// Setup logger expectations
	suite.logger.On("Info", mock.Anything, mock.Anything).Maybe()
	suite.logger.On("Error", mock.Anything, mock.Anything).Maybe()
	suite.logger.On("Warn", mock.Anything, mock.Anything).Maybe()
	suite.logger.On("Debug", mock.Anything, mock.Anything).Maybe()

	// Default tenant language lookup — returns a tenant with "en" as primary language.
	// Individual tests may override this expectation.
	suite.tenantRepo.On("FindByID", mock.Anything, mock.Anything).
		Return(&tenantDomain.Tenant{Localization: tenantDomain.Localization{PrimaryLanguage: "en"}}, nil).Maybe()
}

func (suite *ReminderServiceTestSuite) TestProcessLeaseExpiryReminders() {
	// Create test data - lease expiring in 30 days using constructors
	baseTime := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	startDate := baseTime.AddDate(-1, 0, 0)  // Started 1 year ago
	endDate := baseTime.AddDate(0, 0, 30)    // Expires in 30 days from baseTime
	renterID := suite.testUserID
	testLease, err := domain.NewLease(
		context.Background(),
		sharedDomain.NewID(),              // propertyID
		&renterID,                         // tenantUserID (as pointer)
		suite.testTenantID,                // tenantID
		suite.testUserID,                  // createdBy
		sharedDomain.Money{Amount: 500000, Currency: "XOF"}, // monthlyRent
		sharedDomain.Money{Amount: 1000000, Currency: "XOF"}, // securityDeposit
		startDate,                         // startDate
		endDate,                           // endDate (Expiring in 30 days from baseTime)
		&domain.LeaseTerms{
			PaymentDay:   1,
			MaxOccupants: 2,
			Renewable:    true,
		},
		nil,
		nil,
	)
	suite.Require().NoError(err)
	suite.Require().NotNil(testLease)
	testLease.ID = suite.testLeaseID
	testLease.Status = domain.LeaseStatusActive
	
	testTenant, err := domain.NewRenterProfile(
		suite.testUserID,     // tenantUserID
		"John",               // firstName
		"Doe",                // lastName
		"john.doe@example.com", // email
		"+221771234567",      // phoneNumber
		suite.testTenantID,   // tenantID
		suite.testUserID,     // createdBy
	)
	
	suite.Run("Should send lease expiry reminder for lease expiring in 30 days", func() {
		// Setup expectations
		suite.leaseRepo.On("FindActiveLeases", suite.ctx, suite.testTenantID).
			Return([]*domain.Lease{testLease}, nil)

		// The reminder service calls GetByIDWithTenant using lease.RenterID
		suite.renterRepo.On("GetByIDWithTenant", suite.ctx, *testLease.RenterID, suite.testTenantID).
			Return(testTenant, nil)

		suite.emailService.On("SendEmail", suite.ctx, []string{testTenant.Email}, mock.AnythingOfType("string"), mock.AnythingOfType("string")).
			Return(nil)

		suite.notificationService.On("SendNotification", suite.ctx, mock.AnythingOfType("domain.Notification")).
			Return(nil)

		// For this test, we'll create a wrapper to handle the active leases
		// In production, this would be handled by the repository

		// Execute
		err := suite.service.ProcessLeaseExpiryReminders(suite.ctx, suite.testTenantID)

		// Assert
		assert.NoError(suite.T(), err)
		suite.emailService.AssertCalled(suite.T(), "SendEmail", suite.ctx, []string{testTenant.Email}, mock.AnythingOfType("string"), mock.AnythingOfType("string"))
		suite.notificationService.AssertCalled(suite.T(), "SendNotification", suite.ctx, mock.AnythingOfType("domain.Notification"))
	})
}

func (suite *ReminderServiceTestSuite) TestSendCustomReminder() {
	testTenant, err := domain.NewRenterProfile(
		suite.testUserID,     // tenantUserID
		"John",               // firstName
		"Doe",                // lastName
		"john.doe@example.com", // email
		"+221771234567",      // phoneNumber
		suite.testTenantID,   // tenantID
		suite.testUserID,     // createdBy
	)
	suite.Require().NoError(err)
	suite.Require().NotNil(testTenant)
	testTenant.ID = suite.testTenantID
	
	suite.Run("Should send custom reminder successfully", func() {
		// Setup expectations
		suite.renterRepo.On("GetByID", suite.ctx, suite.testTenantID).
			Return(testTenant, nil)
		
		suite.notificationService.On("SendNotification", suite.ctx, mock.AnythingOfType("domain.Notification")).
			Return(nil)
		
		// Execute
		err := suite.service.SendCustomReminder(
			suite.ctx,
			suite.testTenantID,
			"Important Notice",
			"Please update your payment information",
		)
		
		// Assert
		assert.NoError(suite.T(), err)
		suite.notificationService.AssertCalled(suite.T(), "SendNotification", suite.ctx, mock.AnythingOfType("domain.Notification"))
	})
}

// ─────────────────────────────────────────────────────────────────────
// Single-payment public helpers — backing surface for the Temporal
// workflow activities (PaymentCycleWorkflow + StatementWorkflow).
// ─────────────────────────────────────────────────────────────────────

func (suite *ReminderServiceTestSuite) buildLeaseAndPayment(dueDateDelta time.Duration) (*domain.Lease, *domain.RentPayment) {
	renterID := suite.testUserID
	lease, err := domain.NewLease(
		context.Background(),
		sharedDomain.NewID(),
		&renterID,
		suite.testTenantID,
		suite.testUserID,
		sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		sharedDomain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(0, 0, -10),
		time.Now().AddDate(1, 0, 0),
		&domain.LeaseTerms{PaymentDay: 1, MaxOccupants: 2},
		nil, nil,
	)
	suite.Require().NoError(err)
	lease.ID = suite.testLeaseID
	lease.Status = domain.LeaseStatusActive

	payment, err := domain.NewRentPayment(
		suite.testLeaseID,
		sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		time.Now().Add(dueDateDelta),
		suite.testTenantID,
		suite.testUserID,
	)
	suite.Require().NoError(err)
	payment.ID = suite.testPaymentID
	return lease, payment
}

// fakeDueInvoices is a DueInvoicesReader stub for invoice-mode reminder tests.
type fakeDueInvoices struct {
	upcoming []InvoiceReminderRow
	overdue  []InvoiceReminderRow
}

func (f *fakeDueInvoices) UpcomingDueInvoices(_ context.Context, _, _ sharedDomain.ID, _ time.Time) ([]InvoiceReminderRow, error) {
	return f.upcoming, nil
}
func (f *fakeDueInvoices) OverdueInvoices(_ context.Context, _ sharedDomain.ID, _ time.Time) ([]InvoiceReminderRow, error) {
	return f.overdue, nil
}

// Rent-due reminders are driven by the lease's upcoming invoices.
func (suite *ReminderServiceTestSuite) TestProcessRentDueReminders_FromInvoices() {
	renterID := suite.testUserID
	lease, err := domain.NewLease(context.Background(), sharedDomain.NewID(), &renterID,
		suite.testTenantID, suite.testUserID,
		sharedDomain.Money{Amount: 500000, Currency: "XOF"}, sharedDomain.Money{Amount: 0, Currency: "XOF"},
		time.Now().AddDate(0, 0, 1), time.Now().AddDate(1, 0, 0),
		&domain.LeaseTerms{PaymentDay: 1, MaxOccupants: 2}, nil, nil)
	suite.Require().NoError(err)
	lease.ID = suite.testLeaseID
	lease.Status = domain.LeaseStatusActive
	lease.BillingMode = domain.BillingModeInvoice

	baseTime := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	renter, _ := domain.NewRenterProfile(suite.testUserID, "Jane", "Doe", "jane@example.com",
		"+221771234567", suite.testTenantID, suite.testUserID)

	// Invoice due in 7 days (matches a configured reminder day).
	suite.service.WithDueInvoicesReader(&fakeDueInvoices{
		upcoming: []InvoiceReminderRow{{
			InvoiceID: sharedDomain.NewID(), LeaseID: suite.testLeaseID,
			DueDate: baseTime.AddDate(0, 0, 7), Amount: sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		}},
	})

	suite.leaseRepo.On("FindActiveLeases", suite.ctx, suite.testTenantID).Return([]*domain.Lease{lease}, nil)
	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, *lease.RenterID, suite.testTenantID).Return(renter, nil)
	suite.emailService.On("SendEmail", suite.ctx, []string{renter.Email}, mock.AnythingOfType("string"), mock.AnythingOfType("string")).Return(nil)
	suite.notificationService.On("SendNotification", suite.ctx, mock.AnythingOfType("domain.Notification")).Return(nil)

	err = suite.service.ProcessRentDueReminders(suite.ctx, suite.testTenantID)
	assert.NoError(suite.T(), err)
	suite.emailService.AssertCalled(suite.T(), "SendEmail", suite.ctx, []string{renter.Email}, mock.AnythingOfType("string"), mock.AnythingOfType("string"))
}

// Overdue reminders are driven by the tenant's overdue invoices, every
// OverdueReminderIntervalDays days.
func (suite *ReminderServiceTestSuite) TestProcessOverdueReminders_FromInvoices() {
	renterID := suite.testUserID
	lease, err := domain.NewLease(context.Background(), sharedDomain.NewID(), &renterID,
		suite.testTenantID, suite.testUserID,
		sharedDomain.Money{Amount: 500000, Currency: "XOF"}, sharedDomain.Money{Amount: 0, Currency: "XOF"},
		time.Now().AddDate(0, 0, 1), time.Now().AddDate(1, 0, 0),
		&domain.LeaseTerms{PaymentDay: 1, MaxOccupants: 2}, nil, nil)
	suite.Require().NoError(err)
	lease.ID = suite.testLeaseID
	lease.Status = domain.LeaseStatusActive
	renter, _ := domain.NewRenterProfile(suite.testUserID, "Jane", "Doe", "jane@example.com",
		"+221771234567", suite.testTenantID, suite.testUserID)

	suite.service.WithDueInvoicesReader(&fakeDueInvoices{
		overdue: []InvoiceReminderRow{{
			InvoiceID: sharedDomain.NewID(), LeaseID: suite.testLeaseID,
			DueDate: time.Now().AddDate(0, 0, -3), Amount: sharedDomain.Money{Amount: 500000, Currency: "XOF"},
		}},
	})
	suite.leaseRepo.On("GetByID", suite.ctx, suite.testLeaseID).Return(lease, nil)
	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, *lease.RenterID, suite.testTenantID).Return(renter, nil)
	suite.emailService.On("SendEmail", suite.ctx, []string{renter.Email}, mock.AnythingOfType("string"), mock.AnythingOfType("string")).Return(nil)
	suite.notificationService.On("SendNotification", suite.ctx, mock.AnythingOfType("domain.Notification")).Return(nil)

	err = suite.service.ProcessOverdueReminders(suite.ctx, suite.testTenantID)
	assert.NoError(suite.T(), err)
	suite.emailService.AssertCalled(suite.T(), "SendEmail", suite.ctx, []string{renter.Email}, mock.AnythingOfType("string"), mock.AnythingOfType("string"))
}

// Without their invoice source, reminder runs fail rather than send nothing.
func (suite *ReminderServiceTestSuite) TestProcessReminders_NoInvoiceReader() {
	assert.Error(suite.T(), suite.service.ProcessRentDueReminders(suite.ctx, suite.testTenantID))
	assert.Error(suite.T(), suite.service.ProcessOverdueReminders(suite.ctx, suite.testTenantID))
}

func TestReminderServiceTestSuite(t *testing.T) {
	suite.Run(t, new(ReminderServiceTestSuite))
}

// Additional mock implementations for reminder service are in test_mocks.go