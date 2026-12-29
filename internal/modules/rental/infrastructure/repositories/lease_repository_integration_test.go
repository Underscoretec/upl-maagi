//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

type LeaseRepositoryIntegrationTestSuite struct {
	suite.Suite
	IntegrationTestSuite
	repository rentalDomain.LeaseRepository
	// renterRepo (pgx) seeds the renter fixtures a few tests need.
	renterRepo rentalDomain.RenterProfileRepository
}

func (suite *LeaseRepositoryIntegrationTestSuite) SetupSuite() {
	suite.IntegrationTestSuite.SetupSuite(suite.T())
	suite.repository = NewLeaseRepository(suite.Pool)
	suite.renterRepo = NewRenterProfileRepository(suite.Pool)
	// Methods that scope via the ambient RLS context (GetByID/Delete) read the
	// tenant from ctx — supply it as the app request context would.
	suite.IntegrationTestSuite.Ctx = database.ContextWithTenant(context.Background(), suite.TenantID.String())
}

func (suite *LeaseRepositoryIntegrationTestSuite) TearDownSuite() {
	suite.IntegrationTestSuite.TearDownSuite(suite.T())
}

func (suite *LeaseRepositoryIntegrationTestSuite) SetupTest() {
	suite.IntegrationTestSuite.SetupTest(suite.T())
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestCreate_Success() {
	// Create test data
	tenantProfile, err := CreateTestRenterProfile(domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	// Verify renter profile first
	err = VerifyTestRenterProfile(tenantProfile, suite.UserID)
	require.NoError(suite.T(), err)

	lease, err := suite.mkLease(domain.NewID(), *tenantProfile.UserID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	// Create the lease
	err = suite.repository.Create(suite.Ctx, lease)
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), lease.ID.IsEmpty())
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestCreate_DuplicateActiveLeaseError() {
	propertyID := domain.NewID()
	tenantUserID := domain.NewID()
	// The duplicate-active-lease guard is scoped to unit_id and only fires when
	// unit_id is set (matches the repository check), so both leases share a unit.
	unitID := domain.NewID()
	// fk_leases_unit → property.units: seed the shared unit (+ its property).
	require.NoError(suite.T(), suite.mkUnit(unitID, propertyID, suite.TenantID))

	// Create first lease
	lease1, err := suite.mkLease(propertyID, tenantUserID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	lease1.UnitID = &unitID

	// Activate first lease
	lease1.StartDate = time.Now().AddDate(0, 0, -1) // Start yesterday
	err = lease1.Sign(suite.UserID, "contract-url-1")
	require.NoError(suite.T(), err)
	err = lease1.Activate(suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, lease1)
	require.NoError(suite.T(), err)

	// Try to create second active lease for the same unit
	lease2, err := suite.mkLease(propertyID, tenantUserID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	lease2.UnitID = &unitID

	lease2.StartDate = time.Now().AddDate(0, 0, -1)
	err = lease2.Sign(suite.UserID, "contract-url-2")
	require.NoError(suite.T(), err)
	err = lease2.Activate(suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, lease2)
	assert.Error(suite.T(), err)
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestGetByIDWithTenant_Success() {
	// Create and save lease
	lease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, lease)
	require.NoError(suite.T(), err)

	// Retrieve lease
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)
	assert.Equal(suite.T(), lease.ID, found.ID)
	assert.Equal(suite.T(), lease.TenantID, found.TenantID)
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestGetByIDWithTenant_NotFound() {
	nonExistentID := domain.NewID()

	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, nonExistentID, suite.TenantID)
	assert.Error(suite.T(), err)
	assert.True(suite.T(), err != nil)
	assert.Nil(suite.T(), found)
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestGetByIDWithTenant_WrongTenant() {
	// Create lease for different tenant
	differentTenantID := domain.NewID()
	lease, err := suite.mkLease(domain.NewID(), domain.NewID(), differentTenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, lease)
	require.NoError(suite.T(), err)

	// Try to access with wrong tenant
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	assert.Error(suite.T(), err)
	assert.True(suite.T(), err != nil)
	assert.Nil(suite.T(), found)
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestUpdate_Success() {
	// Create and save lease
	lease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, lease)
	require.NoError(suite.T(), err)

	// Update lease
	newMonthlyRent := domain.Money{Amount: 600000, Currency: "XOF"}
	lease.MonthlyRent = newMonthlyRent

	err = suite.repository.Update(suite.Ctx, lease)
	assert.NoError(suite.T(), err)

	// Verify update
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), newMonthlyRent.Amount, found.MonthlyRent.Amount)
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestGetActiveLeasesByProperty_Success() {
	propertyID := domain.NewID()

	// Create active lease
	activeLease, err := suite.mkLease(propertyID, domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	activeLease.StartDate = time.Now().AddDate(0, 0, -1) // Yesterday
	err = activeLease.Sign(suite.UserID, "contract-url")
	require.NoError(suite.T(), err)
	err = activeLease.Activate(suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, activeLease)
	require.NoError(suite.T(), err)

	// Create terminated lease for same property
	terminatedLease, err := suite.mkLease(propertyID, domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	terminatedLease.StartDate = time.Now().AddDate(0, -6, 0) // 6 months ago
	err = terminatedLease.Sign(suite.UserID, "contract-url-2")
	require.NoError(suite.T(), err)
	err = terminatedLease.Activate(suite.UserID)
	require.NoError(suite.T(), err)
	err = terminatedLease.Terminate(suite.UserID, "Test termination", time.Now().AddDate(0, 0, 1), 30)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, terminatedLease)
	require.NoError(suite.T(), err)

	// Get active leases by status first, then filter by property
	allActiveLeases, err := suite.repository.FindActiveLeases(suite.Ctx, suite.TenantID)
	assert.NoError(suite.T(), err)

	// Filter active leases for this specific property
	var activeLeases []*rentalDomain.Lease
	for _, lease := range allActiveLeases {
		if lease.PropertyID == propertyID {
			activeLeases = append(activeLeases, lease)
		}
	}

	assert.Len(suite.T(), activeLeases, 1)
	assert.Equal(suite.T(), activeLease.ID, activeLeases[0].ID)
	assert.Equal(suite.T(), rentalDomain.LeaseStatusActive, activeLeases[0].Status)
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestGetLeasesByTenant_Success() {
	tenantUserID := domain.NewID()

	// Create multiple leases for same tenant
	lease1, err := suite.mkLease(domain.NewID(), tenantUserID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	lease2, err := suite.mkLease(domain.NewID(), tenantUserID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	// Create lease for different tenant
	differentTenantUserID := domain.NewID()
	lease3, err := suite.mkLease(domain.NewID(), differentTenantUserID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, lease1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, lease2)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, lease3)
	require.NoError(suite.T(), err)

	// Get leases by tenant
	leases, err := suite.repository.FindByTenant(suite.Ctx, tenantUserID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), leases, 2)

	// Verify all leases belong to the tenant
	for _, lease := range leases {
		require.NotNil(suite.T(), lease.RenterID)
		assert.Equal(suite.T(), tenantUserID, *lease.RenterID)
	}
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestGetLeasesByTenant_Pagination() {
	tenantUserID := domain.NewID()

	// Create 3 leases
	for i := 0; i < 3; i++ {
		lease, err := suite.mkLease(domain.NewID(), tenantUserID, suite.TenantID, suite.UserID)
		require.NoError(suite.T(), err)
		err = suite.repository.Create(suite.Ctx, lease)
		require.NoError(suite.T(), err)
	}

	// Test pagination - using List method
	allLeases, err := suite.repository.List(suite.Ctx, suite.TenantID, 0, 10)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), allLeases, 3)
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestGetLeasesByLandlord_Success() {
	// TODO: This test requires property infrastructure to be set up.
	// FindByLandlord now joins with properties table to get leases by owner.
	// Skipping until property test helpers are added to integration test suite.
	suite.T().Skip("Test requires property creation infrastructure - landlord is now derived from property owner")
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestGetLeasesByStatus_Success() {
	// Create leases with different statuses
	activeLease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	activeLease.StartDate = time.Now().AddDate(0, 0, -1)
	err = activeLease.Sign(suite.UserID, "contract-url")
	require.NoError(suite.T(), err)
	err = activeLease.Activate(suite.UserID)
	require.NoError(suite.T(), err)

	pendingLease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, activeLease)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, pendingLease)
	require.NoError(suite.T(), err)

	// Get active leases
	activeLeases, err := suite.repository.FindByStatus(suite.Ctx, rentalDomain.LeaseStatusActive, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), activeLeases, 1)
	assert.Equal(suite.T(), rentalDomain.LeaseStatusActive, activeLeases[0].Status)

	// Get pending leases
	pendingLeases, err := suite.repository.FindByStatus(suite.Ctx, rentalDomain.LeaseStatusDraft, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), pendingLeases, 1)
	assert.Equal(suite.T(), rentalDomain.LeaseStatusDraft, pendingLeases[0].Status)
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestGetExpiringLeases_Success() {
	now := time.Now()

	// Create lease expiring soon
	expiringLease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	expiringLease.StartDate = now.AddDate(0, 0, -30) // Started 30 days ago
	expiringLease.EndDate = now.AddDate(0, 0, 15)    // Expires in 15 days
	err = expiringLease.Sign(suite.UserID, "contract-url")
	require.NoError(suite.T(), err)
	err = expiringLease.Activate(suite.UserID)
	require.NoError(suite.T(), err)

	// Create lease not expiring soon
	farLease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	farLease.StartDate = now.AddDate(0, 0, -30)
	farLease.EndDate = now.AddDate(0, 6, 0) // Expires in 6 months
	err = farLease.Sign(suite.UserID, "contract-url")
	require.NoError(suite.T(), err)
	err = farLease.Activate(suite.UserID)
	require.NoError(suite.T(), err)

	// Create a lease that's already past its end_date but whose status was
	// never transitioned off 'active' (status drift happens in practice — e.g.
	// nothing has run the expiry sweep yet). FindExpiringLeases must exclude
	// it: "expiring soon" means still ahead of us, not already behind us.
	alreadyExpiredLease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	alreadyExpiredLease.StartDate = now.AddDate(-1, 0, 0)
	alreadyExpiredLease.EndDate = now.AddDate(0, 0, -5) // ended 5 days ago
	alreadyExpiredLease.Status = rentalDomain.LeaseStatusActive

	err = suite.repository.Create(suite.Ctx, expiringLease)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, farLease)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, alreadyExpiredLease)
	require.NoError(suite.T(), err)

	// Get expiring leases (within 30 days)
	expiringLeases, err := suite.repository.FindExpiringLeases(suite.Ctx, 30, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), expiringLeases, 1, "must exclude both the far-future lease and the already-expired one")
	assert.Equal(suite.T(), expiringLease.ID, expiringLeases[0].ID)
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestSearchLeases_Success() {
	// Create test leases with different characteristics
	lease1, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	lease1.MonthlyRent = domain.Money{Amount: 500000, Currency: "XOF"}
	lease1.StartDate = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	// End in the future so Activate() succeeds; the date-range assertion below
	// only checks StartDate (2025-01-01).
	lease1.EndDate = time.Now().AddDate(2, 0, 0)
	err = lease1.Sign(suite.UserID, "contract-url")
	require.NoError(suite.T(), err)
	err = lease1.Activate(suite.UserID)
	require.NoError(suite.T(), err)

	lease2, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	lease2.MonthlyRent = domain.Money{Amount: 800000, Currency: "XOF"}
	lease2.StartDate = time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	lease2.EndDate = time.Date(2025, 5, 31, 23, 59, 59, 0, time.UTC)

	err = suite.repository.Create(suite.Ctx, lease1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, lease2)
	require.NoError(suite.T(), err)

	// Test search by status
	criteria := rentalDomain.LeaseSearchCriteria{
		TenantID: suite.TenantID,
		Status:   &[]rentalDomain.LeaseStatus{rentalDomain.LeaseStatusActive}[0],
		Limit:    10,
		Offset:   0,
	}

	leases, err := suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), leases, 1)
	assert.Equal(suite.T(), rentalDomain.LeaseStatusActive, leases[0].Status)

	// Test search by rent range
	minRent := int64(400000)
	maxRent := int64(600000)
	criteria = rentalDomain.LeaseSearchCriteria{
		TenantID: suite.TenantID,
		MinRent:  &minRent,
		MaxRent:  &maxRent,
		Limit:    10,
		Offset:   0,
	}

	leases, err = suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), leases, 1)
	assert.Equal(suite.T(), int64(500000), leases[0].MonthlyRent.Amount)

	// Test search by date range - only search for active leases starting from 2025
	startDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	activeStatus := rentalDomain.LeaseStatusActive
	criteria = rentalDomain.LeaseSearchCriteria{
		TenantID:  suite.TenantID,
		StartDate: &startDate,
		Status:    &activeStatus, // Only search for active leases
		Limit:     10,
		Offset:    0,
	}

	leases, err = suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), leases, 1)
	assert.True(suite.T(), leases[0].StartDate.Equal(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)))
	assert.Equal(suite.T(), rentalDomain.LeaseStatusActive, leases[0].Status)
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestSearchLeases_WithPropertyFilter() {
	propertyID := domain.NewID()

	// Create leases for specific property
	lease1, err := suite.mkLease(propertyID, domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	lease2, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, lease1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, lease2)
	require.NoError(suite.T(), err)

	// Search by property ID
	criteria := rentalDomain.LeaseSearchCriteria{
		TenantID:   suite.TenantID,
		PropertyID: &propertyID,
		Limit:      10,
		Offset:     0,
	}

	leases, err := suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), leases, 1)
	assert.Equal(suite.T(), propertyID, leases[0].PropertyID)
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestSearchLeases_WithSorting() {
	// Create leases with different creation dates
	lease1, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	lease2, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, lease1)
	require.NoError(suite.T(), err)

	// Small delay to ensure different timestamps
	time.Sleep(10 * time.Millisecond)

	err = suite.repository.Create(suite.Ctx, lease2)
	require.NoError(suite.T(), err)

	// Search with descending sort by created_at
	sortBy := "created_at"
	sortOrder := "desc"
	criteria := rentalDomain.LeaseSearchCriteria{
		TenantID:  suite.TenantID,
		SortBy:    sortBy,
		SortOrder: sortOrder,
		Limit:     10,
		Offset:    0,
	}

	leases, err := suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), leases, 2)

	// Verify ordering (lease2 should be first as it was created later)
	assert.Equal(suite.T(), lease2.ID, leases[0].ID)
	assert.Equal(suite.T(), lease1.ID, leases[1].ID)
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestDelete_Success() {
	// Create and save lease
	lease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, lease)
	require.NoError(suite.T(), err)

	// Delete the lease
	err = suite.repository.Delete(suite.Ctx, lease.ID)
	assert.NoError(suite.T(), err)

	// Verify it's deleted
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	assert.Error(suite.T(), err)
	assert.True(suite.T(), err != nil)
	assert.Nil(suite.T(), found)
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestDelete_WrongTenant() {
	// Create lease for different tenant
	differentTenantID := domain.NewID()
	lease, err := suite.mkLease(domain.NewID(), domain.NewID(), differentTenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, lease)
	require.NoError(suite.T(), err)

	// Try to delete with wrong tenant - this won't error but won't delete anything
	err = suite.repository.Delete(suite.Ctx, lease.ID)
	assert.NoError(suite.T(), err) // Delete won't error even if no rows affected
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestTransactionRollback() {
	lease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	// Open a pgx tx, enlist Create into it via ctx, then roll back. The repo's
	// InTenantTx enlists the ambient tx rather than opening its own, so the
	// rollback must discard the insert.
	tx, err := suite.Pool.Begin(suite.Ctx)
	require.NoError(suite.T(), err)
	txCtx := database.WithPgxTx(suite.Ctx, tx)

	err = suite.repository.Create(txCtx, lease)
	require.NoError(suite.T(), err)

	require.NoError(suite.T(), tx.Rollback(suite.Ctx))

	// Verify lease was not saved
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, lease.ID, suite.TenantID)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), found)
}

func (suite *LeaseRepositoryIntegrationTestSuite) TestConcurrentCreateDifferentProperties() {
	propertyID1 := domain.NewID()
	propertyID2 := domain.NewID()

	// Create two leases for different properties concurrently
	lease1, err := suite.mkLease(propertyID1, domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	lease2, err := suite.mkLease(propertyID2, domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	// Both should succeed
	err1 := suite.repository.Create(suite.Ctx, lease1)
	err2 := suite.repository.Create(suite.Ctx, lease2)

	assert.NoError(suite.T(), err1)
	assert.NoError(suite.T(), err2)
}

// TestCompanyRenterName_ListWithFilters verifies that leases belonging to company-type
// renters return the company name (not blank) in the renter_name column, and that
// individual-renter leases still return first_name + last_name.
func (suite *LeaseRepositoryIntegrationTestSuite) TestCompanyRenterName_ListWithFilters() {
	// Insert a company-type renter directly into the database
	companyName := "Acme Corporation"
	companyRenter, err := rentalDomain.NewCompanyRenter(
		nil,
		rentalDomain.RenterTypeCompany,
		companyName,
		nil,
		nil,
		"acme@example.com",
		"771234567",
		suite.TenantID,
		suite.UserID,
	)
	require.NoError(suite.T(), err)

	err = suite.renterRepo.Create(suite.Ctx, companyRenter)
	require.NoError(suite.T(), err)

	// Create a lease for the company renter
	lease, err := rentalDomain.NewLease(
		suite.Ctx,
		domain.NewID(),
		&companyRenter.ID,
		suite.TenantID,
		suite.UserID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		domain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(0, 0, 1),
		time.Now().AddDate(1, 0, 0),
		&rentalDomain.LeaseTerms{
			PaymentDay:              1,
			GracePeriodDays:         5,
			LateFeePercentage:       500,
			RenewalNoticePeriodDays: 30,
			MaxOccupants:            4,
			AutoRenewal:             false,
			PetsAllowed:             false,
			SmokingAllowed:          false,
			UtilitiesIncluded:       []string{},
			EarlyTerminationAllowed: true,
			TerminationNoticeDays:   30,
		},
		nil,
		nil,
	)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, lease)
	require.NoError(suite.T(), err)

	// ListWithFilters must return the company name — not blank
	leases, err := suite.repository.ListWithFilters(suite.Ctx, suite.TenantID, nil, 0, 10)
	require.NoError(suite.T(), err)
	require.Len(suite.T(), leases, 1)
	require.NotNil(suite.T(), leases[0].RenterName, "company-type renter_name must not be nil")
	assert.Equal(suite.T(), companyName, *leases[0].RenterName,
		"company-type renter_name must equal company_name, not blank")
	assert.Nil(suite.T(), leases[0].RenterSalutation,
		"a company renter carries no title beside its name")
}

// TestCompanyRenterSearch_ListWithFilters verifies that searching by company name
// finds the lease (previously broken because CONCAT(first_name,last_name) is blank
// for company renters).
func (suite *LeaseRepositoryIntegrationTestSuite) TestCompanyRenterSearch_ListWithFilters() {
	companyName := "Butler Homes Ltd"
	companyRenter, err := rentalDomain.NewCompanyRenter(
		nil,
		rentalDomain.RenterTypeCompany,
		companyName,
		nil,
		nil,
		"butler@example.com",
		"771234568",
		suite.TenantID,
		suite.UserID,
	)
	require.NoError(suite.T(), err)

	err = suite.renterRepo.Create(suite.Ctx, companyRenter)
	require.NoError(suite.T(), err)

	lease, err := suite.mkLease(domain.NewID(), companyRenter.ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, lease)
	require.NoError(suite.T(), err)

	// Search by a substring of the company name
	searchTerm := "Butler"
	filters := &rentalDomain.LeaseListFilters{Search: &searchTerm}

	leases, err := suite.repository.ListWithFilters(suite.Ctx, suite.TenantID, filters, 0, 10)
	require.NoError(suite.T(), err)
	assert.Len(suite.T(), leases, 1, "search by company name must find the company-renter lease")

	count, err := suite.repository.CountWithFilters(suite.Ctx, suite.TenantID, filters)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(1), count, "CountWithFilters must also count company-renter leases")
}

// TestFrenchRenterSearch_ListWithFilters verifies that search ignores accents,
// case, apostrophes and hyphens, and treats LIKE wildcards literally.
func (suite *LeaseRepositoryIntegrationTestSuite) TestFrenchRenterSearch_ListWithFilters() {
	renter, err := rentalDomain.NewRenter(
		nil,
		"Jean-Marc",
		"N’Guessan Kouamé",
		"jm.nguessan@example.com",
		"771234570",
		suite.TenantID,
		suite.UserID,
	)
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), suite.renterRepo.Create(suite.Ctx, renter))

	lease, err := suite.mkLease(domain.NewID(), renter.ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, lease))

	for term, want := range map[string]int{
		"kouame":             1,
		"KOUAMÉ":             1,
		"nguessan":           1,
		"N'Guessan":          1,
		"jean marc":          1,
		"jean marc nguessan": 1,
		"_":                  0,
		"%":                  0,
	} {
		term := term
		filters := &rentalDomain.LeaseListFilters{Search: &term}
		leases, err := suite.repository.ListWithFilters(suite.Ctx, suite.TenantID, filters, 0, 10)
		require.NoError(suite.T(), err)
		assert.Len(suite.T(), leases, want, "search %q", term)
		count, err := suite.repository.CountWithFilters(suite.Ctx, suite.TenantID, filters)
		require.NoError(suite.T(), err)
		assert.Equal(suite.T(), int64(want), count, "count for search %q", term)
	}
}

// TestIndividualRenterName_ListWithFilters verifies the existing individual-renter path
// still returns first_name + last_name correctly after the SQL change.
func (suite *LeaseRepositoryIntegrationTestSuite) TestIndividualRenterName_ListWithFilters() {
	// Create an individual renter via the existing helper (NewRenter)
	individualRenter, err := rentalDomain.NewRenter(
		nil,
		"Alice",
		"Smith",
		"alice.smith@example.com",
		"771234569",
		suite.TenantID,
		suite.UserID,
	)
	require.NoError(suite.T(), err)

	err = suite.renterRepo.Create(suite.Ctx, individualRenter)
	require.NoError(suite.T(), err)

	lease, err := suite.mkLease(domain.NewID(), individualRenter.ID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, lease)
	require.NoError(suite.T(), err)

	leases, err := suite.repository.ListWithFilters(suite.Ctx, suite.TenantID, nil, 0, 10)
	require.NoError(suite.T(), err)
	require.Len(suite.T(), leases, 1)
	require.NotNil(suite.T(), leases[0].RenterName, "individual-renter renter_name must not be nil")
	assert.Equal(suite.T(), "Alice Smith", *leases[0].RenterName,
		"individual-renter renter_name must be first_name + last_name")
}

// TestListWithFilters_ExpiringInDays verifies GET /leases?expiring_in_days=N's
// backing filter: only active leases with end_date in [today, today+N] match —
// not a far-future active lease, and not an active lease that's already past
// its end_date (status drift). This is the same bounded window FindExpiringLeases
// uses, exercised here through the generic list-filter path instead.
func (suite *LeaseRepositoryIntegrationTestSuite) TestListWithFilters_ExpiringInDays() {
	now := time.Now()

	inWindow, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	inWindow.StartDate = now.AddDate(0, 0, -30)
	inWindow.EndDate = now.AddDate(0, 0, 10) // within 60 days
	inWindow.Status = rentalDomain.LeaseStatusActive
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, inWindow))

	farFuture, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	farFuture.StartDate = now.AddDate(0, 0, -30)
	farFuture.EndDate = now.AddDate(0, 6, 0) // 6 months out — not in a 60-day window
	farFuture.Status = rentalDomain.LeaseStatusActive
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, farFuture))

	alreadyExpired, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	alreadyExpired.StartDate = now.AddDate(-1, 0, 0)
	alreadyExpired.EndDate = now.AddDate(0, 0, -5) // ended 5 days ago, status still active
	alreadyExpired.Status = rentalDomain.LeaseStatusActive
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, alreadyExpired))

	sixty := 60
	filters := &rentalDomain.LeaseListFilters{ExpiringInDays: &sixty}

	leases, err := suite.repository.ListWithFilters(suite.Ctx, suite.TenantID, filters, 0, 10)
	require.NoError(suite.T(), err)
	require.Len(suite.T(), leases, 1, "only the in-window active lease should match expiring_in_days=60")
	assert.Equal(suite.T(), inWindow.ID, leases[0].ID)

	count, err := suite.repository.CountWithFilters(suite.Ctx, suite.TenantID, filters)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(1), count, "CountWithFilters must match ListWithFilters' length (pagination correctness)")
}

// TestListWithFilters_NeedsAttention verifies GET /leases?needs_attention=true's
// backing filter is the single OR'd predicate (expiring within 60 days AND
// active) OR draft — and that CountWithFilters' count always equals the actual
// list length (the bug being fixed: the count and the filtered list used to
// disagree because they were computed by different, inconsistent rules).
func (suite *LeaseRepositoryIntegrationTestSuite) TestListWithFilters_NeedsAttention() {
	now := time.Now()

	expiringSoon, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	expiringSoon.StartDate = now.AddDate(0, 0, -30)
	expiringSoon.EndDate = now.AddDate(0, 0, 10)
	expiringSoon.Status = rentalDomain.LeaseStatusActive
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, expiringSoon))

	draft, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	draft.EndDate = now.AddDate(1, 0, 0) // far future — only status=draft should qualify it
	draft.Status = rentalDomain.LeaseStatusDraft
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, draft))

	comfortablyActive, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	comfortablyActive.StartDate = now.AddDate(0, 0, -30)
	comfortablyActive.EndDate = now.AddDate(0, 6, 0)
	comfortablyActive.Status = rentalDomain.LeaseStatusActive
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, comfortablyActive))

	terminated, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	terminated.EndDate = now.AddDate(0, 0, 10) // would be "expiring soon" if it were active
	terminated.Status = rentalDomain.LeaseStatusTerminated
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, terminated))

	needsAttention := true
	filters := &rentalDomain.LeaseListFilters{NeedsAttention: &needsAttention}

	leases, err := suite.repository.ListWithFilters(suite.Ctx, suite.TenantID, filters, 0, 10)
	require.NoError(suite.T(), err)
	gotIDs := map[domain.ID]bool{}
	for _, l := range leases {
		gotIDs[l.ID] = true
	}
	assert.True(suite.T(), gotIDs[expiringSoon.ID], "expiring-soon active lease must be included")
	assert.True(suite.T(), gotIDs[draft.ID], "draft lease must be included regardless of end_date")
	assert.False(suite.T(), gotIDs[comfortablyActive.ID], "active lease not expiring soon must be excluded")
	assert.False(suite.T(), gotIDs[terminated.ID], "terminated lease must be excluded even if its end_date is in the window")
	assert.Len(suite.T(), leases, 2)

	count, err := suite.repository.CountWithFilters(suite.Ctx, suite.TenantID, filters)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(len(leases)), count, "needs_attention count must equal the filtered list length")
}

// TestGetLeaseStats verifies the tenant-wide KPI counts, in particular that
// expiring_soon uses the same bounded 60-day window as the list filters above
// (excluding an already-expired-but-still-active lease and a far-future one).
func (suite *LeaseRepositoryIntegrationTestSuite) TestGetLeaseStats() {
	now := time.Now()

	expiringSoon, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	expiringSoon.EndDate = now.AddDate(0, 0, 10)
	expiringSoon.Status = rentalDomain.LeaseStatusActive
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, expiringSoon))

	comfortablyActive, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	comfortablyActive.EndDate = now.AddDate(0, 6, 0)
	comfortablyActive.Status = rentalDomain.LeaseStatusActive
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, comfortablyActive))

	alreadyExpiredButActive, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	alreadyExpiredButActive.EndDate = now.AddDate(0, 0, -5)
	alreadyExpiredButActive.Status = rentalDomain.LeaseStatusActive
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, alreadyExpiredButActive))

	draft, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	draft.Status = rentalDomain.LeaseStatusDraft
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, draft))

	expired, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	expired.Status = rentalDomain.LeaseStatusExpired
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, expired))

	terminated, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	terminated.Status = rentalDomain.LeaseStatusTerminated
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, terminated))

	stats, err := suite.repository.GetLeaseStats(suite.Ctx, suite.TenantID)
	require.NoError(suite.T(), err)

	assert.Equal(suite.T(), int64(6), stats.Total)
	assert.Equal(suite.T(), int64(3), stats.Active) // expiringSoon + comfortablyActive + alreadyExpiredButActive
	assert.Equal(suite.T(), int64(1), stats.Draft)
	assert.Equal(suite.T(), int64(1), stats.ExpiringSoon, "expiring_soon must count only the bounded-window active lease")
	assert.Equal(suite.T(), int64(1), stats.Expired)
	assert.Equal(suite.T(), int64(1), stats.Terminated)
}

func TestLeaseRepositoryIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(LeaseRepositoryIntegrationTestSuite))
}

// TestLeaseParties_PersonAndRenterPartiesAreSaved: lease parties are saved in their own table (a renter or
// a named person who is not a renter), read back with the lease (GetByID loads them), and their details
// updated.
func (suite *LeaseRepositoryIntegrationTestSuite) TestLeaseParties_PersonAndRenterPartiesAreSaved() {
	lease, err := suite.mkLease(domain.NewID(), domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), suite.repository.Create(suite.Ctx, lease))
	writer := suite.repository.(interface {
		CreateLeaseParty(context.Context, *rentalDomain.LeaseParty) error
		UpdateLeasePartyDetails(context.Context, *rentalDomain.LeaseParty) (bool, error)
	})

	occupant, err := rentalDomain.NewLeasePersonParty(suite.TenantID, lease.ID, suite.UserID, rentalDomain.PartyRoleOccupant, "mr", "Paul Yao", "+2250701020304", "paul@example.test")
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), writer.CreateLeaseParty(suite.Ctx, occupant))

	renter, err := CreateTestRenterProfile(domain.NewID(), suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), suite.renterRepo.Create(suite.Ctx, renter))
	payer, err := rentalDomain.NewLeaseParty(suite.TenantID, lease.ID, renter.ID, suite.UserID, rentalDomain.PartyRoleThirdPartyPayer)
	require.NoError(suite.T(), err)
	require.NoError(suite.T(), writer.CreateLeaseParty(suite.Ctx, payer))

	found, err := suite.repository.GetByID(suite.Ctx, lease.ID)
	require.NoError(suite.T(), err)
	require.Len(suite.T(), found.Parties, 2)
	byRole := map[rentalDomain.PartyRole]rentalDomain.LeaseParty{}
	for _, p := range found.Parties {
		byRole[p.Role] = p
	}
	assert.Equal(suite.T(), "Paul Yao", byRole[rentalDomain.PartyRoleOccupant].FullName)
	assert.True(suite.T(), byRole[rentalDomain.PartyRoleOccupant].RenterID.IsEmpty(), "a person party has no renter")
	assert.Equal(suite.T(), renter.ID, byRole[rentalDomain.PartyRoleThirdPartyPayer].RenterID)

	occupant.Role = rentalDomain.PartyRoleAuthorizedSignatory
	occupant.Phone = "+2250799999999"
	ok, err := writer.UpdateLeasePartyDetails(suite.Ctx, occupant)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), ok)
	found, err = suite.repository.GetByID(suite.Ctx, lease.ID)
	require.NoError(suite.T(), err)
	for _, p := range found.Parties {
		if p.ID == occupant.ID {
			assert.Equal(suite.T(), rentalDomain.PartyRoleAuthorizedSignatory, p.Role)
			assert.Equal(suite.T(), "+2250799999999", p.Phone)
		}
	}
}
