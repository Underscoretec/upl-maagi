package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tasks/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func taxSpec(key string, params map[string]interface{}) domain.SourcedTaskSpec {
	return domain.SourcedTaskSpec{Key: key, Category: domain.TaskCategoryTax, Title: key, Params: params}
}

func TestSyncSourcedTasks_OpensRefreshesAndCloses(t *testing.T) {
	ctx := context.Background()
	repo := newFakeTaskRepository()
	svc := NewTaskService(repo, nil)
	tenant := sharedDomain.NewID()

	res, err := svc.SyncSourcedTasks(ctx, tenant, "tax", []domain.SourcedTaskSpec{
		taxSpec("statement_file_missing:a", nil),
		taxSpec("receipt_to_collect:b", map[string]interface{}{"payments": 2}),
		taxSpec("receipt_to_collect:b", map[string]interface{}{"payments": 2}), // a duplicate key opens once
	})
	require.NoError(t, err)
	assert.Equal(t, SyncResult{Opened: 2}, res)

	// The same wanted set changes nothing; an int read back as float64 is the same value.
	for _, task := range repo.tasks {
		if task.SourceKey == "receipt_to_collect:b" {
			task.SourceParams = map[string]interface{}{"payments": float64(2)}
		}
	}
	res, err = svc.SyncSourcedTasks(ctx, tenant, "tax", []domain.SourcedTaskSpec{
		taxSpec("statement_file_missing:a", nil),
		taxSpec("receipt_to_collect:b", map[string]interface{}{"payments": 2}),
	})
	require.NoError(t, err)
	assert.Equal(t, SyncResult{}, res)

	// The file arrived: its task closes; the receipt task's wording changes.
	res, err = svc.SyncSourcedTasks(ctx, tenant, "tax", []domain.SourcedTaskSpec{
		taxSpec("receipt_to_collect:b", map[string]interface{}{"payments": 1}),
	})
	require.NoError(t, err)
	assert.Equal(t, SyncResult{Updated: 1, Closed: 1}, res)
	for _, task := range repo.tasks {
		if task.SourceKey == "statement_file_missing:a" {
			assert.Equal(t, domain.TaskStatusDone, task.Status)
			assert.NotNil(t, task.CompletedAt)
		}
	}

	// Another source's and another agency's tasks are left alone.
	other, err := domain.NewSourcedTask(sharedDomain.NewID(), "tax", taxSpec("statement_file_missing:z", nil))
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctx, other))
	res, err = svc.SyncSourcedTasks(ctx, tenant, "tax", nil)
	require.NoError(t, err)
	assert.Equal(t, SyncResult{Closed: 1}, res)
	assert.Equal(t, domain.TaskStatusOpen, other.Status)
}

func TestSourcedTask_RefusesCompleteAndCancelButTakesAssignAndTime(t *testing.T) {
	ctx := context.Background()
	repo := newFakeTaskRepository()
	svc := NewTaskService(repo, nil)
	tenant, user := sharedDomain.NewID(), sharedDomain.NewID()
	task, err := domain.NewSourcedTask(tenant, "tax", taxSpec("statement_difference:r1", nil))
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctx, task))

	_, err = svc.Complete(ctx, task.ID, tenant, user)
	assert.ErrorIs(t, err, domain.ErrTaskManagedBySource)
	_, err = svc.Cancel(ctx, task.ID, tenant, "", user)
	assert.ErrorIs(t, err, domain.ErrTaskManagedBySource)

	_, err = svc.Assign(ctx, task.ID, tenant, user, user)
	require.NoError(t, err)
	_, err = svc.Start(ctx, task.ID, tenant, user)
	require.NoError(t, err)
	minutes := 45
	got, err := svc.SetTimeSpent(ctx, task.ID, tenant, &minutes)
	require.NoError(t, err)
	require.NotNil(t, got.TimeSpentMinutes)
	assert.Equal(t, 45, *got.TimeSpentMinutes)
	negative := -1
	_, err = svc.SetTimeSpent(ctx, task.ID, tenant, &negative)
	assert.ErrorIs(t, err, domain.ErrInvalidTimeSpent)
}

func TestNewSourcedTask_NeedsSourceAndKey(t *testing.T) {
	_, err := domain.NewSourcedTask(sharedDomain.NewID(), "", taxSpec("k", nil))
	assert.ErrorIs(t, err, domain.ErrInvalidSource)
	_, err = domain.NewSourcedTask(sharedDomain.NewID(), "tax", taxSpec(" ", nil))
	assert.ErrorIs(t, err, domain.ErrInvalidSource)
}
