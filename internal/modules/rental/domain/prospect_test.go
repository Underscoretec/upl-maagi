package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
)

type ProspectTestSuite struct {
	suite.Suite
	tenantID  domain.ID
	createdBy domain.ID
}

func (suite *ProspectTestSuite) SetupTest() {
	suite.tenantID = domain.NewID()
	suite.createdBy = domain.NewID()
}

func TestProspectSuite(t *testing.T) {
	suite.Run(t, new(ProspectTestSuite))
}

// Test NewProspect creation
func (suite *ProspectTestSuite) TestNewProspect_Success() {
	// Arrange
	email := "test@example.com"
	firstName := "John"
	lastName := "Doe"
	phoneNumber := "+221771234567"

	// Act
	prospect, err := NewProspect(email, firstName, lastName, phoneNumber, suite.tenantID, suite.createdBy)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), prospect)
	assert.Equal(suite.T(), email, prospect.Email)
	assert.Equal(suite.T(), firstName, prospect.FirstName)
	assert.Equal(suite.T(), lastName, prospect.LastName)
	assert.Equal(suite.T(), phoneNumber, prospect.PhoneNumber)
	assert.Equal(suite.T(), ProspectStatusProspect, prospect.Status)
	assert.Equal(suite.T(), suite.tenantID, prospect.TenantID)
	assert.Equal(suite.T(), suite.createdBy, prospect.CreatedBy)
	assert.Len(suite.T(), prospect.StatusHistory, 1)
	assert.Equal(suite.T(), ProspectStatusProspect, prospect.StatusHistory[0].ToStatus)
}

func (suite *ProspectTestSuite) TestNewProspect_ValidationErrors() {
	testCases := []struct {
		name      string
		email     string
		firstName string
		lastName  string
		wantErr   bool
	}{
		{
			name:      "empty email",
			email:     "",
			firstName: "John",
			lastName:  "Doe",
			wantErr:   true,
		},
		{
			name:      "invalid email",
			email:     "invalid-email",
			firstName: "John",
			lastName:  "Doe",
			wantErr:   true,
		},
		{
			name:      "empty first name",
			email:     "test@example.com",
			firstName: "",
			lastName:  "Doe",
			wantErr:   true,
		},
		{
			name:      "empty last name",
			email:     "test@example.com",
			firstName: "John",
			lastName:  "",
			wantErr:   true,
		},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func(t *testing.T) {
			_, err := NewProspect(tc.email, tc.firstName, tc.lastName, "+221771234567", suite.tenantID, suite.createdBy)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Test SubmitApplication
func (suite *ProspectTestSuite) TestSubmitApplication_Success() {
	// Arrange
	prospect := suite.createValidProspect()
	
	// Create a valid date of birth
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	personalInfo := PersonalInformation{
		DateOfBirth: &dob, // Required field
		Nationality: "Senegal",
		IDType:      "passport",
		IDNumber:    "A123456789",
	}
	employmentInfo := EmploymentInformation{
		EmploymentStatus: "employed", // Required field
		EmployerName:     "Test Company",
		JobTitle:         "Developer",
		MonthlyIncome: &domain.Money{
			Amount:   500000,
			Currency: "XOF",
		},
	}
	references := []Reference{
		{
			Name:         "Jane Smith",
			Relationship: "supervisor",
			Phone:        "+221771234568",
			Email:        "jane@company.com",
		},
	}
	consentCreditCheck := true
	submittedBy := domain.NewID()

	// Act
	err := prospect.SubmitApplication(personalInfo, employmentInfo, references, consentCreditCheck, submittedBy)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), ProspectStatusApplicant, prospect.Status)
	assert.NotNil(suite.T(), prospect.ApplicationSubmittedAt)
	assert.Len(suite.T(), prospect.StatusHistory, 2) // Initial + application submission
}

// Test actual available methods
func (suite *ProspectTestSuite) TestGetFullName() {
	prospect := suite.createValidProspect()
	expected := "John Doe"
	assert.Equal(suite.T(), expected, prospect.GetFullName())
}

func (suite *ProspectTestSuite) TestIsApplicationComplete() {
	prospect := suite.createValidProspect()
	// Before submitting application
	assert.False(suite.T(), prospect.IsApplicationComplete())
	
	// After submitting application with required fields
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	personalInfo := PersonalInformation{
		DateOfBirth: &dob,
		Nationality: "Senegal",
	}
	employmentInfo := EmploymentInformation{EmploymentStatus: "employed"}
	references := []Reference{{Name: "Jane", Phone: "+221771234568"}}
	prospect.SubmitApplication(personalInfo, employmentInfo, references, true, suite.createdBy)
	
	assert.True(suite.T(), prospect.IsApplicationComplete())
}

func (suite *ProspectTestSuite) TestApprove() {
	prospect := suite.createValidProspect()
	
	// First submit application to transition to applicant status
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	personalInfo := PersonalInformation{
		DateOfBirth: &dob,
		Nationality: "Senegal",
	}
	employmentInfo := EmploymentInformation{EmploymentStatus: "employed"}
	references := []Reference{{Name: "Jane", Phone: "+221771234568"}}
	prospect.SubmitApplication(personalInfo, employmentInfo, references, true, suite.createdBy)
	
	// Test approval
	err := prospect.Approve(suite.createdBy, "Meets all criteria")
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), ProspectStatusApproved, prospect.Status)
}

func (suite *ProspectTestSuite) TestReject() {
	prospect := suite.createValidProspect()
	
	// First submit application to transition to applicant status
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	personalInfo := PersonalInformation{
		DateOfBirth: &dob,
		Nationality: "Senegal",
	}
	employmentInfo := EmploymentInformation{EmploymentStatus: "employed"}
	references := []Reference{{Name: "Jane", Phone: "+221771234568"}}
	prospect.SubmitApplication(personalInfo, employmentInfo, references, true, suite.createdBy)
	
	// Test rejection
	err := prospect.Reject(suite.createdBy, "Does not meet criteria")
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), ProspectStatusRejected, prospect.Status)
}

// Test ProspectStatus validation
func (suite *ProspectTestSuite) TestProspectStatus_IsValid() {
	validStatuses := []ProspectStatus{
		ProspectStatusProspect,
		ProspectStatusApplicant,
		ProspectStatusInVetting,
		ProspectStatusApproved,
		ProspectStatusRejected,
		ProspectStatusRenter,
	}

	for _, status := range validStatuses {
		assert.True(suite.T(), status.IsValid(), "Status %s should be valid", status)
	}

	invalidStatus := ProspectStatus("invalid_status")
	assert.False(suite.T(), invalidStatus.IsValid(), "Invalid status should not be valid")
}

// Helper methods
func (suite *ProspectTestSuite) createValidProspect() *Prospect {
	prospect, _ := NewProspect(
		"test@example.com",
		"John",
		"Doe",
		"+221771234567",
		suite.tenantID,
		suite.createdBy,
	)
	return prospect
}

