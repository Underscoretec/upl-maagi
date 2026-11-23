// Package sqlc_pilot — aggregates wave: renter_credit_entries
// (RenterCreditRepository.BalanceByClient). A NEW seam; this repository had
// no sqlc reader before this migration.
//
// Drives the migration through the real repository seam:
// repositories.NewRenterCreditRepository(gormDB, pilotPool). BalanceByClient
// takes an explicit tenantID parameter (unlike PaymentAllocationRepository.
// SumByInvoice), so RunInTenantTx uses it directly — no
// database.TenantFromContext derivation needed here.
//
// Must:
//
//	(a) sum only the client's own credit entries, tenant-scoped;
//	(b) return the exact zero-value Money (empty currency, not "XOF"-defaulted)
//	    when the client has no entries — built directly from the row rather
//	    than via sharedDomain.NewMoneyFromMinorUnits;
//	(c) stay tenant-isolated under RLS; and
//	(d) match the GORM path exactly.
//
// AddCredit (write) stays on GORM — not exercised here.
package sqlc_pilot

import (
	"context"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

const (
	rcreditClientA     = "5a110001-0000-0000-0000-000000000001" // tenant A, two entries netting to a positive balance
	rcreditEntryA1     = "5a110002-0000-0000-0000-000000000001"
	rcreditEntryA2     = "5a110002-0000-0000-0000-000000000002"
	rcreditClientEmpty = "5a110001-0000-0000-0000-000000000002" // tenant A, no entries
	rcreditClientB     = "5a110001-0000-0000-0000-000000000003" // tenant B, cross-tenant negative assertion
	rcreditEntryB1     = "5a110002-0000-0000-0000-000000000003"
)

func TestRenterCreditSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_rcredit_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_rcredit_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.renter_credit_entries (
		    id                 UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id          UUID NOT NULL,
		    client_id          UUID NOT NULL,
		    amount             JSONB NOT NULL,
		    reason             VARCHAR(255),
		    source_payment_id  UUID,
		    created_at         TIMESTAMPTZ DEFAULT now(),
		    updated_at         TIMESTAMPTZ DEFAULT now(),
		    created_by         UUID NOT NULL,
		    updated_by         UUID NOT NULL
		)`,
		`ALTER TABLE financial.renter_credit_entries ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.renter_credit_entries FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.renter_credit_entries
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		fmt.Sprintf(`INSERT INTO financial.renter_credit_entries
		    (id, tenant_id, client_id, amount, reason, created_by, updated_by)
		    VALUES ('%s','%s','%s','{"amount": 15000, "currency": "XOF"}','Overpayment settlement','%s','%s')`,
			rcreditEntryA1, tenantA, rcreditClientA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.renter_credit_entries
		    (id, tenant_id, client_id, amount, reason, created_by, updated_by)
		    VALUES ('%s','%s','%s','{"amount": -5000, "currency": "XOF"}','Applied to invoice','%s','%s')`,
			rcreditEntryA2, tenantA, rcreditClientA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.renter_credit_entries
		    (id, tenant_id, client_id, amount, reason, created_by, updated_by)
		    VALUES ('%s','%s','%s','{"amount": 999999, "currency": "XOF"}','Tenant B row','%s','%s')`,
			rcreditEntryB1, tenantB, rcreditClientB, actor, actor),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.renter_credit_entries TO %s`, execRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.renter_credit_entries FROM %s`, execRole),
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
	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewRenterCreditRepository(pool)

	t.Run("sqlc BalanceByClient sums only the client's own entries, tenant-scoped", func(t *testing.T) {
		balance, err := sqlcRepo.BalanceByClient(reqCtx, tA, sharedDomain.MustParseID(rcreditClientA))
		require.NoError(t, err)
		require.Equal(t, int64(10000), balance.Amount, "15000-5000")
		require.Equal(t, "XOF", balance.Currency)
	})

	t.Run("sqlc BalanceByClient returns the exact zero-value Money for a client with no entries", func(t *testing.T) {
		balance, err := sqlcRepo.BalanceByClient(reqCtx, tA, sharedDomain.MustParseID(rcreditClientEmpty))
		require.NoError(t, err)
		require.Equal(t, sharedDomain.Money{}, balance, "zero Money with EMPTY currency, not XOF-defaulted")
	})

	t.Run("sqlc BalanceByClient cannot see another tenant's entries (RLS)", func(t *testing.T) {
		balance, err := sqlcRepo.BalanceByClient(reqCtx, tA, sharedDomain.MustParseID(rcreditClientB))
		require.NoError(t, err)
		require.Equal(t, sharedDomain.Money{}, balance, "tenant A's connection cannot see tenant B's client")

		// Querying WITH tenant B's own id must see its own row.
		balanceB, err := sqlcRepo.BalanceByClient(reqCtx, sharedDomain.MustParseID(tenantB), sharedDomain.MustParseID(rcreditClientB))
		require.NoError(t, err)
		require.Equal(t, int64(999999), balanceB.Amount)
	})

	// The GORM parity subtest was removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}
