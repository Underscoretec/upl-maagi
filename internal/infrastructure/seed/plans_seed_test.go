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

// plansTablesDDL mirrors the real config.plans / plan_modules / plan_quotas
// (PKs + FKs) — the schema-only state a fresh env has after the baseline cutover.
const plansTablesDDL = `
CREATE SCHEMA IF NOT EXISTS config;
CREATE TABLE config.plans (
    code        text PRIMARY KEY,
    tier        integer NOT NULL,
    is_active   boolean NOT NULL DEFAULT true,
    features    jsonb   NOT NULL DEFAULT '{}'::jsonb,
    billing_ref text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE config.plan_modules (
    plan_code   text NOT NULL REFERENCES config.plans(code) ON DELETE CASCADE,
    module_code text NOT NULL,
    enabled     boolean NOT NULL DEFAULT true,
    PRIMARY KEY (plan_code, module_code)
);
CREATE TABLE config.plan_quotas (
    plan_code   text NOT NULL REFERENCES config.plans(code) ON DELETE CASCADE,
    quota_key   text NOT NULL,
    limit_value bigint,
    PRIMARY KEY (plan_code, quota_key)
);`

func freshPlansDB(t *testing.T) *sql.DB {
	t.Helper()
	db := newPGContainer(t)
	_, err := db.ExecContext(context.Background(), plansTablesDDL)
	require.NoError(t, err)
	return db
}

func count(t *testing.T, db *sql.DB, q string) int {
	t.Helper()
	var n int
	require.NoError(t, db.QueryRow(q).Scan(&n))
	return n
}

// TestSeedPlans_RealFile proves a fresh env comes up with the real plan catalog
// (plans + their modules + quotas) and that it's idempotent.
func TestSeedPlans_RealFile(t *testing.T) {
	ctx := context.Background()
	db := freshPlansDB(t)

	refDir := filepath.Join(repoRoot(t), "configs", "reference")
	require.FileExists(t, filepath.Join(refDir, "plans.json"))

	// Call the plans domain directly (the shared SeedAll path is covered by
	// TestSeedAll_RealFiles); this DB has only the config.plans tables.
	s := NewReferenceSeeder(db, refDir)
	_, err := s.seedPlans(ctx)
	require.NoError(t, err)

	plans := count(t, db, "SELECT count(*) FROM config.plans")
	mods := count(t, db, "SELECT count(*) FROM config.plan_modules")
	quotas := count(t, db, "SELECT count(*) FROM config.plan_quotas")
	assert.Equal(t, 3, plans)
	assert.Equal(t, 57, mods)
	assert.Equal(t, 21, quotas)

	// Idempotent + no updated_at churn on a no-op reseed.
	var updBefore string
	require.NoError(t, db.QueryRow("SELECT max(updated_at)::text FROM config.plans").Scan(&updBefore))
	_, err = s.seedPlans(ctx)
	require.NoError(t, err)
	assert.Equal(t, 3, count(t, db, "SELECT count(*) FROM config.plans"))
	assert.Equal(t, 57, count(t, db, "SELECT count(*) FROM config.plan_modules"))
	assert.Equal(t, 21, count(t, db, "SELECT count(*) FROM config.plan_quotas"))
	var updAfter string
	require.NoError(t, db.QueryRow("SELECT max(updated_at)::text FROM config.plans").Scan(&updAfter))
	assert.Equal(t, updBefore, updAfter, "no-op reseed must not bump plans.updated_at")
}

// TestSeedPlans_FixtureContract drives the FK order, edit-propagation,
// nullable-quota, and retain-dropped behaviours against a controlled fixture.
func TestSeedPlans_FixtureContract(t *testing.T) {
	ctx := context.Background()
	db := freshPlansDB(t)

	dir := t.TempDir()
	write := func(json string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "plans.json"), []byte(json), 0o644))
	}
	write(`[
      {"code":"basic","tier":1,"is_active":true,"billing_ref":"br_basic","features":{"x":1},
       "modules":[{"module_code":"m1","enabled":true},{"module_code":"m2","enabled":false}],
       "quotas":[{"quota_key":"seats","limit_value":5},{"quota_key":"unlimited","limit_value":null}]}
    ]`)

	s := NewReferenceSeeder(db, dir)
	_, err := s.seedPlans(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, count(t, db, "SELECT count(*) FROM config.plans"))
	assert.Equal(t, 2, count(t, db, "SELECT count(*) FROM config.plan_modules"))
	assert.Equal(t, 2, count(t, db, "SELECT count(*) FROM config.plan_quotas"))

	// Nullable limit_value stored as NULL.
	var nullQuotas int
	require.NoError(t, db.QueryRow("SELECT count(*) FROM config.plan_quotas WHERE limit_value IS NULL").Scan(&nullQuotas))
	assert.Equal(t, 1, nullQuotas)

	// Edit a module's enabled + a quota limit; drop m2/seats from the file.
	write(`[
      {"code":"basic","tier":2,"is_active":true,"billing_ref":"br_basic","features":{"x":2},
       "modules":[{"module_code":"m1","enabled":false}],
       "quotas":[{"quota_key":"unlimited","limit_value":99}]}
    ]`)
	_, err = s.seedPlans(ctx)
	require.NoError(t, err)

	var tier int
	require.NoError(t, db.QueryRow("SELECT tier FROM config.plans WHERE code='basic'").Scan(&tier))
	assert.Equal(t, 2, tier, "plan edit propagates")

	var m1Enabled bool
	require.NoError(t, db.QueryRow("SELECT enabled FROM config.plan_modules WHERE plan_code='basic' AND module_code='m1'").Scan(&m1Enabled))
	assert.False(t, m1Enabled, "module edit propagates")

	var unlimited sql.NullInt64
	require.NoError(t, db.QueryRow("SELECT limit_value FROM config.plan_quotas WHERE plan_code='basic' AND quota_key='unlimited'").Scan(&unlimited))
	assert.True(t, unlimited.Valid)
	assert.Equal(t, int64(99), unlimited.Int64)

	// Dropped-from-file rows are retained (upsert never deletes).
	assert.Equal(t, 2, count(t, db, "SELECT count(*) FROM config.plan_modules"), "m2 retained")
	assert.Equal(t, 2, count(t, db, "SELECT count(*) FROM config.plan_quotas"), "seats retained")
}
