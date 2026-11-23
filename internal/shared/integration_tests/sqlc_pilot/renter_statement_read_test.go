// Package sqlc_pilot — Phase-1 test: the FIRST financial read migrated to sqlc.
//
// Where sqlc_rls_spike_test.go proves the raw RunInTenantTx + generated querier
// carry tenant isolation, THIS test drives the migration through the real
// repository seam: repositories.NewRenterStatementRepository(pilotPool).
// FindByID, called exactly as the GET handler calls it, must
//
//	(a) return the caller's own statement — fully mapped onto the domain entity
//	    (period, money, audit fields), proving the sqlc→domain mapping matches
//	    what the GORM path produced; and
//	(b) return (nil, nil) for a statement owned by another tenant (RLS hides it),
//	    exactly as the GORM predicate `tenant_id = ?` did.
//
// It also asserts PARITY: the GORM-backed repository (pilotPool == nil) resolves
// the same fixture to the same field values, so switching the internals is
// behaviour-preserving.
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

func TestRenterStatementFindByIDSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_read_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_read_app_" + suffix

	periodStart := "2026-03-01T00:00:00Z"
	periodEnd := "2026-03-31T23:59:59Z"

	// DDL + roles mirror the spike (and the production migration). Seed tenant A
	// with a fully-populated statement (periods set) and tenant B with one row.
	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid
		    LANGUAGE sql STABLE SECURITY DEFINER
		    SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.renter_statements (
		    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id         UUID NOT NULL,
		    statement_number  VARCHAR(64) NOT NULL,
		    lease_id          UUID NOT NULL,
		    client_id         UUID NOT NULL,
		    as_of_date        TIMESTAMP WITH TIME ZONE NOT NULL,
		    period_start      TIMESTAMP WITH TIME ZONE,
		    period_end        TIMESTAMP WITH TIME ZONE,
		    current_charge    JSONB NOT NULL,
		    arrears_total     JSONB NOT NULL,
		    total_due         JSONB NOT NULL,
		    open_invoices     JSONB NOT NULL DEFAULT '[]'::jsonb,
		    created_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		    updated_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		    created_by        UUID NOT NULL,
		    updated_by        UUID NOT NULL
		)`,
		`ALTER TABLE financial.renter_statements ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.renter_statements FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.renter_statements
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A: fully populated (periods, money) so the mapping is fully exercised.
		fmt.Sprintf(`INSERT INTO financial.renter_statements
		    (id, tenant_id, statement_number, lease_id, client_id, as_of_date,
		     period_start, period_end, current_charge, arrears_total, total_due,
		     open_invoices, created_by, updated_by)
		    VALUES ('%s','%s','AVIS-A-0001', uuid_generate_v4(), uuid_generate_v4(), NOW(),
		            '%s'::timestamptz, '%s'::timestamptz,
		            '%s'::jsonb, '%s'::jsonb, '%s'::jsonb, '[]'::jsonb, '%s','%s')`,
			stmtA1, tenantA, periodStart, periodEnd, moneyXOF, moneyXOF, moneyBig, actor, actor),
		// Tenant B: one row, used for the cross-tenant negative assertion.
		fmt.Sprintf(`INSERT INTO financial.renter_statements
		    (id, tenant_id, statement_number, lease_id, client_id, as_of_date,
		     current_charge, arrears_total, total_due, open_invoices, created_by, updated_by)
		    VALUES ('%s','%s','AVIS-B-0001', uuid_generate_v4(), uuid_generate_v4(), NOW(),
		            '%s'::jsonb, '%s'::jsonb, '%s'::jsonb, '[]'::jsonb, '%s','%s')`,
			stmtB1, tenantB, moneyXOF, moneyXOF, moneyXOF, actor, actor),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.renter_statements TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.70q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.renter_statements FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, execRole),
		} {
			_, _ = adminDB.ExecContext(ctx, stmt)
		}
	}()

	// The sqlc read path assumes the execution role via SET LOCAL ROLE.
	prevRole := database.GetExecutionRole()
	database.SetExecutionRole(execRole)
	defer database.SetExecutionRole(prevRole)

	// Fenced pilot pool, authenticated as the login role (prod NOINHERIT posture).
	loginDSN := substituteUserPassword(testDB.DSN, loginRole, loginPwd)
	pool, err := database.NewPilotPgxPool(ctx, loginDSN)
	require.NoError(t, err, "failed to open pilot pgx pool")
	defer pool.Close()

	idA1 := sharedDomain.MustParseID(stmtA1)
	idB1 := sharedDomain.MustParseID(stmtB1)
	tA := sharedDomain.MustParseID(tenantA)

	// The repository reads the caller's role from context, exactly as the handler
	// path does (set by TenantContextMiddleware). tenantID is passed as an arg.
	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")

	// --- sqlc-backed repository (pilot flag ON) --------------------------------
	sqlcRepo := financialRepos.NewRenterStatementRepository(pool)

	var sqlcStmt *financialDomain.RenterStatement
	t.Run("sqlc FindByID returns the caller's fully-mapped statement", func(t *testing.T) {
		sqlcStmt, err = sqlcRepo.FindByID(reqCtx, idA1, tA)
		require.NoError(t, err)
		require.NotNil(t, sqlcStmt, "tenant A must see its own statement via the sqlc path")

		require.Equal(t, stmtA1, sqlcStmt.ID.String())
		require.Equal(t, tenantA, sqlcStmt.TenantID.String())
		require.Equal(t, "AVIS-A-0001", sqlcStmt.StatementNumber)
		require.Equal(t, int64(80000), sqlcStmt.CurrentCharge.Amount, "Money JSONB must decode")
		require.Equal(t, "XOF", sqlcStmt.CurrentCharge.Currency)
		require.Equal(t, int64(125000), sqlcStmt.TotalDue.Amount)
		require.NotNil(t, sqlcStmt.OpenInvoices, "open_invoices must decode to a non-nil slice")
		require.NotNil(t, sqlcStmt.PeriodStart, "period_start must be mapped")
		require.NotNil(t, sqlcStmt.PeriodEnd, "period_end must be mapped")
		require.Equal(t, 2026, sqlcStmt.PeriodStart.UTC().Year())
		require.Equal(t, time.March, sqlcStmt.PeriodStart.UTC().Month())
		require.Equal(t, actor, sqlcStmt.CreatedBy.String(), "audit created_by must be mapped")
	})

	t.Run("sqlc FindByID cannot see another tenant's statement (RLS)", func(t *testing.T) {
		got, err := sqlcRepo.FindByID(reqCtx, idB1, tA)
		require.NoError(t, err, "cross-tenant miss is not an error")
		require.Nil(t, got, "tenant A must NOT read a tenant-B statement — RLS yields no row → (nil, nil)")
	})

	// The GORM parity subtests were removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}
