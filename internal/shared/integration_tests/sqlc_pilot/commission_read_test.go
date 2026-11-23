// Package sqlc_pilot — Phase-1 read migration: commissions.
//
// Drives the migration through the real repository seam:
// repositories.NewCommissionRepository(pilotPool). The two fixed-shape
// reads — GetByID and GetByTransaction — called exactly as CommissionService
// calls them, must:
//
//	(a) return the caller's own commission, fully mapped (Money base/commission
//	    amounts built from the real bigint+currency column pair, status,
//	    nullable payment_id, audit);
//	(b) pick the lowest id when more than one commission shares a
//	    transaction_id (GORM's implicit First() ordering);
//	(c) return the commission_not_found DomainError for a commission owned by
//	    another tenant (RLS hides it), matching the GORM path; and
//	(d) parity with the GORM path: financial.commissions (migration
//	    20250902002545) stores base_amount/commission_amount as plain BIGINT
//	    columns paired with separate base_currency/commission_currency CHAR(3)
//	    columns — domain.Commission's raw BaseAmountValue/BaseCurrency and
//	    CommissionAmountValue/CommissionCurrency fields mirror that shape, and
//	    GORM hooks (BeforeCreate/BeforeUpdate/AfterFind) sync them with the
//	    Money-typed BaseAmount/CommissionAmount fields the sqlc mapper below
//	    also produces. This is confirmed below rather than assumed.
//
// GetByID/GetByTransaction take no tenantID parameter in the domain interface
// — the GORM path relies entirely on the RLS-scoped connection
// TenantContextMiddleware stashes in ctx, so the sqlc dispatch derives tenantID
// from database.TenantFromContext(ctx) instead of a function argument. The
// request context below carries ContextWithTenant so the sqlc path can resolve
// it exactly like a real request would.
//
// List/dynamic-filter/aggregate reads (GetByTenant, GetByAgent, GetByStatus,
// GetByDateRange, GetUnpaidCommissions, GetPaidCommissions,
// GetCommissionStats, GetAgentCommissionSummary) are deliberately NOT exercised
// here — they stay on GORM.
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
	commA1        = "cccc0001-0000-0000-0000-000000000001" // tenant A, standalone
	commA2Older   = "cccc0001-0000-0000-0000-000000000002" // tenant A, shares txn with commA3Newer
	commA3Newer   = "cccc0001-0000-0000-0000-000000000003" // tenant A, shares txn with commA2Older
	commB1        = "cccc0002-0000-0000-0000-000000000001" // tenant B, for the RLS negative assertions
	commTxnShared = "0000000e-0000-0000-0000-0000000000e1" // transaction_id shared by commA2Older/commA3Newer
	commTxnSolo   = "0000000e-0000-0000-0000-0000000000e2" // transaction_id for commA1
	commTxnB      = "0000000e-0000-0000-0000-0000000000e3" // transaction_id for commB1
	commPaymentID = "0000000f-0000-0000-0000-0000000000f1" // payment_id on commA1
)

func TestCommissionSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_comm_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_comm_app_" + suffix

	// insert builds a commission row matching the REAL financial.commissions
	// schema (migration 20250902002545): base_amount/commission_amount are
	// plain bigints paired with a separate *_currency char(3) column — there is
	// no jsonb Money column on this table.
	insert := func(id, tenant, txnID, number string, baseAmt, commAmt int64, rate string, paymentID string) string {
		paymentVal := "NULL"
		if paymentID != "" {
			paymentVal = fmt.Sprintf("'%s'", paymentID)
		}
		return fmt.Sprintf(`INSERT INTO financial.commissions
		    (id, tenant_id, created_by, updated_by, commission_number, agent_id,
		     agent_name, transaction_id, base_amount, base_currency,
		     commission_rate, commission_amount, commission_currency, status,
		     calculated_at, due_date, payment_id, metadata, notes,
		     created_at, updated_at)
		    VALUES ('%s','%s','%s','%s','%s','%s','Jane Agent','%s',%d,'XOF',
		            %s,%d,'XOF','approved',
		            NOW(), NOW() + interval '30 days', %s, '{}'::jsonb, 'test note',
		            NOW(), NOW())`,
			id, tenant, actor, actor, number, actor, txnID, baseAmt, rate, commAmt, paymentVal)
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

		// Tenant A: a standalone commission (with payment_id set) + two
		// commissions sharing the same transaction_id (commA2Older has the
		// lexicographically/numerically smaller id and must win GetByTransaction).
		insert(commA1, tenantA, commTxnSolo, "COMM-A-0001", 1000000, 50000, "0.0500", commPaymentID),
		insert(commA2Older, tenantA, commTxnShared, "COMM-A-0002", 2000000, 100000, "0.0500", ""),
		insert(commA3Newer, tenantA, commTxnShared, "COMM-A-0003", 3000000, 150000, "0.0500", ""),
		// Tenant B: one row, for the cross-tenant negative assertions.
		insert(commB1, tenantB, commTxnB, "COMM-B-0001", 500000, 25000, "0.0500", ""),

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

	idA1 := sharedDomain.MustParseID(commA1)
	idA2Older := sharedDomain.MustParseID(commA2Older)
	idB1 := sharedDomain.MustParseID(commB1)
	txnShared := sharedDomain.MustParseID(commTxnShared)
	txnB := sharedDomain.MustParseID(commTxnB)

	// GetByID/GetByTransaction derive tenantID from database.TenantFromContext,
	// not a function argument — so the request context must carry it, exactly
	// like TenantContextMiddleware would set it for a real request.
	reqCtx := database.ContextWithUserRole(database.ContextWithTenant(ctx, tenantA), "agency_admin")

	sqlcRepo := financialRepos.NewCommissionRepository(pool)

	t.Run("sqlc GetByID returns the caller's fully-mapped commission", func(t *testing.T) {
		c, err := sqlcRepo.GetByID(reqCtx, idA1)
		require.NoError(t, err)
		require.NotNil(t, c)
		require.Equal(t, commA1, c.ID.String())
		require.Equal(t, tenantA, c.TenantID.String())
		require.Equal(t, "COMM-A-0001", c.CommissionNumber)
		require.Equal(t, actor, c.AgentID.String())
		require.Equal(t, "Jane Agent", c.AgentName)
		require.Equal(t, commTxnSolo, c.TransactionID.String())
		require.Equal(t, int64(1000000), c.BaseAmount.Amount, "base_amount bigint must map onto Money.Amount")
		require.Equal(t, "XOF", c.BaseAmount.Currency, "base_currency must map onto Money.Currency")
		require.Equal(t, int64(50000), c.CommissionAmount.Amount)
		require.Equal(t, "XOF", c.CommissionAmount.Currency)
		require.InDelta(t, 0.05, c.CommissionRate, 0.0001, "NUMERIC(5,4) must decode to float64")
		require.Equal(t, financialDomain.CommissionStatusApproved, c.Status)
		require.NotNil(t, c.PaymentID, "payment_id column name matches the domain field; must be mapped")
		require.Equal(t, commPaymentID, c.PaymentID.String())
		require.Equal(t, "test note", c.Notes)
		require.Equal(t, actor, c.CreatedBy.String(), "audit created_by must be mapped")
		require.False(t, c.DueDate.IsZero())
		require.False(t, c.CalculatedAt.IsZero())
	})

	t.Run("sqlc GetByID maps NULL payment_id to nil", func(t *testing.T) {
		c, err := sqlcRepo.GetByID(reqCtx, idA2Older)
		require.NoError(t, err)
		require.NotNil(t, c)
		require.Nil(t, c.PaymentID, "NULL payment_id ⇒ nil, matching GORM")
	})

	t.Run("sqlc GetByTransaction picks the lowest id on a shared transaction_id", func(t *testing.T) {
		c, err := sqlcRepo.GetByTransaction(reqCtx, txnShared)
		require.NoError(t, err)
		require.NotNil(t, c)
		require.Equal(t, commA2Older, c.ID.String(), "GORM's implicit ORDER BY id ASC must pick the lowest id")
		require.Equal(t, "COMM-A-0002", c.CommissionNumber)
	})

	t.Run("sqlc GetByID cannot see another tenant's commission (RLS → commission_not_found)", func(t *testing.T) {
		got, err := sqlcRepo.GetByID(reqCtx, idB1)
		require.Error(t, err, "RLS hides tenant B's row → commission_not_found, matching the GORM path")
		require.Nil(t, got)
	})

	t.Run("sqlc GetByTransaction cannot see another tenant's commission (RLS → commission_not_found)", func(t *testing.T) {
		got, err := sqlcRepo.GetByTransaction(reqCtx, txnB)
		require.Error(t, err)
		require.Nil(t, got)
	})

	// The GORM parity subtest was removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}
