package scheduling

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// Factory Method Tests
// ============================================================================

func TestNewTenantSchedule(t *testing.T) {
	t.Run("creates valid tenant schedule", func(t *testing.T) {
		tenantID := sharedDomain.NewID()
		definitionID := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()

		ts, err := NewTenantSchedule(
			tenantID,
			definitionID,
			createdBy,
			"Monthly Rent Reminders",
			"America/New_York",
			"0 9 * * *",
			map[string]interface{}{},
		)

		require.NoError(t, err)
		assert.NotNil(t, ts)
		assert.NotEqual(t, sharedDomain.ID{}, ts.ID)
		assert.Equal(t, tenantID, ts.TenantID)
		assert.Equal(t, definitionID, ts.ScheduleDefinitionID)
		assert.Equal(t, "Monthly Rent Reminders", ts.Name)
		assert.Equal(t, "0 9 * * *", ts.CronExpression)
		assert.Equal(t, createdBy, ts.CreatedBy)
		assert.True(t, ts.IsActive)
		assert.Equal(t, StatusActive, ts.Status)
		assert.Equal(t, 0, ts.TotalRuns)
		assert.Equal(t, 0, ts.SuccessfulRuns)
		assert.Equal(t, 0, ts.FailedRuns)
		assert.Equal(t, 0, ts.ConsecutiveFailures)
		assert.Equal(t, 1, ts.Version)
		assert.Nil(t, ts.DeletedAt)
	})

	t.Run("initializes with default timezone", func(t *testing.T) {
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"America/New_York",
			"0 9 * * *",
			map[string]interface{}{},
		)

		require.NoError(t, err)
		assert.Equal(t, "America/New_York", ts.Timezone)
	})
}

// ============================================================================
// Validation Tests
// ============================================================================

func TestTenantSchedule_IsValid(t *testing.T) {
	t.Run("valid schedule passes validation", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)

		err := ts.IsValid()
		assert.NoError(t, err)
	})

	t.Run("empty name fails validation", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"",
			"0 9 * * *",
			sharedDomain.NewID(),
		)

		err := ts.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Schedule name cannot be empty")
	})

	t.Run("empty cron expression fails validation", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"",
			sharedDomain.NewID(),
		)

		err := ts.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Cron expression cannot be empty")
	})

	t.Run("invalid status fails validation", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		ts.Status = ScheduleStatus("invalid")

		err := ts.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Invalid status")
	})

	t.Run("negative counters fail validation", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		ts.TotalRuns = -1

		err := ts.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Run counters cannot be negative")
	})

	t.Run("invalid counter integrity fails validation", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		ts.TotalRuns = 5
		ts.SuccessfulRuns = 4
		ts.FailedRuns = 3 // 4 + 3 > 5

		err := ts.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Total runs must be >= (successful + failed)")
	})

	t.Run("invalid date range fails validation", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		startDate := time.Now().Add(24 * time.Hour)
		endDate := time.Now()
		ts.StartDate = &startDate
		ts.EndDate = &endDate

		err := ts.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "End date must be after start date")
	})

	t.Run("negative max runs fails validation", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		maxRuns := -1
		ts.MaxRuns = &maxRuns

		err := ts.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Max runs must be positive")
	})
}

func TestTenantSchedule_IsValidStatus(t *testing.T) {
	validStatuses := []ScheduleStatus{
		StatusActive,
		StatusPaused,
		StatusCompleted,
		StatusCancelled,
	}

	t.Run("valid statuses return true", func(t *testing.T) {
		for _, status := range validStatuses {
			ts := &TenantSchedule{Status: status}
			assert.True(t, ts.IsValidStatus(), "Status %s should be valid", status)
		}
	})

	t.Run("invalid statuses return false", func(t *testing.T) {
		invalidStatuses := []ScheduleStatus{
			"invalid",
			"unknown",
			"",
		}

		for _, status := range invalidStatuses {
			ts := &TenantSchedule{Status: status}
			assert.False(t, ts.IsValidStatus(), "Status %s should be invalid", status)
		}
	})
}

// ============================================================================
// Lifecycle Method Tests
// ============================================================================

func TestTenantSchedule_Pause(t *testing.T) {
	t.Run("pauses active schedule", func(t *testing.T) {
		updatedBy := sharedDomain.NewID()
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		initialVersion := ts.Version

		err := ts.Pause(updatedBy)

		assert.NoError(t, err)
		assert.Equal(t, StatusPaused, ts.Status)
		assert.False(t, ts.IsActive)
		assert.Equal(t, updatedBy, *ts.UpdatedBy)
		assert.Greater(t, ts.Version, initialVersion)
	})

	t.Run("cannot pause already paused schedule", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		_ = ts.Pause(sharedDomain.NewID())

		err := ts.Pause(sharedDomain.NewID())

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already paused")
	})

	t.Run("cannot pause completed schedule", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		_ = ts.Complete("Test completion", sharedDomain.NewID())

		err := ts.Pause(sharedDomain.NewID())

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Cannot pause")
	})

	t.Run("cannot pause cancelled schedule", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		_ = ts.Cancel("Test cancellation", sharedDomain.NewID())

		err := ts.Pause(sharedDomain.NewID())

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Cannot pause")
	})
}

func TestTenantSchedule_Resume(t *testing.T) {
	t.Run("resumes paused schedule", func(t *testing.T) {
		updatedBy := sharedDomain.NewID()
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		_ = ts.Pause(sharedDomain.NewID())
		initialVersion := ts.Version

		err := ts.Resume(updatedBy)

		assert.NoError(t, err)
		assert.Equal(t, StatusActive, ts.Status)
		assert.True(t, ts.IsActive)
		assert.Equal(t, 0, ts.ConsecutiveFailures) // Reset on resume
		assert.Equal(t, "", ts.LastError)          // Clear errors
		assert.Equal(t, updatedBy, *ts.UpdatedBy)
		assert.Greater(t, ts.Version, initialVersion)
	})

	t.Run("cannot resume active schedule", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)

		err := ts.Resume(sharedDomain.NewID())

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already active")
	})

	t.Run("cannot resume completed schedule", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		_ = ts.Complete("Test completion", sharedDomain.NewID())

		err := ts.Resume(sharedDomain.NewID())

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Cannot resume")
	})
}

func TestTenantSchedule_Complete(t *testing.T) {
	t.Run("completes active schedule", func(t *testing.T) {
		updatedBy := sharedDomain.NewID()
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		reason := "All runs completed successfully"

		err := ts.Complete(reason, updatedBy)

		assert.NoError(t, err)
		assert.Equal(t, StatusCompleted, ts.Status)
		assert.False(t, ts.IsActive)
		assert.Equal(t, reason, ts.CompletionReason)
		assert.NotNil(t, ts.CompletedAt)
		assert.Equal(t, updatedBy, *ts.UpdatedBy)
	})

	t.Run("completes paused schedule", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		_ = ts.Pause(sharedDomain.NewID())

		err := ts.Complete("Completed from paused state", sharedDomain.NewID())

		assert.NoError(t, err)
		assert.Equal(t, StatusCompleted, ts.Status)
	})

	t.Run("cannot complete already completed schedule", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		_ = ts.Complete("First completion", sharedDomain.NewID())

		err := ts.Complete("Second completion", sharedDomain.NewID())

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already completed")
	})

	t.Run("cannot complete cancelled schedule", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		_ = ts.Cancel("Test cancellation", sharedDomain.NewID())

		err := ts.Complete("Trying to complete", sharedDomain.NewID())

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Cannot complete cancelled")
	})
}

func TestTenantSchedule_Cancel(t *testing.T) {
	t.Run("cancels active schedule", func(t *testing.T) {
		updatedBy := sharedDomain.NewID()
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		reason := "User requested cancellation"

		err := ts.Cancel(reason, updatedBy)

		assert.NoError(t, err)
		assert.Equal(t, StatusCancelled, ts.Status)
		assert.False(t, ts.IsActive)
		assert.Equal(t, reason, ts.CancellationReason)
		assert.NotNil(t, ts.CancelledAt)
		assert.Equal(t, updatedBy, *ts.UpdatedBy)
	})

	t.Run("cannot cancel already cancelled schedule", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		_ = ts.Cancel("First cancellation", sharedDomain.NewID())

		err := ts.Cancel("Second cancellation", sharedDomain.NewID())

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already cancelled")
	})

	t.Run("cannot cancel completed schedule", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		_ = ts.Complete("Completion", sharedDomain.NewID())

		err := ts.Cancel("Trying to cancel", sharedDomain.NewID())

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Cannot cancel completed")
	})
}

func TestTenantSchedule_SoftDelete(t *testing.T) {
	t.Run("soft deletes schedule", func(t *testing.T) {
		deletedBy := sharedDomain.NewID()
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)

		err := ts.SoftDelete(deletedBy)

		assert.NoError(t, err)
		assert.NotNil(t, ts.DeletedAt)
		assert.False(t, ts.IsActive)
		assert.Equal(t, deletedBy, *ts.UpdatedBy)
	})

	t.Run("cannot soft delete already deleted schedule", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		_ = ts.SoftDelete(sharedDomain.NewID())

		err := ts.SoftDelete(sharedDomain.NewID())

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already deleted")
	})
}

// ============================================================================
// Execution Tracking Tests
// ============================================================================

func TestTenantSchedule_CanRun(t *testing.T) {
	t.Run("active schedule can run", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)

		assert.True(t, ts.CanRun())
	})

	t.Run("paused schedule cannot run", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		_ = ts.Pause(sharedDomain.NewID())

		assert.False(t, ts.CanRun())
	})

	t.Run("inactive schedule cannot run", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		ts.IsActive = false

		assert.False(t, ts.CanRun())
	})

	t.Run("deleted schedule cannot run", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		_ = ts.SoftDelete(sharedDomain.NewID())

		assert.False(t, ts.CanRun())
	})

	t.Run("schedule before start date cannot run", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		futureDate := time.Now().Add(24 * time.Hour)
		ts.StartDate = &futureDate

		assert.False(t, ts.CanRun())
	})

	t.Run("schedule after end date cannot run", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		pastDate := time.Now().Add(-24 * time.Hour)
		ts.EndDate = &pastDate

		assert.False(t, ts.CanRun())
	})

	t.Run("schedule reaching max runs cannot run", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		maxRuns := 5
		ts.MaxRuns = &maxRuns
		ts.TotalRuns = 5

		assert.False(t, ts.CanRun())
	})

	t.Run("schedule not reaching max runs can run", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		maxRuns := 10
		ts.MaxRuns = &maxRuns
		ts.TotalRuns = 5

		assert.True(t, ts.CanRun())
	})
}

func TestTenantSchedule_RecordExecution(t *testing.T) {
	t.Run("increments total runs", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		initialRuns := ts.TotalRuns

		ts.RecordExecution()

		assert.Equal(t, initialRuns+1, ts.TotalRuns)
	})
}

func TestTenantSchedule_RecordSuccess(t *testing.T) {
	t.Run("records successful execution", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		ts.ConsecutiveFailures = 3 // Should be reset
		ts.LastError = "Previous error"
		nextRun := time.Now().Add(24 * time.Hour)

		ts.RecordSuccess(&nextRun)

		assert.Equal(t, 1, ts.SuccessfulRuns)
		assert.Equal(t, 0, ts.ConsecutiveFailures)
		assert.Equal(t, "", ts.LastError)
		assert.NotNil(t, ts.LastRunAt)
		assert.Equal(t, nextRun, *ts.NextRunAt)
	})

	t.Run("increments successful runs counter", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)

		ts.RecordSuccess(nil)
		ts.RecordSuccess(nil)
		ts.RecordSuccess(nil)

		assert.Equal(t, 3, ts.SuccessfulRuns)
	})
}

func TestTenantSchedule_RecordFailure(t *testing.T) {
	t.Run("records failed execution", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		errorMsg := "Execution failed due to timeout"
		nextRun := time.Now().Add(24 * time.Hour)

		ts.RecordFailure(errorMsg, &nextRun)

		assert.Equal(t, 1, ts.FailedRuns)
		assert.Equal(t, 1, ts.ConsecutiveFailures)
		assert.Equal(t, errorMsg, ts.LastError)
		assert.NotNil(t, ts.LastRunAt)
		assert.Equal(t, nextRun, *ts.NextRunAt)
		assert.True(t, ts.IsActive) // Not yet auto-paused
	})

	t.Run("increments consecutive failures", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)

		ts.RecordFailure("Error 1", nil)
		ts.RecordFailure("Error 2", nil)
		ts.RecordFailure("Error 3", nil)

		assert.Equal(t, 3, ts.FailedRuns)
		assert.Equal(t, 3, ts.ConsecutiveFailures)
	})

	t.Run("auto-pauses after threshold consecutive failures", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)

		// Record failures up to threshold (5)
		for i := 0; i < 5; i++ {
			ts.RecordFailure("Error", nil)
		}

		assert.False(t, ts.IsActive)
		assert.Equal(t, StatusPaused, ts.Status)
		assert.Equal(t, 5, ts.ConsecutiveFailures)
	})

	t.Run("does not auto-pause before threshold", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)

		// Record failures below threshold
		for i := 0; i < 4; i++ {
			ts.RecordFailure("Error", nil)
		}

		assert.True(t, ts.IsActive)
		assert.Equal(t, StatusActive, ts.Status)
		assert.Equal(t, 4, ts.ConsecutiveFailures)
	})

	t.Run("success resets consecutive failures", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)

		ts.RecordFailure("Error 1", nil)
		ts.RecordFailure("Error 2", nil)
		assert.Equal(t, 2, ts.ConsecutiveFailures)

		ts.RecordSuccess(nil)
		assert.Equal(t, 0, ts.ConsecutiveFailures)

		ts.RecordFailure("Error 3", nil)
		assert.Equal(t, 1, ts.ConsecutiveFailures) // Restarted from 0
	})
}

// ============================================================================
// Progress Calculation Tests
// ============================================================================

func TestTenantSchedule_GetProgress(t *testing.T) {
	t.Run("calculates progress with max runs", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		maxRuns := 10
		ts.MaxRuns = &maxRuns
		ts.TotalRuns = 5

		progress := ts.GetProgress()

		assert.Equal(t, 50.0, progress)
	})

	t.Run("returns zero when no max runs set", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		ts.TotalRuns = 100

		progress := ts.GetProgress()

		assert.Equal(t, 0.0, progress)
	})

	t.Run("returns 100 when max runs reached", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		maxRuns := 10
		ts.MaxRuns = &maxRuns
		ts.TotalRuns = 10

		progress := ts.GetProgress()

		assert.Equal(t, 100.0, progress)
	})
}

func TestTenantSchedule_GetSuccessRate(t *testing.T) {
	t.Run("calculates success rate", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		ts.TotalRuns = 10
		ts.SuccessfulRuns = 7

		successRate := ts.GetSuccessRate()

		assert.Equal(t, 70.0, successRate)
	})

	t.Run("returns zero when no runs", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)

		successRate := ts.GetSuccessRate()

		assert.Equal(t, 0.0, successRate)
	})

	t.Run("returns 100 when all runs successful", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		ts.TotalRuns = 10
		ts.SuccessfulRuns = 10

		successRate := ts.GetSuccessRate()

		assert.Equal(t, 100.0, successRate)
	})
}

func TestTenantSchedule_GetFailureRate(t *testing.T) {
	t.Run("calculates failure rate", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		ts.TotalRuns = 10
		ts.FailedRuns = 3

		failureRate := ts.GetFailureRate()

		assert.Equal(t, 30.0, failureRate)
	})

	t.Run("returns zero when no runs", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)

		failureRate := ts.GetFailureRate()

		assert.Equal(t, 0.0, failureRate)
	})
}

// ============================================================================
// Query Helper Tests
// ============================================================================

func TestTenantSchedule_IsDeleted(t *testing.T) {
	t.Run("returns false for non-deleted schedule", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)

		assert.False(t, ts.IsDeleted())
	})

	t.Run("returns true for deleted schedule", func(t *testing.T) {
		ts := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Test Schedule",
			"0 9 * * *",
			sharedDomain.NewID(),
		)
		_ = ts.SoftDelete(sharedDomain.NewID())

		assert.True(t, ts.IsDeleted())
	})
}

// ============================================================================
// Helper Function Tests
// ============================================================================

func TestParseScheduleStatus(t *testing.T) {
	t.Run("parses valid statuses", func(t *testing.T) {
		testCases := []struct {
			input    string
			expected ScheduleStatus
		}{
			{"active", StatusActive},
			{"paused", StatusPaused},
			{"completed", StatusCompleted},
			{"cancelled", StatusCancelled},
		}

		for _, tc := range testCases {
			status, err := ParseScheduleStatus(tc.input)
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, status)
		}
	})

	t.Run("rejects invalid statuses", func(t *testing.T) {
		invalidStatuses := []string{
			"invalid",
			"unknown",
			"",
			"ACTIVE", // case-sensitive
		}

		for _, input := range invalidStatuses {
			_, err := ParseScheduleStatus(input)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "Invalid schedule status")
		}
	})
}

// ============================================================================
// Occurrence Type Validation Tests
// ============================================================================

func TestTenantSchedule_IsValidOccurrenceType(t *testing.T) {
	t.Run("valid occurrence types return true", func(t *testing.T) {
		validTypes := []OccurrenceType{
			OccurrenceTypeOneTime,
			OccurrenceTypeRecurring,
		}

		for _, occType := range validTypes {
			ts := &TenantSchedule{OccurrenceType: occType}
			assert.True(t, ts.IsValidOccurrenceType(), "OccurrenceType %s should be valid", occType)
		}
	})

	t.Run("invalid occurrence types return false", func(t *testing.T) {
		invalidTypes := []OccurrenceType{
			"invalid",
			"unknown",
			"",
		}

		for _, occType := range invalidTypes {
			ts := &TenantSchedule{OccurrenceType: occType}
			assert.False(t, ts.IsValidOccurrenceType(), "OccurrenceType %s should be invalid", occType)
		}
	})
}

func TestTenantSchedule_ValidateOccurrenceTypeFields_OneTime(t *testing.T) {
	t.Run("valid one-time event with event_start_time", func(t *testing.T) {
		eventTime := time.Now().Add(24 * time.Hour)
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"One-Time Event",
			"America/New_York",
			"", // Empty cron for one-time
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeOneTime
		ts.EventStartTime = &eventTime

		err = ts.ValidateOccurrenceTypeFields()
		assert.NoError(t, err)
	})

	t.Run("one-time event without event_start_time fails", func(t *testing.T) {
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"One-Time Event",
			"America/New_York",
			"", // Empty cron for one-time
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeOneTime
		ts.EventStartTime = nil

		err = ts.ValidateOccurrenceTypeFields()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "event_start_time")
	})

	t.Run("one-time event with empty cron_expression passes", func(t *testing.T) {
		eventTime := time.Now().Add(24 * time.Hour)
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"One-Time Event",
			"America/New_York",
			"", // Empty cron is valid for one-time
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeOneTime
		ts.EventStartTime = &eventTime
		ts.CronExpression = ""

		err = ts.ValidateOccurrenceTypeFields()
		assert.NoError(t, err)
	})

	t.Run("one-time event with cron_expression passes but cron ignored", func(t *testing.T) {
		eventTime := time.Now().Add(24 * time.Hour)
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"One-Time Event",
			"America/New_York",
			"0 9 * * *", // Cron provided but will be ignored
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeOneTime
		ts.EventStartTime = &eventTime

		// Validation should pass - cron is ignored for one-time events
		err = ts.ValidateOccurrenceTypeFields()
		assert.NoError(t, err)
	})
}

func TestTenantSchedule_ValidateOccurrenceTypeFields_Recurring(t *testing.T) {
	t.Run("valid recurring event with cron_expression", func(t *testing.T) {
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Recurring Schedule",
			"America/New_York",
			"0 9 * * *",
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeRecurring

		err = ts.ValidateOccurrenceTypeFields()
		assert.NoError(t, err)
	})

	t.Run("recurring event without cron_expression fails", func(t *testing.T) {
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Recurring Schedule",
			"America/New_York",
			"",
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeRecurring
		ts.CronExpression = ""

		err = ts.ValidateOccurrenceTypeFields()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cron expression")
	})

	t.Run("recurring event with empty cron_expression fails", func(t *testing.T) {
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Recurring Schedule",
			"America/New_York",
			"0 9 * * *",
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeRecurring
		ts.CronExpression = "" // Clear after creation

		err = ts.ValidateOccurrenceTypeFields()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cron expression")
	})

	t.Run("recurring event without event_start_time passes", func(t *testing.T) {
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Recurring Schedule",
			"America/New_York",
			"0 9 * * *",
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeRecurring
		ts.EventStartTime = nil

		err = ts.ValidateOccurrenceTypeFields()
		assert.NoError(t, err)
	})
}

func TestTenantSchedule_ValidateOccurrenceTypeFields_Invalid(t *testing.T) {
	t.Run("invalid occurrence_type fails", func(t *testing.T) {
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Invalid Schedule",
			"America/New_York",
			"0 9 * * *",
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceType("invalid")

		err = ts.ValidateOccurrenceTypeFields()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Unknown occurrence type")
	})
}

func TestTenantSchedule_IsOneTime(t *testing.T) {
	t.Run("returns true for one-time events", func(t *testing.T) {
		ts := &TenantSchedule{OccurrenceType: OccurrenceTypeOneTime}
		assert.True(t, ts.IsOneTime())
	})

	t.Run("returns false for recurring events", func(t *testing.T) {
		ts := &TenantSchedule{OccurrenceType: OccurrenceTypeRecurring}
		assert.False(t, ts.IsOneTime())
	})
}

func TestTenantSchedule_IsRecurring(t *testing.T) {
	t.Run("returns true for recurring events", func(t *testing.T) {
		ts := &TenantSchedule{OccurrenceType: OccurrenceTypeRecurring}
		assert.True(t, ts.IsRecurring())
	})

	t.Run("returns false for one-time events", func(t *testing.T) {
		ts := &TenantSchedule{OccurrenceType: OccurrenceTypeOneTime}
		assert.False(t, ts.IsRecurring())
	})
}

func TestTenantSchedule_ShouldRegisterWithCron(t *testing.T) {
	t.Run("recurring active schedule should register with cron", func(t *testing.T) {
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Recurring Schedule",
			"America/New_York",
			"0 9 * * *",
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeRecurring
		ts.IsActive = true
		ts.Status = StatusActive

		assert.True(t, ts.ShouldRegisterWithCron())
	})

	t.Run("one-time schedule should not register with cron", func(t *testing.T) {
		eventTime := time.Now().Add(24 * time.Hour)
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"One-Time Event",
			"America/New_York",
			"",
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeOneTime
		ts.EventStartTime = &eventTime
		ts.IsActive = true
		ts.Status = StatusActive

		assert.False(t, ts.ShouldRegisterWithCron())
	})

	t.Run("inactive recurring schedule should not register with cron", func(t *testing.T) {
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Recurring Schedule",
			"America/New_York",
			"0 9 * * *",
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeRecurring
		ts.IsActive = false
		ts.Status = StatusActive

		assert.False(t, ts.ShouldRegisterWithCron())
	})

	t.Run("paused recurring schedule should not register with cron", func(t *testing.T) {
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Recurring Schedule",
			"America/New_York",
			"0 9 * * *",
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeRecurring
		ts.IsActive = true
		ts.Status = StatusPaused

		assert.False(t, ts.ShouldRegisterWithCron())
	})
}

func TestParseOccurrenceType(t *testing.T) {
	t.Run("parses valid occurrence types", func(t *testing.T) {
		testCases := []struct {
			input    string
			expected OccurrenceType
		}{
			{"one_time", OccurrenceTypeOneTime},
			{"recurring", OccurrenceTypeRecurring},
		}

		for _, tc := range testCases {
			occType, err := ParseOccurrenceType(tc.input)
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, occType)
		}
	})

	t.Run("rejects invalid occurrence types", func(t *testing.T) {
		invalidTypes := []string{
			"invalid",
			"unknown",
			"",
			"ONE_TIME", // case-sensitive
			"RECURRING",
		}

		for _, input := range invalidTypes {
			_, err := ParseOccurrenceType(input)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "Invalid occurrence type")
		}
	})
}

// ============================================================================
// Integration Tests with IsValid()
// ============================================================================

func TestTenantSchedule_IsValid_OccurrenceTypeIntegration(t *testing.T) {
	t.Run("valid one-time event passes full validation", func(t *testing.T) {
		eventTime := time.Now().Add(24 * time.Hour)
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"One-Time Event",
			"America/New_York",
			"",
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeOneTime
		ts.EventStartTime = &eventTime

		err = ts.IsValid()
		assert.NoError(t, err)
	})

	t.Run("one-time event without event_start_time fails full validation", func(t *testing.T) {
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"One-Time Event",
			"America/New_York",
			"",
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeOneTime
		ts.EventStartTime = nil

		err = ts.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "event_start_time")
	})

	t.Run("valid recurring schedule passes full validation", func(t *testing.T) {
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Recurring Schedule",
			"America/New_York",
			"0 9 * * *",
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeRecurring

		err = ts.IsValid()
		assert.NoError(t, err)
	})

	t.Run("recurring schedule without cron fails full validation", func(t *testing.T) {
		ts, err := NewTenantSchedule(
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			sharedDomain.NewID(),
			"Recurring Schedule",
			"America/New_York",
			"0 9 * * *",
			map[string]interface{}{},
		)
		require.NoError(t, err)

		ts.OccurrenceType = OccurrenceTypeRecurring
		ts.CronExpression = ""

		err = ts.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cron expression")
	})
}

// ============================================================================
// GORM Table Name Test
// ============================================================================

func TestTenantSchedule_TableName(t *testing.T) {
	t.Run("returns correct table name", func(t *testing.T) {
		ts := TenantSchedule{}
		tableName := ts.TableName()
		assert.Equal(t, "messaging.tenant_schedules", tableName)
	})
}

// ============================================================================
// Complete Lifecycle Integration Test
// ============================================================================

func TestTenantSchedule_CompleteLifecycle(t *testing.T) {
	t.Run("complete schedule lifecycle with executions", func(t *testing.T) {
		tenantID := sharedDomain.NewID()
		definitionID := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		updatedBy := sharedDomain.NewID()

		// Create
		ts := NewTenantSchedule(
			tenantID,
			definitionID,
			"Rent Reminders",
			"0 9 * * *",
			createdBy,
		)
		maxRuns := 10
		ts.MaxRuns = &maxRuns

		// Validate initial state
		err := ts.IsValid()
		require.NoError(t, err)
		assert.True(t, ts.CanRun())

		// Execute successfully several times
		for i := 0; i < 5; i++ {
			ts.RecordExecution()
			nextRun := time.Now().Add(24 * time.Hour)
			ts.RecordSuccess(&nextRun)
		}
		assert.Equal(t, 5, ts.SuccessfulRuns)
		assert.Equal(t, 50.0, ts.GetProgress())
		assert.Equal(t, 100.0, ts.GetSuccessRate())

		// Pause for maintenance
		err = ts.Pause(updatedBy)
		require.NoError(t, err)
		assert.False(t, ts.CanRun())

		// Resume after maintenance
		err = ts.Resume(updatedBy)
		require.NoError(t, err)
		assert.True(t, ts.CanRun())

		// Execute with some failures
		ts.RecordExecution()
		ts.RecordFailure("Network timeout", nil)
		assert.Equal(t, 1, ts.FailedRuns)

		ts.RecordExecution()
		ts.RecordSuccess(nil)
		assert.Equal(t, 0, ts.ConsecutiveFailures) // Reset

		// Complete remaining runs
		for i := 0; i < 3; i++ {
			ts.RecordExecution()
			ts.RecordSuccess(nil)
		}

		// Should be at max runs
		assert.Equal(t, 10, ts.TotalRuns)
		assert.Equal(t, 100.0, ts.GetProgress())
		assert.False(t, ts.CanRun()) // Max runs reached

		// Complete the schedule
		err = ts.Complete("All runs completed", updatedBy)
		require.NoError(t, err)
		assert.Equal(t, StatusCompleted, ts.Status)

		// Final validation
		successRate := ts.GetSuccessRate()
		assert.Equal(t, 90.0, successRate) // 9 successful out of 10
	})
}
