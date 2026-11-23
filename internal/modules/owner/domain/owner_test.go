package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
)

type OwnerTestSuite struct {
	suite.Suite
	tenantID  domain.ID
	createdBy domain.ID
}

func (suite *OwnerTestSuite) SetupTest() {
	suite.tenantID = domain.NewID()
	suite.createdBy = domain.NewID()
}

func TestOwnerSuite(t *testing.T) {
	suite.Run(t, new(OwnerTestSuite))
}

func (suite *OwnerTestSuite) TestNewOwner_Individual_Success() {
	// Arrange & Act
	owner := NewOwner(
		suite.tenantID,
		suite.createdBy,
		"John",
		"Doe",
		"john.doe@example.com",
		"individual",
	)

	// Assert
	assert.NotNil(suite.T(), owner)
	assert.Equal(suite.T(), "John", owner.FirstName)
	assert.Equal(suite.T(), "Doe", owner.LastName)
	assert.Equal(suite.T(), "john.doe@example.com", owner.Email)
	assert.Equal(suite.T(), "individual", owner.OwnerType)
	assert.Equal(suite.T(), "active", owner.Status)
	assert.Equal(suite.T(), "pending", owner.VerificationStatus)
}

func (suite *OwnerTestSuite) TestNewOwner_Company_Success() {
	// Arrange & Act
	owner := NewOwner(
		suite.tenantID,
		suite.createdBy,
		"", // No first name for company
		"", // No last name for company
		"company@example.com",
		"company",
	)
	owner.CompanyName = "ACME Corp"
	owner.ManagerName = "John Manager"

	// Assert
	assert.NotNil(suite.T(), owner)
	assert.Equal(suite.T(), "ACME Corp", owner.CompanyName)
	assert.Equal(suite.T(), "John Manager", owner.ManagerName)
	assert.Equal(suite.T(), "company", owner.OwnerType)
}

func (suite *OwnerTestSuite) TestOwner_Validate_Individual_Success() {
	owner := NewOwner(
		suite.tenantID,
		suite.createdBy,
		"John",
		"Doe",
		"john.doe@example.com",
		"individual",
	)

	err := owner.Validate()
	assert.NoError(suite.T(), err)
}

func (suite *OwnerTestSuite) TestOwner_Validate_Individual_MissingFirstName() {
	owner := NewOwner(
		suite.tenantID,
		suite.createdBy,
		"",
		"Doe",
		"john.doe@example.com",
		"individual",
	)

	err := owner.Validate()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "first name is required")
}

func (suite *OwnerTestSuite) TestOwner_Validate_Company_MissingCompanyName() {
	owner := NewOwner(
		suite.tenantID,
		suite.createdBy,
		"",
		"",
		"company@example.com",
		"company",
	)
	// CompanyName not set

	err := owner.Validate()
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "company name is required")
}

func (suite *OwnerTestSuite) TestUpdateContactInfo_WithSecondaryPhone() {
	// Arrange
	owner := NewOwner(
		suite.tenantID,
		suite.createdBy,
		"John",
		"Doe",
		"john.doe@example.com",
		"individual",
	)
	owner.Phone = "+221771234567"

	updatedBy := domain.NewID()
	newSecondaryPhone := "+221778765432"

	// Act
	err := owner.UpdateContactInfo(
		"john.new@example.com",
		"+221779999999",
		newSecondaryPhone,
		updatedBy,
	)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "john.new@example.com", owner.Email)
	assert.Equal(suite.T(), "+221779999999", owner.Phone)
	assert.Equal(suite.T(), newSecondaryPhone, owner.SecondaryPhone)
	assert.Equal(suite.T(), updatedBy, owner.UpdatedBy)
}

func (suite *OwnerTestSuite) TestUpdateContactInfo_EmptySecondaryPhone() {
	// Arrange
	owner := NewOwner(
		suite.tenantID,
		suite.createdBy,
		"John",
		"Doe",
		"john.doe@example.com",
		"individual",
	)
	owner.Phone = "+221771234567"
	owner.SecondaryPhone = "+221778765432" // Set initial secondary phone

	updatedBy := domain.NewID()

	// Act - clear secondary phone
	err := owner.UpdateContactInfo(
		"john.doe@example.com",
		"+221771234567",
		"", // empty secondary phone
		updatedBy,
	)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "", owner.SecondaryPhone)
}

func (suite *OwnerTestSuite) TestUpdateContactInfo_EmptyEmail_Fails() {
	// Arrange
	owner := NewOwner(
		suite.tenantID,
		suite.createdBy,
		"John",
		"Doe",
		"john.doe@example.com",
		"individual",
	)
	owner.Phone = "+221771234567"

	updatedBy := domain.NewID()

	// Act
	err := owner.UpdateContactInfo(
		"", // empty email should fail
		"+221771234567",
		"+221778765432",
		updatedBy,
	)

	// Assert
	assert.Error(suite.T(), err)
	assert.Contains(suite.T(), err.Error(), "email cannot be empty")
}

// ── Verification Tests ──────────────────────────────────────────────

func (suite *OwnerTestSuite) TestNewOwner_DefaultVerificationStatuses() {
	owner := NewOwner(suite.tenantID, suite.createdBy, "John", "Doe", "john@example.com", "individual")

	assert.Equal(suite.T(), "pending", owner.VerificationStatus)
	assert.Equal(suite.T(), "pending", owner.IDVerificationStatus)
	assert.False(suite.T(), owner.IsVerified())
}

func (suite *OwnerTestSuite) TestOwner_Verify() {
	owner := NewOwner(suite.tenantID, suite.createdBy, "John", "Doe", "john@example.com", "individual")
	userID := domain.NewID()

	owner.Verify(userID)

	assert.Equal(suite.T(), "verified", owner.VerificationStatus)
	assert.Equal(suite.T(), userID, owner.UpdatedBy)
	assert.True(suite.T(), owner.IsVerified())
}

func (suite *OwnerTestSuite) TestOwner_Verify_AlreadyVerified_NoOp() {
	owner := NewOwner(suite.tenantID, suite.createdBy, "John", "Doe", "john@example.com", "individual")
	userID := domain.NewID()

	owner.Verify(userID)
	version := owner.Version

	// Second verify should be a no-op
	owner.Verify(userID)
	assert.Equal(suite.T(), version, owner.Version)
}

func (suite *OwnerTestSuite) TestOwner_Reject() {
	owner := NewOwner(suite.tenantID, suite.createdBy, "John", "Doe", "john@example.com", "individual")
	userID := domain.NewID()

	owner.Reject(userID)

	assert.Equal(suite.T(), "rejected", owner.VerificationStatus)
	assert.Equal(suite.T(), userID, owner.UpdatedBy)
	assert.False(suite.T(), owner.IsVerified())
	assert.False(suite.T(), owner.CanReceivePayments())
}

func (suite *OwnerTestSuite) TestOwner_Reject_AlreadyRejected_NoOp() {
	owner := NewOwner(suite.tenantID, suite.createdBy, "John", "Doe", "john@example.com", "individual")
	userID := domain.NewID()

	owner.Reject(userID)
	version := owner.Version

	owner.Reject(userID)
	assert.Equal(suite.T(), version, owner.Version)
}

func (suite *OwnerTestSuite) TestOwner_VerifyIdentity() {
	owner := NewOwner(suite.tenantID, suite.createdBy, "John", "Doe", "john@example.com", "individual")
	userID := domain.NewID()

	assert.Equal(suite.T(), "pending", owner.IDVerificationStatus)

	owner.VerifyIdentity(userID)

	assert.Equal(suite.T(), "verified", owner.IDVerificationStatus)
	assert.Equal(suite.T(), userID, owner.UpdatedBy)
}

func (suite *OwnerTestSuite) TestOwner_VerifyIdentity_AlreadyVerified_NoOp() {
	owner := NewOwner(suite.tenantID, suite.createdBy, "John", "Doe", "john@example.com", "individual")
	userID := domain.NewID()

	owner.VerifyIdentity(userID)
	version := owner.Version

	owner.VerifyIdentity(userID)
	assert.Equal(suite.T(), version, owner.Version)
}

func (suite *OwnerTestSuite) TestOwner_RejectIdentity() {
	owner := NewOwner(suite.tenantID, suite.createdBy, "John", "Doe", "john@example.com", "individual")
	userID := domain.NewID()

	owner.RejectIdentity(userID)

	assert.Equal(suite.T(), "rejected", owner.IDVerificationStatus)
	assert.Equal(suite.T(), userID, owner.UpdatedBy)
}

func (suite *OwnerTestSuite) TestOwner_RejectIdentity_AlreadyRejected_NoOp() {
	owner := NewOwner(suite.tenantID, suite.createdBy, "John", "Doe", "john@example.com", "individual")
	userID := domain.NewID()

	owner.RejectIdentity(userID)
	version := owner.Version

	owner.RejectIdentity(userID)
	assert.Equal(suite.T(), version, owner.Version)
}

func (suite *OwnerTestSuite) TestOwner_CanReceivePayments_RequiresBothActiveAndVerified() {
	owner := NewOwner(suite.tenantID, suite.createdBy, "John", "Doe", "john@example.com", "individual")
	userID := domain.NewID()

	// pending + active = cannot receive
	assert.False(suite.T(), owner.CanReceivePayments())

	// verified + active = can receive
	owner.Verify(userID)
	assert.True(suite.T(), owner.CanReceivePayments())

	// verified + inactive = cannot receive
	owner.Deactivate(userID)
	assert.False(suite.T(), owner.CanReceivePayments())

	// rejected + active = cannot receive
	owner.Activate(userID)
	owner.Reject(userID)
	assert.False(suite.T(), owner.CanReceivePayments())
}

func (suite *OwnerTestSuite) TestOwner_VerificationLifecycle_FullFlow() {
	owner := NewOwner(suite.tenantID, suite.createdBy, "John", "Doe", "john@example.com", "individual")
	userID := domain.NewID()

	// Initial state
	assert.Equal(suite.T(), "pending", owner.VerificationStatus)
	assert.Equal(suite.T(), "pending", owner.IDVerificationStatus)
	assert.Equal(suite.T(), "active", owner.Status)
	// InvitationStatus defaults to "" in Go constructor; GORM default "none" applies on DB insert
	assert.Empty(suite.T(), owner.InvitationStatus)

	// Step 1: Agency verifies profile
	owner.Verify(userID)
	assert.Equal(suite.T(), "verified", owner.VerificationStatus)
	assert.Equal(suite.T(), "pending", owner.IDVerificationStatus)

	// Step 2: Agency verifies government ID
	owner.VerifyIdentity(userID)
	assert.Equal(suite.T(), "verified", owner.VerificationStatus)
	assert.Equal(suite.T(), "verified", owner.IDVerificationStatus)

	// Step 3: Agency sends portal invite
	owner.MarkInvitationPending()
	assert.Equal(suite.T(), "pending", owner.InvitationStatus)

	// Step 4: Owner accepts
	owner.LinkToUser(userID)
	assert.Equal(suite.T(), "accepted", owner.InvitationStatus)
	assert.True(suite.T(), owner.CanReceivePayments())
}

func (suite *OwnerTestSuite) TestOwner_Activate() {
	owner := NewOwner(
		suite.tenantID,
		suite.createdBy,
		"John",
		"Doe",
		"john.doe@example.com",
		"individual",
	)
	owner.Status = "inactive"

	userID := domain.NewID()
	owner.Activate(userID)

	assert.Equal(suite.T(), "active", owner.Status)
	assert.Equal(suite.T(), userID, owner.UpdatedBy)
}

func (suite *OwnerTestSuite) TestOwner_Deactivate() {
	owner := NewOwner(
		suite.tenantID,
		suite.createdBy,
		"John",
		"Doe",
		"john.doe@example.com",
		"individual",
	)

	userID := domain.NewID()
	owner.Deactivate(userID)

	assert.Equal(suite.T(), "inactive", owner.Status)
	assert.Equal(suite.T(), userID, owner.UpdatedBy)
}

func (suite *OwnerTestSuite) TestOwner_InvitationStatus() {
	owner := NewOwner(
		suite.tenantID,
		suite.createdBy,
		"John",
		"Doe",
		"john.doe@example.com",
		"individual",
	)

	// Test initial state
	assert.False(suite.T(), owner.HasLinkedUser())
	assert.False(suite.T(), owner.IsInvitationPending())

	// Test pending invitation
	owner.MarkInvitationPending()
	assert.True(suite.T(), owner.IsInvitationPending())
	assert.Equal(suite.T(), "pending", owner.InvitationStatus)

	// Test link to user
	userID := domain.NewID()
	owner.LinkToUser(userID)
	assert.True(suite.T(), owner.HasLinkedUser())
	assert.Equal(suite.T(), "accepted", owner.InvitationStatus)
	assert.Equal(suite.T(), &userID, owner.UserID)
}

// GetFullName must produce a usable display string for every OwnerType, not
// just "individual". Prior behavior returned a literal " " for companies and
// other non-individual types, silently breaking owner statements, payment
// batches, and domain events.
func (suite *OwnerTestSuite) TestGetFullName_Individual_FirstLast() {
	o := NewOwner(suite.tenantID, suite.createdBy, "Jane", "Doe", "jane@example.com", "individual")
	assert.Equal(suite.T(), "Jane Doe", o.GetFullName())
}

func (suite *OwnerTestSuite) TestGetFullName_Company_UsesCompanyName() {
	o := NewOwner(suite.tenantID, suite.createdBy, "", "", "info@acme.example", "company")
	o.CompanyName = "ACME Corp"
	assert.Equal(suite.T(), "ACME Corp", o.GetFullName())
}

func (suite *OwnerTestSuite) TestGetFullName_NonIndividualTypes_UseCompanyName() {
	for _, ownerType := range []string{"trust", "partnership", "joint_tenancy"} {
		o := NewOwner(suite.tenantID, suite.createdBy, "", "", "x@example.com", ownerType)
		o.CompanyName = "Test Entity"
		assert.Equal(suite.T(), "Test Entity", o.GetFullName(),
			"non-individual type %q must use CompanyName", ownerType)
	}
}

func (suite *OwnerTestSuite) TestGetFullName_CompanyMissingNameFallsBackToFirstLast() {
	// If a non-individual record somehow has first/last populated and no
	// company name, return the first+last rather than an empty string.
	o := NewOwner(suite.tenantID, suite.createdBy, "Trustee", "Person", "t@example.com", "trust")
	o.CompanyName = ""
	assert.Equal(suite.T(), "Trustee Person", o.GetFullName())
}

func (suite *OwnerTestSuite) TestGetFullName_NeverReturnsBareSpace() {
	// Regression: GetFullName used to return " " (literal space) when first +
	// last + company were all empty — a bug because callers stored that space
	// in snapshots and rendered it as whitespace. With trim, the empty case
	// now returns "".
	o := NewOwner(suite.tenantID, suite.createdBy, "", "", "blank@example.com", "individual")
	assert.NotEqual(suite.T(), " ", o.GetFullName())
	assert.Equal(suite.T(), "", o.GetFullName())
}
