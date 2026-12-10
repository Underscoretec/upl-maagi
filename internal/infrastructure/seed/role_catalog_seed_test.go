//go:build integration

package seed

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// roleCatalogDDL mirrors the 4 config.role_template_* tables. It builds on
// plansTablesDDL (role_template_catalog.plan_type FK → config.plans.code).
const roleCatalogDDL = `
CREATE TABLE config.role_template_catalog (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    template_type text NOT NULL,
    plan_type     text NOT NULL REFERENCES config.plans(code) ON DELETE RESTRICT,
    name          text NOT NULL,
    description   text,
    version       integer NOT NULL DEFAULT 1,
    is_active     boolean NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (template_type, plan_type)
);
CREATE TABLE config.role_template_roles (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    catalog_id         uuid NOT NULL REFERENCES config.role_template_catalog(id) ON DELETE CASCADE,
    slug               text NOT NULL,
    name               text NOT NULL,
    description        text,
    category           text NOT NULL,
    ui_profile         text NOT NULL,
    organization_level integer,
    department         text,
    is_system_role     boolean NOT NULL DEFAULT false,
    metadata           jsonb NOT NULL DEFAULT '{}'::jsonb,
    UNIQUE (catalog_id, slug)
);
CREATE TABLE config.role_template_role_permissions (
    role_template_role_id uuid NOT NULL REFERENCES config.role_template_roles(id) ON DELETE CASCADE,
    permission_slug       text NOT NULL,
    denied                boolean NOT NULL DEFAULT false,
    PRIMARY KEY (role_template_role_id, permission_slug)
);
CREATE TABLE config.role_template_assignments (
    catalog_id     uuid NOT NULL REFERENCES config.role_template_catalog(id) ON DELETE CASCADE,
    assignment_key text NOT NULL,
    role_slug      text NOT NULL,
    PRIMARY KEY (catalog_id, assignment_key)
);`

func freshRoleCatalogDB(t *testing.T) (*sql.DB, *ReferenceSeeder) {
	t.Helper()
	ctx := context.Background()
	db := newPGContainer(t)
	_, err := db.ExecContext(ctx, plansTablesDDL)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, roleCatalogDDL)
	require.NoError(t, err)
	// Seed the real plans so the plan_type FK resolves.
	s := NewReferenceSeeder(db, filepath.Join(repoRoot(t), "configs", "reference"))
	_, err = s.seedPlans(ctx)
	require.NoError(t, err)
	return db, s
}

func TestSeedRoleCatalog_RealFile(t *testing.T) {
	ctx := context.Background()
	db, s := freshRoleCatalogDB(t)

	require.FileExists(t, filepath.Join(repoRoot(t), "configs", "reference", "role_catalog.json"))
	n, err := s.seedRoleCatalog(ctx)
	require.NoError(t, err)
	assert.Equal(t, 3, n)
	assert.Equal(t, 3, count(t, db, "SELECT count(*) FROM config.role_template_catalog"))
	assert.Equal(t, 41, count(t, db, "SELECT count(*) FROM config.role_template_roles"))
	assert.Equal(t, 776, count(t, db, "SELECT count(*) FROM config.role_template_role_permissions"))
	assert.Equal(t, 19, count(t, db, "SELECT count(*) FROM config.role_template_assignments"))

	// Idempotent: a second run inserts nothing (seed-once).
	_, err = s.seedRoleCatalog(ctx)
	require.NoError(t, err)
	assert.Equal(t, 41, count(t, db, "SELECT count(*) FROM config.role_template_roles"))
	assert.Equal(t, 776, count(t, db, "SELECT count(*) FROM config.role_template_role_permissions"))
}

// TestSeedRoleCatalog_SeedOncePreservesSubtree proves a reseed never touches an
// existing catalog's edited subtree.
func TestSeedRoleCatalog_SeedOncePreservesSubtree(t *testing.T) {
	ctx := context.Background()
	db := newPGContainer(t)
	_, err := db.ExecContext(ctx, plansTablesDDL)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, roleCatalogDDL)
	require.NoError(t, err)
	// Minimal plan for the FK.
	_, err = db.ExecContext(ctx, `INSERT INTO config.plans (code, tier) VALUES ('starter', 1)`)
	require.NoError(t, err)

	dir := t.TempDir()
	write := func(json string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "role_catalog.json"), []byte(json), 0o644))
	}
	write(`[
      {"template_type":"real-estate","plan_type":"starter","name":"Starter","description":null,"version":1,"is_active":true,
       "roles":[{"slug":"admin","name":"Admin","description":null,"category":"system","ui_profile":"ADMIN_DASHBOARD","organization_level":1,"department":null,"is_system_role":true,"metadata":{},
                 "permissions":[{"permission_slug":"a:read","denied":false}]}],
       "assignments":[{"assignment_key":"default","role_slug":"admin"}]}
    ]`)

	s := NewReferenceSeeder(db, dir)
	_, err = s.seedRoleCatalog(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, count(t, db, "SELECT count(*) FROM config.role_template_roles"))
	assert.Equal(t, 1, count(t, db, "SELECT count(*) FROM config.role_template_role_permissions"))

	// Simulate an edit: add a permission + rename the role.
	_, err = db.ExecContext(ctx, `UPDATE config.role_template_roles SET name='Admin EDITED'`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO config.role_template_role_permissions (role_template_role_id, permission_slug, denied)
	    SELECT id, 'b:write', false FROM config.role_template_roles LIMIT 1`)
	require.NoError(t, err)

	// Reseed with a file that would ADD roles — seed-once must skip the whole subtree.
	write(`[
      {"template_type":"real-estate","plan_type":"starter","name":"Starter NEW","description":null,"version":2,"is_active":true,
       "roles":[{"slug":"admin","name":"Admin NEW","description":null,"category":"system","ui_profile":"ADMIN_DASHBOARD","organization_level":1,"department":null,"is_system_role":true,"metadata":{},"permissions":[{"permission_slug":"a:read","denied":false}]},
                {"slug":"extra","name":"Extra","description":null,"category":"agency","ui_profile":"AGENCY_DASHBOARD","organization_level":2,"department":null,"is_system_role":false,"metadata":{},"permissions":[]}],
       "assignments":[{"assignment_key":"default","role_slug":"admin"}]}
    ]`)
	_, err = s.seedRoleCatalog(ctx)
	require.NoError(t, err)

	// Edits survive; no new role was added; catalog name unchanged.
	var name, catName string
	require.NoError(t, db.QueryRow("SELECT name FROM config.role_template_roles").Scan(&name))
	assert.Equal(t, "Admin EDITED", name, "seed-once must preserve the edited role")
	require.NoError(t, db.QueryRow("SELECT name FROM config.role_template_catalog").Scan(&catName))
	assert.Equal(t, "Starter", catName, "catalog row untouched")
	assert.Equal(t, 1, count(t, db, "SELECT count(*) FROM config.role_template_roles"), "no new role inserted")
	assert.Equal(t, 2, count(t, db, "SELECT count(*) FROM config.role_template_role_permissions"), "edited permission retained, none added from file")
}
