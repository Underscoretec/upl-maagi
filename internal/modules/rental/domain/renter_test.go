package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
)

type RenterProfileTestSuite struct {
	suite.Suite
	tenantUserID domain.ID
	tenantOrgID  domain.ID
	createdBy    domain.ID
}

func (suite *RenterProfileTestSuite) SetupTest() {
	suite.tenantUserID = domain.NewID()
	suite.tenantOrgID = domain.NewID()
	suite.createdBy = domain.NewID()
}

func TestRenterProfileSuite(t *testing.T) {
	suite.Run(t, new(RenterProfileTestSuite))
}

// Test NewRenterProfile creation
func (suite *RenterProfileTestSuite) TestNewRenterProfile_Success() {
	// Arrange
	firstName := "John"
	lastName := "Doe"
	email := "john.doe@example.com"
	phone := "+221771234567"

	// Act
	renterProfile, err := NewRenterProfile(
		suite.tenantUserID,
		firstName,
		lastName,
		email,
		phone,
		suite.tenantOrgID,
		suite.createdBy,
	)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), renterProfile)
	assert.NotNil(suite.T(), renterProfile.UserID)
	assert.Equal(suite.T(), suite.tenantUserID, *renterProfile.UserID)
	assert.NotNil(suite.T(), renterProfile.FirstName)
	assert.Equal(suite.T(), firstName, *renterProfile.FirstName)
	assert.NotNil(suite.T(), renterProfile.LastName)
	assert.Equal(suite.T(), lastName, *renterProfile.LastName)
	assert.Equal(suite.T(), email, renterProfile.Email)
	assert.Equal(suite.T(), phone, renterProfile.Phone)
	assert.Equal(suite.T(), suite.tenantOrgID, renterProfile.TenantID)
	assert.Equal(suite.T(), suite.createdBy, renterProfile.CreatedBy)
}

func (suite *RenterProfileTestSuite) TestNewRenterProfile_ValidationErrors() {
	testCases := []struct {
		name      string
		firstName string
		lastName  string
		email     string
		phone     string
		wantErr   bool
	}{
		{
			name:      "empty first name",
			firstName: "",
			lastName:  "Doe",
			email:     "john.doe@example.com",
			phone:     "+221771234567",
			wantErr:   true,
		},
		{
			name:      "empty last name",
			firstName: "John",
			lastName:  "",
			email:     "john.doe@example.com",
			phone:     "+221771234567",
			wantErr:   true,
		},
		{
			name:      "empty email",
			firstName: "John",
			lastName:  "Doe",
			email:     "",
			phone:     "+221771234567",
			wantErr:   true,
		},
		{
			name:      "invalid email",
			firstName: "John",
			lastName:  "Doe",
			email:     "invalid-email",
			phone:     "+221771234567",
			wantErr:   true,
		},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func(t *testing.T) {
			_, err := NewRenterProfile(
				suite.tenantUserID,
				tc.firstName,
				tc.lastName,
				tc.email,
				tc.phone,
				suite.tenantOrgID,
				suite.createdBy,
			)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Test NewRenterProfileFromProspect
func (suite *RenterProfileTestSuite) TestNewRenterProfileFromProspect_Success() {
	// Create an approved prospect first
	prospect := suite.createApprovedProspect()
	
	userID := domain.NewID()
	conversionNotes := "Converted from prospect"

	// Act
	renterProfile, err := NewRenterProfileFromProspect(
		prospect,
		userID,
		suite.createdBy,
		conversionNotes,
	)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), renterProfile)
	assert.NotNil(suite.T(), renterProfile.UserID)
	assert.Equal(suite.T(), userID, *renterProfile.UserID)
	assert.NotNil(suite.T(), renterProfile.FirstName)
	assert.Equal(suite.T(), prospect.FirstName, *renterProfile.FirstName)
	assert.NotNil(suite.T(), renterProfile.LastName)
	assert.Equal(suite.T(), prospect.LastName, *renterProfile.LastName)
	assert.Equal(suite.T(), prospect.Email, renterProfile.Email)
	assert.Equal(suite.T(), prospect.PhoneNumber, renterProfile.Phone)
	assert.NotNil(suite.T(), renterProfile.ConversionNotes)
	assert.Equal(suite.T(), conversionNotes, *renterProfile.ConversionNotes)
}

func (suite *RenterProfileTestSuite) TestNewRenterProfileFromProspect_NotApproved() {
	// Create a prospect that is not approved
	prospect, _ := NewProspect(
		"test@example.com",
		"John",
		"Doe",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)

	userID := domain.NewID()
	conversionNotes := "Should fail"

	// Act
	_, err := NewRenterProfileFromProspect(
		prospect,
		userID,
		suite.createdBy,
		conversionNotes,
	)

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "can only convert approved prospects")
}

// Test UpdatePersonalInfo with secondary phone
func (suite *RenterProfileTestSuite) TestUpdatePersonalInfo_WithSecondaryPhone() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)

	updatedBy := domain.NewID()
	secondaryPhone := "+221778765432"

	// Act
	err = profile.UpdatePersonalInfo(
		"Jane",
		"Smith",
		"jane.smith@example.com",
		"+221779999999",
		secondaryPhone,
		nil,
		updatedBy,
	)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), profile.FirstName)
	assert.Equal(suite.T(), "Jane", *profile.FirstName)
	assert.NotNil(suite.T(), profile.LastName)
	assert.Equal(suite.T(), "Smith", *profile.LastName)
	assert.Equal(suite.T(), "jane.smith@example.com", profile.Email)
	assert.Equal(suite.T(), "+221779999999", profile.Phone)
	assert.Equal(suite.T(), secondaryPhone, profile.SecondaryPhone)
	assert.Equal(suite.T(), updatedBy, profile.UpdatedBy)
}

func (suite *RenterProfileTestSuite) TestUpdatePersonalInfo_EmptySecondaryPhone() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)

	updatedBy := domain.NewID()

	// Act - empty secondary phone should be valid
	err = profile.UpdatePersonalInfo(
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		"", // empty secondary phone
		nil,
		updatedBy,
	)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "", profile.SecondaryPhone)
}

func (suite *RenterProfileTestSuite) TestUpdatePersonalInfo_ClearSecondaryPhone() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)

	updatedBy := domain.NewID()

	// First set a secondary phone
	err = profile.UpdatePersonalInfo(
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		"+221778765432",
		nil,
		updatedBy,
	)
	suite.Require().NoError(err)
	assert.Equal(suite.T(), "+221778765432", profile.SecondaryPhone)

	// Then clear it
	err = profile.UpdatePersonalInfo(
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		"", // clear secondary phone
		nil,
		updatedBy,
	)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "", profile.SecondaryPhone)
}

// Test identity data methods
func (suite *RenterProfileTestSuite) TestIsIdentityEncrypted_Plaintext() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)

	// Act & Assert
	assert.False(suite.T(), profile.IsIdentityEncrypted())
}

func (suite *RenterProfileTestSuite) TestIsIdentityEncrypted_Encrypted() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)

	// Set encryption status
	profile.DataEncryptionStatus = RenterEncryptionStatusEncrypted
	keyVersion := 1
	profile.IdentityKeyVersion = &keyVersion

	// Act & Assert
	assert.True(suite.T(), profile.IsIdentityEncrypted())
}

func (suite *RenterProfileTestSuite) TestSetIdentityData() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)

	// Create identity data
	identityData := RenterIdentityData{
		IDType:               "passport",
		IDIssuingCountry:     "CIV",
		IDVerificationStatus: IDVerificationStatusPending,
	}

	// Act
	profile.SetIdentityData(identityData, suite.createdBy)

	// Assert
	assert.Equal(suite.T(), "passport", profile.GovernmentIDType)
	assert.Equal(suite.T(), "CIV", profile.IDIssuingCountry)
	assert.Equal(suite.T(), IDVerificationStatusPending, profile.IDVerificationStatus)
}

func (suite *RenterProfileTestSuite) TestVerifyIdentity() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)
	profile.GovernmentIDType = "passport"
	profile.IDVerificationStatus = IDVerificationStatusPending

	// Act
	err = profile.VerifyIdentity(suite.createdBy)

	// Assert
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), profile.IsIDVerified())
	assert.Equal(suite.T(), IDVerificationStatusVerified, profile.IDVerificationStatus)
	assert.NotNil(suite.T(), profile.IDVerifiedBy)
	assert.NotNil(suite.T(), profile.IDVerifiedAt)
}

func (suite *RenterProfileTestSuite) TestVerifyIdentity_AlreadyVerified() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)
	profile.IDVerificationStatus = IDVerificationStatusVerified

	// Act
	err = profile.VerifyIdentity(suite.createdBy)

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "already verified")
}

func (suite *RenterProfileTestSuite) TestRejectIdentity() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)
	profile.GovernmentIDType = "passport"
	profile.IDVerificationStatus = IDVerificationStatusPending

	// Act
	err = profile.RejectIdentity(suite.createdBy, "Document expired")

	// Assert
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), profile.IsIDVerified())
	assert.Equal(suite.T(), IDVerificationStatusRejected, profile.IDVerificationStatus)
}

func (suite *RenterProfileTestSuite) TestRejectIdentity_EmptyReason() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)

	// Act
	err = profile.RejectIdentity(suite.createdBy, "")

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "reason is required")
}

func (suite *RenterProfileTestSuite) TestGetIdentityData() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)
	profile.GovernmentIDType = "passport"
	profile.IDIssuingCountry = "CIV"
	profile.IDVerificationStatus = IDVerificationStatusVerified

	// Act
	identityData := profile.GetIdentityData()

	// Assert
	assert.Equal(suite.T(), "passport", identityData.IDType)
	assert.Equal(suite.T(), "CIV", identityData.IDIssuingCountry)
	assert.Equal(suite.T(), IDVerificationStatusVerified, identityData.IDVerificationStatus)
}

func (suite *RenterProfileTestSuite) TestGetGovernmentIDMasked() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)
	profile.GovernmentID = "AB1234567" // 9 characters

	// Act
	masked := profile.GetGovernmentIDMasked()

	// Assert
	// Masking shows last 4 chars, so "AB1234567" -> "*****4567"
	assert.Contains(suite.T(), masked, "4567")
	assert.Contains(suite.T(), masked, "*")
}

// ---------------------------------------------------------------------------
// BeforeSave / AfterFind emergency contact round-trip tests
// ---------------------------------------------------------------------------

// TestBeforeSave_SyncsEmergencyContactValueObjectToColumns verifies that when
// EmergencyContact value object has data, BeforeSave copies it to the individual
// database columns.
func (suite *RenterProfileTestSuite) TestBeforeSave_SyncsEmergencyContactValueObjectToColumns() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)

	profile.EmergencyContact = EmergencyContactInfo{
		Name:         "Jane Doe",
		Phone:        "+221770000001",
		Relationship: "spouse",
	}

	// Act — pass nil for tx; BeforeSave does not use the transaction object
	err = profile.SyncToColumns()

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Jane Doe", profile.EmergencyContactName)
	assert.Equal(suite.T(), "+221770000001", profile.EmergencyContactPhone)
	assert.Equal(suite.T(), "spouse", profile.EmergencyContactRelationship)
}

// TestBeforeSave_PreservesDirectColumnAssignmentWhenValueObjectIsEmpty verifies that
// when EmergencyContact value object is empty (as it is after direct column assignment
// in CreateRenterProfile), BeforeSave does NOT clear the individual columns.
func (suite *RenterProfileTestSuite) TestBeforeSave_PreservesDirectColumnAssignmentWhenValueObjectIsEmpty() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)

	// Simulate what CreateRenterProfile does — write directly to columns, leave
	// the value object empty.
	profile.EmergencyContactName = "Fatou Diallo"
	profile.EmergencyContactPhone = "+221770000002"
	profile.EmergencyContactRelationship = "parent"
	// EmergencyContact value object intentionally left as zero value

	// Act
	err = profile.SyncToColumns()

	// Assert — columns must not be cleared
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Fatou Diallo", profile.EmergencyContactName)
	assert.Equal(suite.T(), "+221770000002", profile.EmergencyContactPhone)
	assert.Equal(suite.T(), "parent", profile.EmergencyContactRelationship)
}

// TestAfterFind_ReconstructsEmergencyContactFromColumns verifies that after loading
// a record from the database, AfterFind populates the EmergencyContact value object
// from the individual columns.
func (suite *RenterProfileTestSuite) TestAfterFind_ReconstructsEmergencyContactFromColumns() {
	// Arrange — simulate a record as GORM would load it from the database
	profile := &Renter{
		EmergencyContactName:         "Amadou Ba",
		EmergencyContactPhone:        "+221770000003",
		EmergencyContactRelationship: "sibling",
	}

	// Act
	err := profile.HydrateFromColumns()

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Amadou Ba", profile.EmergencyContact.Name)
	assert.Equal(suite.T(), "+221770000003", profile.EmergencyContact.Phone)
	assert.Equal(suite.T(), "sibling", profile.EmergencyContact.Relationship)
}

// TestAfterFind_EmptyColumnsProduceEmptyValueObject verifies that when all emergency
// contact columns are empty in the database, the reconstructed value object is also
// entirely empty (no partial population).
func (suite *RenterProfileTestSuite) TestAfterFind_EmptyColumnsProduceEmptyValueObject() {
	// Arrange
	profile := &Renter{
		EmergencyContactName:         "",
		EmergencyContactPhone:        "",
		EmergencyContactRelationship: "",
	}

	// Act
	err := profile.HydrateFromColumns()

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "", profile.EmergencyContact.Name)
	assert.Equal(suite.T(), "", profile.EmergencyContact.Phone)
	assert.Equal(suite.T(), "", profile.EmergencyContact.Relationship)
}

// TestBeforeSaveAfterFind_RoundTrip verifies that the full round-trip of setting
// individual columns, saving, then loading produces the correct value object state.
func (suite *RenterProfileTestSuite) TestBeforeSaveAfterFind_RoundTrip() {
	// Arrange — write to columns directly (as CreateRenterProfile does)
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"Oumar",
		"Ndiaye",
		"oumar.ndiaye@example.com",
		"+221771234568",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)

	profile.EmergencyContactName = "Mariama Ndiaye"
	profile.EmergencyContactPhone = "+221770000004"
	profile.EmergencyContactRelationship = "parent"

	// Simulate BeforeSave (should not clear the columns)
	err = profile.SyncToColumns()
	suite.Require().NoError(err)

	// Simulate what the DB returns (columns are preserved), then AfterFind runs
	// to reconstruct the value object.
	err = profile.HydrateFromColumns()
	suite.Require().NoError(err)

	// Assert — value object is fully populated from the columns
	assert.Equal(suite.T(), "Mariama Ndiaye", profile.EmergencyContact.Name)
	assert.Equal(suite.T(), "+221770000004", profile.EmergencyContact.Phone)
	assert.Equal(suite.T(), "parent", profile.EmergencyContact.Relationship)
}

// ---------------------------------------------------------------------------
// BeforeSave tests for the other new fields (employment + monthly income)
// ---------------------------------------------------------------------------

// TestBeforeSave_SyncsEmploymentInfoToColumns verifies that EmploymentInfo fields
// set via CreateRenterProfile are flushed to individual DB columns by BeforeSave.
func (suite *RenterProfileTestSuite) TestBeforeSave_SyncsEmploymentInfoToColumns() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)

	profile.EmploymentInfo.EmployerName = "Dakar Tech SA"
	profile.EmploymentInfo.JobTitle = "Backend Engineer"
	profile.EmploymentInfo.EmploymentType = "employed"

	// Act
	err = profile.SyncToColumns()

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Dakar Tech SA", profile.EmployerName)
	assert.Equal(suite.T(), "Backend Engineer", profile.JobTitle)
	assert.Equal(suite.T(), "employed", profile.EmploymentStatus)
}

// TestBeforeSave_SyncsMonthlyIncomeToColumns verifies that a MonthlyIncome value
// object is decomposed into the individual DB columns by BeforeSave.
func (suite *RenterProfileTestSuite) TestBeforeSave_SyncsMonthlyIncomeToColumns() {
	// Arrange
	profile, err := NewRenterProfile(
		suite.tenantUserID,
		"John",
		"Doe",
		"john.doe@example.com",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)
	suite.Require().NoError(err)

	profile.MonthlyIncome = &domain.Money{Amount: 1500000, Currency: "XOF"}

	// Act
	err = profile.SyncToColumns()

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), profile.MonthlyIncomeAmount)
	assert.Equal(suite.T(), int64(1500000), profile.MonthlyIncomeAmount.Int64())
	assert.Equal(suite.T(), "XOF", profile.MonthlyIncomeCurrency)
}

// TestAfterFind_ReconstructsMonthlyIncomeFromColumns verifies that a non-zero
// MonthlyIncomeAmount column produces a populated MonthlyIncome value object.
func (suite *RenterProfileTestSuite) TestAfterFind_ReconstructsMonthlyIncomeFromColumns() {
	// Arrange — simulate a loaded DB row
	amount := DecimalInt64(1500000)
	profile := &Renter{
		MonthlyIncomeAmount:   &amount,
		MonthlyIncomeCurrency: "XOF",
	}

	// Act
	err := profile.HydrateFromColumns()

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), profile.MonthlyIncome)
	assert.Equal(suite.T(), int64(1500000), profile.MonthlyIncome.Amount)
	assert.Equal(suite.T(), "XOF", profile.MonthlyIncome.Currency)
}

// TestAfterFind_NilMonthlyIncomeAmountLeavesMonthlyIncomeNil verifies that a NULL
// monthly income column does not produce a MonthlyIncome value object.
func (suite *RenterProfileTestSuite) TestAfterFind_NilMonthlyIncomeAmountLeavesMonthlyIncomeNil() {
	// Arrange — MonthlyIncomeAmount is nil (NULL in DB)
	profile := &Renter{
		MonthlyIncomeAmount:   nil,
		MonthlyIncomeCurrency: "XOF",
	}

	// Act
	err := profile.HydrateFromColumns()

	// Assert
	assert.NoError(suite.T(), err)
	assert.Nil(suite.T(), profile.MonthlyIncome)
}

// Helper methods
func (suite *RenterProfileTestSuite) createApprovedProspect() *Prospect {
	prospect, _ := NewProspect(
		"test@example.com",
		"John",
		"Doe",
		"+221771234567",
		suite.tenantOrgID,
		suite.createdBy,
	)

	// Manually set status to approved (simulating approval process)
	prospect.Status = ProspectStatusApproved

	return prospect
}