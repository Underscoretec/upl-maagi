// Package role_parity holds regression tests for dev/prod role parity
// invariants. Lives as a subpackage of integration_tests so it can
// import the existing testcontainers framework (SetupTestDatabase from
// the parent package) without inheriting the parent's existing
// test-binary import cycle:
//
//   integration_tests/*_test.go
//     -> user/infrastructure/repositories
//       -> integration_test_setup.go imports integration_tests = cycle
//
// A subpackage gets its own test binary, isolated from that cycle.
package role_parity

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

// TestNOINHERITSetRoleRequiredIntegration pins the Postgres invariant
// that hid PR #545 in dev: a NOINHERIT LOGIN role granted membership in
// some NOLOGIN execution role cannot read tables that the execution role
// has SELECT on — unless an explicit SET ROLE is issued on the session
// first. RESET ROLE returns the session to the un-inherited state and
// the permission disappears again.
//
// In production, the Vault dynamic-DB user is NOINHERIT. The API
// connection pool authenticates as that user, then a GORM connect-
// callback SETs ROLE to app_user on every connection so the rest of
// the session inherits app_user's grants (see
// `internal/shared/infrastructure/database/tenant_context.go`:
// SetExecutionRole / RunInBackgroundRLSContext / RunInSystemContext).
//
// PR #545's reconciler used a raw GORM tx that bypassed that callback.
// Postgres returned "permission denied for schema tenant" because the
// NOINHERIT user had no transitive access. Dev never caught it — dev's
// runtime user was the superuser (maagi_user), which has BYPASSRLS +
// every grant.
//
// Reuses the existing testcontainers framework via
// sit.SetupTestDatabase — same path every other integration test in
// this repo uses. Naming the function with the `Integration` suffix
// makes it picked up by `make test-integration`'s `-run "Integration"`
// filter without further Makefile gymnastics.
//
// Test isolation: each run gets its own uniquely-suffixed schema +
// role pair so concurrent runs (and re-runs on a reused container in
// future) don't collide.
func TestNOINHERITSetRoleRequiredIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	testDB, err := sit.SetupBareTestDatabase(ctx)
	require.NoError(t, err, "failed to start test postgres container")
	defer func() {
		_ = testDB.Container.Terminate(ctx)
	}()

	adminDB := testDB.SQL

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	var (
		schema     = "phase6_" + suffix
		loginRole  = "phase6_login_" + suffix
		memberRole = "phase6_role_" + suffix
		loginPwd   = "pwd_" + suffix
	)

	// Setup runs as the container's superuser (testuser). One statement
	// per Exec so a failure points at the right line.
	for _, stmt := range []string{
		fmt.Sprintf("CREATE SCHEMA %s", schema),
		fmt.Sprintf("CREATE TABLE %s.t (id INT PRIMARY KEY, v TEXT)", schema),
		fmt.Sprintf("INSERT INTO %s.t (id, v) VALUES (1, 'hello')", schema),
		fmt.Sprintf("CREATE ROLE %s NOLOGIN", memberRole),
		fmt.Sprintf("GRANT USAGE ON SCHEMA %s TO %s", schema, memberRole),
		fmt.Sprintf("GRANT SELECT ON %s.t TO %s", schema, memberRole),
		fmt.Sprintf("CREATE ROLE %s LOGIN NOINHERIT PASSWORD '%s'", loginRole, loginPwd),
		// USAGE on the schema is granted directly to the login role so
		// the failure we trigger below is "permission denied for table",
		// not "permission denied for schema" — pins the SET ROLE point.
		fmt.Sprintf("GRANT USAGE ON SCHEMA %s TO %s", schema, loginRole),
		// NOINHERIT membership: WITH INHERIT FALSE makes the no-inherit
		// behaviour explicit and self-documenting (Postgres would already
		// honour the recipient's NOINHERIT). SET TRUE allows SET ROLE.
		fmt.Sprintf("GRANT %s TO %s WITH INHERIT FALSE, SET TRUE", memberRole, loginRole),
	} {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%q): %v", stmt, err)
		}
	}

	// Best-effort teardown — runs even on t.Fatal since require.* uses
	// t.FailNow which honours defers. Terminate() above would obliterate
	// the container anyway; this lets the assertions be re-checked
	// against the same container in a future refactor that reuses it.
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf("REVOKE %s FROM %s", memberRole, loginRole),
			fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", schema),
			fmt.Sprintf("DROP ROLE IF EXISTS %s", loginRole),
			fmt.Sprintf("DROP ROLE IF EXISTS %s", memberRole),
		} {
			_, _ = adminDB.ExecContext(ctx, stmt)
		}
	}()

	// Open a second connection authenticated as the NOINHERIT login
	// role. Derive the login DSN by swapping user= and password= in the
	// container's admin DSN.
	loginDSN := substituteUserPassword(testDB.DSN, loginRole, loginPwd)
	loginDB, err := sql.Open("postgres", loginDSN)
	require.NoError(t, err)
	defer loginDB.Close()
	require.NoError(t, loginDB.Ping(), "could not authenticate as %s", loginRole)

	// Pin a single connection so SET ROLE / RESET ROLE state survives
	// across the three assertions below. database/sql pools connections
	// behind QueryRow/Exec which would otherwise scatter the steps
	// across different sessions and miss the regression.
	conn, err := loginDB.Conn(ctx)
	require.NoError(t, err)
	defer conn.Close()

	selectSQL := fmt.Sprintf("SELECT v FROM %s.t WHERE id = 1", schema)

	// (1) Raw SELECT without SET ROLE — the PR #545 failure mode.
	var got string
	err = conn.QueryRowContext(ctx, selectSQL).Scan(&got)
	require.Error(t, err, "expected SELECT to fail without SET ROLE (PR #545 regression guard)")
	require.True(t,
		strings.Contains(strings.ToLower(err.Error()), "permission denied"),
		"expected 'permission denied' substring, got: %v", err)

	// (2) SET ROLE then SELECT — the working path.
	_, err = conn.ExecContext(ctx, "SET ROLE "+memberRole)
	require.NoError(t, err, "SET ROLE %s should succeed (login role has SET TRUE grant)", memberRole)

	err = conn.QueryRowContext(ctx, selectSQL).Scan(&got)
	require.NoError(t, err, "SELECT should succeed after SET ROLE")
	require.Equal(t, "hello", got)

	// (3) RESET ROLE returns to the un-inherited state — permission
	// disappears again. Without this check, the test would pass even
	// if someone "fixed" SET ROLE by making it sticky for the rest of
	// the connection's life (which would defeat the per-query defence
	// in depth the GORM callback enforces).
	_, err = conn.ExecContext(ctx, "RESET ROLE")
	require.NoError(t, err)

	err = conn.QueryRowContext(ctx, selectSQL).Scan(&got)
	require.Error(t, err, "expected permission to disappear after RESET ROLE")
	require.True(t,
		strings.Contains(strings.ToLower(err.Error()), "permission denied"),
		"expected 'permission denied' after RESET ROLE, got: %v", err)
}

// substituteUserPassword swaps the user= and password= fields of a
// space-separated key=value DSN string, leaving every other field
// (host, port, dbname, sslmode, etc.) untouched. Used to derive the
// NOINHERIT-login-role DSN from the testcontainer's superuser DSN.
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
