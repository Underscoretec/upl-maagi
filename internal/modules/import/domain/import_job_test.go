package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

// TestNewImportJob_OwnerOpeningBalancesValid guards that "owner_opening_balances" is a recognized
// ImportJobType. A missing validTypes entry (import_job.go) rejects job creation — the regression that
// slipped past the strategy unit test (which bypasses the orchestrator job-type mapping).
func TestNewImportJob_OwnerOpeningBalancesValid(t *testing.T) {
	job, err := NewImportJob(ImportJobType("owner_opening_balances"), "owner-opening-balances.csv", 10, domain.NewID(), domain.NewID())
	require.NoError(t, err)
	require.NotNil(t, job)
}

func TestNewImportJob(t *testing.T) {
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	tests := []struct {
		name          string
		importType    ImportJobType
		fileName      string
		totalRecords  int
		tenantID      domain.ID
		createdBy     domain.ID
		expectError   bool
		errorField    string
		errorContains string
	}{
		{
			name:         "successfully creates import job",
			importType:   ImportJobTypeOwners,
			fileName:     "owners.csv",
			totalRecords: 100,
			tenantID:     tenantID,
			createdBy:    createdBy,
			expectError:  false,
		},
		{
			name:          "fails with empty import type",
			importType:    "",
			fileName:      "test.csv",
			totalRecords:  100,
			tenantID:      tenantID,
			createdBy:     createdBy,
			expectError:   true,
			errorField:    "type",
			errorContains: "import type is required",
		},
		{
			name:          "fails with empty file name",
			importType:    ImportJobTypeOwners,
			fileName:      "",
			totalRecords:  100,
			tenantID:      tenantID,
			createdBy:     createdBy,
			expectError:   true,
			errorField:    "file_name",
			errorContains: "file name is required",
		},
		{
			name:          "fails with zero total records",
			importType:    ImportJobTypeOwners,
			fileName:      "test.csv",
			totalRecords:  0,
			tenantID:      tenantID,
			createdBy:     createdBy,
			expectError:   true,
			errorField:    "total_records",
			errorContains: "total records must be greater than 0",
		},
		{
			name:          "fails with negative total records",
			importType:    ImportJobTypeOwners,
			fileName:      "test.csv",
			totalRecords:  -10,
			tenantID:      tenantID,
			createdBy:     createdBy,
			expectError:   true,
			errorField:    "total_records",
			errorContains: "total records must be greater than 0",
		},
		{
			name:          "fails with empty tenant ID",
			importType:    ImportJobTypeOwners,
			fileName:      "test.csv",
			totalRecords:  100,
			tenantID:      domain.ID{},
			createdBy:     createdBy,
			expectError:   true,
			errorField:    "tenant_id",
			errorContains: "tenant ID is required",
		},
		{
			name:          "fails with empty created by",
			importType:    ImportJobTypeOwners,
			fileName:      "test.csv",
			totalRecords:  100,
			tenantID:      tenantID,
			createdBy:     domain.ID{},
			expectError:   true,
			errorField:    "created_by",
			errorContains: "created_by is required",
		},
		{
			name:          "fails with invalid import type",
			importType:    "invalid_type",
			fileName:      "test.csv",
			totalRecords:  100,
			tenantID:      tenantID,
			createdBy:     createdBy,
			expectError:   true,
			errorField:    "type",
			errorContains: "invalid import type",
		},
		{
			name:         "accepts properties import type",
			importType:   ImportJobTypeProperties,
			fileName:     "properties.csv",
			totalRecords: 50,
			tenantID:     tenantID,
			createdBy:    createdBy,
			expectError:  false,
		},
		{
			name:         "accepts leases import type",
			importType:   ImportJobTypeLeases,
			fileName:     "leases.csv",
			totalRecords: 75,
			tenantID:     tenantID,
			createdBy:    createdBy,
			expectError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job, err := NewImportJob(tt.importType, tt.fileName, tt.totalRecords, tt.tenantID, tt.createdBy)

			if tt.expectError {
				require.Error(t, err)
				validationErr, ok := err.(*domain.ValidationError)
				require.True(t, ok, "Expected validation error")
				assert.Equal(t, tt.errorField, validationErr.Field)
				assert.Contains(t, validationErr.Message, tt.errorContains)
				assert.Nil(t, job)
			} else {
				require.NoError(t, err)
				require.NotNil(t, job)
				assert.Equal(t, tt.importType, job.Type)
				assert.Equal(t, tt.fileName, job.FileName)
				assert.Equal(t, tt.totalRecords, job.TotalRecords)
				assert.Equal(t, 0, job.ProcessedRecords)
				assert.Equal(t, 0, job.SuccessfulRecords)
				assert.Equal(t, 0, job.FailedRecords)
				assert.Equal(t, ImportJobStatusPending, job.Status)
				assert.Empty(t, job.ValidationErrors)
				assert.Nil(t, job.StartedAt)
				assert.Nil(t, job.CompletedAt)
			}
		})
	}
}

func TestImportJob_StatusTransitions(t *testing.T) {
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	t.Run("StartValidation transitions to validating", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		assert.Equal(t, ImportJobStatusPending, job.Status)

		job.StartValidation()

		assert.Equal(t, ImportJobStatusValidating, job.Status)
	})

	t.Run("StartProcessing transitions from pending", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		err = job.StartProcessing()
		require.NoError(t, err)

		assert.Equal(t, ImportJobStatusProcessing, job.Status)
		assert.NotNil(t, job.StartedAt)
	})

	t.Run("StartProcessing transitions from validating", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		job.StartValidation()
		err = job.StartProcessing()
		require.NoError(t, err)

		assert.Equal(t, ImportJobStatusProcessing, job.Status)
		assert.NotNil(t, job.StartedAt)
	})

	t.Run("StartProcessing fails from completed status", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		job.Complete()
		err = job.StartProcessing()

		require.Error(t, err)
		assert.Contains(t, err.Error(), "job must be pending or validating to start processing")
	})

	t.Run("Complete marks job as completed", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		job.Complete()

		assert.Equal(t, ImportJobStatusCompleted, job.Status)
		assert.NotNil(t, job.CompletedAt)
	})

	t.Run("Fail marks job as failed", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		job.Fail()

		assert.Equal(t, ImportJobStatusFailed, job.Status)
		assert.NotNil(t, job.CompletedAt)
	})
}

func TestImportJob_ProgressTracking(t *testing.T) {
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	t.Run("GetProgress calculates percentage correctly", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		// Initially 0%
		assert.Equal(t, 0.0, job.GetProgress())

		// 50% progress
		job.ProcessedRecords = 50
		assert.Equal(t, 50.0, job.GetProgress())

		// 100% progress
		job.ProcessedRecords = 100
		assert.Equal(t, 100.0, job.GetProgress())
	})

	t.Run("GetProgress returns 0 when total is 0", func(t *testing.T) {
		job := &ImportJob{TotalRecords: 0, ProcessedRecords: 10}
		assert.Equal(t, 0.0, job.GetProgress())
	})

	t.Run("IncrementProcessed increments counter", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		job.IncrementProcessed()
		assert.Equal(t, 1, job.ProcessedRecords)

		job.IncrementProcessed()
		assert.Equal(t, 2, job.ProcessedRecords)
	})

	t.Run("IncrementSuccessful increments counter", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		job.IncrementSuccessful()
		assert.Equal(t, 1, job.SuccessfulRecords)

		job.IncrementSuccessful()
		assert.Equal(t, 2, job.SuccessfulRecords)
	})

	t.Run("IncrementFailed increments counter", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		job.IncrementFailed()
		assert.Equal(t, 1, job.FailedRecords)

		job.IncrementFailed()
		assert.Equal(t, 2, job.FailedRecords)
	})

	t.Run("UpdateProgress sets all counters", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		job.UpdateProgress(75, 60, 15)

		assert.Equal(t, 75, job.ProcessedRecords)
		assert.Equal(t, 60, job.SuccessfulRecords)
		assert.Equal(t, 15, job.FailedRecords)
	})
}

func TestImportJob_ValidationErrors(t *testing.T) {
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	t.Run("AddValidationError adds single error", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		assert.False(t, job.HasValidationErrors())
		assert.Equal(t, 0, job.GetValidationErrorCount())

		job.AddValidationError(ValidationError{
			Row:     1,
			Column:  "email",
			Value:   "invalid",
			Message: "Invalid email format",
		})

		assert.True(t, job.HasValidationErrors())
		assert.Equal(t, 1, job.GetValidationErrorCount())
	})

	t.Run("AddValidationErrors adds multiple errors", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		errors := []ValidationError{
			{Row: 1, Column: "email", Value: "invalid1", Message: "Error 1"},
			{Row: 2, Column: "phone", Value: "invalid2", Message: "Error 2"},
		}

		job.AddValidationErrors(errors)

		assert.True(t, job.HasValidationErrors())
		assert.Equal(t, 2, job.GetValidationErrorCount())
	})
}

func TestImportJob_StatusChecks(t *testing.T) {
	tenantID := domain.NewID()
	createdBy := domain.NewID()

	t.Run("IsCompleted returns true when completed", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		assert.False(t, job.IsCompleted())

		job.Complete()
		assert.True(t, job.IsCompleted())
	})

	t.Run("IsFailed returns true when failed", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		assert.False(t, job.IsFailed())

		job.Fail()
		assert.True(t, job.IsFailed())
	})

	t.Run("IsProcessing returns true when processing or validating", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		assert.False(t, job.IsProcessing())

		job.StartValidation()
		assert.True(t, job.IsProcessing())

		job.StartProcessing()
		assert.True(t, job.IsProcessing())

		job.Complete()
		assert.False(t, job.IsProcessing())
	})

	t.Run("CanStart returns true only when pending", func(t *testing.T) {
		job, err := NewImportJob(ImportJobTypeOwners, "test.csv", 100, tenantID, createdBy)
		require.NoError(t, err)

		assert.True(t, job.CanStart())

		job.StartValidation()
		assert.False(t, job.CanStart())

		job.StartProcessing()
		assert.False(t, job.CanStart())

		job.Complete()
		assert.False(t, job.CanStart())
	})
}

func TestImportJob_TableName(t *testing.T) {
	job := ImportJob{}
	assert.Equal(t, "import.import_jobs", job.TableName())
}

// TestProcessResult_WouldCreate_NilByDefault verifies that the zero value of
// ProcessResult does not pre-allocate WouldCreate — dry-run mode must set it.
func TestProcessResult_WouldCreate_NilByDefault(t *testing.T) {
	var result ProcessResult
	assert.Nil(t, result.WouldCreate, "WouldCreate must be nil by default")
}

