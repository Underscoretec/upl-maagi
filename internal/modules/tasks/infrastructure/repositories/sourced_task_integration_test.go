//go:build integration

package repositories_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tasks/application/services"
	"maagi/internal/modules/tasks/domain"
	"maagi/internal/modules/tasks/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sit "maagi/internal/shared/integration_tests"
)

// Property tax redesign P0.5a against real Postgres with FORCE RLS: a module's tasks are opened once per key while
// open (unique index), refreshed, closed, and opened again when the record needs work again.
func TestSourcedTasks_SyncAgainstPostgres_Integration(t *testing.T) {
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	defer tb.Close()
	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err)
	defer pool.Close()

	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := database.ContextWithUserRole(database.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")
	repo := repositories.NewTaskRepository(pool, nil)
	svc := services.NewTaskService(repo, nil)
	statement := sharedDomain.NewID()
	spec := domain.SourcedTaskSpec{Key: "statement_file_missing:" + statement.String(), Category: domain.TaskCategoryTax,
		Title: "Attach the account statement file", Params: map[string]interface{}{"kind": "statement_file_missing", "owner_name": "Owner A"},
		RelatedEntityType: "tax_account_statement", RelatedEntityID: &statement}

	res, err := svc.SyncSourcedTasks(ctx, tenantID, "tax", []domain.SourcedTaskSpec{spec})
	require.NoError(t, err)
	assert.Equal(t, 1, res.Opened)

	// A second insert of the same open key (two syncs at once) is ignored by the unique index.
	dup, err := domain.NewSourcedTask(tenantID, "tax", spec)
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctx, dup))
	open, err := repo.ListOpenBySource(ctx, tenantID, "tax")
	require.NoError(t, err)
	require.Len(t, open, 1)
	assert.Equal(t, "Owner A", open[0].SourceParams["owner_name"])
	assert.Equal(t, domain.TaskCategoryTax, open[0].Category)

	// Completing it by hand is refused; the time spent is kept.
	_, err = svc.Complete(ctx, open[0].ID, tenantID, sharedDomain.NewID())
	assert.ErrorIs(t, err, domain.ErrTaskManagedBySource)
	minutes := 30
	_, err = svc.SetTimeSpent(ctx, open[0].ID, tenantID, &minutes)
	require.NoError(t, err)

	// Listing by source and key prefix.
	listed, total, err := repo.List(ctx, domain.TaskFilter{TenantID: tenantID, Source: "tax", SourceKeyPrefix: "statement_file_missing:", Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.NotNil(t, listed[0].TimeSpentMinutes)
	assert.Equal(t, 30, *listed[0].TimeSpentMinutes)

	// Another agency sees nothing.
	otherCtx := database.ContextWithUserRole(database.ContextWithTenant(context.Background(), otherTenant.String()), "agency_admin")
	elsewhere, err := repo.ListOpenBySource(otherCtx, otherTenant, "tax")
	require.NoError(t, err)
	assert.Empty(t, elsewhere)

	// The file arrives: the task closes. Missing again later: a new task opens (the closed one does not block it).
	res, err = svc.SyncSourcedTasks(ctx, tenantID, "tax", nil)
	require.NoError(t, err)
	assert.Equal(t, 1, res.Closed)
	closed, err := repo.FindByID(ctx, open[0].ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, domain.TaskStatusDone, closed.Status)
	res, err = svc.SyncSourcedTasks(ctx, tenantID, "tax", []domain.SourcedTaskSpec{spec})
	require.NoError(t, err)
	assert.Equal(t, 1, res.Opened)
}
