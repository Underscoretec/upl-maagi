//go:build integration

package repositories

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

type RentalListingRepositoryIntegrationTestSuite struct {
	PropertyIntegrationTestSuite
	repository *RentalListingRepository
	property   *propertyDomain.Property
}

func (suite *RentalListingRepositoryIntegrationTestSuite) SetupSuite() {
	suite.PropertyIntegrationTestSuite.SetupSuite()
	suite.repository = NewRentalListingRepository(suite.Pool)
	suite.Ctx = database.ContextWithTenant(suite.Ctx, suite.TenantID.String())
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TearDownSuite() {
	suite.PropertyIntegrationTestSuite.TearDownSuite()
}

func (suite *RentalListingRepositoryIntegrationTestSuite) SetupTest() {
	suite.PropertyIntegrationTestSuite.SetupTest()

	// Create a test property for each test using consistent IDs
	property, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)

	propertyRepo := NewPropertyRepository(suite.Pool)
	err = propertyRepo.Create(suite.Ctx, property)
	require.NoError(suite.T(), err)

	suite.property = property
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestCreateRentalListing_Success() {
	listing, err := suite.CreateTestRentalListingWithSharedIDs(suite.property.ID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, listing)
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), listing.ID.IsEmpty())
	assert.Equal(suite.T(), propertyDomain.ListingStatusActive, listing.Status)
	assert.Equal(suite.T(), propertyDomain.ListingTypeRental, listing.ListingType)
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestFindByID_Success() {
	// Create and save a listing
	listing, err := suite.CreateTestRentalListingWithSharedIDs(suite.property.ID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, listing)
	require.NoError(suite.T(), err)

	// Find the listing
	found, err := suite.repository.FindByID(suite.Ctx, listing.ID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)
	assert.Equal(suite.T(), listing.ID, found.ID)
	assert.Equal(suite.T(), listing.PropertyID, found.PropertyID)
	assert.Equal(suite.T(), listing.MonthlyRent.Amount, found.MonthlyRent.Amount)
	assert.NotNil(suite.T(), found.Property)
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestFindByID_NotFound() {
	nonExistentID := domain.NewID()

	found, err := suite.repository.FindByID(suite.Ctx, nonExistentID)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), found)
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestUpdate_Success() {
	// Create and save a listing
	listing, err := suite.CreateTestRentalListingWithSharedIDs(suite.property.ID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, listing)
	require.NoError(suite.T(), err)

	// Update the listing
	newRent, _ := domain.NewMoney(3000, "USD")
	listing.MonthlyRent = newRent
	listing.Description = "Updated rental description"
	listing.MinLeaseTerm = 18

	err = suite.repository.Update(suite.Ctx, listing)
	assert.NoError(suite.T(), err)

	// Verify the update
	found, err := suite.repository.FindByID(suite.Ctx, listing.ID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), newRent.Amount, found.MonthlyRent.Amount)
	assert.Equal(suite.T(), "Updated rental description", found.Description)
	assert.Equal(suite.T(), 18, found.MinLeaseTerm)
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestFindByProperty_Success() {
	// Create multiple listings for the same property
	listing1, err := suite.CreateTestRentalListingWithSharedIDs(suite.property.ID)
	require.NoError(suite.T(), err)
	listing1.Description = "First rental listing"

	listing2, err := suite.CreateTestRentalListingWithSharedIDs(suite.property.ID)
	require.NoError(suite.T(), err)
	listing2.Description = "Second rental listing"

	// Create listing for different property
	property2, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	propertyRepo := NewPropertyRepository(suite.Pool)
	err = propertyRepo.Create(suite.Ctx, property2)
	require.NoError(suite.T(), err)

	listing3, err := suite.CreateTestRentalListingWithSharedIDs(property2.ID)
	require.NoError(suite.T(), err)

	// Save all listings
	err = suite.repository.Create(suite.Ctx, listing1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, listing2)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, listing3)
	require.NoError(suite.T(), err)

	// Find listings by property
	listings, err := suite.repository.FindByProperty(suite.Ctx, suite.property.ID)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), listings, 2)

	// Verify they belong to the correct property
	for _, listing := range listings {
		assert.Equal(suite.T(), suite.property.ID, listing.PropertyID)
	}
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestFindActive_Success() {
	// Create active listings using shared IDs
	listing1, err := suite.CreateTestRentalListingWithSharedIDs(suite.property.ID)
	require.NoError(suite.T(), err)

	property2, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	propertyRepo := NewPropertyRepository(suite.Pool)
	err = propertyRepo.Create(suite.Ctx, property2)
	require.NoError(suite.T(), err)

	listing2, err := suite.CreateTestRentalListingWithSharedIDs(property2.ID)
	require.NoError(suite.T(), err)

	// Create inactive listing
	listing3, err := suite.CreateTestRentalListingWithSharedIDs(suite.property.ID)
	require.NoError(suite.T(), err)
	listing3.Status = propertyDomain.ListingStatusWithdrawn

	// Save all listings
	err = suite.repository.Create(suite.Ctx, listing1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, listing2)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, listing3)
	require.NoError(suite.T(), err)

	// Find active listings - use the same tenant ID as the listings
	listings, total, err := suite.repository.FindActive(suite.Ctx, suite.GetSharedTenantID(), 10, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), listings, 2)
	assert.Equal(suite.T(), int64(2), total)

	// Verify all are active
	for _, listing := range listings {
		assert.Equal(suite.T(), propertyDomain.ListingStatusActive, listing.Status)
		assert.Equal(suite.T(), suite.GetSharedTenantID(), listing.TenantID)
	}
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestFindActive_WithPagination() {
	// Create 3 active listings using shared IDs
	for i := 0; i < 3; i++ {
		property, err := suite.CreateTestPropertyWithSharedIDs()
		require.NoError(suite.T(), err)
		propertyRepo := NewPropertyRepository(suite.Pool)
		err = propertyRepo.Create(suite.Ctx, property)
		require.NoError(suite.T(), err)

		listing, err := suite.CreateTestRentalListingWithSharedIDs(property.ID)
		require.NoError(suite.T(), err)
		err = suite.repository.Create(suite.Ctx, listing)
		require.NoError(suite.T(), err)
	}

	// Test pagination - use the same tenant ID as the listings
	listings, total, err := suite.repository.FindActive(suite.Ctx, suite.GetSharedTenantID(), 2, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), listings, 2)
	assert.Equal(suite.T(), int64(3), total)

	// Get remaining listing
	listings2, total2, err := suite.repository.FindActive(suite.Ctx, suite.GetSharedTenantID(), 2, 2)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), listings2, 1)
	assert.Equal(suite.T(), int64(3), total2)
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestSearchListings_Success() {
	// Create test listings with different characteristics using shared IDs
	property1, err := CreateTestProperty(suite.TenantID, suite.SharedOwnerID, suite.UserID)
	require.NoError(suite.T(), err)
	property1.PropertyType = propertyDomain.PropertyTypeHouse
	property1.City = "New York"
	property1.Characteristics.Bedrooms = 3
	property1.Characteristics.Bathrooms = 2
	property1.Characteristics.TotalArea = 150.0
	propertyRepo := NewPropertyRepository(suite.Pool)
	err = propertyRepo.Create(suite.Ctx, property1)
	require.NoError(suite.T(), err)

	listing1, err := CreateTestRentalListing(property1.ID, suite.TenantID, suite.SharedAgentID)
	require.NoError(suite.T(), err)
	listing1.Description = "Beautiful house for rent"
	rent1, _ := domain.NewMoney(3000, "USD")
	listing1.MonthlyRent = rent1

	property2, err := CreateTestProperty(suite.TenantID, suite.SharedOwnerID, suite.UserID)
	require.NoError(suite.T(), err)
	property2.PropertyType = propertyDomain.PropertyTypeApartment
	property2.City = "San Francisco"
	property2.Characteristics.Bedrooms = 2
	property2.Characteristics.Bathrooms = 1
	property2.Characteristics.TotalArea = 100.0
	err = propertyRepo.Create(suite.Ctx, property2)
	require.NoError(suite.T(), err)

	listing2, err := CreateTestRentalListing(property2.ID, suite.TenantID, suite.SharedAgentID)
	require.NoError(suite.T(), err)
	listing2.Description = "Modern apartment for rent"
	rent2, _ := domain.NewMoney(5000, "USD")
	listing2.MonthlyRent = rent2

	err = suite.repository.Create(suite.Ctx, listing1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, listing2)
	require.NoError(suite.T(), err)

	// Test search by property type - use the same tenant ID as the listings
	houseType := propertyDomain.PropertyTypeHouse
	criteria := propertyDomain.ListingSearchCriteria{
		TenantID:     suite.GetSharedTenantID(),
		PropertyType: &houseType,
		Limit:        10,
		Offset:       0,
	}

	listings, total, err := suite.repository.SearchListings(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), listings, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Equal(suite.T(), "Beautiful house for rent", listings[0].Description)

	// Test search by keywords
	keywords := "Modern"
	criteria = propertyDomain.ListingSearchCriteria{
		TenantID: suite.GetSharedTenantID(),
		Keywords: &keywords,
		Limit:    10,
		Offset:   0,
	}

	listings, total, err = suite.repository.SearchListings(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), listings, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Contains(suite.T(), listings[0].Description, "Modern")

	// Test search by rent range
	minRent, _ := domain.NewMoney(2000, "USD")
	maxRent, _ := domain.NewMoney(4000, "USD")
	criteria = propertyDomain.ListingSearchCriteria{
		TenantID: suite.GetSharedTenantID(),
		MinPrice: &minRent,
		MaxPrice: &maxRent,
		Limit:    10,
		Offset:   0,
	}

	listings, total, err = suite.repository.SearchListings(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), listings, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Equal(suite.T(), "Beautiful house for rent", listings[0].Description)

	// Test search by bedrooms
	minBedrooms := 3
	criteria = propertyDomain.ListingSearchCriteria{
		TenantID:    suite.GetSharedTenantID(),
		MinBedrooms: &minBedrooms,
		Limit:       10,
		Offset:      0,
	}

	listings, total, err = suite.repository.SearchListings(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), listings, 1)
	assert.Equal(suite.T(), int64(1), total)
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestSearchListings_WithSorting() {
	// Create listings with different rents using shared IDs
	property1, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	propertyRepo := NewPropertyRepository(suite.Pool)
	err = propertyRepo.Create(suite.Ctx, property1)
	require.NoError(suite.T(), err)

	listing1, err := suite.CreateTestRentalListingWithSharedIDs(property1.ID)
	require.NoError(suite.T(), err)
	rent1, _ := domain.NewMoney(2000, "USD")
	listing1.MonthlyRent = rent1

	property2, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	err = propertyRepo.Create(suite.Ctx, property2)
	require.NoError(suite.T(), err)

	listing2, err := suite.CreateTestRentalListingWithSharedIDs(property2.ID)
	require.NoError(suite.T(), err)
	rent2, _ := domain.NewMoney(4000, "USD")
	listing2.MonthlyRent = rent2

	err = suite.repository.Create(suite.Ctx, listing1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, listing2)
	require.NoError(suite.T(), err)

	// Test sort by price ascending - use the same tenant ID as the listings
	criteria := propertyDomain.ListingSearchCriteria{
		TenantID:  suite.GetSharedTenantID(),
		SortBy:    "price",
		SortOrder: "asc",
		Limit:     10,
		Offset:    0,
	}

	listings, total, err := suite.repository.SearchListings(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), listings, 2)
	assert.Equal(suite.T(), int64(2), total)
	assert.True(suite.T(), listings[0].MonthlyRent.Amount <= listings[1].MonthlyRent.Amount)
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestFindByStatus_Success() {
	// Create listings with different statuses using shared IDs
	listing1, err := suite.CreateTestRentalListingWithSharedIDs(suite.property.ID)
	require.NoError(suite.T(), err)

	property2, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	propertyRepo := NewPropertyRepository(suite.Pool)
	err = propertyRepo.Create(suite.Ctx, property2)
	require.NoError(suite.T(), err)

	listing2, err := suite.CreateTestRentalListingWithSharedIDs(property2.ID)
	require.NoError(suite.T(), err)
	listing2.Status = propertyDomain.ListingStatusRented

	err = suite.repository.Create(suite.Ctx, listing1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, listing2)
	require.NoError(suite.T(), err)

	// Find active listings - use the same tenant ID as the listings
	listings, total, err := suite.repository.FindByStatus(suite.Ctx, propertyDomain.ListingStatusActive, suite.GetSharedTenantID(), 10, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), listings, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Equal(suite.T(), propertyDomain.ListingStatusActive, listings[0].Status)

	// Find rented listings
	listings, total, err = suite.repository.FindByStatus(suite.Ctx, propertyDomain.ListingStatusRented, suite.GetSharedTenantID(), 10, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), listings, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Equal(suite.T(), propertyDomain.ListingStatusRented, listings[0].Status)
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestFindByRentRange_Success() {
	// Create listings with different rents using shared IDs
	property1, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	propertyRepo := NewPropertyRepository(suite.Pool)
	err = propertyRepo.Create(suite.Ctx, property1)
	require.NoError(suite.T(), err)

	listing1, err := suite.CreateTestRentalListingWithSharedIDs(property1.ID)
	require.NoError(suite.T(), err)
	rent1, _ := domain.NewMoney(2000, "USD")
	listing1.MonthlyRent = rent1

	property2, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	err = propertyRepo.Create(suite.Ctx, property2)
	require.NoError(suite.T(), err)

	listing2, err := suite.CreateTestRentalListingWithSharedIDs(property2.ID)
	require.NoError(suite.T(), err)
	rent2, _ := domain.NewMoney(6000, "USD")
	listing2.MonthlyRent = rent2

	err = suite.repository.Create(suite.Ctx, listing1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, listing2)
	require.NoError(suite.T(), err)

	// Find listings in rent range - use the same tenant ID as the listings
	minRent, _ := domain.NewMoney(1500, "USD")
	maxRent, _ := domain.NewMoney(4000, "USD")
	listings, total, err := suite.repository.FindByRentRange(suite.Ctx, minRent, maxRent, suite.GetSharedTenantID(), 10, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), listings, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Equal(suite.T(), rent1.Amount, listings[0].MonthlyRent.Amount)
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestGetListingStats_Success() {
	// Create listings with different characteristics using shared IDs
	property1, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	property1.PropertyType = propertyDomain.PropertyTypeHouse
	propertyRepo := NewPropertyRepository(suite.Pool)
	err = propertyRepo.Create(suite.Ctx, property1)
	require.NoError(suite.T(), err)

	listing1, err := suite.CreateTestRentalListingWithSharedIDs(property1.ID)
	require.NoError(suite.T(), err)
	rent1, _ := domain.NewMoney(3000, "USD")
	listing1.MonthlyRent = rent1

	property2, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	property2.PropertyType = propertyDomain.PropertyTypeApartment
	err = propertyRepo.Create(suite.Ctx, property2)
	require.NoError(suite.T(), err)

	listing2, err := suite.CreateTestRentalListingWithSharedIDs(property2.ID)
	require.NoError(suite.T(), err)
	listing2.Status = propertyDomain.ListingStatusRented
	rent2, _ := domain.NewMoney(2000, "USD")
	listing2.MonthlyRent = rent2

	err = suite.repository.Create(suite.Ctx, listing1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, listing2)
	require.NoError(suite.T(), err)

	// Get stats - use the same tenant ID as the listings
	stats, err := suite.repository.GetListingStats(suite.Ctx, suite.GetSharedTenantID())
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(2), stats.TotalListings)
	assert.Equal(suite.T(), int64(1), stats.ActiveListings)
	assert.Equal(suite.T(), int64(250000), stats.AverageRent.Amount) // Average of 3000 and 2000 in cents

	// Check stats by status
	assert.Contains(suite.T(), stats.ByStatus, propertyDomain.ListingStatusActive)
	assert.Contains(suite.T(), stats.ByStatus, propertyDomain.ListingStatusRented)
	assert.Equal(suite.T(), int64(1), stats.ByStatus[propertyDomain.ListingStatusActive])
	assert.Equal(suite.T(), int64(1), stats.ByStatus[propertyDomain.ListingStatusRented])

	// Check stats by property type
	assert.Contains(suite.T(), stats.ByPropertyType, propertyDomain.PropertyTypeHouse)
	assert.Contains(suite.T(), stats.ByPropertyType, propertyDomain.PropertyTypeApartment)
	assert.Equal(suite.T(), int64(1), stats.ByPropertyType[propertyDomain.PropertyTypeHouse])
	assert.Equal(suite.T(), int64(1), stats.ByPropertyType[propertyDomain.PropertyTypeApartment])
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestCountByAgent_Success() {
	// Use a specific agent ID for this test
	testAgentID := domain.NewID()
	suite.SeedUser(suite.T(), testAgentID, suite.GetSharedTenantID())

	// Create listings for agent using shared tenant ID
	for i := 0; i < 2; i++ {
		property, err := suite.CreateTestPropertyWithSharedIDs()
		require.NoError(suite.T(), err)
		propertyRepo := NewPropertyRepository(suite.Pool)
		err = propertyRepo.Create(suite.Ctx, property)
		require.NoError(suite.T(), err)

		listing, err := CreateTestRentalListing(property.ID, suite.GetSharedTenantID(), testAgentID)
		require.NoError(suite.T(), err)
		err = suite.repository.Create(suite.Ctx, listing)
		require.NoError(suite.T(), err)
	}

	// Create listing for different agent to ensure we're counting correctly
	otherAgentID := domain.NewID()
	suite.SeedUser(suite.T(), otherAgentID, suite.GetSharedTenantID())
	property, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	propertyRepo := NewPropertyRepository(suite.Pool)
	err = propertyRepo.Create(suite.Ctx, property)
	require.NoError(suite.T(), err)

	listing, err := CreateTestRentalListing(property.ID, suite.GetSharedTenantID(), otherAgentID)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, listing)
	require.NoError(suite.T(), err)

	// Count listings by the test agent - use the same tenant ID as the listings
	count, err := suite.repository.CountByAgent(suite.Ctx, testAgentID, suite.GetSharedTenantID())
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(2), count)
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestDelete_Success() {
	// Create and save a listing
	listing, err := suite.CreateTestRentalListingWithSharedIDs(suite.property.ID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, listing)
	require.NoError(suite.T(), err)

	// Delete the listing
	err = suite.repository.Delete(suite.Ctx, listing.ID)
	assert.NoError(suite.T(), err)

	// Verify it's deleted
	found, err := suite.repository.FindByID(suite.Ctx, listing.ID)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), found)
}

func (suite *RentalListingRepositoryIntegrationTestSuite) TestTransactionRollback() {
	listing, err := suite.CreateTestRentalListingWithSharedIDs(suite.property.ID)
	require.NoError(suite.T(), err)

	// Open a pgx tx, enlist Create via ctx, then roll back — the repo's
	// InTenantTx enlists the ambient tx, so the rollback discards the insert.
	tx, err := suite.Pool.Begin(suite.Ctx)
	require.NoError(suite.T(), err)
	txCtx := database.WithPgxTx(suite.Ctx, tx)

	err = suite.repository.Create(txCtx, listing)
	require.NoError(suite.T(), err)

	require.NoError(suite.T(), tx.Rollback(suite.Ctx))

	// Verify listing was not saved
	found, err := suite.repository.FindByID(suite.Ctx, listing.ID)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), found)
}

func TestRentalListingRepositoryIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(RentalListingRepositoryIntegrationTestSuite))
}
