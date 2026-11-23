// Package sqlc_pilot — aggregates wave: commission stats.
//
// Drives repositories.NewCommissionRepository(pilotPool) through its
// two fixed-predicate aggregates: GetCommissionStats and
// GetAgentCommissionSummary. Asserts:
//
//	(a) GetCommissionStats sums/averages straight off the bigint/numeric
//	    columns (no jsonb extraction, unlike transactions/payments) and
//	    excludes rows outside [from, to];
//	(b) GetAgentCommissionSummary's three-query shape: the agent-name lookup
//	    and last-payment-date lookup are NOT scoped by [from, to] (matching the
//	    GORM path's two unscoped queries exactly — a commission paid outside
//	    the stats window still wins "last payment date" if it's the most
//	    recent), while the totals aggregate IS scoped; and
//	(c) sqlc/GORM parity plus cross-tenant isolation.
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
	commStatsAgent1 = "cccc1001-0000-0000-0000-000000000001" // "Agent X"
	commStatsAgent2 = "cccc1001-0000-0000-0000-000000000002" // "Agent Y"
)

func TestCommissionStatsSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_commstat_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_commstat_app_" + suffix

	insert := func(id, tenant, txnID, number, agentID, agentName string, baseAmt, commAmt int64, rate, status string, paidDate, createdAt string) string {
		paidVal := "NULL"
		if paidDate != "" {
			paidVal = fmt.Sprintf("'%s'::timestamptz", paidDate)
		}
		return fmt.Sprintf(`INSERT INTO financial.commissions
		    (id, tenant_id, created_by, updated_by, commission_number, agent_id,
		     agent_name, transaction_id, base_amount, base_currency,
		     commission_rate, commission_amount, commission_currency, status,
		     calculated_at, due_date, metadata, notes, created_at, updated_at, paid_date)
		    VALUES ('%s','%s','%s','%s','%s','%s','%s','%s',%d,'XOF',
		            %s,%d,'XOF','%s',
		            NOW(), NOW() + interval '30 days', '{}'::jsonb, 'test note',
		            '%s'::timestamptz, '%s'::timestamptz, %s)`,
			id, tenant, actor, actor, number, agentID, agentName, txnID, baseAmt,
			rate, commAmt, status, createdAt, createdAt, paidVal)
	}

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

		// Tenant A, in [2026-01-01, 2026-12-31]:
		insert("d0000001-0000-0000-0000-000000000001", tenantA, "e0000001-0000-0000-0000-000000000001", "CS-A-0001",
			commStatsAgent1, "Agent X", 200000, 10000, "0.0500", "paid", "2026-03-01T00:00:00Z", "2026-02-01T00:00:00Z"),
		insert("d0000001-0000-0000-0000-000000000002", tenantA, "e0000001-0000-0000-0000-000000000002", "CS-A-0002",
			commStatsAgent1, "Agent X", 300000, 20000, "0.0600", "approved", "", "2026-04-01T00:00:00Z"),
		insert("d0000001-0000-0000-0000-000000000003", tenantA, "e0000001-0000-0000-0000-000000000003", "CS-A-0003",
			commStatsAgent2, "Agent Y", 100000, 5000, "0.0400", "calculated", "", "2026-05-01T00:00:00Z"),
		// Tenant A, OUTSIDE [from, to] by created_at, but agent1's MOST RECENT
		// paid_date — must still win GetAgentCommissionSummary's unscoped
		// last-payment-date lookup, and must be excluded from GetCommissionStats
		// and the totals half of GetAgentCommissionSummary.
		insert("d0000001-0000-0000-0000-000000000004", tenantA, "e0000001-0000-0000-0000-000000000004", "CS-A-0004",
			commStatsAgent1, "Agent X", 999, 999, "0.0500", "paid", "2027-01-01T00:00:00Z", "2020-06-01T00:00:00Z"),
		// Tenant B — must never appear in tenant A's aggregates.
		insert("d0000002-0000-0000-0000-000000000001", tenantB, "e0000002-0000-0000-0000-000000000001", "CS-B-0001",
			commStatsAgent1, "Agent X", 555555, 55555, "0.1000", "paid", "2026-06-01T00:00:00Z", "2026-06-01T00:00:00Z"),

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
			t.Fatalf("setup failed (%.120q...): %v", stmt, err)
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
	agent1 := sharedDomain.MustParseID(commStatsAgent1)
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

	reqCtx := database.ContextWithUserRole(database.ContextWithTenant(ctx, tenantA), "agency_admin")

	sqlcRepo := financialRepos.NewCommissionRepository(pool)

	t.Run("sqlc GetCommissionStats sums bigint columns directly and excludes out-of-range rows", func(t *testing.T) {
		stats, err := sqlcRepo.GetCommissionStats(reqCtx, tA, from, to)
		require.NoError(t, err)
		require.NotNil(t, stats)
		require.Equal(t, int64(10000+20000+5000), stats.TotalCommissions.Amount, "the out-of-range 999 row must be excluded")
		require.Equal(t, int64(10000), stats.PaidCommissions.Amount)
		require.Equal(t, int64(20000+5000), stats.UnpaidCommissions.Amount)
		require.Equal(t, int64(2), stats.AgentCount, "distinct agent_id: agent1 + agent2")
		require.InDelta(t, 0.05, stats.AvgCommissionRate, 0.0001, "avg(0.05, 0.06, 0.04) = 0.05")
	})

	t.Run("sqlc GetAgentCommissionSummary: totals scoped by date, last-payment-date is NOT", func(t *testing.T) {
		summary, err := sqlcRepo.GetAgentCommissionSummary(reqCtx, agent1, tA, from, to)
		require.NoError(t, err)
		require.NotNil(t, summary)
		require.Equal(t, "Agent X", summary.AgentName)
		require.Equal(t, int64(10000+20000), summary.TotalEarned.Amount, "only the two in-range agent1 rows")
		require.Equal(t, int64(10000), summary.TotalPaid.Amount)
		require.Equal(t, int64(20000), summary.Outstanding.Amount)
		require.Equal(t, int64(2), summary.TransactionCount)
		require.Equal(t, int64(15000), summary.AvgCommission.Amount)

		require.NotNil(t, summary.LastPaymentDate)
		// Compared in UTC: pgx decodes timestamptz via time.Unix(...), which
		// returns a time.Time in the process's LOCAL zone, not UTC — .Year() on a
		// non-UTC host would misreport a UTC year boundary. .Equal() is
		// location-independent (it compares instants), so use that instead.
		require.True(t, summary.LastPaymentDate.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)),
			"the OUT-OF-RANGE row's later paid_date must still win — GORM's last-payment lookup carries no date filter; got %v", summary.LastPaymentDate.UTC())
	})

	// The GORM parity subtests were removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory). The sqlc
	// GetAgentCommissionSummary fixes a pre-existing GORM bug (AVG(bigint)
	// rendering decimal-padded NUMERIC that failed the int64 scan) via an explicit
	// ::bigint cast on the AVG expression (see commission.sql).
	t.Run("sqlc GetAgentCommissionSummary casts AVG to bigint", func(t *testing.T) {
		summary, err := sqlcRepo.GetAgentCommissionSummary(reqCtx, agent1, tA, from, to)
		require.NoError(t, err)
		require.Equal(t, int64(15000), summary.AvgCommission.Amount)
	})
}
