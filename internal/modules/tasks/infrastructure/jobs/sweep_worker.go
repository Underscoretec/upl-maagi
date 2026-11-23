// Package jobs wires the tasks module's reminder/overdue sweep onto River
// (github.com/riverqueue/river) — reusing the same in-process, Postgres-backed
// job-queue runtime the financial module's invoice rolling generator uses
// (see internal/modules/financial/infrastructure/jobs/river_runtime.go). Tasks owns
// its queue and periodic job; they run on the process's single River client (JobHost).
package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	tasksServices "maagi/internal/modules/tasks/application/services"
)

// taskQueue is the tasks module's own River queue on the shared client, distinct from
// river.QueueDefault so its concurrency is set independently.
const taskQueue = "tasks"

// defaultSweepInterval is how often the reminder/overdue sweep runs. Hourly is
// ample: the sweep is idempotent (reminder_sent_at/overdue_notified_at marker
// columns), so an overlapping or retried sweep never double-notifies, and an
// hourly cadence keeps "due today" reminders timely across the tenant's
// working day regardless of what wall-clock hour the tenant's timezone puts
// them at relative to the server.
const defaultSweepInterval = time.Hour

// TaskSweepJobArgs is the River job that triggers one tasks reminder/overdue
// sweep pass across all tenants.
type TaskSweepJobArgs struct{}

// Kind implements river.JobArgs.
func (TaskSweepJobArgs) Kind() string { return "tasks_reminder_sweep" }

// TaskSweepWorker runs one ReminderSweepService pass per job. Thin River
// adapter — all tenant enumeration, timezone resolution, and notification
// dispatch live in the River-free service.
type TaskSweepWorker struct {
	river.WorkerDefaults[TaskSweepJobArgs]
	sweeper *tasksServices.ReminderSweepService
	logger  *slog.Logger
}

// NewTaskSweepWorker wires the worker.
func NewTaskSweepWorker(sweeper *tasksServices.ReminderSweepService, logger *slog.Logger) *TaskSweepWorker {
	return &TaskSweepWorker{sweeper: sweeper, logger: logger}
}

// Work runs the sweep. A returned error triggers River's retry/backoff;
// because the sweep is idempotent, a retry is safe.
func (w *TaskSweepWorker) Work(ctx context.Context, _ *river.Job[TaskSweepJobArgs]) error {
	result, err := w.sweeper.SweepAllTenants(ctx)
	if w.logger != nil {
		w.logger.Info("tasks reminder/overdue sweep completed",
			"tenants_swept", result.TenantsSwept,
			"reminders_sent", result.RemindersSent,
			"overdue_alerted", result.OverdueAlerted,
			"tenants_errored", result.TenantsErrored,
			"error", err,
		)
	}
	return err
}

// TaskJobConfig builds the River config for the tasks reminder/overdue sweep:
// the sweep worker plus a periodic run at `interval` (<=0 uses the hourly
// default). Pass the result to jobs.NewRiverRuntime (financial's shared
// river_runtime.go helper — the pool/client lifecycle is identical across
// modules, only the Config differs).
func TaskJobConfig(workers *river.Workers, sweeper *tasksServices.ReminderSweepService, interval time.Duration, logger *slog.Logger) *river.Config {
	if interval <= 0 {
		interval = defaultSweepInterval
	}
	if workers == nil { // standalone (tests); the process registers into the shared JobHost
		workers = river.NewWorkers()
	}
	river.AddWorker(workers, NewTaskSweepWorker(sweeper, logger))

	return &river.Config{
		Schema:  "jobs",
		Logger:  logger,
		Queues:  map[string]river.QueueConfig{taskQueue: {MaxWorkers: 1}},
		Workers: workers,
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(
				river.PeriodicInterval(interval),
				func() (river.JobArgs, *river.InsertOpts) {
					return TaskSweepJobArgs{}, &river.InsertOpts{Queue: taskQueue}
				},
				&river.PeriodicJobOpts{RunOnStart: true},
			),
		},
	}
}
