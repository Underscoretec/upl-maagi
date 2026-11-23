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

func TestNewScheduleExecution(t *testing.T) {
	t.Run("creates valid execution record", func(t *testing.T) {
		scheduleID := sharedDomain.NewID()
		eventID := sharedDomain.NewID()
		eventType := "schedule.rent_reminder.triggered"

		se := NewScheduleExecution(scheduleID, &eventID, eventType)

		assert.NotNil(t, se)
		assert.NotEqual(t, sharedDomain.ID{}, se.ID)
		assert.Equal(t, scheduleID, se.TenantScheduleID)
		assert.Equal(t, eventID, *se.EventID)
		assert.Equal(t, eventType, se.EventType)
		assert.Equal(t, ExecutionStatusTriggered, se.Status)
		assert.Equal(t, 0, se.ItemsProcessed)
		assert.Equal(t, 0, se.ItemsSuccessful)
		assert.Equal(t, 0, se.ItemsFailed)
		assert.NotNil(t, se.ExecutedAt)
		assert.Nil(t, se.CompletedAt)
		assert.Nil(t, se.DurationMs)
	})

	t.Run("creates execution without event ID", func(t *testing.T) {
		scheduleID := sharedDomain.NewID()

		se := NewScheduleExecution(scheduleID, nil, "")

		assert.NotNil(t, se)
		assert.Nil(t, se.EventID)
		assert.Equal(t, "", se.EventType)
	})
}

// ============================================================================
// Validation Tests
// ============================================================================

func TestScheduleExecution_IsValid(t *testing.T) {
	t.Run("valid execution passes validation", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		err := se.IsValid()
		assert.NoError(t, err)
	})

	t.Run("invalid status fails validation", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		se.Status = ExecutionStatus("invalid")

		err := se.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Invalid status")
	})

	t.Run("negative counters fail validation", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		se.ItemsProcessed = -1

		err := se.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot be negative")
	})

	t.Run("invalid counter integrity fails validation", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		se.ItemsProcessed = 5
		se.ItemsSuccessful = 4
		se.ItemsFailed = 3 // 4 + 3 > 5

		err := se.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Items processed must be >= (successful + failed)")
	})

	t.Run("completed status without completion time fails", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		se.Status = ExecutionStatusCompleted
		se.CompletedAt = nil

		err := se.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Completion time required")
	})

	t.Run("failed status without completion time fails", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		se.Status = ExecutionStatusFailed
		se.CompletedAt = nil

		err := se.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Completion time required")
	})

	t.Run("completion before execution fails", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		completedAt := se.ExecutedAt.Add(-1 * time.Hour)
		se.CompletedAt = &completedAt

		err := se.IsValid()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Completion time cannot be before execution time")
	})
}

func TestScheduleExecution_IsValidStatus(t *testing.T) {
	validStatuses := []ExecutionStatus{
		ExecutionStatusTriggered,
		ExecutionStatusProcessing,
		ExecutionStatusCompleted,
		ExecutionStatusFailed,
	}

	t.Run("valid statuses return true", func(t *testing.T) {
		for _, status := range validStatuses {
			se := &ScheduleExecution{Status: status}
			assert.True(t, se.IsValidStatus(), "Status %s should be valid", status)
		}
	})

	t.Run("invalid statuses return false", func(t *testing.T) {
		invalidStatuses := []ExecutionStatus{
			"invalid",
			"unknown",
			"",
		}

		for _, status := range invalidStatuses {
			se := &ScheduleExecution{Status: status}
			assert.False(t, se.IsValidStatus(), "Status %s should be invalid", status)
		}
	})
}

// ============================================================================
// Lifecycle Method Tests
// ============================================================================

func TestScheduleExecution_StartProcessing(t *testing.T) {
	t.Run("starts processing from triggered", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		err := se.StartProcessing()

		assert.NoError(t, err)
		assert.Equal(t, ExecutionStatusProcessing, se.Status)
	})

	t.Run("cannot start processing from non-triggered state", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		se.Status = ExecutionStatusProcessing

		err := se.StartProcessing()

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Can only start processing from triggered state")
	})
}

func TestScheduleExecution_Complete(t *testing.T) {
	t.Run("completes from processing", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.StartProcessing()

		err := se.Complete()

		assert.NoError(t, err)
		assert.Equal(t, ExecutionStatusCompleted, se.Status)
		assert.NotNil(t, se.CompletedAt)
		assert.NotNil(t, se.DurationMs)
		assert.Greater(t, *se.DurationMs, 0)
	})

	t.Run("completes from triggered", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		err := se.Complete()

		assert.NoError(t, err)
		assert.Equal(t, ExecutionStatusCompleted, se.Status)
	})

	t.Run("cannot complete already completed execution", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.Complete()

		err := se.Complete()

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already completed")
	})

	t.Run("cannot complete failed execution", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.Fail("Test error")

		err := se.Complete()

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Cannot complete a failed execution")
	})
}

func TestScheduleExecution_Fail(t *testing.T) {
	t.Run("fails from processing", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.StartProcessing()
		errorMsg := "Database connection timeout"

		err := se.Fail(errorMsg)

		assert.NoError(t, err)
		assert.Equal(t, ExecutionStatusFailed, se.Status)
		assert.Equal(t, errorMsg, se.ErrorMessage)
		assert.NotNil(t, se.CompletedAt)
		assert.NotNil(t, se.DurationMs)
	})

	t.Run("fails from triggered", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		errorMsg := "Configuration error"

		err := se.Fail(errorMsg)

		assert.NoError(t, err)
		assert.Equal(t, ExecutionStatusFailed, se.Status)
		assert.Equal(t, errorMsg, se.ErrorMessage)
	})

	t.Run("cannot fail completed execution", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.Complete()

		err := se.Fail("Test error")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Cannot fail a completed execution")
	})

	t.Run("cannot fail already failed execution", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.Fail("First error")

		err := se.Fail("Second error")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already failed")
	})
}

// ============================================================================
// Progress Tracking Tests
// ============================================================================

func TestScheduleExecution_IncrementProcessed(t *testing.T) {
	t.Run("increments processed counter", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		se.IncrementProcessed()
		se.IncrementProcessed()
		se.IncrementProcessed()

		assert.Equal(t, 3, se.ItemsProcessed)
	})
}

func TestScheduleExecution_IncrementSuccessful(t *testing.T) {
	t.Run("increments both processed and successful", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		se.IncrementSuccessful()
		se.IncrementSuccessful()

		assert.Equal(t, 2, se.ItemsProcessed)
		assert.Equal(t, 2, se.ItemsSuccessful)
	})
}

func TestScheduleExecution_IncrementFailed(t *testing.T) {
	t.Run("increments both processed and failed", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		se.IncrementFailed()
		se.IncrementFailed()

		assert.Equal(t, 2, se.ItemsProcessed)
		assert.Equal(t, 2, se.ItemsFailed)
	})
}

func TestScheduleExecution_UpdateProgress(t *testing.T) {
	t.Run("updates progress counters", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		err := se.UpdateProgress(10, 7, 3)

		assert.NoError(t, err)
		assert.Equal(t, 10, se.ItemsProcessed)
		assert.Equal(t, 7, se.ItemsSuccessful)
		assert.Equal(t, 3, se.ItemsFailed)
	})

	t.Run("rejects negative counters", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		err := se.UpdateProgress(-1, 0, 0)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot be negative")
	})

	t.Run("rejects invalid counter integrity", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		err := se.UpdateProgress(5, 4, 3) // 4 + 3 > 5

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Processed must be >= (successful + failed)")
	})
}

func TestScheduleExecution_GetProgress(t *testing.T) {
	t.Run("calculates progress percentage", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.UpdateProgress(50, 30, 20)

		progress := se.GetProgress(100)

		assert.Equal(t, 50.0, progress)
	})

	t.Run("returns 100 when no items expected", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		progress := se.GetProgress(0)

		assert.Equal(t, 100.0, progress)
	})

	t.Run("handles partial progress", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.UpdateProgress(33, 20, 13)

		progress := se.GetProgress(100)

		assert.Equal(t, 33.0, progress)
	})
}

func TestScheduleExecution_GetSuccessRate(t *testing.T) {
	t.Run("calculates success rate", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.UpdateProgress(10, 7, 3)

		successRate := se.GetSuccessRate()

		assert.Equal(t, 70.0, successRate)
	})

	t.Run("returns zero when no items processed", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		successRate := se.GetSuccessRate()

		assert.Equal(t, 0.0, successRate)
	})

	t.Run("returns 100 for all successful", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.UpdateProgress(10, 10, 0)

		successRate := se.GetSuccessRate()

		assert.Equal(t, 100.0, successRate)
	})
}

func TestScheduleExecution_GetFailureRate(t *testing.T) {
	t.Run("calculates failure rate", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.UpdateProgress(10, 7, 3)

		failureRate := se.GetFailureRate()

		assert.Equal(t, 30.0, failureRate)
	})

	t.Run("returns zero when no items processed", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		failureRate := se.GetFailureRate()

		assert.Equal(t, 0.0, failureRate)
	})
}

// ============================================================================
// Error Tracking Tests
// ============================================================================

func TestScheduleExecution_AddError(t *testing.T) {
	t.Run("adds execution error", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		err := se.AddError(ExecutionError{
			ItemID:    "renter-123",
			ItemType:  "renter",
			Error:     "Email delivery failed",
			Channel:   "email",
			Retryable: true,
		})

		assert.NoError(t, err)

		errors, err := se.GetErrors()
		require.NoError(t, err)
		assert.Len(t, errors, 1)
		assert.Equal(t, "renter-123", errors[0].ItemID)
		assert.Equal(t, "Email delivery failed", errors[0].Error)
		assert.True(t, errors[0].Retryable)
	})

	t.Run("adds multiple errors", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		_ = se.AddError(ExecutionError{
			ItemID: "item-1",
			Error:  "Error 1",
		})
		_ = se.AddError(ExecutionError{
			ItemID: "item-2",
			Error:  "Error 2",
		})
		_ = se.AddError(ExecutionError{
			ItemID: "item-3",
			Error:  "Error 3",
		})

		errors, err := se.GetErrors()
		require.NoError(t, err)
		assert.Len(t, errors, 3)
	})

	t.Run("sets timestamp if not provided", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		err := se.AddError(ExecutionError{
			ItemID: "item-1",
			Error:  "Test error",
			// No timestamp provided
		})

		assert.NoError(t, err)

		errors, err := se.GetErrors()
		require.NoError(t, err)
		assert.NotEmpty(t, errors[0].Timestamp)
	})
}

func TestScheduleExecution_GetErrors(t *testing.T) {
	t.Run("gets empty error list", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		errors, err := se.GetErrors()

		assert.NoError(t, err)
		assert.NotNil(t, errors)
		assert.Empty(t, errors)
	})

	t.Run("gets error list after adding errors", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		_ = se.AddError(ExecutionError{
			ItemID:   "item-1",
			ItemType: "renter",
			Error:    "Network timeout",
			Channel:  "email",
		})

		errors, err := se.GetErrors()
		require.NoError(t, err)
		assert.Len(t, errors, 1)
		assert.Equal(t, "item-1", errors[0].ItemID)
		assert.Equal(t, "renter", errors[0].ItemType)
	})
}

func TestScheduleExecution_GetErrorCount(t *testing.T) {
	t.Run("returns zero for no errors", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		count := se.GetErrorCount()

		assert.Equal(t, 0, count)
	})

	t.Run("returns correct count", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		_ = se.AddError(ExecutionError{Error: "Error 1"})
		_ = se.AddError(ExecutionError{Error: "Error 2"})
		_ = se.AddError(ExecutionError{Error: "Error 3"})

		count := se.GetErrorCount()

		assert.Equal(t, 3, count)
	})
}

func TestScheduleExecution_HasErrors(t *testing.T) {
	t.Run("returns false for no errors", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		assert.False(t, se.HasErrors())
	})

	t.Run("returns true when items failed", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		se.ItemsFailed = 1

		assert.True(t, se.HasErrors())
	})

	t.Run("returns true when error message present", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		se.ErrorMessage = "Execution failed"

		assert.True(t, se.HasErrors())
	})
}

func TestScheduleExecution_GetRetryableErrors(t *testing.T) {
	t.Run("filters retryable errors", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		_ = se.AddError(ExecutionError{
			ItemID:    "item-1",
			Error:     "Network timeout",
			Retryable: true,
		})
		_ = se.AddError(ExecutionError{
			ItemID:    "item-2",
			Error:     "Invalid email",
			Retryable: false,
		})
		_ = se.AddError(ExecutionError{
			ItemID:    "item-3",
			Error:     "Service unavailable",
			Retryable: true,
		})

		retryable, err := se.GetRetryableErrors()

		require.NoError(t, err)
		assert.Len(t, retryable, 2)
		assert.Equal(t, "item-1", retryable[0].ItemID)
		assert.Equal(t, "item-3", retryable[1].ItemID)
	})

	t.Run("returns empty list when no retryable errors", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		_ = se.AddError(ExecutionError{
			ItemID:    "item-1",
			Error:     "Invalid data",
			Retryable: false,
		})

		retryable, err := se.GetRetryableErrors()

		require.NoError(t, err)
		assert.Empty(t, retryable)
	})
}

// ============================================================================
// Metadata Tests
// ============================================================================

func TestScheduleExecution_Metadata(t *testing.T) {
	t.Run("gets empty metadata", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		metadata, err := se.GetMetadata()

		assert.NoError(t, err)
		assert.NotNil(t, metadata)
		assert.Empty(t, metadata)
	})

	t.Run("sets and gets metadata", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		testMetadata := map[string]interface{}{
			"execution_mode": "batch",
			"batch_size":     100,
			"priority":       "high",
		}

		err := se.SetMetadata(testMetadata)
		require.NoError(t, err)

		retrievedMetadata, err := se.GetMetadata()
		require.NoError(t, err)

		assert.Equal(t, "batch", retrievedMetadata["execution_mode"])
		assert.Equal(t, float64(100), retrievedMetadata["batch_size"])
		assert.Equal(t, "high", retrievedMetadata["priority"])
	})

	t.Run("updates metadata", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		initialMetadata := map[string]interface{}{
			"key1": "value1",
			"key2": "value2",
		}
		_ = se.SetMetadata(initialMetadata)

		updates := map[string]interface{}{
			"key2": "updated_value2",
			"key3": "value3",
		}

		err := se.UpdateMetadata(updates)
		require.NoError(t, err)

		metadata, err := se.GetMetadata()
		require.NoError(t, err)

		assert.Equal(t, "value1", metadata["key1"])
		assert.Equal(t, "updated_value2", metadata["key2"])
		assert.Equal(t, "value3", metadata["key3"])
	})
}

// ============================================================================
// Query Helper Tests
// ============================================================================

func TestScheduleExecution_IsCompleted(t *testing.T) {
	t.Run("returns true for completed", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.Complete()

		assert.True(t, se.IsCompleted())
	})

	t.Run("returns true for failed", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.Fail("Error")

		assert.True(t, se.IsCompleted())
	})

	t.Run("returns false for processing", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.StartProcessing()

		assert.False(t, se.IsCompleted())
	})
}

func TestScheduleExecution_IsSuccessful(t *testing.T) {
	t.Run("returns true for completed", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.Complete()

		assert.True(t, se.IsSuccessful())
	})

	t.Run("returns false for failed", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.Fail("Error")

		assert.False(t, se.IsSuccessful())
	})
}

func TestScheduleExecution_IsFailed(t *testing.T) {
	t.Run("returns true for failed", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.Fail("Error")

		assert.True(t, se.IsFailed())
	})

	t.Run("returns false for completed", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.Complete()

		assert.False(t, se.IsFailed())
	})
}

func TestScheduleExecution_IsProcessing(t *testing.T) {
	t.Run("returns true for processing", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.StartProcessing()

		assert.True(t, se.IsProcessing())
	})

	t.Run("returns false for completed", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.Complete()

		assert.False(t, se.IsProcessing())
	})
}

func TestScheduleExecution_GetDuration(t *testing.T) {
	t.Run("returns calculated duration for completed", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		time.Sleep(10 * time.Millisecond)
		_ = se.Complete()

		duration := se.GetDuration()

		assert.Greater(t, duration, 0)
	})

	t.Run("returns current duration for in-progress", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		_ = se.StartProcessing()
		time.Sleep(10 * time.Millisecond)

		duration := se.GetDuration()

		assert.Greater(t, duration, 0)
	})

	t.Run("returns zero for new execution", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		duration := se.GetDuration()

		assert.GreaterOrEqual(t, duration, 0)
	})
}

func TestScheduleExecution_GetDurationFormatted(t *testing.T) {
	t.Run("formats milliseconds", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		time.Sleep(50 * time.Millisecond)
		_ = se.Complete()

		formatted := se.GetDurationFormatted()

		assert.Contains(t, formatted, "ms")
	})

	t.Run("formats seconds", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		// Simulate 2 second duration
		completedAt := se.ExecutedAt.Add(2 * time.Second)
		se.CompletedAt = &completedAt
		duration := 2000
		se.DurationMs = &duration

		formatted := se.GetDurationFormatted()

		assert.Contains(t, formatted, "s")
		assert.NotContains(t, formatted, "m")
	})

	t.Run("formats minutes", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)
		// Simulate 2 minute duration
		completedAt := se.ExecutedAt.Add(2 * time.Minute)
		se.CompletedAt = &completedAt
		duration := 120000
		se.DurationMs = &duration

		formatted := se.GetDurationFormatted()

		assert.Contains(t, formatted, "m")
	})
}

// ============================================================================
// Helper Function Tests
// ============================================================================

func TestParseExecutionStatus(t *testing.T) {
	t.Run("parses valid statuses", func(t *testing.T) {
		testCases := []struct {
			input    string
			expected ExecutionStatus
		}{
			{"triggered", ExecutionStatusTriggered},
			{"processing", ExecutionStatusProcessing},
			{"completed", ExecutionStatusCompleted},
			{"failed", ExecutionStatusFailed},
		}

		for _, tc := range testCases {
			status, err := ParseExecutionStatus(tc.input)
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, status)
		}
	})

	t.Run("rejects invalid statuses", func(t *testing.T) {
		invalidStatuses := []string{
			"invalid",
			"unknown",
			"",
			"COMPLETED", // case-sensitive
		}

		for _, input := range invalidStatuses {
			_, err := ParseExecutionStatus(input)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "Invalid execution status")
		}
	})
}

func TestNewExecutionError(t *testing.T) {
	t.Run("creates execution error with timestamp", func(t *testing.T) {
		execErr := NewExecutionError(
			"renter-123",
			"renter",
			"Email delivery failed",
			"email",
			true,
		)

		assert.Equal(t, "renter-123", execErr.ItemID)
		assert.Equal(t, "renter", execErr.ItemType)
		assert.Equal(t, "Email delivery failed", execErr.Error)
		assert.Equal(t, "email", execErr.Channel)
		assert.True(t, execErr.Retryable)
		assert.NotEmpty(t, execErr.Timestamp)
	})
}

// ============================================================================
// GORM Table Name Test
// ============================================================================

func TestScheduleExecution_TableName(t *testing.T) {
	t.Run("returns correct table name", func(t *testing.T) {
		se := ScheduleExecution{}
		tableName := se.TableName()
		assert.Equal(t, "messaging.schedule_execution_history", tableName)
	})
}

// ============================================================================
// Complete Lifecycle Integration Test
// ============================================================================

func TestScheduleExecution_CompleteLifecycle(t *testing.T) {
	t.Run("complete execution lifecycle with errors", func(t *testing.T) {
		scheduleID := sharedDomain.NewID()
		eventID := sharedDomain.NewID()

		// Create
		se := NewScheduleExecution(
			scheduleID,
			&eventID,
			"schedule.rent_reminder.triggered",
		)

		// Validate initial state
		err := se.IsValid()
		require.NoError(t, err)
		assert.Equal(t, ExecutionStatusTriggered, se.Status)

		// Start processing
		err = se.StartProcessing()
		require.NoError(t, err)
		assert.True(t, se.IsProcessing())

		// Process items
		for i := 0; i < 100; i++ {
			if i%10 == 0 {
				// 10% failure rate
				se.IncrementFailed()
				_ = se.AddError(ExecutionError{
					ItemID:    "item-" + string(rune(i)),
					ItemType:  "renter",
					Error:     "Email delivery failed",
					Channel:   "email",
					Retryable: true,
				})
			} else {
				se.IncrementSuccessful()
			}
		}

		// Verify progress
		assert.Equal(t, 100, se.ItemsProcessed)
		assert.Equal(t, 90, se.ItemsSuccessful)
		assert.Equal(t, 10, se.ItemsFailed)
		assert.Equal(t, 90.0, se.GetSuccessRate())
		assert.Equal(t, 10.0, se.GetFailureRate())
		assert.True(t, se.HasErrors())

		// Check retryable errors
		retryable, err := se.GetRetryableErrors()
		require.NoError(t, err)
		assert.Len(t, retryable, 10)

		// Complete execution
		time.Sleep(10 * time.Millisecond) // Ensure some duration
		err = se.Complete()
		require.NoError(t, err)

		// Verify final state
		assert.True(t, se.IsCompleted())
		assert.True(t, se.IsSuccessful())
		assert.False(t, se.IsFailed())
		assert.NotNil(t, se.CompletedAt)
		assert.Greater(t, se.GetDuration(), 0)

		// Validate
		err = se.IsValid()
		assert.NoError(t, err)
	})

	t.Run("execution lifecycle with failure", func(t *testing.T) {
		se := NewScheduleExecution(
			sharedDomain.NewID(),
			nil,
			"",
		)

		// Start processing
		_ = se.StartProcessing()

		// Process some items
		se.IncrementSuccessful()
		se.IncrementSuccessful()
		se.IncrementFailed()

		// Fail execution
		time.Sleep(10 * time.Millisecond)
		err := se.Fail("Database connection lost")

		require.NoError(t, err)
		assert.True(t, se.IsCompleted())
		assert.False(t, se.IsSuccessful())
		assert.True(t, se.IsFailed())
		assert.Equal(t, "Database connection lost", se.ErrorMessage)
		assert.Greater(t, se.GetDuration(), 0)
	})
}
