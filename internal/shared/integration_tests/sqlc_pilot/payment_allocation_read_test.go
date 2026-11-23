// Package sqlc_pilot — aggregates wave: payment_allocations
// (PaymentAllocationRepository.SumByInvoice). A NEW seam; this repository had
// no sqlc reader before this migration.
//
// Drives the migration through the real repository seam:
// repositories.NewPaymentAllocationRepository(gormDB, pilotPool).
//
// SumByInvoice takes no tenantID parameter on the domain interface — the GORM
// path (which sums FindByInvoice's rows in app code) never filters by
// tenant_id either, relying entirely on the RLS-scoped connection
// TenantContextMiddleware stashes in ctx. The sqlc dispatch derives tenantID
// from database.TenantFromContext(ctx) instead, the same pattern as
// commission_sqlc_reader.go / recurring_schedule_sqlc_reader.go. The request
// context below carries ContextWithTenant so the sqlc path can resolve it
// exactly like a real request would.
//
// Must:
//
//	(a) sum only the allocations for the given invoice_id, zero (empty
//	    currency, not "XOF") when the invoice has no allocations — built
//	    directly from the row rather than via
//	    sharedDomain.NewMoneyFromMinorUnits, which would coerce "" to "XOF";
//	(b) stay tenant-isolated under RLS; and
//	(c) match the GORM path exactly.
//
// Create/CreateBatch/FindByInvoice/FindByPayment/FindByReceiptRef stay on
// GORM — not exercised here.
package sqlc_pilot

import (
	"context"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

const (
	allocInvoiceA     = "4a110001-0000-0000-0000-000000000001" // tenant A, invoice with two allocations
	allocA1           = "4a110002-0000-0000-0000-000000000001"
	allocA2           = "4a110002-0000-0000-0000-000000000002"
	allocInvoiceEmpty = "4a110001-0000-0000-0000-000000000002" // tenant A, no allocations
	allocPaymentA     = "4a110003-0000-0000-0000-000000000001"
	allocInvoiceB     = "4a110001-0000-0000-0000-000000000003" // tenant B, cross-tenant negative assertion
	allocB1           = "4a110002-0000-0000-0000-000000000003"

	// Final deferred-reads phase: FindByReceiptRef fixtures. A dedicated
	// invoice/payment (not allocInvoiceA/allocInvoiceEmpty) so this receipt_ref
	// row doesn't perturb the SumByInvoice totals above.
	allocInvoiceC = "4a110001-0000-0000-0000-000000000004" // tenant A, receipt-ref'd allocation
	allocA3       = "4a110002-0000-0000-0000-000000000004"
	allocPaymentC = "4a110003-0000-0000-0000-000000000002"
	allocReceipt  = "RCPT-1"
	// Tenant B row that DELIBERATELY reuses the same receipt_ref value, to
	// prove FindByReceiptRef's tenant_id predicate excludes it.
	allocB2 = "4a110002-0000-0000-0000-000000000005"
)

func TestPaymentAllocationSQLCReadIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	testDB, err := setupBarePilotDB(t, ctx)
	require.NoError(t, err, "failed to start test postgres container")
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB, err := testDB.DB.DB()
	require.NoError(t, err, "failed to get *sql.DB from gorm")

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	loginRole := "sqlc_alloc_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_alloc_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.payment_allocations (
		    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id     UUID NOT NULL,
		    payment_id    UUID NOT NULL,
		    invoice_id    UUID NOT NULL,
		    amount        JSONB NOT NULL,
		    applied_at    TIMESTAMPTZ NOT NULL,
		    method        VARCHAR(50),
		    receipt_ref   VARCHAR(255),
		    created_at    TIMESTAMPTZ DEFAULT now(),
		    updated_at    TIMESTAMPTZ DEFAULT now(),
		    created_by    UUID NOT NULL,
		    updated_by    UUID NOT NULL
		)`,
		`ALTER TABLE financial.payment_allocations ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.payment_allocations FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.payment_allocations
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		fmt.Sprintf(`INSERT INTO financial.payment_allocations
		    (id, tenant_id, payment_id, invoice_id, amount, applied_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','%s','{"amount": 30000, "currency": "XOF"}','2026-01-05T00:00:00Z','%s','%s')`,
			allocA1, tenantA, allocPaymentA, allocInvoiceA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.payment_allocations
		    (id, tenant_id, payment_id, invoice_id, amount, applied_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','%s','{"amount": 20000, "currency": "XOF"}','2026-01-10T00:00:00Z','%s','%s')`,
			allocA2, tenantA, allocPaymentA, allocInvoiceA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.payment_allocations
		    (id, tenant_id, payment_id, invoice_id, amount, applied_at, created_by, updated_by)
		    VALUES ('%s','%s','%s','%s','{"amount": 999999, "currency": "XOF"}','2026-01-01T00:00:00Z','%s','%s')`,
			allocB1, tenantB, sharedDomain.NewID().String(), allocInvoiceB, actor, actor),

		// Tenant A, carries a receipt_ref (FindByReceiptRef fixture).
		fmt.Sprintf(`INSERT INTO financial.payment_allocations
		    (id, tenant_id, payment_id, invoice_id, amount, applied_at, receipt_ref, created_by, updated_by)
		    VALUES ('%s','%s','%s','%s','{"amount": 5000, "currency": "XOF"}','2026-01-06T00:00:00Z','%s','%s','%s')`,
			allocA3, tenantA, allocPaymentC, allocInvoiceC, allocReceipt, actor, actor),

		// Tenant B, DELIBERATELY reuses the same receipt_ref value — proves
		// FindByReceiptRef's tenant_id predicate excludes it.
		fmt.Sprintf(`INSERT INTO financial.payment_allocations
		    (id, tenant_id, payment_id, invoice_id, amount, applied_at, receipt_ref, created_by, updated_by)
		    VALUES ('%s','%s','%s','%s','{"amount": 777777, "currency": "XOF"}','2026-01-07T00:00:00Z','%s','%s','%s')`,
			allocB2, tenantB, sharedDomain.NewID().String(), allocInvoiceB, allocReceipt, actor, actor),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.payment_allocations TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.90q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.payment_allocations FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, execRole),
		} {
			_, _ = adminDB.ExecContext(ctx, stmt)
		}
	}()

	prevRole := database.GetExecutionRole()
	database.SetExecutionRole(execRole)
	defer database.SetExecutionRole(prevRole)

	loginDSN := substituteUserPassword(testDB.DSN, loginRole, loginPwd)
	pool, err := database.NewPilotPgxPool(ctx, loginDSN)
	require.NoError(t, err, "failed to open pilot pgx pool")
	defer pool.Close()

	// SumByInvoice derives tenantID from database.TenantFromContext, not a
	// function argument — the request context must carry it, like
	// TenantContextMiddleware would for a real request.
	reqCtx := database.ContextWithUserRole(database.ContextWithTenant(ctx, tenantA), "agency_admin")
	sqlcRepo := financialRepos.NewPaymentAllocationRepository(pool)

	t.Run("sqlc SumByInvoice sums only the invoice's own allocations", func(t *testing.T) {
		sum, err := sqlcRepo.SumByInvoice(reqCtx, sharedDomain.MustParseID(allocInvoiceA))
		require.NoError(t, err)
		require.Equal(t, int64(50000), sum.Amount, "30000+20000")
		require.Equal(t, "XOF", sum.Currency)
	})

	t.Run("sqlc SumByInvoice returns the exact zero-value Money for an invoice with no allocations", func(t *testing.T) {
		sum, err := sqlcRepo.SumByInvoice(reqCtx, sharedDomain.MustParseID(allocInvoiceEmpty))
		require.NoError(t, err)
		require.Equal(t, sharedDomain.Money{}, sum, "zero Money with EMPTY currency, not XOF-defaulted")
	})

	t.Run("sqlc SumByInvoice cannot see another tenant's allocations (RLS)", func(t *testing.T) {
		sum, err := sqlcRepo.SumByInvoice(reqCtx, sharedDomain.MustParseID(allocInvoiceB))
		require.NoError(t, err)
		require.Equal(t, sharedDomain.Money{}, sum, "tenant A's connection cannot see tenant B's 999999 allocation")
	})

	// --- Final deferred-reads phase: FindByInvoice/FindByPayment/FindByReceiptRef

	t.Run("sqlc FindByInvoice returns the invoice's allocations oldest-first", func(t *testing.T) {
		allocs, err := sqlcRepo.FindByInvoice(reqCtx, sharedDomain.MustParseID(allocInvoiceA))
		require.NoError(t, err)
		require.Equal(t, []string{allocA1, allocA2}, allocIDsOf(allocs), "applied_at ASC: 01-05 then 01-10")
		require.Equal(t, int64(30000), allocs[0].Amount.Amount)
		require.Equal(t, "XOF", allocs[0].Amount.Currency, "amount jsonb Money column must decode")
	})

	t.Run("sqlc FindByInvoice returns a non-nil empty slice for an invoice with no allocations", func(t *testing.T) {
		allocs, err := sqlcRepo.FindByInvoice(reqCtx, sharedDomain.MustParseID(allocInvoiceEmpty))
		require.NoError(t, err)
		require.NotNil(t, allocs)
		require.Empty(t, allocs)
	})

	t.Run("sqlc FindByInvoice cannot see another tenant's allocations (RLS-only, no tenant_id predicate)", func(t *testing.T) {
		allocs, err := sqlcRepo.FindByInvoice(reqCtx, sharedDomain.MustParseID(allocInvoiceB))
		require.NoError(t, err)
		require.Empty(t, allocs, "tenant A's connection cannot see tenant B's allocInvoiceB row")
	})

	t.Run("sqlc FindByPayment returns the payment's allocations oldest-first", func(t *testing.T) {
		allocs, err := sqlcRepo.FindByPayment(reqCtx, sharedDomain.MustParseID(allocPaymentA))
		require.NoError(t, err)
		require.Equal(t, []string{allocA1, allocA2}, allocIDsOf(allocs))
	})

	t.Run("sqlc FindByReceiptRef finds tenant A's row and excludes tenant B's despite the same receipt_ref", func(t *testing.T) {
		tA := sharedDomain.MustParseID(tenantA)
		allocs, err := sqlcRepo.FindByReceiptRef(reqCtx, tA, allocReceipt)
		require.NoError(t, err)
		require.Equal(t, []string{allocA3}, allocIDsOf(allocs))
		require.Equal(t, int64(5000), allocs[0].Amount.Amount)
	})

	t.Run("sqlc FindByReceiptRef returns (nil, nil) for an empty receipt ref, no query issued", func(t *testing.T) {
		tA := sharedDomain.MustParseID(tenantA)
		allocs, err := sqlcRepo.FindByReceiptRef(reqCtx, tA, "")
		require.NoError(t, err)
		require.Nil(t, allocs)
	})

	t.Run("sqlc FindByReceiptRef returns empty for an unknown receipt ref", func(t *testing.T) {
		tA := sharedDomain.MustParseID(tenantA)
		allocs, err := sqlcRepo.FindByReceiptRef(reqCtx, tA, "no-such-receipt")
		require.NoError(t, err)
		require.Empty(t, allocs)
	})

	// The GORM parity subtests were removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}

// allocIDsOf extracts allocation IDs in order, for order-sensitive slice comparisons.
func allocIDsOf(allocations []financialDomain.PaymentAllocation) []string {
	ids := make([]string, len(allocations))
	for i, a := range allocations {
		ids[i] = a.ID.String()
	}
	return ids
}
