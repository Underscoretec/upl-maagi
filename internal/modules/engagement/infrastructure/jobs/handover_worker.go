// Package jobs runs the engagement module's daily handover on River, the
// process's shared Postgres-backed job runtime (see the tax module's jobs for
// the same pattern).
package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"github.com/robfig/cron/v3"
)

// engagementQueue is the module's own River queue, so no other module's client
// dequeues a job it has no worker for.
const engagementQueue = "engagement"

// defaultHandoverCron runs the handover just after midnight UTC (Côte d'Ivoire
// time), so an engagement starting today is active for the day's payments.
const defaultHandoverCron = "CRON_TZ=UTC 0 5 0 * * *"

// handoverBatch caps one run; the next run picks up the rest.
const handoverBatch = 500

var cronParser = cron.NewParser(
	cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
)

// HandoverRunner is the daily engagement work, implemented by EngagementService:
// activate the scheduled engagements whose start date has come, then charge the
// yearly tax fees that are due (so a tax engagement activated today is charged
// today).
type HandoverRunner interface {
	RunDueHandovers(ctx context.Context, asOf time.Time, limit int) (int, error)
	ChargeDueTaxFees(ctx context.Context, asOf time.Time, limit int) (int, error)
}

// HandoverJobArgs triggers one handover pass across agencies.
type HandoverJobArgs struct{}

// Kind implements river.JobArgs.
func (HandoverJobArgs) Kind() string { return "engagement_handover" }

type handoverWorker struct {
	river.WorkerDefaults[HandoverJobArgs]
	runner HandoverRunner
	logger *slog.Logger
	now    func() time.Time
}

func (w *handoverWorker) Work(ctx context.Context, _ *river.Job[HandoverJobArgs]) error {
	asOf := w.now().UTC()
	n, handoverErr := w.runner.RunDueHandovers(ctx, asOf, handoverBatch)
	if w.logger != nil && (n > 0 || handoverErr != nil) {
		w.logger.Info("engagement handover pass", "activated", n, "error", handoverErr)
	}
	fees, feeErr := w.runner.ChargeDueTaxFees(ctx, asOf, handoverBatch)
	if w.logger != nil && (fees > 0 || feeErr != nil) {
		w.logger.Info("engagement tax fee pass", "charged", fees, "error", feeErr)
	}
	return errors.Join(handoverErr, feeErr)
}

// HandoverJobConfig builds the River config for the daily handover: the worker
// plus a periodic run on cronExpr (empty → 00:05 UTC). It also runs on start:
// the pass is idempotent, and a restart after midnight shouldn't leave a
// handover waiting a day.
func HandoverJobConfig(workers *river.Workers, runner HandoverRunner, cronExpr string, logger *slog.Logger) (*river.Config, error) {
	if cronExpr == "" {
		cronExpr = defaultHandoverCron
	}
	schedule, err := cronParser.Parse(cronExpr)
	if err != nil {
		return nil, fmt.Errorf("parse engagement handover cron %q: %w", cronExpr, err)
	}
	if workers == nil { // standalone (tests); the process registers into the shared JobHost
		workers = river.NewWorkers()
	}
	river.AddWorker(workers, &handoverWorker{runner: runner, logger: logger, now: time.Now})
	return &river.Config{
		Schema:  "jobs",
		Logger:  logger,
		Queues:  map[string]river.QueueConfig{engagementQueue: {MaxWorkers: 1}},
		Workers: workers,
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(
				schedule,
				func() (river.JobArgs, *river.InsertOpts) {
					return HandoverJobArgs{}, &river.InsertOpts{Queue: engagementQueue}
				},
				&river.PeriodicJobOpts{RunOnStart: true},
			),
		},
	}, nil
}
