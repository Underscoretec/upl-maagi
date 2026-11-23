// Package financial_rls holds RLS-enforcement regression tests for the
// invoice-first financial tables added in the invoice-projection work:
// financial.payment_allocations and financial.renter_credit_entries.
//
// Lives as a subpackage of integration_tests so it can reuse the existing
// testcontainers framework (SetupTestDatabase from the parent package)
// while getting its own test binary — the same isolation reason documented
// in the sibling role_parity package.
//
// Why a non-superuser login role is mandatory here: RLS (even with FORCE)
// is bypassed by superusers and by roles with BYPASSRLS. The testcontainer's
// bootstrap user (testuser) is a superuser, so seeding runs through it, but
// every ENFORCEMENT assertion runs on a second connection authenticated as a
// plain NOSUPERUSER login role. Without that, the policies would appear to do
// nothing and the test would be worthless.
package financial_rls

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

// Fixed identifiers used across the scaffold. Distinct, well-formed UUIDs so
// assertions can reason about exactly which tenant's rows are visible.
const (
	tenantA = "11111111-1111-1111-1111-111111111111"
	tenantB = "22222222-2222-2222-2222-222222222222"

	invoiceA = "aaaaaaaa-0000-0000-0000-000000000001"
	invoiceB = "bbbbbbbb-0000-0000-0000-000000000001"

	allocA = "a10c0000-0000-0000-0000-00000000000a"
	allocB = "a10c0000-0000-0000-0000-00000000000b"

	creditA = "c8ed0000-0000-0000-0000-00000000000a"
	creditB = "c8ed0000-0000-0000-0000-00000000000b"

	actor    = "0000000a-0000-0000-0000-0000000000ac"
	moneyXOF = `{"amount": 80000, "currency": "XOF"}`
)

// TestFinancialTablesRLSEnforcementIntegration proves that the tenant_isolation
// RLS policies on financial.payment_allocations and financial.renter_credit_entries
// actually isolate tenants for a non-privileged role:
//   - reads only ever return the current tenant's rows;
//   - a cross-tenant INSERT is rejected by the policy's WITH CHECK;
//   - a same-tenant INSERT succeeds;
//   - with no tenant context set, app.current_tenant() is NULL and zero rows
//     are visible (fail-closed, not fail-open).
//
// The `Integration` suffix makes `make test-integration`'s `-run "Integration"`
// filter pick it up without Makefile changes.
func TestFinancialTablesRLSEnforcementIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	testDB, err := sit.SetupBareTestDatabase(ctx)
	require.NoError(t, err, "failed to start test postgres container")
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB := testDB.SQL

	loginRole := "fin_rls_login_" + fmt.Sprintf("%d", time.Now().UnixNano())
	loginPwd := "pwd_" + loginRole

	// ---- Setup as the container superuser (testuser) -----------------------
	// The DDL for the two tables and the app.current_tenant() helper mirror the
	// production migrations (20260803154531_create_payment_allocations.sql,
	// 20260805014942_create_renter_credit_entries.sql,
	// 20260312000001_create_app_helper_functions.sql). One statement per Exec
	// so a failure points at the exact line.
	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,

		// app.current_tenant() — SECURITY DEFINER helper read by the policies.
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid
		    LANGUAGE sql STABLE SECURITY DEFINER
		    SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,

		// Minimal financial.invoices stub to satisfy the payment_allocations FK.
		// Deliberately no RLS: it is only a dependency for the FK check, not the
		// subject under test.
		`CREATE TABLE financial.invoices (id UUID PRIMARY KEY, tenant_id UUID NOT NULL)`,

		// payment_allocations — real DDL + RLS.
		`CREATE TABLE financial.payment_allocations (
		    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id   UUID NOT NULL,
		    payment_id  UUID NOT NULL,
		    invoice_id  UUID NOT NULL REFERENCES financial.invoices(id) ON DELETE CASCADE,
		    amount      JSONB NOT NULL,
		    applied_at  TIMESTAMP WITH TIME ZONE NOT NULL,
		    method      VARCHAR(50),
		    receipt_ref VARCHAR(255),
		    created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		    updated_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		    created_by  UUID NOT NULL,
		    updated_by  UUID NOT NULL,
		    CONSTRAINT uq_payment_allocation UNIQUE (payment_id, invoice_id)
		)`,
		`ALTER TABLE financial.payment_allocations ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.payment_allocations FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.payment_allocations
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// renter_credit_entries — real DDL + RLS.
		`CREATE TABLE financial.renter_credit_entries (
		    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id         UUID NOT NULL,
		    client_id         UUID NOT NULL,
		    amount            JSONB NOT NULL,
		    reason            VARCHAR(255),
		    source_payment_id UUID,
		    created_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		    updated_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		    created_by        UUID NOT NULL,
		    updated_by        UUID NOT NULL
		)`,
		`ALTER TABLE financial.renter_credit_entries ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.renter_credit_entries FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.renter_credit_entries
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Seed one row per tenant in each table (as superuser → bypasses RLS).
		fmt.Sprintf(`INSERT INTO financial.invoices (id, tenant_id) VALUES ('%s','%s'), ('%s','%s')`,
			invoiceA, tenantA, invoiceB, tenantB),
		fmt.Sprintf(`INSERT INTO financial.payment_allocations
		    (id, tenant_id, payment_id, invoice_id, amount, applied_at, created_by, updated_by)
		    VALUES ('%s','%s', uuid_generate_v4(), '%s', '%s', NOW(), '%s','%s')`,
			allocA, tenantA, invoiceA, moneyXOF, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.payment_allocations
		    (id, tenant_id, payment_id, invoice_id, amount, applied_at, created_by, updated_by)
		    VALUES ('%s','%s', uuid_generate_v4(), '%s', '%s', NOW(), '%s','%s')`,
			allocB, tenantB, invoiceB, moneyXOF, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.renter_credit_entries
		    (id, tenant_id, client_id, amount, created_by, updated_by)
		    VALUES ('%s','%s', uuid_generate_v4(), '%s', '%s','%s')`,
			creditA, tenantA, moneyXOF, actor, actor),
		fmt.Sprintf(`INSERT INTO financial.renter_credit_entries
		    (id, tenant_id, client_id, amount, created_by, updated_by)
		    VALUES ('%s','%s', uuid_generate_v4(), '%s', '%s','%s')`,
			creditB, tenantB, moneyXOF, actor, actor),

		// Non-superuser login role — RLS applies to it (no BYPASSRLS).
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON
		    financial.payment_allocations, financial.renter_credit_entries, financial.invoices TO %s`, loginRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.60q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.payment_allocations, financial.renter_credit_entries,
			    financial.invoices FROM %s`, loginRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, loginRole),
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

	// Pin a single connection so the session-level tenant GUC set via
	// set_config persists across every assertion (database/sql would otherwise
	// scatter statements across pooled connections).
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
		require.Equal(t, 1, count(t, "financial.payment_allocations"),
			"tenant A must see only its own payment_allocations row")
		require.Equal(t, 1, count(t, "financial.renter_credit_entries"),
			"tenant A must see only its own renter_credit_entries row")

		// The one visible row must actually belong to tenant A.
		var seen string
		require.NoError(t, conn.QueryRowContext(ctx,
			"SELECT tenant_id::text FROM financial.payment_allocations").Scan(&seen))
		require.Equal(t, tenantA, seen)
	})

	t.Run("cross-tenant INSERT is rejected by WITH CHECK", func(t *testing.T) {
		setTenant(t, tenantA) // context is A...
		_, err := conn.ExecContext(ctx, `INSERT INTO financial.payment_allocations
		    (tenant_id, payment_id, invoice_id, amount, applied_at, created_by, updated_by)
		    VALUES ($1, uuid_generate_v4(), $2, $3::jsonb, NOW(), $4, $4)`,
			tenantB /* ...but row claims B */, invoiceB, moneyXOF, actor)
		require.Error(t, err, "inserting a row for a different tenant must be blocked")
		require.Contains(t, strings.ToLower(err.Error()), "row-level security",
			"expected an RLS WITH CHECK violation, got: %v", err)
	})

	t.Run("same-tenant INSERT succeeds", func(t *testing.T) {
		setTenant(t, tenantA)
		_, err := conn.ExecContext(ctx, `INSERT INTO financial.payment_allocations
		    (tenant_id, payment_id, invoice_id, amount, applied_at, created_by, updated_by)
		    VALUES ($1, uuid_generate_v4(), $2, $3::jsonb, NOW(), $4, $4)`,
			tenantA, invoiceA, moneyXOF, actor)
		require.NoError(t, err, "inserting a row for the current tenant must succeed")
		require.Equal(t, 2, count(t, "financial.payment_allocations"),
			"tenant A should now see its original row plus the new one")
	})

	t.Run("switching tenant hides the other tenant's rows", func(t *testing.T) {
		setTenant(t, tenantB)
		require.Equal(t, 1, count(t, "financial.payment_allocations"),
			"tenant B must not see tenant A's rows (including A's new insert)")
		require.Equal(t, 1, count(t, "financial.renter_credit_entries"))
	})

	t.Run("no tenant context fails closed (zero rows)", func(t *testing.T) {
		setTenant(t, "") // app.current_tenant() -> NULL
		require.Equal(t, 0, count(t, "financial.payment_allocations"),
			"with no tenant context, RLS must expose zero rows, not all rows")
		require.Equal(t, 0, count(t, "financial.renter_credit_entries"))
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
