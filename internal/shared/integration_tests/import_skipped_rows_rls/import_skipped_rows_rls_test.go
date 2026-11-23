// Package import_skipped_rows_rls holds the RLS-enforcement regression test for
// import.import_skipped_rows (added so the UI can view/download the
// rows an import intentionally SKIPPED, the same way it already can for failed
// rows). The table is written through the pgx pilot pool via RunInTenantTx, so
// its tenant_isolation policy is the only thing standing between one agency's
// skip diagnostics and another's — this test proves that fence holds.
//
// Lives as a subpackage of integration_tests so it reuses the existing
// testcontainers framework (SetupTestDatabase from the parent package) while
// getting its own test binary — the same isolation reason documented in the
// sibling financial_rls / role_parity packages.
//
// Why a non-superuser login role is mandatory here: RLS (even with FORCE) is
// bypassed by superusers and by roles with BYPASSRLS. The testcontainer's
// bootstrap user is a superuser, so seeding runs through it, but every
// ENFORCEMENT assertion runs on a second connection authenticated as a plain
// NOSUPERUSER login role. Without that, the policy would appear to do nothing
// and the test would be worthless — which is exactly the "dev-DB smoke done with
// testcontainers" the feature needed (no live dev DB required).
package import_skipped_rows_rls

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	sit "maagi/internal/shared/integration_tests"
)

// Fixed, well-formed identifiers so assertions can reason about exactly which
// tenant's rows are visible.
const (
	tenantA = "11111111-1111-1111-1111-111111111111"
	tenantB = "22222222-2222-2222-2222-222222222222"

	jobA = "aaaaaaaa-0000-0000-0000-000000000001"
	jobB = "bbbbbbbb-0000-0000-0000-000000000001"

	skipA = "5c1b0000-0000-0000-0000-00000000000a"
	skipB = "5c1b0000-0000-0000-0000-00000000000b"
)

// TestImportSkippedRowsRLSEnforcementIntegration proves the tenant_isolation
// policy on import.import_skipped_rows isolates tenants for a
// non-privileged role:
//   - reads only ever return the current tenant's rows;
//   - a cross-tenant INSERT is rejected by the policy (USING doubles as WITH CHECK);
//   - a same-tenant INSERT succeeds;
//   - with no tenant context set, app.current_tenant() is NULL and zero rows are
//     visible (fail-closed, not fail-open);
//   - the non-superuser role actually holds the DML grants the migration issues.
//
// The `Integration` suffix makes `make test-integration`'s `-run "Integration"`
// filter pick it up without Makefile changes.
func TestImportSkippedRowsRLSEnforcementIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	testDB, err := sit.SetupBareTestDatabase(ctx)
	require.NoError(t, err, "failed to start test postgres container")
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB := testDB.SQL

	loginRole := "isr_rls_login_" + fmt.Sprintf("%d", time.Now().UnixNano())
	loginPwd := "pwd_" + loginRole

	// ---- Setup as the container superuser ----------------------------------
	// DDL mirrors the production migrations:
	//   20260913233316_create_import_skipped_rows.sql (subject under test)
	//   20260312000001 app.current_tenant() helper.
	// One statement per Exec so a failure points at the exact line.
	setup := []string{
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS import`,

		// app.current_tenant() — SECURITY DEFINER helper read by the policy.
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid
		    LANGUAGE sql STABLE SECURITY DEFINER
		    SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,

		// Minimal import_jobs stub to satisfy the job_id FK. Not the subject
		// under test, so no RLS — only a dependency for the FK check.
		`CREATE TABLE import.import_jobs (id UUID PRIMARY KEY, tenant_id UUID NOT NULL)`,

		// import_skipped_rows — real DDL + RLS (matches the migration).
		`CREATE TABLE import.import_skipped_rows (
		    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
		    tenant_id   UUID        NOT NULL,
		    job_id      UUID        NOT NULL REFERENCES import.import_jobs(id) ON DELETE CASCADE,
		    row_number  INTEGER     NOT NULL,
		    identifier  TEXT        NOT NULL DEFAULT '',
		    reason      TEXT        NOT NULL DEFAULT '',
		    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE import.import_skipped_rows ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE import.import_skipped_rows FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON import.import_skipped_rows
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Seed one job + one skipped row per tenant (as superuser → bypasses RLS).
		fmt.Sprintf(`INSERT INTO import.import_jobs (id, tenant_id) VALUES ('%s','%s'), ('%s','%s')`,
			jobA, tenantA, jobB, tenantB),
		fmt.Sprintf(`INSERT INTO import.import_skipped_rows
		    (id, tenant_id, job_id, row_number, identifier, reason)
		    VALUES ('%s','%s','%s', 2, 'owner-a@example.com', 'duplicate')`,
			skipA, tenantA, jobA),
		fmt.Sprintf(`INSERT INTO import.import_skipped_rows
		    (id, tenant_id, job_id, row_number, identifier, reason)
		    VALUES ('%s','%s','%s', 5, 'owner-b@example.com', 'duplicate')`,
			skipB, tenantB, jobB),

		// Non-superuser login role — RLS applies to it (no BYPASSRLS).
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, import TO %s`, loginRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON
		    import.import_skipped_rows, import.import_jobs TO %s`, loginRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.60q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON import.import_skipped_rows,
			    import.import_jobs FROM %s`, loginRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, import FROM %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, loginRole),
		} {
			_, _ = adminDB.ExecContext(ctx, stmt)
		}
	}()

	// ---- Connect as the NON-superuser login role ---------------------------
	loginDSN := substituteUserPassword(testDB.DSN, loginRole, loginPwd)
	loginDB, err := sql.Open("postgres", loginDSN)
	require.NoError(t, err)
	defer loginDB.Close()
	require.NoError(t, loginDB.Ping(), "could not authenticate as %s", loginRole)

	// Pin a single connection so the session-level tenant GUC set via set_config
	// persists across every assertion (database/sql would otherwise scatter
	// statements across pooled connections). RunInTenantTx sets the same GUC
	// tx-locally in production; pinning is the test-side equivalent.
	conn, err := loginDB.Conn(ctx)
	require.NoError(t, err)
	defer conn.Close()

	setTenant := func(t *testing.T, tenant string) {
		t.Helper()
		_, err := conn.ExecContext(ctx, "SELECT set_config('app.current_tenant_id', $1, false)", tenant)
		require.NoError(t, err, "set_config for tenant context should succeed")
	}
	count := func(t *testing.T, table string) int {
		t.Helper()
		var n int
		require.NoError(t, conn.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&n))
		return n
	}

	t.Run("reads are scoped to the current tenant", func(t *testing.T) {
		setTenant(t, tenantA)
		require.Equal(t, 1, count(t, "import.import_skipped_rows"),
			"tenant A must see only its own skipped row")

		var seenTenant, seenReason string
		require.NoError(t, conn.QueryRowContext(ctx,
			"SELECT tenant_id::text, reason FROM import.import_skipped_rows").
			Scan(&seenTenant, &seenReason))
		require.Equal(t, tenantA, seenTenant)
		require.Equal(t, "duplicate", seenReason)
	})

	t.Run("cross-tenant INSERT is rejected by the policy", func(t *testing.T) {
		setTenant(t, tenantA) // context is A...
		_, err := conn.ExecContext(ctx, `INSERT INTO import.import_skipped_rows
		    (tenant_id, job_id, row_number, identifier, reason)
		    VALUES ($1, $2, 9, 'x', 'duplicate')`,
			tenantB /* ...but row claims B */, jobB)
		require.Error(t, err, "inserting a skipped row for a different tenant must be blocked")
		require.Contains(t, strings.ToLower(err.Error()), "row-level security",
			"expected an RLS policy violation, got: %v", err)
	})

	t.Run("same-tenant INSERT succeeds", func(t *testing.T) {
		setTenant(t, tenantA)
		_, err := conn.ExecContext(ctx, `INSERT INTO import.import_skipped_rows
		    (tenant_id, job_id, row_number, identifier, reason)
		    VALUES ($1, $2, 3, 'owner-a2@example.com', 'validate-only')`,
			tenantA, jobA)
		require.NoError(t, err, "inserting a skipped row for the current tenant must succeed")
		require.Equal(t, 2, count(t, "import.import_skipped_rows"),
			"tenant A should now see its original row plus the new one")
	})

	t.Run("switching tenant hides the other tenant's rows", func(t *testing.T) {
		setTenant(t, tenantB)
		require.Equal(t, 1, count(t, "import.import_skipped_rows"),
			"tenant B must not see tenant A's rows (including A's new insert)")
	})

	t.Run("no tenant context fails closed (zero rows)", func(t *testing.T) {
		setTenant(t, "") // app.current_tenant() -> NULL
		require.Equal(t, 0, count(t, "import.import_skipped_rows"),
			"with no tenant context, RLS must expose zero rows, not all rows")
	})
}

// substituteUserPassword swaps the user= and password= fields of a
// space-separated key=value DSN, leaving every other field untouched. Used to
// derive the NOSUPERUSER-login DSN from the testcontainer's superuser DSN.
func substituteUserPassword(baseDSN, newUser, newPwd string) string {
	parts := strings.Split(baseDSN, " ")
	for i, kv := range parts {
		switch {
		case strings.HasPrefix(kv, "user="):
			parts[i] = "user=" + newUser
		case strings.HasPrefix(kv, "password="):
			parts[i] = "password=" + newPwd
		}
	}
	return strings.Join(parts, " ")
}
