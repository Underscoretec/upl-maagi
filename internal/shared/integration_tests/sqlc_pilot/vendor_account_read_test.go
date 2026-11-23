// Package sqlc_pilot — vendor_accounts (Phase B: GORM removed entirely from
// VendorAccountRepository).
//
// Drives the migration through the real repository seam:
// repositories.NewVendorAccountRepository(pilotPool). GetByID and
// GetByVendorID, called exactly as the services call them, must:
//
//	(a) return the caller's own account, fully mapped (Money balance, status,
//	    audit); and
//	(b) return the vendor_account_not_found DomainError for an account owned
//	    by another tenant (RLS hides it).
//
// The write subtests (bottom of file) cover the pgx WRITE path
// (Create/Update) — GORM-vs-pgx parity coverage was removed with the GORM
// implementation; there is nothing left to compare against.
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
	vacctA1  = "1a110001-0000-0000-0000-000000000001" // tenant A, active
	vacctB1  = "1a110002-0000-0000-0000-000000000001" // tenant B, cross-tenant negative assertion
	vacctV1  = "1a120001-0000-0000-0000-000000000001" // vendor_id for vacctA1
	vacctVB1 = "1a120002-0000-0000-0000-000000000001" // vendor_id for vacctB1

	// vacctA2/vacctV2: tenant A, a second vendor account with a positive
	// balance but zero ledger entries — exercises the AgingReport
	// no-ledger-history path (oldest_days must fall back to 0/"Current"
	// instead of erroring on a SQL NULL).
	vacctA2      = "1a110003-0000-0000-0000-000000000001"
	vacctV2      = "1a120003-0000-0000-0000-000000000001"
	vacctLedger1 = "1a130001-0000-0000-0000-000000000001"
)

func TestVendorAccountSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_vacct_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_vacct_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.vendor_accounts (
		    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		    tenant_id   UUID NOT NULL,
		    vendor_id   UUID NOT NULL,
		    balance     JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    currency    VARCHAR(3) NOT NULL DEFAULT 'XOF',
		    status      VARCHAR(20) NOT NULL DEFAULT 'active',
		    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
		    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
		    created_by  UUID NOT NULL,
		    updated_by  UUID,
		    version     INT NOT NULL DEFAULT 1,
		    CONSTRAINT uq_vendor_accounts_tenant_vendor UNIQUE (tenant_id, vendor_id)
		)`,
		`ALTER TABLE financial.vendor_accounts ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.vendor_accounts FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.vendor_accounts
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Minimal financial.vendors and financial.ledger_entries — only the
		// columns the AgingReport join actually reads — so the aggregates-wave
		// AgingReport query (a JOIN + LEFT JOIN) can be exercised end to end.
		`CREATE TABLE financial.vendors (
		    id           UUID PRIMARY KEY,
		    tenant_id    UUID NOT NULL,
		    display_name VARCHAR(255) NOT NULL
		)`,
		`ALTER TABLE financial.vendors ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.vendors FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.vendors
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		`CREATE TABLE financial.ledger_entries (
		    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		    tenant_id    UUID NOT NULL,
		    account_id   UUID NOT NULL,
		    account_type VARCHAR(20) NOT NULL,
		    occurred_at  TIMESTAMPTZ NOT NULL
		)`,
		`ALTER TABLE financial.ledger_entries ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.ledger_entries FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.ledger_entries
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		fmt.Sprintf(`INSERT INTO financial.vendor_accounts
		    (id, tenant_id, vendor_id, balance, currency, status, created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','%s','%s'::jsonb,'XOF','suspended', NOW(), NOW(), '%s','%s', 1)`,
			vacctA1, tenantA, vacctV1, moneyBig, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.vendor_accounts
		    (id, tenant_id, vendor_id, balance, currency, status, created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','%s','%s'::jsonb,'XOF','active', NOW(), NOW(), '%s','%s', 1)`,
			vacctB1, tenantB, vacctVB1, moneyXOF, actor, actor),
		// Tenant A, second vendor account: positive balance, no ledger history.
		fmt.Sprintf(`INSERT INTO financial.vendor_accounts
		    (id, tenant_id, vendor_id, balance, currency, status, created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','%s','{"amount": 50000, "currency": "XOF"}'::jsonb,'XOF','active', NOW(), NOW(), '%s','%s', 1)`,
			vacctA2, tenantA, vacctV2, actor, actor),

		fmt.Sprintf(`INSERT INTO financial.vendors (id, tenant_id, display_name) VALUES ('%s','%s','Acme Plumbing')`, vacctV1, tenantA),
		fmt.Sprintf(`INSERT INTO financial.vendors (id, tenant_id, display_name) VALUES ('%s','%s','Zeta Electric')`, vacctV2, tenantA),
		fmt.Sprintf(`INSERT INTO financial.vendors (id, tenant_id, display_name) VALUES ('%s','%s','Bee Corp')`, vacctVB1, tenantB),

		// A ledger entry 45 days before "NOW" for vacctA1 — puts it in the
		// 31-60 day aging bucket. vacctA2 has no ledger entries at all, so its
		// oldest_days must fall back to 0 ("Current").
		fmt.Sprintf(`INSERT INTO financial.ledger_entries (id, tenant_id, account_id, account_type, occurred_at)
		    VALUES ('%s','%s','%s','vendor', NOW() - INTERVAL '45 days')`,
			vacctLedger1, tenantA, vacctA1),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.vendor_accounts, financial.vendors, financial.ledger_entries TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.120q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.vendor_accounts, financial.vendors, financial.ledger_entries FROM %s`, execRole),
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

	tA := sharedDomain.MustParseID(tenantA)
	tB := sharedDomain.MustParseID(tenantB)
	idA1 := sharedDomain.MustParseID(vacctA1)
	idB1 := sharedDomain.MustParseID(vacctB1)
	vendorIDA1 := sharedDomain.MustParseID(vacctV1)
	vendorIDB1 := sharedDomain.MustParseID(vacctVB1)
	asOf := time.Now().UTC()

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewVendorAccountRepository(pool)

	t.Run("sqlc GetByID returns the caller's fully-mapped account", func(t *testing.T) {
		a, err := sqlcRepo.GetByID(reqCtx, idA1, tA)
		require.NoError(t, err)
		require.NotNil(t, a)
		require.Equal(t, vacctA1, a.ID.String())
		require.Equal(t, tenantA, a.TenantID.String())
		require.Equal(t, vacctV1, a.VendorID.String())
		require.Equal(t, int64(125000), a.Balance.Amount, "Money JSONB must decode")
		require.Equal(t, "XOF", a.Balance.Currency)
		require.Equal(t, "XOF", a.Currency)
		require.Equal(t, financialDomain.VendorAccountStatusSuspended, a.Status)
		require.Equal(t, actor, a.CreatedBy.String(), "audit created_by must be mapped")
	})

	t.Run("sqlc GetByVendorID returns the account for the given vendor", func(t *testing.T) {
		a, err := sqlcRepo.GetByVendorID(reqCtx, vendorIDA1, tA)
		require.NoError(t, err)
		require.NotNil(t, a)
		require.Equal(t, vacctA1, a.ID.String())
		require.Equal(t, vacctV1, a.VendorID.String())
	})

	t.Run("sqlc GetByID cannot see another tenant's account (RLS → not found)", func(t *testing.T) {
		got, err := sqlcRepo.GetByID(reqCtx, idB1, tA)
		require.Error(t, err, "RLS hides tenant B's row → vendor_account_not_found, matching the GORM path")
		require.Nil(t, got)
	})

	t.Run("sqlc GetByVendorID cannot see another tenant's vendor (RLS → not found)", func(t *testing.T) {
		got, err := sqlcRepo.GetByVendorID(reqCtx, vendorIDB1, tA)
		require.Error(t, err)
		require.Nil(t, got)
	})

	t.Run("sqlc GetByVendorID not-found for an unknown vendor returns vendor_account_not_found", func(t *testing.T) {
		got, err := sqlcRepo.GetByVendorID(reqCtx, sharedDomain.NewID(), tA)
		require.Error(t, err)
		require.Nil(t, got)
		domainErr, ok := err.(*sharedDomain.DomainError)
		require.True(t, ok, "expected DomainError, got %T: %v", err, err)
		require.Equal(t, "vendor_account_not_found", domainErr.Type)
	})

	// --- Final deferred-reads phase: List (paginated, no filters) --------------
	// Tenant A has two vendor accounts (vacctA1, vacctA2); tenant B has one (vacctB1).

	t.Run("sqlc List paginates tenant A's accounts", func(t *testing.T) {
		page1, total, err := sqlcRepo.List(reqCtx, tA, 1, 1)
		require.NoError(t, err)
		require.EqualValues(t, 2, total)
		require.Len(t, page1, 1)
		page2, total2, err := sqlcRepo.List(reqCtx, tA, 2, 1)
		require.NoError(t, err)
		require.EqualValues(t, 2, total2)
		require.Len(t, page2, 1)
		require.NotEqual(t, page1[0].ID.String(), page2[0].ID.String(), "two distinct pages, no duplicate row")
	})

	t.Run("sqlc List does not leak tenant B's accounts", func(t *testing.T) {
		got, total, err := sqlcRepo.List(reqCtx, tA, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 2, total)
		for _, a := range got {
			require.Equal(t, tenantA, a.TenantID.String())
			require.NotEqual(t, vacctB1, a.ID.String())
		}
	})

	t.Run("sqlc List scoped to tenant B returns only tenant B's account", func(t *testing.T) {
		got, total, err := sqlcRepo.List(reqCtx, tB, 1, 50)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Equal(t, vacctB1, got[0].ID.String())
	})

	// --- Aggregates wave: AgingReport ------------------------------------------
	// Tenant A has two vendor accounts with a positive balance: vacctA1
	// (125000, oldest ledger entry ~45 days old ⇒ Days31to60) and vacctA2
	// (50000, no ledger entries at all ⇒ oldest_days falls back to 0 ⇒
	// Current). Tenant B's vacctB1 must not appear at all (RLS).

	t.Run("sqlc AgingReport buckets by ledger age and falls back to Current with no history", func(t *testing.T) {
		report, err := sqlcRepo.AgingReport(reqCtx, tA, asOf)
		require.NoError(t, err)
		require.NotNil(t, report)
		require.Equal(t, int64(50000), report.Current.Amount, "vacctA2 has no ledger entries ⇒ age 0 ⇒ Current")
		require.Equal(t, int64(125000), report.Days31to60.Amount, "vacctA1's ~45-day-old ledger entry ⇒ Days31to60")
		require.Equal(t, int64(0), report.Days61to90.Amount)
		require.Equal(t, int64(0), report.Days90Plus.Amount)
		require.Equal(t, int64(175000), report.Total.Amount)
		require.Len(t, report.ByVendor, 2, "only tenant A's two positive-balance accounts, never tenant B's")
		require.Equal(t, vacctV1, report.ByVendor[0].VendorID.String(), "ORDER BY balance DESC ⇒ vacctA1 (125000) first")
		require.Equal(t, "Acme Plumbing", report.ByVendor[0].VendorName)
		require.Equal(t, vacctV2, report.ByVendor[1].VendorID.String())
		require.Equal(t, "Zeta Electric", report.ByVendor[1].VendorName)
		require.Equal(t, 0, report.ByVendor[1].OldestEntryAge, "no ledger history ⇒ age 0")
	})

	t.Run("sqlc AgingReport scopes strictly to the requested tenant (RLS)", func(t *testing.T) {
		// Tenant B has exactly one positive-balance vendor account (vacctB1 /
		// "Bee Corp", 80000, no ledger history). If RLS were not scoping the
		// aggregate, this would also pick up tenant A's two accounts.
		report, err := sqlcRepo.AgingReport(reqCtx, tB, asOf)
		require.NoError(t, err)
		require.Len(t, report.ByVendor, 1, "must be tenant B's own vendor only, not tenant A's leaking in")
		require.Equal(t, vacctVB1, report.ByVendor[0].VendorID.String())
		require.Equal(t, "Bee Corp", report.ByVendor[0].VendorName)
		require.Equal(t, int64(80000), report.Total.Amount)
	})

	// --- Writes (Phase B): Create + Update over the same RLS-fenced pool ---------
	// execRole already holds INSERT/UPDATE/DELETE on financial.vendor_accounts
	// (see the setup grants above), so the write path is exercised on the SAME
	// container/schema/pool as the reads — no second testcontainer needed. The
	// synthetic test schema's vendor_accounts table (unlike the real migration)
	// carries no FK to financial.vendors, so a fresh vendor_id needs no seed row.

	t.Run("sqlc Create persists a fully-mapped row, tenant-scoped (RLS)", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		newVendor := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()

		account, err := financialDomain.NewVendorAccount(newTenant, newVendor, "XOF", createdBy)
		require.NoError(t, err)

		require.NoError(t, sqlcRepo.Create(reqCtx, account), "pgx Create must succeed")

		got, err := sqlcRepo.GetByID(reqCtx, account.ID, newTenant)
		require.NoError(t, err, "the written row must be readable back by its own tenant")
		require.NotNil(t, got)
		require.Equal(t, account.ID.String(), got.ID.String())
		require.Equal(t, newTenant.String(), got.TenantID.String())
		require.Equal(t, newVendor.String(), got.VendorID.String())
		require.Equal(t, int64(0), got.Balance.Amount)
		require.Equal(t, "XOF", got.Currency)
		require.Equal(t, financialDomain.VendorAccountStatusActive, got.Status)
		require.Equal(t, createdBy.String(), got.CreatedBy.String())

		// RLS: another tenant must not see the just-written row.
		_, err = sqlcRepo.GetByID(reqCtx, account.ID, sharedDomain.NewID())
		require.Error(t, err, "a different tenant must not read the written row (RLS)")
	})

	t.Run("sqlc Update persists a credit and is readable back", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		newVendor := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()

		account, err := financialDomain.NewVendorAccount(newTenant, newVendor, "XOF", createdBy)
		require.NoError(t, err)
		require.NoError(t, sqlcRepo.Create(reqCtx, account))

		loaded, err := sqlcRepo.GetByID(reqCtx, account.ID, newTenant)
		require.NoError(t, err)

		require.NoError(t, loaded.Credit(sharedDomain.NewMoneyFromMinorUnits(75000, "XOF")))
		require.NoError(t, sqlcRepo.Update(reqCtx, loaded), "pgx Update must succeed")

		updated, err := sqlcRepo.GetByID(reqCtx, account.ID, newTenant)
		require.NoError(t, err)
		require.Equal(t, int64(75000), updated.Balance.Amount)

		// Wrong-tenant update → 0 rows affected → vendor_account_not_found_or_stale.
		loaded.TenantID = sharedDomain.NewID()
		err = sqlcRepo.Update(reqCtx, loaded)
		require.Error(t, err)
	})
}
