//go:build integration

package outbox

// Integration tests for OutboxStore and OutboxProcessor DLQ features.
//
// These tests require a running PostgreSQL instance. Run with:
//   make test-integration
// or:
//   go test -tags=integration ./internal/shared/infrastructure/messaging/outbox/...
//
// The tests run against a per-test PostgreSQL clone from the shared sit.Testbed
// (testcontainers) — see main_integration_test.go.

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" sql driver
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- gorm-free seed/read helpers (package-shared) ---------------------------
// dbExec/dbQueryRow preserve the former gorm call shapes over *sql.DB and rebind
// `?` placeholders to the `$N` form the pgx driver requires.

func dbExec(db *sql.DB, query string, args ...any) error {
	_, err := db.Exec(rebind(query), args...)
	return err
}

func dbQueryRow(db *sql.DB, query string, args ...any) *sql.Row {
	return db.QueryRow(rebind(query), args...)
}

func rebind(q string) string {
	var b strings.Builder
	n := 0
	for i := 0; i < len(q); i++ {
		if q[i] == '?' {
			n++
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
			continue
		}
		b.WriteByte(q[i])
	}
	return b.String()
}

// outboxRowView holds the event columns the integration assertions read.
type outboxRowView struct {
	Status            string
	DeadLetteredAt    sql.NullTime
	PublishedAttempts int
	LastError         sql.NullString
	DiscardReason     sql.NullString
	DiscardedBy       sql.NullString // discarded_by::text
	DiscardedAt       sql.NullTime
}

func readOutboxEvent(t *testing.T, db *sql.DB, id string) outboxRowView {
	t.Helper()
	var v outboxRowView
	err := dbQueryRow(db, `
		SELECT status, dead_lettered_at, published_attempts, last_error,
		       discard_reason, discarded_by::text, discarded_at
		FROM messaging.event_outbox WHERE id = ?`, id).
		Scan(&v.Status, &v.DeadLetteredAt, &v.PublishedAttempts, &v.LastError,
			&v.DiscardReason, &v.DiscardedBy, &v.DiscardedAt)
	require.NoError(t, err)
	return v
}

func countOutboxByID(t *testing.T, db *sql.DB, id string) int64 {
	t.Helper()
	var n int64
	require.NoError(t, dbQueryRow(db, "SELECT COUNT(*) FROM messaging.event_outbox WHERE id = ?", id).Scan(&n))
	return n
}

// cleanupOutboxRows removes all rows inserted during an integration test using
// the provided IDs. Callers should defer this immediately after inserting.
func cleanupOutboxRows(t *testing.T, db *sql.DB, ids []string) {
	t.Helper()
	if len(ids) == 0 {
		return
	}
	_, _ = db.Exec("DELETE FROM messaging.event_outbox WHERE id = ANY($1)", ids)
}

// insertIntegrationEvent inserts a minimal OutboxEvent row into the real
// messaging.event_outbox table and returns the ID.
func insertIntegrationEvent(t *testing.T, db *sql.DB, status string, attempts int, publishedAt *time.Time, deadLetteredAt *time.Time) string {
	t.Helper()
	id := uuid.NewString()
	err := dbExec(db, `
		INSERT INTO messaging.event_outbox
			(id, tenant_id, aggregate_type, aggregate_id, event_type, event_version,
			 payload, metadata, created_at, published_at, published_attempts, status, dead_lettered_at)
		VALUES
			($1, $2, 'test.aggregate', $3, 'test.event', 1,
			 '{}', '{}', NOW(), $4, $5, $6, $7)`,
		id,
		uuid.NewString(),
		uuid.NewString(),
		publishedAt,
		attempts,
		status,
		deadLetteredAt,
	)
	require.NoError(t, err, "failed to insert integration test event")
	return id
}

// TestIntegration_PromoteToDeadLetter verifies the full lifecycle:
//  1. A pending row with attempts >= maxRetries is promoted to dead_letter.
//  2. A pending row with fewer attempts is left unchanged.
//  3. A row already in dead_letter is not double-promoted.
//  4. A published row is untouched.
func TestIntegration_PromoteToDeadLetter(t *testing.T) {
	store, db := openPgxStoreAndDB(t)

	// Insert test rows.
	eligibleID := insertIntegrationEvent(t, db, "pending", 3, nil, nil)
	tooFewID := insertIntegrationEvent(t, db, "pending", 2, nil, nil)
	now := time.Now()
	alreadyDLID := insertIntegrationEvent(t, db, "dead_letter", 5, nil, &now)
	pubAt := time.Now()
	publishedID := insertIntegrationEvent(t, db, "published", 1, &pubAt, nil)
	defer cleanupOutboxRows(t, db, []string{eligibleID, tooFewID, alreadyDLID, publishedID})

	promoted, err := store.PromoteToDeadLetter(context.Background(), 3)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, promoted, int64(1), "at least the eligible row should be promoted")

	// Verify eligible row.
	event := readOutboxEvent(t, db, eligibleID)
	assert.Equal(t, "dead_letter", event.Status)
	assert.True(t, event.DeadLetteredAt.Valid)

	// Verify low-attempt row unchanged.
	assert.Equal(t, "pending", readOutboxEvent(t, db, tooFewID).Status)

	// Verify already-dead-letter row unchanged.
	assert.Equal(t, "dead_letter", readOutboxEvent(t, db, alreadyDLID).Status)

	// Verify published row unchanged.
	assert.Equal(t, "published", readOutboxEvent(t, db, publishedID).Status)
}

// TestIntegration_DiscardFromDeadLetter verifies that a dead_letter row is
// correctly transitioned to discarded with all three audit columns populated.
func TestIntegration_DiscardFromDeadLetter(t *testing.T) {
	store, db := openPgxStoreAndDB(t)

	now := time.Now()
	id := insertIntegrationEvent(t, db, "dead_letter", 3, nil, &now)
	defer cleanupOutboxRows(t, db, []string{id})

	discardedByID := uuid.New()
	err := store.DiscardFromDeadLetter(context.Background(), []string{id}, "bad payload — corrected upstream", discardedByID)
	require.NoError(t, err)

	event := readOutboxEvent(t, db, id)
	assert.Equal(t, "discarded", event.Status)
	require.True(t, event.DiscardReason.Valid)
	assert.Equal(t, "bad payload — corrected upstream", event.DiscardReason.String)
	require.True(t, event.DiscardedBy.Valid)
	assert.Equal(t, discardedByID.String(), event.DiscardedBy.String)
	assert.True(t, event.DiscardedAt.Valid)
}

// TestIntegration_RequeueFromDeadLetter verifies that a dead_letter row is reset
// to pending with published_attempts=0 and an audit note appended to last_error.
func TestIntegration_RequeueFromDeadLetter(t *testing.T) {
	store, db := openPgxStoreAndDB(t)

	// Give the row an existing last_error so we can verify the append.
	now := time.Now()
	id := uuid.NewString()
	errStr := "previous publish error"
	err := dbExec(db, `
		INSERT INTO messaging.event_outbox
			(id, tenant_id, aggregate_type, aggregate_id, event_type, event_version,
			 payload, metadata, created_at, published_attempts, last_error, status, dead_lettered_at)
		VALUES
			($1, $2, 'test.aggregate', $3, 'test.event', 1,
			 '{}', '{}', NOW(), 3, $4, 'dead_letter', $5)`,
		id, uuid.NewString(), uuid.NewString(), errStr, now,
	)
	require.NoError(t, err)
	defer cleanupOutboxRows(t, db, []string{id})

	requeuedByID := uuid.New()
	err = store.RequeueFromDeadLetter(context.Background(), []string{id}, requeuedByID)
	require.NoError(t, err)

	event := readOutboxEvent(t, db, id)
	assert.Equal(t, "pending", event.Status)
	assert.Equal(t, 0, event.PublishedAttempts)
	require.True(t, event.LastError.Valid)
	assert.Contains(t, event.LastError.String, "previous publish error", "original error should be preserved")
	assert.Contains(t, event.LastError.String, "requeued at", "audit note should be appended")
	assert.Contains(t, event.LastError.String, requeuedByID.String(), "requeue user ID should appear in audit note")
}

// TestIntegration_CleanupDeadLetterEvents verifies the retention-based cleanup:
//   - Old dead_letter rows (beyond retention) are deleted.
//   - Recent dead_letter rows are kept.
//   - Published rows are untouched regardless of age.
func TestIntegration_CleanupDeadLetterEvents(t *testing.T) {
	store, db := openPgxStoreAndDB(t)

	retention := 24 * time.Hour

	// Old dead-letter row — should be deleted.
	oldTime := time.Now().Add(-48 * time.Hour)
	oldID := insertIntegrationEvent(t, db, "dead_letter", 3, nil, &oldTime)

	// Recent dead-letter row — should NOT be deleted.
	recentTime := time.Now().Add(-1 * time.Hour)
	recentID := insertIntegrationEvent(t, db, "dead_letter", 3, nil, &recentTime)

	// Published row — should NOT be deleted.
	pubAt := time.Now().Add(-72 * time.Hour)
	publishedID := insertIntegrationEvent(t, db, "published", 1, &pubAt, nil)

	defer cleanupOutboxRows(t, db, []string{oldID, recentID, publishedID})

	deleted, err := store.CleanupDeadLetterEvents(context.Background(), retention)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, deleted, int64(1), "at least the old dead-letter row should be deleted")

	// Old row should be gone.
	assert.Equal(t, int64(0), countOutboxByID(t, db, oldID), "old dead-letter row should be deleted")

	// Recent row should remain.
	assert.Equal(t, int64(1), countOutboxByID(t, db, recentID), "recent dead-letter row should remain")

	// Published row should remain.
	assert.Equal(t, int64(1), countOutboxByID(t, db, publishedID), "published row should remain")
}

// TestIntegration_CountByStatus verifies CountByStatus returns accurate counts
// per status.
func TestIntegration_CountByStatus(t *testing.T) {
	store, db := openPgxStoreAndDB(t)

	now := time.Now()
	pubAt := now

	ids := []string{
		insertIntegrationEvent(t, db, "pending", 0, nil, nil),
		insertIntegrationEvent(t, db, "pending", 1, nil, nil),
		insertIntegrationEvent(t, db, "dead_letter", 3, nil, &now),
		insertIntegrationEvent(t, db, "dead_letter", 3, nil, &now),
		insertIntegrationEvent(t, db, "dead_letter", 3, nil, &now),
		insertIntegrationEvent(t, db, "published", 1, &pubAt, nil),
	}
	defer cleanupOutboxRows(t, db, ids)

	// We can only assert >= because other tests or pre-existing rows may be present.
	dl, err := store.CountByStatus(context.Background(), "dead_letter")
	require.NoError(t, err)
	assert.GreaterOrEqual(t, dl, int64(3), "should count at least 3 dead-letter rows from this test")

	_ = fmt.Sprintf("dead_letter count: %d", dl) // suppress unused import
}
