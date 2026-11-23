//go:build integration

// OpeningBalanceGenerator pgx write-path test (Track C — GORM-exit).
// Mirrors the first-invoice generator test: Seed on the pgx path issues the
// carried-arrears (opening_balance) invoice on one RunInTenantTx (probe + number
// + insert + invoice.created), and a second identical Seed is an idempotent skip
// via OpeningBalanceExistsOnTx.
package sqlc_pilot

import (
	"context"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	fservices "maagi/internal/modules/financial/application/services"
	frepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

func TestOpeningBalanceGeneratorPgxIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	ctx := context.Background()
	testDB, err := setupPilotDB(t, ctx)
	require.NoError(t, err)
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB, err := testDB.DB.DB()
	require.NoError(t, err)

	_, err = adminDB.ExecContext(ctx, `DO $$ DECLARE r record; BEGIN
	  FOR r IN SELECT conname, conrelid::regclass::text AS tbl FROM pg_constraint
	    WHERE contype = 'f' AND conrelid IN ('financial.invoices'::regclass, 'financial.invoice_items'::regclass)
	  LOOP EXECUTE 'ALTER TABLE ' || r.tbl || ' DROP CONSTRAINT ' || quote_ident(r.conname); END LOOP;
	END $$;`)
	require.NoError(t, err)

	prevRole := database.GetExecutionRole()
	database.SetExecutionRole("")
	defer database.SetExecutionRole(prevRole)

	pool, err := database.NewPilotPgxPool(ctx, testDB.DSN)
	require.NoError(t, err)
	defer pool.Close()

	concreteRepo, ok := frepos.NewInvoiceRepository(pool).(fservices.OpeningBalanceWriter)
	require.True(t, ok, "InvoiceRepository must satisfy OpeningBalanceWriter")

	numberer := fservices.NewInvoiceNumberer()
	gen := fservices.NewOpeningBalanceGenerator(database.NewPgxTxManager(pool), concreteRepo).
		WithNumberer(numberer).
		WithOutbox(outbox.NewOutboxStorePgx(pool))

	in := fservices.SeedOpeningBalanceInput{
		TenantID:   sharedDomain.MustParseID(tenantA),
		By:         sharedDomain.MustParseID(actor),
		LeaseID:    sharedDomain.NewID(),
		ClientID:   sharedDomain.NewID(),
		ClientName: "Opening Balance Client",
		LeaseType:  "residential",
		Amount:     sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		AsOf:       time.Date(2026, 8, 18, 0, 0, 0, 0, time.UTC),
	}

	inv, err := gen.Seed(ctx, in)
	require.NoError(t, err)
	require.NotNil(t, inv, "first Seed must issue the opening-balance invoice")
	require.NotContains(t, inv.InvoiceNumber, "_", "must be a scheme number, not the placeholder")

	var count int
	require.NoError(t, adminDB.QueryRowContext(ctx,
		`SELECT count(*) FROM financial.invoices WHERE lease_id=$1 AND billing_role='opening_balance'`,
		in.LeaseID.String()).Scan(&count))
	require.Equal(t, 1, count, "exactly one opening-balance invoice persisted via pgx")

	// invoice.created emitted in the same tx (the renter-AR charge subscribes to it).
	var outboxCount int
	require.NoError(t, adminDB.QueryRowContext(ctx,
		`SELECT count(*) FROM messaging.event_outbox WHERE aggregate_id=$1 AND event_type='invoice.created'`,
		inv.ID.String()).Scan(&outboxCount))
	require.Equal(t, 1, outboxCount, "invoice.created emitted in the same tx as the invoice")

	inv2, err := gen.Seed(ctx, in)
	require.NoError(t, err)
	require.Nil(t, inv2, "duplicate must be an idempotent skip")

	require.NoError(t, adminDB.QueryRowContext(ctx,
		`SELECT count(*) FROM financial.invoices WHERE lease_id=$1 AND billing_role='opening_balance'`,
		in.LeaseID.String()).Scan(&count))
	require.Equal(t, 1, count, "no duplicate after the idempotent skip")
}
