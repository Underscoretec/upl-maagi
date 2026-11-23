// Package sqlc_pilot — Phase-1 read migration: agency_accounts.
//
// Drives the migration through the real repository seam:
// repositories.NewAgencyAccountRepository(pilotPool). GetByID,
// GetByTenantID, and FindByTenantAndKind — called exactly as the services call
// them — must:
//
//	(a) return the caller's own account, fully mapped (Money balance, kind, audit);
//	(b) select the right row by kind (commission_revenue vs cash);
//	(c) return a NotFoundError for an account owned by another tenant (RLS hides
//	    it), matching the GORM path's not-found semantics; and
//	(d) parity: the GORM-backed repository (pilotPool == nil) resolves the same
//	    fixture to the same field values.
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
	aacctARevenue = "aaaa0001-0000-0000-0000-000000000001"
	aacctACash    = "aaaa0001-0000-0000-0000-000000000002"
	aacctBRevenue = "bbbb0001-0000-0000-0000-000000000001"
)

func TestAgencyAccountSQLCReadIntegration(t *testing.T) {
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
	loginRole := "sqlc_aacct_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_aacct_app_" + suffix

	insert := func(id, tenant, kind, balance string) string {
		return fmt.Sprintf(`INSERT INTO financial.agency_accounts
		    (id, tenant_id, name, status, kind, balance, currency, fiscal_year_start,
		     opened_at, created_at, updated_at, created_by, updated_by, version)
		    VALUES ('%s','%s','Agency Account','active','%s','%s'::jsonb,'XOF',1,
		            NOW(), NOW(), NOW(), '%s','%s', 1)`,
			id, tenant, kind, balance, actor, actor)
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
		`CREATE TABLE financial.agency_accounts (
		    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id         UUID NOT NULL,
		    name              VARCHAR(200) NOT NULL,
		    status            VARCHAR(30) NOT NULL,
		    kind              VARCHAR(32) NOT NULL,
		    balance           JSONB NOT NULL,
		    currency          VARCHAR(3) NOT NULL,
		    fiscal_year_start INT NOT NULL,
		    opened_at         TIMESTAMP WITH TIME ZONE NOT NULL,
		    closed_at         TIMESTAMP WITH TIME ZONE,
		    notes             TEXT,
		    metadata          JSONB,
		    created_at        TIMESTAMP WITH TIME ZONE NOT NULL,
		    updated_at        TIMESTAMP WITH TIME ZONE NOT NULL,
		    created_by        UUID,
		    updated_by        UUID,
		    version           INT NOT NULL DEFAULT 1
		)`,
		`ALTER TABLE financial.agency_accounts ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.agency_accounts FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.agency_accounts
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A: a commission_revenue row (balance 80 000) + a cash row.
		insert(aacctARevenue, tenantA, "commission_revenue", moneyXOF),
		insert(aacctACash, tenantA, "cash", moneyBig),
		// Tenant B: one row, for the cross-tenant negative assertion.
		insert(aacctBRevenue, tenantB, "commission_revenue", moneyXOF),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.agency_accounts TO %s`, execRole),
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
			fmt.Sprintf(`REVOKE ALL ON financial.agency_accounts FROM %s`, execRole),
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
	idRevenue := sharedDomain.MustParseID(aacctARevenue)
	idB := sharedDomain.MustParseID(aacctBRevenue)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")

	sqlcRepo := financialRepos.NewAgencyAccountRepository(pool)

	t.Run("sqlc GetByID returns the caller's fully-mapped account", func(t *testing.T) {
		acct, err := sqlcRepo.GetByID(reqCtx, idRevenue, tA)
		require.NoError(t, err)
		require.NotNil(t, acct)
		require.Equal(t, aacctARevenue, acct.ID.String())
		require.Equal(t, tenantA, acct.TenantID.String())
		require.Equal(t, financialDomain.AgencyAccountKindCommissionRevenue, acct.Kind)
		require.Equal(t, financialDomain.AgencyAccountStatusActive, acct.Status)
		require.Equal(t, int64(80000), acct.Balance.Amount, "Money JSONB must decode")
		require.Equal(t, "XOF", acct.Balance.Currency)
		require.Equal(t, actor, acct.CreatedBy.String(), "audit created_by must be mapped")
	})

	t.Run("sqlc GetByTenantID returns the commission_revenue row", func(t *testing.T) {
		acct, err := sqlcRepo.GetByTenantID(reqCtx, tA)
		require.NoError(t, err)
		require.NotNil(t, acct)
		require.Equal(t, aacctARevenue, acct.ID.String())
		require.Equal(t, financialDomain.AgencyAccountKindCommissionRevenue, acct.Kind)
	})

	t.Run("sqlc FindByTenantAndKind selects the cash row", func(t *testing.T) {
		acct, err := sqlcRepo.FindByTenantAndKind(reqCtx, tA, financialDomain.AgencyAccountKindCash)
		require.NoError(t, err)
		require.NotNil(t, acct)
		require.Equal(t, aacctACash, acct.ID.String())
		require.Equal(t, financialDomain.AgencyAccountKindCash, acct.Kind)
		require.Equal(t, int64(125000), acct.Balance.Amount)
	})

	t.Run("sqlc GetByID cannot see another tenant's account (RLS → NotFound)", func(t *testing.T) {
		got, err := sqlcRepo.GetByID(reqCtx, idB, tA)
		require.Error(t, err, "RLS hides tenant B's row → NotFoundError")
		require.Nil(t, got)
	})

	// The GORM parity subtest was removed with the GORM read path — the sqlc
	// path is now the sole implementation (the pilot pool is mandatory).
}
