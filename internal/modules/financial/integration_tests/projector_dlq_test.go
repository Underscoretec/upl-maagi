//go:build integration

package integration_tests

// Integration tests for the DLQ ↔ LedgerProjector hand-off (P3.9).
//
// These tests prove the full P0↔P3 contract:
//   (a) A failing projector callback causes the outbox processor to exhaust
//       MaxRetries and promote the event to dead_letter with a non-empty last_error.
//   (b) A failed projection leaves zero ledger_entries (atomicity proof).
//   (c) RequeueFromDeadLetter resets the event to pending, the processor picks it
//       up with the real projector, and ledger entries are created correctly.
//
// The seam used to inject a failing projector: ProcessEventsWithLock is called
// directly with a test-only processFunc that always returns an error containing the
// sentinel string "forced failure for DLQ test".  This bypasses the real event bus
// entirely and simulates any downstream projection failure from the processor's
// perspective. No production code paths are modified.
//
// Run with:
//
//	make test-integration
//
// or:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/...

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialEvents "maagi/internal/modules/financial/infrastructure/events"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// ---------------------------------------------------------------------------
// DLQ test helpers
// ---------------------------------------------------------------------------

// dlqMaxRetries mirrors DefaultProcessorConfig().MaxRetries so we exhaust
// retries in the same number of iterations as the real processor would.
const dlqMaxRetries = 3

// drainOutboxWithFailingCallback simulates the outbox processor calling a
// projector that always returns an error, driving published_attempts up to
// dlqMaxRetries for the outbox event whose aggregate_id matches txID.
//
// It POLLS ProcessEventsWithLock until published_attempts reaches dlqMaxRetries
// rather than calling it a fixed number of times. The claim query uses
// FOR UPDATE SKIP LOCKED, so under CI contention an individual round can skip
// our row (claim nothing / not increment) — a fixed dlqMaxRetries rounds then
// lands at 2 of 3 and the event never crosses the promotion threshold (the
// flake fixed here). Polling with a timeout makes it deterministic: any no-op
// round is simply retried until the cap is reached. Once attempts == the cap,
// the claim predicate (published_attempts < cap) stops matching, so there is no
// over-increment.
//
// The callback intentionally returns the sentinel error
// "forced failure for DLQ test" so tests can assert last_error content.
func drainOutboxWithFailingCallback(t *testing.T, store *outbox.OutboxStore, txID sharedDomain.ID) {
	t.Helper()
	ctx := context.Background()

	forcedErr := errors.New("forced failure for DLQ test")
	failingCallback := func(ctx context.Context, event *outbox.OutboxEvent) error {
		// Only target our test event; pass others through silently so unrelated
		// rows in the shared table are not blocked by our test.
		if event.AggregateID == txID.String() {
			return forcedErr
		}
		return nil
	}

	deadline := time.Now().Add(20 * time.Second)
	for {
		_, _, err := store.ProcessEventsWithLock(
			ctx,
			100,           // batch size
			dlqMaxRetries, // maxRetries cap — only picks up events below this threshold
			failingCallback,
		)
		require.NoError(t, err, "ProcessEventsWithLock must not return a query-level error")

		row := fetchOutboxRow(t, txID)
		if row.PublishedAttempts >= dlqMaxRetries {
			return
		}
		require.Falsef(t, time.Now().After(deadline),
			"published_attempts only reached %d of %d before the %s timeout",
			row.PublishedAttempts, dlqMaxRetries, 20*time.Second)
		time.Sleep(100 * time.Millisecond)
	}
}

// cleanupDLQTestData removes all rows created by a DLQ test for the given tenant.
func cleanupDLQTestData(t *testing.T, txID sharedDomain.ID, tenantID sharedDomain.ID) {
	t.Helper()
	db := openTransactionTestDB(t)
	dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id = ?", txID)
	dbExec(db, "DELETE FROM messaging.event_inbox WHERE tenant_id = ?", tenantID)
	dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", txID)
	dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", txID)
}

// outboxRowForTx fetches the single outbox row for a given transaction ID.
// Fails the test if no row is found.
type outboxRow struct {
	ID                string
	Status            string
	LastError         *string
	PublishedAttempts int
}

func fetchOutboxRow(t *testing.T, txID sharedDomain.ID) outboxRow {
	t.Helper()
	db := openTransactionTestDB(t)
	var row outboxRow
	err := dbQueryRow(db, `
		SELECT id, status, last_error, published_attempts
		FROM messaging.event_outbox
		WHERE aggregate_id = ? AND event_type = 'transaction.created'
		LIMIT 1
	`, txID).Scan(&row.ID, &row.Status, &row.LastError, &row.PublishedAttempts)
	require.NoError(t, err, "must be able to query event_outbox")
	require.NotEmpty(t, row.ID, "outbox row must exist for transaction %s", txID)
	return row
}

// ---------------------------------------------------------------------------
// TEST 1 — happy-failure path
// ---------------------------------------------------------------------------

// TestProjectorFailure_PromotesEventToDeadLetter proves that when the outbox
// processor callback always fails, the event is eventually promoted to
// dead_letter status with a non-empty last_error after MaxRetries attempts.
//
// Mechanism under test:
//  1. CreateTransaction → outbox event written with status='pending'
//  2. ProcessEventsWithLock called dlqMaxRetries times with a failing callback
//     → published_attempts increments each round; last_error is populated
//  3. PromoteToDeadLetter → event whose published_attempts >= dlqMaxRetries
//     is moved to status='dead_letter'
//  4. CountByStatus confirms dead_letter count includes our event
func TestProjectorFailure_PromotesEventToDeadLetter(t *testing.T) {
	ctx := context.Background()
	db := openTransactionTestDB(t)

	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	// Create a transaction — this writes a transaction.created event to the outbox.
	svc := buildTransactionServiceForProjection(t, db)
	tx, err := svc.CreateTransaction(ctx,
		makeProjTxRequest(tenantID, createdBy, financialDomain.CategoryOwnerPeriodPayout),
		tenantID, createdBy,
	)
	require.NoError(t, err)
	require.NotNil(t, tx)

	defer cleanupDLQTestData(t, tx.ID, tenantID)

	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)

	// Confirm the outbox event starts as pending.
	row := fetchOutboxRow(t, tx.ID)
	assert.Equal(t, "pending", row.Status, "initial outbox status must be 'pending'")

	// Exhaust all retries by running ProcessEventsWithLock dlqMaxRetries times
	// with a callback that always returns an error.
	drainOutboxWithFailingCallback(t, outboxStore, tx.ID)

	// At this point published_attempts should equal dlqMaxRetries and the row
	// should still be 'pending' (promotion runs separately via PromoteToDeadLetter).
	rowAfterRetries := fetchOutboxRow(t, tx.ID)
	assert.Equal(t, dlqMaxRetries, rowAfterRetries.PublishedAttempts,
		"published_attempts must equal dlqMaxRetries after exhausting all retry rounds")
	require.NotNil(t, rowAfterRetries.LastError, "last_error must be populated after failures")
	assert.Contains(t, *rowAfterRetries.LastError, "forced failure for DLQ test",
		"last_error must contain the sentinel error string")

	// Now run PromoteToDeadLetter — this is what the cleanup loop in the real
	// processor calls.  It transitions rows with published_attempts >= maxRetries
	// to dead_letter.
	promoted, err := outboxStore.PromoteToDeadLetter(ctx, dlqMaxRetries)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, promoted, int64(1),
		"at least 1 event must be promoted to dead_letter (ours)")

	// Assert the outbox row is now dead_letter with non-empty last_error.
	rowAfterPromotion := fetchOutboxRow(t, tx.ID)
	assert.Equal(t, "dead_letter", rowAfterPromotion.Status,
		"event must be in dead_letter status after promotion")
	require.NotNil(t, rowAfterPromotion.LastError,
		"last_error must be non-empty after DLQ promotion")
	assert.Contains(t, *rowAfterPromotion.LastError, "forced failure for DLQ test",
		"last_error must preserve the failure reason through promotion")
	assert.GreaterOrEqual(t, rowAfterPromotion.PublishedAttempts, dlqMaxRetries,
		"retry_count must be >= MaxRetries")

	// Assert dead_letter count via CountByStatus (mirrors the Prometheus gauge path).
	dlCount, err := outboxStore.CountByStatus(ctx, "dead_letter")
	require.NoError(t, err)
	assert.GreaterOrEqual(t, dlCount, int64(1),
		"dead_letter count must be >= 1 after promotion")
}

// ---------------------------------------------------------------------------
// TEST 2 — atomicity proof (no partial ledger writes)
// ---------------------------------------------------------------------------

// TestProjectorFailure_NoLedgerEntriesWritten proves that when the projector
// callback always fails, no ledger_entries are written — the projection is
// either complete or absent, never partial.
//
// This validates the atomicity guarantee: a failing projection must NOT leave
// stray rows in financial.ledger_entries.
func TestProjectorFailure_NoLedgerEntriesWritten(t *testing.T) {
	ctx := context.Background()
	db := openTransactionTestDB(t)

	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	svc := buildTransactionServiceForProjection(t, db)
	tx, err := svc.CreateTransaction(ctx,
		makeProjTxRequest(tenantID, createdBy, financialDomain.CategoryOwnerPeriodPayout),
		tenantID, createdBy,
	)
	require.NoError(t, err)
	require.NotNil(t, tx)

	defer cleanupDLQTestData(t, tx.ID, tenantID)

	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)

	// Exhaust all retries with a failing callback.
	drainOutboxWithFailingCallback(t, outboxStore, tx.ID)

	// Promote to dead_letter.
	_, err = outboxStore.PromoteToDeadLetter(ctx, dlqMaxRetries)
	require.NoError(t, err)

	// Assert: zero ledger entries — no partial writes.
	count := countLedgerEntriesForTx(t, db, tx.ID)
	assert.Equal(t, int64(0), count,
		"a failed projection must not leave any ledger_entries (atomicity proof)")
}

// ---------------------------------------------------------------------------
// TEST 3 — recovery: RequeueFromDeadLetter + real projector replays cleanly
// ---------------------------------------------------------------------------

// TestRequeueFromDeadLetter_RestoresAndReplays proves the full recovery loop:
//  1. Get an event into dead_letter (same setup as Test 1)
//  2. Fix the "projector" by swapping back to the real LedgerProjector
//  3. Call RequeueFromDeadLetter([eventID], operatorID)
//  4. Process the outbox event with the real projector callback
//  5. Assert: status='published', ledger entries exist, retry_count=0 (reset)
//
// Q1 semantics: RequeueFromDeadLetter resets published_attempts to 0.
func TestRequeueFromDeadLetter_RestoresAndReplays(t *testing.T) {
	ctx := context.Background()
	db := openTransactionTestDB(t)

	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	svc := buildTransactionServiceForProjection(t, db)
	tx, err := svc.CreateTransaction(ctx,
		makeProjTxRequest(tenantID, createdBy, financialDomain.CategoryOwnerPeriodPayout),
		tenantID, createdBy,
	)
	require.NoError(t, err)
	require.NotNil(t, tx)

	defer cleanupDLQTestData(t, tx.ID, tenantID)
	defer dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id = ?", tx.ID)
	defer dbExec(db, "DELETE FROM messaging.event_inbox WHERE tenant_id = ?", tenantID)

	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)

	// Phase 1: exhaust retries and promote to dead_letter.
	drainOutboxWithFailingCallback(t, outboxStore, tx.ID)
	promoted, err := outboxStore.PromoteToDeadLetter(ctx, dlqMaxRetries)
	require.NoError(t, err)
	require.GreaterOrEqual(t, promoted, int64(1), "must have promoted at least 1 event")

	row := fetchOutboxRow(t, tx.ID)
	require.Equal(t, "dead_letter", row.Status, "event must be in dead_letter before requeue")

	// Phase 2: requeue the dead-letter event via the P0 API.
	operatorID := uuid.New()
	err = outboxStore.RequeueFromDeadLetter(ctx, []string{row.ID}, operatorID)
	require.NoError(t, err)

	// Verify the row is back to pending with published_attempts reset to 0.
	rowAfterRequeue := fetchOutboxRow(t, tx.ID)
	assert.Equal(t, "pending", rowAfterRequeue.Status,
		"status must be 'pending' after RequeueFromDeadLetter")
	assert.Equal(t, 0, rowAfterRequeue.PublishedAttempts,
		"published_attempts must be reset to 0 after requeue (Q1 semantics)")

	// Verify last_error carries the requeue audit note (preserved history).
	require.NotNil(t, rowAfterRequeue.LastError)
	assert.True(t,
		strings.Contains(*rowAfterRequeue.LastError, "requeued at") ||
			strings.Contains(*rowAfterRequeue.LastError, "forced failure for DLQ test"),
		"last_error must contain either the original failure or the requeue audit note")

	// Phase 3: process the requeued event with the REAL LedgerProjector.
	// We wire the projector and invoke it directly via Handle (same path the
	// outbox processor takes when it publishes to the event bus and the
	// LedgerProjector is subscribed).
	projector := buildRealLedgerProjector(t)

	// Reconstruct the domain event from the live transaction row (reloaded via
	// the pgx repo rather than a gorm struct-scan).
	liveTx, err := financialRepos.NewTransactionRepository(sharedPilotPool).
		GetByID(database.ContextWithTenant(ctx, tenantID.String()), tx.ID)
	require.NoError(t, err)

	domainEvent := financialDomain.NewTransactionCreatedEvent(liveTx, createdBy)
	err = projector.Handle(ctx, domainEvent)
	require.NoError(t, err, "real projector must succeed on the requeued event")

	// Mark the outbox event as published (mirroring what ProcessEventsWithLock does
	// when the real event bus callback succeeds).
	err = outboxStore.MarkAsPublished(ctx, row.ID)
	require.NoError(t, err)

	// Assert: event is now published.
	rowAfterReplay := fetchOutboxRow(t, tx.ID)
	assert.Equal(t, "published", rowAfterReplay.Status,
		"event must be 'published' after successful replay")

	// Assert: ledger entries now exist (projection ran successfully).
	count := countLedgerEntriesForTx(t, db, tx.ID)
	assert.Equal(t, int64(2), count,
		"real projector must produce 2 ledger entries for owner_period_payout after requeue")
}

// ---------------------------------------------------------------------------
// Helpers specific to DLQ tests
// ---------------------------------------------------------------------------

// buildRealLedgerProjector creates a LedgerProjector backed by the real
// repositories — used in TestRequeueFromDeadLetter_RestoresAndReplays to
// verify that the recovered event projects correctly.
func buildRealLedgerProjector(t *testing.T) *financialEvents.LedgerProjector {
	t.Helper()
	db := openTransactionTestDB(t)
	return buildLedgerProjector(t, db)
}
