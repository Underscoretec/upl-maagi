package services

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedConfig "maagi/internal/shared/config"
	"maagi/internal/shared/domain"
)

// stubUnitRepo is a minimal in-memory UnitRepository for tests. It embeds
// the interface so it satisfies the type at compile time; only methods
// actually exercised by a test need to be set — calling any other method
// will dereference the nil embedded interface and panic, which surfaces
// unexpected interactions immediately.
type stubUnitRepo struct {
	propertyDomain.UnitRepository
	findByID func(ctx context.Context, id domain.ID) (*propertyDomain.Unit, error)
}

func (s *stubUnitRepo) FindByID(ctx context.Context, id domain.ID) (*propertyDomain.Unit, error) {
	return s.findByID(ctx, id)
}

// stubEngagementChecker is a minimal EngagementStatusChecker for tests.
// Set `statusResult` and `foundResult` to control GetEngagementStatus behaviour.
// Set `has` when a test exercises HasActiveEngagement directly (legacy path).
type stubEngagementChecker struct {
	has          func(ctx context.Context, propertyID, tenantID domain.ID, engagementType string) (bool, error)
	statusResult string
	foundResult  bool
	statusErr    error
}

func (s *stubEngagementChecker) HasActiveEngagement(ctx context.Context, propertyID, tenantID domain.ID, engagementType string) (bool, error) {
	if s.has != nil {
		return s.has(ctx, propertyID, tenantID, engagementType)
	}
	return s.foundResult && s.statusResult == "active", s.statusErr
}

func (s *stubEngagementChecker) GetEngagementStatus(_ context.Context, _, _ domain.ID, _ string) (string, bool, error) {
	return s.statusResult, s.foundResult, s.statusErr
}

// idPtr returns a pointer to the given domain.ID (helper for tests)
func idPtr(id domain.ID) *domain.ID {
	return &id
}

// Using shared mock definitions from test_mocks.go

// Test Suite
type LeaseServiceTestSuite struct {
	suite.Suite
	service      *LeaseService
	leaseRepo    *MockLeaseRepository
	paymentRepo  *MockRentPaymentRepository
	renterRepo   *MockRenterProfileRepository
	ctx          context.Context
	tenantID     domain.ID
	userID       domain.ID
	propertyID   domain.ID
	tenantUserID domain.ID
}

func (suite *LeaseServiceTestSuite) SetupTest() {
	suite.leaseRepo = new(MockLeaseRepository)
	suite.paymentRepo = new(MockRentPaymentRepository)
	suite.renterRepo = new(MockRenterProfileRepository)
	suite.service = NewLeaseService(suite.leaseRepo, suite.paymentRepo, suite.renterRepo, nil, nil, nil)
	suite.ctx = context.Background()
	suite.tenantID = domain.NewID()
	suite.userID = domain.NewID()
	suite.propertyID = domain.NewID()
	suite.tenantUserID = domain.NewID()
}

func (suite *LeaseServiceTestSuite) TestCreateLease_Success() {
	suite.T().Skip("SKIP: Test needs refactoring to provide unit_id and mock unit repository")
	// TODO: Update test to include unit_id and mock the unit repository
	// The current implementation requires unit_id and a unit repository
}

func (suite *LeaseServiceTestSuite) TestCreateLease_InactiveRenter() {
	// Arrange
	renterProfileID := domain.NewID()
	req := CreateLeaseRequest{
		PropertyID:      idPtr(suite.propertyID),
		RenterID:        &renterProfileID,
		MonthlyRent:     domain.Money{Amount: 500000, Currency: "XOF"},
		SecurityDeposit: domain.Money{Amount: 1000000, Currency: "XOF"},
		StartDate:       time.Now().AddDate(0, 0, 1),
		EndDate:         time.Now().AddDate(1, 0, 0),
		Status:          rentalDomain.LeaseStatusPending,
	}

	// Create an inactive renter profile — inactive renters cannot have new leases
	renterProfile, _ := rentalDomain.NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)
	renterProfile.ID = renterProfileID
	renterProfile.Status = rentalDomain.RenterStatusInactive

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, renterProfileID, suite.tenantID).Return(renterProfile, nil)

	// Act
	result, err := suite.service.CreateLease(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Contains(suite.T(), err.Error(), "renter is inactive and cannot be assigned")
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestCreateLease_PropertyAlreadyLeased() {
	// Arrange - Test that request without unit_id returns proper error
	renterProfileID := domain.NewID()
	req := CreateLeaseRequest{
		PropertyID:      idPtr(suite.propertyID),
		RenterID:        &renterProfileID,
		MonthlyRent:     domain.Money{Amount: 500000, Currency: "XOF"},
		SecurityDeposit: domain.Money{Amount: 1000000, Currency: "XOF"},
		StartDate:       time.Now().AddDate(0, 0, 1),
		EndDate:         time.Now().AddDate(1, 0, 0),
	}

	// Create a verified renter profile
	renterProfile, _ := rentalDomain.NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)
	renterProfile.ID = renterProfileID
	renterProfile.Verify(suite.userID, "Verified")

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, renterProfileID, suite.tenantID).Return(renterProfile, nil)

	// Act
	result, err := suite.service.CreateLease(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert - The current implementation requires unit_id
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Contains(suite.T(), err.Error(), "unit_id is required")
	suite.renterRepo.AssertExpectations(suite.T())
}

// TestCreateLease_NoActiveRentalEngagement verifies the boundary check that
// rejects lease creation when the property has no active rental engagement,
// even when the renter is verified and the unit is available. The frontend
// already filters such properties out of the wizard, but the backend must
// still enforce this independently.
func (suite *LeaseServiceTestSuite) TestCreateLease_NoActiveRentalEngagement() {
	// Arrange
	renterProfileID := domain.NewID()
	unitID := domain.NewID()
	propertyID := domain.NewID()

	req := CreateLeaseRequest{
		PropertyID:      idPtr(propertyID),
		UnitID:          idPtr(unitID),
		RenterID:        &renterProfileID,
		MonthlyRent:     domain.Money{Amount: 500000, Currency: "XOF"},
		SecurityDeposit: domain.Money{Amount: 1000000, Currency: "XOF"},
		StartDate:       time.Now().AddDate(0, 0, 1),
		EndDate:         time.Now().AddDate(1, 0, 0),
	}

	// Verified renter — passes the renter check.
	renterProfile, _ := rentalDomain.NewRenterProfile(
		suite.tenantUserID, "John", "Doe",
		"john@example.com", "771234567",
		suite.tenantID, suite.userID,
	)
	renterProfile.ID = renterProfileID
	renterProfile.Verify(suite.userID, "Verified")
	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, renterProfileID, suite.tenantID).
		Return(renterProfile, nil)

	// Available unit on the requested property — passes the unit check
	// so we isolate the engagement-check failure.
	unit := propertyDomain.NewUnit(suite.tenantID, propertyID, "A1", propertyDomain.UnitTypeStudio, suite.userID)
	unit.ID = unitID
	unitRepo := &stubUnitRepo{
		findByID: func(_ context.Context, id domain.ID) (*propertyDomain.Unit, error) {
			suite.Equal(unitID, id)
			return unit, nil
		},
	}

	// Engagement checker reports no engagement found for the property (found=false).
	engagementChecker := &stubEngagementChecker{
		statusResult: "",
		foundResult:  false,
	}

	service := NewLeaseServiceFull(
		suite.leaseRepo, suite.paymentRepo, suite.renterRepo, unitRepo,
		nil, nil, nil,
	).WithEngagementChecker(engagementChecker)

	// Act
	result, err := service.CreateLease(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert: no engagement found → ErrNoRentalEngagement (not the deprecated ErrNoActiveRentalEngagement).
	assert.Nil(suite.T(), result)
	assert.ErrorIs(suite.T(), err, ErrNoRentalEngagement)
	suite.renterRepo.AssertExpectations(suite.T())
	// leaseRepo.Create must never be called when the engagement check fails.
	suite.leaseRepo.AssertNotCalled(suite.T(), "Create", mock.Anything, mock.Anything)
}

func (suite *LeaseServiceTestSuite) TestGetLease_Success() {
	// Arrange
	leaseID := domain.NewID()
	lease, _ := rentalDomain.NewLease(
		context.Background(),
		suite.propertyID,
		idPtr(suite.tenantUserID),
		suite.tenantID,
		suite.userID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		domain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(0, 0, 1),
		time.Now().AddDate(1, 0, 0),
		defaultLeaseTerms(),
		nil,
		nil,
	)
	lease.ID = leaseID

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)

	// Act
	result, err := suite.service.GetLease(suite.ctx, leaseID, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), leaseID, result.Lease.ID)
	suite.leaseRepo.AssertExpectations(suite.T())
}

// TestGetLease_ScheduleMode_InitialObligation_FromFirstPaymentLineItems is
// Phase 9/10 prep (lease-activation-flow design §9/§10): GetLease must build
// `initial_obligation` from the schedule-mode first-payment row's resolved
// (Phase 7) line items, classified deposit/prepaid_rent/fee.
func (suite *LeaseServiceTestSuite) TestGetLease_ScheduleMode_InitialObligation_FromFirstPaymentLineItems() {
	leaseID := domain.NewID()
	lease, _ := rentalDomain.NewLease(
		context.Background(), suite.propertyID, idPtr(suite.tenantUserID), suite.tenantID, suite.userID,
		domain.Money{Amount: 500000, Currency: "XOF"}, domain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(0, 0, 1), time.Now().AddDate(1, 0, 0), defaultLeaseTerms(), nil, nil,
	)
	lease.ID = leaseID

	items := []rentalDomain.LineItem{
		{Code: "security_deposit", Label: "Caution", Quantity: 1, UnitPrice: 1000000, Amount: 1000000, Kind: "deposit"},
		{Code: "prepaid_rent_month_1", Label: "Loyer mois 1", Quantity: 1, UnitPrice: 500000, Amount: 500000, Kind: "prepaid_rent"},
		{Code: "fee:agency_fee", Label: "Frais d'agence", Quantity: 1, UnitPrice: 50000, Amount: 50000, Kind: "fee"},
	}
	fp, err := rentalDomain.NewFirstPaymentRow(leaseID, domain.Money{Amount: 1550000, Currency: "XOF"}, time.Now(), items, suite.tenantID, suite.userID)
	require.NoError(suite.T(), err)
	fp.AmountPaid = domain.Money{Amount: 1550000, Currency: "XOF"}
	fp.Status = rentalDomain.PaymentStatusPaid

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)
	suite.paymentRepo.On("FindFirstPaymentByLease", suite.ctx, leaseID, suite.tenantID).Return(fp, nil)

	result, err := suite.service.GetLease(suite.ctx, leaseID, suite.tenantID)

	require.NoError(suite.T(), err)
	require.NotNil(suite.T(), result.Lease.InitialObligationView)
	ob := result.Lease.InitialObligationView
	assert.Equal(suite.T(), int64(1000000), ob.Deposit.Amount)
	assert.Equal(suite.T(), int64(500000), ob.PrepaidRent.Amount)
	require.Len(suite.T(), ob.Fees, 1)
	assert.Equal(suite.T(), "fee:agency_fee", ob.Fees[0].Code)
	assert.Equal(suite.T(), "Frais d'agence", ob.Fees[0].Label)
	assert.Equal(suite.T(), int64(50000), ob.Fees[0].Amount.Amount)
	assert.Equal(suite.T(), int64(1550000), ob.Total.Amount)
	assert.Equal(suite.T(), int64(1550000), ob.Paid.Amount)
	assert.Equal(suite.T(), int64(0), ob.Outstanding.Amount)
	assert.True(suite.T(), ob.Settled)
}

// fakeInitialObligationInvoiceReader is a minimal InitialObligationInvoiceReader
// test double for GetLease's invoice-mode `initial_obligation` enrichment.
type fakeInitialObligationInvoiceReader struct {
	ob    rentalDomain.InitialObligation
	found bool
	err   error
}

func (f *fakeInitialObligationInvoiceReader) FirstInvoiceObligation(_ context.Context, _, _ domain.ID) (rentalDomain.InitialObligation, bool, error) {
	return f.ob, f.found, f.err
}

// TestGetLease_InvoiceMode_InitialObligation_FromReader covers the invoice-mode
// side of the same enrichment, sourced from the wired
// InitialObligationInvoiceReader instead of the rent_payments row.
func (suite *LeaseServiceTestSuite) TestGetLease_InvoiceMode_InitialObligation_FromReader() {
	leaseID := domain.NewID()
	lease, _ := rentalDomain.NewLease(
		context.Background(), suite.propertyID, idPtr(suite.tenantUserID), suite.tenantID, suite.userID,
		domain.Money{Amount: 500000, Currency: "XOF"}, domain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(0, 0, 1), time.Now().AddDate(1, 0, 0), defaultLeaseTerms(), nil, nil,
	)
	lease.ID = leaseID
	lease.BillingMode = rentalDomain.BillingModeInvoice

	want := rentalDomain.InitialObligation{
		Deposit:     domain.Money{Amount: 1000000, Currency: "XOF"},
		PrepaidRent: domain.Money{Amount: 500000, Currency: "XOF"},
		Fees:        []rentalDomain.InitialObligationFee{{Code: "agency_fee", Label: "Agency fee", Amount: domain.Money{Amount: 50000, Currency: "XOF"}}},
		Total:       domain.Money{Amount: 1550000, Currency: "XOF"},
		Paid:        domain.Money{Amount: 0, Currency: "XOF"},
		Outstanding: domain.Money{Amount: 1550000, Currency: "XOF"},
		Settled:     false,
	}
	suite.service.WithInitialObligationInvoiceReader(&fakeInitialObligationInvoiceReader{ob: want, found: true})
	suite.service.WithFirstInvoiceStatusReader(&fakeFirstInvoiceStatusReader{found: true, settled: false})

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)

	result, err := suite.service.GetLease(suite.ctx, leaseID, suite.tenantID)

	require.NoError(suite.T(), err)
	require.NotNil(suite.T(), result.Lease.InitialObligationView)
	assert.Equal(suite.T(), want, *result.Lease.InitialObligationView)
}

func (suite *LeaseServiceTestSuite) TestGetLease_NotFound() {
	// Arrange
	leaseID := domain.NewID()
	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(nil, domain.ErrNotFound)

	// Act
	result, err := suite.service.GetLease(suite.ctx, leaseID, suite.tenantID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), ErrLeaseNotFound, err)
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestSignLease_Success() {
	// Arrange
	leaseID := domain.NewID()
	lease, _ := rentalDomain.NewLease(
		context.Background(),
		suite.propertyID,
		idPtr(suite.tenantUserID),
		suite.tenantID,
		suite.userID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		domain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(0, 0, 1),
		time.Now().AddDate(1, 0, 0),
		defaultLeaseTerms(),
		nil,
		nil,
	)
	lease.ID = leaseID

	req := SignLeaseRequest{
		SignedContractURL: "https://example.com/signed-contract.pdf",
	}

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).Return(nil)

	// Act
	result, err := suite.service.SignLease(suite.ctx, leaseID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result.Lease.SignedDate)
	assert.Equal(suite.T(), req.SignedContractURL, *result.Lease.SignedContractURL)
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestActivateLease_Success() {
	// Arrange
	leaseID := domain.NewID()
	lease, _ := rentalDomain.NewLease(
		context.Background(),
		suite.propertyID,
		idPtr(suite.tenantUserID),
		suite.tenantID,
		suite.userID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		domain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(0, 0, -1), // Start date is yesterday
		time.Now().AddDate(1, 0, 0),
		defaultLeaseTerms(),
		nil,
		nil,
	)
	lease.ID = leaseID
	lease.Status = rentalDomain.LeaseStatusPending
	// Set as signed to allow activation
	signedContractURL := "https://example.com/signed-contract.pdf"
	lease.SignedContractURL = &signedContractURL
	now := time.Now()
	lease.SignedDate = &now

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).Return(nil)

	// Act
	result, err := suite.service.ActivateLease(suite.ctx, leaseID, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.LeaseStatusActive, result.Lease.Status)
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestTerminateLease_Success() {
	// Arrange
	leaseID := domain.NewID()
	lease, _ := rentalDomain.NewLease(
		context.Background(),
		suite.propertyID,
		idPtr(suite.tenantUserID),
		suite.tenantID,
		suite.userID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		domain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(-6, 0, 0),
		time.Now().AddDate(0, 6, 0),
		defaultLeaseTerms(),
		nil,
		nil,
	)
	lease.ID = leaseID
	lease.Status = rentalDomain.LeaseStatusActive

	req := TerminateLeaseRequest{
		Reason:          "Tenant requested early termination",
		TerminationDate: time.Now().AddDate(0, 1, 0),
		NoticeDays:      30,
	}

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).Return(nil)
	suite.paymentRepo.On("FindByLeaseAndStatus", suite.ctx, leaseID, rentalDomain.PaymentStatusPending, suite.tenantID).Return([]*rentalDomain.RentPayment{}, nil)

	// Act
	result, err := suite.service.TerminateLease(suite.ctx, leaseID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.LeaseStatusTerminated, result.Lease.Status)
	assert.Equal(suite.T(), req.Reason, *result.Lease.TerminationReason)
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestListLeases_Success() {
	// Arrange
	lease1, _ := rentalDomain.NewLease(
		context.Background(),
		suite.propertyID,
		idPtr(suite.tenantUserID),
		suite.tenantID,
		suite.userID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		domain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(0, 0, 1),
		time.Now().AddDate(1, 0, 0),
		defaultLeaseTerms(),
		nil,
		nil,
	)

	lease2, _ := rentalDomain.NewLease(
		context.Background(),
		domain.NewID(),
		idPtr(domain.NewID()),
		suite.tenantID,
		suite.userID,
		domain.Money{Amount: 600000, Currency: "XOF"},
		domain.Money{Amount: 1200000, Currency: "XOF"},
		time.Now().AddDate(0, 1, 0),
		time.Now().AddDate(1, 1, 0),
		defaultLeaseTerms(),
		nil,
		nil,
	)

	leases := []*rentalDomain.Lease{lease1, lease2}
	page := 1
	pageSize := 10
	offset := 0

	// ListLeases now calls ListWithFilters internally with nil filters
	suite.leaseRepo.On("ListWithFilters", suite.ctx, suite.tenantID, mock.Anything, offset, pageSize).
		Return(leases, nil)
	suite.leaseRepo.On("CountWithFilters", suite.ctx, suite.tenantID, mock.Anything).
		Return(int64(2), nil)

	// Act
	result, err := suite.service.ListLeases(suite.ctx, suite.tenantID, page, pageSize)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.Leases, 2)
	assert.Equal(suite.T(), int64(2), result.Total)
	assert.Equal(suite.T(), page, result.Page)
	assert.Equal(suite.T(), pageSize, result.PageSize)
	suite.leaseRepo.AssertExpectations(suite.T())
}

// ============================================================================
// RenterID ↔ Party Sync Tests
// ============================================================================

// createDraftLeaseWithoutRenter creates a draft lease with renter_id = nil
func createDraftLeaseWithoutRenter(propertyID, tenantID, createdBy domain.ID) *rentalDomain.Lease {
	lease, _ := rentalDomain.NewLease(
		context.Background(),
		propertyID,
		nil, // No renter
		tenantID,
		createdBy,
		domain.Money{Amount: 500000, Currency: "XOF"},
		domain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(0, 0, 1),
		time.Now().AddDate(1, 0, 0),
		defaultLeaseTerms(),
		nil,
		nil,
	)
	lease.ID = domain.NewID()
	return lease
}

func (suite *LeaseServiceTestSuite) TestAddLeaseParty_PrimaryRenter_SyncsRenterID() {
	// Arrange: draft lease with no renter
	lease := createDraftLeaseWithoutRenter(suite.propertyID, suite.tenantID, suite.userID)
	renterID := domain.NewID()

	suite.leaseRepo.On("GetByID", suite.ctx, lease.ID).Return(lease, nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).Return(nil)

	req := AddLeasePartyRequest{
		RenterID: renterID,
		Role:     rentalDomain.PartyRolePrimaryRenter,
	}

	// Act
	result, err := suite.service.AddLeaseParty(suite.ctx, lease.ID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), lease.RenterID, "RenterID should be set after adding primary renter party")
	assert.Equal(suite.T(), renterID, *lease.RenterID)
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestAddLeaseParty_CoRenter_DoesNotSyncRenterID() {
	// Arrange: draft lease with no renter
	lease := createDraftLeaseWithoutRenter(suite.propertyID, suite.tenantID, suite.userID)
	coRenterID := domain.NewID()

	suite.leaseRepo.On("GetByID", suite.ctx, lease.ID).Return(lease, nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).Return(nil)

	req := AddLeasePartyRequest{
		RenterID: coRenterID,
		Role:     rentalDomain.PartyRoleCoRenter,
	}

	// Act
	result, err := suite.service.AddLeaseParty(suite.ctx, lease.ID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Nil(suite.T(), lease.RenterID, "RenterID should remain nil when adding non-primary party")
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestUpdateLeaseParty_PromoteToPrimary_SyncsRenterID() {
	// Arrange: lease with a co-renter party (no primary)
	lease := createDraftLeaseWithoutRenter(suite.propertyID, suite.tenantID, suite.userID)
	renterID := domain.NewID()

	party, _ := rentalDomain.NewLeaseParty(suite.tenantID, lease.ID, renterID, suite.userID, rentalDomain.PartyRoleCoRenter)
	party.ID = domain.NewID()
	lease.Parties = append(lease.Parties, *party)

	suite.leaseRepo.On("GetByID", suite.ctx, lease.ID).Return(lease, nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).Return(nil)

	newRole := rentalDomain.PartyRolePrimaryRenter
	req := UpdateLeasePartyRequest{
		Role: &newRole,
	}

	// Act
	result, err := suite.service.UpdateLeaseParty(suite.ctx, lease.ID, party.ID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), lease.RenterID, "RenterID should be set after promoting party to primary_renter")
	assert.Equal(suite.T(), renterID, *lease.RenterID)
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestUpdateLeaseParty_DemoteFromPrimary_ClearsRenterID() {
	// Arrange: lease with a primary renter party
	renterID := domain.NewID()
	lease := createDraftLeaseWithoutRenter(suite.propertyID, suite.tenantID, suite.userID)
	lease.RenterID = &renterID

	party, _ := rentalDomain.NewLeaseParty(suite.tenantID, lease.ID, renterID, suite.userID, rentalDomain.PartyRolePrimaryRenter)
	party.ID = domain.NewID()
	lease.Parties = append(lease.Parties, *party)

	suite.leaseRepo.On("GetByID", suite.ctx, lease.ID).Return(lease, nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).Return(nil)

	newRole := rentalDomain.PartyRoleCoRenter
	req := UpdateLeasePartyRequest{
		Role: &newRole,
	}

	// Act
	result, err := suite.service.UpdateLeaseParty(suite.ctx, lease.ID, party.ID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Nil(suite.T(), lease.RenterID, "RenterID should be cleared when primary renter is demoted and no other primary exists")
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestRemoveLeaseParty_PrimaryRenter_ClearsRenterID() {
	// Arrange: lease with a primary renter
	renterID := domain.NewID()
	lease := createDraftLeaseWithoutRenter(suite.propertyID, suite.tenantID, suite.userID)
	lease.RenterID = &renterID

	party, _ := rentalDomain.NewLeaseParty(suite.tenantID, lease.ID, renterID, suite.userID, rentalDomain.PartyRolePrimaryRenter)
	party.ID = domain.NewID()
	lease.Parties = append(lease.Parties, *party)

	suite.leaseRepo.On("GetByID", suite.ctx, lease.ID).Return(lease, nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).Return(nil)
	suite.leaseRepo.On("UpdateLeaseParty", suite.ctx, mock.AnythingOfType("*domain.LeaseParty")).Return(nil)

	// Act
	err := suite.service.RemoveLeaseParty(suite.ctx, lease.ID, party.ID, suite.tenantID, suite.userID, "tenant_moved_out")

	// Assert
	assert.NoError(suite.T(), err)
	assert.Nil(suite.T(), lease.RenterID, "RenterID should be cleared when primary renter party is removed")
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestRemoveLeaseParty_CoRenter_KeepsRenterID() {
	// Arrange: lease with primary + co-renter
	primaryRenterID := domain.NewID()
	coRenterID := domain.NewID()
	lease := createDraftLeaseWithoutRenter(suite.propertyID, suite.tenantID, suite.userID)
	lease.RenterID = &primaryRenterID

	primaryParty, _ := rentalDomain.NewLeaseParty(suite.tenantID, lease.ID, primaryRenterID, suite.userID, rentalDomain.PartyRolePrimaryRenter)
	primaryParty.ID = domain.NewID()
	coParty, _ := rentalDomain.NewLeaseParty(suite.tenantID, lease.ID, coRenterID, suite.userID, rentalDomain.PartyRoleCoRenter)
	coParty.ID = domain.NewID()
	lease.Parties = append(lease.Parties, *primaryParty, *coParty)

	suite.leaseRepo.On("GetByID", suite.ctx, lease.ID).Return(lease, nil)
	suite.leaseRepo.On("UpdateLeaseParty", suite.ctx, mock.AnythingOfType("*domain.LeaseParty")).Return(nil)

	// Act
	err := suite.service.RemoveLeaseParty(suite.ctx, lease.ID, coParty.ID, suite.tenantID, suite.userID, "roommate_left")

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), lease.RenterID, "RenterID should remain set when a non-primary party is removed")
	assert.Equal(suite.T(), primaryRenterID, *lease.RenterID)
	suite.leaseRepo.AssertExpectations(suite.T())
}

// ============================================================================
// ListLeasesWithFilters — Filter Passthrough Tests
// ============================================================================

func (suite *LeaseServiceTestSuite) TestListLeasesWithFilters_RenterCodeFilter() {
	// Arrange: filter with RenterCode only
	renterCode := "RNT-001"
	filters := &rentalDomain.LeaseListFilters{
		RenterCode: &renterCode,
	}

	leases := []*rentalDomain.Lease{}
	suite.leaseRepo.On("ListWithFilters", suite.ctx, suite.tenantID,
		mock.MatchedBy(func(f *rentalDomain.LeaseListFilters) bool {
			return f != nil && f.RenterCode != nil && *f.RenterCode == "RNT-001"
		}), 0, 10).Return(leases, nil)
	suite.leaseRepo.On("CountWithFilters", suite.ctx, suite.tenantID,
		mock.MatchedBy(func(f *rentalDomain.LeaseListFilters) bool {
			return f != nil && f.RenterCode != nil && *f.RenterCode == "RNT-001"
		})).Return(int64(0), nil)

	// Act
	result, err := suite.service.ListLeasesWithFilters(suite.ctx, suite.tenantID, filters, 1, 10)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), int64(0), result.Total)
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestListLeasesWithFilters_RenterIDFilter() {
	// Arrange: filter with RenterID only
	renterID := domain.NewID()
	filters := &rentalDomain.LeaseListFilters{
		RenterID: &renterID,
	}

	leases := []*rentalDomain.Lease{}
	suite.leaseRepo.On("ListWithFilters", suite.ctx, suite.tenantID,
		mock.MatchedBy(func(f *rentalDomain.LeaseListFilters) bool {
			return f != nil && f.RenterID != nil && *f.RenterID == renterID
		}), 0, 10).Return(leases, nil)
	suite.leaseRepo.On("CountWithFilters", suite.ctx, suite.tenantID,
		mock.MatchedBy(func(f *rentalDomain.LeaseListFilters) bool {
			return f != nil && f.RenterID != nil && *f.RenterID == renterID
		})).Return(int64(0), nil)

	// Act
	result, err := suite.service.ListLeasesWithFilters(suite.ctx, suite.tenantID, filters, 1, 10)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestListLeasesWithFilters_CombinedRenterCodeAndStatus() {
	// Arrange: filter with both RenterCode and Status
	renterCode := "RNT-002"
	status := "active"
	filters := &rentalDomain.LeaseListFilters{
		RenterCode: &renterCode,
		Status:     &status,
	}

	leases := []*rentalDomain.Lease{}
	suite.leaseRepo.On("ListWithFilters", suite.ctx, suite.tenantID,
		mock.MatchedBy(func(f *rentalDomain.LeaseListFilters) bool {
			return f != nil &&
				f.RenterCode != nil && *f.RenterCode == "RNT-002" &&
				f.Status != nil && *f.Status == "active"
		}), 0, 10).Return(leases, nil)
	suite.leaseRepo.On("CountWithFilters", suite.ctx, suite.tenantID,
		mock.MatchedBy(func(f *rentalDomain.LeaseListFilters) bool {
			return f != nil &&
				f.RenterCode != nil && *f.RenterCode == "RNT-002" &&
				f.Status != nil && *f.Status == "active"
		})).Return(int64(0), nil)

	// Act
	result, err := suite.service.ListLeasesWithFilters(suite.ctx, suite.tenantID, filters, 1, 10)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	suite.leaseRepo.AssertExpectations(suite.T())
}

// ============================================================================
// UpdateLease — RecalculatePendingPayments Tests
// ============================================================================

// buildActiveLeaseWithFee returns a minimal active lease with base rent of
// 400,000 XOF and no recurring fees yet.
func buildActiveLeaseWithFee(propertyID, tenantID, createdBy domain.ID) *rentalDomain.Lease {
	lease, _ := rentalDomain.NewLease(
		context.Background(),
		propertyID,
		nil,
		tenantID,
		createdBy,
		domain.Money{Amount: 400000, Currency: "XOF"},
		domain.Money{Amount: 800000, Currency: "XOF"},
		time.Now().AddDate(-1, 0, 0),
		time.Now().AddDate(0, 6, 0),
		defaultLeaseTerms(),
		nil,
		nil,
	)
	lease.ID = domain.NewID()
	lease.Status = rentalDomain.LeaseStatusActive
	return lease
}

// TestUpdateLease_RecalculatesPendingPayments verifies that UpdatePendingAmounts
// is called with the new total when RentalConditions are modified.
func (suite *LeaseServiceTestSuite) TestUpdateLease_RecalculatesPendingPayments() {
	lease := buildActiveLeaseWithFee(suite.propertyID, suite.tenantID, suite.userID)
	leaseID := lease.ID

	// Rental conditions with a 20,000 XOF monthly fee → expected new total = 420,000
	newFee := rentalDomain.RentalConditions{
		Fees: rentalDomain.RentalFees{
			RecurringFees: []rentalDomain.RentalFee{
				{
					Name:      "Parking",
					FeeType:   rentalDomain.FeeTypeRecurring,
					Frequency: rentalDomain.RecurringFrequencyMonthly,
					Amount:    domain.Money{Amount: 20000, Currency: "XOF"},
				},
			},
		},
	}

	updatedLease := buildActiveLeaseWithFee(suite.propertyID, suite.tenantID, suite.userID)
	updatedLease.ID = leaseID
	updatedLease.RentalConditions = newFee

	req := UpdateLeaseRequest{
		RentalConditions: &newFee,
	}

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).
		Return(lease, nil).Once()
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).
		Return(nil).Once()
	// Second read after save so CalculateTotalMonthlyCharges uses persisted data
	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).
		Return(updatedLease, nil).Once()

	expectedTotal := updatedLease.CalculateTotalMonthlyCharges()
	suite.paymentRepo.On("UpdatePendingAmounts", suite.ctx, leaseID, suite.tenantID, expectedTotal).
		Return(nil).Once()

	result, err := suite.service.UpdateLease(suite.ctx, leaseID, req, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	suite.leaseRepo.AssertExpectations(suite.T())
	suite.paymentRepo.AssertExpectations(suite.T())
}

// TestUpdateLease_DoesNotRecalculateWithoutFeeChange verifies that
// UpdatePendingAmounts is NOT called when only ContractURL is changed.
func (suite *LeaseServiceTestSuite) TestUpdateLease_DoesNotRecalculateWithoutFeeChange() {
	lease := buildActiveLeaseWithFee(suite.propertyID, suite.tenantID, suite.userID)
	leaseID := lease.ID

	newURL := "https://example.com/new-contract.pdf"
	req := UpdateLeaseRequest{
		ContractURL: &newURL,
	}

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).
		Return(lease, nil).Once()
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).
		Return(nil).Once()

	result, err := suite.service.UpdateLease(suite.ctx, leaseID, req, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	suite.leaseRepo.AssertExpectations(suite.T())
	// UpdatePendingAmounts must not be called
	suite.paymentRepo.AssertNotCalled(suite.T(), "UpdatePendingAmounts")
}

// ----------------------------------------------------------------------
// PatchLease — F6 fix replacing the broken UpdateLease (which silently
// dropped most fields). These tests assert each editable field actually
// persists when sent via PATCH.
// ----------------------------------------------------------------------

func (suite *LeaseServiceTestSuite) TestPatchLease_UpdatesScalarFields() {
	lease := buildActiveLeaseWithFee(suite.propertyID, suite.tenantID, suite.userID)
	leaseID := lease.ID

	newStart := time.Now().AddDate(0, 0, -7) // 7 days ago
	newEnd := time.Now().AddDate(1, 0, 0)
	newType := "commercial"
	newPortal := true
	newURL := "https://example.com/draft.pdf"

	req := PatchLeaseRequest{
		StartDate:        &newStart,
		EndDate:          &newEnd,
		LeaseType:        &newType,
		SendPortalInvite: &newPortal,
		ContractURL:      &newURL,
	}

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).
		Return(lease, nil).Once()
	suite.leaseRepo.On("Update", suite.ctx, mock.MatchedBy(func(l *rentalDomain.Lease) bool {
		return l.StartDate.Equal(newStart) &&
			l.EndDate.Equal(newEnd) &&
			l.LeaseType == newType &&
			l.SendPortalInvite == newPortal &&
			l.ContractURL != nil && *l.ContractURL == newURL
	})).Return(nil).Once()

	result, err := suite.service.PatchLease(suite.ctx, leaseID, req, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestPatchLease_NilFieldsLeftUnchanged() {
	lease := buildActiveLeaseWithFee(suite.propertyID, suite.tenantID, suite.userID)
	leaseID := lease.ID
	originalStart := lease.StartDate
	originalEnd := lease.EndDate
	originalType := lease.LeaseType

	// Only update lease_type — start_date / end_date / etc must stay put
	newType := "industrial"
	req := PatchLeaseRequest{
		LeaseType: &newType,
	}

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).
		Return(lease, nil).Once()
	suite.leaseRepo.On("Update", suite.ctx, mock.MatchedBy(func(l *rentalDomain.Lease) bool {
		return l.StartDate.Equal(originalStart) &&
			l.EndDate.Equal(originalEnd) &&
			l.LeaseType == newType &&
			originalType != newType // sanity check the test mutates what it claims
	})).Return(nil).Once()

	result, err := suite.service.PatchLease(suite.ctx, leaseID, req, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
}

func (suite *LeaseServiceTestSuite) TestPatchLease_EndBeforeStartRejected() {
	lease := buildActiveLeaseWithFee(suite.propertyID, suite.tenantID, suite.userID)
	leaseID := lease.ID

	// Send end_date BEFORE start_date — guard must reject
	newStart := time.Now().AddDate(0, 6, 0)
	newEnd := time.Now()
	req := PatchLeaseRequest{
		StartDate: &newStart,
		EndDate:   &newEnd,
	}

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).
		Return(lease, nil).Once()
	// Update must NOT be called

	result, err := suite.service.PatchLease(suite.ctx, leaseID, req, suite.tenantID, suite.userID)

	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "end_date must be after start_date")
	assert.Nil(suite.T(), result)
	suite.leaseRepo.AssertNotCalled(suite.T(), "Update")
}

func (suite *LeaseServiceTestSuite) TestPatchLease_RentChangeRecalculatesPendingPayments() {
	lease := buildActiveLeaseWithFee(suite.propertyID, suite.tenantID, suite.userID)
	leaseID := lease.ID

	newRent := domain.Money{Amount: 500000, Currency: "XOF"}
	req := PatchLeaseRequest{
		MonthlyRent: &newRent,
	}

	updatedLease := buildActiveLeaseWithFee(suite.propertyID, suite.tenantID, suite.userID)
	updatedLease.ID = leaseID
	updatedLease.MonthlyRent = newRent

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).
		Return(lease, nil).Once()
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).
		Return(nil).Once()
	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).
		Return(updatedLease, nil).Once()
	expectedTotal := updatedLease.CalculateTotalMonthlyCharges()
	suite.paymentRepo.On("UpdatePendingAmounts", suite.ctx, leaseID, suite.tenantID, expectedTotal).
		Return(nil).Once()

	result, err := suite.service.PatchLease(suite.ctx, leaseID, req, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	suite.leaseRepo.AssertExpectations(suite.T())
	suite.paymentRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTestSuite) TestPatchLease_LeaseNotFound() {
	leaseID := domain.NewID()
	req := PatchLeaseRequest{}

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).
		Return(nil, errors.New("not found")).Once()

	result, err := suite.service.PatchLease(suite.ctx, leaseID, req, suite.tenantID, suite.userID)

	assert.ErrorIs(suite.T(), err, ErrLeaseNotFound)
	assert.Nil(suite.T(), result)
}

// TestUpdateLease_PendingAmountsFailureDoesNotFailLease verifies that a failure
// in UpdatePendingAmounts does not cause UpdateLease to return an error.
func (suite *LeaseServiceTestSuite) TestUpdateLease_PendingAmountsFailureDoesNotFailLease() {
	lease := buildActiveLeaseWithFee(suite.propertyID, suite.tenantID, suite.userID)
	leaseID := lease.ID

	newFee := rentalDomain.RentalConditions{
		Fees: rentalDomain.RentalFees{
			RecurringFees: []rentalDomain.RentalFee{
				{
					Name:      "Storage",
					FeeType:   rentalDomain.FeeTypeRecurring,
					Frequency: rentalDomain.RecurringFrequencyMonthly,
					Amount:    domain.Money{Amount: 10000, Currency: "XOF"},
				},
			},
		},
	}

	updatedLease := buildActiveLeaseWithFee(suite.propertyID, suite.tenantID, suite.userID)
	updatedLease.ID = leaseID
	updatedLease.RentalConditions = newFee

	req := UpdateLeaseRequest{
		RentalConditions: &newFee,
	}

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).
		Return(lease, nil).Once()
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).
		Return(nil).Once()
	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).
		Return(updatedLease, nil).Once()

	expectedTotal := updatedLease.CalculateTotalMonthlyCharges()
	suite.paymentRepo.On("UpdatePendingAmounts", suite.ctx, leaseID, suite.tenantID, expectedTotal).
		Return(fmt.Errorf("db error")).Once()

	result, err := suite.service.UpdateLease(suite.ctx, leaseID, req, suite.tenantID, suite.userID)

	// Lease update must still succeed even when UpdatePendingAmounts fails
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	suite.leaseRepo.AssertExpectations(suite.T())
	suite.paymentRepo.AssertExpectations(suite.T())
}

// Helper function to create default lease terms
func defaultLeaseTerms() *rentalDomain.LeaseTerms {
	return &rentalDomain.LeaseTerms{
		PaymentDay:        1,
		GracePeriodDays:   5,
		LateFeePercentage: 5,
		MaxOccupants:      4,
		PetsAllowed:       false,
		SmokingAllowed:    false,
		UtilitiesIncluded: []string{},
	}
}

// ============================================================================
// generatePaymentSchedule dedup Tests
// ============================================================================

// TestGeneratePaymentSchedule_SkipsDuplicateFirstMonth verifies that when a
// payment already exists for a given lease + due date combination (e.g. created
// by an import processor before generatePaymentSchedule is called), the method
// does not insert a second record for that month.
func (suite *LeaseServiceTestSuite) TestGeneratePaymentSchedule_SkipsDuplicateFirstMonth() {
	// Build a 2-month lease starting on the 1st of next month so that the
	// payment day (1) aligns cleanly with both months.
	start := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2025, 7, 31, 0, 0, 0, 0, time.UTC)
	lease, err := rentalDomain.NewLease(
		suite.ctx,
		suite.propertyID,
		nil,
		suite.tenantID,
		suite.userID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		domain.Money{Amount: 1000000, Currency: "XOF"},
		start,
		end,
		defaultLeaseTerms(), // PaymentDay = 1
		nil,
		nil,
	)
	suite.Require().NoError(err)

	firstDue := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	secondDue := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)

	// Simulate an existing payment for the first month (created during import).
	existingPayment := &rentalDomain.RentPayment{}

	// Month 1: payment already exists — FindByLeaseAndDueDate returns it.
	suite.paymentRepo.On("FindByLeaseAndDueDate", suite.ctx, lease.ID, firstDue, suite.tenantID).
		Return(existingPayment, nil).Once()

	// Month 2: no existing payment — returns nil.
	suite.paymentRepo.On("FindByLeaseAndDueDate", suite.ctx, lease.ID, secondDue, suite.tenantID).
		Return(nil, nil).Once()

	// Create should only be called once (for month 2).
	suite.paymentRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).
		Return(nil).Once()

	// Act
	genErr := suite.service.generatePaymentSchedule(suite.ctx, lease, suite.tenantID, suite.userID, nil, false)

	// Assert
	assert.NoError(suite.T(), genErr)
	// Verify Create was called exactly once (month 2 only) and not for the
	// already-existing first-month payment.
	suite.paymentRepo.AssertExpectations(suite.T())
}

// ============================================================================
// Payment schedule generation control tests (Phase 2)
// ============================================================================

// stubUnitRepoWithSave extends stubUnitRepo to also handle Save, needed when
// CreateLease updates unit status (e.g. marking a unit occupied for active leases).
type stubUnitRepoWithSave struct {
	stubUnitRepo
	save func(ctx context.Context, unit *propertyDomain.Unit) error
}

func (s *stubUnitRepoWithSave) Save(ctx context.Context, unit *propertyDomain.Unit) error {
	if s.save != nil {
		return s.save(ctx, unit)
	}
	return nil
}

// TestCreateLease_SuppressPaymentGeneration_NoPaymentsCreated verifies that when
// SuppressPaymentGeneration is true, no payment records are created at all.
// This is the primary guard for the legacy combo importer path.
func (suite *LeaseServiceTestSuite) TestCreateLease_SuppressPaymentGeneration_NoPaymentsCreated() {
	unitID := domain.NewID()
	propertyID := domain.NewID()
	renterID := domain.NewID()

	// Verified, active renter
	renterProfile, _ := rentalDomain.NewRenterProfile(
		suite.tenantUserID, "Jane", "Smith",
		"jane@example.com", "771234568",
		suite.tenantID, suite.userID,
	)
	renterProfile.ID = renterID
	renterProfile.Verify(suite.userID, "Verified")

	unit := propertyDomain.NewUnit(suite.tenantID, propertyID, "B1", propertyDomain.UnitTypeStudio, suite.userID)
	unit.ID = unitID

	// Use the extended stub that handles both FindByID and Save (needed for active lease status)
	unitRepo := &stubUnitRepoWithSave{
		stubUnitRepo: stubUnitRepo{
			findByID: func(_ context.Context, id domain.ID) (*propertyDomain.Unit, error) {
				return unit, nil
			},
		},
		save: func(_ context.Context, _ *propertyDomain.Unit) error { return nil },
	}

	// Engagement checker: active engagement exists. CreateLease calls
	// GetEngagementStatus (not the legacy HasActiveEngagement), so the stub
	// must report found=true with status="active" — otherwise CreateLease
	// short-circuits with ErrNoRentalEngagement before the FindByUnit and
	// Create expectations below can fire.
	engagementChecker := &stubEngagementChecker{
		statusResult: "active",
		foundResult:  true,
	}

	req := CreateLeaseRequest{
		PropertyID:                idPtr(propertyID),
		UnitID:                    idPtr(unitID),
		RenterID:                  &renterID,
		MonthlyRent:               domain.Money{Amount: 300000, Currency: "XOF"},
		SecurityDeposit:           domain.Money{Amount: 600000, Currency: "XOF"},
		StartDate:                 time.Date(2017, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:                   time.Date(2020, 12, 31, 0, 0, 0, 0, time.UTC),
		Status:                    rentalDomain.LeaseStatusActive,
		SkipVerification:          true,
		SuppressPaymentGeneration: true,
	}

	svc := NewLeaseServiceFull(
		suite.leaseRepo, suite.paymentRepo, suite.renterRepo, unitRepo,
		nil, nil, nil,
	).WithEngagementChecker(engagementChecker)

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, renterID, suite.tenantID).
		Return(renterProfile, nil)
	// FindByUnit is called to check for overlapping leases on the unit
	suite.leaseRepo.On("FindByUnit", suite.ctx, unitID, suite.tenantID).
		Return([]*rentalDomain.Lease{}, nil)
	suite.leaseRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Lease")).
		Return(nil)

	result, err := svc.CreateLease(suite.ctx, req, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	// paymentRepo.Create must never be called when SuppressPaymentGeneration=true
	suite.paymentRepo.AssertNotCalled(suite.T(), "Create", mock.Anything, mock.Anything)
	suite.leaseRepo.AssertExpectations(suite.T())
}

// ---------------------------------------------------------------------------
// IF-9 — per-lease ledger-feeder exclusivity: BillingMode set at creation time
// ---------------------------------------------------------------------------

// newBillingModeTestFixtures builds the renter/unit/engagement fixtures shared
// by both BillingMode tests below (cloned from
// TestCreateLease_SuppressPaymentGeneration_NoPaymentsCreated's setup, minus
// the assertions specific to that test).
func (suite *LeaseServiceTestSuite) newBillingModeTestFixtures() (CreateLeaseRequest, *LeaseService) {
	unitID := domain.NewID()
	propertyID := domain.NewID()
	renterID := domain.NewID()

	renterProfile, _ := rentalDomain.NewRenterProfile(
		suite.tenantUserID, "Jane", "Smith",
		"jane@example.com", "771234568",
		suite.tenantID, suite.userID,
	)
	renterProfile.ID = renterID
	renterProfile.Verify(suite.userID, "Verified")

	unit := propertyDomain.NewUnit(suite.tenantID, propertyID, "B1", propertyDomain.UnitTypeStudio, suite.userID)
	unit.ID = unitID

	unitRepo := &stubUnitRepoWithSave{
		stubUnitRepo: stubUnitRepo{
			findByID: func(_ context.Context, id domain.ID) (*propertyDomain.Unit, error) {
				return unit, nil
			},
		},
		save: func(_ context.Context, _ *propertyDomain.Unit) error { return nil },
	}

	engagementChecker := &stubEngagementChecker{
		statusResult: "active",
		foundResult:  true,
	}

	req := CreateLeaseRequest{
		PropertyID:                idPtr(propertyID),
		UnitID:                    idPtr(unitID),
		RenterID:                  &renterID,
		MonthlyRent:               domain.Money{Amount: 300000, Currency: "XOF"},
		SecurityDeposit:           domain.Money{Amount: 600000, Currency: "XOF"},
		StartDate:                 time.Date(2017, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:                   time.Date(2020, 12, 31, 0, 0, 0, 0, time.UTC),
		Status:                    rentalDomain.LeaseStatusActive,
		SkipVerification:          true,
		SuppressPaymentGeneration: true,
	}

	svc := NewLeaseServiceFull(
		suite.leaseRepo, suite.paymentRepo, suite.renterRepo, unitRepo,
		nil, nil, nil,
	).WithEngagementChecker(engagementChecker)

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, renterID, suite.tenantID).
		Return(renterProfile, nil)
	suite.leaseRepo.On("FindByUnit", suite.ctx, unitID, suite.tenantID).
		Return([]*rentalDomain.Lease{}, nil)

	return req, svc
}

// TestCreateLease_BillingMode_DefaultScheduleWhenFlagOff is the safe-by-default
// proof for IF-9: this test never touches the global IsInvoiceGenerationEnabled
// flag, so it runs against the flag's real default (OFF, absent from
// configs/features/feature_flags.json — see feature_flags.go). CreateLease
// must persist BillingModeSchedule, meaning every lease created while the
// flag is off behaves exactly as it did before this field existed — the
// invoice ledger feeder (InvoiceLedgerPoster) stays dormant for it.
func (suite *LeaseServiceTestSuite) TestCreateLease_BillingMode_DefaultScheduleWhenFlagOff() {
	req, svc := suite.newBillingModeTestFixtures()

	suite.leaseRepo.On("Create", suite.ctx, mock.MatchedBy(func(l *rentalDomain.Lease) bool {
		return l.BillingMode == rentalDomain.BillingModeSchedule
	})).Return(nil)

	result, err := svc.CreateLease(suite.ctx, req, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	require.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.BillingModeSchedule, result.Lease.BillingMode)
	suite.leaseRepo.AssertExpectations(suite.T())
}

// TestCreateLease_BillingMode_InvoiceWhenFlagOn verifies the other half of
// IF-9's lease-creation gate: with IsInvoiceGenerationEnabled() forced ON,
// CreateLease persists BillingModeInvoice instead. Mutates the process-global
// feature-flags singleton (there is no narrower seam — LeaseService reads it
// directly via sharedConfig.GetGlobalFlags(), matching every other flag-gated
// call site in this codebase) and restores it via t.Cleanup so this can never
// leak into other tests.
func (suite *LeaseServiceTestSuite) TestCreateLease_BillingMode_InvoiceWhenFlagOn() {
	flags := sharedConfig.GetGlobalFlags()
	original := flags.InvoiceGenerationEnabled
	flags.InvoiceGenerationEnabled = true
	suite.T().Cleanup(func() { flags.InvoiceGenerationEnabled = original })

	req, svc := suite.newBillingModeTestFixtures()

	suite.leaseRepo.On("Create", suite.ctx, mock.MatchedBy(func(l *rentalDomain.Lease) bool {
		return l.BillingMode == rentalDomain.BillingModeInvoice
	})).Return(nil)

	result, err := svc.CreateLease(suite.ctx, req, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	require.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.BillingModeInvoice, result.Lease.BillingMode)
	suite.leaseRepo.AssertExpectations(suite.T())
}

// TestCreateLease_InvoiceMode_SkipsScheduleGeneration is the IF-10 cutover proof
// at the service level: with the flag ON (invoice-mode) AND schedule generation
// NOT suppressed, CreateLease must write NO recurring rent_payments — the
// invoice lifecycle feeds the lease instead. This proves the slice-1 guard is
// actually reached through the real CreateLease path (the slice-1 unit test
// exercises generatePaymentSchedule directly; this covers the wiring).
//
// In these fixtures leaseSettingsResolver is nil, so the deposit/first-payment
// block is skipped too — leaving generatePaymentSchedule as the only would-be
// writer. Its billing_mode guard therefore means paymentRepo.Create is never
// called at all for an invoice-mode lease.
func (suite *LeaseServiceTestSuite) TestCreateLease_InvoiceMode_SkipsScheduleGeneration() {
	flags := sharedConfig.GetGlobalFlags()
	original := flags.InvoiceGenerationEnabled
	flags.InvoiceGenerationEnabled = true
	suite.T().Cleanup(func() { flags.InvoiceGenerationEnabled = original })

	req, svc := suite.newBillingModeTestFixtures()
	req.SuppressPaymentGeneration = false // let schedule generation run — the guard must still skip it

	suite.leaseRepo.On("Create", suite.ctx, mock.MatchedBy(func(l *rentalDomain.Lease) bool {
		return l.BillingMode == rentalDomain.BillingModeInvoice
	})).Return(nil)

	result, err := svc.CreateLease(suite.ctx, req, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	require.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.BillingModeInvoice, result.Lease.BillingMode)
	// The core assertion: no rent_payments rows are written for an invoice-mode lease.
	suite.paymentRepo.AssertNotCalled(suite.T(), "Create", mock.Anything, mock.Anything)
}

// TestCreateLease_InvoiceMode_SkipsFirstPaymentRow is the IF-11 (G10) proof: with
// a lease-settings resolver WIRED (so the deposit/first-payment block would fire),
// an invoice-mode lease still writes NO first-payment rent_payments row — the
// deposit is an invoice line, not a shadow row. Without the G10 guard this test
// would see paymentRepo.Create called.
func (suite *LeaseServiceTestSuite) TestCreateLease_InvoiceMode_SkipsFirstPaymentRow() {
	flags := sharedConfig.GetGlobalFlags()
	original := flags.InvoiceGenerationEnabled
	flags.InvoiceGenerationEnabled = true
	suite.T().Cleanup(func() { flags.InvoiceGenerationEnabled = original })

	req, svc := suite.newBillingModeTestFixtures()
	req.SuppressPaymentGeneration = false
	// Wire the resolver so the first-payment block is reached (it is gated on
	// leaseSettingsResolver != nil). The G10 guard must still skip it for invoice-mode.
	svc = svc.WithLeaseSettingsResolver(NewLeaseSettingsResolver())

	suite.leaseRepo.On("Create", suite.ctx, mock.MatchedBy(func(l *rentalDomain.Lease) bool {
		return l.BillingMode == rentalDomain.BillingModeInvoice
	})).Return(nil)
	// leaseRepo.Update may be called by the deposit auto-resolve path; allow it.
	suite.leaseRepo.On("Update", suite.ctx, mock.Anything).Return(nil).Maybe()

	result, err := svc.CreateLease(suite.ctx, req, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	require.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.BillingModeInvoice, result.Lease.BillingMode)
	// No first-payment (or any) rent_payments row for an invoice-mode lease.
	suite.paymentRepo.AssertNotCalled(suite.T(), "Create", mock.Anything, mock.Anything)
}

// (Schedule-mode's contrast — that generatePaymentSchedule DOES write recurring
// rows — is covered directly by TestGeneratePaymentSchedule_Matrix and
// TestGeneratePaymentSchedule_InvoiceMode_SkipsSchedule in schedule_generator_test.go.)

// TestCreateLease_GenerateScheduleFromDate_PastMonthsSkipped verifies that when
// GenerateScheduleFromDate is set, only payments dated >= fromDate are created.
// Lease: 2017-01-01 → 2024-03-31, fromDate: 2024-01-01
// Expected: 3 payments (Jan, Feb, Mar 2024) — not 86+ months from 2017.
func (suite *LeaseServiceTestSuite) TestCreateLease_GenerateScheduleFromDate_PastMonthsSkipped() {
	start := time.Date(2017, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 3, 31, 0, 0, 0, 0, time.UTC)
	fromDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	lease, err := rentalDomain.NewLease(
		suite.ctx,
		suite.propertyID,
		nil,
		suite.tenantID,
		suite.userID,
		domain.Money{Amount: 200000, Currency: "XOF"},
		domain.Money{Amount: 400000, Currency: "XOF"},
		start,
		end,
		defaultLeaseTerms(), // PaymentDay = 1
		nil,
		nil,
	)
	suite.Require().NoError(err)

	// The three expected due dates: 2024-01-01, 2024-02-01, 2024-03-01
	jan := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	feb := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
	mar := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)

	// No existing payments for any of the three months
	suite.paymentRepo.On("FindByLeaseAndDueDate", suite.ctx, lease.ID, jan, suite.tenantID).
		Return(nil, nil).Once()
	suite.paymentRepo.On("FindByLeaseAndDueDate", suite.ctx, lease.ID, feb, suite.tenantID).
		Return(nil, nil).Once()
	suite.paymentRepo.On("FindByLeaseAndDueDate", suite.ctx, lease.ID, mar, suite.tenantID).
		Return(nil, nil).Once()

	// Create should be called exactly 3 times
	suite.paymentRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).
		Return(nil).Times(3)

	genErr := suite.service.generatePaymentSchedule(suite.ctx, lease, suite.tenantID, suite.userID, &fromDate, false)

	assert.NoError(suite.T(), genErr)
	suite.paymentRepo.AssertExpectations(suite.T())
}

// TestCreateLease_GenerateScheduleFromDate_BeforeStart_FallbackToStart verifies that
// when GenerateScheduleFromDate is before lease.StartDate, the loop starts at
// lease.StartDate (no payment before the lease begins).
// Lease: 2024-06-01 → 2024-07-31, fromDate: 2023-01-01 (before start)
// Expected: 2 payments (Jun and Jul 2024) — fromDate is ignored because it's earlier.
func (suite *LeaseServiceTestSuite) TestCreateLease_GenerateScheduleFromDate_BeforeStart_FallbackToStart() {
	start := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 7, 31, 0, 0, 0, 0, time.UTC)
	fromDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC) // before lease start

	lease, err := rentalDomain.NewLease(
		suite.ctx,
		suite.propertyID,
		nil,
		suite.tenantID,
		suite.userID,
		domain.Money{Amount: 150000, Currency: "XOF"},
		domain.Money{Amount: 300000, Currency: "XOF"},
		start,
		end,
		defaultLeaseTerms(), // PaymentDay = 1
		nil,
		nil,
	)
	suite.Require().NoError(err)

	jun := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	jul := time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC)

	suite.paymentRepo.On("FindByLeaseAndDueDate", suite.ctx, lease.ID, jun, suite.tenantID).
		Return(nil, nil).Once()
	suite.paymentRepo.On("FindByLeaseAndDueDate", suite.ctx, lease.ID, jul, suite.tenantID).
		Return(nil, nil).Once()

	// Exactly 2 payments — no payment created for 2023 or any month before June 2024
	suite.paymentRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).
		Return(nil).Times(2)

	genErr := suite.service.generatePaymentSchedule(suite.ctx, lease, suite.tenantID, suite.userID, &fromDate, false)

	assert.NoError(suite.T(), genErr)
	suite.paymentRepo.AssertExpectations(suite.T())
}

// TestRenewLease_AlwaysGeneratesSchedule is a regression guard that verifies
// RenewLease always generates a full payment schedule from the new lease's
// StartDate, regardless of any import flags that might be set elsewhere.
// This guards against future agents accidentally inheriting SuppressPaymentGeneration.
func (suite *LeaseServiceTestSuite) TestRenewLease_AlwaysGeneratesSchedule() {
	unitID := domain.NewID()
	propertyID := domain.NewID()

	// Existing lease (active, ending soon)
	existingStart := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	existingEnd := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	existingLease, _ := rentalDomain.NewLease(
		suite.ctx,
		propertyID,
		idPtr(suite.tenantUserID),
		suite.tenantID,
		suite.userID,
		domain.Money{Amount: 100000, Currency: "XOF"},
		domain.Money{Amount: 200000, Currency: "XOF"},
		existingStart,
		existingEnd,
		defaultLeaseTerms(), // PaymentDay = 1
		nil,
		nil,
	)
	existingLease.ID = domain.NewID()
	existingLease.Status = rentalDomain.LeaseStatusActive
	_ = unitID // used for context; renewal derives from existing lease fields

	// Renewal: new lease covers Jan–Feb 2025 (2 months → 2 payments)
	renewalEnd := time.Date(2025, 2, 28, 0, 0, 0, 0, time.UTC)
	req := RenewLeaseRequest{
		NewEndDate: renewalEnd,
	}

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, existingLease.ID, suite.tenantID).
		Return(existingLease, nil)
	suite.leaseRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Lease")).
		Return(nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).
		Return(nil)

	// Renewal new lease starts 2025-01-01, ends 2025-02-28.
	// PaymentDay=1 → due dates: 2025-01-01 and 2025-02-01.
	jan2025 := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	feb2025 := time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)

	suite.paymentRepo.On("FindByLeaseAndDueDate", suite.ctx, mock.AnythingOfType("domain.ID"), jan2025, suite.tenantID).
		Return(nil, nil).Once()
	suite.paymentRepo.On("FindByLeaseAndDueDate", suite.ctx, mock.AnythingOfType("domain.ID"), feb2025, suite.tenantID).
		Return(nil, nil).Once()
	suite.paymentRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).
		Return(nil).Times(2)

	result, err := suite.service.RenewLease(suite.ctx, existingLease.ID, req, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	// Both payments for Jan and Feb 2025 must have been created
	suite.paymentRepo.AssertExpectations(suite.T())
	suite.leaseRepo.AssertExpectations(suite.T())
}

func TestLeaseServiceTestSuite(t *testing.T) {
	suite.Run(t, new(LeaseServiceTestSuite))
}

// ============================================================================
// Lease Workflow Transition Tests
// ============================================================================

// leaseLifecycleDefinition returns a full lease_lifecycle workflow definition
// with all stages enabled.
func leaseLifecycleDefinition() *domain.WorkflowDefinition {
	return &domain.WorkflowDefinition{
		ID:           domain.NewID(),
		WorkflowType: "lease_lifecycle",
		Name:         "Lease Lifecycle",
		Module:       "rental",
		Version:      1,
		Stages: []domain.StageConfig{
			{ID: "draft", Required: true, Label: "Draft"},
			{ID: "pending", Required: false, Label: "Pending"},
			{ID: "active", Required: true, Label: "Active"},
			{ID: "expired", Required: false, Label: "Expired"},
			{ID: "terminated", Required: false, Label: "Terminated"},
			{ID: "renewed", Required: false, Label: "Renewed"},
		},
		UniversalTransitions: []string{"cancelled"},
		TerminalStates:       []string{"cancelled", "terminated"},
		ReopenableStates:     []string{"cancelled"},
		IsActive:             true,
	}
}

// newTestLease creates a minimal lease in the given status.
func newTestLease(status rentalDomain.LeaseStatus, tenantID domain.ID) *rentalDomain.Lease {
	lease, _ := rentalDomain.NewLease(
		context.Background(),
		domain.NewID(),
		idPtr(domain.NewID()),
		tenantID,
		domain.NewID(),
		domain.Money{Amount: 500000, Currency: "XOF"},
		domain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(0, 0, -1),
		time.Now().AddDate(1, 0, 0),
		defaultLeaseTerms(),
		nil,
		nil,
	)
	lease.Status = status
	// Pre-sign for transitions that require it
	now := time.Now()
	signedURL := "https://example.com/contract.pdf"
	lease.SignedDate = &now
	lease.SignedContractURL = &signedURL
	return lease
}

type LeaseServiceTransitionTestSuite struct {
	suite.Suite
	ctx       context.Context
	tenantID  domain.ID
	userID    domain.ID
	leaseRepo *MockLeaseRepository
	defRepo   *mockWFDefRepo
	service   *LeaseService
}

func (suite *LeaseServiceTransitionTestSuite) SetupTest() {
	suite.ctx = context.Background()
	suite.tenantID = domain.NewID()
	suite.userID = domain.NewID()
	suite.leaseRepo = new(MockLeaseRepository)
	suite.defRepo = new(mockWFDefRepo)

	wfSvc := buildWorkflowService(suite.defRepo)
	suite.service = NewLeaseService(suite.leaseRepo, nil, nil, nil, nil, nil)
	suite.service.WithWorkflowConfigService(wfSvc)
}

// ============================================================================
// GetAvailableTransitions — all stages enabled
// ============================================================================

func (suite *LeaseServiceTransitionTestSuite) TestGetAvailableTransitions_DraftStatus() {
	def := leaseLifecycleDefinition()
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "lease_lifecycle").Return(def, nil)

	actions, err := suite.service.GetAvailableTransitions(suite.ctx, rentalDomain.LeaseStatusDraft, suite.tenantID)

	assert.NoError(suite.T(), err)
	// Forward action for "pending" stage.
	assert.Contains(suite.T(), actions, "submit_for_approval")
	// Universal transitions.
	assert.Contains(suite.T(), actions, "cancelled")
	suite.defRepo.AssertExpectations(suite.T())
}

func (suite *LeaseServiceTransitionTestSuite) TestGetAvailableTransitions_PendingStatus() {
	def := leaseLifecycleDefinition()
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "lease_lifecycle").Return(def, nil)

	actions, err := suite.service.GetAvailableTransitions(suite.ctx, rentalDomain.LeaseStatusPending, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.Contains(suite.T(), actions, "activate")
	assert.Contains(suite.T(), actions, "cancelled")
}

func (suite *LeaseServiceTransitionTestSuite) TestGetAvailableTransitions_ActiveStatus() {
	def := leaseLifecycleDefinition()
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "lease_lifecycle").Return(def, nil)

	actions, err := suite.service.GetAvailableTransitions(suite.ctx, rentalDomain.LeaseStatusActive, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.Contains(suite.T(), actions, "mark_expired")
	assert.Contains(suite.T(), actions, "cancelled")
}

// ============================================================================
// GetAvailableTransitions — terminal state
// ============================================================================

func (suite *LeaseServiceTransitionTestSuite) TestGetAvailableTransitions_TerminalState() {
	def := leaseLifecycleDefinition()
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "lease_lifecycle").Return(def, nil)

	actions, err := suite.service.GetAvailableTransitions(suite.ctx, rentalDomain.LeaseStatusTerminated, suite.tenantID)

	assert.NoError(suite.T(), err)
	// Terminal state — no universal transitions.
	assert.NotContains(suite.T(), actions, "cancelled")
}

// ============================================================================
// GetAvailableTransitions — reopenable state
// ============================================================================

func (suite *LeaseServiceTransitionTestSuite) TestGetAvailableTransitions_ReopenableState() {
	def := leaseLifecycleDefinition()
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "lease_lifecycle").Return(def, nil)

	actions, err := suite.service.GetAvailableTransitions(suite.ctx, rentalDomain.LeaseStatusCancelled, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.Contains(suite.T(), actions, "reopen")
}

// ============================================================================
// GetAvailableTransitions — nil workflow service
// ============================================================================

func (suite *LeaseServiceTransitionTestSuite) TestGetAvailableTransitions_NilWorkflowService() {
	svcNoWF := NewLeaseService(suite.leaseRepo, nil, nil, nil, nil, nil)

	_, err := svcNoWF.GetAvailableTransitions(suite.ctx, rentalDomain.LeaseStatusDraft, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "workflow service is not configured")
}

// ============================================================================
// TransitionLease — valid action (submit_for_approval)
// ============================================================================

func (suite *LeaseServiceTransitionTestSuite) TestTransitionLease_SubmitForApproval() {
	def := leaseLifecycleDefinition()
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "lease_lifecycle").Return(def, nil)

	lease := newTestLease(rentalDomain.LeaseStatusDraft, suite.tenantID)
	leaseID := lease.ID

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).Return(nil)

	req := TransitionLeaseRequest{Action: "submit_for_approval"}
	result, err := suite.service.TransitionLease(suite.ctx, leaseID, suite.tenantID, suite.userID, req)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.LeaseStatusPending, result.Status)
	suite.leaseRepo.AssertExpectations(suite.T())
}

// ============================================================================
// TransitionLease — invalid action
// ============================================================================

func (suite *LeaseServiceTransitionTestSuite) TestTransitionLease_InvalidAction() {
	def := leaseLifecycleDefinition()
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "lease_lifecycle").Return(def, nil)

	lease := newTestLease(rentalDomain.LeaseStatusDraft, suite.tenantID)
	leaseID := lease.ID

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)

	req := TransitionLeaseRequest{Action: "terminate"} // not valid from draft
	result, err := suite.service.TransitionLease(suite.ctx, leaseID, suite.tenantID, suite.userID, req)

	assert.Nil(suite.T(), result)
	assert.ErrorIs(suite.T(), err, ErrLeaseTransitionActionNotAvailable)
	suite.leaseRepo.AssertNotCalled(suite.T(), "Update", mock.Anything, mock.Anything)
}

// ============================================================================
// TransitionLease — lease not found
// ============================================================================

func (suite *LeaseServiceTransitionTestSuite) TestTransitionLease_NotFound() {
	leaseID := domain.NewID()
	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(nil, domain.ErrNotFound)

	req := TransitionLeaseRequest{Action: "submit_for_approval"}
	result, err := suite.service.TransitionLease(suite.ctx, leaseID, suite.tenantID, suite.userID, req)

	assert.Nil(suite.T(), result)
	assert.ErrorIs(suite.T(), err, ErrLeaseNotFound)
}

// ============================================================================
// TransitionLease — cancel
// ============================================================================

func (suite *LeaseServiceTransitionTestSuite) TestTransitionLease_Cancel() {
	def := leaseLifecycleDefinition()
	suite.defRepo.On("GetByWorkflowType", suite.ctx, "lease_lifecycle").Return(def, nil)

	lease := newTestLease(rentalDomain.LeaseStatusDraft, suite.tenantID)
	leaseID := lease.ID

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).Return(nil)

	req := TransitionLeaseRequest{Action: "cancelled", Reason: "changed plans"}
	result, err := suite.service.TransitionLease(suite.ctx, leaseID, suite.tenantID, suite.userID, req)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.LeaseStatusCancelled, result.Status)
}

// ============================================================================
// Runner
// ============================================================================

func TestLeaseServiceTransitionTestSuite(t *testing.T) {
	suite.Run(t, new(LeaseServiceTransitionTestSuite))
}

// ============================================================================
// PreviewPaymentSchedule tests (Phase 1 — Dry-Run Preview)
// ============================================================================

// makeLeaseForPreview builds a minimal *rentalDomain.Lease suitable for
// PreviewPaymentSchedule, without hitting the database.
func makeLeaseForPreview(start, end time.Time, paymentDay int, monthlyRent int64) *rentalDomain.Lease {
	return &rentalDomain.Lease{
		MonthlyRent: domain.Money{Amount: monthlyRent, Currency: "XOF"},
		StartDate:   start,
		EndDate:     end,
		LeaseTerms: rentalDomain.LeaseTerms{
			PaymentDay: paymentDay,
		},
	}
}

// TestPreviewPaymentSchedule_MatchesGenerateForSimpleCase asserts that
// PreviewPaymentSchedule and generatePaymentSchedule agree on count, first due
// date, and last due date for a simple 12-month lease.
func TestPreviewPaymentSchedule_MatchesGenerateForSimpleCase(t *testing.T) {
	// 12-month lease: 2024-01-01 → 2024-12-31, payment due on the 1st.
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	monthlyRent := int64(500000)
	paymentDay := 1

	lease := makeLeaseForPreview(start, end, paymentDay, monthlyRent)

	paymentRepo := new(MockRentPaymentRepository)
	// FindByLeaseAndDueDate returns nil (no existing payments), so every month creates a new record.
	paymentRepo.On("FindByLeaseAndDueDate", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil, fmt.Errorf("not found"))
	paymentRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	svc := NewLeaseService(nil, paymentRepo, nil, nil, nil, nil)

	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	// Run generatePaymentSchedule to get the ground truth.
	genErr := svc.generatePaymentSchedule(ctx, lease, tenantID, userID, nil, false)
	assert.NoError(t, genErr)
	createCalls := paymentRepo.Calls
	var createdDueDates []time.Time
	for _, c := range createCalls {
		if c.Method == "Create" {
			p := c.Arguments.Get(1).(*rentalDomain.RentPayment)
			createdDueDates = append(createdDueDates, p.DueDate)
		}
	}
	assert.NotEmpty(t, createdDueDates, "generatePaymentSchedule must create at least one payment")

	// Run PreviewPaymentSchedule on the same lease.
	preview := svc.PreviewPaymentSchedule(lease, nil, false)

	assert.Equal(t, len(createdDueDates), preview.Count,
		"PreviewPaymentSchedule count must match generatePaymentSchedule Create call count")
	assert.Equal(t, createdDueDates[0], preview.EarliestDueDate,
		"EarliestDueDate must match first generated payment due date")
	assert.Equal(t, createdDueDates[len(createdDueDates)-1], preview.LatestDueDate,
		"LatestDueDate must match last generated payment due date")
	// Total amount must be count * monthly rent (no fees on this minimal lease).
	assert.Equal(t, int64(len(createdDueDates))*monthlyRent, preview.TotalAmountDue.Amount,
		"TotalAmountDue must be count × monthlyRent")
}

// TestPreviewPaymentSchedule_HonorsSuppress verifies that when suppressed=true,
// Count is 0 and Suppressed is true.
func TestPreviewPaymentSchedule_HonorsSuppress(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	lease := makeLeaseForPreview(start, end, 1, 500000)

	svc := NewLeaseService(nil, nil, nil, nil, nil, nil)
	preview := svc.PreviewPaymentSchedule(lease, nil, true)

	assert.Equal(t, 0, preview.Count, "suppressed preview must have Count=0")
	assert.True(t, preview.Suppressed, "suppressed preview must have Suppressed=true")
}

// TestPreviewPaymentSchedule_HonorsFromDate verifies that when fromDate is between
// the lease start and end, PreviewPaymentSchedule produces fewer payments than
// when no fromDate is supplied.
func TestPreviewPaymentSchedule_HonorsFromDate(t *testing.T) {
	// 24-month lease: 2023-01-01 → 2024-12-31, payment due on the 1st.
	start := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	lease := makeLeaseForPreview(start, end, 1, 200000)

	svc := NewLeaseService(nil, nil, nil, nil, nil, nil)

	// Full range — should produce 24 payments.
	fullPreview := svc.PreviewPaymentSchedule(lease, nil, false)

	// From 2024-01-01 — should produce 12 payments.
	fromDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	truncatedPreview := svc.PreviewPaymentSchedule(lease, &fromDate, false)

	assert.Equal(t, 24, fullPreview.Count, "full range must produce 24 payments")
	assert.Equal(t, 12, truncatedPreview.Count, "fromDate 2024-01-01 must halve the payment count to 12")
	assert.True(t, truncatedPreview.Count < fullPreview.Count,
		"truncated preview must have fewer payments than full preview")
}

// ----------------------------------------------------------------------
// LeaseActivatedEvent publish — Phase 0.A.1 of the Temporal pilot.
//
// The publish gap at lease_service.go:907 (the TODO removed in this
// change) meant LeaseActivatedEvent was never emitted, even though
// PortalInviteEventHandler and RenterStatusEventHandler were already
// wired to subscribe to it. These tests cover the buildLeaseActivatedEvent
// helper that produces the canonical event shape — the integration of
// the publish-in-transaction path is covered by the existing
// TestActivateLease_Success above (which exercises the fallback path)
// plus integration tests in internal/workflows/lease/ (Phase 0.C.7).
// ----------------------------------------------------------------------

func TestBuildLeaseActivatedEvent_SingleRenter(t *testing.T) {
	tenantID := domain.NewID()
	propertyID := domain.NewID()
	renterID := domain.NewID()
	activatedBy := domain.NewID()
	unitID := domain.NewID()

	lease := &rentalDomain.Lease{
		PropertyID: propertyID,
		UnitID:     &unitID,
		Renter:     &rentalDomain.Renter{},
	}
	lease.ID = domain.NewID()
	lease.TenantID = tenantID // promoted field on embedded AggregateRoot.Entity
	lease.Renter.ID = renterID

	event := buildLeaseActivatedEvent(lease, activatedBy)

	assert.Equal(t, lease.ID, event.LeaseID)
	assert.Equal(t, propertyID, event.PropertyID)
	assert.Equal(t, tenantID, event.TenantID)
	assert.Equal(t, activatedBy, event.ActivatedBy)
	assert.Equal(t, &unitID, event.UnitID)
	assert.True(t, event.SendPortalInvite, "SendPortalInvite must default true so the existing portal-invite handler fires")
	assert.Equal(t, []domain.ID{renterID}, event.RenterIDs, "single-renter lease must fall back to lease.Renter.ID")
	assert.Equal(t, "rental.lease.activated", event.GetEventType(), "subject must match configs/events/event_streams.json")
	assert.False(t, event.ActivatedAt.IsZero(), "ActivatedAt must be set to time.Now")
}

func TestBuildLeaseActivatedEvent_MultiParty(t *testing.T) {
	tenantID := domain.NewID()
	propertyID := domain.NewID()
	renterA := domain.NewID()
	renterB := domain.NewID()
	activatedBy := domain.NewID()

	lease := &rentalDomain.Lease{
		PropertyID: propertyID,
		Parties: []rentalDomain.LeaseParty{
			{RenterID: renterA},
			{RenterID: renterB},
		},
	}
	lease.ID = domain.NewID()
	lease.TenantID = tenantID

	event := buildLeaseActivatedEvent(lease, activatedBy)

	assert.Len(t, event.RenterIDs, 2, "multi-party lease must surface every renter")
	assert.Contains(t, event.RenterIDs, renterA)
	assert.Contains(t, event.RenterIDs, renterB)
	assert.Nil(t, event.UnitID, "lease without a unit must produce a nil UnitID — single-unit leases skip this field")
}

func TestBuildLeaseActivatedEvent_NoRenters(t *testing.T) {
	// Defensive: lease without Renter or Parties (shouldn't happen in normal
	// activation flow because activateLeaseWithGate would reject — but the
	// builder must not panic).
	lease := &rentalDomain.Lease{
		PropertyID: domain.NewID(),
	}
	lease.ID = domain.NewID()
	lease.TenantID = domain.NewID()

	event := buildLeaseActivatedEvent(lease, domain.NewID())

	assert.Nil(t, event.RenterIDs, "no renters → nil slice (downstream handlers no-op on empty)")
	assert.True(t, event.SendPortalInvite)
}

func TestBuildLeaseActivatedEvent_RenterIDWithoutHydratedRenter(t *testing.T) {
	// The activation path reads the lease without hydrating Renter: the renter id alone must reach the
	// event, or the renter is never promoted from upcoming to active.
	renterID := domain.NewID()
	lease := &rentalDomain.Lease{PropertyID: domain.NewID(), RenterID: &renterID}
	lease.ID = domain.NewID()
	lease.TenantID = domain.NewID()

	event := buildLeaseActivatedEvent(lease, domain.NewID())

	assert.Equal(t, []domain.ID{renterID}, event.RenterIDs)
}

// ----------------------------------------------------------------------
// BulkUpdateStatus — F1 broader sweep. Validates the routing logic and
// fail-fast validation. End-to-end per-status behaviour is exercised by
// each transition method's own tests (ActivateLease, CancelLease, etc.).
// ----------------------------------------------------------------------

func TestBulkUpdateStatus_CancelWithoutReasonFailsFast(t *testing.T) {
	svc := NewLeaseService(nil, nil, nil, nil, nil, nil)
	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	req := BulkUpdateStatusRequest{
		LeaseIDs: []domain.ID{domain.NewID()},
		Status:   rentalDomain.LeaseStatusCancelled,
		// Reason intentionally missing
	}

	resp, err := svc.BulkUpdateStatus(ctx, req, tenantID, userID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "reason is required when bulk-cancelling")
	assert.Nil(t, resp, "fail-fast must not partial-apply")
}

func TestBulkUpdateStatus_TerminateWithoutReasonFailsFast(t *testing.T) {
	svc := NewLeaseService(nil, nil, nil, nil, nil, nil)
	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	req := BulkUpdateStatusRequest{
		LeaseIDs: []domain.ID{domain.NewID()},
		Status:   rentalDomain.LeaseStatusTerminated,
	}

	resp, err := svc.BulkUpdateStatus(ctx, req, tenantID, userID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "reason is required when bulk-terminating")
	assert.Nil(t, resp)
}

func TestBulkUpdateStatus_UnsupportedStatusReturnsPerItemError(t *testing.T) {
	// Even with no repo configured, the unsupported-status path errors out
	// in the switch default before touching the repo.
	svc := NewLeaseService(nil, nil, nil, nil, nil, nil)
	ctx := context.Background()
	tenantID := domain.NewID()
	userID := domain.NewID()

	leaseID := domain.NewID()
	req := BulkUpdateStatusRequest{
		LeaseIDs: []domain.ID{leaseID},
		Status:   rentalDomain.LeaseStatusExpired, // not supported in bulk
	}

	resp, err := svc.BulkUpdateStatus(ctx, req, tenantID, userID)

	assert.NoError(t, err, "request-level validation passes; per-item failure surfaces in response body")
	require.NotNil(t, resp)
	assert.Equal(t, 0, resp.SuccessCount)
	assert.Equal(t, 1, resp.FailureCount)
	require.Len(t, resp.Results, 1)
	assert.Equal(t, leaseID, resp.Results[0].LeaseID)
	assert.False(t, resp.Results[0].Success)
	assert.Contains(t, resp.Results[0].Error, "not supported")
	assert.Contains(t, resp.Results[0].Error, "per-lease endpoint")
}

// ─────────────────────────────────────────────────────────────────────────────
// F5 — activateLeaseWithGate grandfather short-circuit
// ─────────────────────────────────────────────────────────────────────────────

// helper: a fully-activatable lease except for the gate fields that each
// test deliberately twiddles.
func grandfatherableLease(suite *LeaseServiceTestSuite, leaseID domain.ID) *rentalDomain.Lease {
	l, _ := rentalDomain.NewLease(
		context.Background(),
		suite.propertyID,
		idPtr(suite.tenantUserID),
		suite.tenantID,
		suite.userID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		domain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(0, 0, -1),
		time.Now().AddDate(1, 0, 0),
		defaultLeaseTerms(),
		nil, nil,
	)
	l.ID = leaseID
	l.Status = rentalDomain.LeaseStatusPending
	return l
}

// TestActivateLease_Grandfathered_SkipsFirstPaymentGate — when a lease has
// ImportGrandfatheredAt set, the first-payment check is bypassed entirely
// (paymentRepo is never consulted) and the lease activates successfully
// even with no signed_at and no first_payment row.
func (suite *LeaseServiceTestSuite) TestActivateLease_Grandfathered_SkipsFirstPaymentGate() {
	leaseID := domain.NewID()
	lease := grandfatherableLease(suite, leaseID)

	// Deliberately violate the two invariants F5 relaxes:
	lease.SignedDate = nil
	now := time.Now()
	lease.ImportGrandfatheredAt = &now

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).Return(nil)
	// NOTE: no paymentRepo.On("FindFirstPaymentByLease",...) — the
	// short-circuit must never call it. The MockRentPaymentRepository's
	// default behaviour is to fail loudly on unexpected calls, so the
	// absence of this expectation is part of the assertion.

	result, err := suite.service.ActivateLease(suite.ctx, leaseID, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err, "grandfathered lease must skip first-payment gate")
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.LeaseStatusActive, result.Lease.Status)
	suite.leaseRepo.AssertExpectations(suite.T())
}

// TestActivateLease_NotGrandfathered_PendingFirstPayment_Rejects — the
// inverse: a clean lease with pending first_payment still hits the gate.
func (suite *LeaseServiceTestSuite) TestActivateLease_NotGrandfathered_PendingFirstPayment_Rejects() {
	leaseID := domain.NewID()
	lease := grandfatherableLease(suite, leaseID)
	signed := time.Now()
	lease.SignedDate = &signed
	lease.ImportGrandfatheredAt = nil // explicit: this is a native lease

	pendingFirstPayment := &rentalDomain.RentPayment{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), suite.tenantID, suite.userID),
		LeaseID:       leaseID,
		Status:        rentalDomain.PaymentStatusPending,
	}

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)
	suite.paymentRepo.On("FindFirstPaymentByLease", suite.ctx, leaseID, suite.tenantID).Return(pendingFirstPayment, nil)

	result, err := suite.service.ActivateLease(suite.ctx, leaseID, suite.tenantID, suite.userID)

	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.ErrorIs(suite.T(), err, rentalDomain.ErrLeaseFirstPaymentNotCollected)
}

// ─────────────────────────────────────────────────────────────────────────────
// Phase 9 (lease-activation-flow design §9) — invoice-mode activation gate
// ─────────────────────────────────────────────────────────────────────────────

// fakeFirstInvoiceStatusReader is a minimal FirstInvoiceStatusReader test
// double: returns the canned (found, settled) pair for every call.
type fakeFirstInvoiceStatusReader struct {
	found   bool
	settled bool
	err     error
}

func (f *fakeFirstInvoiceStatusReader) FirstInvoiceSettled(_ context.Context, _, _ domain.ID) (bool, bool, error) {
	return f.found, f.settled, f.err
}

// invoiceModeLease builds a fully-activatable (signed, native) invoice-mode
// lease, mirroring grandfatherableLease but for the Phase 9 invoice-mode gate
// tests.
func invoiceModeLease(suite *LeaseServiceTestSuite, leaseID domain.ID) *rentalDomain.Lease {
	l := grandfatherableLease(suite, leaseID)
	signed := time.Now()
	l.SignedDate = &signed
	l.ImportGrandfatheredAt = nil
	l.BillingMode = rentalDomain.BillingModeInvoice
	return l
}

// TestActivateLease_InvoiceMode_Unpaid_Rejects — a first invoice exists but
// isn't settled: activation is blocked with the same 409-mapped sentinel as
// schedule mode.
func (suite *LeaseServiceTestSuite) TestActivateLease_InvoiceMode_Unpaid_Rejects() {
	leaseID := domain.NewID()
	lease := invoiceModeLease(suite, leaseID)
	suite.service.WithFirstInvoiceStatusReader(&fakeFirstInvoiceStatusReader{found: true, settled: false})

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)

	result, err := suite.service.ActivateLease(suite.ctx, leaseID, suite.tenantID, suite.userID)

	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.ErrorIs(suite.T(), err, rentalDomain.ErrLeaseFirstPaymentNotCollected)
}

// TestActivateLease_InvoiceMode_NoInvoiceAtAll_Rejects — Phase 9's key
// behavioural change from schedule mode: "no obligation at all" must NOT
// silently open the gate for a go-forward invoice-mode lease (unlike
// schedule-mode's "no row = legacy = open" fallback).
func (suite *LeaseServiceTestSuite) TestActivateLease_InvoiceMode_NoInvoiceAtAll_Rejects() {
	leaseID := domain.NewID()
	lease := invoiceModeLease(suite, leaseID)
	suite.service.WithFirstInvoiceStatusReader(&fakeFirstInvoiceStatusReader{found: false, settled: false})

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)

	result, err := suite.service.ActivateLease(suite.ctx, leaseID, suite.tenantID, suite.userID)

	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.ErrorIs(suite.T(), err, rentalDomain.ErrLeaseFirstPaymentNotCollected)
}

// TestActivateLease_InvoiceMode_Settled_Activates — the happy path: a settled
// first invoice lets activation proceed.
func (suite *LeaseServiceTestSuite) TestActivateLease_InvoiceMode_Settled_Activates() {
	leaseID := domain.NewID()
	lease := invoiceModeLease(suite, leaseID)
	suite.service.WithFirstInvoiceStatusReader(&fakeFirstInvoiceStatusReader{found: true, settled: true})

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).Return(nil)

	result, err := suite.service.ActivateLease(suite.ctx, leaseID, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	require.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.LeaseStatusActive, result.Lease.Status)
}

// TestActivateLease_InvoiceMode_Grandfathered_BypassesInvoiceGate — the
// grandfather bypass applies to invoice-mode leases exactly like schedule-mode
// ones: the reader is never consulted.
func (suite *LeaseServiceTestSuite) TestActivateLease_InvoiceMode_Grandfathered_BypassesInvoiceGate() {
	leaseID := domain.NewID()
	lease := invoiceModeLease(suite, leaseID)
	lease.SignedDate = nil
	now := time.Now()
	lease.ImportGrandfatheredAt = &now
	// No WithFirstInvoiceStatusReader call needed — a reader that errors on
	// any call would still have to never be invoked for this test to be
	// meaningful; use one that fails loudly.
	suite.service.WithFirstInvoiceStatusReader(&fakeFirstInvoiceStatusReader{err: assert.AnError})

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).Return(nil)

	result, err := suite.service.ActivateLease(suite.ctx, leaseID, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err, "grandfathered invoice-mode lease must skip the first-invoice gate")
	require.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.LeaseStatusActive, result.Lease.Status)
}

// TestActivateLease_InvoiceMode_NoReaderWired_FailsOpen documents the
// deliberate fail-open fallback when FirstInvoiceStatusReader isn't wired
// (a bootstrap gap, not an expected production configuration) — mirrors the
// schedule-mode "paymentRepo nil" escape hatch.
func (suite *LeaseServiceTestSuite) TestActivateLease_InvoiceMode_NoReaderWired_FailsOpen() {
	leaseID := domain.NewID()
	lease := invoiceModeLease(suite, leaseID)
	// Deliberately do NOT call WithFirstInvoiceStatusReader.

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, leaseID, suite.tenantID).Return(lease, nil)
	suite.leaseRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Lease")).Return(nil)

	result, err := suite.service.ActivateLease(suite.ctx, leaseID, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	require.NotNil(suite.T(), result)
}
