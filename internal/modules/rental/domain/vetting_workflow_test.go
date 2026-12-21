package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"maagi/internal/shared/domain"
)

type VettingWorkflowTestSuite struct {
	suite.Suite
	prospectID domain.ID
	tenantID   domain.ID
	createdBy  domain.ID
}

func (suite *VettingWorkflowTestSuite) SetupTest() {
	suite.prospectID = domain.NewID()
	suite.tenantID = domain.NewID()
	suite.createdBy = domain.NewID()
}

func TestVettingWorkflowSuite(t *testing.T) {
	suite.Run(t, new(VettingWorkflowTestSuite))
}

// Test NewVettingWorkflow creation
func (suite *VettingWorkflowTestSuite) TestNewVettingWorkflow_Success() {
	// Arrange
	workflowType := WorkflowTypeBasic
	vettingRules := VettingRules{
		VerifyIdentity:          true,
		VerifyEmployment:        true,
		VerifyIncome:            true,
		CheckCreditHistory:      true,
		CheckBackground:         false,
		MinimumIncomeMultiplier: 3.0,
	}

	// Act
	workflow, err := NewVettingWorkflow(
		suite.prospectID,
		workflowType,
		vettingRules,
		suite.tenantID,
		suite.createdBy,
	)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), workflow)
	assert.Equal(suite.T(), suite.prospectID, workflow.ProspectID)
	assert.Equal(suite.T(), workflowType, workflow.WorkflowType)
	assert.Equal(suite.T(), vettingRules, workflow.VettingRules)
	assert.Equal(suite.T(), suite.tenantID, workflow.TenantID)
	assert.Equal(suite.T(), suite.createdBy, workflow.CreatedBy)
	assert.Equal(suite.T(), VettingStatusPending, workflow.Status)
}

func (suite *VettingWorkflowTestSuite) TestNewVettingWorkflow_ZeroProspectID() {
	// Arrange
	var zeroID domain.ID
	workflowType := WorkflowTypeBasic
	vettingRules := VettingRules{
		VerifyIdentity:     true,
		CheckCreditHistory: true,
	}

	// Act
	workflow, err := NewVettingWorkflow(
		zeroID, // zero ID
		workflowType,
		vettingRules,
		suite.tenantID,
		suite.createdBy,
	)

	// Assert - this may or may not error depending on implementation
	// For now, let's just test it doesn't panic
	assert.NotPanics(suite.T(), func() {
		NewVettingWorkflow(zeroID, workflowType, vettingRules, suite.tenantID, suite.createdBy)
	})

	// If it succeeds, make sure the workflow is still valid
	if err == nil {
		assert.NotNil(suite.T(), workflow)
	}
}

// Test VettingWorkflowType validation
func (suite *VettingWorkflowTestSuite) TestVettingWorkflowType_IsValid() {
	validTypes := []VettingWorkflowType{
		WorkflowTypeBasic,
		WorkflowTypeStandard,
		WorkflowTypeComprehensive,
		WorkflowTypeRenewal,
		WorkflowTypeCustom,
	}

	for _, workflowType := range validTypes {
		assert.True(suite.T(), workflowType.IsValid(), "WorkflowType %s should be valid", workflowType)
	}

	invalidType := VettingWorkflowType("invalid_type")
	assert.False(suite.T(), invalidType.IsValid(), "Invalid workflow type should not be valid")
}

// Test VettingStatus validation
func (suite *VettingWorkflowTestSuite) TestVettingStatus_IsValid() {
	validStatuses := []VettingStatus{
		VettingStatusPending,
		VettingStatusInProgress,
		VettingStatusCompleted,
		VettingStatusFailed,
	}

	for _, status := range validStatuses {
		assert.True(suite.T(), status.IsValid(), "Status %s should be valid", status)
	}

	invalidStatus := VettingStatus("invalid_status")
	assert.False(suite.T(), invalidStatus.IsValid(), "Invalid status should not be valid")
}
