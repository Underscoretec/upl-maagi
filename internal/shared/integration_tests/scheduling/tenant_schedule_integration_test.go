//go:build integration

// tenant_schedule + schedule_execution sqlc/pgx integration tests.
//
// Unlike schedule_definition/execution (GLOBAL tables run on RunInSystemTx as the
// container superuser), messaging.tenant_schedules is ENABLE + FORCE ROW LEVEL
// SECURITY. A superuser connection BYPASSES RLS, which would mask the very bug we
// must guard against (issue #914). So these tests set the execution role to
// app_user (NOBYPASSRLS) via database.SetExecutionRole — RunInTenantTx /
// RunInSystemTx then `SET LOCAL ROLE app_user`, so RLS is actually enforced and:
//
//   - tenant-scoped reads/writes are isolated to the ctx/entity tenant, and
//   - the cron scheduler's cross-tenant reads (FindAllActive /
//     FindActiveSchedulesDueForExecution) still return EVERY tenant's rows,
//     because they go through the messaging.list_*_tenant_schedules SECURITY
//     DEFINER functions that bypass RLS for that narrow, audited path.
package scheduling

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
	"maagi/internal/shared/infrastructure/database"
	repos "maagi/internal/shared/infrastructure/repositories"
	riverjobs "maagi/internal/shared/infrastructure/scheduler/riverjobs"
)

// newTenantScheduleTestRepos returns the tenant_schedule + definition + execution
// repos bound to a fresh migrated clone, plus the raw pool (superuser — for
// seeding FK parents), with the execution role set to app_user so RunInTenantTx /
// RunInSystemTx enforce RLS (restored on cleanup).
func newTenantScheduleTestRepos(t *testing.T) (scheduling.TenantScheduleRepository, scheduling.ScheduleDefinitionRepository, scheduling.ScheduleExecutionRepository, *pgxpool.Pool) {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err, "open pgx pool over migrated clone")
	t.Cleanup(pool.Close)

	prev := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	t.Cleanup(func() { database.SetExecutionRole(prev) })

	return repos.NewPostgresTenantScheduleRepository(pool),
		repos.NewPostgresScheduleDefinitionRepository(pool),
		repos.NewPostgresScheduleExecutionRepository(pool),
		pool
}

// seedTenantOrg inserts a minimal tenant.organizations row (FK parent for
// tenant_schedules) via a direct pool.Exec — no RunInTenantTx wrapper, so it runs
// as the connecting superuser and bypasses RLS.
func seedTenantOrg(t *testing.T, pool *pgxpool.Pool, tenantID domain.ID) {
	t.Helper()
	id := tenantID.String()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO tenant.organizations
			(id, tenant_id, name, slug, agency_type, status,
			 subscription, onboarding_state, company_info,
			 billing_info, payment_methods, localization, integrations,
			 created_by, updated_by, created_at, updated_at)
		VALUES ($1, $1, $2, $3, 'independent_agency', 'active',
			 '{}'::jsonb,'{}'::jsonb,'{}'::jsonb,
			 '{}'::jsonb,'[]'::jsonb,'{}'::jsonb,'[]'::jsonb,
			 $1, $1, NOW(), NOW())
		ON CONFLICT (id) DO NOTHING`,
		id, "Test Org "+id, "org-"+id)
	require.NoError(t, err, "seed tenant.organizations")
}

// seedUser inserts a identity.users row (created_by/updated_by FK parent)
// under the given tenant, via a direct superuser pool.Exec (bypasses RLS).
func seedUser(t *testing.T, pool *pgxpool.Pool, userID, tenantID domain.ID) {
	t.Helper()
	uid := userID.String()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO identity.users (id, tenant_id, email, password_hash, status)
		VALUES ($1, $2, $3, 'x', 'active')
		ON CONFLICT (id) DO NOTHING`,
		uid, tenantID.String(), "sched-"+uid+"@test.local")
	require.NoError(t, err, "seed identity.users")
}

// seedDef creates a schedule definition (GLOBAL, no RLS) to satisfy the
// tenant_schedules.schedule_definition_id FK.
func seedDef(t *testing.T, defRepo scheduling.ScheduleDefinitionRepository, scheduleType string) domain.ID {
	t.Helper()
	def := scheduling.NewScheduleDefinition(scheduleType, "TS Test "+scheduleType,
		scheduling.CategoryNotification, "schedule."+scheduleType+".triggered", "schedule-events")
	require.NoError(t, defRepo.Create(context.Background(), def))
	return def.ID
}

// systemUser is the seeded platform system user (created_by/updated_by FK →
// identity.users). Using it avoids seeding a full user + its FK chain.
var systemUser = domain.MustParseID("00000000-0000-0000-0000-000000000001")

func newSchedule(t *testing.T, tenantID, defID domain.ID, name string, nextRun *time.Time) *scheduling.TenantSchedule {
	t.Helper()
	s, err := scheduling.NewTenantSchedule(tenantID, defID, systemUser, name, "UTC", "0 9 * * *", map[string]interface{}{})
	require.NoError(t, err)
	if nextRun != nil {
		s.SetNextRunAt(nextRun)
	}
	return s
}

func TestTenantSchedule_RLS_And_CrossTenant(t *testing.T) {
	tsRepo, defRepo, _, pool := newTenantScheduleTestRepos(t)
	ctx := context.Background()

	tenantA := domain.NewID()
	tenantB := domain.NewID()
	seedTenantOrg(t, pool, tenantA)
	seedTenantOrg(t, pool, tenantB)
	seedUser(t, pool, systemUser, tenantA)
	defID := seedDef(t, defRepo, "qatest_ts_rls")

	past := time.Now().UTC().Add(-time.Hour)
	aSched := newSchedule(t, tenantA, defID, "tenantA-active", &past)
	bSched := newSchedule(t, tenantB, defID, "tenantB-active", &past)
	require.NoError(t, tsRepo.Create(ctx, aSched), "create tenant A schedule under RunInTenantTx(A) satisfies the WITH CHECK policy")
	require.NoError(t, tsRepo.Create(ctx, bSched))

	t.Run("RLS isolates tenant-scoped reads", func(t *testing.T) {
		// Tenant A's filtered list sees only A.
		got, err := tsRepo.FindAll(ctx, &scheduling.TenantScheduleFilter{TenantID: &tenantA})
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, aSched.ID, got[0].ID)

		// Cross-tenant point read is invisible under RLS + the tenant predicate
		// (returns a not_found domain error, never tenant A's row).
		_, err = tsRepo.FindByIDAndTenant(ctx, aSched.ID, tenantB)
		require.Error(t, err, "tenant B must not see tenant A's schedule")
		assert.Contains(t, err.Error(), "not_found")

		own, err := tsRepo.FindByIDAndTenant(ctx, aSched.ID, tenantA)
		require.NoError(t, err)
		require.NotNil(t, own)
		assert.Equal(t, "tenantA-active", own.Name)
	})

	t.Run("SECURITY DEFINER cross-tenant reads return ALL tenants (issue #914 fix)", func(t *testing.T) {
		// FindAllActive runs as app_user (NOBYPASSRLS) with no tenant GUC; without
		// the SECURITY DEFINER function this returns zero rows under FORCE RLS.
		all, err := tsRepo.FindAllActive(ctx)
		require.NoError(t, err)
		ids := map[string]bool{}
		for _, s := range all {
			ids[s.ID.String()] = true
		}
		assert.True(t, ids[aSched.ID.String()], "cross-tenant read must include tenant A")
		assert.True(t, ids[bSched.ID.String()], "cross-tenant read must include tenant B")

		due, err := tsRepo.FindActiveSchedulesDueForExecution(ctx, time.Now().UTC())
		require.NoError(t, err)
		dueIDs := map[string]bool{}
		for _, s := range due {
			dueIDs[s.ID.String()] = true
		}
		assert.True(t, dueIDs[aSched.ID.String()] && dueIDs[bSched.ID.String()],
			"both tenants' due schedules must be returned across tenants")
	})

	t.Run("soft delete hides the row from tenant + cross-tenant reads", func(t *testing.T) {
		require.NoError(t, tsRepo.SoftDelete(database.ContextWithTenant(ctx, tenantA.String()), aSched.ID, systemUser))

		got, err := tsRepo.FindAll(ctx, &scheduling.TenantScheduleFilter{TenantID: &tenantA})
		require.NoError(t, err)
		assert.Empty(t, got, "soft-deleted row is filtered from tenant reads")

		all, err := tsRepo.FindAllActive(ctx)
		require.NoError(t, err)
		for _, s := range all {
			assert.NotEqual(t, aSched.ID, s.ID, "soft-deleted row excluded from the cross-tenant active read")
		}
	})

	t.Run("optimistic lock rejects a stale version", func(t *testing.T) {
		// Two independent reads at the same DB version simulate concurrent writers.
		// (UpdateWithOptimisticLock owns the version bump — the domain Update*
		// helpers that also bump Version are not used here.)
		first, err := tsRepo.FindByIDAndTenant(ctx, bSched.ID, tenantB)
		require.NoError(t, err)
		second, err := tsRepo.FindByIDAndTenant(ctx, bSched.ID, tenantB)
		require.NoError(t, err)

		// First writer wins (DB version advances).
		require.NoError(t, tsRepo.UpdateWithOptimisticLock(ctx, first))

		// Second writer carries the now-stale version → conflict.
		err = tsRepo.UpdateWithOptimisticLock(ctx, second)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "conflict")
	})
}

func TestScheduleExecution_Lifecycle(t *testing.T) {
	tsRepo, defRepo, execRepo, pool := newTenantScheduleTestRepos(t)
	ctx := context.Background()

	tenantA := domain.NewID()
	seedTenantOrg(t, pool, tenantA)
	seedUser(t, pool, systemUser, tenantA)
	defID := seedDef(t, defRepo, "qatest_exec")
	sched := newSchedule(t, tenantA, defID, "exec-parent", nil)
	require.NoError(t, tsRepo.Create(ctx, sched))

	// schedule_execution_history is GLOBAL (no RLS) and FK-references the tenant
	// schedule we just created.
	exec := scheduling.NewScheduleExecution(sched.ID, nil, "schedule.triggered")
	require.NoError(t, execRepo.Create(ctx, exec))
	require.NotEqual(t, domain.ID{}, exec.ID)

	got, err := execRepo.FindByID(ctx, exec.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, sched.ID, got.TenantScheduleID)
	assert.Equal(t, scheduling.ExecutionStatusTriggered, got.Status)

	bySched, err := execRepo.FindByScheduleID(ctx, sched.ID, nil)
	require.NoError(t, err)
	require.Len(t, bySched, 1)

	completedAt := time.Now().UTC()
	got.Status = scheduling.ExecutionStatusCompleted
	got.CompletedAt = &completedAt // domain requires a completion time for completed/failed
	got.ItemsProcessed = 5
	got.ItemsSuccessful = 5
	require.NoError(t, execRepo.Update(ctx, got))

	reread, err := execRepo.FindByID(ctx, exec.ID)
	require.NoError(t, err)
	assert.Equal(t, scheduling.ExecutionStatusCompleted, reread.Status)
	assert.Equal(t, 5, reread.ItemsProcessed)
}

// TestTenantSchedule_ClaimDueSchedule covers the River dispatcher's exactly-once claim:
// the first claim of a due schedule wins and advances next_run_at; a second claim carrying
// the now-stale observed next_run_at loses (no double-dispatch). The one-time variant parks
// the row (next_run_at → NULL) so it is never re-selected.
func TestTenantSchedule_ClaimDueSchedule(t *testing.T) {
	tsRepo, defRepo, _, pool := newTenantScheduleTestRepos(t)
	ctx := context.Background()

	tenantA := domain.NewID()
	seedTenantOrg(t, pool, tenantA)
	seedUser(t, pool, systemUser, tenantA)
	defID := seedDef(t, defRepo, "qatest_claim")

	past := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	sched := newSchedule(t, tenantA, defID, "claimable", &past)
	require.NoError(t, tsRepo.Create(ctx, sched))

	t.Run("first claim wins, second (stale observed) loses", func(t *testing.T) {
		// Two independent reads at the same next_run_at — simulates two dispatcher ticks.
		first, err := tsRepo.FindByIDAndTenant(ctx, sched.ID, tenantA)
		require.NoError(t, err)
		second, err := tsRepo.FindByIDAndTenant(ctx, sched.ID, tenantA)
		require.NoError(t, err)

		next, err := scheduling.NextRunAt(first.CronExpression, first.Timezone, time.Now().UTC())
		require.NoError(t, err)

		won, err := tsRepo.ClaimDueSchedule(ctx, first, next)
		require.NoError(t, err)
		assert.True(t, won, "first claim wins")

		lost, err := tsRepo.ClaimDueSchedule(ctx, second, next)
		require.NoError(t, err)
		assert.False(t, lost, "second claim with the stale observed next_run_at must lose")

		// next_run_at advanced to the computed future slot, and the row is no longer due.
		reread, err := tsRepo.FindByIDAndTenant(ctx, sched.ID, tenantA)
		require.NoError(t, err)
		require.NotNil(t, reread.NextRunAt)
		assert.True(t, reread.NextRunAt.After(time.Now().UTC()), "next_run_at advanced to a future slot")
		due, err := tsRepo.FindActiveSchedulesDueForExecution(ctx, time.Now().UTC())
		require.NoError(t, err)
		for _, d := range due {
			assert.NotEqual(t, sched.ID, d.ID, "claimed schedule no longer appears due")
		}
	})

	t.Run("one-time claim parks the row (next_run_at NULL)", func(t *testing.T) {
		onePast := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Second)
		one := newSchedule(t, tenantA, defID, "one-time", &onePast)
		one.OccurrenceType = scheduling.OccurrenceTypeOneTime
		one.EventStartTime = &onePast // one-time events require an event_start_time
		require.NoError(t, tsRepo.Create(ctx, one))

		loaded, err := tsRepo.FindByIDAndTenant(ctx, one.ID, tenantA)
		require.NoError(t, err)
		won, err := tsRepo.ClaimDueSchedule(ctx, loaded, nil) // one-time → no next
		require.NoError(t, err)
		assert.True(t, won)

		reread, err := tsRepo.FindByIDAndTenant(ctx, one.ID, tenantA)
		require.NoError(t, err)
		assert.Nil(t, reread.NextRunAt, "one-time schedule parked (next_run_at NULL)")
	})
}

// TestNormalizeNextRun covers the River engine's first-boot repair: active recurring
// schedules with a NULL next_run_at (which the dispatcher's due query would never
// select) get seeded to their next cron slot; rows that already have a value, and
// one-time schedules, are left untouched.
func TestNormalizeNextRun(t *testing.T) {
	tsRepo, defRepo, _, pool := newTenantScheduleTestRepos(t)
	ctx := context.Background()

	tenantA := domain.NewID()
	seedTenantOrg(t, pool, tenantA)
	seedUser(t, pool, systemUser, tenantA)
	defID := seedDef(t, defRepo, "qatest_normalize")

	// (1) active recurring, next_run_at NULL → should be seeded.
	nullSched := newSchedule(t, tenantA, defID, "null-nextrun", nil)
	require.NoError(t, tsRepo.Create(ctx, nullSched))

	// (2) active recurring WITH a (stale past) next_run_at → left untouched (fires once).
	past := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	hasSched := newSchedule(t, tenantA, defID, "has-nextrun", &past)
	require.NoError(t, tsRepo.Create(ctx, hasSched))

	// (3) PAST one-time, non-calendar → left untouched (don't auto-fire stale events).
	pastOne := newSchedule(t, tenantA, defID, "one-time-past", nil)
	pastOne.OccurrenceType = scheduling.OccurrenceTypeOneTime
	pastOne.EventStartTime = &past
	require.NoError(t, tsRepo.Create(ctx, pastOne))

	// (4) FUTURE one-time, non-calendar → seeded with next_run_at = event_start_time.
	future := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	futureOne := newSchedule(t, tenantA, defID, "one-time-future", nil)
	futureOne.OccurrenceType = scheduling.OccurrenceTypeOneTime
	futureOne.EventStartTime = &future
	require.NoError(t, tsRepo.Create(ctx, futureOne))

	// (5) FUTURE one-time CALENDAR event → left untouched (display entry, never dispatches).
	calEvent := newSchedule(t, tenantA, defID, "calendar-event", nil)
	calEvent.OccurrenceType = scheduling.OccurrenceTypeOneTime
	calEvent.IsCalendarEvent = true
	calEvent.CalendarEventType = "viewing"
	calEvent.EventStartTime = &future
	require.NoError(t, tsRepo.Create(ctx, calEvent))

	n, err := riverjobs.NormalizeNextRun(ctx, tsRepo, nil)
	require.NoError(t, err)
	assert.Equal(t, 2, n, "the null recurring + the future non-calendar one-time are normalized")

	// (1) recurring now has a future next_run_at.
	got1, err := tsRepo.FindByIDAndTenant(ctx, nullSched.ID, tenantA)
	require.NoError(t, err)
	require.NotNil(t, got1.NextRunAt, "null recurring schedule seeded")
	assert.True(t, got1.NextRunAt.After(time.Now().UTC()))

	// (2) recurring with an existing value — unchanged.
	got2, err := tsRepo.FindByIDAndTenant(ctx, hasSched.ID, tenantA)
	require.NoError(t, err)
	require.NotNil(t, got2.NextRunAt)
	assert.True(t, past.Equal(*got2.NextRunAt), "existing next_run_at left untouched")

	// (3) past one-time — still NULL.
	got3, err := tsRepo.FindByIDAndTenant(ctx, pastOne.ID, tenantA)
	require.NoError(t, err)
	assert.Nil(t, got3.NextRunAt, "past one-time not normalized")

	// (4) future one-time — seeded to event_start_time.
	got4, err := tsRepo.FindByIDAndTenant(ctx, futureOne.ID, tenantA)
	require.NoError(t, err)
	require.NotNil(t, got4.NextRunAt, "future one-time seeded")
	assert.True(t, future.Equal(*got4.NextRunAt), "one-time next_run_at = event_start_time")

	// (5) calendar event — still NULL.
	got5, err := tsRepo.FindByIDAndTenant(ctx, calEvent.ID, tenantA)
	require.NoError(t, err)
	assert.Nil(t, got5.NextRunAt, "calendar event not normalized")

	// Idempotent: a second pass normalizes nothing.
	n2, err := riverjobs.NormalizeNextRun(ctx, tsRepo, nil)
	require.NoError(t, err)
	assert.Equal(t, 0, n2, "second normalization pass is a no-op")
}
