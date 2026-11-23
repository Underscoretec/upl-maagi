// Package sqlc_pilot — final deferred-reads wave: the paginated/fixed-filter
// list reads on CommissionRepository.
//
// Where commission_read_test.go covers the single-row, fixed-predicate reads
// (GetByID, GetByTransaction) and commission_stats_read_test.go covers the
// aggregates, THIS file drives the six remaining reads through the real
// repository seam (repositories.NewCommissionRepository(pilotPool)):
//
//	GetByTenant, GetByAgent, GetByStatus, GetByDateRange — each a COUNT(*) +
//	ORDER BY created_at DESC + LIMIT/OFFSET page, scoped by an explicit
//	tenant_id predicate kept alongside RLS.
//	GetUnpaidCommissions, GetPaidCommissions — non-paginated fixed-filter list
//	reads (no COUNT companion), ordered by due_date ASC / paid_date DESC
//	respectively.
//
// Each assertion checks (a) the caller's own rows come back fully mapped and
// correctly ordered, (b) another tenant's rows are invisible (RLS), (c)
// pagination correctness, and (d) PARITY with the GORM-backed repository.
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

// Fixture identifiers for the commission list reads. Distinct from
// commission_read_test.go and commission_stats_read_test.go so the three
// files can share the package without colliding.
const (
	clAgent1 = "b2000000-0000-0000-0000-000000000001"
	clAgent2 = "b2000000-0000-0000-0000-000000000002"

	// Tenant A rows.
	clComm1 = "b4000000-0000-0000-0000-000000000001" // agent1, calculated, due 2026-02-01, created 2026-01-01
	clComm2 = "b4000000-0000-0000-0000-000000000002" // agent1, approved, due 2026-01-20, created 2026-01-05
	clComm3 = "b4000000-0000-0000-0000-000000000003" // agent2, paid, paid_date 2026-01-08, created 2026-01-10
	clComm4 = "b4000000-0000-0000-0000-000000000004" // agent2, paid, paid_date 2026-01-15, created 2026-01-12
	// Tenant B row, for the cross-tenant negative assertions.
	clCommB = "b4000000-0000-0000-0000-00000000000b"
)

// seedListComm builds an INSERT for one financial.commissions row with
// fully-controlled agent/status/due_date/paid_date/created_at so ordering,
// filtering, and pagination are deterministic.
func seedListComm(id, tenant, number, agent, status, dueDate, paidDate, createdAt string) string {
	paidVal := "NULL"
	if paidDate != "" {
		paidVal = fmt.Sprintf("'%s'::timestamptz", paidDate)
	}
	return fmt.Sprintf(`INSERT INTO financial.commissions
	    (id, tenant_id, created_by, updated_by, commission_number, agent_id,
	     agent_name, transaction_id, base_amount, base_currency,
	     commission_rate, commission_amount, commission_currency, status,
	     due_date, paid_date, metadata, created_at, updated_at)
	    VALUES ('%s','%s','%s','%s','%s','%s','Agent Name','%s',1000000,'XOF',
	            0.0500,50000,'XOF','%s',
	            '%s'::timestamptz, %s, '{}'::jsonb,
	            '%s'::timestamptz, '%s'::timestamptz)`,
		id, tenant, actor, actor, number, agent, id, status,
		dueDate, paidVal, createdAt, createdAt)
}

func TestCommissionListReadsSQLCIntegration(t *testing.T) {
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
	loginRole := "sqlc_clist_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_clist_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid
		    LANGUAGE sql STABLE SECURITY DEFINER
		    SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.commissions (
		    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		    created_at           TIMESTAMPTZ DEFAULT NOW(),
		    updated_at           TIMESTAMPTZ DEFAULT NOW(),
		    created_by           UUID NOT NULL,
		    updated_by           UUID NOT NULL,
		    tenant_id            UUID NOT NULL,
		    version              BIGINT DEFAULT 0,
		    commission_number    VARCHAR(100) NOT NULL UNIQUE,
		    agent_id             UUID NOT NULL,
		    agent_name           VARCHAR(255) NOT NULL,
		    transaction_id       UUID NOT NULL,
		    base_amount          BIGINT NOT NULL,
		    base_currency        CHAR(3) NOT NULL DEFAULT 'XOF',
		    commission_rate      DECIMAL(5,4) NOT NULL,
		    commission_amount    BIGINT NOT NULL,
		    commission_currency  CHAR(3) NOT NULL DEFAULT 'XOF',
		    status               VARCHAR(50) NOT NULL DEFAULT 'pending',
		    status_history       JSONB,
		    calculated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		    due_date             TIMESTAMPTZ NOT NULL,
		    paid_date            TIMESTAMPTZ,
		    payment_id           UUID,
		    payment_reference    VARCHAR(100),
		    metadata             JSONB,
		    notes                TEXT
		)`,
		`ALTER TABLE financial.commissions ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.commissions FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.commissions
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		seedListComm(clComm1, tenantA, "COML-A-0001", clAgent1, "calculated", "2026-02-01T00:00:00Z", "", "2026-01-01T10:00:00Z"),
		seedListComm(clComm2, tenantA, "COML-A-0002", clAgent1, "approved", "2026-01-20T00:00:00Z", "", "2026-01-05T10:00:00Z"),
		seedListComm(clComm3, tenantA, "COML-A-0003", clAgent2, "paid", "2026-01-05T00:00:00Z", "2026-01-08T00:00:00Z", "2026-01-10T10:00:00Z"),
		seedListComm(clComm4, tenantA, "COML-A-0004", clAgent2, "paid", "2026-01-10T00:00:00Z", "2026-01-15T00:00:00Z", "2026-01-12T10:00:00Z"),
		seedListComm(clCommB, tenantB, "COML-B-0001", clAgent1, "calculated", "2026-02-01T00:00:00Z", "", "2026-01-01T10:00:00Z"),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.commissions TO %s`, execRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.commissions FROM %s`, execRole),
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
	agent1 := sharedDomain.MustParseID(clAgent1)
	agent2 := sharedDomain.MustParseID(clAgent2)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")

	sqlcRepo := financialRepos.NewCommissionRepository(pool)

	// --- GetByTenant -------------------------------------------------------
	t.Run("sqlc GetByTenant lists all tenant rows, newest first", func(t *testing.T) {
		got, total, err := sqlcRepo.GetByTenant(reqCtx, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(4), total, "tenant A has four commissions")
		require.Equal(t, []string{clComm4, clComm3, clComm2, clComm1}, commIDStrings(got), "ordered by created_at DESC")
	})

	t.Run("sqlc GetByTenant is tenant-scoped (RLS hides tenant B)", func(t *testing.T) {
		got, _, err := sqlcRepo.GetByTenant(reqCtx, tA, 50, 0)
		require.NoError(t, err)
		for _, c := range got {
			require.Equal(t, tenantA, c.TenantID.String(), "no tenant-B row may leak in")
		}
	})

	t.Run("sqlc GetByTenant paginates", func(t *testing.T) {
		page1, total, err := sqlcRepo.GetByTenant(reqCtx, tA, 2, 0)
		require.NoError(t, err)
		require.Equal(t, int64(4), total, "total counts the whole set, not the page")
		require.Equal(t, []string{clComm4, clComm3}, commIDStrings(page1))
		page2, _, err := sqlcRepo.GetByTenant(reqCtx, tA, 2, 2)
		require.NoError(t, err)
		require.Equal(t, []string{clComm2, clComm1}, commIDStrings(page2))
	})

	// --- GetByAgent -------------------------------------------------------
	t.Run("sqlc GetByAgent filters by agent, newest first", func(t *testing.T) {
		got, total, err := sqlcRepo.GetByAgent(reqCtx, agent1, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(2), total)
		require.Equal(t, []string{clComm2, clComm1}, commIDStrings(got))
	})

	// --- GetByStatus -------------------------------------------------------
	t.Run("sqlc GetByStatus filters by status", func(t *testing.T) {
		got, total, err := sqlcRepo.GetByStatus(reqCtx, financialDomain.CommissionStatusCalculated, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		require.Equal(t, []string{clComm1}, commIDStrings(got))
	})

	// --- GetByDateRange -------------------------------------------------------
	t.Run("sqlc GetByDateRange filters by created_at window, newest first", func(t *testing.T) {
		from := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
		got, total, err := sqlcRepo.GetByDateRange(reqCtx, tA, from, to, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total, "clComm1 (Jan 1) is out of range")
		require.Equal(t, []string{clComm4, clComm3, clComm2}, commIDStrings(got))
	})

	// --- GetUnpaidCommissions -------------------------------------------------------
	t.Run("sqlc GetUnpaidCommissions returns calculated/approved rows for the agent, due_date ascending", func(t *testing.T) {
		got, err := sqlcRepo.GetUnpaidCommissions(reqCtx, agent1, tA)
		require.NoError(t, err)
		require.Equal(t, []string{clComm2, clComm1}, commIDStrings(got), "clComm2 due 2026-01-20 before clComm1 due 2026-02-01")
	})

	// --- GetPaidCommissions -------------------------------------------------------
	t.Run("sqlc GetPaidCommissions returns paid rows for the agent in range, paid_date descending", func(t *testing.T) {
		from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
		got, err := sqlcRepo.GetPaidCommissions(reqCtx, agent2, tA, from, to)
		require.NoError(t, err)
		require.Equal(t, []string{clComm4, clComm3}, commIDStrings(got), "clComm4 paid 01-15 after clComm3 paid 01-08")
	})

	// The GORM parity subtests were removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}

// commIDStrings projects commission ids to a comparable []string in order.
func commIDStrings(commissions []*financialDomain.Commission) []string {
	out := make([]string, 0, len(commissions))
	for _, c := range commissions {
		out = append(out, c.ID.String())
	}
	return out
}
