package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	financialSvc "maagi/internal/modules/financial/application/services"
)

// defaultSweepInterval is how often the rolling generator sweeps for due-soon
// recurring periods. Hourly is ample: lead_time_days is measured in days, so an
// hourly sweep issues each period well within its lead window. A sweep is
// idempotent (the generator is unique on (lease, recurring, period_start)), so
// an overlapping or retried sweep never double-bills.
const defaultSweepInterval = time.Hour

// SweepJobArgs is the River job that triggers one rolling-generation sweep.
type SweepJobArgs struct{}

// Kind implements river.JobArgs.
func (SweepJobArgs) Kind() string { return "recurring_invoice_sweep" }

// SweepWorker runs one RecurringSweeper pass per job. It is the thin River
// adapter over the River-free sweeper service — all enumeration, RLS, planning,
// and generation live in the service.
type SweepWorker struct {
	river.WorkerDefaults[SweepJobArgs]
	sweeper *financialSvc.RecurringSweeper
	logger  *slog.Logger
}

// NewSweepWorker wires the worker.
func NewSweepWorker(sweeper *financialSvc.RecurringSweeper, logger *slog.Logger) *SweepWorker {
	return &SweepWorker{sweeper: sweeper, logger: logger}
}

// Work runs the sweep. A returned error triggers River's retry/backoff; because
// the sweep is idempotent, a retry is safe.
func (w *SweepWorker) Work(ctx context.Context, _ *river.Job[SweepJobArgs]) error {
	res, err := w.sweeper.Sweep(ctx)
	if w.logger != nil {
		w.logger.Info("recurring invoice sweep completed",
			"tenants_swept", res.TenantsSwept,
			"issued", res.Issued,
			"skipped", res.Skipped,
			"errored", res.Errored,
			"error", err,
		)
	}
	return err
}

// InvoiceJobConfig builds the River config for the invoice-first rolling
// generator: the sweep worker plus a periodic sweep at `interval` (<=0 uses the
// hourly default). Pass the result to NewRiverRuntime.
func InvoiceJobConfig(workers *river.Workers, sweeper *financialSvc.RecurringSweeper, reconcileWorker *ReconcileWorker, interval time.Duration, logger *slog.Logger) *river.Config {
	if interval <= 0 {
		interval = defaultSweepInterval
	}
	if workers == nil { // standalone (tests); the process registers into the shared JobHost
		workers = river.NewWorkers()
	}
	river.AddWorker(workers, NewSweepWorker(sweeper, logger))
	// On-demand (no periodic job): the agency-admin reconcile endpoint enqueues
	// ReconcileJobArgs; the worker runs the import↔schedule reconciliation once.
	if reconcileWorker != nil {
		river.AddWorker(workers, reconcileWorker)
	}

	return &river.Config{
		// River's tables live in the dedicated `jobs` schema (migration
		// ..._move_river_tables_to_jobs_schema); River qualifies every query with
		// this prefix. Must match the schema the migration moves the tables into.
		Schema:  RiverSchema,
		Logger:  logger,
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 2}},
		Workers: workers,
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(
				river.PeriodicInterval(interval),
				func() (river.JobArgs, *river.InsertOpts) { return SweepJobArgs{}, nil },
				&river.PeriodicJobOpts{RunOnStart: true},
			),
		},
	}
}
