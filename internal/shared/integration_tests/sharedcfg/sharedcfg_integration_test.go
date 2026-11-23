//go:build integration

// Package sharedcfg holds testcontainer-backed integration tests for the shared
// tenant-schema config repos' sqlc/pgx implementations: workflow_definitions
// (GLOBAL, no RLS) and regulatory_profiles (SELECT policy USING(true) → global
// reads; write policy requires the system tenant). Its own package (like
// sqlc_pilot / scheduling) to avoid an import cycle with the repositories
// package.
//
// No execution role is set in this test process, so the repos' RunInSystemTx /
// RunInTenantTx run as the container's connecting user (which owns the schema).
package sharedcfg

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
	repos "maagi/internal/shared/infrastructure/repositories"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

var testbed *sit.Testbed

func TestMain(m *testing.M) {
	tb, err := sit.NewTestbed(context.Background())
	if err != nil {
		log.Fatalf("sharedcfg integration: %v", err)
	}
	testbed = tb
	code := m.Run()
	tb.Close()
	os.Exit(code)
}

func newWorkflowRepo(t *testing.T) domain.WorkflowDefinitionRepository {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err, "open pgx pool over migrated clone")
	t.Cleanup(pool.Close)
	return repos.NewPostgresWorkflowDefinitionRepository(pool)
}

func newWorkflowDef(workflowType, name, module string) *domain.WorkflowDefinition {
	return &domain.WorkflowDefinition{
		ID:           domain.NewID(),
		WorkflowType: workflowType,
		Name:         name,
		Module:       module,
		Version:      1,
		Stages: []domain.StageConfig{
			{ID: "start", Required: true, Label: "Start"},
			{ID: "done", Required: false, Label: "Done"},
		},
		UniversalTransitions: []string{"cancel"},
		TerminalStates:       []string{"done"},
		IsActive:             true,
	}
}

func TestWorkflowDefinition_CRUD(t *testing.T) {
	repo := newWorkflowRepo(t)
	ctx := context.Background()

	def := newWorkflowDef("qacfg_onboarding", "Onboarding", "qacfg")
	require.NoError(t, repo.Create(ctx, def))

	t.Run("GetByID round-trips config", func(t *testing.T) {
		got, err := repo.GetByID(ctx, def.ID)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, def.ID, got.ID)
		assert.Equal(t, "qacfg_onboarding", got.WorkflowType)
		assert.Equal(t, "Onboarding", got.Name)
		assert.Equal(t, 1, got.Version)
		require.Len(t, got.Stages, 2)
		assert.Equal(t, "start", got.Stages[0].ID)
		assert.True(t, got.Stages[0].Required)
		assert.Equal(t, []string{"cancel"}, got.UniversalTransitions)
		assert.Equal(t, []string{"done"}, got.TerminalStates)
		assert.True(t, got.IsActive)
	})

	t.Run("GetByWorkflowType finds it", func(t *testing.T) {
		got, err := repo.GetByWorkflowType(ctx, "qacfg_onboarding")
		require.NoError(t, err)
		assert.Equal(t, def.ID, got.ID)
	})

	t.Run("GetByWorkflowType not-found is a domain error", func(t *testing.T) {
		_, err := repo.GetByWorkflowType(ctx, "qacfg_missing")
		require.Error(t, err)
	})

	t.Run("Update mutates name/version/is_active", func(t *testing.T) {
		def.Name = "Onboarding v2"
		def.Version = 2
		def.IsActive = false
		require.NoError(t, repo.Update(ctx, def))

		got, err := repo.GetByID(ctx, def.ID)
		require.NoError(t, err)
		assert.Equal(t, "Onboarding v2", got.Name)
		assert.Equal(t, 2, got.Version)
		assert.False(t, got.IsActive)
	})

	t.Run("List excludes inactive; ListAll includes it", func(t *testing.T) {
		// def is now inactive. Add an active one.
		active := newWorkflowDef("qacfg_active", "Active", "qacfg")
		require.NoError(t, repo.Create(ctx, active))

		activeList, err := repo.List(ctx)
		require.NoError(t, err)
		assert.True(t, containsWorkflowType(activeList, "qacfg_active"))
		assert.False(t, containsWorkflowType(activeList, "qacfg_onboarding"), "inactive excluded from List")

		all, err := repo.ListAll(ctx)
		require.NoError(t, err)
		assert.True(t, containsWorkflowType(all, "qacfg_active"))
		assert.True(t, containsWorkflowType(all, "qacfg_onboarding"), "inactive present in ListAll")
	})
}

func containsWorkflowType(defs []domain.WorkflowDefinition, wt string) bool {
	for _, d := range defs {
		if d.WorkflowType == wt {
			return true
		}
	}
	return false
}
