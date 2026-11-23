// Package heartbeat implements the synthetic "is the production
// Temporal chain still working?" canary workflow.
//
// Once per hour, a Temporal Schedule in the default namespace fires
// HeartbeatWorkflow, which runs a single one-step activity. The activity
// increments a Prometheus counter and returns. If three consecutive
// runs miss (no counter increment for >90 minutes) the
// TemporalHeartbeatStalled alert fires.
//
// Rationale: phase B of the rollout (architecture doc §9) is "deploy
// to prod with the cluster-wide kill switch ON and validate the chain
// without touching real tenant data." The heartbeat is what gets
// observed during that phase. It runs against a synthetic tenant
// (all-zeros UUID) so even per-tenant gates can't accidentally mute it.
package heartbeat

import (
	"context"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// TaskQueueHeartbeat is the Temporal task queue the heartbeat worker
// listens on. Separate from the lease-activation task queue so the
// canary can't be drowned out by real workflow traffic.
const TaskQueueHeartbeat = "temporal-heartbeat-task-queue"

// ScheduleID is the Temporal Schedule ID under which the hourly
// HeartbeatWorkflow is registered. Bootstrap reconciles this on every
// API startup (idempotent).
const ScheduleID = "heartbeat"

// WorkflowType is the registered name of HeartbeatWorkflow. Used by the
// bootstrap Schedule registration to point at the right function.
const WorkflowType = "HeartbeatWorkflow"

// HeartbeatInput carries the trigger timestamp from the Schedule into
// the workflow so the activity can record cycle latency. The Schedule
// passes ScheduledAt = workflow start time.
type HeartbeatInput struct {
	ScheduledAt time.Time `json:"scheduled_at"`
}

// HeartbeatOutput captures observable fields the Web UI surfaces. Kept
// small so the workflow history stays minimal.
type HeartbeatOutput struct {
	CompletedAt time.Time     `json:"completed_at"`
	Latency     time.Duration `json:"latency"`
}

// HeartbeatWorkflow is the canary. Single short-lived activity, no
// timers, no signals, no child workflows — the minimum surface that
// still exercises the full chain (Workflow Starter → Temporal server →
// worker → activity → Postgres).
func HeartbeatWorkflow(ctx workflow.Context, in HeartbeatInput) (HeartbeatOutput, error) {
	start := workflow.Now(ctx)

	activityOpts := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
		// Loose retry policy — the canary's failure to retry IS the
		// signal we want, so cap initial attempts low.
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    1 * time.Second,
			BackoffCoefficient: 2,
			MaximumAttempts:    3,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, activityOpts)

	// Activity referenced by name (the bootstrap module registers the
	// *Activities.HeartbeatActivity method under "HeartbeatActivity"
	// via the worker's default naming).
	if err := workflow.ExecuteActivity(ctx, "HeartbeatActivity").Get(ctx, nil); err != nil {
		return HeartbeatOutput{}, err
	}

	end := workflow.Now(ctx)
	return HeartbeatOutput{
		CompletedAt: end,
		Latency:     end.Sub(start),
	}, nil
}

// HeartbeatActivity is the single activity HeartbeatWorkflow runs. It
// increments a Prometheus counter (incrementHeartbeatCounter is a
// hook the bootstrap module wires) and returns immediately.
//
// Activities must be deterministic-on-replay only at the boundary, not
// in their body — time.Now() in an activity is fine and intended.
type Activities struct {
	OnHeartbeat func(ctx context.Context) error
}

func (a *Activities) HeartbeatActivity(ctx context.Context) error {
	if a.OnHeartbeat == nil {
		// No counter wired (e.g. local dev without metrics). Silent
		// success — the workflow completion in the Web UI is itself
		// the heartbeat evidence.
		return nil
	}
	return a.OnHeartbeat(ctx)
}
