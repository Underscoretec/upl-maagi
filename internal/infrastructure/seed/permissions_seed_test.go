//go:build integration

// Package seed integration test for the reference permission-catalog seeder.
//
// Strategy
//   - Spin up a fresh postgres:17-alpine via testcontainers-go.
//   - Create the identity.permissions table with the SAME shape the real
//     migration creates (uuid default, unique slug + name, scope CHECK) — the
//     "schema-only, no rows" state a fresh env has after the baseline cutover.
//   - Run the seeder and assert it reproduces the catalog; run it again and
//     assert idempotency; mutate the source file and assert the change
//     propagates and that a row dropped from the file is NOT deleted.
//   - Finally seed from the REAL configs/reference/permissions.json and assert
//     the global catalog (185 rows) comes up — the fresh-env proof.
package seed

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

const permissionsTableDDL = `
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE SCHEMA IF NOT EXISTS identity;
CREATE TABLE identity.permissions (
    id          uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    name        varchar NOT NULL,
    slug        varchar NOT NULL,
    description text,
    category    varchar,
    created_at  timestamptz DEFAULT now(),
    updated_at  timestamptz DEFAULT now(),
    scope       varchar DEFAULT 'tenant' CHECK (scope IN ('tenant','own','all')),
    tenant_id   uuid,
    created_by  uuid,
    updated_by  uuid,
    CONSTRAINT permissions_name_key UNIQUE (name),
    CONSTRAINT permissions_slug_key UNIQUE (slug)
);`

// newPGContainer spins a throwaway postgres and returns a connected superuser
// *sql.DB with no schema applied. Callers apply the DDL their domain needs.
func newPGContainer(t *testing.T) *sql.DB {
	t.Helper()
	ctx := context.Background()
	pgC, err := tcpostgres.Run(ctx,
		"postgres:17-alpine",
		tcpostgres.WithDatabase("maagi_test"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		testcontainers.WithCmd("-c", "fsync=off", "-c", "synchronous_commit=off"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(2*time.Minute),
		),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(pgC) })

	host, err := pgC.Host(ctx)
	require.NoError(t, err)
	port, err := pgC.MappedPort(ctx, "5432/tcp")
	require.NoError(t, err)

	dsn := fmt.Sprintf("host=%s port=%s user=postgres password=postgres dbname=maagi_test sslmode=disable", host, port.Port())
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	for i := 0; i < 60; i++ {
		if db.PingContext(ctx) == nil {
			break
		}
		time.Sleep(time.Second)
	}
	return db
}

func freshPermissionsDB(t *testing.T) *sql.DB {
	t.Helper()
	db := newPGContainer(t)
	_, err := db.ExecContext(context.Background(), permissionsTableDDL)
	require.NoError(t, err)
	return db
}

func globalPermCount(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	require.NoError(t, db.QueryRow("SELECT count(*) FROM identity.permissions WHERE tenant_id IS NULL").Scan(&n))
	return n
}

// TestSeedPermissions_FixtureReproduceAndIdempotent drives the full seeder
// contract against a controlled 3-row fixture.
func TestSeedPermissions_FixtureReproduceAndIdempotent(t *testing.T) {
	ctx := context.Background()
	db := freshPermissionsDB(t)

	dir := t.TempDir()
	write := func(json string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "permissions.json"), []byte(json), 0o644))
	}
	write(`[
      {"name":"Alpha View","slug":"alpha:view","scope":"tenant","category":"financial","description":"desc A"},
      {"name":"Beta Manage","slug":"beta:manage","scope":"all","category":"platform","description":""},
      {"name":"Gamma Own","slug":"gamma:own","scope":"own","category":"renters","description":"desc G"}
    ]`)

	s := NewReferenceSeeder(db, dir)

	// First run: reproduce.
	require.NoError(t, s.SeedAll(ctx))
	assert.Equal(t, 3, globalPermCount(t, db))

	// Empty description stored as NULL (not "").
	var betaDesc sql.NullString
	require.NoError(t, db.QueryRow("SELECT description FROM identity.permissions WHERE slug='beta:manage'").Scan(&betaDesc))
	assert.False(t, betaDesc.Valid, "empty description should be NULL")

	// tenant_id forced NULL (global catalog only).
	var nullTenant int
	require.NoError(t, db.QueryRow("SELECT count(*) FROM identity.permissions WHERE tenant_id IS NOT NULL").Scan(&nullTenant))
	assert.Equal(t, 0, nullTenant)

	// id + updated_at stable across a no-op reseed (upsert, not delete+insert;
	// the diff-guard must suppress the updated_at bump when nothing changed).
	var idBefore string
	var updatedBefore time.Time
	require.NoError(t, db.QueryRow("SELECT id, updated_at FROM identity.permissions WHERE slug='alpha:view'").Scan(&idBefore, &updatedBefore))

	// Second run: idempotent — still 3 rows, same id, untouched updated_at.
	require.NoError(t, s.SeedAll(ctx))
	assert.Equal(t, 3, globalPermCount(t, db))
	var idAfter string
	var updatedAfter time.Time
	require.NoError(t, db.QueryRow("SELECT id, updated_at FROM identity.permissions WHERE slug='alpha:view'").Scan(&idAfter, &updatedAfter))
	assert.Equal(t, idBefore, idAfter, "upsert must preserve the row id")
	assert.True(t, updatedBefore.Equal(updatedAfter), "no-op reseed must not bump updated_at")

	// Edit propagates; a row dropped from the file is retained (upsert never deletes).
	write(`[
      {"name":"Alpha View Renamed","slug":"alpha:view","scope":"tenant","category":"reporting","description":"new desc"}
    ]`)
	require.NoError(t, s.SeedAll(ctx))
	var name, category string
	require.NoError(t, db.QueryRow("SELECT name, category FROM identity.permissions WHERE slug='alpha:view'").Scan(&name, &category))
	assert.Equal(t, "Alpha View Renamed", name)
	assert.Equal(t, "reporting", category)
	assert.Equal(t, 3, globalPermCount(t, db), "beta/gamma retained though dropped from file")
}

// TestSeedPermissions_RealFile proves a fresh env comes up with the real global
// permission catalog shipped in configs/reference/permissions.json.
func TestSeedPermissions_RealFile(t *testing.T) {
	ctx := context.Background()
	db := freshPermissionsDB(t)

	refDir := filepath.Join(repoRoot(t), "configs", "reference")
	require.FileExists(t, filepath.Join(refDir, "permissions.json"))

	// Call the permissions domain directly (full SeedAll is covered by
	// TestSeedAll_RealFiles); this DB has only identity.permissions.
	s := NewReferenceSeeder(db, refDir)
	_, err := s.seedPermissions(ctx)
	require.NoError(t, err)

	n := globalPermCount(t, db)
	assert.Equal(t, 186, n, "186 global (tenant_id NULL) permissions in the canonical catalog")
	assert.Equal(t, 0, count(t, db, "SELECT count(*) FROM identity.permissions WHERE tenant_id IS NOT NULL"), "no tenant-scoped permissions in the global catalog file")
	assert.Equal(t, 186, count(t, db, "SELECT count(*) FROM identity.permissions"))

	// Idempotent on the real file too.
	_, err = s.seedPermissions(ctx)
	require.NoError(t, err)
	assert.Equal(t, n, globalPermCount(t, db))
	assert.Equal(t, 186, count(t, db, "SELECT count(*) FROM identity.permissions"))
}

// TestSeedAll_RealFiles exercises the SeedAll orchestrator end-to-end against a
// DB carrying every reference table, proving all wired domains seed together
// from the real configs/reference files.
func TestSeedAll_RealFiles(t *testing.T) {
	ctx := context.Background()
	db := newPGContainer(t)
	// Every reference table SeedAll touches must exist (schema-only, no rows).
	// Order matters: roleCatalogDDL references config.plans (plansTablesDDL);
	// systemTenantDDL references identity.permissions (permissionsTableDDL).
	for _, ddl := range []string{permissionsTableDDL, plansTablesDDL, scheduleDefinitionsDDL, countryProfilesDDL, bankCatalogDDL, workflowDefinitionsDDL, roleCatalogDDL, systemTenantDDL, documentTemplatesDDL} {
		_, err := db.ExecContext(ctx, ddl)
		require.NoError(t, err)
	}

	refDir := filepath.Join(repoRoot(t), "configs", "reference")
	s := NewReferenceSeeder(db, refDir)
	require.NoError(t, s.SeedAll(ctx))

	assert.Greater(t, globalPermCount(t, db), 150)
	assert.Equal(t, 3, count(t, db, "SELECT count(*) FROM config.plans"))
	assert.Equal(t, 57, count(t, db, "SELECT count(*) FROM config.plan_modules"))
	assert.Equal(t, 19, count(t, db, "SELECT count(*) FROM messaging.schedule_definitions"))
	assert.Equal(t, 20, count(t, db, "SELECT count(*) FROM config.country_profiles"))
	assert.Equal(t, 18, count(t, db, "SELECT count(*) FROM financial.bank_catalog"))
	assert.Equal(t, 5, count(t, db, "SELECT count(*) FROM tenant.workflow_definitions"))
	assert.Equal(t, 3, count(t, db, "SELECT count(*) FROM config.role_template_catalog"))
	assert.Equal(t, 41, count(t, db, "SELECT count(*) FROM config.role_template_roles"))
	assert.Equal(t, 1, count(t, db, "SELECT count(*) FROM tenant.organizations"))
	assert.Equal(t, 2, count(t, db, "SELECT count(*) FROM identity.users"))
	assert.Equal(t, 17, count(t, db, "SELECT count(*) FROM identity.roles"))
	assert.Equal(t, 244, count(t, db, "SELECT count(*) FROM identity.role_permissions"))
	assert.Equal(t, 42, count(t, db, "SELECT count(*) FROM documents.templates WHERE is_system_template"))
	assert.Equal(t, 64, count(t, db, "SELECT count(*) FROM documents.template_versions")) // 42 v1 + 12 v2 + 7 v3 + 2 v4 + 1 v5

	// SeedAll is idempotent as a whole.
	require.NoError(t, s.SeedAll(ctx))
	assert.Equal(t, 3, count(t, db, "SELECT count(*) FROM config.plans"))
	assert.Equal(t, 20, count(t, db, "SELECT count(*) FROM config.country_profiles"))
}

// repoRoot walks up from the test's working directory to the module root (go.mod).
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		require.NotEqual(t, parent, dir, "could not locate go.mod above %s", dir)
		dir = parent
	}
}
