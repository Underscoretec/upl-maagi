//go:build integration

// LegacyInvoiceImportService pgx write-path test (Track C — GORM-exit, last
// writer). UpsertLegacyInvoice on the pgx path issues the imported invoice on
// one RunInTenantTx (regenerate-mode numbering + insert + invoice.created), and
// a second upsert with the same legacy id is an idempotent AlreadyPresent hit
// via FindByExternalID (fully pgx since Phase B, Bundle 4 — InvoiceRepository
// is off GORM entirely, so this needs a real pool, not nil).
package sqlc_pilot

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	fservices "maagi/internal/modules/financial/application/services"
	fdomain "maagi/internal/modules/financial/domain"
	frepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

func TestLegacyInvoiceImportPgxIntegration(t *testing.T) {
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

	concreteRepo, ok := frepos.NewInvoiceRepository(pool).(interface {
		fservices.LegacyInvoiceStore
		fservices.LegacyInvoicePgxWriter
	})
	require.True(t, ok, "InvoiceRepository must satisfy LegacyInvoiceStore + LegacyInvoicePgxWriter")

	numberer := fservices.NewInvoiceNumberer()
	writer := fservices.NewLegacyInvoiceImportService(concreteRepo).
		WithSQLCPilot(database.NewPgxTxManager(pool), concreteRepo, numberer)
	require.True(t, writer.UsesPgxWritePath())

	leaseID := sharedDomain.NewID()
	periodStart := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	periodEnd := time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC)
	spec := fservices.LegacyInvoiceSpec{
		TenantID:    sharedDomain.MustParseID(tenantA),
		By:          sharedDomain.MustParseID(actor),
		ClientID:    sharedDomain.NewID(),
		ClientName:  "Legacy Import Client",
		ClientEmail: "legacy@example.com",
		LegacyID:    "LEG-0001",
		Type:        fdomain.InvoiceTypeRental,
		BillingRole: fdomain.BillingRoleRecurring,
		Currency:    "XOF",
		LeaseID:     &leaseID,
		IssueDate:   periodStart,
		DueDate:     periodStart,
		PeriodStart: &periodStart,
		PeriodEnd:   &periodEnd,
		Lines: []fservices.LegacyInvoiceLine{{
			Code: "rent", Description: "Rent", Quantity: 1,
			UnitPrice: sharedDomain.Money{Amount: 150000, Currency: "XOF"}, TaxRate: 0,
		}},
	}
	// Default IDMode is regenerate → a scheme number is allocated in-tx.
	opts := fservices.UpsertOptions{IDMode: fservices.LegacyIDRegenerate, OnCollision: fservices.CollisionError}

	res, err := writer.UpsertLegacyInvoice(ctx, spec, opts)
	require.NoError(t, err)
	require.NotNil(t, res.Invoice, "first upsert must create the imported invoice")
	require.False(t, res.AlreadyPresent, "first upsert is not a duplicate")
	require.Equal(t, "LEG-0001", res.Invoice.ExternalID, "legacy id retained as external_id")
	require.NotContains(t, res.Invoice.InvoiceNumber, "_", "regenerate mode must assign a scheme number, not the placeholder")

	var count int
	require.NoError(t, adminDB.QueryRowContext(ctx,
		`SELECT count(*) FROM financial.invoices WHERE tenant_id=$1 AND external_id=$2`,
		tenantA, "LEG-0001").Scan(&count))
	require.Equal(t, 1, count, "exactly one imported invoice persisted via pgx")

	// Second upsert, same legacy id → idempotent AlreadyPresent via the GORM
	// FindByExternalID read; no new row is written.
	res2, err := writer.UpsertLegacyInvoice(ctx, spec, opts)
	require.NoError(t, err)
	require.NotNil(t, res2.Invoice)
	require.True(t, res2.AlreadyPresent, "duplicate legacy id must be an idempotent AlreadyPresent hit")
	require.Equal(t, res.Invoice.ID, res2.Invoice.ID, "idempotent hit returns the existing invoice")

	require.NoError(t, adminDB.QueryRowContext(ctx,
		`SELECT count(*) FROM financial.invoices WHERE tenant_id=$1 AND external_id=$2`,
		tenantA, "LEG-0001").Scan(&count))
	require.Equal(t, 1, count, "no duplicate after the idempotent hit")

	// Inside an import job: the whole job runs in one ambient tx, so the invoice the
	// first row created is uncommitted when a later row of the same file (a second
	// payment on that invoice) upserts it again. The idempotency read must see it;
	// on a separate connection it missed it and the re-create hit
	// uq_invoice_lease_role_period (KCRA re-import).
	jobLease := sharedDomain.NewID()
	jobSpec := spec
	jobSpec.LegacyID = "LEG-0002"
	jobSpec.LeaseID = &jobLease
	require.NoError(t, database.RunInTenantTx(ctx, pool, tenantA, "", func(jobCtx context.Context, _ pgx.Tx) error {
		first, err := writer.UpsertLegacyInvoice(jobCtx, jobSpec, opts)
		require.NoError(t, err)
		require.False(t, first.AlreadyPresent)
		again, err := writer.UpsertLegacyInvoice(jobCtx, jobSpec, opts)
		require.NoError(t, err, "a second row for the same legacy invoice must not re-create it")
		require.True(t, again.AlreadyPresent, "the invoice created earlier in the job is found")
		require.Equal(t, first.Invoice.ID, again.Invoice.ID)
		return nil
	}))
}
