//go:build integration

// Package migrations integration test for the SECURITY DEFINER function
// app.list_role_permissions introduced in 20260512000004.
//
// Strategy
//   - Spin up a fresh postgres:17-alpine via testcontainers-go.
//   - Run the embedded Goose migrations end-to-end so the function is created
//     by the same code path that runs in production.
//   - Insert minimal test fixtures as superuser (RLS bypassed).
//   - Re-connect as maagi_app (LOGIN, NOBYPASSRLS), SET ROLE app_user
//     (NOLOGIN, NOBYPASSRLS), set app.current_tenant_id, and call the function.
//   - Assert the bug class — RLS hides global rows from a tenant context —
//     and the fix — the SECURITY DEFINER function returns them anyway.
package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	appdb "maagi/internal/infrastructure/database"
)

const (
	pgImage  = "postgres:17-alpine"
	pgUser   = "postgres"
	pgPass   = "postgres"
	pgDBName = "maagi_test"
	// Password set on maagi_app by 20260201160000_enable_rls_tenant_isolation.sql.
	maagiAppPass = "maagi_password"
)

// TestListRolePermissionsFunction exercises the SECURITY DEFINER reader from
// every angle relevant to Bug #461 follow-up: function shape, RLS bypass,
// recursion through parent_role_id, and tenant scoping by role_id.
func TestListRolePermissionsFunction(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}

	ctx := context.Background()
	container, superDSN := startMigratedPostgres(ctx, t)
	t.Cleanup(func() {
		_ = testcontainers.TerminateContainer(container)
	})

	superDB, err := sql.Open("postgres", superDSN)
	require.NoError(t, err)
	t.Cleanup(func() { _ = superDB.Close() })

	tenantA := uuid.New()
	tenantB := uuid.New()

	// Catalog rows mirroring real seeds: a global wildcard plus one
	// tenant-scoped permission per tenant. We seed by direct INSERT so the
	// fixtures are deterministic and survive any later catalog churn.
	wildcardPermID := uuid.New()
	tenantAPermID := uuid.New()
	tenantBPermID := uuid.New()
	insertPermissions(t, superDB, []permRow{
		{id: wildcardPermID, slug: "test:wildcard", name: "All Permissions",
			description: "Wildcard", category: "system", scope: "all",
			tenantID: zeroUUID()},
		{id: tenantAPermID, slug: "test:tenant_a_perm", name: "Tenant A Perm",
			description: "Tenant A scoped perm", category: "user_management", scope: "tenant",
			tenantID: tenantA.String()},
		{id: tenantBPermID, slug: "test:tenant_b_perm", name: "Tenant B Perm",
			description: "Tenant B scoped perm", category: "user_management", scope: "tenant",
			tenantID: tenantB.String()},
	})

	// Tenant A: child role inherits from parent. Both grant a permission.
	parentRoleA := uuid.New()
	childRoleA := uuid.New()
	insertRole(t, superDB, parentRoleA, tenantA, "agency_owner", "Agency Owner", nil)
	insertRole(t, superDB, childRoleA, tenantA, "agency_admin", "Agency Admin", &parentRoleA)
	// Parent grants the wildcard; child grants the tenant-scoped row.
	insertRolePermission(t, superDB, parentRoleA, wildcardPermID)
	insertRolePermission(t, superDB, childRoleA, tenantAPermID)

	// Tenant B: independent role with its own grants.
	roleB := uuid.New()
	insertRole(t, superDB, roleB, tenantB, "agency_owner", "Agency Owner", nil)
	insertRolePermission(t, superDB, roleB, wildcardPermID)
	insertRolePermission(t, superDB, roleB, tenantBPermID)

	t.Run("FunctionExists_WithExpectedShape", func(t *testing.T) {
		assertFunctionShape(t, superDB)
	})

	t.Run("FunctionExecutableByApplicationRoles", func(t *testing.T) {
		assertExecuteGrantedTo(t, superDB, "app_user")
		assertExecuteGrantedTo(t, superDB, "maagi_app")
	})

	// Behavioural tests run as the application's runtime profile:
	// connect as maagi_app, SET ROLE app_user, set tenant context. This is the
	// exact configuration where the bug manifests.
	appDSN := dsnAs(container, ctx, t, "maagi_app", maagiAppPass, pgDBName)
	appDB, err := sql.Open("postgres", appDSN)
	require.NoError(t, err)
	t.Cleanup(func() { _ = appDB.Close() })

	t.Run("RLS_HidesGlobalRows_FromTenantContext", func(t *testing.T) {
		// Sanity check that the bug we're fixing actually exists in this DB:
		// from inside tenant A's RLS context, a plain join to permissions
		// returns 0 rows for the parent role (which only grants the global
		// wildcard).
		conn := openTenantConn(t, appDB, tenantA)
		defer conn.Close()

		var rowCount int
		err := conn.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM   identity.role_permissions rp
			JOIN   identity.permissions p ON p.id = rp.permission_id
			WHERE  rp.role_id = $1
		`, parentRoleA).Scan(&rowCount)
		require.NoError(t, err)
		assert.Equal(t, 0, rowCount,
			"plain join must not see global rows from inside tenant context — "+
				"if this assertion fires, the RLS policy on identity.permissions "+
				"is no longer in force and the SECURITY DEFINER function is unnecessary")
	})

	t.Run("BypassFunction_ReturnsGlobalRows_FromTenantContext", func(t *testing.T) {
		conn := openTenantConn(t, appDB, tenantA)
		defer conn.Close()

		slugs := callListRolePermissions(t, conn, parentRoleA)
		assert.ElementsMatch(t, []string{"test:wildcard"}, slugs,
			"agency_owner with only the wildcard grant must return the wildcard slug via the bypass")
	})

	t.Run("BypassFunction_WalksParentRoleHierarchy", func(t *testing.T) {
		conn := openTenantConn(t, appDB, tenantA)
		defer conn.Close()

		slugs := callListRolePermissions(t, conn, childRoleA)
		// Child grants test:tenant_a_perm directly; parent grants the global
		// wildcard — both must surface in a single call. Recursion lives in
		// the SQL CTE; if it regresses, the wildcard disappears here.
		assert.ElementsMatch(t, []string{"test:tenant_a_perm", "test:wildcard"}, slugs,
			"child role must surface its own grants AND those of its parent")
	})

	t.Run("BypassFunction_TenantScopedByRoleID_NotByCallerContext", func(t *testing.T) {
		// Caller is in tenant A's RLS context. Calling with tenant B's role
		// must return tenant B's permissions — the function filters by
		// role_id, not by caller's tenant. role_id is unguessable so this is
		// safe in practice (only legitimately reachable role_ids will be
		// passed) but worth pinning so a future "filter by tenant_id" change
		// can't silently break the wildcard case.
		conn := openTenantConn(t, appDB, tenantA)
		defer conn.Close()

		slugs := callListRolePermissions(t, conn, roleB)
		assert.ElementsMatch(t, []string{"test:wildcard", "test:tenant_b_perm"}, slugs,
			"function must scope by role_id; caller's tenant context must not "+
				"filter the result set — tenant B's tenant-scoped slug must come back, "+
				"not tenant A's")
	})

	t.Run("BypassFunction_ReturnsEmpty_ForUnknownRoleID", func(t *testing.T) {
		conn := openTenantConn(t, appDB, tenantA)
		defer conn.Close()

		slugs := callListRolePermissions(t, conn, uuid.New())
		assert.Empty(t, slugs)
	})

	t.Run("BypassFunction_ReturnsAllExpectedColumns", func(t *testing.T) {
		// The Go repository (RoleRepositoryImpl.ListRolePermissionsBypassRLS)
		// scans SETOF identity.permissions into []userDomain.Permission.
		// Callers expect the full entity (id, slug, name, description, category,
		// scope) so admin UIs that show permission descriptions don't need a
		// second query. Pin the column set here; if a future migration drops
		// or renames a column, this fires before it reaches the Go scan.
		conn := openTenantConn(t, appDB, tenantA)
		defer conn.Close()

		var (
			permID, slug, name, description, category, scope string
		)
		err := conn.QueryRowContext(ctx,
			`SELECT id::text, slug, name, description, category, scope
			   FROM app.list_role_permissions($1)
			  WHERE slug = 'test:wildcard'`, parentRoleA,
		).Scan(&permID, &slug, &name, &description, &category, &scope)
		require.NoError(t, err)
		assert.Equal(t, wildcardPermID.String(), permID)
		assert.Equal(t, "All Permissions", name)
		assert.Equal(t, "Wildcard", description)
		assert.Equal(t, "system", category)
		assert.Equal(t, "all", scope)
	})
}

// ---------- testcontainer + migration setup ----------

// migrationsTestBootstrapSQL creates the app roles + extensions the schema
// depends on, as the superuser, before Goose runs. Post-baseline this is REQUIRED
// (the baseline assumes they pre-exist); attributes mirror the archived
// role-creating migrations. Idempotent.
const migrationsTestBootstrapSQL = `
DO $$ BEGIN CREATE ROLE migration_role LOGIN NOINHERIT BYPASSRLS PASSWORD 'migration'; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE ROLE app_user     NOLOGIN NOBYPASSRLS; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE ROLE app_readonly NOLOGIN NOBYPASSRLS; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE ROLE maagi_app    LOGIN PASSWORD 'maagi_password' NOSUPERUSER NOCREATEDB NOCREATEROLE; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
GRANT CREATE, CONNECT ON DATABASE ` + pgDBName + ` TO migration_role;
GRANT CREATE, USAGE ON SCHEMA public TO migration_role;
-- Role memberships (cluster-level; NOT captured by pg_dump, so not in the baseline).
-- maagi_app must be able to SET ROLE app_user/app_readonly (DB_EXECUTION_ROLE at
-- runtime; SET ROLE in the RLS tests). INHERIT FALSE = no implicit privileges.
GRANT app_user     TO maagi_app      WITH INHERIT FALSE, SET TRUE;
GRANT app_readonly TO maagi_app      WITH INHERIT FALSE, SET TRUE;
GRANT app_user     TO migration_role WITH INHERIT FALSE, SET TRUE;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS btree_gin   WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS pg_trgm     WITH SCHEMA public;
`

// startMigratedPostgres brings up postgres:17-alpine, runs every embedded
// Goose migration against it, and returns the superuser DSN.
func startMigratedPostgres(ctx context.Context, t *testing.T) (testcontainers.Container, string) {
	t.Helper()

	pgC, err := postgres.Run(ctx,
		pgImage,
		postgres.WithDatabase(pgDBName),
		postgres.WithUsername(pgUser),
		postgres.WithPassword(pgPass),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(2*time.Minute),
		),
	)
	require.NoError(t, err, "start postgres testcontainer")

	dsn, err := pgC.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()

	require.Eventually(t, func() bool {
		return db.PingContext(ctx) == nil
	}, 30*time.Second, 500*time.Millisecond, "postgres did not become ready")

	// Bootstrap the roles + extensions the schema depends on BEFORE Goose runs.
	// Pre-baseline this was a no-op (the early migrations created them); post-baseline
	// it is REQUIRED — the baseline assumes roles/extensions pre-exist (the role/
	// extension-creating migrations are archived out of the embedded set), so a bare
	// container would fail with e.g. `function public.uuid_generate_v4() does not exist`.
	_, err = db.ExecContext(ctx, migrationsTestBootstrapSQL)
	require.NoError(t, err, "bootstrap roles + extensions")

	migrator := appdb.NewGooseMigrator(db, nil) // default config = embedded migrations
	require.NoError(t, migrator.Up(), "run embedded Goose migrations")

	return pgC, dsn
}

// dsnAs returns a DSN connecting to the testcontainer as the given user.
// Used to switch from the superuser session to the maagi_app login profile.
func dsnAs(c testcontainers.Container, ctx context.Context, t *testing.T,
	user, pass, dbName string,
) string {
	t.Helper()
	host, err := c.Host(ctx)
	require.NoError(t, err)
	port, err := c.MappedPort(ctx, "5432/tcp")
	require.NoError(t, err)
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port.Port(), user, pass, dbName,
	)
}

// openTenantConn pulls a single connection out of the pool, switches to the
// app_user execution role, and pins app.current_tenant_id for the lifetime of
// the connection. Returning *sql.Conn (not the pool) ensures the SET ROLE +
// SET app.current_tenant_id stick to subsequent queries on this exact handle.
func openTenantConn(t *testing.T, pool *sql.DB, tenantID uuid.UUID) *sql.Conn {
	t.Helper()
	ctx := context.Background()
	c, err := pool.Conn(ctx)
	require.NoError(t, err)
	_, err = c.ExecContext(ctx, "SET ROLE app_user")
	require.NoError(t, err)
	_, err = c.ExecContext(ctx,
		`SELECT set_config('app.current_tenant_id', $1, false)`, tenantID.String())
	require.NoError(t, err)
	return c
}

// callListRolePermissions returns just the slugs to keep call-site assertions
// terse; the column-coverage test exercises the full row.
func callListRolePermissions(t *testing.T, c *sql.Conn, roleID uuid.UUID) []string {
	t.Helper()
	rows, err := c.QueryContext(context.Background(),
		"SELECT slug FROM app.list_role_permissions($1)", roleID)
	require.NoError(t, err)
	defer rows.Close()

	var slugs []string
	for rows.Next() {
		var s string
		require.NoError(t, rows.Scan(&s))
		slugs = append(slugs, s)
	}
	require.NoError(t, rows.Err())
	return slugs
}

// ---------- function-shape assertions ----------

// assertFunctionShape pins the contract that the Go repository depends on:
// SECURITY DEFINER, returns SETOF identity.permissions, takes one UUID.
// If any of these change, the Go-side scan breaks at runtime — this catches
// it at test time.
func assertFunctionShape(t *testing.T, db *sql.DB) {
	t.Helper()
	var (
		secDef     bool
		volatility string
		argTypes   string
		returnType string
	)
	err := db.QueryRow(`
		SELECT p.prosecdef,
		       p.provolatile,
		       pg_catalog.pg_get_function_arguments(p.oid),
		       pg_catalog.pg_get_function_result(p.oid)
		FROM   pg_proc p
		JOIN   pg_namespace n ON n.oid = p.pronamespace
		WHERE  n.nspname = 'app'
		  AND  p.proname = 'list_role_permissions'
	`).Scan(&secDef, &volatility, &argTypes, &returnType)
	require.NoError(t, err, "function app.list_role_permissions must exist")

	assert.True(t, secDef,
		"function MUST be SECURITY DEFINER — that's what bypasses RLS")
	assert.Equal(t, "s", volatility,
		"function should be STABLE; volatility 's' (changing to 'v' breaks plan caching and is a smell)")
	assert.Equal(t, "p_role_id uuid", argTypes)
	assert.Equal(t, "SETOF identity.permissions", returnType,
		"return type must be SETOF identity.permissions so the Go "+
			"scan into []userDomain.Permission gets every column")
}

// assertExecuteGrantedTo verifies the function is callable by the application
// roles. Without this grant the runtime call would fail with a permission
// error inside the API request handler — catching that here keeps the wiring
// honest.
func assertExecuteGrantedTo(t *testing.T, db *sql.DB, roleName string) {
	t.Helper()
	var hasExec bool
	err := db.QueryRow(`
		SELECT has_function_privilege($1, 'app.list_role_permissions(uuid)', 'EXECUTE')
	`, roleName).Scan(&hasExec)
	require.NoError(t, err)
	assert.True(t, hasExec, "%s must have EXECUTE on app.list_role_permissions", roleName)
}

// ---------- fixture insert helpers ----------

type permRow struct {
	id          uuid.UUID
	slug        string
	name        string
	description string
	category    string
	scope       string
	tenantID    string // string so the zero-UUID seed pattern is explicit
}

func insertPermissions(t *testing.T, db *sql.DB, rows []permRow) {
	t.Helper()
	system := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	for _, r := range rows {
		_, err := db.Exec(`
			INSERT INTO identity.permissions
				(id, slug, name, description, category, scope,
				 tenant_id, created_by, updated_by, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7::uuid, $8, $8, NOW(), NOW())
		`, r.id, r.slug, r.name, r.description, r.category, r.scope, r.tenantID, system)
		require.NoError(t, err, "insert permission %s", r.slug)
	}
}

func insertRole(t *testing.T, db *sql.DB, roleID, tenantID uuid.UUID,
	slug, name string, parentRoleID *uuid.UUID,
) {
	t.Helper()
	system := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	_, err := db.Exec(`
		INSERT INTO identity.roles
			(id, name, slug, description, is_system_role, category, ui_profile,
			 organization_level, parent_role_id, department, metadata,
			 tenant_id, created_by, updated_by, created_at, updated_at)
		VALUES ($1, $2, $3, '', false, 'agency', 'agency_dashboard',
		        1, $4, '', '{}'::jsonb,
		        $5, $6, $6, NOW(), NOW())
	`, roleID, name, slug, parentRoleID, tenantID, system)
	require.NoError(t, err, "insert role %s", slug)
}

func insertRolePermission(t *testing.T, db *sql.DB, roleID, permID uuid.UUID) {
	t.Helper()
	_, err := db.Exec(`
		INSERT INTO identity.role_permissions (role_id, permission_id, granted_at)
		VALUES ($1, $2, NOW())
	`, roleID, permID)
	require.NoError(t, err)
}

// zeroUUID matches the production seed convention for global permissions —
// '00000000-0000-0000-0000-000000000000' rather than NULL — which is exactly
// the pattern that triggered the original bug.
func zeroUUID() string { return "00000000-0000-0000-0000-000000000000" }
