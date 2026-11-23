// Package riverjobs hosts the River-backed engine for the Universal Scheduler
// (per-tenant, user-editable messaging.tenant_schedules). It replaces the
// in-process robfig/cron CronSchedulerImpl with a DB-driven "dispatcher sweep":
//
//   - a single periodic "dispatch" job reads DUE schedules cross-tenant (via the
//     list_due_tenant_schedules SECDEF under RunInSystemTx), atomically CLAIMS each
//     (advancing next_run_at to its next slot so exactly one dispatcher wins and no
//     other tick re-selects it), and enqueues one "execute" job per claimed row;
//   - an "execute" job runs the existing ScheduleExecutor (handler dispatch +
//     execution history + event) via ExecuteScheduleNow (the dispatcher already did
//     the eligibility + claim, so CanRun is intentionally bypassed).
//
// This lives in shared (not a module) and imports only River + the scheduler
// executor/repo — the River runtime (pool+client) is built at the composition root.
package riverjobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	domain "maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
)

// SchedulingQueue is the dedicated River queue for the Universal Scheduler, distinct
// from every module's queue so no client dequeues jobs it has no worker for.
const SchedulingQueue = "scheduling"

// defaultDispatchInterval is how often the dispatcher scans for due schedules. A
// ~1-minute sweep matches typical user-facing cadences (daily/weekly); sub-minute
// cron precision is not supported by this engine (documented tradeoff).
const defaultDispatchInterval = time.Minute

// ScheduleExecutor is the slice of ScheduleExecutorImpl the execute worker needs.
// ExecuteScheduleNow bypasses CanRun — correct here because the dispatcher already
// gated eligibility (due + claim).
type ScheduleExecutor interface {
	ExecuteScheduleNow(scheduleID domain.ID) error
}

// ScheduleDispatchJobArgs triggers one due-schedule scan + claim + enqueue pass.
type ScheduleDispatchJobArgs struct{}

// Kind implements river.JobArgs.
func (ScheduleDispatchJobArgs) Kind() string { return "scheduling_dispatch" }

// ExecuteScheduleJobArgs runs one claimed schedule.
type ExecuteScheduleJobArgs struct {
	ScheduleID string `json:"schedule_id"`
}

// Kind implements river.JobArgs.
func (ExecuteScheduleJobArgs) Kind() string { return "scheduling_execute" }

type dispatchWorker struct {
	river.WorkerDefaults[ScheduleDispatchJobArgs]
	repo   scheduling.TenantScheduleRepository
	logger *slog.Logger
}

// Work scans due schedules, claims each, and enqueues an execute job for the winners.
func (w *dispatchWorker) Work(ctx context.Context, _ *river.Job[ScheduleDispatchJobArgs]) error {
	now := time.Now().UTC()
	due, err := w.repo.FindActiveSchedulesDueForExecution(ctx, now)
	if err != nil {
		return fmt.Errorf("dispatch: list due schedules: %w", err)
	}
	client := river.ClientFromContext[pgx.Tx](ctx)
	var dispatched int
	for _, s := range due {
		// Compute the next slot: one-time events don't recur (nil → claim parks the
		// row, won't be re-selected); recurring events advance to the next cron slot.
		var next *time.Time
		if !s.IsOneTime() {
			n, nerr := scheduling.NextRunAt(s.CronExpression, s.Timezone, now)
			if nerr != nil {
				w.logf("dispatch: skip schedule %s — next-run calc failed: %v", s.ID, nerr)
				continue
			}
			next = n
		}
		claimed, cerr := w.repo.ClaimDueSchedule(ctx, s, next)
		if cerr != nil {
			w.logf("dispatch: claim schedule %s failed: %v", s.ID, cerr)
			continue
		}
		if !claimed {
			continue // another dispatcher won this fire
		}
		if client == nil {
			// No client in context (shouldn't happen under the River runtime); skip
			// enqueue — the next tick will re-pick it since the claim advanced to a
			// future slot (so this is a lost fire only in a misconfiguration).
			w.logf("dispatch: no river client in context; schedule %s claimed but not enqueued", s.ID)
			continue
		}
		if _, ierr := client.Insert(ctx, ExecuteScheduleJobArgs{ScheduleID: s.ID.String()},
			&river.InsertOpts{Queue: SchedulingQueue}); ierr != nil {
			w.logf("dispatch: enqueue execute job for %s failed: %v", s.ID, ierr)
			continue
		}
		dispatched++
	}
	if w.logger != nil && dispatched > 0 {
		w.logger.Info("scheduling dispatch pass", "due", len(due), "dispatched", dispatched)
	}
	return nil
}

func (w *dispatchWorker) logf(format string, args ...any) {
	if w.logger != nil {
		w.logger.Warn(fmt.Sprintf(format, args...))
	}
}

type executeWorker struct {
	river.WorkerDefaults[ExecuteScheduleJobArgs]
	executor ScheduleExecutor
	logger   *slog.Logger
}

// Work runs one claimed schedule via the executor (handler dispatch + history + event).
func (w *executeWorker) Work(ctx context.Context, job *river.Job[ExecuteScheduleJobArgs]) error {
	id, err := domain.ParseID(job.Args.ScheduleID)
	if err != nil {
		return fmt.Errorf("execute: invalid schedule id %q: %w", job.Args.ScheduleID, err)
	}
	if err := w.executor.ExecuteScheduleNow(id); err != nil {
		return fmt.Errorf("execute schedule %s: %w", id, err)
	}
	return nil
}

// ScheduleDispatcherConfig builds the River config for the Universal Scheduler: the
// dispatch worker (periodic at dispatchInterval, <=0 → 1m) + the execute worker, on
// the dedicated scheduling queue. Pass to the shared River runtime builder.
func ScheduleDispatcherConfig(workers *river.Workers, repo scheduling.TenantScheduleRepository, executor ScheduleExecutor, dispatchInterval time.Duration, logger *slog.Logger) *river.Config {
	if dispatchInterval <= 0 {
		dispatchInterval = defaultDispatchInterval
	}
	if workers == nil { // standalone (tests); the process registers into the shared JobHost
		workers = river.NewWorkers()
	}
	river.AddWorker(workers, &dispatchWorker{repo: repo, logger: logger})
	river.AddWorker(workers, &executeWorker{executor: executor, logger: logger})

	return &river.Config{
		Schema:  "jobs",
		Logger:  logger,
		Queues:  map[string]river.QueueConfig{SchedulingQueue: {MaxWorkers: 4}},
		Workers: workers,
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(
				river.PeriodicInterval(dispatchInterval),
				func() (river.JobArgs, *river.InsertOpts) {
					return ScheduleDispatchJobArgs{}, &river.InsertOpts{Queue: SchedulingQueue}
				},
				&river.PeriodicJobOpts{RunOnStart: true},
			),
		},
	}
}
