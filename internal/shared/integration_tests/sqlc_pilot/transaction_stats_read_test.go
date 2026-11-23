// Package sqlc_pilot — aggregates wave: transaction stats.
//
// Drives repositories.NewTransactionRepository(pilotPool) through its
// two fixed-predicate aggregates: GetTransactionStats and GetAgentPerformance.
// Asserts:
//
//	(a) GetTransactionStats' totals ignore status (all four in-range rows count,
//	    including the pending one) while its by-type breakdown only counts
//	    completed rows — matching the two separate GORM queries exactly;
//	(b) GetAgentPerformance groups completed rows by (agent_id, agent_name),
//	    ordered by total_value DESC;
//	(c) rows outside [from, to] are excluded from both; and
//	(d) sqlc/GORM parity plus cross-tenant isolation (tenant B's rows never
//	    leak into tenant A's aggregates).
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
	txnStatsAgent1 = "ffff1001-0000-0000-0000-000000000001" // "Agent X" — two completed rows in range
	txnStatsAgent2 = "ffff1001-0000-0000-0000-000000000002" // "Agent Y" — one completed row in range
)

func TestTransactionStatsSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_txstat_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_txstat_app_" + suffix

	// insert builds a minimal financial.transactions row. Only the columns the
	// aggregates read (tenant_id, amount, commission_amount, status,
	// transaction_type, agent_id, agent_name, created_at) vary between fixtures.
	insert := func(id, tenant, txType, status, agentID, agentName string, amount, commission int64, createdAt string) string {
		agentIDVal, agentNameVal := "NULL", "NULL"
		if agentID != "" {
			agentIDVal = fmt.Sprintf("'%s'", agentID)
			agentNameVal = fmt.Sprintf("'%s'", agentName)
		}
		return fmt.Sprintf(`INSERT INTO financial.transactions
		    (id, tenant_id, transaction_number, category, amount, currency, transaction_date,
		     description, status, created_by, updated_by, commission_amount, transaction_type,
		     agent_id, agent_name, created_at)
		    VALUES ('%s','%s','TXN-STAT-%s','manual_adjustment',
		            '{"amount": %d, "currency": "XOF"}','XOF','2026-01-01','stats fixture','%s',
		            '%s','%s','{"amount": %d, "currency": "XOF"}','%s',%s,%s,'%s'::timestamptz)`,
			id, tenant, id[len(id)-4:], amount, status, actor, actor, commission, txType, agentIDVal, agentNameVal, createdAt)
	}

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.transactions (
		    id uuid DEFAULT public.uuid_generate_v4() NOT NULL PRIMARY KEY,
		    tenant_id uuid NOT NULL,
		    transaction_number character varying(100) NOT NULL,
		    category character varying(100) NOT NULL,
		    subcategory character varying(100),
		    property_id uuid,
		    invoice_id uuid,
		    payment_id uuid,
		    amount jsonb NOT NULL,
		    currency character varying(3) DEFAULT 'XOF',
		    debit_account character varying(100),
		    credit_account character varying(100),
		    transaction_date date NOT NULL,
		    description text NOT NULL,
		    reference character varying(255),
		    status character varying(50) DEFAULT 'pending',
		    posted_at timestamptz,
		    reconciled_at timestamptz,
		    metadata jsonb DEFAULT '{}'::jsonb,
		    created_at timestamptz DEFAULT now(),
		    updated_at timestamptz DEFAULT now(),
		    created_by uuid NOT NULL,
		    updated_by uuid,
		    commission_amount jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    commission_rate numeric(5,2) DEFAULT 0.0,
		    commission_status character varying(50) DEFAULT 'pending',
		    commission_due_date timestamptz,
		    commission_paid_date timestamptz,
		    commission_payment_id uuid,
		    client_id uuid,
		    client_name character varying(255),
		    agent_id uuid,
		    agent_name character varying(255),
		    property_title character varying(500),
		    tax_amount jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    net_amount jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
		    status_history jsonb DEFAULT '[]'::jsonb,
		    effective_date timestamptz,
		    completed_at timestamptz,
		    cancelled_at timestamptz,
		    external_reference character varying(255),
		    source character varying(50) DEFAULT 'manual',
		    approved_by uuid,
		    approved_at timestamptz,
		    notes text,
		    tags jsonb DEFAULT '[]'::jsonb,
		    ledger_status character varying(20) NOT NULL DEFAULT 'posted',
		    import_job_id uuid,
		    transaction_type character varying(100) NOT NULL DEFAULT 'owner_disbursement',
		    contract_id uuid,
		    source_type character varying(64),
		    source_id uuid,
		    idempotency_key text,
		    tax_rate numeric(5,2) NOT NULL DEFAULT 0
		)`,
		`ALTER TABLE financial.transactions ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.transactions FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.transactions
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A, in [2026-01-01, 2026-12-31]:
		//   txn1/txn2: agent1, rent_payment, completed  → agent1 total 300000/15000
		//   txn3:      agent2, sale_commission, completed → agent2 total 50000/2500
		//   txn4:      agent1, rent_payment, PENDING     → counts in totals, excluded from byType/agent
		insert("a0000001-0000-0000-0000-000000000001", tenantA, "rent_payment", "completed", txnStatsAgent1, "Agent X", 100000, 5000, "2026-02-01T00:00:00Z"),
		insert("a0000001-0000-0000-0000-000000000002", tenantA, "rent_payment", "completed", txnStatsAgent1, "Agent X", 200000, 10000, "2026-03-01T00:00:00Z"),
		insert("a0000001-0000-0000-0000-000000000003", tenantA, "sale_commission", "completed", txnStatsAgent2, "Agent Y", 50000, 2500, "2026-04-01T00:00:00Z"),
		insert("a0000001-0000-0000-0000-000000000004", tenantA, "rent_payment", "pending", txnStatsAgent1, "Agent X", 999999, 0, "2026-05-01T00:00:00Z"),
		// Tenant A, OUTSIDE the range — must be excluded entirely.
		insert("a0000001-0000-0000-0000-000000000005", tenantA, "rent_payment", "completed", txnStatsAgent1, "Agent X", 77, 1, "2020-01-01T00:00:00Z"),
		// Tenant B, in range — must never appear in tenant A's aggregates.
		insert("a0000002-0000-0000-0000-000000000001", tenantB, "rent_payment", "completed", "", "", 555555, 1, "2026-02-01T00:00:00Z"),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.transactions TO %s`, execRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.transactions FROM %s`, execRole),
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
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

	reqCtx := database.ContextWithUserRole(database.ContextWithTenant(ctx, tenantA), "agency_admin")

	sqlcRepo := financialRepos.NewTransactionRepository(pool)

	t.Run("sqlc GetTransactionStats totals include all statuses, by-type only completed, out-of-range excluded", func(t *testing.T) {
		stats, err := sqlcRepo.GetTransactionStats(reqCtx, tA, from, to)
		require.NoError(t, err)
		require.NotNil(t, stats)
		require.Equal(t, int64(4), stats.TotalTransactions, "4 in-range tenant-A rows regardless of status")
		require.Equal(t, int64(100000+200000+50000+999999), stats.TotalValue.Amount)
		require.Equal(t, "XOF", stats.TotalValue.Currency)
		require.Equal(t, int64(5000+10000+2500+0), stats.TotalCommissions.Amount)
		require.Equal(t, int64(1349999)/4, stats.AvgTransactionValue.Amount)

		require.Len(t, stats.ByType, 2, "'rent_payment' and 'sale_commission' keys — both have completed rows")
	})

	t.Run("sqlc GetTransactionStats by-type breakdown excludes the pending row and out-of-range row", func(t *testing.T) {
		stats, err := sqlcRepo.GetTransactionStats(reqCtx, tA, from, to)
		require.NoError(t, err)
		require.Contains(t, stats.ByType, "rent_payment")
		require.Contains(t, stats.ByType, "sale_commission")
		require.Equal(t, int64(300000), stats.ByType["rent_payment"].Amount, "only the two completed rent_payment rows (100000+200000), not the pending one or the out-of-range one")
		require.Equal(t, int64(50000), stats.ByType["sale_commission"].Amount)
	})

	t.Run("sqlc GetAgentPerformance groups completed rows by agent, ordered by total_value DESC", func(t *testing.T) {
		perf, err := sqlcRepo.GetAgentPerformance(reqCtx, tA, from, to)
		require.NoError(t, err)
		require.Len(t, perf, 2)

		require.Equal(t, txnStatsAgent1, perf[0].AgentID.String(), "agent1's 300000 total_value must sort first")
		require.Equal(t, "Agent X", perf[0].AgentName)
		require.Equal(t, int64(2), perf[0].TransactionCount)
		require.Equal(t, int64(300000), perf[0].TotalValue.Amount)
		require.Equal(t, int64(15000), perf[0].TotalCommission.Amount)
		require.Equal(t, int64(150000), perf[0].AvgTransactionValue.Amount)
		require.InDelta(t, 5.0, perf[0].CommissionRate, 0.001)

		require.Equal(t, txnStatsAgent2, perf[1].AgentID.String())
		require.Equal(t, "Agent Y", perf[1].AgentName)
		require.Equal(t, int64(1), perf[1].TransactionCount)
		require.Equal(t, int64(50000), perf[1].TotalValue.Amount)
		require.Equal(t, int64(2500), perf[1].TotalCommission.Amount)
		require.InDelta(t, 5.0, perf[1].CommissionRate, 0.001)
	})

	t.Run("sqlc GetTransactionStats for tenant B never sees tenant A's rows", func(t *testing.T) {
		stats, err := sqlcRepo.GetTransactionStats(reqCtx, tB, from, to)
		require.NoError(t, err)
		require.Equal(t, int64(1), stats.TotalTransactions)
		require.Equal(t, int64(555555), stats.TotalValue.Amount)
	})

	// The GORM parity subtests were removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory). The sqlc
	// GetAgentPerformance fixes a pre-existing GORM bug (AVG(bigint) rendering
	// decimal-padded NUMERIC that failed the int64 scan) via an explicit ::bigint
	// cast on the AVG expression (see transaction.sql).
	t.Run("sqlc GetAgentPerformance casts AVG to bigint and returns usable data", func(t *testing.T) {
		perf, err := sqlcRepo.GetAgentPerformance(reqCtx, tA, from, to)
		require.NoError(t, err)
		require.Len(t, perf, 2)
	})
}
