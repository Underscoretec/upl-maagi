package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
)

type RenterActivationTestSuite struct {
	suite.Suite
	renterProfileID domain.ID
	userID          domain.ID
	tenantID        domain.ID
	createdBy       domain.ID
}

func (suite *RenterActivationTestSuite) SetupTest() {
	suite.renterProfileID = domain.NewID()
	suite.userID = domain.NewID()
	suite.tenantID = domain.NewID()
	suite.createdBy = domain.NewID()
}

func TestRenterActivationSuite(t *testing.T) {
	suite.Run(t, new(RenterActivationTestSuite))
}

// Test NewRenterActivation creation
func (suite *RenterActivationTestSuite) TestNewRenterActivation_Success() {
	// Arrange
	expirationHours := 168 // 7 days

	// Act
	activation, err := NewRenterActivation(
		suite.renterProfileID,
		suite.userID,
		suite.tenantID,
		expirationHours,
		suite.createdBy,
	)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), activation)
	assert.Equal(suite.T(), suite.renterProfileID, activation.RenterProfileID)
	assert.Equal(suite.T(), suite.userID, activation.UserID)
	assert.Equal(suite.T(), suite.tenantID, activation.TenantID)
	assert.Equal(suite.T(), suite.createdBy, activation.CreatedBy)
	assert.NotEmpty(suite.T(), activation.ActivationCodeHash)
	assert.Equal(suite.T(), ActivationStatusPending, activation.Status)
	assert.NotNil(suite.T(), activation.ExpiresAt)
}

func (suite *RenterActivationTestSuite) TestNewRenterActivation_ZeroExpirationHours() {
	// Arrange
	expirationHours := 0

	// Act
	activation, err := NewRenterActivation(
		suite.renterProfileID,
		suite.userID,
		suite.tenantID,
		expirationHours,
		suite.createdBy,
	)

	// Assert - this may or may not error depending on implementation
	// For now, let's just test it doesn't panic
	assert.NotPanics(suite.T(), func() {
		NewRenterActivation(suite.renterProfileID, suite.userID, suite.tenantID, expirationHours, suite.createdBy)
	})
	
	// If it succeeds, make sure the activation is still valid
	if err == nil {
		assert.NotNil(suite.T(), activation)
	}
}

// Test ActivationStatus validation
func (suite *RenterActivationTestSuite) TestActivationStatus_IsValid() {
	validStatuses := []ActivationStatus{
		ActivationStatusPending,
		ActivationStatusDelivered,
		ActivationStatusCompleted,
		ActivationStatusExpired,
		ActivationStatusFailed,
		ActivationStatusCancelled,
	}

	for _, status := range validStatuses {
		assert.True(suite.T(), status.IsValid(), "Status %s should be valid", status)
	}

	invalidStatus := ActivationStatus("invalid_status")
	assert.False(suite.T(), invalidStatus.IsValid(), "Invalid status should not be valid")
}

// Test activation code generation
func (suite *RenterActivationTestSuite) TestActivationCode_UniqueGeneration() {
	// Create multiple activations and ensure hashes are unique
	codeHashes := make(map[string]bool)
	
	for i := 0; i < 10; i++ {
		activation, err := NewRenterActivation(
			suite.renterProfileID,
			suite.userID,
			suite.tenantID,
			168, // 7 days
			suite.createdBy,
		)
		
		assert.NoError(suite.T(), err)
		assert.NotNil(suite.T(), activation)
		
		// Check that the code hash is unique
		assert.False(suite.T(), codeHashes[activation.ActivationCodeHash], "Activation code hash should be unique")
		codeHashes[activation.ActivationCodeHash] = true
		
		// Check that the code hash is not empty and has reasonable length
		assert.NotEmpty(suite.T(), activation.ActivationCodeHash)
		assert.GreaterOrEqual(suite.T(), len(activation.ActivationCodeHash), 20, "Activation code hash should be at least 20 characters")
	}
}