package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// ptrID returns a pointer to the given domain.ID
func ptrID(id domain.ID) *domain.ID {
	return &id
}

// Test Suite for Renter Profile Service
type RenterProfileServiceTestSuite struct {
	suite.Suite
	service    *RenterProfileService
	renterRepo *MockRenterProfileRepository
	ctx        context.Context
	tenantID   domain.ID
	userID     domain.ID
	profileID  domain.ID
}

func (suite *RenterProfileServiceTestSuite) SetupTest() {
	suite.renterRepo = new(MockRenterProfileRepository)
	suite.service = NewRenterProfileService(suite.renterRepo, nil)
	suite.ctx = context.Background()
	suite.tenantID = domain.NewID()
	suite.userID = domain.NewID()
	suite.profileID = domain.NewID()
}

func (suite *RenterProfileServiceTestSuite) TestCreateRenterProfile_Success() {
	// Arrange
	userID := domain.NewID()
	req := CreateRenterProfileRequest{
		UserID:      ptrID(userID),
		FirstName:   "John",
		LastName:    "Doe",
		Email:       "john.doe@example.com",
		Phone:       "771234567",
		DateOfBirth: nil,
	}

	// Mock repository calls to check for duplicates
	suite.renterRepo.On("GetByEmail", suite.ctx, req.Email, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByPhone", suite.ctx, req.Phone, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByUserID", suite.ctx, *req.UserID, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	// Act
	result, err := suite.service.CreateRenterProfile(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result.RenterProfile)
	assert.Equal(suite.T(), req.UserID, result.RenterProfile.UserID)
	assert.Equal(suite.T(), req.FirstName, *result.RenterProfile.FirstName)
	assert.Equal(suite.T(), req.LastName, *result.RenterProfile.LastName)
	assert.Equal(suite.T(), req.Email, result.RenterProfile.Email)
	assert.Equal(suite.T(), req.Phone, result.RenterProfile.Phone)
	assert.Equal(suite.T(), rentalDomain.VerificationStatusPending, result.RenterProfile.VerificationStatus)
	suite.renterRepo.AssertExpectations(suite.T())
}

// TestCreateRenterProfile_BornUpcoming is Phase 6 of the lease-activation-flow
// design (§8.5 / §9): a renter created inline via the unified New-Lease
// new_renter path for a not-yet-active lease must be born Upcoming, not
// Active, so it mirrors the prospect-conversion path and only becomes Active
// once RenterStatusEventHandler observes rental.lease.activated.
func (suite *RenterProfileServiceTestSuite) TestCreateRenterProfile_BornUpcoming() {
	req := CreateRenterProfileRequest{
		FirstName:    "Bill",
		LastName:     "Clinton",
		Email:        "bill.clinton@example.com",
		Phone:        "771234569",
		BornUpcoming: true,
	}

	suite.renterRepo.On("GetByEmail", suite.ctx, req.Email, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByPhone", suite.ctx, req.Phone, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	result, err := suite.service.CreateRenterProfile(suite.ctx, req, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.RenterStatusUpcoming, result.RenterProfile.Status)
	suite.renterRepo.AssertExpectations(suite.T())
}

// TestCreateRenterProfile_DefaultsToActive confirms the standalone POST
// /renters path (no lease context, BornUpcoming left at its zero value) keeps
// the pre-existing Active-on-create behaviour.
func (suite *RenterProfileServiceTestSuite) TestCreateRenterProfile_DefaultsToActive() {
	req := CreateRenterProfileRequest{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane.doe.standalone@example.com",
		Phone:     "771234570",
	}

	suite.renterRepo.On("GetByEmail", suite.ctx, req.Email, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByPhone", suite.ctx, req.Phone, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	result, err := suite.service.CreateRenterProfile(suite.ctx, req, suite.tenantID, suite.userID)

	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), rentalDomain.RenterStatusActive, result.RenterProfile.Status)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestCreateRenterProfile_DuplicateEmail() {
	// Arrange
	req := CreateRenterProfileRequest{
		UserID:    ptrID(domain.NewID()),
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john.doe@example.com",
		Phone:     "771234567",
	}

	existingProfile, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"Jane",
		"Smith",
		req.Email, // Same email
		"771234568",
		suite.tenantID,
		suite.userID,
	)

	suite.renterRepo.On("GetByEmail", suite.ctx, req.Email, suite.tenantID).Return(existingProfile, nil)

	// Act
	result, err := suite.service.CreateRenterProfile(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), ErrDuplicateEmail, err)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestCreateRenterProfile_DuplicatePhone() {
	// Arrange
	req := CreateRenterProfileRequest{
		UserID:    ptrID(domain.NewID()),
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john.doe@example.com",
		Phone:     "771234567",
	}

	existingProfile, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"Jane",
		"Smith",
		"jane.smith@example.com",
		req.Phone, // Same phone
		suite.tenantID,
		suite.userID,
	)

	suite.renterRepo.On("GetByEmail", suite.ctx, req.Email, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByPhone", suite.ctx, req.Phone, suite.tenantID).Return(existingProfile, nil)

	// Act
	result, err := suite.service.CreateRenterProfile(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), ErrDuplicatePhone, err)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestGetRenterProfile_Success() {
	// Arrange
	profile, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"John",
		"Doe",
		"john.doe@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)
	profile.ID = suite.profileID

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, suite.profileID, suite.tenantID).Return(profile, nil)

	// Act
	result, err := suite.service.GetRenterProfile(suite.ctx, suite.profileID, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), suite.profileID, result.RenterProfile.ID)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestGetRenterProfile_NotFound() {
	// Arrange
	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, suite.profileID, suite.tenantID).Return(nil, domain.ErrNotFound)

	// Act
	result, err := suite.service.GetRenterProfile(suite.ctx, suite.profileID, suite.tenantID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), ErrRenterProfileNotFound, err)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestSetEmploymentInfo_Success() {
	// Arrange
	profile, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"John",
		"Doe",
		"john.doe@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)
	profile.ID = suite.profileID

	req := SetEmploymentInfoRequest{
		EmployerName:    "Tech Corp",
		JobTitle:        "Software Engineer",
		EmploymentType:  "full_time",
		StartDate:       time.Now().AddDate(-2, 0, 0),
		EmployerContact: "hr@techcorp.com",
		EmployerAddress: "123 Tech Street, Dakar",
		YearsEmployed:   2,
		IsCurrentJob:    true,
	}

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, suite.profileID, suite.tenantID).Return(profile, nil)
	suite.renterRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	// Act
	result, err := suite.service.SetEmploymentInfo(suite.ctx, suite.profileID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), req.EmployerName, result.RenterProfile.EmploymentInfo.EmployerName)
	assert.Equal(suite.T(), req.JobTitle, result.RenterProfile.EmploymentInfo.JobTitle)
	assert.Equal(suite.T(), req.EmploymentType, result.RenterProfile.EmploymentInfo.EmploymentType)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestSetFinancialInfo_Success() {
	// Arrange
	profile, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"John",
		"Doe",
		"john.doe@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)
	profile.ID = suite.profileID

	monthlyIncome := &domain.Money{Amount: 1500000, Currency: "XOF"}
	creditScore := 750
	req := SetFinancialInfoRequest{
		MonthlyIncome: monthlyIncome,
		CreditScore:   &creditScore,
		BankInfo: rentalDomain.BankInfo{
			BankName:      "Banque de l'Habitat du Sénégal",
			AccountType:   "checking",
			AccountExists: true,
		},
	}

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, suite.profileID, suite.tenantID).Return(profile, nil)
	suite.renterRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	// Act
	result, err := suite.service.SetFinancialInfo(suite.ctx, suite.profileID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), monthlyIncome.Amount, result.RenterProfile.MonthlyIncome.Amount)
	assert.Equal(suite.T(), creditScore, *result.RenterProfile.CreditScore)
	assert.Equal(suite.T(), req.BankInfo.BankName, result.RenterProfile.BankInfo.BankName)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestAddRentalHistory_Success() {
	// Arrange
	profile, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"John",
		"Doe",
		"john.doe@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)
	profile.ID = suite.profileID

	req := AddRentalHistoryRequest{
		PropertyAddress:  "456 Main Street, Dakar",
		LandlordName:     "Mr. Landlord",
		LandlordContact:  "landlord@example.com",
		StartDate:        time.Now().AddDate(-3, 0, 0),
		EndDate:          time.Now().AddDate(-1, 0, 0),
		MonthlyRent:      500000,
		Currency:         "XOF",
		ReasonForLeaving: "Found better place",
		CanContact:       true,
	}

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, suite.profileID, suite.tenantID).Return(profile, nil)
	suite.renterRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	// Act
	result, err := suite.service.AddRentalHistory(suite.ctx, suite.profileID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.RenterProfile.RentalHistory, 1)
	assert.Equal(suite.T(), req.PropertyAddress, result.RenterProfile.RentalHistory[0].PropertyAddress)
	assert.Equal(suite.T(), req.LandlordName, result.RenterProfile.RentalHistory[0].LandlordName)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestAddReference_Success() {
	// Arrange
	profile, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"John",
		"Doe",
		"john.doe@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)
	profile.ID = suite.profileID

	req := AddReferenceRequest{
		Name:         "Jane Smith",
		Relationship: "Friend",
		Phone:        "771234568",
		Email:        "jane.smith@example.com",
		YearsKnown:   5,
	}

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, suite.profileID, suite.tenantID).Return(profile, nil)
	suite.renterRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	// Act
	result, err := suite.service.AddReference(suite.ctx, suite.profileID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.RenterProfile.References, 1)
	assert.Equal(suite.T(), req.Name, result.RenterProfile.References[0].Name)
	assert.Equal(suite.T(), req.Relationship, result.RenterProfile.References[0].Relationship)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestUploadDocument_Success() {
	// Arrange
	profile, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"John",
		"Doe",
		"john.doe@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)
	profile.ID = suite.profileID

	req := UploadDocumentRequest{
		DocumentType: "identity",
		DocumentURL:  "https://storage.example.com/documents/identity123.pdf",
	}

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, suite.profileID, suite.tenantID).Return(profile, nil)
	suite.renterRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	// Act
	result, err := suite.service.UploadDocument(suite.ctx, suite.profileID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result.RenterProfile.Documents.IdentityDocumentURL)
	assert.Equal(suite.T(), req.DocumentURL, *result.RenterProfile.Documents.IdentityDocumentURL)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestVerifyTenant_Success() {
	// Arrange
	profile, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"John",
		"Doe",
		"john.doe@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)
	profile.ID = suite.profileID

	req := VerifyRenterRequest{
		Notes: "All documents verified successfully",
	}

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, suite.profileID, suite.tenantID).Return(profile, nil)
	suite.renterRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	// Act
	result, err := suite.service.VerifyRenter(suite.ctx, suite.profileID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.VerificationStatusVerified, result.RenterProfile.VerificationStatus)
	assert.NotNil(suite.T(), result.RenterProfile.VerifiedAt)
	assert.NotNil(suite.T(), result.RenterProfile.VerificationNotes)
	assert.Equal(suite.T(), req.Notes, *result.RenterProfile.VerificationNotes)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestRejectTenant_Success() {
	// Arrange
	profile, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"John",
		"Doe",
		"john.doe@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)
	profile.ID = suite.profileID

	req := RejectRenterRequest{
		Reason: "Insufficient income documentation",
	}

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, suite.profileID, suite.tenantID).Return(profile, nil)
	suite.renterRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	// Act
	result, err := suite.service.RejectRenter(suite.ctx, suite.profileID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.VerificationStatusRejected, result.RenterProfile.VerificationStatus)
	assert.NotNil(suite.T(), result.RenterProfile.VerificationNotes)
	assert.Equal(suite.T(), req.Reason, *result.RenterProfile.VerificationNotes)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestSetRentalPreferences_Success() {
	// Arrange
	profile, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"John",
		"Doe",
		"john.doe@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)
	profile.ID = suite.profileID

	moveInDate := time.Now().AddDate(0, 1, 0)
	req := SetRentalPreferencesRequest{
		MaxRent:           800000,
		Currency:          "XOF",
		PreferredAreas:    []string{"Plateau", "Mermoz"},
		MinBedrooms:       2,
		MinBathrooms:      1,
		PetFriendly:       true,
		FurnishedRequired: false,
		ParkingRequired:   true,
		PreferredMoveIn:   &moveInDate,
	}

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, suite.profileID, suite.tenantID).Return(profile, nil)
	suite.renterRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	// Act
	result, err := suite.service.SetRentalPreferences(suite.ctx, suite.profileID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), req.MaxRent, result.RenterProfile.RentalPreferences.MaxRent)
	assert.Equal(suite.T(), req.Currency, result.RenterProfile.RentalPreferences.Currency)
	assert.Equal(suite.T(), req.PreferredAreas, result.RenterProfile.RentalPreferences.PreferredAreas)
	assert.Equal(suite.T(), req.MinBedrooms, result.RenterProfile.RentalPreferences.MinBedrooms)
	assert.Equal(suite.T(), req.PetFriendly, result.RenterProfile.RentalPreferences.PetFriendly)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestListRenterProfiles_Success() {
	// Arrange
	profile1, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"John",
		"Doe",
		"john.doe@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)

	profile2, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"Jane",
		"Smith",
		"jane.smith@example.com",
		"771234568",
		suite.tenantID,
		suite.userID,
	)

	profiles := []*rentalDomain.RenterProfile{profile1, profile2}
	page := 1
	pageSize := 10
	offset := 0

	suite.renterRepo.On("List", suite.ctx, suite.tenantID, offset, pageSize).Return(profiles, nil)
	suite.renterRepo.On("Count", suite.ctx, suite.tenantID).Return(int64(2), nil)

	// Act
	result, err := suite.service.ListRenterProfiles(suite.ctx, suite.tenantID, page, pageSize)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.RenterProfiles, 2)
	assert.Equal(suite.T(), int64(2), result.Total)
	assert.Equal(suite.T(), page, result.Page)
	assert.Equal(suite.T(), pageSize, result.PageSize)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestListRenterProfiles_WithVerificationStatusFilter() {
	// Arrange
	profile1, _ := rentalDomain.NewRenterProfile(
		domain.NewID(), "John", "Doe", "john@example.com", "771234567",
		suite.tenantID, suite.userID,
	)
	profiles := []*rentalDomain.RenterProfile{profile1}
	page := 1
	pageSize := 10
	offset := 0

	filters := &rentalDomain.RenterListFilters{
		VerificationStatus: "pending",
	}

	suite.renterRepo.On("ListWithFilters", suite.ctx, suite.tenantID, filters, offset, pageSize).Return(profiles, nil)
	suite.renterRepo.On("CountWithFilters", suite.ctx, suite.tenantID, filters).Return(int64(1), nil)

	// Act
	result, err := suite.service.ListRenterProfiles(suite.ctx, suite.tenantID, page, pageSize, filters)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.RenterProfiles, 1)
	assert.Equal(suite.T(), int64(1), result.Total)
	// Verify ListWithFilters was called (not unfiltered List)
	suite.renterRepo.AssertNotCalled(suite.T(), "List")
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestListRenterProfiles_WithIDVerificationStatusFilter() {
	// Arrange
	profile1, _ := rentalDomain.NewRenterProfile(
		domain.NewID(), "Jane", "Smith", "jane@example.com", "771234568",
		suite.tenantID, suite.userID,
	)
	profiles := []*rentalDomain.RenterProfile{profile1}
	page := 1
	pageSize := 10
	offset := 0

	filters := &rentalDomain.RenterListFilters{
		IDVerificationStatus: "pending",
	}

	suite.renterRepo.On("ListWithFilters", suite.ctx, suite.tenantID, filters, offset, pageSize).Return(profiles, nil)
	suite.renterRepo.On("CountWithFilters", suite.ctx, suite.tenantID, filters).Return(int64(1), nil)

	// Act
	result, err := suite.service.ListRenterProfiles(suite.ctx, suite.tenantID, page, pageSize, filters)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.RenterProfiles, 1)
	// Verify ListWithFilters was called (not unfiltered List)
	suite.renterRepo.AssertNotCalled(suite.T(), "List")
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestListRenterProfiles_NoFilters_UsesUnfilteredList() {
	// Arrange
	profile1, _ := rentalDomain.NewRenterProfile(
		domain.NewID(), "John", "Doe", "john@example.com", "771234567",
		suite.tenantID, suite.userID,
	)
	profiles := []*rentalDomain.RenterProfile{profile1}
	page := 1
	pageSize := 10
	offset := 0

	suite.renterRepo.On("List", suite.ctx, suite.tenantID, offset, pageSize).Return(profiles, nil)
	suite.renterRepo.On("Count", suite.ctx, suite.tenantID).Return(int64(1), nil)

	// Act — no filters passed
	result, err := suite.service.ListRenterProfiles(suite.ctx, suite.tenantID, page, pageSize)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	// Verify unfiltered List was called (not ListWithFilters)
	suite.renterRepo.AssertNotCalled(suite.T(), "ListWithFilters")
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestListRenterProfiles_EmptyFilters_UsesUnfilteredList() {
	// Arrange
	profiles := []*rentalDomain.RenterProfile{}
	page := 1
	pageSize := 10
	offset := 0

	// All filter fields empty — should use unfiltered path
	filters := &rentalDomain.RenterListFilters{}

	suite.renterRepo.On("List", suite.ctx, suite.tenantID, offset, pageSize).Return(profiles, nil)
	suite.renterRepo.On("Count", suite.ctx, suite.tenantID).Return(int64(0), nil)

	// Act
	result, err := suite.service.ListRenterProfiles(suite.ctx, suite.tenantID, page, pageSize, filters)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), int64(0), result.Total)
	suite.renterRepo.AssertNotCalled(suite.T(), "ListWithFilters")
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestGetPendingVerification_Success() {
	// Arrange
	profile1, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"John",
		"Doe",
		"john.doe@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)

	profile2, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"Jane",
		"Smith",
		"jane.smith@example.com",
		"771234568",
		suite.tenantID,
		suite.userID,
	)

	profiles := []*rentalDomain.RenterProfile{profile1, profile2}

	suite.renterRepo.On("FindPendingVerification", suite.ctx, suite.tenantID).Return(profiles, nil)

	// Act
	result, err := suite.service.GetPendingVerification(suite.ctx, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.RenterProfiles, 2)
	assert.Equal(suite.T(), int64(2), result.Total)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestVerifyTenantForLease_Success() {
	// Arrange
	profile, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"John",
		"Doe",
		"john.doe@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)
	profile.ID = suite.profileID

	// Set monthly income to 1.5M XOF (qualifies for 500K rent)
	monthlyIncome := &domain.Money{Amount: 1500000, Currency: "XOF"}
	profile.MonthlyIncome = monthlyIncome

	// Add some rental history
	rentalHistory := rentalDomain.RentalHistoryEntry{
		PropertyAddress:  "123 Main St",
		LandlordName:     "Mr. Landlord",
		LandlordContact:  "landlord@example.com",
		StartDate:        time.Now().AddDate(-3, 0, 0),
		EndDate:          time.Now().AddDate(-1, 0, 0),
		MonthlyRent:      400000,
		Currency:         "XOF",
		ReasonForLeaving: "Found better place",
		CanContact:       true,
	}
	profile.RentalHistory = []rentalDomain.RentalHistoryEntry{rentalHistory}

	// Set some documents
	identityURL := "https://example.com/id.pdf"
	incomeURL := "https://example.com/income.pdf"
	profile.Documents.IdentityDocumentURL = &identityURL
	profile.Documents.IncomeProofURL = &incomeURL

	monthlyRent := domain.Money{Amount: 500000, Currency: "XOF"}

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, suite.profileID, suite.tenantID).Return(profile, nil)

	// Act
	result, err := suite.service.VerifyTenantForLease(suite.ctx, suite.profileID, suite.tenantID, monthlyRent)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.True(suite.T(), result.IncomeQualified) // 1.5M / 500K = 3.0, meets 3x requirement
	assert.Equal(suite.T(), 3.0, result.IncomeToRentRatio)
	assert.Len(suite.T(), result.RequiredDocuments, 4)
	assert.Len(suite.T(), result.MissingDocuments, 2) // employment_letter and bank_statement missing
	assert.Contains(suite.T(), result.MissingDocuments, "employment_letter")
	assert.Contains(suite.T(), result.MissingDocuments, "bank_statement")
	assert.Equal(suite.T(), 2, result.YearsRentalHistory)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestSearchRenterProfiles_Success() {
	// Arrange
	profile1, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"John",
		"Doe",
		"john.doe@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)

	profiles := []*rentalDomain.RenterProfile{profile1}

	criteria := rentalDomain.RenterSearchCriteria{
		TenantID:  suite.tenantID,
		FirstName: profile1.FirstName, // FirstName is already *string
		Offset:    0,
		Limit:     10,
	}

	suite.renterRepo.On("Search", suite.ctx, criteria).Return(profiles, nil)

	// Act
	result, err := suite.service.SearchRenterProfiles(suite.ctx, criteria)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.RenterProfiles, 1)
	assert.Equal(suite.T(), int64(1), result.Total)
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestCreateRenterProfile_WithRenterCodeGeneration() {
	// Arrange
	userID := domain.NewID()
	req := CreateRenterProfileRequest{
		UserID:    ptrID(userID),
		FirstName: "Alice",
		LastName:  "Martin",
		Email:     "alice.martin@example.com",
		Phone:     "771234569",
	}

	// Wire the RenterCodeService into the service under test
	codeService := NewRenterCodeService(suite.renterRepo)
	suite.service.SetRenterCodeService(codeService)

	// Mock repository calls for duplicate checks
	suite.renterRepo.On("GetByEmail", suite.ctx, req.Email, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByPhone", suite.ctx, req.Phone, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByUserID", suite.ctx, *req.UserID, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	// Mock RenterCodeExists to return false (no collision)
	suite.renterRepo.On("RenterCodeExists", suite.ctx, suite.tenantID, mock.MatchedBy(func(code string) bool {
		return len(code) >= 3 && code[:2] == "R-"
	})).Return(false, nil)

	// Mock Update for the best-effort code update after Create
	suite.renterRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	// Act
	result, err := suite.service.CreateRenterProfile(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result.RenterProfile)
	assert.NotNil(suite.T(), result.RenterProfile.RenterCode, "RenterCode should be auto-generated")
	assert.True(suite.T(), len(*result.RenterProfile.RenterCode) >= 3, "RenterCode should be at least 3 characters")
	assert.Equal(suite.T(), "R-", (*result.RenterProfile.RenterCode)[:2], "RenterCode should start with R-")
	suite.renterRepo.AssertExpectations(suite.T())
}

func (suite *RenterProfileServiceTestSuite) TestUpdateRenterProfile_Success() {
	// Arrange
	profile, _ := rentalDomain.NewRenterProfile(
		domain.NewID(),
		"John",
		"Doe",
		"john.doe@example.com",
		"771234567",
		suite.tenantID,
		suite.userID,
	)
	profile.ID = suite.profileID

	newFirstName := "Jonathan"
	newEmail := "jonathan.doe@example.com"
	req := UpdateRenterProfileRequest{
		FirstName: &newFirstName,
		Email:     &newEmail,
	}

	suite.renterRepo.On("GetByIDWithTenant", suite.ctx, suite.profileID, suite.tenantID).Return(profile, nil)
	suite.renterRepo.On("GetByEmail", suite.ctx, newEmail, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	// Act
	result, err := suite.service.UpdateRenterProfile(suite.ctx, suite.profileID, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result.RenterProfile.FirstName)
	assert.Equal(suite.T(), newFirstName, *result.RenterProfile.FirstName)
	assert.Equal(suite.T(), newEmail, result.RenterProfile.Email)
	assert.NotNil(suite.T(), result.RenterProfile.LastName)
	assert.Equal(suite.T(), "Doe", *result.RenterProfile.LastName) // Unchanged
	suite.renterRepo.AssertExpectations(suite.T())
}

// TestCreateRenterProfile_WithAllNewFields verifies that all 10 new fields introduced
// in CreateRenterProfileRequest are properly mapped onto the saved domain entity.
func (suite *RenterProfileServiceTestSuite) TestCreateRenterProfile_WithAllNewFields() {
	// Arrange
	userID := domain.NewID()
	req := CreateRenterProfileRequest{
		UserID:                       ptrID(userID),
		FirstName:                    "Amadou",
		LastName:                     "Diallo",
		Email:                        "amadou.diallo@example.com",
		Phone:                        "771234570",
		IDType:                       "passport",
		IDNumber:                     "PB123456",
		EmployerName:                 "Dakar Tech SA",
		JobTitle:                     "Software Engineer",
		EmploymentStatus:             "employed",
		MonthlyIncome:                2000000,
		IncomeCurrency:               "XOF",
		EmergencyContactName:         "Fatou Diallo",
		EmergencyContactPhone:        "771234571",
		EmergencyContactRelationship: "spouse",
	}

	// Capture the entity passed to Create so we can assert its fields
	var savedProfile *rentalDomain.Renter
	suite.renterRepo.On("GetByEmail", suite.ctx, req.Email, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByPhone", suite.ctx, req.Phone, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByUserID", suite.ctx, *req.UserID, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Renter")).
		Run(func(args mock.Arguments) {
			savedProfile = args.Get(1).(*rentalDomain.Renter)
		}).
		Return(nil)

	// Act
	result, err := suite.service.CreateRenterProfile(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert - no error and result is valid
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result.RenterProfile)
	assert.NotNil(suite.T(), savedProfile)

	// Government ID fields
	assert.Equal(suite.T(), "passport", savedProfile.GovernmentIDType)
	assert.Equal(suite.T(), "PB123456", savedProfile.GovernmentID)

	// Employment fields mapped onto EmploymentInfo struct
	assert.Equal(suite.T(), "Dakar Tech SA", savedProfile.EmploymentInfo.EmployerName)
	assert.Equal(suite.T(), "Software Engineer", savedProfile.EmploymentInfo.JobTitle)
	assert.Equal(suite.T(), "employed", savedProfile.EmploymentInfo.EmploymentType)

	// Monthly income creates a *domain.Money with correct amount and currency
	assert.NotNil(suite.T(), savedProfile.MonthlyIncome)
	assert.Equal(suite.T(), int64(2000000), savedProfile.MonthlyIncome.Amount)
	assert.Equal(suite.T(), "XOF", savedProfile.MonthlyIncome.Currency)

	// Emergency contact fields stored in individual columns
	assert.Equal(suite.T(), "Fatou Diallo", savedProfile.EmergencyContactName)
	assert.Equal(suite.T(), "771234571", savedProfile.EmergencyContactPhone)
	assert.Equal(suite.T(), "spouse", savedProfile.EmergencyContactRelationship)

	suite.renterRepo.AssertExpectations(suite.T())
}

// TestCreateRenterProfile_DefaultCurrencyXOF verifies that when MonthlyIncome > 0
// but IncomeCurrency is empty, the currency defaults to "XOF".
func (suite *RenterProfileServiceTestSuite) TestCreateRenterProfile_DefaultCurrencyXOF() {
	// Arrange
	userID := domain.NewID()
	req := CreateRenterProfileRequest{
		UserID:        ptrID(userID),
		FirstName:     "Moussa",
		LastName:      "Traore",
		Email:         "moussa.traore@example.com",
		Phone:         "771234572",
		MonthlyIncome: 1500000,
		// IncomeCurrency intentionally omitted
	}

	var savedProfile *rentalDomain.Renter
	suite.renterRepo.On("GetByEmail", suite.ctx, req.Email, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByPhone", suite.ctx, req.Phone, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByUserID", suite.ctx, *req.UserID, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Renter")).
		Run(func(args mock.Arguments) {
			savedProfile = args.Get(1).(*rentalDomain.Renter)
		}).
		Return(nil)

	// Act
	result, err := suite.service.CreateRenterProfile(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), savedProfile)
	assert.NotNil(suite.T(), savedProfile.MonthlyIncome)
	assert.Equal(suite.T(), int64(1500000), savedProfile.MonthlyIncome.Amount)
	assert.Equal(suite.T(), "XOF", savedProfile.MonthlyIncome.Currency)

	suite.renterRepo.AssertExpectations(suite.T())
}

// TestCreateRenterProfile_ZeroIncomeSkipsMoneyObject verifies that when MonthlyIncome
// is zero (not provided), no MonthlyIncome value object is created.
func (suite *RenterProfileServiceTestSuite) TestCreateRenterProfile_ZeroIncomeSkipsMoneyObject() {
	// Arrange
	userID := domain.NewID()
	req := CreateRenterProfileRequest{
		UserID:    ptrID(userID),
		FirstName: "Aissatou",
		LastName:  "Ba",
		Email:     "aissatou.ba@example.com",
		Phone:     "771234573",
		// MonthlyIncome intentionally zero / omitted
	}

	var savedProfile *rentalDomain.Renter
	suite.renterRepo.On("GetByEmail", suite.ctx, req.Email, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByPhone", suite.ctx, req.Phone, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByUserID", suite.ctx, *req.UserID, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Renter")).
		Run(func(args mock.Arguments) {
			savedProfile = args.Get(1).(*rentalDomain.Renter)
		}).
		Return(nil)

	// Act
	result, err := suite.service.CreateRenterProfile(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), savedProfile)
	assert.Nil(suite.T(), savedProfile.MonthlyIncome)

	suite.renterRepo.AssertExpectations(suite.T())
}

// TestCreateRenterProfile_PartialNewFields verifies that only the fields explicitly
// provided are set — empty strings do not overwrite zero values on the entity.
func (suite *RenterProfileServiceTestSuite) TestCreateRenterProfile_PartialNewFields() {
	// Arrange — only government ID fields supplied
	userID := domain.NewID()
	req := CreateRenterProfileRequest{
		UserID:    ptrID(userID),
		FirstName: "Ibrahima",
		LastName:  "Sow",
		Email:     "ibrahima.sow@example.com",
		Phone:     "771234574",
		IDType:    "national_id",
		IDNumber:  "NID987654",
		// No employment, financial, or emergency contact fields
	}

	var savedProfile *rentalDomain.Renter
	suite.renterRepo.On("GetByEmail", suite.ctx, req.Email, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByPhone", suite.ctx, req.Phone, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByUserID", suite.ctx, *req.UserID, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Renter")).
		Run(func(args mock.Arguments) {
			savedProfile = args.Get(1).(*rentalDomain.Renter)
		}).
		Return(nil)

	// Act
	result, err := suite.service.CreateRenterProfile(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), savedProfile)

	// Government ID fields set
	assert.Equal(suite.T(), "national_id", savedProfile.GovernmentIDType)
	assert.Equal(suite.T(), "NID987654", savedProfile.GovernmentID)

	// Employment and emergency contact fields remain at zero values
	assert.Equal(suite.T(), "", savedProfile.EmploymentInfo.EmployerName)
	assert.Equal(suite.T(), "", savedProfile.EmploymentInfo.JobTitle)
	assert.Equal(suite.T(), "", savedProfile.EmploymentInfo.EmploymentType)
	assert.Nil(suite.T(), savedProfile.MonthlyIncome)
	assert.Equal(suite.T(), "", savedProfile.EmergencyContactName)
	assert.Equal(suite.T(), "", savedProfile.EmergencyContactPhone)
	assert.Equal(suite.T(), "", savedProfile.EmergencyContactRelationship)

	suite.renterRepo.AssertExpectations(suite.T())
}

// TestCreateRenterProfile_EmergencyContactReturnedOnResult verifies that emergency
// contact fields stored on the entity are accessible via the returned response.
func (suite *RenterProfileServiceTestSuite) TestCreateRenterProfile_EmergencyContactReturnedOnResult() {
	// Arrange
	userID := domain.NewID()
	req := CreateRenterProfileRequest{
		UserID:                       ptrID(userID),
		FirstName:                    "Oumar",
		LastName:                     "Ndiaye",
		Email:                        "oumar.ndiaye@example.com",
		Phone:                        "771234575",
		EmergencyContactName:         "Mariama Ndiaye",
		EmergencyContactPhone:        "771234576",
		EmergencyContactRelationship: "parent",
	}

	suite.renterRepo.On("GetByEmail", suite.ctx, req.Email, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByPhone", suite.ctx, req.Phone, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("GetByUserID", suite.ctx, *req.UserID, suite.tenantID).Return(nil, domain.ErrNotFound)
	suite.renterRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.Renter")).Return(nil)

	// Act
	result, err := suite.service.CreateRenterProfile(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert — individual DB columns on the returned profile must be populated
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), "Mariama Ndiaye", result.RenterProfile.EmergencyContactName)
	assert.Equal(suite.T(), "771234576", result.RenterProfile.EmergencyContactPhone)
	assert.Equal(suite.T(), "parent", result.RenterProfile.EmergencyContactRelationship)

	suite.renterRepo.AssertExpectations(suite.T())
}

func TestRenterProfileServiceTestSuite(t *testing.T) {
	suite.Run(t, new(RenterProfileServiceTestSuite))
}
