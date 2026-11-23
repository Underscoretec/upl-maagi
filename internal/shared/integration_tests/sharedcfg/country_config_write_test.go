//go:build integration

package sharedcfg

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	repos "maagi/internal/shared/infrastructure/repositories"
)

// country_config_write_test.go — CFG.6-country. The L1 (country) write path over config.country_profiles +
// config.country_profile_versions: section set/clear, whole-row version history, restore-to-version rollback.
// Runs under executionRole=app_user so it also proves the write grant (20261031115203) actually applies —
// the original CFG.2a migration granted app_user SELECT only.

// newCountryConfigStore returns the L1 writer over a fresh migrated clone with the execution role set to
// app_user (the runtime role — proves the grant), and seeds a deterministic test country row.
func newCountryConfigStore(t *testing.T) (*repos.PostgresCountryConfigStore, *pgxpool.Pool) {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	prev := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	t.Cleanup(func() { database.SetExecutionRole(prev) })

	// Seed a country-scoped row via a direct (superuser) Exec — app_user has no INSERT on country_profiles.
	_, err = pool.Exec(context.Background(),
		`INSERT INTO config.country_profiles
			(scope_level, region, country_code, countries, currency, legal_system, language, config, is_active, version)
		 VALUES ('country','test_region','ZZ', ARRAY['ZZ'], 'XOF','civil','fr',
			'{"tax":{"vat":18},"defaults":{"x":1}}'::jsonb, true, 1)`)
	require.NoError(t, err, "seed test country row")
	return repos.NewPostgresCountryConfigStore(pool), pool
}

func countrySection(t *testing.T, cfg json.RawMessage, section string) (json.RawMessage, bool) {
	t.Helper()
	m := map[string]json.RawMessage{}
	require.NoError(t, json.Unmarshal(cfg, &m))
	v, ok := m[section]
	return v, ok
}

func TestCountryConfig_WriteHistoryRollback(t *testing.T) {
	store, pool := newCountryConfigStore(t)
	ctx := context.Background()
	actor := domain.NewID()

	// First edit (set tax) → seeds baseline v1 (pre-edit) + new v2.
	v, err := store.UpdateCountrySection(ctx, "ZZ", "tax", json.RawMessage(`{"vat":20}`), &actor, "raise vat")
	require.NoError(t, err, "app_user must be able to UPDATE (grant 20261031115203)")
	assert.Equal(t, 2, v, "first edit: baseline v1 + new v2")

	// Second edit (set ui_schemas) → v3.
	v, err = store.UpdateCountrySection(ctx, "ZZ", "ui_schemas", json.RawMessage(`{"person":{"k":1}}`), &actor, "add schema")
	require.NoError(t, err)
	assert.Equal(t, 3, v)

	// History: 3 rows, newest first; baseline v1 holds the original tax.
	vers, err := store.ListCountryConfigVersions(ctx, "ZZ")
	require.NoError(t, err)
	require.Len(t, vers, 3)
	assert.Equal(t, 3, vers[0].Version)
	assert.Equal(t, 1, vers[2].Version)
	require.NotNil(t, vers[2].ChangedBy)
	assert.Equal(t, actor, *vers[2].ChangedBy, "changed_by round-trips")
	baselineTax, ok := countrySection(t, vers[2].Config, "tax")
	require.True(t, ok)
	assert.JSONEq(t, `{"vat":18}`, string(baselineTax), "baseline captured the pre-edit tax")

	// Rollback to v1 (the seeded original) → v4; live row restored.
	v, err = store.RollbackCountryConfig(ctx, "ZZ", 1, &actor, "restore original")
	require.NoError(t, err)
	assert.Equal(t, 4, v)

	var liveCfg json.RawMessage
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT config FROM config.country_profiles WHERE scope_level='country' AND country_code='ZZ'`).Scan(&liveCfg))
	tax, ok := countrySection(t, liveCfg, "tax")
	require.True(t, ok)
	assert.JSONEq(t, `{"vat":18}`, string(tax), "tax restored to original")
	if _, ok := countrySection(t, liveCfg, "ui_schemas"); ok {
		t.Error("ui_schemas (added in v3) must be gone after rollback to v1")
	}

	// The rollback row records provenance; history is append-only.
	vers, err = store.ListCountryConfigVersions(ctx, "ZZ")
	require.NoError(t, err)
	require.Len(t, vers, 4)
	assert.Equal(t, "rollback", vers[0].ChangeKind)
	require.NotNil(t, vers[0].RolledBackFrom)
	assert.Equal(t, 1, *vers[0].RolledBackFrom)

	// Clear a section → removes it.
	_, err = store.UpdateCountrySection(ctx, "ZZ", "tax", nil, &actor, "clear tax")
	require.NoError(t, err)
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT config FROM config.country_profiles WHERE scope_level='country' AND country_code='ZZ'`).Scan(&liveCfg))
	if _, ok := countrySection(t, liveCfg, "tax"); ok {
		t.Error("tax should be cleared")
	}

	// Missing target version → clean not-found.
	_, err = store.RollbackCountryConfig(ctx, "ZZ", 99, &actor, "nope")
	assert.ErrorIs(t, err, customizations.ErrConfigVersionNotFound)
}

func TestCountryConfig_UnknownCountryAndBadSection(t *testing.T) {
	store, _ := newCountryConfigStore(t)
	ctx := context.Background()
	actor := domain.NewID()

	// Region-only / unknown country code → ErrNotFound.
	_, err := store.UpdateCountrySection(ctx, "XX", "tax", json.RawMessage(`{"vat":1}`), &actor, "")
	assert.ErrorIs(t, err, domain.ErrNotFound)

	// Non-editable section → rejected (store guards too, not just the handler).
	_, err = store.UpdateCountrySection(ctx, "ZZ", "bogus", json.RawMessage(`{}`), &actor, "")
	assert.Error(t, err)
}
