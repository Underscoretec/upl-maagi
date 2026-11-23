// Package jobs wires the rental module's periodic jobs onto River, on the rental module's own client and
// queue (same pattern as the tasks and messaging sweeps).
package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	rentalServices "maagi/internal/modules/rental/application/services"
)

// rentalQueue is the rental module's dedicated River queue: another module's client never fetches it.
const rentalQueue = "rental"

// defaultExpiryInterval: hourly is ample for a validity counted in days; the sweep is idempotent.
const defaultExpiryInterval = time.Hour

// ProformaExpiryJobArgs triggers one proforma expiry pass across all tenants.
type ProformaExpiryJobArgs struct{}

// Kind implements river.JobArgs.
func (ProformaExpiryJobArgs) Kind() string { return "rental_proforma_expiry_sweep" }

// ProformaExpiryWorker runs one ProformaExpirySweepService pass per job.
type ProformaExpiryWorker struct {
	river.WorkerDefaults[ProformaExpiryJobArgs]
	sweeper *rentalServices.ProformaExpirySweepService
	logger  *slog.Logger
}

// Work runs the sweep; an error triggers River's retry (safe: the sweep is idempotent).
func (w *ProformaExpiryWorker) Work(ctx context.Context, _ *river.Job[ProformaExpiryJobArgs]) error {
	res, err := w.sweeper.SweepAllTenants(ctx)
	if w.logger != nil {
		w.logger.Info("proforma expiry sweep completed",
			"tenants_swept", res.TenantsSwept, "expired", res.Expired, "failed", res.Failed,
			"tenants_errored", res.TenantsErrored, "error", err)
	}
	return err
}

// ProformaExpiryJobConfig builds the River config: the worker plus a periodic run every `interval`
// (<=0 → hourly), also run on start so proformas that lapsed while the API was down expire promptly.
func ProformaExpiryJobConfig(workers *river.Workers, sweeper *rentalServices.ProformaExpirySweepService, interval time.Duration, logger *slog.Logger) *river.Config {
	if interval <= 0 {
		interval = defaultExpiryInterval
	}
	if workers == nil { // standalone (tests); the process registers into the shared JobHost
		workers = river.NewWorkers()
	}
	river.AddWorker(workers, &ProformaExpiryWorker{sweeper: sweeper, logger: logger})
	return &river.Config{
		Schema:  "jobs",
		Logger:  logger,
		Queues:  map[string]river.QueueConfig{rentalQueue: {MaxWorkers: 1}},
		Workers: workers,
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(
				river.PeriodicInterval(interval),
				func() (river.JobArgs, *river.InsertOpts) {
					return ProformaExpiryJobArgs{}, &river.InsertOpts{Queue: rentalQueue}
				},
				&river.PeriodicJobOpts{RunOnStart: true},
			),
		},
	}
}
