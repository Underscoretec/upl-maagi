package riverjobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	svc "maagi/internal/shared/application/services"
)

// storage_reconcile_worker.go — the subscription-plan storage safety-net (S3b.7).
// The tracked used_bytes counter is maintained transactionally on every upload
// (reserve→write→release-on-failure) and delete, so drift should be rare; this
// periodic River job recomputes every tenant's counter from its authoritative
// storage.files rows to true up any drift (e.g. a lost release). Idempotent, so an
// overlapping/retried run is always safe.

// storageReconcileQueue is a DEDICATED River queue (distinct from the tasks /
// financial / scheduling queues) so only this worker's client dequeues its jobs.
const storageReconcileQueue = "storage_reconcile"

// defaultReconcileInterval — daily is ample for a safety-net recompute.
const defaultReconcileInterval = 24 * time.Hour

// StorageReconcileJobArgs triggers one all-tenants storage reconcile pass.
type StorageReconcileJobArgs struct{}

// Kind implements river.JobArgs.
func (StorageReconcileJobArgs) Kind() string { return "storage_usage_reconcile" }

// StorageReconcileWorker runs one StorageReconcileService pass per job. Thin River
// adapter — tenant enumeration + per-tenant recompute live in the River-free service.
type StorageReconcileWorker struct {
	river.WorkerDefaults[StorageReconcileJobArgs]
	svc    *svc.StorageReconcileService
	logger *slog.Logger
}

// NewStorageReconcileWorker wires the worker.
func NewStorageReconcileWorker(service *svc.StorageReconcileService, logger *slog.Logger) *StorageReconcileWorker {
	return &StorageReconcileWorker{svc: service, logger: logger}
}

// Work runs the reconcile. A returned error triggers River retry/backoff; the pass
// is idempotent, so a retry is safe.
func (w *StorageReconcileWorker) Work(ctx context.Context, _ *river.Job[StorageReconcileJobArgs]) error {
	res, err := w.svc.ReconcileAll(ctx)
	if w.logger != nil {
		w.logger.Info("storage usage reconcile completed",
			"tenants_reconciled", res.TenantsReconciled,
			"tenants_errored", res.TenantsErrored,
			"error", err,
		)
	}
	return err
}

// StorageReconcileJobConfig builds the River config: the reconcile worker plus a
// periodic run at `interval` (<=0 uses the daily default). Pass to
// jobs.NewRiverRuntime (the shared River pool/client lifecycle helper).
func StorageReconcileJobConfig(workers *river.Workers, service *svc.StorageReconcileService, interval time.Duration, logger *slog.Logger) *river.Config {
	if interval <= 0 {
		interval = defaultReconcileInterval
	}
	if workers == nil { // standalone (tests); the process registers into the shared JobHost
		workers = river.NewWorkers()
	}
	river.AddWorker(workers, NewStorageReconcileWorker(service, logger))

	return &river.Config{
		Schema:  "jobs",
		Logger:  logger,
		Queues:  map[string]river.QueueConfig{storageReconcileQueue: {MaxWorkers: 1}},
		Workers: workers,
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(
				river.PeriodicInterval(interval),
				func() (river.JobArgs, *river.InsertOpts) {
					return StorageReconcileJobArgs{}, &river.InsertOpts{Queue: storageReconcileQueue}
				},
				&river.PeriodicJobOpts{RunOnStart: true},
			),
		},
	}
}
