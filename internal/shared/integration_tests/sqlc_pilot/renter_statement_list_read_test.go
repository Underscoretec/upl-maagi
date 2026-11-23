// Package sqlc_pilot — Phase-2 tests: the second and third financial reads
// migrated to sqlc.
//
// Where renter_statement_read_test.go covers FindByID, THIS file drives the two
// Phase-2 reads through the real repository seam
// (repositories.NewRenterStatementRepository(pilotPool)):
//
//	FindByLease   — fixed-shape, generated sqlc querier over RunInTenantTx.
//	ListForTenant — dynamic (optional renter/lease filters × LatestPerLease mode
//	                + pagination), built with squirrel over RunInTenantTx.
//
// Each asserts (a) the caller's own rows come back fully mapped and correctly
// ordered/collapsed, (b) another tenant's rows are invisible (RLS), and (c)
// PARITY: the GORM-backed repository (pilotPool == nil) resolves the same fixture
// to the same result, so switching the internals is behaviour-preserving.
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

// Fixture identifiers for the list/lease reads. Distinct from the FindByID
// fixtures so the two files can share the package without colliding.
const (
	leaseL1 = "c1000000-0000-0000-0000-000000000001" // tenant A, two periods
	leaseL2 = "c1000000-0000-0000-0000-000000000002" // tenant A, one period
	leaseL3 = "c1000000-0000-0000-0000-000000000003" // tenant B

	clientC1 = "d1000000-0000-0000-0000-000000000001"
	clientC2 = "d1000000-0000-0000-0000-000000000002"
	clientC3 = "d1000000-0000-0000-0000-000000000003"

	// Tenant A: lease L1 has two periods (Jan, Feb), lease L2 one period (Mar).
	lstL1Jan = "e1000000-0000-0000-0000-000000000001"
	lstL1Feb = "e1000000-0000-0000-0000-000000000002"
	lstL2Mar = "e1000000-0000-0000-0000-000000000003"
	// Tenant B: one statement, for the cross-tenant negative assertions.
	lstBL3 = "e2000000-0000-0000-0000-000000000001"
)

// seedListStmt builds an INSERT for one renter_statement with fully-controlled
// lease/client/period/as_of so ordering and DISTINCT ON collapse are deterministic.
func seedListStmt(id, tenant, number, lease, client, periodStart, asOf string) string {
	periodEnd := periodStart // end value is unused by the reads under test
	return fmt.Sprintf(`INSERT INTO financial.renter_statements
	    (id, tenant_id, statement_number, lease_id, client_id, as_of_date,
	     period_start, period_end, current_charge, arrears_total, total_due,
	     open_invoices, created_by, updated_by)
	    VALUES ('%s','%s','%s','%s','%s','%s'::timestamptz,
	            '%s'::timestamptz,'%s'::timestamptz,
	            '%s'::jsonb,'%s'::jsonb,'%s'::jsonb,'[]'::jsonb,'%s','%s')`,
		id, tenant, number, lease, client, asOf,
		periodStart, periodEnd, moneyXOF, moneyXOF, moneyBig, actor, actor)
}

func TestRenterStatementListReadsSQLCIntegration(t *testing.T) {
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
	loginRole := "sqlc_list_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_list_app_" + suffix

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

		// Tenant A: L1 has Jan + Feb (Feb is the latest period), L2 has Mar.
		// as_of ordering is set so FindByLease's ORDER BY as_of_date DESC is testable.
		seedListStmt(lstL1Jan, tenantA, "AVIS-A-L1-01", leaseL1, clientC1,
			"2026-01-01T00:00:00Z", "2026-01-05T09:00:00Z"),
		seedListStmt(lstL1Feb, tenantA, "AVIS-A-L1-02", leaseL1, clientC1,
			"2026-02-01T00:00:00Z", "2026-02-05T09:00:00Z"),
		seedListStmt(lstL2Mar, tenantA, "AVIS-A-L2-03", leaseL2, clientC2,
			"2026-03-01T00:00:00Z", "2026-03-05T09:00:00Z"),
		// Tenant B: one statement on its own lease.
		seedListStmt(lstBL3, tenantB, "AVIS-B-L3-01", leaseL3, clientC3,
			"2026-02-01T00:00:00Z", "2026-02-06T09:00:00Z"),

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

	prevRole := database.GetExecutionRole()
	database.SetExecutionRole(execRole)
	defer database.SetExecutionRole(prevRole)

	loginDSN := substituteUserPassword(testDB.DSN, loginRole, loginPwd)
	pool, err := database.NewPilotPgxPool(ctx, loginDSN)
	require.NoError(t, err, "failed to open pilot pgx pool")
	defer pool.Close()

	tA := sharedDomain.MustParseID(tenantA)
	l1 := sharedDomain.MustParseID(leaseL1)
	l3 := sharedDomain.MustParseID(leaseL3)
	c1 := sharedDomain.MustParseID(clientC1)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")

	sqlcRepo := financialRepos.NewRenterStatementRepository(pool)

	// --- FindByLease -----------------------------------------------------------
	t.Run("sqlc FindByLease returns the lease's statements, newest as_of first", func(t *testing.T) {
		got, err := sqlcRepo.FindByLease(reqCtx, l1, tA)
		require.NoError(t, err)
		require.Len(t, got, 2, "lease L1 has two issued statements")
		require.Equal(t, lstL1Feb, got[0].ID.String(), "newest as_of_date first")
		require.Equal(t, lstL1Jan, got[1].ID.String())
		// Mapping spot-check: money override + audit decoded.
		require.Equal(t, int64(80000), got[0].CurrentCharge.Amount)
		require.Equal(t, "XOF", got[0].CurrentCharge.Currency)
		require.Equal(t, clientC1, got[0].ClientID.String())
	})

	t.Run("sqlc FindByLease cannot see another tenant's lease (RLS)", func(t *testing.T) {
		got, err := sqlcRepo.FindByLease(reqCtx, l3, tA)
		require.NoError(t, err, "cross-tenant miss is not an error")
		require.Empty(t, got, "tenant A must not read tenant B's lease statements")
	})

	// --- ListForTenant: full list (LatestPerLease = false) ---------------------
	t.Run("sqlc ListForTenant lists all tenant rows, period DESC", func(t *testing.T) {
		got, total, err := sqlcRepo.ListForTenant(reqCtx, tA, financialDomain.RenterStatementFilter{}, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total, "tenant A has three statements")
		require.Equal(t, []string{lstL2Mar, lstL1Feb, lstL1Jan}, idStrings(got),
			"ordered by period_start DESC, as_of_date DESC")
	})

	t.Run("sqlc ListForTenant is tenant-scoped (RLS hides tenant B)", func(t *testing.T) {
		got, total, err := sqlcRepo.ListForTenant(reqCtx, tA, financialDomain.RenterStatementFilter{}, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total)
		for _, s := range got {
			require.Equal(t, tenantA, s.TenantID.String(), "no tenant-B row may leak in")
		}
	})

	// --- ListForTenant: LatestPerLease collapse --------------------------------
	t.Run("sqlc ListForTenant LatestPerLease collapses to one row per lease", func(t *testing.T) {
		got, total, err := sqlcRepo.ListForTenant(reqCtx, tA,
			financialDomain.RenterStatementFilter{LatestPerLease: true}, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(2), total, "two leases → two collapsed rows")
		require.Equal(t, []string{lstL2Mar, lstL1Feb}, idStrings(got),
			"L2 (Mar) then L1's latest period (Feb), period_start DESC")
	})

	// --- ListForTenant: optional filters ---------------------------------------
	t.Run("sqlc ListForTenant filters by renter", func(t *testing.T) {
		got, total, err := sqlcRepo.ListForTenant(reqCtx, tA,
			financialDomain.RenterStatementFilter{RenterID: &c1}, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(2), total, "client C1 is on lease L1's two statements")
		require.Equal(t, []string{lstL1Feb, lstL1Jan}, idStrings(got))
	})

	t.Run("sqlc ListForTenant filters by lease", func(t *testing.T) {
		got, total, err := sqlcRepo.ListForTenant(reqCtx, tA,
			financialDomain.RenterStatementFilter{LeaseID: &l1}, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(2), total)
		require.Equal(t, []string{lstL1Feb, lstL1Jan}, idStrings(got))
	})

	t.Run("sqlc ListForTenant paginates", func(t *testing.T) {
		page1, total, err := sqlcRepo.ListForTenant(reqCtx, tA, financialDomain.RenterStatementFilter{}, 2, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total, "total counts the whole set, not the page")
		require.Equal(t, []string{lstL2Mar, lstL1Feb}, idStrings(page1))
		page2, _, err := sqlcRepo.ListForTenant(reqCtx, tA, financialDomain.RenterStatementFilter{}, 2, 2)
		require.NoError(t, err)
		require.Equal(t, []string{lstL1Jan}, idStrings(page2))
	})

	// The GORM parity subtests were removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}

// idStrings projects statement ids to a comparable []string in order.
func idStrings(statements []*financialDomain.RenterStatement) []string {
	out := make([]string, 0, len(statements))
	for _, s := range statements {
		out = append(out, s.ID.String())
	}
	return out
}
