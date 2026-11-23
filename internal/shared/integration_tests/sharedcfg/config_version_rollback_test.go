//go:build integration

package sharedcfg

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	repos "maagi/internal/shared/infrastructure/repositories"
)

// config_version_rollback_test.go — CFG.5b. One shared suite over the generic ListVersions + Rollback
// helper as applied by each config.* store (L3 entity, L2 tenant, L0 platform). Each layer proves the
// same contract: list is newest-first with the right change_kind/snapshots; rollback appends a NEW
// 'rollback' version (history immutable) with rolled_back_from set, restores the live row to the target
// snapshot, and a missing target version is a clean ErrConfigVersionNotFound.

// decodeSnapshot unmarshals a version-row snapshot blob into the canonical key->raw map.
func decodeSnapshot(t *testing.T, snap []byte) map[string]json.RawMessage {
	t.Helper()
	m := map[string]json.RawMessage{}
	require.NoError(t, json.Unmarshal(snap, &m))
	return m
}

// --- L3 entity -------------------------------------------------------------

func TestConfigVersion_EntityListAndRollback(t *testing.T) {
	store, _, tenant := newEntityStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	ref := customizations.EntityRef{TenantID: tenant, Type: customizations.EntityKindLease, ID: domain.NewID()}

	// v1: due_day=5, deposit=3.
	require.NoError(t, store.ApplyEntityOverrides(ctx, ref, &tenant, "v1", []customizations.ConfigKnobWrite{
		{Key: "billing.payment_schedule.due_day", Value: json.RawMessage(`5`)},
		{Key: "billing.first_payment.security_deposit_months", Value: json.RawMessage(`3`)},
	}))
	// v2: clear due_day, add renewal.
	require.NoError(t, store.ApplyEntityOverrides(ctx, ref, &tenant, "v2", []customizations.ConfigKnobWrite{
		{Key: "billing.payment_schedule.due_day", Value: json.RawMessage(`null`)},
		{Key: "billing.renewal.advance_rent_months", Value: json.RawMessage(`1`)},
	}))

	// List → newest first, both 'set'.
	vers, err := store.ListEntityConfigVersions(ctx, ref)
	require.NoError(t, err)
	require.Len(t, vers, 2)
	assert.Equal(t, 2, vers[0].Version)
	assert.Equal(t, "set", vers[0].ChangeKind)
	assert.Nil(t, vers[0].RolledBackFrom)
	assert.Equal(t, 1, vers[1].Version)
	require.NotNil(t, vers[1].ChangedBy)
	assert.Equal(t, tenant, *vers[1].ChangedBy, "changed_by round-trips the actor")
	// v1 snapshot had due_day=5.
	assert.JSONEq(t, `5`, string(decodeSnapshot(t, vers[1].Snapshot)["billing.payment_schedule.due_day"]))

	// Rollback to v1 → new version 3, kind rollback, provenance 1.
	newV, err := store.RollbackEntityConfig(ctx, ref, 1, &tenant, "restore v1")
	require.NoError(t, err)
	assert.Equal(t, 3, newV)

	got, err := store.GetEntityOverrides(ctx, ref)
	require.NoError(t, err)
	assert.Equal(t, 3, got.Version, "live row bumped to the rollback version")
	assert.JSONEq(t, `5`, string(mustGet(t, got, "billing.payment_schedule.due_day")), "due_day restored")
	assert.JSONEq(t, `3`, string(mustGet(t, got, "billing.first_payment.security_deposit_months")))
	if _, ok := got.Get("billing.renewal.advance_rent_months"); ok {
		t.Error("renewal (added in v2) must be gone after rollback to v1")
	}

	vers, err = store.ListEntityConfigVersions(ctx, ref)
	require.NoError(t, err)
	require.Len(t, vers, 3, "rollback appended a row, did not mutate history")
	assert.Equal(t, "rollback", vers[0].ChangeKind)
	require.NotNil(t, vers[0].RolledBackFrom)
	assert.Equal(t, 1, *vers[0].RolledBackFrom)

	// Missing target version → clean not-found.
	_, err = store.RollbackEntityConfig(ctx, ref, 99, &tenant, "nope")
	assert.ErrorIs(t, err, repos.ErrConfigVersionNotFound)
}

// --- L2 tenant -------------------------------------------------------------

func TestConfigVersion_TenantListAndRollback(t *testing.T) {
	store, _, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())

	require.NoError(t, store.ApplyTenantOverrides(ctx, tenant, &tenant, "v1", []customizations.ConfigKnobWrite{
		{Key: "localization.default_currency", Value: json.RawMessage(`"XOF"`)},
		{Key: "statements.owner.attribution_basis", Value: json.RawMessage(`"accrual"`)},
	}))
	require.NoError(t, store.ApplyTenantOverrides(ctx, tenant, &tenant, "v2", []customizations.ConfigKnobWrite{
		{Key: "localization.default_currency", Value: json.RawMessage(`null`)},
		{Key: "identity.allow_self_registration", Value: json.RawMessage(`true`)},
	}))

	vers, err := store.ListTenantConfigVersions(ctx, tenant)
	require.NoError(t, err)
	require.Len(t, vers, 2)
	assert.Equal(t, 2, vers[0].Version)
	assert.Equal(t, 1, vers[1].Version)
	assert.JSONEq(t, `"XOF"`, string(decodeSnapshot(t, vers[1].Snapshot)["localization.default_currency"]))

	newV, err := store.RollbackTenantConfig(ctx, tenant, 1, &tenant, "restore v1")
	require.NoError(t, err)
	assert.Equal(t, 3, newV)

	got, err := store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, 3, got.Version)
	assert.JSONEq(t, `"XOF"`, string(mustGetTenant(t, got, "localization.default_currency")), "currency restored")
	if _, ok := got.Get("identity.allow_self_registration"); ok {
		t.Error("toggle (added in v2) must be gone after rollback to v1")
	}

	vers, err = store.ListTenantConfigVersions(ctx, tenant)
	require.NoError(t, err)
	require.Len(t, vers, 3)
	assert.Equal(t, "rollback", vers[0].ChangeKind)
	require.NotNil(t, vers[0].RolledBackFrom)
	assert.Equal(t, 1, *vers[0].RolledBackFrom)

	_, err = store.RollbackTenantConfig(ctx, tenant, 99, &tenant, "nope")
	assert.ErrorIs(t, err, repos.ErrConfigVersionNotFound)
}

// --- L0 platform (global, no RLS) ------------------------------------------

func TestConfigVersion_PlatformListAndRollback(t *testing.T) {
	_, pool := newPlatformConfig(t)
	store := repos.NewPostgresPlatformConfigStore(pool)
	ctx := context.Background()
	actor := domain.NewID()
	const key = "invoice.tax_line"

	require.NoError(t, store.SetOverride(ctx, key, json.RawMessage(`"manual"`), &actor, "v1"))
	require.NoError(t, store.SetOverride(ctx, key, json.RawMessage(`"auto"`), &actor, "v2"))

	vers, err := store.ListPlatformConfigVersions(ctx, key)
	require.NoError(t, err)
	require.Len(t, vers, 2)
	assert.Equal(t, 2, vers[0].Version)
	assert.JSONEq(t, `"auto"`, string(vers[0].Snapshot))
	assert.Equal(t, 1, vers[1].Version)
	assert.JSONEq(t, `"manual"`, string(vers[1].Snapshot))
	require.NotNil(t, vers[1].ChangedBy)
	assert.Equal(t, actor, *vers[1].ChangedBy)

	newV, err := store.RollbackPlatformConfig(ctx, key, 1, &actor, "restore v1")
	require.NoError(t, err)
	assert.Equal(t, 3, newV)

	// Live override restored to the v1 value.
	v, found, err := store.GetOverride(ctx, key)
	require.NoError(t, err)
	require.True(t, found)
	assert.JSONEq(t, `"manual"`, string(v))

	vers, err = store.ListPlatformConfigVersions(ctx, key)
	require.NoError(t, err)
	require.Len(t, vers, 3)
	assert.Equal(t, "rollback", vers[0].ChangeKind)
	require.NotNil(t, vers[0].RolledBackFrom)
	assert.Equal(t, 1, *vers[0].RolledBackFrom)

	_, err = store.RollbackPlatformConfig(ctx, key, 99, &actor, "nope")
	assert.True(t, errors.Is(err, repos.ErrConfigVersionNotFound))
}
