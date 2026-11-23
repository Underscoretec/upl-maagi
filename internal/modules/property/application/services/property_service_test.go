package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

// Mock implementations are now in mocks_test.go

// fakeCurrencyResolver returns a fixed currency without touching any pack
// reader — sufficient for property-service unit tests that only need
// currency to be non-empty and stable across runs.
type fakeCurrencyResolver struct {
	currency string
	err      error
}

func (f fakeCurrencyResolver) Resolve(_ context.Context, _ domain.ID) (string, error) {
	return f.currency, f.err
}

// PropertyServiceTestSuite contains tests for PropertyService
type PropertyServiceTestSuite struct {
	suite.Suite
	mockRepo    *MockPropertyRepository
	service     *PropertyService
	ctx         context.Context
	tenantID    domain.ID
	ownerID     domain.ID
	userID      domain.ID
	propertyID  domain.ID
	property    *propertyDomain.Property
	address     domain.Address
}

func (suite *PropertyServiceTestSuite) SetupTest() {
	suite.mockRepo = new(MockPropertyRepository)
	suite.service = NewPropertyService(suite.mockRepo, nil, fakeCurrencyResolver{currency: "XOF"})
	suite.ctx = context.Background()
	suite.tenantID = domain.NewID()
	suite.ownerID = domain.NewID()
	suite.userID = domain.NewID()
	suite.propertyID = domain.NewID()
	
	suite.address = domain.Address{
		Street:     "123 Main St",
		City:       "New York",
		District:   "Manhattan",
		PostalCode: "10001",
		Country:    "USA",
	}

	// Create a test property
	property, err := propertyDomain.NewProperty(
		"Test Property",
		"A beautiful test property",
		propertyDomain.PropertyTypeHouse,
		suite.address,
		suite.ownerID,
		suite.userID,
		suite.tenantID,
	)
	assert.NoError(suite.T(), err)
	suite.property = property
}

func (suite *PropertyServiceTestSuite) TearDownTest() {
	suite.mockRepo.AssertExpectations(suite.T())
}

func (suite *PropertyServiceTestSuite) TestCreateProperty_Success() {
	req := CreatePropertyRequest{
		Title:        "New Property",
		Description:  "A new property description",
		PropertyType: propertyDomain.PropertyTypeApartment,
		Address:      suite.address,
		City:         "New York",
		Neighborhood: "Manhattan",
		Region:       "NYC",
		Country:      "USA",
		OwnerID:      suite.ownerID,
		Characteristics: propertyDomain.PropertyCharacteristics{
			TotalArea: 100.0,
			Bedrooms:  2,
			Bathrooms: 2,
		},
	}

	suite.mockRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Property")).Return(nil)

	response, err := suite.service.CreateProperty(suite.ctx, req, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.NotNil(suite.T(), response.Property)
	assert.Equal(suite.T(), "New Property", response.Property.Title)
	assert.Equal(suite.T(), propertyDomain.PropertyTypeApartment, response.Property.PropertyType)
	assert.Equal(suite.T(), suite.ownerID, response.Property.OwnerID)
	assert.Equal(suite.T(), suite.tenantID, response.Property.TenantID)
	assert.Equal(suite.T(), "New York", response.Property.City)
	assert.Equal(suite.T(), "Manhattan", response.Property.Neighborhood)
}

func (suite *PropertyServiceTestSuite) TestCreateProperty_RepositoryError() {
	req := CreatePropertyRequest{
		Title:        "New Property",
		Description:  "A new property description",
		PropertyType: propertyDomain.PropertyTypeApartment,
		Address:      suite.address,
		OwnerID:      suite.ownerID,
	}

	suite.mockRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Property")).
		Return(errors.New("database error"))

	response, err := suite.service.CreateProperty(suite.ctx, req, suite.userID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), response)
	assert.Contains(suite.T(), err.Error(), "failed to save property")
}

func (suite *PropertyServiceTestSuite) TestGetProperty_Success() {
	suite.mockRepo.On("FindByID", suite.ctx, suite.propertyID).
		Return(suite.property, nil)

	response, err := suite.service.GetProperty(suite.ctx, suite.propertyID, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Equal(suite.T(), suite.property, response.Property)
}

func (suite *PropertyServiceTestSuite) TestGetProperty_NotFound() {
	suite.mockRepo.On("FindByID", suite.ctx, suite.propertyID).
		Return((*propertyDomain.Property)(nil), errors.New("not found"))

	response, err := suite.service.GetProperty(suite.ctx, suite.propertyID, suite.userID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), response)
	assert.Equal(suite.T(), ErrPropertyNotFound, err)
}

func (suite *PropertyServiceTestSuite) TestGetProperty_UnauthorizedAccess() {
	differentTenantProperty := *suite.property
	differentTenantProperty.TenantID = domain.NewID()

	suite.mockRepo.On("FindByID", suite.ctx, suite.propertyID).
		Return(&differentTenantProperty, nil)

	response, err := suite.service.GetProperty(suite.ctx, suite.propertyID, suite.userID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), response)
	assert.Equal(suite.T(), ErrUnauthorizedAccess, err)
}

func (suite *PropertyServiceTestSuite) TestUpdateProperty_Success() {
	req := UpdatePropertyRequest{
		Title:       stringPtr("Updated Title"),
		Description: stringPtr("Updated Description"),
		City:        stringPtr("Updated City"),
		Characteristics: &propertyDomain.PropertyCharacteristics{
			TotalArea: 150.0,
			Bedrooms:  3,
			Bathrooms: 2,
		},
	}

	suite.mockRepo.On("FindByID", suite.ctx, suite.propertyID).
		Return(suite.property, nil)
	suite.mockRepo.On("Update", suite.ctx, suite.property).Return(nil)

	response, err := suite.service.UpdateProperty(suite.ctx, suite.propertyID, req, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Equal(suite.T(), "Updated Title", response.Property.Title)
	assert.Equal(suite.T(), "Updated Description", response.Property.Description)
	assert.Equal(suite.T(), "Updated City", response.Property.City)
	assert.Equal(suite.T(), 150.0, response.Property.Characteristics.TotalArea)
}

func (suite *PropertyServiceTestSuite) TestChangePropertyStatus_Success() {
	suite.mockRepo.On("FindByID", suite.ctx, suite.propertyID).
		Return(suite.property, nil)
	suite.mockRepo.On("Update", suite.ctx, suite.property).Return(nil)

	response, err := suite.service.ChangePropertyStatus(
		suite.ctx,
		suite.propertyID,
		propertyDomain.PropertyStatusRented,
		"Property has been rented",
		suite.userID,
		suite.tenantID,
	)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	// Note: PropertyStatusRented is normalized to PropertyStatusFullyRented in domain logic
	assert.Equal(suite.T(), propertyDomain.PropertyStatusFullyRented, response.Property.PropertyStatus)
}

func (suite *PropertyServiceTestSuite) TestAddDocument_Success() {
	req := AddDocumentRequest{
		DocumentType: propertyDomain.DocumentTypeTitleDeed,
		Title:        "Property Deed",
		FileName:     "deed.pdf",
		FileURL:      "https://example.com/deed.pdf",
		FileSize:     1024,
		MimeType:     "application/pdf",
	}

	suite.mockRepo.On("FindByID", suite.ctx, suite.propertyID).
		Return(suite.property, nil)
	suite.mockRepo.On("Update", suite.ctx, suite.property).Return(nil)

	response, err := suite.service.AddDocument(suite.ctx, suite.propertyID, req, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Len(suite.T(), response.Property.Documents, 1)
	
	doc := response.Property.Documents[0]
	assert.Equal(suite.T(), propertyDomain.DocumentTypeTitleDeed, doc.DocumentType)
	assert.Equal(suite.T(), "Property Deed", doc.Title)
	assert.Equal(suite.T(), "deed.pdf", doc.FileName)
	assert.Equal(suite.T(), "https://example.com/deed.pdf", doc.FileURL)
}

func (suite *PropertyServiceTestSuite) TestAddImage_Success() {
	req := AddImageRequest{
		ImageType:    propertyDomain.ImageTypeExterior,
		Title:        "Front View",
		FileName:     "front.jpg",
		ImageURL:     "https://example.com/front.jpg",
		ThumbnailURL: "https://example.com/front_thumb.jpg",
		Width:        1920,
		Height:       1080,
		FileSize:     2048,
	}

	suite.mockRepo.On("FindByID", suite.ctx, suite.propertyID).
		Return(suite.property, nil)
	suite.mockRepo.On("Update", suite.ctx, suite.property).Return(nil)

	response, err := suite.service.AddImage(suite.ctx, suite.propertyID, req, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Len(suite.T(), response.Property.Images, 1)
	
	img := response.Property.Images[0]
	assert.Equal(suite.T(), propertyDomain.ImageTypeExterior, img.ImageType)
	assert.Equal(suite.T(), "Front View", img.Title)
	assert.Equal(suite.T(), "front.jpg", img.FileName)
	assert.Equal(suite.T(), "https://example.com/front.jpg", img.ImageURL)
}

func (suite *PropertyServiceTestSuite) TestTransferOwnership_Success() {
	newOwnerID := domain.NewID()

	suite.mockRepo.On("FindByID", suite.ctx, suite.propertyID).
		Return(suite.property, nil)
	suite.mockRepo.On("Update", suite.ctx, suite.property).Return(nil)

	response, err := suite.service.TransferOwnership(
		suite.ctx,
		suite.propertyID,
		newOwnerID,
		"Sale completed",
		suite.userID,
		suite.tenantID,
	)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Equal(suite.T(), newOwnerID, response.Property.OwnerID)
	// Ownership history is not tracked in this implementation
}

func (suite *PropertyServiceTestSuite) TestListProperties_Success() {
	properties := []*propertyDomain.Property{suite.property}
	total := int64(1)

	suite.mockRepo.On("FindByTenantWithStatusFilter", suite.ctx, suite.tenantID, 10, 0, (*propertyDomain.PropertyStatus)(nil), (*string)(nil), (*bool)(nil)).
		Return(properties, total, nil)

	response, err := suite.service.ListProperties(suite.ctx, suite.tenantID, 10, 0, nil, nil, nil)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Len(suite.T(), response.Properties, 1)
	assert.Equal(suite.T(), total, response.Total)
	assert.Equal(suite.T(), 1, response.Page)
	assert.Equal(suite.T(), 10, response.PageSize)
}

func (suite *PropertyServiceTestSuite) TestListPropertiesByOwner_Success() {
	properties := []*propertyDomain.Property{suite.property}
	total := int64(1)

	suite.mockRepo.On("FindByOwner", suite.ctx, suite.ownerID, suite.tenantID, 5, 10).
		Return(properties, total, nil)

	response, err := suite.service.ListPropertiesByOwner(suite.ctx, suite.ownerID, suite.tenantID, 5, 10)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Len(suite.T(), response.Properties, 1)
	assert.Equal(suite.T(), total, response.Total)
	assert.Equal(suite.T(), 3, response.Page) // (10/5) + 1
	assert.Equal(suite.T(), 5, response.PageSize)
}

func (suite *PropertyServiceTestSuite) TestSearchProperties_Success() {
	criteria := propertyDomain.PropertySearchCriteria{
		TenantID:     suite.tenantID,
		PropertyType: func() *propertyDomain.PropertyType { pt := propertyDomain.PropertyTypeHouse; return &pt }(),
		Limit:        20,
		Offset:       0,
	}
	
	properties := []*propertyDomain.Property{suite.property}
	total := int64(1)

	suite.mockRepo.On("SearchProperties", suite.ctx, criteria).
		Return(properties, total, nil)

	response, err := suite.service.SearchProperties(suite.ctx, criteria)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Len(suite.T(), response.Properties, 1)
	assert.Equal(suite.T(), total, response.Total)
}

func (suite *PropertyServiceTestSuite) TestDeleteProperty_Success() {
	suite.mockRepo.On("FindByID", suite.ctx, suite.propertyID).
		Return(suite.property, nil)
	suite.mockRepo.On("Update", suite.ctx, suite.property).Return(nil)

	err := suite.service.DeleteProperty(
		suite.ctx,
		suite.propertyID,
		"No longer needed",
		suite.userID,
		suite.tenantID,
	)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), propertyDomain.PropertyStatusInactive, suite.property.PropertyStatus)
}

func (suite *PropertyServiceTestSuite) TestDeleteProperty_CannotDelete() {
	// Set property status to rented (cannot be deleted)
	rentedProperty := *suite.property
	rentedProperty.PropertyStatus = propertyDomain.PropertyStatusRented

	suite.mockRepo.On("FindByID", suite.ctx, suite.propertyID).
		Return(&rentedProperty, nil)

	err := suite.service.DeleteProperty(
		suite.ctx,
		suite.propertyID,
		"No longer needed",
		suite.userID,
		suite.tenantID,
	)

	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), ErrPropertyCannotBeDeleted, err)
}

func (suite *PropertyServiceTestSuite) TestGetPropertyOwnerStats_Success() {
	// Create some test properties for the owner
	properties := []*propertyDomain.Property{suite.property}
	total := int64(1)

	// Mock FindByOwner call (implementation uses this instead of CountByOwner)
	suite.mockRepo.On("FindByOwner", suite.ctx, suite.ownerID, suite.tenantID, 1000, 0).
		Return(properties, total, nil)

	stats, err := suite.service.GetPropertyOwnerStats(suite.ctx, suite.ownerID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), stats)
	assert.Equal(suite.T(), total, int64(stats["total_properties"].(int)))
	assert.Equal(suite.T(), suite.ownerID.String(), stats["owner_id"])
}

// Helper function to create string pointers
func stringPtr(s string) *string {
	return &s
}

// Bug #254: monthly_revenue uses CurrentValue (property valuation) instead of
// actual rent. A property worth 50,000,000 XOF with MarketRent of 500,000 XOF
// should report monthly_revenue based on rent, not property value.
func (suite *PropertyServiceTestSuite) TestGetPropertyOwnerStats_Bug254_MonthlyRevenueNotPropertyValue() {
	propertyValue := &domain.Money{Amount: 50000000, Currency: "XOF"} // 50M property value

	// Create a rented property with a high CurrentValue
	property, _ := propertyDomain.NewProperty(
		"Luxury Villa",
		"High-value property",
		propertyDomain.PropertyTypeHouse,
		suite.address,
		suite.ownerID,
		suite.userID,
		suite.tenantID,
	)
	property.PropertyStatus = propertyDomain.PropertyStatusRented
	property.CurrentValue = propertyValue

	properties := []*propertyDomain.Property{property}

	suite.mockRepo.On("FindByOwner", suite.ctx, suite.ownerID, suite.tenantID, 1000, 0).
		Return(properties, int64(1), nil)

	stats, err := suite.service.GetPropertyOwnerStats(suite.ctx, suite.ownerID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), stats)

	monthlyRevenue := stats["monthly_revenue"].(int64)

	// Bug #254: monthly_revenue should NOT equal the property valuation
	assert.NotEqual(suite.T(), int64(50000000), monthlyRevenue,
		"Bug #254: monthly_revenue of 50M is the property VALUE, not rent")
}

// fakeOwnerRevenueReader is a test double for the cross-module OwnerRevenueReader.
type fakeOwnerRevenueReader struct {
	amount int64
	err    error
	gotIDs []domain.ID
}

func (f *fakeOwnerRevenueReader) MonthlyRentForProperties(ctx context.Context, tenantID domain.ID, propertyIDs []domain.ID) (int64, error) {
	f.gotIDs = propertyIDs
	return f.amount, f.err
}

// Bug #254 fix: when an OwnerRevenueReader is wired, monthly_revenue is the
// summed lease rent it returns (not 0, not the property valuation).
func (suite *PropertyServiceTestSuite) TestGetPropertyOwnerStats_MonthlyRevenueFromReader() {
	property, _ := propertyDomain.NewProperty(
		"Rented Unit", "", propertyDomain.PropertyTypeHouse,
		suite.address, suite.ownerID, suite.userID, suite.tenantID,
	)
	property.PropertyStatus = propertyDomain.PropertyStatusRented
	suite.mockRepo.On("FindByOwner", suite.ctx, suite.ownerID, suite.tenantID, 1000, 0).
		Return([]*propertyDomain.Property{property}, int64(1), nil)

	reader := &fakeOwnerRevenueReader{amount: 750000}
	suite.service.SetOwnerRevenueReader(reader)

	stats, err := suite.service.GetPropertyOwnerStats(suite.ctx, suite.ownerID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(750000), stats["monthly_revenue"].(int64),
		"#254: monthly_revenue must come from the lease-rent reader")
	// Only the managed (non-terminated/inactive) property id is passed to the reader.
	assert.Equal(suite.T(), []domain.ID{property.ID}, reader.gotIDs)
}

// A reader error is non-fatal: the rest of the stats still return, with revenue 0.
func (suite *PropertyServiceTestSuite) TestGetPropertyOwnerStats_ReaderErrorIsNonFatal() {
	property, _ := propertyDomain.NewProperty(
		"Rented Unit", "", propertyDomain.PropertyTypeHouse,
		suite.address, suite.ownerID, suite.userID, suite.tenantID,
	)
	property.PropertyStatus = propertyDomain.PropertyStatusRented
	suite.mockRepo.On("FindByOwner", suite.ctx, suite.ownerID, suite.tenantID, 1000, 0).
		Return([]*propertyDomain.Property{property}, int64(1), nil)

	suite.service.SetOwnerRevenueReader(&fakeOwnerRevenueReader{err: assert.AnError})

	stats, err := suite.service.GetPropertyOwnerStats(suite.ctx, suite.ownerID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(0), stats["monthly_revenue"].(int64))
}

func TestPropertyServiceTestSuite(t *testing.T) {
	suite.Run(t, new(PropertyServiceTestSuite))
}