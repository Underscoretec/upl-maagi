//go:build integration

// Package scheduling holds testcontainer-backed integration tests for the shared
// scheduling repositories' sqlc/pgx implementations. It lives in its own package
// (like sqlc_pilot) to avoid an import cycle with the repositories package.
//
// messaging.schedule_definitions is a GLOBAL table, so the repo runs every query
// inside database.RunInSystemTx. No execution role is set in this test process,
// so RunInSystemTx runs as the container's connecting user (which owns the
// schema) — exactly the privileges the migrations grant.
package scheduling

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
	repos "maagi/internal/shared/infrastructure/repositories"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("scheduling integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

// newScheduleDefinitionRepo returns the sqlc/pgx repo bound to a fresh migrated
// database clone.
func newScheduleDefinitionRepo(t *testing.T) scheduling.ScheduleDefinitionRepository {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err, "open pgx pool over migrated clone")
	t.Cleanup(pool.Close)
	return repos.NewPostgresScheduleDefinitionRepository(pool)
}

func newDef(scheduleType, name string, category scheduling.ScheduleCategory) *scheduling.ScheduleDefinition {
	return scheduling.NewScheduleDefinition(
		scheduleType, name, category,
		"schedule."+scheduleType+".triggered", "schedule-events",
	)
}

func TestScheduleDefinition_CreateAndFind(t *testing.T) {
	repo := newScheduleDefinitionRepo(t)
	ctx := context.Background()

	def := newDef("qatest_create_find", "Rent Reminder", scheduling.CategoryNotification)
	require.NoError(t, repo.Create(ctx, def))
	require.NotEqual(t, domain.ID{}, def.ID)

	t.Run("FindByID round-trips all fields", func(t *testing.T) {
		got, err := repo.FindByID(ctx, def.ID)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, def.ID, got.ID)
		assert.Equal(t, "qatest_create_find", got.ScheduleType)
		assert.Equal(t, "Rent Reminder", got.Name)
		assert.Equal(t, string(scheduling.CategoryNotification), got.Category)
		assert.Equal(t, "schedule.qatest_create_find.triggered", got.EventType)
		assert.Equal(t, "schedule-events", got.EventStream)
		assert.True(t, got.IsActive)
		assert.False(t, got.IsSystemSchedule)
		assert.JSONEq(t, "{}", string(got.DefaultConfig))
		assert.JSONEq(t, "[]", string(got.AvailableChannels))
	})

	t.Run("FindByScheduleType", func(t *testing.T) {
		got, err := repo.FindByScheduleType(ctx, "qatest_create_find")
		require.NoError(t, err)
		assert.Equal(t, def.ID, got.ID)
	})

	t.Run("FindByID not found → domain error", func(t *testing.T) {
		_, err := repo.FindByID(ctx, domain.NewID())
		require.Error(t, err)
	})

	t.Run("ExistsByScheduleType", func(t *testing.T) {
		exists, err := repo.ExistsByScheduleType(ctx, "qatest_create_find")
		require.NoError(t, err)
		assert.True(t, exists)
		missing, err := repo.ExistsByScheduleType(ctx, "does_not_exist")
		require.NoError(t, err)
		assert.False(t, missing)
	})
}

func TestScheduleDefinition_Update(t *testing.T) {
	repo := newScheduleDefinitionRepo(t)
	ctx := context.Background()

	def := newDef("qatest_update", "Lease Expiry", scheduling.CategoryNotification)
	require.NoError(t, repo.Create(ctx, def))

	def.Name = "Lease Expiry Notice"
	def.IsActive = false // full-column update must persist a zero value (the GORM struct-update quirk is gone)
	require.NoError(t, repo.Update(ctx, def))

	got, err := repo.FindByID(ctx, def.ID)
	require.NoError(t, err)
	assert.Equal(t, "Lease Expiry Notice", got.Name)
	assert.False(t, got.IsActive, "full-column update persists is_active=false")

	t.Run("Update missing → not found", func(t *testing.T) {
		missing := newDef("qatest_ghost", "Ghost", scheduling.CategorySystem)
		err := repo.Update(ctx, missing)
		require.Error(t, err)
	})
}

func TestScheduleDefinition_Delete(t *testing.T) {
	repo := newScheduleDefinitionRepo(t)
	ctx := context.Background()

	def := newDef("qatest_delete", "To Delete", scheduling.CategorySystem)
	require.NoError(t, repo.Create(ctx, def))
	require.NoError(t, repo.Delete(ctx, def.ID))

	_, err := repo.FindByID(ctx, def.ID)
	require.Error(t, err, "deleted row is gone")

	require.Error(t, repo.Delete(ctx, def.ID), "deleting again → not found")
}

func TestScheduleDefinition_FindAllFiltersAndSort(t *testing.T) {
	repo := newScheduleDefinitionRepo(t)
	ctx := context.Background()

	// The migrated DB may include seed definitions, so isolate our fixtures with
	// a unique search marker in the schedule_type ("zzqamk", no '_' since that is
	// an ILIKE wildcard) and scope every assertion through SearchTerm.
	const marker = "zzqamk"
	require.NoError(t, repo.Create(ctx, newDef("zzqamka", "Alpha Finance", scheduling.CategoryFinancial)))
	require.NoError(t, repo.Create(ctx, newDef("zzqamkb", "Bravo Finance", scheduling.CategoryFinancial)))
	inactive := newDef("zzqamkc", "Charlie Finance", scheduling.CategoryFinancial)
	inactive.IsActive = false
	require.NoError(t, repo.Create(ctx, inactive))

	fin := scheduling.CategoryFinancial

	t.Run("category filter returns only that category", func(t *testing.T) {
		got, err := repo.FindAll(ctx, &scheduling.ScheduleDefinitionFilter{Category: &fin})
		require.NoError(t, err)
		require.NotEmpty(t, got)
		for _, d := range got {
			assert.Equal(t, string(fin), d.Category)
		}
	})

	t.Run("marker + name ASC default", func(t *testing.T) {
		got, err := repo.FindAll(ctx, &scheduling.ScheduleDefinitionFilter{SearchTerm: marker})
		require.NoError(t, err)
		require.Len(t, got, 3)
		assert.Equal(t, "Alpha Finance", got[0].Name)
		assert.Equal(t, "Bravo Finance", got[1].Name)
		assert.Equal(t, "Charlie Finance", got[2].Name)
	})

	t.Run("marker + is_active filter", func(t *testing.T) {
		active := true
		got, err := repo.FindAll(ctx, &scheduling.ScheduleDefinitionFilter{SearchTerm: marker, IsActive: &active})
		require.NoError(t, err)
		require.Len(t, got, 2)
	})

	t.Run("marker + name DESC sort", func(t *testing.T) {
		got, err := repo.FindAll(ctx, &scheduling.ScheduleDefinitionFilter{
			SearchTerm: marker, SortBy: "name", SortOrder: "desc",
		})
		require.NoError(t, err)
		require.Len(t, got, 3)
		assert.Equal(t, "Charlie Finance", got[0].Name)
		assert.Equal(t, "Alpha Finance", got[2].Name)
	})

	t.Run("search narrows to one", func(t *testing.T) {
		got, err := repo.FindAll(ctx, &scheduling.ScheduleDefinitionFilter{SearchTerm: "zzqamkb"})
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, "zzqamkb", got[0].ScheduleType)
	})

	t.Run("marker + pagination", func(t *testing.T) {
		page1, err := repo.FindAll(ctx, &scheduling.ScheduleDefinitionFilter{SearchTerm: marker, Limit: 2, Offset: 0})
		require.NoError(t, err)
		require.Len(t, page1, 2)
		page2, err := repo.FindAll(ctx, &scheduling.ScheduleDefinitionFilter{SearchTerm: marker, Limit: 2, Offset: 2})
		require.NoError(t, err)
		require.Len(t, page2, 1)
	})

	t.Run("Count matches marker filter", func(t *testing.T) {
		n, err := repo.Count(ctx, &scheduling.ScheduleDefinitionFilter{SearchTerm: marker})
		require.NoError(t, err)
		assert.Equal(t, int64(3), n)
	})
}
