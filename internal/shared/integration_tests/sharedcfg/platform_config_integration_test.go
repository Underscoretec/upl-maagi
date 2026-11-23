//go:build integration

package sharedcfg

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	repos "maagi/internal/shared/infrastructure/repositories"
)

// newPlatformConfig returns a PlatformConfigProvider over its store + the raw pool
// (for seeding override rows) against a fresh migrated clone.
func newPlatformConfig(t *testing.T) (*customizations.PlatformConfigProvider, *pgxpool.Pool) {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err, "open pgx pool over migrated clone")
	t.Cleanup(pool.Close)
	store := repos.NewPostgresPlatformConfigStore(pool)
	return customizations.NewPlatformConfigProvider(store), pool
}

// TestPlatformConfig_OverrideElseRegistryDefault proves CFG.1 behaviour-neutrality:
// with no override row the provider returns the registry Default (identical to the
// hardcoded Go default today); once a row exists, the DB override wins.
func TestPlatformConfig_OverrideElseRegistryDefault(t *testing.T) {
	provider, pool := newPlatformConfig(t)
	ctx := context.Background()

	// invoice.tax_line has registry Default "auto".
	const key = "invoice.tax_line"

	// 1) Empty table → registry Default.
	v, found, err := provider.Get(ctx, key)
	require.NoError(t, err)
	assert.True(t, found)
	assert.JSONEq(t, `"auto"`, string(v), "no override → registry Default (behaviour-neutral)")

	// 2) Insert an override (platform-admin write; done directly here).
	_, err = pool.Exec(ctx,
		`INSERT INTO config.platform_configs (key, value) VALUES ($1, $2::jsonb)`,
		key, `"manual"`)
	require.NoError(t, err, "seed platform_configs override")

	// 3) Override wins.
	v, found, err = provider.Get(ctx, key)
	require.NoError(t, err)
	assert.True(t, found)
	assert.JSONEq(t, `"manual"`, string(v), "override row wins over the registry Default")

	// GetOverride (what ResolveL0 uses) returns ONLY the DB row — no registry fallback.
	store := repos.NewPostgresPlatformConfigStore(pool)
	ov, ovFound, err := store.GetOverride(ctx, key)
	require.NoError(t, err)
	assert.True(t, ovFound)
	assert.JSONEq(t, `"manual"`, string(ov))
	_, ovFound, err = store.GetOverride(ctx, "no.such.override")
	require.NoError(t, err)
	assert.False(t, ovFound, "GetOverride reports not-found (no registry fallback)")
}

// TestPlatformConfig_WritePath exercises the CFG.6 platform-admin write path: SetOverride upserts the row
// + appends a version, GetOverride reflects it, a second SetOverride bumps the version, and DeleteOverride
// removes the row (reverting to the Go floor) while appending a 'rollback' version.
func TestPlatformConfig_WritePath(t *testing.T) {
	provider, pool := newPlatformConfig(t)
	_ = provider
	ctx := context.Background()
	store := repos.NewPostgresPlatformConfigStore(pool)
	const key = "localization.default_currency"
	actorID := domain.NewID()
	actor := &actorID

	// 1) Set → row present, version 1.
	require.NoError(t, store.SetOverride(ctx, key, []byte(`"USD"`), actor, "switch to USD"))
	ov, found, err := store.GetOverride(ctx, key)
	require.NoError(t, err)
	require.True(t, found)
	assert.JSONEq(t, `"USD"`, string(ov))
	assertVersion(t, pool, key, 1, "set")

	// 2) Set again → version 2, latest value wins.
	require.NoError(t, store.SetOverride(ctx, key, []byte(`"EUR"`), actor, "actually EUR"))
	ov, _, err = store.GetOverride(ctx, key)
	require.NoError(t, err)
	assert.JSONEq(t, `"EUR"`, string(ov))
	assertVersion(t, pool, key, 2, "set")

	// 3) Delete → row gone (reverts to floor), version 3 = rollback recording the removed value.
	existed, err := store.DeleteOverride(ctx, key, actor, "revert to floor")
	require.NoError(t, err)
	assert.True(t, existed)
	_, found, err = store.GetOverride(ctx, key)
	require.NoError(t, err)
	assert.False(t, found, "override removed → GetOverride not found (resolver uses the Go floor)")
	assertVersion(t, pool, key, 3, "rollback")

	// 4) Delete again → nothing to remove.
	existed, err = store.DeleteOverride(ctx, key, actor, "")
	require.NoError(t, err)
	assert.False(t, existed)
}

func assertVersion(t *testing.T, pool *pgxpool.Pool, key string, wantVersion int, wantKind string) {
	t.Helper()
	var version int
	var kind string
	err := pool.QueryRow(context.Background(),
		`SELECT version, change_kind FROM config.platform_config_versions
		  WHERE key = $1 ORDER BY version DESC LIMIT 1`, key).Scan(&version, &kind)
	require.NoError(t, err)
	assert.Equal(t, wantVersion, version, "latest version")
	assert.Equal(t, wantKind, kind, "latest change_kind")
}

// TestPlatformConfig_BaselineVersioning covers the Go-baseline version recorder: first record creates v1,
// an unchanged fingerprint is a no-op, a changed fingerprint records v2, and LatestBaseline/ListBaselines
// reflect the history.
func TestPlatformConfig_BaselineVersioning(t *testing.T) {
	_, pool := newPlatformConfig(t)
	ctx := context.Background()
	store := repos.NewPostgresPlatformConfigStore(pool)

	// none recorded yet.
	_, found, err := store.LatestBaseline(ctx)
	require.NoError(t, err)
	assert.False(t, found)

	// 1) First record → v1.
	v, recorded, err := store.RecordBaselineIfChanged(ctx, "fp-A", []byte(`[{"key":"x"}]`))
	require.NoError(t, err)
	assert.True(t, recorded)
	assert.Equal(t, 1, v)

	// 2) Same fingerprint → no-op, still v1.
	v, recorded, err = store.RecordBaselineIfChanged(ctx, "fp-A", []byte(`[{"key":"x"}]`))
	require.NoError(t, err)
	assert.False(t, recorded, "unchanged fingerprint must not record a new version")
	assert.Equal(t, 1, v)

	// 3) Changed fingerprint → v2.
	v, recorded, err = store.RecordBaselineIfChanged(ctx, "fp-B", []byte(`[{"key":"x"},{"key":"y"}]`))
	require.NoError(t, err)
	assert.True(t, recorded)
	assert.Equal(t, 2, v)

	// LatestBaseline → v2/fp-B.
	latest, found, err := store.LatestBaseline(ctx)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, 2, latest.Version)
	assert.Equal(t, "fp-B", latest.Fingerprint)

	// ListBaselines → newest first, snapshots present.
	all, err := store.ListBaselines(ctx)
	require.NoError(t, err)
	require.Len(t, all, 2)
	assert.Equal(t, 2, all[0].Version)
	assert.Equal(t, 1, all[1].Version)
	assert.JSONEq(t, `[{"key":"x"}]`, string(all[1].Snapshot))
}
