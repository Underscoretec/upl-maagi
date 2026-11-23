package owner

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"

	sharedDomain "maagi/internal/shared/domain"
)

func newEnv(t *testing.T, acts *Activities) *testsuite.TestWorkflowEnvironment {
	t.Helper()
	var suite testsuite.WorkflowTestSuite
	env := suite.NewTestWorkflowEnvironment()
	env.RegisterActivity(acts.StatementListActiveOwners)
	env.RegisterActivity(acts.StatementGenerateForOwner)
	return env
}

func newStatementInput() StatementInput {
	return StatementInput{
		TenantID:    sharedDomain.NewID().String(),
		PeriodStart: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		PeriodEnd:   time.Date(2026, 6, 30, 23, 59, 59, 0, time.UTC),
		TriggeredBy: sharedDomain.ID{}.String(),
	}
}

// TestStatementWorkflow_NoOwners — empty tenant. Workflow completes
// with all counts zero. No generate activity runs.
func TestStatementWorkflow_NoOwners(t *testing.T) {
	var generateCalls int32
	acts := &Activities{
		ListActiveOwnersFn: func(ctx context.Context, tenantID sharedDomain.ID) ([]sharedDomain.ID, error) {
			return nil, nil
		},
		GenerateStatementFn: func(ctx context.Context, tenantID, ownerID sharedDomain.ID, ps, pe time.Time, by sharedDomain.ID) error {
			atomic.AddInt32(&generateCalls, 1)
			return nil
		},
	}
	env := newEnv(t, acts)
	env.ExecuteWorkflow(StatementWorkflow, newStatementInput())

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var out StatementOutput
	require.NoError(t, env.GetWorkflowResult(&out))
	assert.Equal(t, 0, out.OwnersAttempted)
	assert.Equal(t, 0, out.OwnersSucceeded)
	assert.Equal(t, 0, out.OwnersFailed)
	assert.Equal(t, int32(0), atomic.LoadInt32(&generateCalls))
}

// TestStatementWorkflow_AllOwnersSucceed — three owners, all succeed.
// Counts reflect that.
func TestStatementWorkflow_AllOwnersSucceed(t *testing.T) {
	owners := []sharedDomain.ID{sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()}
	acts := &Activities{
		ListActiveOwnersFn: func(ctx context.Context, tenantID sharedDomain.ID) ([]sharedDomain.ID, error) {
			return owners, nil
		},
		GenerateStatementFn: func(ctx context.Context, tenantID, ownerID sharedDomain.ID, ps, pe time.Time, by sharedDomain.ID) error {
			return nil
		},
	}
	env := newEnv(t, acts)
	env.ExecuteWorkflow(StatementWorkflow, newStatementInput())

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var out StatementOutput
	require.NoError(t, env.GetWorkflowResult(&out))
	assert.Equal(t, 3, out.OwnersAttempted)
	assert.Equal(t, 3, out.OwnersSucceeded)
	assert.Equal(t, 0, out.OwnersFailed)
}

// TestStatementWorkflow_PartialFailureDoesNotAbort — one of three
// owners' generate activities fails. Workflow continues for the others
// and reports the split in OwnersSucceeded / OwnersFailed.
func TestStatementWorkflow_PartialFailureDoesNotAbort(t *testing.T) {
	failingOwner := sharedDomain.NewID()
	owners := []sharedDomain.ID{sharedDomain.NewID(), failingOwner, sharedDomain.NewID()}
	acts := &Activities{
		ListActiveOwnersFn: func(ctx context.Context, tenantID sharedDomain.ID) ([]sharedDomain.ID, error) {
			return owners, nil
		},
		GenerateStatementFn: func(ctx context.Context, tenantID, ownerID sharedDomain.ID, ps, pe time.Time, by sharedDomain.ID) error {
			if ownerID == failingOwner {
				return errors.New("PDF render failed")
			}
			return nil
		},
	}
	env := newEnv(t, acts)
	env.ExecuteWorkflow(StatementWorkflow, newStatementInput())

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError(), "per-owner failure must NOT abort the whole workflow")

	var out StatementOutput
	require.NoError(t, env.GetWorkflowResult(&out))
	assert.Equal(t, 3, out.OwnersAttempted)
	assert.Equal(t, 2, out.OwnersSucceeded)
	assert.Equal(t, 1, out.OwnersFailed)
}

// TestStatementWorkflow_ListActiveOwnersErrorIsTerminal — the bootstrap
// step's failure aborts the workflow (no owners to iterate; we don't
// silently complete with zero counts).
func TestStatementWorkflow_ListActiveOwnersErrorIsTerminal(t *testing.T) {
	acts := &Activities{
		ListActiveOwnersFn: func(ctx context.Context, tenantID sharedDomain.ID) ([]sharedDomain.ID, error) {
			return nil, errors.New("DB unreachable")
		},
		GenerateStatementFn: func(ctx context.Context, tenantID, ownerID sharedDomain.ID, ps, pe time.Time, by sharedDomain.ID) error {
			t.Fatal("generate must not run when listActiveOwners errors")
			return nil
		},
	}
	env := newEnv(t, acts)
	env.ExecuteWorkflow(StatementWorkflow, newStatementInput())

	require.True(t, env.IsWorkflowCompleted())
	require.Error(t, env.GetWorkflowError(), "list-owners failure surfaces as workflow error")
}
