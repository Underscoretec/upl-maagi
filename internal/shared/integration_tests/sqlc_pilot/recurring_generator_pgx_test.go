//go:build integration

// RecurringInvoiceGenerator pgx write-path test (Track C — GORM-exit, sweeper).
//
// The rolling-sweep soak can't be driven on demand (it only bills due periods),
// so this exercises the generator's pgx path directly: Generate on the pgx write
// path issues a recurring invoice on ONE RunInTenantTx (probe + number + insert),
// and a second identical Generate is an idempotent skip (the RecurringInvoiceExistsOnTx
// probe), returning (nil, nil) with no duplicate row.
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

// noopTransactor satisfies the generator's Transactor port; unused on the pgx
// path (generateOnPgx opens its own RunInTenantTx), so it just runs fn.
type noopTransactor struct{}

func (noopTransactor) RunInTransaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func TestRecurringGeneratorPgxIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	ctx := context.Background()
	testDB, err := setupPilotDB(t, ctx)
	require.NoError(t, err)
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB, err := testDB.DB.DB()
	require.NoError(t, err)

	// Drop FK constraints (fixture uses synthetic client/created_by/lease ids;
	// we assert write behaviour, not referential integrity). Keep the unique
	// index — the probe should prevent a duplicate before it is ever hit.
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
		fservices.RecurringInvoiceStore
		fservices.RecurringInvoicePgxWriter
	})
	require.True(t, ok, "InvoiceRepository must satisfy RecurringInvoiceStore + RecurringInvoicePgxWriter")

	// Numberer: only ResolveClientCode (UUID fallback, no resolver) + NextOnTx
	// (its own pgx repo) are exercised on the pgx path, so nil repo/gen are fine.
	numberer := fservices.NewInvoiceNumberer()

	gen := fservices.NewRecurringInvoiceGenerator(concreteRepo).
		WithNumberer(numberer).
		WithSQLCPilot(database.NewPgxTxManager(pool), concreteRepo)

	require.True(t, gen.UsesPgxWritePath(), "pilot + numberer wired ⇒ pgx path active")

	tenantID := sharedDomain.MustParseID(tenantA)
	in := fservices.GenerateRecurringInvoiceInput{
		TenantID:       tenantID,
		By:             sharedDomain.MustParseID(actor),
		LeaseID:        sharedDomain.NewID(),
		ClientID:       sharedDomain.NewID(),
		ClientName:     "Recurring Client",
		Currency:       "XOF",
		MonthlyRent:    sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		MonthsInPeriod: 1,
		PeriodStart:    time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
		PeriodEnd:      time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC),
		DueDate:        time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
	}

	// (1) First Generate issues the invoice on the pgx path.
	inv, err := gen.Generate(ctx, in)
	require.NoError(t, err)
	require.NotNil(t, inv, "first Generate must issue an invoice")
	require.NotEmpty(t, inv.InvoiceNumber)
	require.NotContains(t, inv.InvoiceNumber, "_", "must be a tenant-scheme number, not the INV_<ts>_<hex> placeholder")

	var count int
	require.NoError(t, adminDB.QueryRowContext(ctx,
		`SELECT count(*) FROM financial.invoices WHERE lease_id=$1 AND billing_role='recurring' AND period_start=$2`,
		in.LeaseID.String(), in.PeriodStart).Scan(&count))
	require.Equal(t, 1, count, "exactly one recurring invoice persisted via pgx")

	// A recurring invoice carries a single rent line (composition coverage
	// migrated from the retired GORM-path financial integration test).
	var items int
	require.NoError(t, adminDB.QueryRowContext(ctx,
		`SELECT count(*) FROM financial.invoice_items WHERE invoice_id=$1`, inv.ID.String()).Scan(&items))
	require.Equal(t, 1, items, "recurring invoice carries a single rent line")

	// (2) Second identical Generate is an idempotent skip (probe short-circuits).
	inv2, err := gen.Generate(ctx, in)
	require.NoError(t, err)
	require.Nil(t, inv2, "duplicate period must be an idempotent skip (nil, nil)")

	require.NoError(t, adminDB.QueryRowContext(ctx,
		`SELECT count(*) FROM financial.invoices WHERE lease_id=$1 AND billing_role='recurring' AND period_start=$2`,
		in.LeaseID.String(), in.PeriodStart).Scan(&count))
	require.Equal(t, 1, count, "no duplicate invoice after the idempotent skip")
}

type fixedWithholding struct{ lines []fservices.RentWithholdingLine }

func (f fixedWithholding) RentWithholdingLines(context.Context, sharedDomain.ID, sharedDomain.ID, time.Time) ([]fservices.RentWithholdingLine, error) {
	return f.lines, nil
}

// TestRecurringGeneratorPgx_RentWithholdingIntegration: a rent invoice for a renter who withholds stores
// the negative rent_withholding line next to the rent and a total net of it (property tax redesign §6.2).
func TestRecurringGeneratorPgx_RentWithholdingIntegration(t *testing.T) {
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

	concreteRepo := frepos.NewInvoiceRepository(nil).(interface {
		fservices.RecurringInvoiceStore
		fservices.RecurringInvoicePgxWriter
	})
	gen := fservices.NewRecurringInvoiceGenerator(concreteRepo).
		WithNumberer(fservices.NewInvoiceNumberer()).
		WithSQLCPilot(database.NewPgxTxManager(pool), concreteRepo).
		WithRentWithholding(fixedWithholding{lines: []fservices.RentWithholdingLine{{RateBps: 1500, ShareBps: 10000, Description: "Acompte IRL retenu à la source (15 %)"}}})

	in := fservices.GenerateRecurringInvoiceInput{
		TenantID: sharedDomain.MustParseID(tenantA), By: sharedDomain.MustParseID(actor),
		LeaseID: sharedDomain.NewID(), ClientID: sharedDomain.NewID(), ClientName: "Acme SARL", Currency: "XOF",
		MonthlyRent: sharedDomain.Money{Amount: 500000, Currency: "XOF"}, MonthsInPeriod: 1,
		PeriodStart: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC), PeriodEnd: time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC),
		DueDate: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
	}
	inv, err := gen.Generate(ctx, in)
	require.NoError(t, err)
	require.NotNil(t, inv)

	var total int64
	require.NoError(t, adminDB.QueryRowContext(ctx,
		`SELECT (total_amount_json->>'amount')::bigint FROM financial.invoices WHERE id=$1`, inv.ID.String()).Scan(&total))
	require.Equal(t, int64(425000), total, "the renter owes the rent net of the withholding")

	var kind string
	var rate int
	var line int64
	require.NoError(t, adminDB.QueryRowContext(ctx,
		`SELECT kind, rate_bp, (total_price->>'amount')::bigint FROM financial.invoice_items WHERE invoice_id=$1 AND code='rent_withholding'`,
		inv.ID.String()).Scan(&kind, &rate, &line))
	require.Equal(t, "rent_withholding", kind)
	require.Equal(t, 1500, rate)
	require.Equal(t, int64(-75000), line, "the withholding line is stored negative")
}
