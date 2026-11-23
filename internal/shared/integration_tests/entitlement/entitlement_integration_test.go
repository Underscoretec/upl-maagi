//go:build integration

// EntitlementService integration tests (plans/RBAC S3): per-plan storage reserve
// (atomic, race-free), count quotas, and module toggles — against a migrated clone
// with RLS enforced as app_user. config.plans/plan_quotas/plan_modules are seeded
// by the S2 migration present in the clone.
package entitlement

import (
	"context"
	"errors"
	"log"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	svc "maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	repos "maagi/internal/shared/infrastructure/repositories"
	sit "maagi/internal/shared/integration_tests"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("entitlement integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

// newService returns an EntitlementService over a fresh migrated clone, with the
// execution role set to app_user so RLS is enforced (restored on cleanup), plus the
// raw pool for seeding FK parents.
func newService(t *testing.T) (*svc.EntitlementService, *pgxpool.Pool) {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err, "open pgx pool over migrated clone")
	t.Cleanup(pool.Close)

	prev := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	t.Cleanup(func() { database.SetExecutionRole(prev) })

	return svc.NewEntitlementService(repos.NewPostgresEntitlementStore(pool)), pool
}

// seedTenantOrg inserts a tenant.organizations row bound to planCode (direct
// superuser Exec → bypasses RLS; FK parent for the usage counter).
func seedTenantOrg(t *testing.T, pool *pgxpool.Pool, tenantID domain.ID, planCode string) {
	t.Helper()
	id := tenantID.String()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO tenant.organizations
			(id, tenant_id, name, slug, agency_type, status, plan_code,
			 subscription, onboarding_state, company_info,
			 billing_info, payment_methods, localization, integrations,
			 created_by, updated_by, created_at, updated_at)
		VALUES ($1, $1, $2, $3, 'independent_agency', 'active', $4,
			 '{}'::jsonb,'{}'::jsonb,'{}'::jsonb,
			 '{}'::jsonb,'[]'::jsonb,'{}'::jsonb,'[]'::jsonb,
			 $1, $1, NOW(), NOW())
		ON CONFLICT (id) DO UPDATE SET plan_code = EXCLUDED.plan_code`,
		id, "Test Org "+id, "org-"+id, planCode)
	require.NoError(t, err, "seed tenant.organizations")
}

// ctxFor returns a context carrying the app_user role for RunInTenantTx.
func ctxFor() context.Context {
	return database.ContextWithUserRole(context.Background(), "app_user")
}

func TestReserveStorage_WithinAndOverCap(t *testing.T) {
	es, pool := newService(t)
	tid := domain.NewID()
	seedTenantOrg(t, pool, tid, "starter") // storage_bytes = 5 GiB
	ctx := ctxFor()

	const gib = int64(1073741824)
	// 4 GiB fits.
	require.NoError(t, es.ReserveStorage(ctx, tid, 4*gib))
	used, limit, err := es.StorageUsage(ctx, tid)
	require.NoError(t, err)
	assert.Equal(t, 4*gib, used)
	require.NotNil(t, limit)
	assert.Equal(t, 5*gib, *limit)

	// Another 2 GiB would exceed the 5 GiB cap → rejected, counter unchanged.
	err = es.ReserveStorage(ctx, tid, 2*gib)
	assert.ErrorIs(t, err, svc.ErrStorageQuotaExceeded)
	used, _, _ = es.StorageUsage(ctx, tid)
	assert.Equal(t, 4*gib, used, "counter must not move on a rejected reserve")

	// Exactly the remaining 1 GiB fits.
	require.NoError(t, es.ReserveStorage(ctx, tid, gib))
	used, _, _ = es.StorageUsage(ctx, tid)
	assert.Equal(t, 5*gib, used)

	// Release 2 GiB and reserve again.
	require.NoError(t, es.ReleaseStorage(ctx, tid, 2*gib))
	used, _, _ = es.StorageUsage(ctx, tid)
	assert.Equal(t, 3*gib, used)
	require.NoError(t, es.ReserveStorage(ctx, tid, 2*gib))
}

func TestReserveStorage_UnlimitedEnterprise(t *testing.T) {
	es, pool := newService(t)
	tid := domain.NewID()
	seedTenantOrg(t, pool, tid, "enterprise") // storage_bytes = NULL (unlimited)
	ctx := ctxFor()

	require.NoError(t, es.ReserveStorage(ctx, tid, 100*1073741824)) // 100 GiB, no cap
	_, limit, err := es.StorageUsage(ctx, tid)
	require.NoError(t, err)
	assert.Nil(t, limit, "enterprise storage is unlimited")
}

func TestCheckQuota(t *testing.T) {
	es, pool := newService(t)
	tid := domain.NewID()
	seedTenantOrg(t, pool, tid, "starter") // users=10, custom_roles=0
	ctx := ctxFor()

	assert.NoError(t, es.CheckQuota(ctx, tid, "users", 9))                      // 9 < 10
	assert.ErrorIs(t, es.CheckQuota(ctx, tid, "users", 10), svc.ErrQuotaExceeded) // at cap
	assert.ErrorIs(t, es.CheckQuota(ctx, tid, "custom_roles", 0), svc.ErrQuotaExceeded) // starter: zero

	// Unlimited key on enterprise.
	ent := domain.NewID()
	seedTenantOrg(t, pool, ent, "enterprise")
	assert.NoError(t, es.CheckQuota(ctx, ent, "users", 100000))
}

func TestModuleEnabled(t *testing.T) {
	es, pool := newService(t)
	ctx := ctxFor()

	st := domain.NewID()
	seedTenantOrg(t, pool, st, "starter")
	en, err := es.ModuleEnabled(ctx, st, "properties")
	require.NoError(t, err)
	assert.True(t, en, "starter has properties")
	ins, err := es.ModuleEnabled(ctx, st, "insights")
	require.NoError(t, err)
	assert.False(t, ins, "starter lacks insights")

	ent := domain.NewID()
	seedTenantOrg(t, pool, ent, "enterprise")
	ins2, err := es.ModuleEnabled(ctx, ent, "insights")
	require.NoError(t, err)
	assert.True(t, ins2, "enterprise has insights")
}

// TestReconcileStorage_TruesUpFromFiles proves the safety-net recompute: a counter
// inflated by reservations is trued up to the authoritative storage.files total. With
// no file rows for the tenant, reconcile zeroes the counter.
func TestReconcileStorage_TruesUpFromFiles(t *testing.T) {
	es, pool := newService(t)
	tid := domain.NewID()
	seedTenantOrg(t, pool, tid, "enterprise") // unlimited, so the reserve always admits
	ctx := ctxFor()

	const gib = int64(1073741824)
	require.NoError(t, es.ReserveStorage(ctx, tid, 3*gib))
	used, _, err := es.StorageUsage(ctx, tid)
	require.NoError(t, err)
	assert.Equal(t, 3*gib, used, "counter inflated by the reservation")

	// No storage.files rows exist for this tenant → reconcile recomputes to 0.
	require.NoError(t, es.ReconcileStorage(ctx, tid))
	used, _, err = es.StorageUsage(ctx, tid)
	require.NoError(t, err)
	assert.Equal(t, int64(0), used, "reconcile trues the counter up to the storage.files total (0)")
}

// TestReserveStorage_Concurrent proves the reserve is race-free: 10 concurrent
// 1 GiB reservations against a 5 GiB cap admit exactly 5 and reject the rest, and
// the counter never exceeds the cap.
func TestReserveStorage_Concurrent(t *testing.T) {
	es, pool := newService(t)
	tid := domain.NewID()
	seedTenantOrg(t, pool, tid, "starter") // 5 GiB
	ctx := ctxFor()

	const gib = int64(1073741824)
	const n = 10
	var admitted, rejected int64
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := es.ReserveStorage(ctx, tid, gib)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				admitted++
			} else if errors.Is(err, svc.ErrStorageQuotaExceeded) {
				rejected++
			} else {
				t.Errorf("unexpected reserve error: %v", err)
			}
		}()
	}
	wg.Wait()

	assert.Equal(t, int64(5), admitted, "exactly 5 GiB-reservations fit in a 5 GiB cap")
	assert.Equal(t, int64(5), rejected)
	used, limit, err := es.StorageUsage(ctx, tid)
	require.NoError(t, err)
	assert.Equal(t, 5*gib, used)
	require.NotNil(t, limit)
	assert.LessOrEqual(t, used, *limit, "invariant: used never exceeds cap")
}
