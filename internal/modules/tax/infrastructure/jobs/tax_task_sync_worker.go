package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// tax_task_sync_worker.go — keeping the tax tasks in step (property tax redesign P0.5a). After a tax action, the
// agency's tax tasks are recomputed from its records a few seconds later, in the background, so the action never
// waits for the tasks module and a transaction that rolls back opens nothing. Requests within the same ten seconds
// share one job; a request while a sync runs gets the next window's job, so the last change is never missed. A
// nightly pass covers every agency.

// taxTaskSyncDelay is how long after a request the sync runs: the requesting transaction has committed by then.
const taxTaskSyncDelay = 5 * time.Second

// taxTaskSyncWindow groups the requests of one agency into one job.
const taxTaskSyncWindow = 10 * time.Second

// defaultTaxTaskSyncCron runs the nightly pass at 01:30 UTC.
const defaultTaxTaskSyncCron = "CRON_TZ=UTC 0 30 1 * * *"

// TaxTaskSyncer brings one agency's tax tasks in step with its records.
type TaxTaskSyncer interface {
	Sync(ctx context.Context, tenantID sharedDomain.ID) error
}

// TaxTaskSyncJobArgs syncs one agency's tax tasks. Window is the request's ten-second window (unique per agency).
type TaxTaskSyncJobArgs struct {
	TenantID string `json:"tenant_id" river:"unique"`
	Window   int64  `json:"window" river:"unique"`
}

// Kind implements river.JobArgs.
func (TaxTaskSyncJobArgs) Kind() string { return "tax_task_sync" }

// TaxTaskSyncAllJobArgs triggers the nightly pass over every agency.
type TaxTaskSyncAllJobArgs struct{}

// Kind implements river.JobArgs.
func (TaxTaskSyncAllJobArgs) Kind() string { return "tax_task_sync_all" }

type taxTaskSyncWorker struct {
	river.WorkerDefaults[TaxTaskSyncJobArgs]
	svc    TaxTaskSyncer
	logger *slog.Logger
}

func (w *taxTaskSyncWorker) Work(ctx context.Context, job *river.Job[TaxTaskSyncJobArgs]) error {
	tenantID, err := sharedDomain.ParseID(job.Args.TenantID)
	if err != nil {
		return river.JobCancel(err)
	}
	tctx := database.ContextWithUserRole(database.ContextWithTenant(ctx, tenantID.String()), database.RoleAppUser)
	if err := w.svc.Sync(tctx, tenantID); err != nil {
		if w.logger != nil {
			w.logger.Warn("tax task sync failed", "tenant_id", tenantID.String(), "error", err.Error())
		}
		return err
	}
	return nil
}

type taxTaskSyncAllWorker struct {
	river.WorkerDefaults[TaxTaskSyncAllJobArgs]
	svc     TaxTaskSyncer
	tenants WithholdingTenantLister
	logger  *slog.Logger
}

func (w *taxTaskSyncAllWorker) Work(ctx context.Context, _ *river.Job[TaxTaskSyncAllJobArgs]) error {
	return RunTaxTaskSyncAll(ctx, w.svc, w.tenants, w.logger)
}

// RunTaxTaskSyncAll syncs the tax tasks of every agency. A failing agency is logged and the others go on.
func RunTaxTaskSyncAll(ctx context.Context, svc TaxTaskSyncer, tenants WithholdingTenantLister, logger *slog.Logger) error {
	ids, err := tenants.ListActiveTenantIDs(ctx)
	if err != nil {
		return fmt.Errorf("list agencies for the tax task sync: %w", err)
	}
	for _, id := range ids {
		tctx := database.ContextWithUserRole(database.ContextWithTenant(ctx, id.String()), database.RoleAppUser)
		if err := svc.Sync(tctx, id); err != nil && logger != nil {
			logger.Warn("tax task sync failed", "tenant_id", id.String(), "error", err.Error())
		}
	}
	return nil
}

// TaxTaskSyncJobConfig registers both workers on the tax queue (declared by TaxQueueJobConfig) and the
// nightly schedule (empty cron: 01:30 UTC).
func TaxTaskSyncJobConfig(workers *river.Workers, svc TaxTaskSyncer, tenants WithholdingTenantLister, cronExpr string, logger *slog.Logger) (*river.Config, error) {
	if cronExpr == "" {
		cronExpr = defaultTaxTaskSyncCron
	}
	schedule, err := cronParser.Parse(cronExpr)
	if err != nil {
		return nil, fmt.Errorf("parse tax task sync cron %q: %w", cronExpr, err)
	}
	if workers == nil {
		workers = river.NewWorkers()
	}
	river.AddWorker(workers, &taxTaskSyncWorker{svc: svc, logger: logger})
	river.AddWorker(workers, &taxTaskSyncAllWorker{svc: svc, tenants: tenants, logger: logger})
	return &river.Config{
		Schema:  "jobs",
		Logger:  logger,
		Workers: workers,
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(schedule, func() (river.JobArgs, *river.InsertOpts) {
				return TaxTaskSyncAllJobArgs{}, &river.InsertOpts{Queue: taxQueue}
			}, &river.PeriodicJobOpts{RunOnStart: false}),
		},
	}, nil
}

// RiverTaxTaskSyncQueue requests tax task syncs on the process's River client.
type RiverTaxTaskSyncQueue struct {
	client func() *river.Client[pgx.Tx]
	logger *slog.Logger
	now    func() time.Time
}

// NewRiverTaxTaskSyncQueue builds the queue; client is resolved per call (the host starts after the modules).
func NewRiverTaxTaskSyncQueue(client func() *river.Client[pgx.Tx], logger *slog.Logger) *RiverTaxTaskSyncQueue {
	return &RiverTaxTaskSyncQueue{client: client, logger: logger, now: time.Now}
}

// TaxTaskSyncArgs are the job args of a request at now: the agency and the ten-second window.
func TaxTaskSyncArgs(tenantID sharedDomain.ID, now time.Time) TaxTaskSyncJobArgs {
	return TaxTaskSyncJobArgs{TenantID: tenantID.String(), Window: now.Unix() / int64(taxTaskSyncWindow/time.Second)}
}

// RequestTaxTaskSync queues the agency's sync a few seconds from now, outside any caller transaction. A failure to
// queue is logged: the nightly pass catches up.
func (q *RiverTaxTaskSyncQueue) RequestTaxTaskSync(ctx context.Context, tenantID sharedDomain.ID) {
	client := q.client()
	if client == nil {
		return
	}
	now := q.now()
	_, err := client.Insert(context.WithoutCancel(ctx), TaxTaskSyncArgs(tenantID, now), &river.InsertOpts{
		Queue:       taxQueue,
		ScheduledAt: now.Add(taxTaskSyncDelay),
		MaxAttempts: 3,
		UniqueOpts: river.UniqueOpts{
			ByArgs: true,
			ByState: []rivertype.JobState{
				rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning, rivertype.JobStateScheduled,
			},
		},
	})
	if err != nil && q.logger != nil {
		q.logger.Warn("queue tax task sync", "tenant_id", tenantID.String(), "error", err.Error())
	}
}
