//go:build integration

// Phase-2 test: the per-request pgx unit of work (database.PgxUoW).
//
// Proves the mechanism TenantContextMiddleware relies on: one lazily-opened,
// tenant-scoped pgx tx that a handler shares for a request —
//   - lazy: no tx until Tx()/RequestTx() is called;
//   - RLS-scoped: writes land under the caller's tenant, invisible to others;
//   - commit persists, rollback discards;
//   - fail-closed on an empty tenant;
//   - RequestTx resolves the UoW from context (and errors without one).
package sqlc_pilot

import (
	"context"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/infrastructure/database"
)

const (
	uowRowA = "eeee0001-0000-0000-0000-000000000001"
	uowRowB = "eeee0001-0000-0000-0000-000000000002"
)

func TestPgxUnitOfWorkIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	ctx := context.Background()
	testDB, err := setupBarePilotDB(t, ctx)
	require.NoError(t, err)
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB, err := testDB.DB.DB()
	require.NoError(t, err)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	loginRole := "uow_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "uow_app_" + suffix

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.uow_probe (
		    id UUID PRIMARY KEY, tenant_id UUID NOT NULL, note TEXT NOT NULL
		)`,
		`ALTER TABLE financial.uow_probe ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.uow_probe FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.uow_probe
		    FOR ALL USING (tenant_id = app.current_tenant())
		    WITH CHECK (tenant_id = app.current_tenant())`,
		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.uow_probe TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.60q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.uow_probe FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, execRole),
		} {
			_, _ = adminDB.ExecContext(ctx, stmt)
		}
	}()

	prev := database.GetExecutionRole()
	database.SetExecutionRole(execRole)
	defer database.SetExecutionRole(prev)

	loginDSN := substituteUserPassword(testDB.DSN, loginRole, loginPwd)
	pool, err := database.NewPilotPgxPool(ctx, loginDSN)
	require.NoError(t, err)
	defer pool.Close()

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")

	countProbe := func(tenant, id string) int {
		uow := database.NewPgxUoW(pool, tenant, "agency_admin")
		tx, err := uow.Tx(reqCtx)
		require.NoError(t, err)
		var n int
		require.NoError(t, tx.QueryRow(reqCtx, "SELECT count(*) FROM financial.uow_probe WHERE id=$1", id).Scan(&n))
		require.NoError(t, uow.Commit(reqCtx))
		return n
	}

	t.Run("lazy: no tx until first use; commit without open is a no-op", func(t *testing.T) {
		uow := database.NewPgxUoW(pool, tenantA, "agency_admin")
		require.False(t, uow.Opened())
		require.NoError(t, uow.Commit(reqCtx)) // no-op
		require.NoError(t, uow.Rollback(reqCtx))
	})

	t.Run("commit persists, RLS-scoped to the tenant", func(t *testing.T) {
		uow := database.NewPgxUoW(pool, tenantA, "agency_admin")
		tx, err := uow.Tx(reqCtx)
		require.NoError(t, err)
		require.True(t, uow.Opened())
		_, err = tx.Exec(reqCtx, "INSERT INTO financial.uow_probe (id, tenant_id, note) VALUES ($1,$2,$3)", uowRowA, tenantA, "hello")
		require.NoError(t, err)
		require.NoError(t, uow.Commit(reqCtx))

		require.Equal(t, 1, countProbe(tenantA, uowRowA), "committed row visible to its tenant")
		require.Equal(t, 0, countProbe(tenantB, uowRowA), "another tenant cannot see it (RLS)")
	})

	t.Run("rollback discards the write", func(t *testing.T) {
		uow := database.NewPgxUoW(pool, tenantA, "agency_admin")
		tx, err := uow.Tx(reqCtx)
		require.NoError(t, err)
		_, err = tx.Exec(reqCtx, "INSERT INTO financial.uow_probe (id, tenant_id, note) VALUES ($1,$2,$3)", uowRowB, tenantA, "discard-me")
		require.NoError(t, err)
		require.NoError(t, uow.Rollback(reqCtx))

		require.Equal(t, 0, countProbe(tenantA, uowRowB), "rolled-back row must not persist")
	})

	t.Run("fail-closed on empty tenant", func(t *testing.T) {
		uow := database.NewPgxUoW(pool, "", "agency_admin")
		_, err := uow.Tx(reqCtx)
		require.Error(t, err, "empty tenant must refuse to open an unscoped tx")
	})

	t.Run("RequestTx resolves the UoW from context", func(t *testing.T) {
		uow := database.NewPgxUoW(pool, tenantA, "agency_admin")
		rctx := database.WithPgxUoW(reqCtx, uow)
		tx, err := database.RequestTx(rctx)
		require.NoError(t, err)
		require.NotNil(t, tx)
		require.True(t, uow.Opened())
		require.NoError(t, uow.Rollback(reqCtx))

		_, err = database.RequestTx(reqCtx) // no UoW in this context
		require.Error(t, err, "RequestTx must error when there is no unit of work in context")
	})
}
