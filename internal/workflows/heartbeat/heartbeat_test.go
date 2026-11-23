package heartbeat

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"
)

// TestHeartbeatWorkflow_HappyPath — activity runs once, returns nil,
// workflow completes with non-zero latency and a CompletedAt timestamp.
func TestHeartbeatWorkflow_HappyPath(t *testing.T) {
	var suite testsuite.WorkflowTestSuite
	env := suite.NewTestWorkflowEnvironment()

	var calls int32
	acts := &Activities{
		OnHeartbeat: func(ctx context.Context) error {
			atomic.AddInt32(&calls, 1)
			return nil
		},
	}
	env.RegisterActivity(acts.HeartbeatActivity)

	env.ExecuteWorkflow(HeartbeatWorkflow, HeartbeatInput{ScheduledAt: time.Now()})

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var out HeartbeatOutput
	require.NoError(t, env.GetWorkflowResult(&out))
	assert.False(t, out.CompletedAt.IsZero(), "CompletedAt should be populated")
	assert.Equal(t, int32(1), atomic.LoadInt32(&calls),
		"activity must run exactly once per heartbeat tick")
}

// TestHeartbeatWorkflow_ActivityRetriesAndFails — when the activity errors
// repeatedly, the workflow returns the activity error (the retry policy
// bounds attempts at 3).
func TestHeartbeatWorkflow_ActivityRetriesAndFails(t *testing.T) {
	var suite testsuite.WorkflowTestSuite
	env := suite.NewTestWorkflowEnvironment()

	var calls int32
	acts := &Activities{
		OnHeartbeat: func(ctx context.Context) error {
			atomic.AddInt32(&calls, 1)
			return errors.New("metrics backend down")
		},
	}
	env.RegisterActivity(acts.HeartbeatActivity)

	env.ExecuteWorkflow(HeartbeatWorkflow, HeartbeatInput{ScheduledAt: time.Now()})

	require.True(t, env.IsWorkflowCompleted())
	require.Error(t, env.GetWorkflowError(), "workflow should bubble the activity error")
	assert.Equal(t, int32(3), atomic.LoadInt32(&calls),
		"retry policy caps attempts at 3")
}

// TestHeartbeatActivity_NilHookIsSilentSuccess — when no metrics hook is
// wired (e.g. local dev), the activity returns nil without panicking.
func TestHeartbeatActivity_NilHookIsSilentSuccess(t *testing.T) {
	acts := &Activities{OnHeartbeat: nil}
	err := acts.HeartbeatActivity(context.Background())
	assert.NoError(t, err)
}
