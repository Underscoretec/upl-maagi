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

type PropertyRepositoryIntegrationTestSuite struct {
	PropertyIntegrationTestSuite
	repository *PropertyRepository
}

func (suite *PropertyRepositoryIntegrationTestSuite) SetupSuite() {
	suite.PropertyIntegrationTestSuite.SetupSuite()
	suite.Ctx = database.ContextWithTenant(suite.Ctx, suite.TenantID.String())
	suite.repository = NewPropertyRepository(suite.Pool)
}

func (suite *PropertyRepositoryIntegrationTestSuite) TearDownSuite() {
	suite.PropertyIntegrationTestSuite.TearDownSuite()
}

func (suite *PropertyRepositoryIntegrationTestSuite) SetupTest() {
	suite.PropertyIntegrationTestSuite.SetupTest()
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestCreateProperty_Success() {
	property, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, property)
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), property.ID.IsEmpty())
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestCreateProperty_WithDocumentsAndImages() {
	property, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)

	// Add a document
	_, err = property.AddDocument(
		propertyDomain.DocumentTypeTitleDeed,
		"Property Deed",
		"deed.pdf",
		"https://example.com/deed.pdf",
		suite.UserID,
	)
	require.NoError(suite.T(), err)

	// Add an image
	_, err = property.AddImage(
		propertyDomain.ImageTypeExterior,
		"Front View",
		"front.jpg",
		"https://example.com/front.jpg",
		suite.UserID,
	)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, property)
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), property.ID.IsEmpty())
	assert.Len(suite.T(), property.Documents, 1)
	assert.Len(suite.T(), property.Images, 1)
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestFindByID_Success() {
	// Create and save a property first
	property, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, property)
	require.NoError(suite.T(), err)

	// Find the property
	found, err := suite.repository.FindByID(suite.Ctx, property.ID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)
	assert.Equal(suite.T(), property.ID, found.ID)
	assert.Equal(suite.T(), property.Title, found.Title)
	assert.Equal(suite.T(), property.TenantID, found.TenantID)
	assert.Equal(suite.T(), property.OwnerID, found.OwnerID)
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestFindByID_NotFound() {
	nonExistentID := domain.NewID()

	found, err := suite.repository.FindByID(suite.Ctx, nonExistentID)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), found)
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestFindByIDWithDetails_Success() {
	// Create property with documents and images
	property, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)

	// Add document and image
	_, err = property.AddDocument(
		propertyDomain.DocumentTypeTitleDeed,
		"Property Deed",
		"deed.pdf",
		"https://example.com/deed.pdf",
		suite.UserID,
	)
	require.NoError(suite.T(), err)

	_, err = property.AddImage(
		propertyDomain.ImageTypeExterior,
		"Front View",
		"front.jpg",
		"https://example.com/front.jpg",
		suite.UserID,
	)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, property)
	require.NoError(suite.T(), err)

	// Find with details
	found, err := suite.repository.FindByIDWithDetails(suite.Ctx, property.ID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), found)
	assert.Len(suite.T(), found.Documents, 1)
	assert.Len(suite.T(), found.Images, 1)
	assert.Equal(suite.T(), propertyDomain.DocumentTypeTitleDeed, found.Documents[0].DocumentType)
	assert.Equal(suite.T(), propertyDomain.ImageTypeExterior, found.Images[0].ImageType)
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestUpdate_Success() {
	// Create and save a property
	property, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, property)
	require.NoError(suite.T(), err)

	// Update the property
	property.Title = "Updated Property Title"
	property.Description = "Updated description"
	err = property.ChangeStatus(propertyDomain.PropertyStatusRented, "Property rented out")
	require.NoError(suite.T(), err)

	err = suite.repository.Update(suite.Ctx, property)
	assert.NoError(suite.T(), err)

	// Verify the update
	found, err := suite.repository.FindByID(suite.Ctx, property.ID)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Updated Property Title", found.Title)
	assert.Equal(suite.T(), "Updated description", found.Description)
	// Legacy "rented" status is normalized to "fully_rented"
	assert.Equal(suite.T(), propertyDomain.PropertyStatusFullyRented, found.PropertyStatus)
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestFindByOwner_Success() {
	// Create multiple properties for the same owner using consistent IDs
	property1, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	property1.Title = "Property 1"

	property2, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	property2.Title = "Property 2"

	// Create property for different owner
	differentOwnerID := domain.NewID()
	property3, err := CreateTestProperty(suite.GetSharedTenantID(), differentOwnerID, suite.UserID)
	require.NoError(suite.T(), err)

	// Save all properties
	err = suite.repository.Create(suite.Ctx, property1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, property2)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, property3)
	require.NoError(suite.T(), err)

	// Find properties by owner - use the same owner ID as the properties
	properties, total, err := suite.repository.FindByOwner(suite.Ctx, suite.GetSharedOwnerID(), suite.GetSharedTenantID(), 10, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), properties, 2)
	assert.Equal(suite.T(), int64(2), total)

	// Verify they belong to the correct owner
	for _, prop := range properties {
		assert.Equal(suite.T(), suite.GetSharedOwnerID(), prop.OwnerID)
		assert.Equal(suite.T(), suite.GetSharedTenantID(), prop.TenantID)
	}
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestFindByOwner_WithPagination() {
	// Create 3 properties for the same owner using consistent IDs
	for i := 0; i < 3; i++ {
		property, err := suite.CreateTestPropertyWithSharedIDs()
		require.NoError(suite.T(), err)
		err = suite.repository.Create(suite.Ctx, property)
		require.NoError(suite.T(), err)
	}

	// Test pagination - use the same owner and tenant IDs as the properties
	properties, total, err := suite.repository.FindByOwner(suite.Ctx, suite.GetSharedOwnerID(), suite.GetSharedTenantID(), 2, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), properties, 2)
	assert.Equal(suite.T(), int64(3), total)

	// Get remaining property
	properties2, total2, err := suite.repository.FindByOwner(suite.Ctx, suite.GetSharedOwnerID(), suite.GetSharedTenantID(), 2, 2)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), properties2, 1)
	assert.Equal(suite.T(), int64(3), total2)
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestFindByTenant_Success() {
	// Create properties for different tenants
	property1, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)

	differentTenantID := domain.NewID()
	property2, err := CreateTestProperty(differentTenantID, suite.GetSharedOwnerID(), suite.UserID)
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, property1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, property2)
	require.NoError(suite.T(), err)

	// Find by tenant - use the same tenant ID as the property
	properties, total, err := suite.repository.FindByTenant(suite.Ctx, suite.GetSharedTenantID(), 10, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), properties, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Equal(suite.T(), suite.GetSharedTenantID(), properties[0].TenantID)
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestFindByStatus_Success() {
	// Create properties with different statuses using shared IDs
	property1, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)

	property2, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	err = property2.ChangeStatus(propertyDomain.PropertyStatusRented, "Rented out")
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, property1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, property2)
	require.NoError(suite.T(), err)

	// Find available properties - use the same tenant ID as the properties
	properties, total, err := suite.repository.FindByStatus(suite.Ctx, propertyDomain.PropertyStatusAvailable, suite.GetSharedTenantID(), 10, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), properties, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Equal(suite.T(), propertyDomain.PropertyStatusAvailable, properties[0].PropertyStatus)

	// Find rented properties (legacy "rented" normalizes to "fully_rented")
	properties, total, err = suite.repository.FindByStatus(suite.Ctx, propertyDomain.PropertyStatusFullyRented, suite.GetSharedTenantID(), 10, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), properties, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Equal(suite.T(), propertyDomain.PropertyStatusFullyRented, properties[0].PropertyStatus)
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestFindByType_Success() {
	// Create properties with different types using shared IDs
	property1, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	property1.PropertyType = propertyDomain.PropertyTypeHouse

	property2, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	property2.PropertyType = propertyDomain.PropertyTypeApartment

	err = suite.repository.Create(suite.Ctx, property1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, property2)
	require.NoError(suite.T(), err)

	// Find houses - use the same tenant ID as the properties
	properties, total, err := suite.repository.FindByType(suite.Ctx, propertyDomain.PropertyTypeHouse, suite.GetSharedTenantID(), 10, 0)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), properties, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Equal(suite.T(), propertyDomain.PropertyTypeHouse, properties[0].PropertyType)
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestSearchProperties_Success() {
	// Create test properties with different characteristics using shared IDs
	property1, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	property1.Title = "Beautiful House Downtown"
	property1.PropertyType = propertyDomain.PropertyTypeHouse
	property1.City = "New York"
	property1.Characteristics.Bedrooms = 3
	property1.Characteristics.Bathrooms = 2
	property1.Characteristics.TotalArea = 150.0

	price, _ := domain.NewMoney(300000, "USD")
	property1.CurrentValue = &price

	property2, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	property2.Title = "Modern Apartment"
	property2.PropertyType = propertyDomain.PropertyTypeApartment
	property2.City = "San Francisco"
	property2.Characteristics.Bedrooms = 2
	property2.Characteristics.Bathrooms = 1
	property2.Characteristics.TotalArea = 100.0

	price2, _ := domain.NewMoney(500000, "USD")
	property2.CurrentValue = &price2

	err = suite.repository.Create(suite.Ctx, property1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, property2)
	require.NoError(suite.T(), err)

	// Test search by property type - use the same tenant ID as the properties
	houseType := propertyDomain.PropertyTypeHouse
	criteria := propertyDomain.PropertySearchCriteria{
		TenantID:     suite.GetSharedTenantID(),
		PropertyType: &houseType,
		Limit:        10,
		Offset:       0,
	}

	properties, total, err := suite.repository.SearchProperties(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), properties, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Equal(suite.T(), propertyDomain.PropertyTypeHouse, properties[0].PropertyType)

	// Test search by keywords
	keywords := "Beautiful"
	criteria = propertyDomain.PropertySearchCriteria{
		TenantID: suite.GetSharedTenantID(),
		Keywords: &keywords,
		Limit:    10,
		Offset:   0,
	}

	properties, total, err = suite.repository.SearchProperties(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), properties, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Contains(suite.T(), properties[0].Title, "Beautiful")

	// Test search by city
	city := "San Francisco"
	criteria = propertyDomain.PropertySearchCriteria{
		TenantID: suite.GetSharedTenantID(),
		City:     &city,
		Limit:    10,
		Offset:   0,
	}

	properties, total, err = suite.repository.SearchProperties(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), properties, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Equal(suite.T(), "San Francisco", properties[0].City)

	// Test search by bedrooms
	minBedrooms := 3
	criteria = propertyDomain.PropertySearchCriteria{
		TenantID:    suite.GetSharedTenantID(),
		MinBedrooms: &minBedrooms,
		Limit:       10,
		Offset:      0,
	}

	properties, total, err = suite.repository.SearchProperties(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), properties, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.GreaterOrEqual(suite.T(), properties[0].Characteristics.Bedrooms, 3)

	// Test search by price range
	minPrice, _ := domain.NewMoney(200000, "USD")
	maxPrice, _ := domain.NewMoney(400000, "USD")
	criteria = propertyDomain.PropertySearchCriteria{
		TenantID: suite.GetSharedTenantID(),
		MinPrice: &minPrice,
		MaxPrice: &maxPrice,
		Limit:    10,
		Offset:   0,
	}

	properties, total, err = suite.repository.SearchProperties(suite.Ctx, criteria)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), properties, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Equal(suite.T(), "Beautiful House Downtown", properties[0].Title)
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestCountByOwner_Success() {
	// Create properties for owner using consistent IDs
	for i := 0; i < 3; i++ {
		property, err := suite.CreateTestPropertyWithSharedIDs()
		require.NoError(suite.T(), err)
		err = suite.repository.Create(suite.Ctx, property)
		require.NoError(suite.T(), err)
	}

	// Count properties - use the same owner and tenant IDs as the properties
	count, err := suite.repository.CountByOwner(suite.Ctx, suite.GetSharedOwnerID(), suite.GetSharedTenantID())
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(3), count)
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestCountByStatus_Success() {
	// Create properties with different statuses using shared IDs
	property1, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)

	property2, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	err = property2.ChangeStatus(propertyDomain.PropertyStatusRented, "Rented out")
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, property1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, property2)
	require.NoError(suite.T(), err)

	// Count available properties - use the same tenant ID as the properties
	count, err := suite.repository.CountByStatus(suite.Ctx, propertyDomain.PropertyStatusAvailable, suite.GetSharedTenantID())
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(1), count)

	// Count rented properties (legacy "rented" normalizes to "fully_rented")
	count, err = suite.repository.CountByStatus(suite.Ctx, propertyDomain.PropertyStatusFullyRented, suite.GetSharedTenantID())
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(1), count)
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestGetPropertyValueStats_Success() {
	// Create properties with different values using shared IDs
	property1, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	property1.PropertyType = propertyDomain.PropertyTypeHouse
	value1, _ := domain.NewMoney(300000, "USD")
	property1.CurrentValue = &value1

	property2, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)
	property2.PropertyType = propertyDomain.PropertyTypeApartment
	value2, _ := domain.NewMoney(200000, "USD")
	property2.CurrentValue = &value2

	err = suite.repository.Create(suite.Ctx, property1)
	require.NoError(suite.T(), err)
	err = suite.repository.Create(suite.Ctx, property2)
	require.NoError(suite.T(), err)

	// Get stats - use the same tenant ID as the properties
	stats, err := suite.repository.GetPropertyValueStats(suite.Ctx, suite.GetSharedTenantID())
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(2), stats.TotalProperties)
	assert.Equal(suite.T(), int64(25000000), stats.AverageValue.Amount) // Average of 300000 and 200000 in cents
	assert.Equal(suite.T(), int64(20000000), stats.MinValue.Amount)     // 200000 in cents
	assert.Equal(suite.T(), int64(30000000), stats.MaxValue.Amount)     // 300000 in cents
	assert.Equal(suite.T(), int64(50000000), stats.TotalValue.Amount)   // Sum in cents

	// Check stats by type
	assert.Contains(suite.T(), stats.ByType, propertyDomain.PropertyTypeHouse)
	assert.Contains(suite.T(), stats.ByType, propertyDomain.PropertyTypeApartment)
	assert.Equal(suite.T(), int64(1), stats.ByType[propertyDomain.PropertyTypeHouse].Count)
	assert.Equal(suite.T(), int64(1), stats.ByType[propertyDomain.PropertyTypeApartment].Count)

	// Check stats by status
	assert.Contains(suite.T(), stats.ByStatus, propertyDomain.PropertyStatusAvailable)
	assert.Equal(suite.T(), int64(2), stats.ByStatus[propertyDomain.PropertyStatusAvailable])
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestDelete_Success() {
	// Create and save a property
	property, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)

	err = suite.repository.Create(suite.Ctx, property)
	require.NoError(suite.T(), err)

	// Delete the property
	err = suite.repository.Delete(suite.Ctx, property.ID)
	assert.NoError(suite.T(), err)

	// Verify it's deleted
	found, err := suite.repository.FindByID(suite.Ctx, property.ID)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), found)
}

func (suite *PropertyRepositoryIntegrationTestSuite) TestTransactionRollback() {
	property, err := suite.CreateTestPropertyWithSharedIDs()
	require.NoError(suite.T(), err)

	// Open a pgx tx, enlist Create via ctx, then roll back — the repo's
	// InTenantTx enlists the ambient tx, so the rollback discards the insert.
	tx, err := suite.Pool.Begin(suite.Ctx)
	require.NoError(suite.T(), err)
	txCtx := database.WithPgxTx(suite.Ctx, tx)

	err = suite.repository.Create(txCtx, property)
	require.NoError(suite.T(), err)

	require.NoError(suite.T(), tx.Rollback(suite.Ctx))

	// Verify property was not saved
	found, err := suite.repository.FindByID(suite.Ctx, property.ID)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), found)
}

func TestPropertyRepositoryIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(PropertyRepositoryIntegrationTestSuite))
}
