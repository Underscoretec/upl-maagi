// Package jobs wires the tax module's background schedulers onto River
// (github.com/riverqueue/river) — the same in-process, Postgres-backed job-queue
// runtime the financial invoice generator, tasks reminder sweep, and messaging
// announcement scheduler use (see internal/modules/financial/infrastructure/jobs/
// river_runtime.go). This replaces the module's robfig/cron TaxInstallmentDueScheduler.
//
// The job keeps its original daily-07:00-UTC cadence by driving River's periodic
// schedule from a cron expression: robfig/cron's cron.Schedule has the exact
// Next(time.Time) time.Time method River's PeriodicSchedule requires, so a parsed
// schedule is passed straight through (no interval approximation).
package jobs

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/riverqueue/river"
	"github.com/robfig/cron/v3"

	taxServices "maagi/internal/modules/tax/application/services"
)

// taxQueue is a dedicated River queue so other modules' clients never dequeue a
// tax job they have no worker for (and vice versa).
const taxQueue = "tax"

const (
	defaultDueWithinDays = 30
	// defaultInstallmentDueCron mirrors the old TaxInstallmentDueScheduler default:
	// daily at 07:00 UTC (6-field with seconds). CRON_TZ pins the zone so the
	// standalone schedule evaluates in UTC rather than the host's local time.
	defaultInstallmentDueCron = "CRON_TZ=UTC 0 0 7 * * *"
)

// cronParser accepts optional-seconds (5- or 6-field) expressions plus CRON_TZ / @descriptors.
var cronParser = cron.NewParser(
	cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
)

// InstallmentDueJobArgs triggers one pending→due installment transition pass across all tenants.
type InstallmentDueJobArgs struct{}

// Kind implements river.JobArgs.
func (InstallmentDueJobArgs) Kind() string { return "tax_installment_due" }

// installmentDueWorker runs one MarkInstallmentsDue pass. Thin River adapter — the
// cross-tenant SECDEF read + per-tenant transitions live in the River-free service.
type installmentDueWorker struct {
	river.WorkerDefaults[InstallmentDueJobArgs]
	svc           *taxServices.ConsolidatedTaxService
	dueWithinDays int
	logger        *slog.Logger
}

func (w *installmentDueWorker) Work(ctx context.Context, _ *river.Job[InstallmentDueJobArgs]) error {
	n, err := w.svc.MarkInstallmentsDue(ctx, w.dueWithinDays)
	if w.logger != nil && (n > 0 || err != nil) {
		w.logger.Info("tax installment-due transition pass", "transitioned", n, "due_within_days", w.dueWithinDays, "error", err)
	}
	return err
}

// TaxInstallmentJobConfig builds the River config for the daily pending→due installment
// transition: the worker plus a periodic run on the given cron expression (empty → daily
// 07:00 UTC). RunOnStart is false so a deploy never triggers a full transition pass out of band.
func TaxInstallmentJobConfig(workers *river.Workers, svc *taxServices.ConsolidatedTaxService, cronExpr string, dueWithinDays int, logger *slog.Logger) (*river.Config, error) {
	if cronExpr == "" {
		cronExpr = defaultInstallmentDueCron
	}
	if dueWithinDays <= 0 {
		dueWithinDays = defaultDueWithinDays
	}
	schedule, err := cronParser.Parse(cronExpr)
	if err != nil {
		return nil, fmt.Errorf("parse installment-due cron %q: %w", cronExpr, err)
	}

	if workers == nil { // standalone (tests); the process registers into the shared JobHost
		workers = river.NewWorkers()
	}
	river.AddWorker(workers, &installmentDueWorker{svc: svc, dueWithinDays: dueWithinDays, logger: logger})

	return &river.Config{
		Schema:  "jobs",
		Logger:  logger,
		Queues:  map[string]river.QueueConfig{taxQueue: {MaxWorkers: 1}},
		Workers: workers,
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(
				schedule,
				func() (river.JobArgs, *river.InsertOpts) {
					return InstallmentDueJobArgs{}, &river.InsertOpts{Queue: taxQueue}
				},
				&river.PeriodicJobOpts{RunOnStart: false},
			),
		},
	}, nil
}
