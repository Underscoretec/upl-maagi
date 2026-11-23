//go:build integration

package outbox

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" sql driver
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests validate the pgx backend (NewOutboxStorePgx) of OutboxStore — the
// path production uses after retiring the GORM SuperDB handle (#412). The GORM
// handle and the pgx pool point at the SAME fresh clone: rows are seeded via GORM
// (insertIntegrationEvent) and read/written via the pgx store under test, so the
// two backends are proven row-compatible. Each clone starts with an empty
// messaging.event_outbox, so counts are exact. The GORM handle is opened over the
// clone DSN (the testbed itself is GORM-free; the seed/assert helpers in this
// package still use GORM's ORM for convenience).
func openPgxStoreAndDB(t *testing.T) (*OutboxStore, *sql.DB) {
	t.Helper()
	clone := testbed.CloneMigrated(t)
	gdb, err := sql.Open("pgx", clone.DSN)
	require.NoError(t, err, "open *sql.DB over clone DSN")
	t.Cleanup(func() { _ = gdb.Close() })
	// The migrated template may carry seed-in-migrations outbox rows; clear them so
	// this test's rows are the only ones (exact counts + no LIMIT contention).
	require.NoError(t, dbExec(gdb, "DELETE FROM messaging.event_outbox"), "clear seeded outbox events")
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err, "build pgx pool from clone DSN")
	t.Cleanup(pool.Close)
	return NewOutboxStorePgx(pool), gdb
}

func containsOutboxID(events []*OutboxEvent, id string) bool {
	for _, e := range events {
		if e.ID == id {
			return true
		}
	}
	return false
}

func TestPgxBackend_PublisherLifecycle(t *testing.T) {
	store, db := openPgxStoreAndDB(t)
	ctx := context.Background()
	now := time.Now()

	pendingID := insertIntegrationEvent(t, db, "pending", 0, nil, nil)
	insertIntegrationEvent(t, db, "published", 0, &now, nil) // must be skipped

	// GetUnpublishedEvents returns the pending row, not the published one.
	evs, err := store.GetUnpublishedEvents(ctx, 50)
	require.NoError(t, err)
	assert.True(t, containsOutboxID(evs, pendingID), "pending event must be returned")

	// Row parity: the pgx-read row has the expected shape.
	var got *OutboxEvent
	for _, e := range evs {
		if e.ID == pendingID {
			got = e
		}
	}
	require.NotNil(t, got)
	assert.Equal(t, "test.aggregate", got.AggregateType)
	assert.Equal(t, "pending", got.Status)
	assert.Nil(t, got.PublishedAt)

	// MarkAsPublished removes it from the unpublished set.
	require.NoError(t, store.MarkAsPublished(ctx, pendingID))
	evs2, err := store.GetUnpublishedEvents(ctx, 50)
	require.NoError(t, err)
	assert.False(t, containsOutboxID(evs2, pendingID), "published event must not be returned")

	// MarkAsPublished on a missing id errors.
	assert.Error(t, store.MarkAsPublished(ctx, uuid.NewString()))

	// CountByStatus / CountUnpublished.
	pubCount, err := store.CountByStatus(ctx, "published")
	require.NoError(t, err)
	assert.GreaterOrEqual(t, pubCount, int64(2))
	unpub, err := store.CountUnpublished(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(0), unpub)
}

func TestPgxBackend_ProcessEventsWithLock(t *testing.T) {
	store, db := openPgxStoreAndDB(t)
	ctx := context.Background()

	okID := insertIntegrationEvent(t, db, "pending", 0, nil, nil)
	failID := insertIntegrationEvent(t, db, "pending", 0, nil, nil)

	processed, failed, err := store.ProcessEventsWithLock(ctx, 50, 3, func(_ context.Context, e *OutboxEvent) error {
		if e.ID == failID {
			return assert.AnError
		}
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, 1, processed)
	assert.Equal(t, 1, failed)

	// okID published; failID still pending with attempts incremented.
	unpub, err := store.GetUnpublishedEvents(ctx, 50)
	require.NoError(t, err)
	assert.False(t, containsOutboxID(unpub, okID), "successfully processed event is published")
	assert.True(t, containsOutboxID(unpub, failID), "failed event stays pending for retry")
}

func TestPgxBackend_DeadLetterLifecycle(t *testing.T) {
	store, db := openPgxStoreAndDB(t)
	ctx := context.Background()

	exhaustedID := insertIntegrationEvent(t, db, "pending", 5, nil, nil)
	insertIntegrationEvent(t, db, "pending", 0, nil, nil) // below threshold, must NOT promote

	// Promote retry-exhausted pending rows.
	promoted, err := store.PromoteToDeadLetter(ctx, 3)
	require.NoError(t, err)
	assert.Equal(t, int64(1), promoted)

	// List / Count / Get.
	dl, err := store.ListDeadLetter(ctx, DeadLetterFilters{})
	require.NoError(t, err)
	assert.True(t, containsOutboxID(dl, exhaustedID))
	cnt, err := store.CountDeadLetter(ctx, DeadLetterFilters{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), cnt)
	one, err := store.GetDeadLetterEvent(ctx, exhaustedID)
	require.NoError(t, err)
	assert.Equal(t, exhaustedID, one.ID)

	// Filtered list by event_type.
	et := "test.event"
	filtered, err := store.ListDeadLetter(ctx, DeadLetterFilters{EventType: &et})
	require.NoError(t, err)
	assert.True(t, containsOutboxID(filtered, exhaustedID))

	// Requeue → back to pending, attempts reset.
	require.NoError(t, store.RequeueFromDeadLetter(ctx, []string{exhaustedID}, uuid.New()))
	unpub, err := store.GetUnpublishedEvents(ctx, 50)
	require.NoError(t, err)
	assert.True(t, containsOutboxID(unpub, exhaustedID), "requeued event is pending again")

	// Discard a dead-letter row.
	discardID := insertIntegrationEvent(t, db, "dead_letter", 3, nil, ptrTime(time.Now()))
	require.NoError(t, store.DiscardFromDeadLetter(ctx, []string{discardID}, "ops discard", uuid.New()))
	discarded, err := store.CountByStatus(ctx, "discarded")
	require.NoError(t, err)
	assert.Equal(t, int64(1), discarded)

	// Discard requires a reason.
	assert.Error(t, store.DiscardFromDeadLetter(ctx, []string{discardID}, "", uuid.New()))

	// GetDeadLetterEvent on a missing id → not_found domain error.
	_, err = store.GetDeadLetterEvent(ctx, uuid.NewString())
	assert.Error(t, err)
}

func ptrTime(t time.Time) *time.Time { return &t }
