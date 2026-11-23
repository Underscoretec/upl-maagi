package domain

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
)

// Helper function to convert string slice to json.RawMessage
func sliceToJSON(slice []string) json.RawMessage {
	if slice == nil {
		return json.RawMessage([]byte("[]"))
	}
	data, _ := json.Marshal(slice)
	return json.RawMessage(data)
}

// Helper function to get array length from json.RawMessage
func jsonArrayLen(jsonData json.RawMessage) int {
	var array []string
	if err := json.Unmarshal(jsonData, &array); err != nil {
		return 0
	}
	return len(array)
}

type ListingTestSuite struct {
	suite.Suite
	tenantID     domain.ID
	propertyID   domain.ID
	listedBy     domain.ID
	price        domain.Money
	rent         domain.Money
	deposit      domain.Money
	contactInfo  ContactInfo
	viewingRules ViewingRules
}

func (suite *ListingTestSuite) SetupTest() {
	suite.tenantID = domain.NewID()
	suite.propertyID = domain.NewID()
	suite.listedBy = domain.NewID()

	var err error
	suite.price, err = domain.NewMoney(250000.00, "USD")
	assert.NoError(suite.T(), err)

	suite.rent, err = domain.NewMoney(2500.00, "USD")
	assert.NoError(suite.T(), err)

	suite.deposit, err = domain.NewMoney(5000.00, "USD")
	assert.NoError(suite.T(), err)

	email, _ := domain.NewEmail("agent@example.com")
	phone, _ := domain.NewPhone("+1234567890")

	suite.contactInfo = ContactInfo{
		ContactName:      "John Agent",
		Phone:            phone,
		Email:            email,
		WhatsApp:         "+1234567890",
		PreferredContact: "email",
	}

	suite.viewingRules = ViewingRules{
		ViewingDays:      "Monday,Tuesday,Wednesday,Thursday,Friday",
		ViewingStartTime: "09:00",
		ViewingEndTime:   "17:00",
		NoticeRequired:   24,
		MaxGroupSize:     4,
		RequiresApproval: false,
		SpecialNotes:     "Please remove shoes",
	}
}

func (suite *ListingTestSuite) TestSalesListingCreation() {
	// Create a sales listing
	listing := &SalesListing{
		AggregateRoot:     domain.NewAggregateRoot(domain.NewID(), suite.tenantID, suite.listedBy),
		PropertyID:        suite.propertyID,
		ListingType:       ListingTypeSale,
		Status:            ListingStatusDraft,
		Price:             suite.price,
		Description:       "Beautiful house for sale",
		IsExclusive:       true,
		ListedBy:          suite.listedBy,
		ListedAt:          time.Now().UTC(),
		CommissionRate:    6.0,
		ContactInfo:       suite.contactInfo,
		ViewingRules:      suite.viewingRules,
		MarketingChannels: sliceToJSON([]string{"MLS", "Website", "Social Media"}),
	}

	// Verify all fields are set correctly
	assert.Equal(suite.T(), suite.tenantID, listing.TenantID)
	assert.Equal(suite.T(), suite.propertyID, listing.PropertyID)
	assert.Equal(suite.T(), ListingTypeSale, listing.ListingType)
	assert.Equal(suite.T(), ListingStatusDraft, listing.Status)
	assert.Equal(suite.T(), suite.price, listing.Price)
	assert.Equal(suite.T(), "Beautiful house for sale", listing.Description)
	assert.True(suite.T(), listing.IsExclusive)
	assert.Equal(suite.T(), 6.0, listing.CommissionRate)
	assert.Equal(suite.T(), 0, listing.ViewCount)
	assert.Equal(suite.T(), 0, listing.InquiryCount)
	assert.Equal(suite.T(), 0, listing.ViewingCount)
	assert.Equal(suite.T(), 3, jsonArrayLen(listing.MarketingChannels))
}

func (suite *ListingTestSuite) TestRentalListingCreation() {
	// Create a rental listing
	listing := &RentalListing{
		AggregateRoot:     domain.NewAggregateRoot(domain.NewID(), suite.tenantID, suite.listedBy),
		PropertyID:        suite.propertyID,
		ListingType:       ListingTypeRental,
		Status:            ListingStatusActive,
		MonthlyRent:       suite.rent,
		Description:       "Lovely apartment for rent",
		MinLeaseTerm:      12,
		MaxLeaseTerm:      24,
		SecurityDeposit:   suite.deposit,
		UtilitiesIncluded: sliceToJSON([]string{"Water", "Electricity", "Internet"}),
		PetsAllowed:       true,
		SmokingAllowed:    false,
		ListedBy:          suite.listedBy,
		ListedAt:          time.Now().UTC(),
		ContactInfo:       suite.contactInfo,
		ViewingRules:      suite.viewingRules,
		MarketingChannels: sliceToJSON([]string{"Rental Website", "Local Ads"}),
	}

	// Verify all fields are set correctly
	assert.Equal(suite.T(), suite.tenantID, listing.TenantID)
	assert.Equal(suite.T(), suite.propertyID, listing.PropertyID)
	assert.Equal(suite.T(), ListingTypeRental, listing.ListingType)
	assert.Equal(suite.T(), ListingStatusActive, listing.Status)
	assert.Equal(suite.T(), suite.rent, listing.MonthlyRent)
	assert.Equal(suite.T(), "Lovely apartment for rent", listing.Description)
	assert.Equal(suite.T(), 12, listing.MinLeaseTerm)
	assert.Equal(suite.T(), 24, listing.MaxLeaseTerm)
	assert.Equal(suite.T(), suite.deposit, listing.SecurityDeposit)
	assert.Equal(suite.T(), 3, jsonArrayLen(listing.UtilitiesIncluded))
	assert.True(suite.T(), listing.PetsAllowed)
	assert.False(suite.T(), listing.SmokingAllowed)
	assert.Equal(suite.T(), 2, jsonArrayLen(listing.MarketingChannels))
}

func (suite *ListingTestSuite) TestSalesOfferCreation() {
	offerAmount, _ := domain.NewMoney(240000.00, "USD")
	downPayment, _ := domain.NewMoney(48000.00, "USD")

	offer := &SalesOffer{
		Entity:        domain.NewEntity(domain.NewID(), suite.tenantID, suite.listedBy),
		ListingID:     domain.NewID(),
		BuyerID:       domain.NewID(),
		OfferAmount:   offerAmount,
		OfferDate:     time.Now().UTC(),
		ExpiryDate:    time.Now().UTC().Add(7 * 24 * time.Hour),
		Status:        OfferStatusPending,
		Conditions:    sliceToJSON([]string{"Inspection contingency", "Financing contingency"}),
		Message:       "Serious buyer, quick closing preferred",
		CashOffer:     false,
		FinancingType: "Conventional",
		DownPayment:   &downPayment,
	}

	// Verify offer fields
	assert.Equal(suite.T(), offerAmount, offer.OfferAmount)
	assert.Equal(suite.T(), OfferStatusPending, offer.Status)
	assert.Equal(suite.T(), 2, jsonArrayLen(offer.Conditions))
	assert.False(suite.T(), offer.CashOffer)
	assert.Equal(suite.T(), "Conventional", offer.FinancingType)
	assert.Equal(suite.T(), &downPayment, offer.DownPayment)
	assert.Contains(suite.T(), offer.Message, "Serious buyer")
}

func (suite *ListingTestSuite) TestRentalApplicationCreation() {
	applicantID := domain.NewID()
	listingID := domain.NewID()

	email, _ := domain.NewEmail("tenant@example.com")
	phone, _ := domain.NewPhone("+1987654321")
	address := domain.Address{
		Street:     "456 Current St",
		City:       "Current City",
		District:   "Downtown",
		PostalCode: "90210",
		Country:    "USA",
	}

	personalInfo := ApplicantPersonalInfo{
		FullName:       "Jane Doe",
		DateOfBirth:    time.Date(1990, 1, 15, 0, 0, 0, 0, time.UTC),
		IDNumber:       "123456789",
		Phone:          phone,
		Email:          email,
		CurrentAddress: address,
		EmergencyContact: EmergencyContact{
			Name:         "John Doe",
			Relationship: "Spouse",
			Phone:        phone,
		},
	}

	income, _ := domain.NewMoney(5000.00, "USD")

	application := &RentalApplication{
		Entity:          domain.NewEntity(domain.NewID(), suite.tenantID, applicantID),
		ListingID:       listingID,
		ApplicantID:     applicantID,
		ApplicationDate: time.Now().UTC(),
		Status:          ApplicationStatusPending,
		PersonalInfo:    personalInfo,
		MonthlyIncome:   income,
		Employment: EmploymentInfo{
			IsEmployed:     true,
			EmployerName:   "Tech Corp",
			JobTitle:       "Software Engineer",
			EmploymentType: "full_time",
			StartDate:      func() *time.Time { t := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC); return &t }(),
			WorkPhone:      "+1555123456",
			WorkAddress:    "123 Business St, Business City, CA 90211",
		},
		References: []Reference{
			{
				Type:         "professional",
				Name:         "Manager Name",
				Phone:        "+1555987654",
				Email:        "manager@techcorp.com",
				Relationship: "Direct Manager",
				YearsKnown:   3,
			},
		},
		PreviousRentals: []PreviousRental{
			{
				Address:          "789 Previous St, Previous City, CA 90212",
				LandlordName:     "Previous Landlord",
				LandlordPhone:    "+1555111222",
				StartDate:        time.Date(2018, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:          time.Date(2022, 12, 31, 0, 0, 0, 0, time.UTC),
				MonthlyRent:      2000.00,
				ReasonForLeaving: "Job relocation",
			},
		},
		MoveInDate:     time.Now().UTC().Add(30 * 24 * time.Hour),
		LeaseTerm:      12,
		AdditionalInfo: "Non-smoker, no pets, excellent references",
	}

	// Verify application fields
	assert.Equal(suite.T(), listingID, application.ListingID)
	assert.Equal(suite.T(), applicantID, application.ApplicantID)
	assert.Equal(suite.T(), ApplicationStatusPending, application.Status)
	assert.Equal(suite.T(), "Jane Doe", application.PersonalInfo.FullName)
	assert.Equal(suite.T(), income, application.MonthlyIncome)
	assert.True(suite.T(), application.Employment.IsEmployed)
	assert.Equal(suite.T(), "Tech Corp", application.Employment.EmployerName)
	assert.Len(suite.T(), application.References, 1)
	assert.Len(suite.T(), application.PreviousRentals, 1)
	assert.Equal(suite.T(), 12, application.LeaseTerm)
}

func (suite *ListingTestSuite) TestPropertyViewingCreation() {
	listingID := domain.NewID()
	viewerID := domain.NewID()

	email, _ := domain.NewEmail("viewer@example.com")
	phone, _ := domain.NewPhone("+1234567890")

	viewing := &PropertyViewing{
		Entity:          domain.NewEntity(domain.NewID(), suite.tenantID, viewerID),
		ListingID:       listingID,
		ViewerID:        viewerID,
		ScheduledAt:     time.Now().UTC().Add(24 * time.Hour),
		Duration:        60,
		Status:          ViewingStatusScheduled,
		ViewingType:     ViewingTypeInPerson,
		ViewerName:      "John Viewer",
		ViewerPhone:     phone,
		ViewerEmail:     email,
		GroupSize:       2,
		RequestedAt:     time.Now().UTC(),
		SpecialRequests: "Please have all lights on",
	}

	// Verify viewing fields
	assert.Equal(suite.T(), listingID, viewing.ListingID)
	assert.Equal(suite.T(), viewerID, viewing.ViewerID)
	assert.Equal(suite.T(), 60, viewing.Duration)
	assert.Equal(suite.T(), ViewingStatusScheduled, viewing.Status)
	assert.Equal(suite.T(), ViewingTypeInPerson, viewing.ViewingType)
	assert.Equal(suite.T(), "John Viewer", viewing.ViewerName)
	assert.Equal(suite.T(), 2, viewing.GroupSize)
	assert.Equal(suite.T(), "Please have all lights on", viewing.SpecialRequests)
}

func (suite *ListingTestSuite) TestMaintenanceRequestCreation() {
	propertyID := domain.NewID()
	requestorID := domain.NewID()

	estimatedCost, _ := domain.NewMoney(500.00, "USD")

	request := &MaintenanceRequest{
		Entity:           domain.NewEntity(domain.NewID(), suite.tenantID, requestorID),
		PropertyID:       propertyID,
		RequestorID:      requestorID,
		RequestorType:    RequestorTypeTenant,
		Priority:         MaintenancePriorityHigh,
		Status:           MaintenanceStatusPending,
		Title:            "Leaky Faucet",
		Description:      "Kitchen faucet is leaking continuously",
		Category:         MaintenanceCategoryPlumbing,
		Location:         "Kitchen",
		RequestedAt:      time.Now().UTC(),
		EstimatedCost:    &estimatedCost,
		RequiresApproval: false,
		InternalNotes:    "Quick fix needed",
		TenantNotes:      "Started leaking yesterday",
		ImageURLs:        sliceToJSON([]string{"https://example.com/leak1.jpg", "https://example.com/leak2.jpg"}),
	}

	// Verify maintenance request fields
	assert.Equal(suite.T(), propertyID, request.PropertyID)
	assert.Equal(suite.T(), requestorID, request.RequestorID)
	assert.Equal(suite.T(), RequestorTypeTenant, request.RequestorType)
	assert.Equal(suite.T(), MaintenancePriorityHigh, request.Priority)
	assert.Equal(suite.T(), MaintenanceStatusPending, request.Status)
	assert.Equal(suite.T(), "Leaky Faucet", request.Title)
	assert.Equal(suite.T(), MaintenanceCategoryPlumbing, request.Category)
	assert.Equal(suite.T(), "Kitchen", request.Location)
	assert.Equal(suite.T(), &estimatedCost, request.EstimatedCost)
	assert.False(suite.T(), request.RequiresApproval)
	assert.Equal(suite.T(), 2, jsonArrayLen(request.ImageURLs))
}

func (suite *ListingTestSuite) TestListingTypes() {
	types := []ListingType{
		ListingTypeSale,
		ListingTypeRental,
	}

	for _, lType := range types {
		assert.NotEmpty(suite.T(), string(lType))
	}
}

func (suite *ListingTestSuite) TestListingStatuses() {
	statuses := []ListingStatus{
		ListingStatusDraft,
		ListingStatusActive,
		ListingStatusPaused,
		ListingStatusSold,
		ListingStatusRented,
		ListingStatusExpired,
		ListingStatusWithdrawn,
	}

	for _, status := range statuses {
		assert.NotEmpty(suite.T(), string(status))
	}
}

func (suite *ListingTestSuite) TestOfferStatuses() {
	statuses := []OfferStatus{
		OfferStatusPending,
		OfferStatusAccepted,
		OfferStatusRejected,
		OfferStatusCountered,
		OfferStatusExpired,
		OfferStatusWithdrawn,
	}

	for _, status := range statuses {
		assert.NotEmpty(suite.T(), string(status))
	}
}

func (suite *ListingTestSuite) TestApplicationStatuses() {
	statuses := []ApplicationStatus{
		ApplicationStatusPending,
		ApplicationStatusReviewing,
		ApplicationStatusApproved,
		ApplicationStatusRejected,
		ApplicationStatusWaitlisted,
		ApplicationStatusExpired,
	}

	for _, status := range statuses {
		assert.NotEmpty(suite.T(), string(status))
	}
}

func (suite *ListingTestSuite) TestViewingStatuses() {
	statuses := []ViewingStatus{
		ViewingStatusScheduled,
		ViewingStatusConfirmed,
		ViewingStatusCompleted,
		ViewingStatusCancelled,
		ViewingStatusNoShow,
	}

	for _, status := range statuses {
		assert.NotEmpty(suite.T(), string(status))
	}
}

func (suite *ListingTestSuite) TestViewingTypes() {
	types := []ViewingType{
		ViewingTypeInPerson,
		ViewingTypeVirtual,
		ViewingTypeSelf,
	}

	for _, vType := range types {
		assert.NotEmpty(suite.T(), string(vType))
	}
}

func (suite *ListingTestSuite) TestMaintenancePriorities() {
	priorities := []MaintenancePriority{
		MaintenancePriorityLow,
		MaintenancePriorityMedium,
		MaintenancePriorityHigh,
		MaintenancePriorityEmergency,
	}

	for _, priority := range priorities {
		assert.NotEmpty(suite.T(), string(priority))
	}
}

func (suite *ListingTestSuite) TestMaintenanceStatuses() {
	statuses := []MaintenanceStatus{
		MaintenanceStatusPending,
		MaintenanceStatusAssigned,
		MaintenanceStatusInProgress,
		MaintenanceStatusCompleted,
		MaintenanceStatusCancelled,
		MaintenanceStatusRejected,
	}

	for _, status := range statuses {
		assert.NotEmpty(suite.T(), string(status))
	}
}

func (suite *ListingTestSuite) TestMaintenanceCategories() {
	categories := []MaintenanceCategory{
		MaintenanceCategoryPlumbing,
		MaintenanceCategoryElectrical,
		MaintenanceCategoryHVAC,
		MaintenanceCategoryAppliances,
		MaintenanceCategoryFlooring,
		MaintenanceCategoryPainting,
		MaintenanceCategoryRoofing,
		MaintenanceCategoryWindows,
		MaintenanceCategoryDoors,
		MaintenanceCategoryCleaning,
		MaintenanceCategoryLandscaping,
		MaintenanceCategorySecurity,
		MaintenanceCategoryOther,
	}

	for _, category := range categories {
		assert.NotEmpty(suite.T(), string(category))
	}
}

func TestListingTestSuite(t *testing.T) {
	suite.Run(t, new(ListingTestSuite))
}
