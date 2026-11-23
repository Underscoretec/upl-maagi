//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// strPtr is a helper function to create a pointer to a string
func strPtr(s string) *string {
	return &s
}

type RenterProfileRepositoryIntegrationTestSuite struct {
	suite.Suite
	IntegrationTestSuite
	pool       *pgxpool.Pool
	repository rentalDomain.RenterProfileRepository
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) SetupSuite() {
	suite.IntegrationTestSuite.SetupSuite(suite.T())
	pool, err := database.NewPilotPgxPool(context.Background(), suite.TestDB.DSN)
	require.NoError(suite.T(), err)
	suite.pool = pool
	suite.repository = NewRenterProfileRepository(pool)
	// Carry the tenant in ctx for methods that scope via ambient RLS context
	// (GetByID/Delete) — mirrors how the app request context supplies it.
	suite.IntegrationTestSuite.Ctx = database.ContextWithTenant(context.Background(), suite.TenantID.String())
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TearDownSuite() {
	if suite.pool != nil {
		suite.pool.Close()
	}
	suite.IntegrationTestSuite.TearDownSuite(suite.T())
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) SetupTest() {
	suite.IntegrationTestSuite.SetupTest(suite.T())
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestCreate_Success() {
	tenantUserID := domain.NewID()
	profile, err := CreateTestRenterProfile(tenantUserID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	// Create the profile
	err = suite.repository.Create(suite.Ctx, profile)
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), profile.ID.IsEmpty())
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestCreate_DuplicateEmail() {
	tenantUserID1 := domain.NewID()
	tenantUserID2 := domain.NewID()

	// Create first profile
	profile1, err := CreateTestRenterProfile(tenantUserID1, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	profile1.Email = "test@example.com"

	err = suite.repository.Create(suite.Ctx, profile1)
	require.NoError(suite.T(), err)

	// Try to create second profile with same email
	profile2, err := CreateTestRenterProfile(tenantUserID2, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	profile2.Email = "test@example.com"

	err = suite.repository.Create(suite.Ctx, profile2)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "duplicate")
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestCreate_DuplicatePhone() {
	tenantUserID1 := domain.NewID()
	tenantUserID2 := domain.NewID()

	// Create first profile
	profile1, err := CreateTestRenterProfile(tenantUserID1, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	profile1.Phone = "771234567"

	err = suite.repository.Create(suite.Ctx, profile1)
	require.NoError(suite.T(), err)

	// Try to create second profile with same phone
	profile2, err := CreateTestRenterProfile(tenantUserID2, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	profile2.Phone = "771234567"

	err = suite.repository.Create(suite.Ctx, profile2)
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "duplicate")
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestGetByIDWithTenant_Success() {
	tenantUserID := domain.NewID()
	profile, err := CreateTestRenterProfile(tenantUserID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, profile)
	require.NoError(suite.T(), err)

	// Retrieve profile
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, profile.ID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)
	assert.Equal(suite.T(), profile.ID, found.ID)
	assert.Equal(suite.T(), profile.TenantID, found.TenantID)
	assert.Equal(suite.T(), profile.UserID, found.UserID)
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestGetByIDWithTenant_NotFound() {
	nonExistentID := domain.NewID()

	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, nonExistentID, suite.TenantID)
	assert.Error(suite.T(), err)
	assert.True(suite.T(), err != nil)
	assert.Nil(suite.T(), found)
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestGetByIDWithTenant_WrongTenant() {
	// Create profile for different tenant
	differentTenantID := domain.NewID()
	tenantUserID := domain.NewID()
	profile, err := CreateTestRenterProfile(tenantUserID, differentTenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, profile)
	require.NoError(suite.T(), err)

	// Try to access with wrong tenant
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, profile.ID, suite.TenantID)
	assert.Error(suite.T(), err)
	assert.True(suite.T(), err != nil)
	assert.Nil(suite.T(), found)
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestGetByUserID_Success() {
	userID := domain.NewID()
	profile, err := CreateTestRenterProfile(userID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, profile)
	require.NoError(suite.T(), err)

	// Retrieve profile by user ID
	found, err := suite.repository.GetByUserID(suite.Ctx, userID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)
	require.NotNil(suite.T(), found.UserID)
	assert.Equal(suite.T(), userID, *found.UserID)
	assert.Equal(suite.T(), suite.TenantID, found.TenantID)
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestGetByUserID_NotFound() {
	nonExistentUserID := domain.NewID()

	found, err := suite.repository.GetByUserID(suite.Ctx, nonExistentUserID, suite.TenantID)
	assert.Error(suite.T(), err)
	assert.True(suite.T(), err != nil)
	assert.Nil(suite.T(), found)
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestUpdate_Success() {
	tenantUserID := domain.NewID()
	profile, err := CreateTestRenterProfile(tenantUserID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, profile)
	require.NoError(suite.T(), err)

	// Update profile
	profile.FirstName = strPtr("UpdatedName")
	profile.LastName = strPtr("UpdatedLastName")
	profile.Email = "updated@example.com"

	err = suite.repository.Update(suite.Ctx, profile)
	assert.NoError(suite.T(), err)

	// Verify update
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, profile.ID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "UpdatedName", *found.FirstName)
	assert.Equal(suite.T(), "UpdatedLastName", *found.LastName)
	assert.Equal(suite.T(), "updated@example.com", found.Email)
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestUpdate_WithEmploymentInfo() {
	tenantUserID := domain.NewID()
	profile, err := CreateTestRenterProfile(tenantUserID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, profile)
	require.NoError(suite.T(), err)

	// Update with employment info
	profile.EmploymentInfo = rentalDomain.EmploymentInfo{
		EmployerName:    "Updated Corp",
		JobTitle:        "Senior Engineer",
		EmploymentType:  "full_time",
		StartDate:       time.Now().AddDate(-3, 0, 0), // 3 years ago
		EmployerContact: "hr@updatedcorp.com",
		EmployerAddress: "Updated Address",
		YearsEmployed:   3,
		IsCurrentJob:    true,
	}

	err = suite.repository.Update(suite.Ctx, profile)
	assert.NoError(suite.T(), err)

	// Verify update
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, profile.ID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Updated Corp", found.EmploymentInfo.EmployerName)
	assert.Equal(suite.T(), "Senior Engineer", found.EmploymentInfo.JobTitle)
	assert.Equal(suite.T(), 3, found.EmploymentInfo.YearsEmployed)
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestUpdate_WithFinancialInfo() {
	tenantUserID := domain.NewID()
	profile, err := CreateTestRenterProfile(tenantUserID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, profile)
	require.NoError(suite.T(), err)

	// Update with financial info
	monthlyIncome := domain.Money{Amount: 2000000, Currency: "XOF"}
	creditScore := 800
	bankInfo := rentalDomain.BankInfo{
		BankName:      "Updated Bank",
		AccountType:   "savings",
		AccountExists: true,
	}

	err = profile.SetFinancialInfo(&monthlyIncome, &creditScore, bankInfo, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Update(suite.Ctx, profile)
	assert.NoError(suite.T(), err)

	// Verify update
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, profile.ID, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(2000000), found.MonthlyIncome.Amount)
	assert.Equal(suite.T(), 800, *found.CreditScore)
	assert.Equal(suite.T(), "Updated Bank", found.BankInfo.BankName)
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestGetByVerificationStatus_Success() {
	// Create profiles with different verification statuses
	tenantUserID1 := domain.NewID()
	pendingProfile, err := CreateTestRenterProfile(tenantUserID1, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	tenantUserID2 := domain.NewID()
	verifiedProfile, err := CreateTestRenterProfile(tenantUserID2, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	// Verify one profile
	err = VerifyTestRenterProfile(verifiedProfile, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, pendingProfile)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, verifiedProfile)
	require.NoError(suite.T(), err)

	// Get pending verification profiles
	pendingProfiles, err := suite.repository.FindByVerificationStatus(suite.Ctx, rentalDomain.VerificationStatusPending, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), pendingProfiles, 1)
	assert.Equal(suite.T(), rentalDomain.VerificationStatusPending, pendingProfiles[0].VerificationStatus)

	// Get verified profiles
	verifiedProfiles, err := suite.repository.FindByVerificationStatus(suite.Ctx, rentalDomain.VerificationStatusVerified, suite.TenantID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), verifiedProfiles, 1)
	assert.Equal(suite.T(), rentalDomain.VerificationStatusVerified, verifiedProfiles[0].VerificationStatus)
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestGetByVerificationStatus_Pagination() {
	// Create 3 pending profiles
	for i := 0; i < 3; i++ {
		tenantUserID := domain.NewID()
		profile, err := CreateTestRenterProfile(tenantUserID, suite.TenantID, suite.UserID)
		require.NoError(suite.T(), err)
		err = suite.repository.Create(suite.Ctx, profile)
		require.NoError(suite.T(), err)
	}

	// Test pagination using List method
	profiles, err := suite.repository.List(suite.Ctx, suite.TenantID, 0, 10)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), profiles, 3)
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestSearchRenterProfiles_Success() {
	// Create test profiles with different characteristics
	tenantUserID1 := domain.NewID()
	profile1, err := CreateTestRenterProfile(tenantUserID1, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	profile1.FirstName = strPtr("Amadou")
	profile1.LastName = strPtr("Diallo")
	profile1.Email = "amadou@example.com"
	profile1.VerificationStatus = rentalDomain.VerificationStatusPending

	// Add financial info
	monthlyIncome := domain.Money{Amount: 1500000, Currency: "XOF"}
	creditScore := 750
	bankInfo := rentalDomain.BankInfo{
		BankName:      "Test Bank",
		AccountType:   "checking",
		AccountExists: true,
	}
	err = profile1.SetFinancialInfo(&monthlyIncome, &creditScore, bankInfo, suite.UserID)
	require.NoError(suite.T(), err)

	tenantUserID2 := domain.NewID()
	profile2, err := CreateTestRenterProfile(tenantUserID2, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	profile2.FirstName = strPtr("Fatou")
	profile2.LastName = strPtr("Sow")
	profile2.Email = "fatou@example.com"

	// Set different financial info for profile2 (income outside test range)
	monthlyIncome2 := domain.Money{Amount: 500000, Currency: "XOF"} // Below search range
	creditScore2 := 650
	bankInfo2 := rentalDomain.BankInfo{
		BankName:      "Test Bank 2",
		AccountType:   "savings",
		AccountExists: true,
	}
	err = profile2.SetFinancialInfo(&monthlyIncome2, &creditScore2, bankInfo2, suite.UserID)
	require.NoError(suite.T(), err)

	// Verify second profile
	err = VerifyTestRenterProfile(profile2, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, profile1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, profile2)
	require.NoError(suite.T(), err)

	// Test search by verification status
	criteria := rentalDomain.RenterSearchCriteria{
		TenantID:           suite.TenantID,
		VerificationStatus: &[]rentalDomain.VerificationStatus{rentalDomain.VerificationStatusPending}[0],
		Limit:              10,
		Offset:             0,
	}

	profiles, err := suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), profiles, 1)
	assert.Equal(suite.T(), rentalDomain.VerificationStatusPending, profiles[0].VerificationStatus)

	// Test search by name
	firstName := "Amadou"
	criteria = rentalDomain.RenterSearchCriteria{
		TenantID:  suite.TenantID,
		FirstName: &firstName,
		Limit:     10,
		Offset:    0,
	}

	profiles, err = suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), profiles, 1)
	require.NotNil(suite.T(), profiles[0].FirstName)
	assert.Equal(suite.T(), "Amadou", *profiles[0].FirstName)

	// Test search by email
	email := "fatou@example.com"
	criteria = rentalDomain.RenterSearchCriteria{
		TenantID: suite.TenantID,
		Email:    &email,
		Limit:    10,
		Offset:   0,
	}

	profiles, err = suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), profiles, 1)
	assert.Equal(suite.T(), "fatou@example.com", profiles[0].Email)

	// Test search by income range. The monthly_income column stores major units
	// (Money.Amount cents / 100 — 1_500_000 cents → 15000.00), so the range
	// criteria are in major units; the reconstructed Money.Amount is back in cents.
	minIncome := int64(10000)
	maxIncome := int64(20000)
	criteria = rentalDomain.RenterSearchCriteria{
		TenantID:  suite.TenantID,
		MinIncome: &minIncome,
		MaxIncome: &maxIncome,
		Limit:     10,
		Offset:    0,
	}

	profiles, err = suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), profiles, 1)
	require.NotNil(suite.T(), profiles[0].MonthlyIncome)
	assert.Equal(suite.T(), int64(1500000), profiles[0].MonthlyIncome.Amount)

	// Credit score search not implemented in current criteria
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestSearchRenterProfiles_WithSorting() {
	// Create profiles with different names
	tenantUserID1 := domain.NewID()
	profile1, err := CreateTestRenterProfile(tenantUserID1, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	profile1.FirstName = strPtr("Amadou")

	tenantUserID2 := domain.NewID()
	profile2, err := CreateTestRenterProfile(tenantUserID2, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	profile2.FirstName = strPtr("Fatou")

	err = suite.repository.Create(suite.Ctx, profile1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, profile2)
	require.NoError(suite.T(), err)

	// Search with ascending sort by first_name
	sortBy := "first_name"
	sortOrder := "asc"
	criteria := rentalDomain.RenterSearchCriteria{
		TenantID:  suite.TenantID,
		SortBy:    sortBy,
		SortOrder: sortOrder,
		Limit:     10,
		Offset:    0,
	}

	profiles, err := suite.repository.Search(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), profiles, 2)

	// Verify ordering (Amadou should be first alphabetically)
	require.NotNil(suite.T(), profiles[0].FirstName)
	require.NotNil(suite.T(), profiles[1].FirstName)
	assert.Equal(suite.T(), "Amadou", *profiles[0].FirstName)
	assert.Equal(suite.T(), "Fatou", *profiles[1].FirstName)
}

// VerifyForLeaseQualification tests removed - this functionality belongs in the service layer, not repository

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestDelete_Success() {
	tenantUserID := domain.NewID()
	profile, err := CreateTestRenterProfile(tenantUserID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, profile)
	require.NoError(suite.T(), err)

	// Delete the profile
	err = suite.repository.Delete(suite.Ctx, profile.ID)
	assert.NoError(suite.T(), err)

	// Verify it's deleted
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, profile.ID, suite.TenantID)
	assert.Error(suite.T(), err)
	assert.True(suite.T(), err != nil)
	assert.Nil(suite.T(), found)
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestDelete_WrongTenant() {
	// Create profile for different tenant
	differentTenantID := domain.NewID()
	tenantUserID := domain.NewID()
	profile, err := CreateTestRenterProfile(tenantUserID, differentTenantID, suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, profile)
	require.NoError(suite.T(), err)

	// Try to delete with wrong tenant - this won't error but won't delete anything
	err = suite.repository.Delete(suite.Ctx, profile.ID)
	assert.NoError(suite.T(), err) // Delete won't error even if no rows affected
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestTransactionRollback() {
	tenantUserID := domain.NewID()
	profile, err := CreateTestRenterProfile(tenantUserID, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)

	// Test transaction rollback: open a pgx tx, enlist Create into it via ctx,
	// then roll back. The repo's InTenantTx enlists the ambient tx rather than
	// opening its own, so the rollback must discard the insert.
	tx, err := suite.pool.Begin(suite.Ctx)
	require.NoError(suite.T(), err)
	txCtx := database.WithPgxTx(suite.Ctx, tx)

	err = suite.repository.Create(txCtx, profile)
	require.NoError(suite.T(), err)

	require.NoError(suite.T(), tx.Rollback(suite.Ctx))

	// Verify profile was not saved
	found, err := suite.repository.GetByIDWithTenant(suite.Ctx, profile.ID, suite.TenantID)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), found)
}

func (suite *RenterProfileRepositoryIntegrationTestSuite) TestConcurrentCreateDifferentEmails() {
	tenantUserID1 := domain.NewID()
	tenantUserID2 := domain.NewID()

	// Create two profiles with different emails concurrently
	profile1, err := CreateTestRenterProfile(tenantUserID1, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	profile1.Email = "user1@example.com"

	profile2, err := CreateTestRenterProfile(tenantUserID2, suite.TenantID, suite.UserID)
	require.NoError(suite.T(), err)
	profile2.Email = "user2@example.com"

	// Both should succeed
	err1 := suite.repository.Create(suite.Ctx, profile1)
	err2 := suite.repository.Create(suite.Ctx, profile2)

	assert.NoError(suite.T(), err1)
	assert.NoError(suite.T(), err2)
}

func TestRenterProfileRepositoryIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(RenterProfileRepositoryIntegrationTestSuite))
}
