//go:build integration

// FirstInvoiceGenerator pgx write-path test (Track C — GORM-exit).
// Mirrors the recurring-generator test: Generate on the pgx path issues the
// activation (first) invoice on one RunInTenantTx (probe + number + insert), and
// a second identical Generate is an idempotent skip via FirstInvoiceExistsOnTx.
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
)

func TestFirstInvoiceGeneratorPgxIntegration(t *testing.T) {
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

	concreteRepo, ok := frepos.NewInvoiceRepository(nil).(interface {
		fservices.FirstInvoiceStore
		fservices.FirstInvoicePgxWriter
	})
	require.True(t, ok, "InvoiceRepository must satisfy FirstInvoiceStore + FirstInvoicePgxWriter")

	numberer := fservices.NewInvoiceNumberer()
	gen := fservices.NewFirstInvoiceGenerator(concreteRepo).
		WithNumberer(numberer).
		WithSQLCPilot(database.NewPgxTxManager(pool), concreteRepo)
	require.True(t, gen.UsesPgxWritePath())

	in := fservices.GenerateFirstInvoiceInput{
		TenantID:      sharedDomain.MustParseID(tenantA),
		By:            sharedDomain.MustParseID(actor),
		LeaseID:       sharedDomain.NewID(),
		ClientID:      sharedDomain.NewID(),
		ClientName:    "First Invoice Client",
		Currency:      "XOF",
		MonthlyRent:   sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		DepositMonths: 1,
		PrepaidMonths: 1,
		PeriodStart:   time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
		DueDate:       time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
	}

	inv, err := gen.Generate(ctx, in)
	require.NoError(t, err)
	require.NotNil(t, inv, "first Generate must issue the activation invoice")
	require.NotContains(t, inv.InvoiceNumber, "_", "must be a scheme number, not the placeholder")

	var count int
	require.NoError(t, adminDB.QueryRowContext(ctx,
		`SELECT count(*) FROM financial.invoices WHERE lease_id=$1 AND billing_role='first' AND period_start=$2`,
		in.LeaseID.String(), in.PeriodStart).Scan(&count))
	require.Equal(t, 1, count, "exactly one first invoice persisted via pgx")

	inv2, err := gen.Generate(ctx, in)
	require.NoError(t, err)
	require.Nil(t, inv2, "duplicate must be an idempotent skip")

	require.NoError(t, adminDB.QueryRowContext(ctx,
		`SELECT count(*) FROM financial.invoices WHERE lease_id=$1 AND billing_role='first' AND period_start=$2`,
		in.LeaseID.String(), in.PeriodStart).Scan(&count))
	require.Equal(t, 1, count, "no duplicate after the idempotent skip")
}
