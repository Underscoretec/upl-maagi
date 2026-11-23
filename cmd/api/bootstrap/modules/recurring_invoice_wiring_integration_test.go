//go:build integration

// Integration tests for the bootstrap RLS/system adapters that back the rolling
// invoice sweeper, after their GORM→pgx conversion:
//   - tenantListerAdapter.ListActiveTenantIDs — the real query logic: a pgx read
//     of the SECURITY DEFINER tenant.list_tenants_for_workflow_reconciler() under
//     RunInSystemTx, excluding terminal-status tenants.
//   - sysRunner / rlsRunner — thin wrappers over RunInSystemTx / RunInTenantTx;
//     smoke-checked here so the adapters are no longer un-exercised bootstrap glue.
//
// Each test runs against a fresh, already-migrated clone from the shared package
// testbed (see TestMain), using a real pgx pool over the clone DSN.

package modules

import (
	"context"
	"database/sql"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
)

// setupModulesDB returns a database/sql handle (for seeding FK rows) plus a pgx
// pool over the SAME fresh, migrated clone — the pool backs the adapters under test.
func setupModulesDB(t *testing.T) (*sql.DB, *pgxpool.Pool) {
	t.Helper()
	clone := testbed.CloneMigrated(t)
	pool, err := sharedb.NewPilotPgxPool(context.Background(), clone.DSN)
	require.NoError(t, err, "open pgx pool over the clone")
	t.Cleanup(pool.Close)
	return clone.SQL, pool
}

// seedOrgStatus inserts a tenant.organizations row with the given status.
func seedOrgStatus(t *testing.T, db *sql.DB, id domain.ID, status string) {
	t.Helper()
	s := id.String()
	_, err := db.Exec(`
		INSERT INTO tenant.organizations
			(id, tenant_id, name, slug, agency_type, status,
			 subscription, onboarding_state, company_info,
			 billing_info, payment_methods, localization, integrations,
			 created_by, updated_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, 'independent_agency', $5,
			 '{}'::jsonb,'{}'::jsonb,'{}'::jsonb,
			 '{}'::jsonb,'[]'::jsonb,'{}'::jsonb,'[]'::jsonb,
			 $6, $7, NOW(), NOW())`,
		s, s, "Org "+s, "org-"+s, status, s, s)
	require.NoError(t, err)
}

// TestTenantListerAdapter_ListActiveTenantIDs_Integration proves the pgx read of
// the SECURITY DEFINER function returns active tenants and excludes terminal ones.
func TestTenantListerAdapter_ListActiveTenantIDs_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	db, pool := setupModulesDB(t)

	activeID := domain.NewID()
	suspendedID := domain.NewID()
	seedOrgStatus(t, db, activeID, "active")
	seedOrgStatus(t, db, suspendedID, "suspended")

	ids, err := tenantListerAdapter{pool: pool}.ListActiveTenantIDs(context.Background())
	require.NoError(t, err)

	assert.Contains(t, ids, activeID, "an active tenant must be listed")
	assert.NotContains(t, ids, suspendedID, "a suspended tenant must be excluded")
}

// TestSysRunner_RunsFn_Integration proves sysRunner establishes a system tx
// (SET LOCAL ROLE on the pool) and runs the callback.
func TestSysRunner_RunsFn_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	_, pool := setupModulesDB(t)

	ran := false
	err := sysRunner{pool: pool}.RunInSystem(context.Background(), func(context.Context) error {
		ran = true
		return nil
	})
	require.NoError(t, err)
	assert.True(t, ran, "sysRunner must run the callback")
}

// TestRlsRunner_RunsFnInTenant_Integration proves rlsRunner opens a tenant tx
// (SET LOCAL ROLE app_user + tenant GUC) on the pool and runs the callback.
func TestRlsRunner_RunsFnInTenant_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	db, pool := setupModulesDB(t)

	tenantID := domain.NewID()
	seedOrgStatus(t, db, tenantID, "active")

	ran := false
	err := rlsRunner{pool: pool}.RunInTenant(context.Background(), tenantID, func(context.Context) error {
		ran = true
		return nil
	})
	require.NoError(t, err)
	assert.True(t, ran, "rlsRunner must run the callback inside the tenant tx")
}
