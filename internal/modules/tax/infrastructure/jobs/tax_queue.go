// Package jobs wires the tax module's background schedulers onto River (github.com/riverqueue/river), the
// in-process, Postgres-backed job queue the other modules use, on the process's single River client (JobHost).
package jobs

import (
	"context"
	"log/slog"

	"github.com/riverqueue/river"
	"github.com/robfig/cron/v3"
)

// taxQueue is a dedicated River queue so other modules' clients never dequeue a tax job they have no worker for
// (and vice versa). TaxQueueJobConfig declares it; the other tax jobs add their workers and schedules to it.
const taxQueue = "tax"

// cronParser accepts optional-seconds (5- or 6-field) expressions plus CRON_TZ / @descriptors.
var cronParser = cron.NewParser(
	cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
)

// RetiredInstallmentDueJobArgs is the job of the retired daily instalment-due sweep (property tax redesign P0.4e):
// it drafted an owner expense for instalments without a tax file. Kept only so a run queued before the deploy
// completes instead of failing as an unknown kind.
type RetiredInstallmentDueJobArgs struct{}

// Kind implements river.JobArgs.
func (RetiredInstallmentDueJobArgs) Kind() string { return "tax_installment_due" }

type retiredInstallmentDueWorker struct {
	river.WorkerDefaults[RetiredInstallmentDueJobArgs]
}

func (retiredInstallmentDueWorker) Work(context.Context, *river.Job[RetiredInstallmentDueJobArgs]) error {
	return nil
}

// TaxQueueJobConfig declares the tax queue on the shared River client.
func TaxQueueJobConfig(workers *river.Workers, logger *slog.Logger) *river.Config {
	if workers == nil { // standalone (tests); the process registers into the shared JobHost
		workers = river.NewWorkers()
	}
	river.AddWorker(workers, retiredInstallmentDueWorker{})
	return &river.Config{
		Schema:  "jobs",
		Logger:  logger,
		Queues:  map[string]river.QueueConfig{taxQueue: {MaxWorkers: 1}},
		Workers: workers,
	}
}
