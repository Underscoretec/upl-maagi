package services

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

// Helper function to get array length from json.RawMessage
func jsonArrayLen(jsonData json.RawMessage) int {
	var array []string
	if err := json.Unmarshal(jsonData, &array); err != nil {
		return 0
	}
	return len(array)
}

// Mock implementations are now in mocks_test.go

// ListingServiceTestSuite contains tests for ListingService
type ListingServiceTestSuite struct {
	suite.Suite
	mockPropertyRepo      *MockPropertyRepository
	mockSalesListingRepo  *MockSalesListingRepository
	mockRentalListingRepo *MockRentalListingRepository
	mockViewingRepo       *MockPropertyViewingRepository
	service               *ListingService
	ctx                   context.Context
	tenantID              domain.ID
	propertyID            domain.ID
	userID                domain.ID
	listingID             domain.ID
	property              *propertyDomain.Property
	salesListing          *propertyDomain.SalesListing
	rentalListing         *propertyDomain.RentalListing
	viewing               *propertyDomain.PropertyViewing
	price                 domain.Money
	rent                  domain.Money
	deposit               domain.Money
	contactInfo           propertyDomain.ContactInfo
}

func (suite *ListingServiceTestSuite) SetupTest() {
	suite.mockPropertyRepo = new(MockPropertyRepository)
	suite.mockSalesListingRepo = new(MockSalesListingRepository)
	suite.mockRentalListingRepo = new(MockRentalListingRepository)
	suite.mockViewingRepo = new(MockPropertyViewingRepository)

	suite.service = NewListingService(
		suite.mockPropertyRepo,
		suite.mockSalesListingRepo,
		suite.mockRentalListingRepo,
		suite.mockViewingRepo,
	)

	suite.ctx = context.Background()
	suite.tenantID = domain.NewID()
	suite.propertyID = domain.NewID()
	suite.userID = domain.NewID()
	suite.listingID = domain.NewID()

	// Setup test data
	var err error
	suite.price, err = domain.NewMoney(250000.00, "USD")
	assert.NoError(suite.T(), err)

	suite.rent, err = domain.NewMoney(2500.00, "USD")
	assert.NoError(suite.T(), err)

	suite.deposit, err = domain.NewMoney(5000.00, "USD")
	assert.NoError(suite.T(), err)

	email, _ := domain.NewEmail("agent@example.com")
	phone, _ := domain.NewPhone("+1234567890")

	suite.contactInfo = propertyDomain.ContactInfo{
		ContactName:      "Test Agent",
		Phone:            phone,
		Email:            email,
		PreferredContact: "email",
	}

	// Create test property
	address := domain.Address{
		Street:     "123 Test St",
		City:       "Test City",
		District:   "Test District",
		PostalCode: "12345",
		Country:    "USA",
	}

	suite.property, err = propertyDomain.NewProperty(
		"Test Property",
		"A test property",
		propertyDomain.PropertyTypeHouse,
		address,
		domain.NewID(),
		suite.userID,
		suite.tenantID,
	)
	assert.NoError(suite.T(), err)

	// Create test sales listing
	suite.salesListing = &propertyDomain.SalesListing{
		AggregateRoot: domain.NewAggregateRoot(suite.listingID, suite.tenantID, suite.userID),
		PropertyID:    suite.propertyID,
		ListingType:   propertyDomain.ListingTypeSale,
		Status:        propertyDomain.ListingStatusActive,
		Price:         suite.price,
		Description:   "Test sales listing",
		ContactInfo:   suite.contactInfo,
	}

	// Create test rental listing
	suite.rentalListing = &propertyDomain.RentalListing{
		AggregateRoot:   domain.NewAggregateRoot(suite.listingID, suite.tenantID, suite.userID),
		PropertyID:      suite.propertyID,
		ListingType:     propertyDomain.ListingTypeRental,
		Status:          propertyDomain.ListingStatusActive,
		MonthlyRent:     suite.rent,
		Description:     "Test rental listing",
		MinLeaseTerm:    12,
		MaxLeaseTerm:    24,
		SecurityDeposit: suite.deposit,
		ContactInfo:     suite.contactInfo,
	}

	// Create test viewing
	viewerEmail, _ := domain.NewEmail("viewer@example.com")
	viewerPhone, _ := domain.NewPhone("+1987654321")

	suite.viewing = &propertyDomain.PropertyViewing{
		Entity:      domain.NewEntity(domain.NewID(), suite.tenantID, suite.userID),
		ListingID:   suite.listingID,
		ViewerID:    suite.userID,
		ScheduledAt: time.Now().UTC().Add(24 * time.Hour),
		Duration:    60,
		Status:      propertyDomain.ViewingStatusScheduled,
		ViewingType: propertyDomain.ViewingTypeInPerson,
		ViewerName:  "Test Viewer",
		ViewerPhone: viewerPhone,
		ViewerEmail: viewerEmail,
		GroupSize:   2,
	}
}

func (suite *ListingServiceTestSuite) TearDownTest() {
	suite.mockPropertyRepo.AssertExpectations(suite.T())
	suite.mockSalesListingRepo.AssertExpectations(suite.T())
	suite.mockRentalListingRepo.AssertExpectations(suite.T())
	suite.mockViewingRepo.AssertExpectations(suite.T())
}

func (suite *ListingServiceTestSuite) TestCreateSalesListing_Success() {
	req := CreateSalesListingRequest{
		PropertyID:        suite.propertyID,
		ListingType:       propertyDomain.ListingTypeSale,
		Price:             suite.price,
		Description:       "Beautiful house for sale",
		IsExclusive:       true,
		CommissionRate:    6.0,
		ContactInfo:       suite.contactInfo,
		MarketingChannels: []string{"MLS", "Website"},
	}

	suite.mockPropertyRepo.On("FindByID", suite.ctx, suite.propertyID).
		Return(suite.property, nil)
	suite.mockSalesListingRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.SalesListing")).
		Return(nil)

	response, err := suite.service.CreateSalesListing(suite.ctx, req, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.NotNil(suite.T(), response.Listing)
	assert.Equal(suite.T(), suite.propertyID, response.Listing.PropertyID)
	assert.Equal(suite.T(), propertyDomain.ListingTypeSale, response.Listing.ListingType)
	assert.Equal(suite.T(), suite.price, response.Listing.Price)
	assert.Equal(suite.T(), "Beautiful house for sale", response.Listing.Description)
	assert.True(suite.T(), response.Listing.IsExclusive)
	assert.Equal(suite.T(), 6.0, response.Listing.CommissionRate)
}

func (suite *ListingServiceTestSuite) TestCreateSalesListing_PropertyNotFound() {
	req := CreateSalesListingRequest{
		PropertyID:  suite.propertyID,
		ListingType: propertyDomain.ListingTypeSale,
		Price:       suite.price,
		Description: "Test listing",
		ContactInfo: suite.contactInfo,
	}

	suite.mockPropertyRepo.On("FindByID", suite.ctx, suite.propertyID).
		Return((*propertyDomain.Property)(nil), errors.New("not found"))

	response, err := suite.service.CreateSalesListing(suite.ctx, req, suite.userID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), response)
	assert.Equal(suite.T(), ErrListingNotFound, err)
}

func (suite *ListingServiceTestSuite) TestCreateRentalListing_Success() {
	req := CreateRentalListingRequest{
		PropertyID:        suite.propertyID,
		ListingType:       propertyDomain.ListingTypeRental,
		MonthlyRent:       suite.rent,
		Description:       "Beautiful apartment for rent",
		MinLeaseTerm:      12,
		MaxLeaseTerm:      24,
		SecurityDeposit:   suite.deposit,
		UtilitiesIncluded: []string{"Water", "Electricity"},
		PetsAllowed:       true,
		SmokingAllowed:    false,
		ContactInfo:       suite.contactInfo,
		MarketingChannels: []string{"Website", "Local Ads"},
	}

	suite.mockPropertyRepo.On("FindByID", suite.ctx, suite.propertyID).
		Return(suite.property, nil)
	suite.mockRentalListingRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.RentalListing")).
		Return(nil)

	response, err := suite.service.CreateRentalListing(suite.ctx, req, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.NotNil(suite.T(), response.Listing)
	assert.Equal(suite.T(), suite.propertyID, response.Listing.PropertyID)
	assert.Equal(suite.T(), propertyDomain.ListingTypeRental, response.Listing.ListingType)
	assert.Equal(suite.T(), suite.rent, response.Listing.MonthlyRent)
	assert.Equal(suite.T(), "Beautiful apartment for rent", response.Listing.Description)
	assert.Equal(suite.T(), 12, response.Listing.MinLeaseTerm)
	assert.Equal(suite.T(), 24, response.Listing.MaxLeaseTerm)
	assert.Equal(suite.T(), suite.deposit, response.Listing.SecurityDeposit)
	assert.Equal(suite.T(), 2, jsonArrayLen(response.Listing.UtilitiesIncluded))
	assert.True(suite.T(), response.Listing.PetsAllowed)
	assert.False(suite.T(), response.Listing.SmokingAllowed)
}

func (suite *ListingServiceTestSuite) TestGetSalesListing_Success() {
	suite.mockSalesListingRepo.On("FindByID", suite.ctx, suite.listingID).
		Return(suite.salesListing, nil)

	response, err := suite.service.GetSalesListing(suite.ctx, suite.listingID, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Equal(suite.T(), suite.salesListing, response.Listing)
}

func (suite *ListingServiceTestSuite) TestGetRentalListing_Success() {
	suite.mockRentalListingRepo.On("FindByID", suite.ctx, suite.listingID).
		Return(suite.rentalListing, nil)

	response, err := suite.service.GetRentalListing(suite.ctx, suite.listingID, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Equal(suite.T(), suite.rentalListing, response.Listing)
}

func (suite *ListingServiceTestSuite) TestUpdateSalesListing_Success() {
	newPrice, _ := domain.NewMoney(275000.00, "USD")
	req := UpdateSalesListingRequest{
		Status:      func() *propertyDomain.ListingStatus { s := propertyDomain.ListingStatusPaused; return &s }(),
		Price:       &newPrice,
		Description: stringPtr("Updated description"),
		IsExclusive: boolPtr(false),
	}

	suite.mockSalesListingRepo.On("FindByID", suite.ctx, suite.listingID).
		Return(suite.salesListing, nil)
	suite.mockSalesListingRepo.On("Update", suite.ctx, suite.salesListing).
		Return(nil)

	response, err := suite.service.UpdateSalesListing(suite.ctx, suite.listingID, req, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Equal(suite.T(), propertyDomain.ListingStatusPaused, response.Listing.Status)
	assert.Equal(suite.T(), newPrice, response.Listing.Price)
	assert.Equal(suite.T(), "Updated description", response.Listing.Description)
	assert.False(suite.T(), response.Listing.IsExclusive)
}

func (suite *ListingServiceTestSuite) TestListActiveSalesListings_Success() {
	listings := []*propertyDomain.SalesListing{suite.salesListing}
	total := int64(1)

	suite.mockSalesListingRepo.On("FindActive", suite.ctx, suite.tenantID, 10, 0).
		Return(listings, total, nil)

	response, err := suite.service.ListActiveSalesListings(suite.ctx, suite.tenantID, 10, 0)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Len(suite.T(), response.Listings, 1)
	assert.Equal(suite.T(), total, response.Total)
	assert.Equal(suite.T(), 1, response.Page)
	assert.Equal(suite.T(), 10, response.PageSize)
}

func (suite *ListingServiceTestSuite) TestScheduleViewing_Success() {
	req := CreateViewingRequest{
		ListingID:       suite.listingID,
		ViewerName:      "John Doe",
		ViewerPhone:     suite.viewing.ViewerPhone,
		ViewerEmail:     suite.viewing.ViewerEmail,
		ScheduledAt:     time.Now().UTC().Add(24 * time.Hour),
		Duration:        60,
		ViewingType:     propertyDomain.ViewingTypeInPerson,
		GroupSize:       2,
		SpecialRequests: "Please have all lights on",
	}

	suite.mockViewingRepo.On("FindConflicts", suite.ctx, suite.listingID, mock.AnythingOfType("string"), mock.AnythingOfType("string")).
		Return([]*propertyDomain.PropertyViewing{}, nil)
	suite.mockViewingRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.PropertyViewing")).
		Return(nil)

	response, err := suite.service.ScheduleViewing(suite.ctx, req, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.NotNil(suite.T(), response.Viewing)
	assert.Equal(suite.T(), suite.listingID, response.Viewing.ListingID)
	assert.Equal(suite.T(), "John Doe", response.Viewing.ViewerName)
	assert.Equal(suite.T(), 60, response.Viewing.Duration)
	assert.Equal(suite.T(), propertyDomain.ViewingStatusScheduled, response.Viewing.Status)
	assert.Equal(suite.T(), 2, response.Viewing.GroupSize)
}

func (suite *ListingServiceTestSuite) TestScheduleViewing_Conflict() {
	req := CreateViewingRequest{
		ListingID:   suite.listingID,
		ViewerName:  "John Doe",
		ViewerPhone: suite.viewing.ViewerPhone,
		ViewerEmail: suite.viewing.ViewerEmail,
		ScheduledAt: time.Now().UTC().Add(24 * time.Hour),
		Duration:    60,
	}

	conflictingViewing := []*propertyDomain.PropertyViewing{suite.viewing}

	suite.mockViewingRepo.On("FindConflicts", suite.ctx, suite.listingID, mock.AnythingOfType("string"), mock.AnythingOfType("string")).
		Return(conflictingViewing, nil)

	response, err := suite.service.ScheduleViewing(suite.ctx, req, suite.userID, suite.tenantID)

	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), response)
	assert.Contains(suite.T(), err.Error(), "conflicts")
}

func (suite *ListingServiceTestSuite) TestConfirmViewing_Success() {
	suite.mockViewingRepo.On("FindByID", suite.ctx, suite.viewing.ID).
		Return(suite.viewing, nil)
	suite.mockViewingRepo.On("Update", suite.ctx, suite.viewing).
		Return(nil)

	response, err := suite.service.ConfirmViewing(suite.ctx, suite.viewing.ID, suite.userID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Equal(suite.T(), propertyDomain.ViewingStatusConfirmed, response.Viewing.Status)
	assert.NotNil(suite.T(), response.Viewing.ConfirmedAt)
}

func (suite *ListingServiceTestSuite) TestCompleteViewing_Success() {
	rating := 5

	suite.mockViewingRepo.On("FindByID", suite.ctx, suite.viewing.ID).
		Return(suite.viewing, nil)
	suite.mockViewingRepo.On("Update", suite.ctx, suite.viewing).
		Return(nil)

	response, err := suite.service.CompleteViewing(
		suite.ctx,
		suite.viewing.ID,
		&rating,
		"Great property!",
		suite.userID,
		suite.tenantID,
	)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Equal(suite.T(), propertyDomain.ViewingStatusCompleted, response.Viewing.Status)
	assert.NotNil(suite.T(), response.Viewing.CompletedAt)
	assert.Equal(suite.T(), &rating, response.Viewing.Rating)
	assert.Equal(suite.T(), "Great property!", response.Viewing.Feedback)
}

func (suite *ListingServiceTestSuite) TestCancelViewing_Success() {
	suite.mockViewingRepo.On("FindByID", suite.ctx, suite.viewing.ID).
		Return(suite.viewing, nil)
	suite.mockViewingRepo.On("Update", suite.ctx, suite.viewing).
		Return(nil)

	response, err := suite.service.CancelViewing(
		suite.ctx,
		suite.viewing.ID,
		"Schedule conflict",
		suite.userID,
		suite.tenantID,
	)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Equal(suite.T(), propertyDomain.ViewingStatusCancelled, response.Viewing.Status)
	assert.NotNil(suite.T(), response.Viewing.CancelledAt)
	assert.Equal(suite.T(), "Schedule conflict", response.Viewing.CancellationReason)
}

func (suite *ListingServiceTestSuite) TestListViewingsByListing_Success() {
	viewings := []*propertyDomain.PropertyViewing{suite.viewing}

	suite.mockViewingRepo.On("FindByListing", suite.ctx, suite.listingID).
		Return(viewings, nil)

	response, err := suite.service.ListViewingsByListing(suite.ctx, suite.listingID, suite.tenantID, 10, 0)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response)
	assert.Len(suite.T(), response.Viewings, 1)
	assert.Equal(suite.T(), int64(1), response.Total)
	assert.Equal(suite.T(), 1, response.Page)
	assert.Equal(suite.T(), 10, response.PageSize)
}

// Helper functions
func boolPtr(b bool) *bool {
	return &b
}

func TestListingServiceTestSuite(t *testing.T) {
	suite.Run(t, new(ListingServiceTestSuite))
}
