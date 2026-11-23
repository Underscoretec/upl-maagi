//go:build integration

// Outbox pgx-writer integration test (Track C invoice-convergence enabler).
//
// Proves the claim in docs/proposals/architecture/gorm-exit/sqlc-pgx-outbox-writer-scoping.md:
// a pgx unit-of-work (database.RunInTenantTx) can write a transactional-outbox
// event on its OWN pgx.Tx via outbox.SaveEventOnTx, atomically with its domain
// writes, and the existing GORM relay (OutboxStore.GetUnpublishedEvents) reads it
// back unchanged — i.e. pgx-written and GORM-written rows are interchangeable.
//
// Lives in sqlc_pilot to reuse SetupTestDatabase + NewPilotPgxPool + RunInTenantTx.
package sqlc_pilot

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

func TestPgxOutboxWriterIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	testDB, err := setupBarePilotDB(t, ctx)
	require.NoError(t, err, "failed to start test postgres container")
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB, err := testDB.DB.DB()
	require.NoError(t, err, "failed to get *sql.DB from gorm")

	// Mirror the outbox table (20251024000001_create_messaging_schema.sql shape;
	// event_outbox is platform infra with NO per-tenant RLS). gen_random_uuid()
	// is built-in on PG13+.
	setup := []string{
		`CREATE SCHEMA IF NOT EXISTS messaging`,
		`CREATE TABLE messaging.event_outbox (
		    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
		    tenant_id          uuid NOT NULL,
		    aggregate_type     varchar(255) NOT NULL,
		    aggregate_id       uuid NOT NULL,
		    event_type         varchar(255) NOT NULL,
		    event_version      int NOT NULL DEFAULT 1,
		    payload            jsonb NOT NULL,
		    metadata           jsonb DEFAULT '{}',
		    created_at         timestamp NOT NULL DEFAULT now(),
		    published_at       timestamp NULL,
		    published_attempts int NOT NULL DEFAULT 0,
		    last_error         text NULL,
		    status             varchar(32) NOT NULL DEFAULT 'pending',
		    dead_lettered_at   timestamp NULL,
		    discard_reason     text NULL,
		    discarded_by       uuid NULL,
		    discarded_at       timestamp NULL
		)`,
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.70q...): %v", stmt, err)
		}
	}

	// No execution role: event_outbox has no RLS, so run RunInTenantTx as the
	// pool's (superuser) login — SET LOCAL ROLE is skipped when the role is empty.
	// Restore the process-global so it can't leak into sibling package tests.
	prevRole := database.GetExecutionRole()
	database.SetExecutionRole("")
	defer database.SetExecutionRole(prevRole)

	pool, err := database.NewPilotPgxPool(ctx, testDB.DSN)
	require.NoError(t, err, "failed to open pilot pgx pool")
	defer pool.Close()

	// The existing GORM relay — proves the read side is driver-agnostic.
	store := outbox.NewOutboxStorePgx(pool)

	mkEvent := func(evtType string) domain.DomainEvent {
		return domain.NewBaseDomainEvent(evtType, domain.NewID(), "invoice", domain.NewID(), domain.MustParseID(tenantA))
	}

	// (1) Happy path: write on a pgx tx, read via the GORM relay.
	t.Run("pgx write is read back by the GORM relay", func(t *testing.T) {
		ev := mkEvent("invoice.created")
		require.NoError(t, database.RunInTenantTx(ctx, pool, tenantA, "agency_admin",
			func(ctx context.Context, tx pgx.Tx) error {
				return outbox.SaveEventOnTx(ctx, tx, ev)
			}))

		events, err := store.GetUnpublishedEvents(ctx, 10)
		require.NoError(t, err)
		require.Len(t, events, 1, "the pgx-written event must be visible to the GORM relay")
		require.Equal(t, "invoice.created", events[0].EventType)
		require.Equal(t, tenantA, events[0].TenantID)
		require.Equal(t, "invoice", events[0].AggregateType)
		require.Equal(t, "pending", events[0].Status)
		require.NotEmpty(t, events[0].Payload, "payload jsonb must round-trip")
	})

	// (2) Atomicity: an error after the write rolls the event back with the tx.
	t.Run("event rolls back with the tx (atomic)", func(t *testing.T) {
		boom := errors.New("boom")
		err := database.RunInTenantTx(ctx, pool, tenantA, "agency_admin",
			func(ctx context.Context, tx pgx.Tx) error {
				if err := outbox.SaveEventOnTx(ctx, tx, mkEvent("invoice.rolled_back")); err != nil {
					return err
				}
				return boom // force rollback
			})
		require.Error(t, err)

		events, err := store.GetUnpublishedEvents(ctx, 10)
		require.NoError(t, err)
		require.Len(t, events, 1, "the rolled-back event must NOT persist; still only the (1) event")
	})

	// (3) Multiple events in one tx (path #1 emits aggregate events + invoice.created).
	t.Run("multiple events in one tx all commit", func(t *testing.T) {
		require.NoError(t, database.RunInTenantTx(ctx, pool, tenantA, "agency_admin",
			func(ctx context.Context, tx pgx.Tx) error {
				if err := outbox.SaveEventOnTx(ctx, tx, mkEvent("invoice.updated")); err != nil {
					return err
				}
				return outbox.SaveEventOnTx(ctx, tx, mkEvent("invoice.finalized"))
			}))

		events, err := store.GetUnpublishedEvents(ctx, 10)
		require.NoError(t, err)
		require.Len(t, events, 3, "both new events plus the (1) event")
	})
}
