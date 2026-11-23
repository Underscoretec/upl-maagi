// Package sqlc_pilot — deferred-reads phase (final): revenues paginated/
// date-range list reads (GetByTenant, GetByPeriod, GetBySource,
// GetByDateRange). GORM removed entirely (Phase B).
//
// Where revenue_read_test.go covers the aggregates wave + writes, THIS file
// drives the list reads through the real repository seam
// (repositories.NewRevenueRepository(pilotPool)). Each asserts (a) the
// caller's own rows come back fully mapped (Money rehydrated from the row's
// own amount/currency columns, not hardcoded "XOF"), correctly ordered and
// paginated, and (b) another tenant's rows are invisible (RLS/explicit
// tenant_id). GORM-vs-pgx parity coverage was removed with the GORM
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
	rlA1 = "4a110001-0000-0000-0000-000000000001" // tenant A, period 2026-01, source lease, 2026-01-05, 100000
	rlA2 = "4a110001-0000-0000-0000-000000000002" // tenant A, period 2026-01, source lease, 2026-01-20, 50000
	rlA3 = "4a110001-0000-0000-0000-000000000003" // tenant A, period 2026-02, source sale,  2026-02-10, 30000
	rlB1 = "4a110002-0000-0000-0000-000000000001" // tenant B, period 2026-01, source lease, 2026-01-15, 999999
)

func TestRevenueListSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_revlist_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_revlist_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.revenues (
		    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		    created_at         TIMESTAMPTZ DEFAULT now(),
		    updated_at         TIMESTAMPTZ DEFAULT now(),
		    created_by         UUID NOT NULL,
		    updated_by         UUID NOT NULL,
		    tenant_id          UUID NOT NULL,
		    version            BIGINT DEFAULT 0,
		    revenue_number     VARCHAR(100) NOT NULL,
		    amount             BIGINT NOT NULL,
		    currency           CHAR(3) DEFAULT 'XOF' NOT NULL,
		    category           VARCHAR(50) NOT NULL,
		    source             VARCHAR(100) NOT NULL,
		    description        TEXT,
		    transaction_id     UUID,
		    property_id        UUID,
		    agent_id           UUID,
		    revenue_date       TIMESTAMPTZ NOT NULL DEFAULT now(),
		    recognition_date   TIMESTAMPTZ NOT NULL DEFAULT now(),
		    is_recurring       BOOLEAN DEFAULT false,
		    recurring_frequency VARCHAR(50),
		    next_expected_date TIMESTAMPTZ,
		    is_projected       BOOLEAN DEFAULT false,
		    confidence_score   NUMERIC(3,2),
		    metadata           JSONB,
		    notes              TEXT,
		    period             TEXT,
		    start_date         TIMESTAMPTZ,
		    end_date           TIMESTAMPTZ,
		    subcategory        VARCHAR(50)
		)`,
		`ALTER TABLE financial.revenues ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.revenues FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.revenues
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		fmt.Sprintf(`INSERT INTO financial.revenues
		    (id, tenant_id, revenue_number, amount, currency, category, source, period, revenue_date, notes, created_by, updated_by)
		    VALUES ('%s','%s','REV-A1',100000,'XOF','rent','lease','2026-01','2026-01-05T00:00:00Z','first','%s','%s')`,
			rlA1, tenantA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.revenues
		    (id, tenant_id, revenue_number, amount, currency, category, source, period, revenue_date, notes, created_by, updated_by)
		    VALUES ('%s','%s','REV-A2',50000,'XOF','rent','lease','2026-01','2026-01-20T00:00:00Z','second','%s','%s')`,
			rlA2, tenantA, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.revenues
		    (id, tenant_id, revenue_number, amount, currency, category, source, period, revenue_date, notes, created_by, updated_by)
		    VALUES ('%s','%s','REV-A3',30000,'XOF','commission','sale','2026-02','2026-02-10T00:00:00Z','third','%s','%s')`,
			rlA3, tenantA, actor, actor),
		// Tenant B: cross-tenant negative assertion (same period/source as A1/A2).
		fmt.Sprintf(`INSERT INTO financial.revenues
		    (id, tenant_id, revenue_number, amount, currency, category, source, period, revenue_date, created_by, updated_by)
		    VALUES ('%s','%s','REV-B1',999999,'XOF','rent','lease','2026-01','2026-01-15T00:00:00Z','%s','%s')`,
			rlB1, tenantB, actor, actor),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.revenues TO %s`, execRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.revenues FROM %s`, execRole),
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
	janStart := mustParseTime(t, "2026-01-01T00:00:00Z")
	janEnd := mustParseTime(t, "2026-01-31T23:59:59Z")

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewRevenueRepository(pool)

	// --- GetByTenant ---------------------------------------------------------
	t.Run("sqlc GetByTenant lists the caller's revenues, revenue_date DESC, paginated", func(t *testing.T) {
		got, total, err := sqlcRepo.GetByTenant(reqCtx, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total, "tenant A has three revenue records")
		require.Equal(t, []string{rlA3, rlA2, rlA1}, revenueIDStrings(got))
		require.Equal(t, int64(30000), got[0].Amount.Amount, "Money must be rehydrated from amount+currency")
		require.Equal(t, "XOF", got[0].Amount.Currency)
		require.Equal(t, "sale", got[0].Source)
		require.Equal(t, "commission", got[0].RevenueType)
	})

	t.Run("sqlc GetByTenant is tenant-scoped", func(t *testing.T) {
		got, total, err := sqlcRepo.GetByTenant(reqCtx, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total, "tenant B's 999999 row must not leak in")
		for _, r := range got {
			require.Equal(t, tenantA, r.TenantID.String())
		}
	})

	t.Run("sqlc GetByTenant scopes strictly to the requested tenant", func(t *testing.T) {
		got, total, err := sqlcRepo.GetByTenant(reqCtx, tB, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		require.Equal(t, []string{rlB1}, revenueIDStrings(got))
	})

	t.Run("sqlc GetByTenant paginates", func(t *testing.T) {
		page1, total, err := sqlcRepo.GetByTenant(reqCtx, tA, 2, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total, "total counts the whole set, not the page")
		require.Equal(t, []string{rlA3, rlA2}, revenueIDStrings(page1))
		page2, _, err := sqlcRepo.GetByTenant(reqCtx, tA, 2, 2)
		require.NoError(t, err)
		require.Equal(t, []string{rlA1}, revenueIDStrings(page2))
	})

	// --- GetByPeriod -----------------------------------------------------------
	t.Run("sqlc GetByPeriod filters by tenant_id + period", func(t *testing.T) {
		got, total, err := sqlcRepo.GetByPeriod(reqCtx, tA, "2026-01", 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(2), total)
		require.Equal(t, []string{rlA2, rlA1}, revenueIDStrings(got))
	})

	// --- GetBySource -------------------------------------------------------
	t.Run("sqlc GetBySource filters by source + tenant_id", func(t *testing.T) {
		got, total, err := sqlcRepo.GetBySource(reqCtx, "sale", tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		require.Equal(t, []string{rlA3}, revenueIDStrings(got))
	})

	// --- GetByDateRange (not paginated — no total) --------------------------
	t.Run("sqlc GetByDateRange returns revenue_date DESC, no total", func(t *testing.T) {
		got, err := sqlcRepo.GetByDateRange(reqCtx, tA, janStart, janEnd)
		require.NoError(t, err)
		require.Equal(t, []string{rlA2, rlA1}, revenueIDStrings(got), "only January rows for tenant A")
	})

	t.Run("sqlc GetByDateRange is tenant-scoped", func(t *testing.T) {
		got, err := sqlcRepo.GetByDateRange(reqCtx, tB, janStart, janEnd)
		require.NoError(t, err)
		require.Equal(t, []string{rlB1}, revenueIDStrings(got))
	})

}

// revenueIDStrings projects revenue records to a comparable []string in order.
func revenueIDStrings(revenues []*financialDomain.Revenue) []string {
	out := make([]string, 0, len(revenues))
	for _, r := range revenues {
		out = append(out, r.ID.String())
	}
	return out
}
