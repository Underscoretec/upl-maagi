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

// newEntityStore returns the L3 entity-config store over a fresh migrated clone, with the execution role
// set to app_user (so forced RLS actually applies), plus a seeded tenant to own the rows.
func newEntityStore(t *testing.T) (*repos.PostgresEntityConfigStore, *pgxpool.Pool, domain.ID) {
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
	return repos.NewPostgresEntityConfigStore(pool), pool, tenant
}

// seedOrg inserts a tenant.organizations row via a direct (superuser) Exec — bypasses RLS.
func seedOrg(t *testing.T, pool *pgxpool.Pool, tenant domain.ID) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`INSERT INTO tenant.organizations
			(id, tenant_id, name, slug, agency_type, status,
			 subscription, onboarding_state, company_info,
			 billing_info, payment_methods, localization, integrations,
			 created_by, updated_by, created_at, updated_at)
		 VALUES ($1, $1, $2, $3, 'independent_agency', 'active',
			 '{}'::jsonb,'{}'::jsonb,'{}'::jsonb,
			 '{}'::jsonb,'[]'::jsonb,'{}'::jsonb,'[]'::jsonb,
			 $1, $1, NOW(), NOW())
		 ON CONFLICT (id) DO NOTHING`,
		tenant.UUID(), "Org "+tenant.String(), "org-"+tenant.String())
	require.NoError(t, err)
}

// TestEntityConfig_WriteReadClearVersion exercises the full read-merge-write + versioning path through
// forced RLS: first write (version 1), merge + clear (version 2), and the version history rows.
func TestEntityConfig_WriteReadClearVersion(t *testing.T) {
	store, pool, tenant := newEntityStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	ref := customizations.EntityRef{TenantID: tenant, Type: customizations.EntityKindLease, ID: domain.NewID()}

	// 1) Empty before any write.
	got, err := store.GetEntityOverrides(ctx, ref)
	require.NoError(t, err)
	assert.Empty(t, got.Overrides)
	assert.Equal(t, 0, got.Version)

	// 2) First write → version 1.
	require.NoError(t, store.ApplyEntityOverrides(ctx, ref, &tenant, "set basis+deposit", []customizations.ConfigKnobWrite{
		{Key: "billing.payment_schedule.due_day", Value: json.RawMessage(`5`)},
		{Key: "billing.first_payment.security_deposit_months", Value: json.RawMessage(`3`)},
	}))
	got, err = store.GetEntityOverrides(ctx, ref)
	require.NoError(t, err)
	assert.Equal(t, 1, got.Version)
	assert.JSONEq(t, `5`, string(mustGet(t, got, "billing.payment_schedule.due_day")))
	assert.JSONEq(t, `3`, string(mustGet(t, got, "billing.first_payment.security_deposit_months")))

	// 3) Merge: clear due_day (null), add a renewal knob → version 2.
	require.NoError(t, store.ApplyEntityOverrides(ctx, ref, &tenant, "clear due_day, add renewal", []customizations.ConfigKnobWrite{
		{Key: "billing.payment_schedule.due_day", Value: json.RawMessage(`null`)},
		{Key: "billing.renewal.advance_rent_months", Value: json.RawMessage(`1`)},
	}))
	got, err = store.GetEntityOverrides(ctx, ref)
	require.NoError(t, err)
	assert.Equal(t, 2, got.Version)
	if _, ok := got.Get("billing.payment_schedule.due_day"); ok {
		t.Errorf("due_day should be cleared")
	}
	assert.JSONEq(t, `3`, string(mustGet(t, got, "billing.first_payment.security_deposit_months")), "deposit preserved across merge")
	assert.JSONEq(t, `1`, string(mustGet(t, got, "billing.renewal.advance_rent_months")))

	// 4) Two version-history rows recorded (under the tenant's RLS).
	assert.Equal(t, 2, countVersions(t, pool, tenant, ref), "two version-history rows")
}

// TestEntityConfig_RLSIsolation proves one tenant cannot read another's entity overrides.
func TestEntityConfig_RLSIsolation(t *testing.T) {
	store, pool, tenantA := newEntityStore(t)
	tenantB := domain.NewID()
	seedOrg(t, pool, tenantB)

	leaseID := domain.NewID()
	refA := customizations.EntityRef{TenantID: tenantA, Type: customizations.EntityKindLease, ID: leaseID}
	ctxA := database.ContextWithTenant(context.Background(), tenantA.String())
	require.NoError(t, store.ApplyEntityOverrides(ctxA, refA, &tenantA, "", []customizations.ConfigKnobWrite{
		{Key: "billing.payment_schedule.due_day", Value: json.RawMessage(`7`)},
	}))

	// Tenant B, same (type,id) → sees nothing (RLS).
	refB := customizations.EntityRef{TenantID: tenantB, Type: customizations.EntityKindLease, ID: leaseID}
	ctxB := database.ContextWithTenant(context.Background(), tenantB.String())
	got, err := store.GetEntityOverrides(ctxB, refB)
	require.NoError(t, err)
	assert.Empty(t, got.Overrides, "tenant B must not see tenant A's overrides")
}

// TestEntityConfig_UnknownKindRejected guards the entity-kind allowlist.
func TestEntityConfig_UnknownKindRejected(t *testing.T) {
	store, _, tenant := newEntityStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	_, err := store.GetEntityOverrides(ctx, customizations.EntityRef{TenantID: tenant, Type: "galaxy", ID: domain.NewID()})
	require.Error(t, err)
}

func mustGet(t *testing.T, o customizations.EntityOverrides, key string) json.RawMessage {
	t.Helper()
	v, ok := o.Get(key)
	require.Truef(t, ok, "override %q missing", key)
	return v
}

func countVersions(t *testing.T, pool *pgxpool.Pool, tenant domain.ID, ref customizations.EntityRef) int {
	t.Helper()
	var n int
	err := database.RunInTenantTx(context.Background(), pool, tenant.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx,
				`SELECT count(*) FROM config.entity_config_versions
				 WHERE tenant_id=$1 AND entity_type=$2 AND entity_id=$3`,
				tenant.UUID(), ref.Type, ref.ID.UUID()).Scan(&n)
		})
	require.NoError(t, err)
	return n
}
