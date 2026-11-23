//go:build integration

package sharedcfg

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	repos "maagi/internal/shared/infrastructure/repositories"
)

// tenant_config_integration_test.go — CFG.3a. The L2 (tenant) override store over config.tenant_settings,
// the per-tenant analogue of the L3 entity-config store. Proves the read-merge-write + versioning path
// through forced RLS, RLS isolation between tenants, and empty-store semantics (the dual-read fallback
// relies on an absent row returning an empty map, not an error).

// newTenantStore returns the L2 tenant-config store over a fresh migrated clone, execution role app_user
// (so forced RLS applies), plus a seeded tenant to own the row. seedOrg is shared with the entity test.
func newTenantStore(t *testing.T) (*repos.PostgresTenantConfigStore, *pgxpool.Pool, domain.ID) {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	prev := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	t.Cleanup(func() { database.SetExecutionRole(prev) })

	tenant := domain.NewID()
	seedOrg(t, pool, tenant)
	return repos.NewPostgresTenantConfigStore(pool), pool, tenant
}

// TestTenantConfig_WriteReadClearVersion exercises read-merge-write + versioning through forced RLS:
// empty, first write (v1), merge + clear (v2), and the version-history rows.
func TestTenantConfig_WriteReadClearVersion(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())

	// 1) Empty before any write (dual-read fallback depends on this).
	got, err := store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	assert.Empty(t, got.Overrides)
	assert.Equal(t, 0, got.Version)

	// 2) First write → version 1.
	require.NoError(t, store.ApplyTenantOverrides(ctx, tenant, &tenant, "set currency+attribution", []customizations.ConfigKnobWrite{
		{Key: "localization.default_currency", Value: json.RawMessage(`"XOF"`)},
		{Key: "statements.owner.attribution_basis", Value: json.RawMessage(`"accrual"`)},
	}))
	got, err = store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, 1, got.Version)
	assert.JSONEq(t, `"XOF"`, string(mustGetTenant(t, got, "localization.default_currency")))
	assert.JSONEq(t, `"accrual"`, string(mustGetTenant(t, got, "statements.owner.attribution_basis")))

	// 3) Merge: clear currency (null), add a feature toggle → version 2; attribution preserved.
	require.NoError(t, store.ApplyTenantOverrides(ctx, tenant, &tenant, "clear currency, add toggle", []customizations.ConfigKnobWrite{
		{Key: "localization.default_currency", Value: json.RawMessage(`null`)},
		{Key: "identity.allow_self_registration", Value: json.RawMessage(`true`)},
	}))
	got, err = store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, 2, got.Version)
	if _, ok := got.Get("localization.default_currency"); ok {
		t.Errorf("currency should be cleared")
	}
	assert.JSONEq(t, `"accrual"`, string(mustGetTenant(t, got, "statements.owner.attribution_basis")), "attribution preserved across merge")
	assert.JSONEq(t, `true`, string(mustGetTenant(t, got, "identity.allow_self_registration")))

	// 4) Two version-history rows recorded (under the tenant's RLS).
	assert.Equal(t, 2, countTenantVersions(t, pool, tenant), "two version-history rows")
}

// TestTenantConfig_RLSIsolation proves one tenant cannot read another's L2 overrides.
func TestTenantConfig_RLSIsolation(t *testing.T) {
	store, pool, tenantA := newTenantStore(t)
	tenantB := domain.NewID()
	seedOrg(t, pool, tenantB)

	ctxA := database.ContextWithTenant(context.Background(), tenantA.String())
	require.NoError(t, store.ApplyTenantOverrides(ctxA, tenantA, &tenantA, "", []customizations.ConfigKnobWrite{
		{Key: "localization.default_currency", Value: json.RawMessage(`"GHS"`)},
	}))

	ctxB := database.ContextWithTenant(context.Background(), tenantB.String())
	got, err := store.GetTenantOverrides(ctxB, tenantB)
	require.NoError(t, err)
	assert.Empty(t, got.Overrides, "tenant B must not see tenant A's overrides")
}

func mustGetTenant(t *testing.T, o customizations.TenantOverrides, key string) json.RawMessage {
	t.Helper()
	v, ok := o.Get(key)
	require.Truef(t, ok, "override %q missing", key)
	return v
}

func countTenantVersions(t *testing.T, pool *pgxpool.Pool, tenant domain.ID) int {
	t.Helper()
	var n int
	err := database.RunInTenantTx(context.Background(), pool, tenant.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx,
				`SELECT count(*) FROM config.tenant_settings_versions WHERE tenant_id=$1`,
				tenant.UUID()).Scan(&n)
		})
	require.NoError(t, err)
	return n
}
