package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
)

type LeaseAmendmentTestSuite struct {
	suite.Suite
	leaseID   domain.ID
	tenantID  domain.ID
	createdBy domain.ID
}

func (suite *LeaseAmendmentTestSuite) SetupTest() {
	suite.leaseID = domain.NewID()
	suite.tenantID = domain.NewID()
	suite.createdBy = domain.NewID()
}

func TestLeaseAmendmentSuite(t *testing.T) {
	suite.Run(t, new(LeaseAmendmentTestSuite))
}

// Test NewLeaseAmendment creation
func (suite *LeaseAmendmentTestSuite) TestNewLeaseAmendment_Success() {
	// Arrange
	amendmentType := AmendmentTypeRentChange
	effectiveDate := time.Now().AddDate(0, 1, 0)
	description := "Increase rent due to market adjustment"

	// Act
	amendment, err := NewLeaseAmendment(
		suite.leaseID,
		suite.tenantID,
		suite.createdBy,
		amendmentType,
		effectiveDate,
		description,
	)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), amendment)
	assert.Equal(suite.T(), suite.leaseID, amendment.LeaseID)
	assert.Equal(suite.T(), suite.tenantID, amendment.TenantID)
	assert.Equal(suite.T(), suite.createdBy, amendment.CreatedBy)
	assert.Equal(suite.T(), suite.createdBy, amendment.UpdatedBy)
	assert.Equal(suite.T(), amendmentType, amendment.AmendmentType)
	assert.Equal(suite.T(), effectiveDate, amendment.EffectiveDate)
	assert.Equal(suite.T(), description, amendment.Description)
	assert.Equal(suite.T(), AmendmentStatusDraft, amendment.Status)
	assert.NotEmpty(suite.T(), amendment.AmendmentNumber)
	assert.Contains(suite.T(), amendment.AmendmentNumber, "AMD-")
}

func (suite *LeaseAmendmentTestSuite) TestNewLeaseAmendment_InvalidType() {
	// Arrange
	invalidType := AmendmentType("invalid_type")
	effectiveDate := time.Now().AddDate(0, 1, 0)
	description := "Test description"

	// Act
	amendment, err := NewLeaseAmendment(
		suite.leaseID,
		suite.tenantID,
		suite.createdBy,
		invalidType,
		effectiveDate,
		description,
	)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), amendment)
	assert.Contains(suite.T(), err.Error(), "invalid amendment type")
}

func (suite *LeaseAmendmentTestSuite) TestNewLeaseAmendment_MissingDescription() {
	// Arrange
	amendmentType := AmendmentTypeRentChange
	effectiveDate := time.Now().AddDate(0, 1, 0)
	description := ""

	// Act
	amendment, err := NewLeaseAmendment(
		suite.leaseID,
		suite.tenantID,
		suite.createdBy,
		amendmentType,
		effectiveDate,
		description,
	)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), amendment)
	assert.Contains(suite.T(), err.Error(), "description is required")
}

func (suite *LeaseAmendmentTestSuite) TestNewLeaseAmendment_MissingEffectiveDate() {
	// Arrange
	amendmentType := AmendmentTypeRentChange
	effectiveDate := time.Time{} // Zero time
	description := "Test description"

	// Act
	amendment, err := NewLeaseAmendment(
		suite.leaseID,
		suite.tenantID,
		suite.createdBy,
		amendmentType,
		effectiveDate,
		description,
	)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), amendment)
	assert.Contains(suite.T(), err.Error(), "effective date is required")
}

// Test Submit method
func (suite *LeaseAmendmentTestSuite) TestSubmit_FromDraftSucceeds() {
	// Arrange
	amendment := suite.createValidAmendment()
	userID := domain.NewID()

	// Act
	err := amendment.Submit(userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), AmendmentStatusPendingApproval, amendment.Status)
	assert.Equal(suite.T(), userID, amendment.UpdatedBy)
}

func (suite *LeaseAmendmentTestSuite) TestSubmit_FromNonDraftFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	userID := domain.NewID()

	// First submit to move to pending_approval
	amendment.Submit(userID)

	// Act - try to submit again
	err := amendment.Submit(userID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "can only submit amendments in draft status")
}

// Test Approve method
func (suite *LeaseAmendmentTestSuite) TestApprove_FromDraftSucceeds() {
	// Arrange
	amendment := suite.createValidAmendment()
	approverID := domain.NewID()

	// Act
	err := amendment.Approve(approverID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), AmendmentStatusApproved, amendment.Status)
	assert.NotNil(suite.T(), amendment.ApprovedBy)
	assert.Equal(suite.T(), approverID, *amendment.ApprovedBy)
	assert.NotNil(suite.T(), amendment.ApprovedAt)
	assert.Equal(suite.T(), approverID, amendment.UpdatedBy)
}

func (suite *LeaseAmendmentTestSuite) TestApprove_FromPendingApprovalSucceeds() {
	// Arrange
	amendment := suite.createValidAmendment()
	submitterID := domain.NewID()
	approverID := domain.NewID()

	// Submit first
	amendment.Submit(submitterID)

	// Act
	err := amendment.Approve(approverID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), AmendmentStatusApproved, amendment.Status)
	assert.NotNil(suite.T(), amendment.ApprovedBy)
	assert.Equal(suite.T(), approverID, *amendment.ApprovedBy)
	assert.NotNil(suite.T(), amendment.ApprovedAt)
}

func (suite *LeaseAmendmentTestSuite) TestApprove_FromApprovedFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	approverID := domain.NewID()

	// First approve
	amendment.Approve(approverID)

	// Act - try to approve again
	err := amendment.Approve(approverID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "can only approve amendments in draft or pending_approval status")
}

func (suite *LeaseAmendmentTestSuite) TestApprove_FromRejectedFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	rejectorID := domain.NewID()
	approverID := domain.NewID()

	// First reject
	amendment.Reject(rejectorID, "Invalid data")

	// Act - try to approve
	err := amendment.Approve(approverID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "can only approve amendments in draft or pending_approval status")
}

// Test Reject method
func (suite *LeaseAmendmentTestSuite) TestReject_FromDraftSucceeds() {
	// Arrange
	amendment := suite.createValidAmendment()
	rejectorID := domain.NewID()
	reason := "Incorrect effective date"

	// Act
	err := amendment.Reject(rejectorID, reason)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), AmendmentStatusRejected, amendment.Status)
	assert.NotNil(suite.T(), amendment.RejectedBy)
	assert.Equal(suite.T(), rejectorID, *amendment.RejectedBy)
	assert.NotNil(suite.T(), amendment.RejectedAt)
	assert.Equal(suite.T(), reason, amendment.RejectionReason)
	assert.Equal(suite.T(), rejectorID, amendment.UpdatedBy)
}

func (suite *LeaseAmendmentTestSuite) TestReject_FromPendingSucceeds() {
	// Arrange
	amendment := suite.createValidAmendment()
	submitterID := domain.NewID()
	rejectorID := domain.NewID()
	reason := "Missing documentation"

	// Submit first
	amendment.Submit(submitterID)

	// Act
	err := amendment.Reject(rejectorID, reason)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), AmendmentStatusRejected, amendment.Status)
	assert.Equal(suite.T(), reason, amendment.RejectionReason)
}

func (suite *LeaseAmendmentTestSuite) TestReject_EmptyReasonFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	rejectorID := domain.NewID()

	// Act
	err := amendment.Reject(rejectorID, "")

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "rejection reason is required")
}

func (suite *LeaseAmendmentTestSuite) TestReject_FromTerminalFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	approverID := domain.NewID()
	rejectorID := domain.NewID()

	// First approve (terminal status)
	amendment.Approve(approverID)

	// Act - try to reject
	err := amendment.Reject(rejectorID, "Too late")

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "can only reject amendments in draft or pending_approval status")
}

// Test Supersede method
func (suite *LeaseAmendmentTestSuite) TestSupersede_FromNonTerminalSucceeds() {
	// Arrange
	amendment := suite.createValidAmendment()
	userID := domain.NewID()

	// Act
	err := amendment.Supersede(userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), AmendmentStatusSuperseded, amendment.Status)
	assert.Equal(suite.T(), userID, amendment.UpdatedBy)
}

func (suite *LeaseAmendmentTestSuite) TestSupersede_FromPendingSucceeds() {
	// Arrange
	amendment := suite.createValidAmendment()
	submitterID := domain.NewID()
	userID := domain.NewID()

	// Submit first
	amendment.Submit(submitterID)

	// Act
	err := amendment.Supersede(userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), AmendmentStatusSuperseded, amendment.Status)
}

func (suite *LeaseAmendmentTestSuite) TestSupersede_FromTerminalFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	approverID := domain.NewID()
	userID := domain.NewID()

	// First approve (terminal status)
	amendment.Approve(approverID)

	// Act - try to supersede
	err := amendment.Supersede(userID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "cannot supersede an amendment in terminal status")
}

// Test SetRentChange method
func (suite *LeaseAmendmentTestSuite) TestSetRentChange_PositiveRentSucceeds() {
	// Arrange
	amendment := suite.createValidAmendment()
	previousRent := domain.Money{Amount: 100000, Currency: "XOF"}
	newRent := domain.Money{Amount: 120000, Currency: "XOF"}

	// Act
	err := amendment.SetRentChange(previousRent, newRent)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), amendment.PreviousRent)
	assert.Equal(suite.T(), previousRent, *amendment.PreviousRent)
	assert.NotNil(suite.T(), amendment.NewRent)
	assert.Equal(suite.T(), newRent, *amendment.NewRent)
}

func (suite *LeaseAmendmentTestSuite) TestSetRentChange_ZeroRentFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	previousRent := domain.Money{Amount: 100000, Currency: "XOF"}
	newRent := domain.Money{Amount: 0, Currency: "XOF"}

	// Act
	err := amendment.SetRentChange(previousRent, newRent)

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "new rent must be positive")
}

func (suite *LeaseAmendmentTestSuite) TestSetRentChange_NegativeRentFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	previousRent := domain.Money{Amount: 100000, Currency: "XOF"}
	newRent := domain.Money{Amount: -50000, Currency: "XOF"}

	// Act
	err := amendment.SetRentChange(previousRent, newRent)

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "new rent must be positive")
}

// Test SetEndDateChange method
func (suite *LeaseAmendmentTestSuite) TestSetEndDateChange_ValidDatesSucceed() {
	// Arrange
	amendment := suite.createValidAmendment()
	previousEndDate := time.Now().AddDate(1, 0, 0)
	newEndDate := time.Now().AddDate(2, 0, 0)

	// Act
	err := amendment.SetEndDateChange(previousEndDate, newEndDate)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), amendment.PreviousEndDate)
	assert.Equal(suite.T(), previousEndDate, *amendment.PreviousEndDate)
	assert.NotNil(suite.T(), amendment.NewEndDate)
	assert.Equal(suite.T(), newEndDate, *amendment.NewEndDate)
}

func (suite *LeaseAmendmentTestSuite) TestSetEndDateChange_ZeroDateFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	previousEndDate := time.Now().AddDate(1, 0, 0)
	newEndDate := time.Time{} // Zero time

	// Act
	err := amendment.SetEndDateChange(previousEndDate, newEndDate)

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "new end date is required")
}

// Test Validate method
func (suite *LeaseAmendmentTestSuite) TestValidate_RentChangeWithoutNewRentFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	amendment.AmendmentType = AmendmentTypeRentChange
	// Don't set NewRent

	// Act
	err := amendment.Validate()

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "new rent is required for rent_change amendments")
}

func (suite *LeaseAmendmentTestSuite) TestValidate_TermExtensionWithoutNewEndDateFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	amendment.AmendmentType = AmendmentTypeTermExtension
	// Don't set NewEndDate

	// Act
	err := amendment.Validate()

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "new end date is required for term_extension amendments")
}

func (suite *LeaseAmendmentTestSuite) TestValidate_ValidRentChangeAmendmentPasses() {
	// Arrange
	amendment := suite.createValidAmendment()
	amendment.AmendmentType = AmendmentTypeRentChange
	previousRent := domain.Money{Amount: 100000, Currency: "XOF"}
	newRent := domain.Money{Amount: 120000, Currency: "XOF"}
	amendment.SetRentChange(previousRent, newRent)

	// Act
	err := amendment.Validate()

	// Assert
	assert.NoError(suite.T(), err)
}

func (suite *LeaseAmendmentTestSuite) TestValidate_ValidTermExtensionAmendmentPasses() {
	// Arrange
	amendment := suite.createValidAmendment()
	amendment.AmendmentType = AmendmentTypeTermExtension
	previousEndDate := time.Now().AddDate(1, 0, 0)
	newEndDate := time.Now().AddDate(2, 0, 0)
	amendment.SetEndDateChange(previousEndDate, newEndDate)

	// Act
	err := amendment.Validate()

	// Assert
	assert.NoError(suite.T(), err)
}

func (suite *LeaseAmendmentTestSuite) TestValidate_OtherAmendmentTypePassesWithoutSpecificFields() {
	// Arrange
	amendment := suite.createValidAmendment()
	amendment.AmendmentType = AmendmentTypeOther

	// Act
	err := amendment.Validate()

	// Assert
	assert.NoError(suite.T(), err)
}

func (suite *LeaseAmendmentTestSuite) TestValidate_MissingLeaseIDFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	amendment.LeaseID = domain.ID{} // Zero ID

	// Act
	err := amendment.Validate()

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "lease ID is required")
}

func (suite *LeaseAmendmentTestSuite) TestValidate_MissingDescriptionFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	amendment.Description = ""

	// Act
	err := amendment.Validate()

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "description is required")
}

func (suite *LeaseAmendmentTestSuite) TestValidate_InvalidAmendmentTypeFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	amendment.AmendmentType = AmendmentType("invalid")

	// Act
	err := amendment.Validate()

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "invalid amendment type")
}

func (suite *LeaseAmendmentTestSuite) TestValidate_ZeroEffectiveDateFails() {
	// Arrange
	amendment := suite.createValidAmendment()
	amendment.EffectiveDate = time.Time{}

	// Act
	err := amendment.Validate()

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "effective date is required")
}

// Test AmendmentStatus helper methods
func (suite *LeaseAmendmentTestSuite) TestAmendmentStatus_IsValid() {
	assert.True(suite.T(), AmendmentStatusDraft.IsValid())
	assert.True(suite.T(), AmendmentStatusPendingApproval.IsValid())
	assert.True(suite.T(), AmendmentStatusApproved.IsValid())
	assert.True(suite.T(), AmendmentStatusRejected.IsValid())
	assert.True(suite.T(), AmendmentStatusSuperseded.IsValid())
	assert.False(suite.T(), AmendmentStatus("invalid").IsValid())
}

func (suite *LeaseAmendmentTestSuite) TestAmendmentStatus_IsTerminal() {
	assert.False(suite.T(), AmendmentStatusDraft.IsTerminal())
	assert.False(suite.T(), AmendmentStatusPendingApproval.IsTerminal())
	assert.True(suite.T(), AmendmentStatusApproved.IsTerminal())
	assert.True(suite.T(), AmendmentStatusRejected.IsTerminal())
	assert.True(suite.T(), AmendmentStatusSuperseded.IsTerminal())
}

// Test AmendmentType helper methods
func (suite *LeaseAmendmentTestSuite) TestAmendmentType_IsValid() {
	assert.True(suite.T(), AmendmentTypeRentChange.IsValid())
	assert.True(suite.T(), AmendmentTypeTermExtension.IsValid())
	assert.True(suite.T(), AmendmentTypeTermModification.IsValid())
	assert.True(suite.T(), AmendmentTypePartyChange.IsValid())
	assert.True(suite.T(), AmendmentTypeOther.IsValid())
	assert.False(suite.T(), AmendmentType("invalid").IsValid())
}

// Helper methods
func (suite *LeaseAmendmentTestSuite) createValidAmendment() *LeaseAmendment {
	amendment, _ := NewLeaseAmendment(
		suite.leaseID,
		suite.tenantID,
		suite.createdBy,
		AmendmentTypeRentChange,
		time.Now().AddDate(0, 1, 0),
		"Test amendment description",
	)
	return amendment
}
