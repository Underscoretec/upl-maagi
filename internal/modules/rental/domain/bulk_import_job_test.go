package domain

import (
	"testing"

	"github.com/stretchr/testify/suite"
	"maagi/internal/shared/domain"
)

// BulkImportJobTestSuite provides basic testing for BulkImportJob domain entity
type BulkImportJobTestSuite struct {
	suite.Suite
	validTenantID    *domain.ID
	validCreatedBy   *domain.ID
	validConfig      ImportConfiguration
	validJob         *BulkImportJob
}

func TestBulkImportJobTestSuite(t *testing.T) {
	suite.Run(t, new(BulkImportJobTestSuite))
}

func (suite *BulkImportJobTestSuite) SetupTest() {
	tenantID := domain.NewID()
	createdBy := domain.NewID()
	suite.validTenantID = &tenantID
	suite.validCreatedBy = &createdBy

	suite.validConfig = ImportConfiguration{
		FileFormat:             "csv",
		Delimiter:              ",",
		HasHeader:              true,
		Encoding:               "utf-8",
		FieldMappings:          map[string]string{
			"first_name": "FirstName",
			"last_name":  "LastName",
			"email":      "Email",
			"phone":      "Phone",
		},
		ValidationRules: map[string]interface{}{
			"required_fields":    []string{"first_name", "last_name", "email"},
			"email_validation":   true,
			"phone_validation":   true,
			"duplicate_handling": "skip",
		},
		RequiredFields:       []string{"first_name", "last_name", "email"},
		CreateMissingUsers:   true,
		SendActivationEmails: false,
		AutoApproveProspects: false,
		ContinueOnError:      true,
		ErrorThresholdPct:    5.0,
	}

	// Create a valid bulk import job for testing
	job, err := NewBulkImportJob(
		JobTypeProspectImport,
		"Test Prospect Import",
		suite.validConfig,
		*suite.validTenantID,
		*suite.validCreatedBy,
	)
	suite.NoError(err)
	suite.validJob = job
}

// Test NewBulkImportJob creation
func (suite *BulkImportJobTestSuite) TestNewBulkImportJob_Success() {
	// Test successful job creation
	
	job, err := NewBulkImportJob(
		JobTypeProspectImport,
		"Test Job",
		suite.validConfig,
		*suite.validTenantID,
		*suite.validCreatedBy,
	)

	suite.NoError(err)
	suite.NotNil(job)
	suite.NotNil(job.ID)
	suite.Equal(*suite.validTenantID, job.TenantID)
	suite.Equal(*suite.validCreatedBy, job.CreatedBy)
	suite.Equal(ImportStatusPending, job.Status)
	suite.Equal(suite.validConfig, job.ImportConfiguration)
	suite.Equal(JobTypeProspectImport, job.JobType)
	suite.Equal(0, job.TotalRecords)
	suite.Equal(0, job.ProcessedRecords)
	suite.Equal(0, job.SuccessfulRecords)
	suite.Equal(0, job.FailedRecords)
	suite.False(job.CreatedAt.IsZero())
	suite.False(job.UpdatedAt.IsZero())
	suite.Nil(job.StartedAt)
	suite.Nil(job.CompletedAt)
	// Note: BulkImportJob doesn't store individual records directly
	suite.Empty(job.ValidationErrors)
	suite.Empty(job.ProcessingErrors)
}

func (suite *BulkImportJobTestSuite) TestNewBulkImportJob_InvalidJobType() {
	// Test with empty job type (invalid)
	_, err := NewBulkImportJob(
		"", // invalid job type
		"Test Job",
		suite.validConfig,
		*suite.validTenantID,
		*suite.validCreatedBy,
	)

	suite.Error(err)
	suite.Contains(err.Error(), "invalid job type")
}

func (suite *BulkImportJobTestSuite) TestNewBulkImportJob_ZeroTenantID() {
	// Test with zero tenant ID - currently allowed by implementation
	var zeroID domain.ID
	job, err := NewBulkImportJob(
		JobTypeProspectImport,
		"Test Job",
		suite.validConfig,
		zeroID, // zero ID
		*suite.validCreatedBy,
	)

	suite.NoError(err)
	suite.NotNil(job)
	suite.Equal(zeroID, job.TenantID)
}

func (suite *BulkImportJobTestSuite) TestNewBulkImportJob_ZeroCreatedBy() {
	// Test with zero created by ID - currently allowed by implementation
	var zeroID domain.ID
	job, err := NewBulkImportJob(
		JobTypeProspectImport,
		"Test Job",
		suite.validConfig,
		*suite.validTenantID,
		zeroID, // zero created by ID
	)

	suite.NoError(err)
	suite.NotNil(job)
	suite.Equal(zeroID, job.CreatedBy)
}

func (suite *BulkImportJobTestSuite) TestNewBulkImportJob_EmptyJobName() {
	_, err := NewBulkImportJob(
		JobTypeProspectImport,
		"", // Empty job name to trigger validation error
		suite.validConfig,
		*suite.validTenantID,
		*suite.validCreatedBy,
	)

	suite.Error(err)
	suite.Contains(err.Error(), "job name is required")
}

// Test job start operations
func (suite *BulkImportJobTestSuite) TestStart_Success() {
	totalRecords := 1000
	
	err := suite.validJob.Start(totalRecords, *suite.validCreatedBy)

	suite.NoError(err)
	suite.Equal(ImportStatusProcessing, suite.validJob.Status)
	suite.Equal(totalRecords, suite.validJob.TotalRecords)
	suite.NotNil(suite.validJob.StartedAt)
}

func (suite *BulkImportJobTestSuite) TestStart_ZeroRecords() {
	err := suite.validJob.Start(0, *suite.validCreatedBy)
	suite.Error(err)
	suite.Contains(err.Error(), "total records must be greater than 0")
}