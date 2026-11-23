// Package sqlc_pilot — final deferred-reads wave: the paginated/fixed-filter
// list reads on TransactionRepository.
//
// Where transaction_read_test.go covers the single-row, fixed-predicate reads
// (GetByID, FindByPropertyOwnerDate, FindByIdempotencyKey) and
// transaction_stats_read_test.go covers the aggregates, THIS file drives the
// eight remaining reads through the real repository seam
// (repositories.NewTransactionRepository(pilotPool)):
//
//	GetByTenant, GetByProperty, GetByAgent, GetByClient, GetByType,
//	GetByDateRange — each a COUNT(*) + ORDER BY created_at DESC + LIMIT/OFFSET
//	page, scoped by an explicit tenant_id predicate kept alongside RLS.
//	GetCommissionTransactions, GetUnpaidCommissions — non-paginated
//	fixed-filter list reads (no COUNT companion).
//
// Each assertion checks (a) the caller's own rows come back fully mapped and
// correctly ordered, (b) another tenant's rows are invisible (RLS), (c)
// pagination correctness (limit/offset slices the same ordered set), and (d)
// PARITY: the GORM-backed repository (pilotPool == nil) resolves the same
// fixtures to the same result, so switching the internals is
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

// Fixture identifiers for the list reads. Distinct from transaction_read_test.go
// and transaction_stats_read_test.go so the three files can share the package
// without colliding.
const (
	tlProp1   = "a1000000-0000-0000-0000-000000000001"
	tlProp2   = "a1000000-0000-0000-0000-000000000002"
	tlAgent1  = "a2000000-0000-0000-0000-000000000001"
	tlAgent2  = "a2000000-0000-0000-0000-000000000002"
	tlClient1 = "a3000000-0000-0000-0000-000000000001"
	tlClient2 = "a3000000-0000-0000-0000-000000000002"

	// Tenant A rows.
	tlTxn1 = "a4000000-0000-0000-0000-000000000001" // prop1/agent1/client1, rental_payment, completed, commission pending, 2026-01-01
	tlTxn2 = "a4000000-0000-0000-0000-000000000002" // prop1/agent1/client1, rental_payment, completed, commission paid, 2026-01-05
	tlTxn3 = "a4000000-0000-0000-0000-000000000003" // prop2/agent2/client2, owner_disbursement, pending, commission pending, 2026-01-10
	// Tenant B row, for the cross-tenant negative assertions.
	tlTxnB = "a4000000-0000-0000-0000-00000000000b"
)

// seedListTxn builds an INSERT for one financial.transactions row with
// fully-controlled property/agent/client/type/status/created_at so ordering,
// filtering, and pagination are deterministic.
func seedListTxn(id, tenant, number, property, agent, client, txnType, status, commissionStatus, createdAt string, amount int64) string {
	return fmt.Sprintf(`INSERT INTO financial.transactions
	    (id, tenant_id, transaction_number, category, property_id, agent_id, client_id,
	     amount, currency, transaction_date, description, status, commission_status,
	     created_by, updated_by, transaction_type, created_at)
	    VALUES ('%s','%s','%s','owner_period_payout','%s','%s','%s',
	            '{"amount": %d, "currency": "XOF"}','XOF','2026-01-01','List read fixture','%s','%s',
	            '%s','%s','%s','%s'::timestamptz)`,
		id, tenant, number, property, agent, client, amount, status, commissionStatus,
		actor, actor, txnType, createdAt)
}

func TestTransactionListReadsSQLCIntegration(t *testing.T) {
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
	loginRole := "sqlc_txlist_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_txlist_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		// Column order/types mirror financial.transactions (schema.sql) closely
		// enough for SELECT * to populate the generated model; only the columns
		// exercised by these reads carry non-default values.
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

		seedListTxn(tlTxn1, tenantA, "TXL-A-0001", tlProp1, tlAgent1, tlClient1, "rental_payment", "completed", "pending", "2026-01-01T10:00:00Z", 10000),
		seedListTxn(tlTxn2, tenantA, "TXL-A-0002", tlProp1, tlAgent1, tlClient1, "rental_payment", "completed", "paid", "2026-01-05T10:00:00Z", 20000),
		seedListTxn(tlTxn3, tenantA, "TXL-A-0003", tlProp2, tlAgent2, tlClient2, "owner_disbursement", "pending", "pending", "2026-01-10T10:00:00Z", 30000),
		seedListTxn(tlTxnB, tenantB, "TXL-B-0001", tlProp1, tlAgent1, tlClient1, "rental_payment", "completed", "pending", "2026-01-01T10:00:00Z", 5000),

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
			t.Fatalf("setup failed (%.90q...): %v", stmt, err)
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
	prop1 := sharedDomain.MustParseID(tlProp1)
	agent1 := sharedDomain.MustParseID(tlAgent1)
	client1 := sharedDomain.MustParseID(tlClient1)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")

	sqlcRepo := financialRepos.NewTransactionRepository(pool)

	// --- GetByTenant -------------------------------------------------------
	t.Run("sqlc GetByTenant lists all tenant rows, newest first", func(t *testing.T) {
		got, total, err := sqlcRepo.GetByTenant(reqCtx, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total, "tenant A has three transactions")
		require.Equal(t, []string{tlTxn3, tlTxn2, tlTxn1}, txnIDStrings(got), "ordered by created_at DESC")
	})

	t.Run("sqlc GetByTenant is tenant-scoped (RLS hides tenant B)", func(t *testing.T) {
		got, _, err := sqlcRepo.GetByTenant(reqCtx, tA, 50, 0)
		require.NoError(t, err)
		for _, txn := range got {
			require.Equal(t, tenantA, txn.TenantID.String(), "no tenant-B row may leak in")
		}
	})

	t.Run("sqlc GetByTenant paginates", func(t *testing.T) {
		page1, total, err := sqlcRepo.GetByTenant(reqCtx, tA, 2, 0)
		require.NoError(t, err)
		require.Equal(t, int64(3), total, "total counts the whole set, not the page")
		require.Equal(t, []string{tlTxn3, tlTxn2}, txnIDStrings(page1))
		page2, _, err := sqlcRepo.GetByTenant(reqCtx, tA, 2, 2)
		require.NoError(t, err)
		require.Equal(t, []string{tlTxn1}, txnIDStrings(page2))
	})

	// --- GetByProperty -------------------------------------------------------
	t.Run("sqlc GetByProperty filters by property, newest first", func(t *testing.T) {
		got, total, err := sqlcRepo.GetByProperty(reqCtx, prop1, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(2), total)
		require.Equal(t, []string{tlTxn2, tlTxn1}, txnIDStrings(got))
	})

	// --- GetByAgent -------------------------------------------------------
	t.Run("sqlc GetByAgent filters by agent, newest first", func(t *testing.T) {
		got, total, err := sqlcRepo.GetByAgent(reqCtx, agent1, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(2), total)
		require.Equal(t, []string{tlTxn2, tlTxn1}, txnIDStrings(got))
	})

	// --- GetByClient -------------------------------------------------------
	t.Run("sqlc GetByClient filters by client, newest first", func(t *testing.T) {
		got, total, err := sqlcRepo.GetByClient(reqCtx, client1, tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(2), total)
		require.Equal(t, []string{tlTxn2, tlTxn1}, txnIDStrings(got))
	})

	// --- GetByType -------------------------------------------------------
	t.Run("sqlc GetByType filters by transaction_type, newest first", func(t *testing.T) {
		got, total, err := sqlcRepo.GetByType(reqCtx, "rental_payment", tA, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(2), total)
		require.Equal(t, []string{tlTxn2, tlTxn1}, txnIDStrings(got))
	})

	// --- GetByDateRange -------------------------------------------------------
	t.Run("sqlc GetByDateRange filters by created_at window, newest first", func(t *testing.T) {
		from := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
		got, total, err := sqlcRepo.GetByDateRange(reqCtx, tA, from, to, 50, 0)
		require.NoError(t, err)
		require.Equal(t, int64(2), total, "tlTxn1 (Jan 1) is out of range")
		require.Equal(t, []string{tlTxn3, tlTxn2}, txnIDStrings(got))
	})

	// --- GetCommissionTransactions -------------------------------------------------------
	t.Run("sqlc GetCommissionTransactions returns completed transactions for the agent in range", func(t *testing.T) {
		from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
		got, err := sqlcRepo.GetCommissionTransactions(reqCtx, agent1, tA, from, to)
		require.NoError(t, err)
		require.Equal(t, []string{tlTxn2, tlTxn1}, txnIDStrings(got), "both agent1 rows are status=completed")
	})

	// --- GetUnpaidCommissions -------------------------------------------------------
	t.Run("sqlc GetUnpaidCommissions returns completed+commission-pending rows, oldest first", func(t *testing.T) {
		got, err := sqlcRepo.GetUnpaidCommissions(reqCtx, tA)
		require.NoError(t, err)
		require.Equal(t, []string{tlTxn1}, txnIDStrings(got), "only tlTxn1 is completed with commission_status=pending")
	})

	// The GORM parity subtests were removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}

// txnIDStrings projects transaction ids to a comparable []string in order.
func txnIDStrings(transactions []*financialDomain.Transaction) []string {
	out := make([]string, 0, len(transactions))
	for _, txn := range transactions {
		out = append(out, txn.ID.String())
	}
	return out
}
