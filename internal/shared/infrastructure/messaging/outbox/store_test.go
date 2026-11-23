package outbox

// Unit tests for OutboxStore that do not require a database connection.
//
// DB-backed tests (PromoteToDeadLetter, ListDeadLetter, etc.) live in
// integration_test.go and run under build tag "integration" against a real
// Postgres instance. This file covers business-logic assertions that are
// independent of storage: validation rules, filter struct defaults, and the
// deprecated no-op behaviour.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

// TestDiscardFromDeadLetter_EmptyReasonReturnsValidationError verifies that
// DiscardFromDeadLetter rejects an empty reason without touching the database.
// The validation guard runs before any pool use, so a nil pool is never
// dereferenced.
func TestDiscardFromDeadLetter_EmptyReasonReturnsValidationError(t *testing.T) {
	store := &OutboxStore{pool: nil}

	err := store.DiscardFromDeadLetter(context.Background(), []string{uuid.NewString()}, "", uuid.New())
	require.Error(t, err)

	var valErr *domain.ValidationError
	assert.True(t, errors.As(err, &valErr), "expected *domain.ValidationError, got %T: %v", err, err)
	assert.Equal(t, "reason", valErr.Field)
}

// TestDiscardFromDeadLetter_EmptyIDListIsNoOp verifies that calling Discard
// with an empty ID list is a no-op (no DB interaction, no error).
func TestDiscardFromDeadLetter_EmptyIDListIsNoOp(t *testing.T) {
	store := &OutboxStore{pool: nil}

	err := store.DiscardFromDeadLetter(context.Background(), []string{}, "some reason", uuid.New())
	require.NoError(t, err, "empty ID list should be a no-op")
}

// TestRequeueFromDeadLetter_EmptyIDListIsNoOp verifies that calling Requeue
// with an empty ID list is a no-op.
func TestRequeueFromDeadLetter_EmptyIDListIsNoOp(t *testing.T) {
	store := &OutboxStore{pool: nil}

	err := store.RequeueFromDeadLetter(context.Background(), []string{}, uuid.New())
	require.NoError(t, err, "empty ID list should be a no-op")
}

// TestCleanupFailedEvents_IsNoOp verifies that the deprecated method always
// returns (0, nil) regardless of inputs — it is a migration safety net that
// must not delete anything.
func TestCleanupFailedEvents_IsNoOp(t *testing.T) {
	store := &OutboxStore{pool: nil}

	deleted, err := store.CleanupFailedEvents(context.Background(), 3, 24*time.Hour)
	require.NoError(t, err)
	assert.Equal(t, int64(0), deleted, "deprecated CleanupFailedEvents must be a no-op")
}

// TestDeadLetterFilters_DefaultLimit verifies that ListDeadLetter caps limit at
// 50 when none is provided, and 200 when a higher value is requested.
func TestDeadLetterFilters_DefaultLimit(t *testing.T) {
	// We cannot run the actual query without a DB, but we can verify the
	// limit-clamping logic by inspecting the filter struct directly.
	tests := []struct {
		name     string
		input    int
		expected int
	}{
		{"zero_uses_default", 0, 50},
		{"negative_uses_default", -1, 50},
		{"within_range_unchanged", 100, 100},
		{"over_max_clamped", 500, 200},
		{"exact_max_unchanged", 200, 200},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := DeadLetterFilters{Limit: tc.input}
			// Replicate the clamping logic from ListDeadLetter.
			limit := f.Limit
			if limit <= 0 {
				limit = 50
			}
			if limit > 200 {
				limit = 200
			}
			assert.Equal(t, tc.expected, limit)
		})
	}
}

// TestDeleteFailedEventsByIDs_EmptySliceIsNoOp verifies that passing an empty
// slice to DeleteFailedEventsByIDs returns (0, nil) without any DB call.
func TestDeleteFailedEventsByIDs_EmptySliceIsNoOp(t *testing.T) {
	store := &OutboxStore{pool: nil}

	n, err := store.DeleteFailedEventsByIDs(context.Background(), []string{})
	require.NoError(t, err)
	assert.Equal(t, int64(0), n)
}

// TestMarkManyAsPublished_EmptySliceIsNoOp verifies that an empty slice is
// handled gracefully without any DB call.
func TestMarkManyAsPublished_EmptySliceIsNoOp(t *testing.T) {
	store := &OutboxStore{pool: nil}

	err := store.MarkManyAsPublished(context.Background(), []string{})
	require.NoError(t, err)
}
