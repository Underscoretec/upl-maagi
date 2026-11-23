package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"github.com/robfig/cron/v3"

	financialServices "maagi/internal/modules/financial/application/services"
)

// financial_sweep_worker.go moves the always-on financial background jobs off the
// robfig/cron FinancialScheduler onto River: the Phase-5 recurring-expense
// generation (daily 06:30 UTC) and the mobile-money payment-reconciliation sweep
// (every 15m). Both are cross-tenant and RLS-self-sufficient — their readers run
// under database.RunInSystemTx + SECURITY DEFINER functions
// (financial.list_due_recurring_expense_schedules / list_stuck_pending_payments),
// so they need no GORM RunInSystemContext wrapper. This runs on its own queue
// ("financial_sweeps") of the shared River client, separate from the flag-gated IF-5a
// invoice sweep (QueueDefault), so the sweeps always run regardless of the invoice flag.
//
// NOT migrated (dropped as non-functional): the old FinancialScheduler's
// recurring-invoice-generation + overdue-refund-check jobs both used a throwaway
// demoTenantID (random id → generated/listed nothing). Real invoice generation is
// the IF-5a River sweep (recurring_invoice_wiring.go).

// financialSweepQueue is a dedicated River queue, distinct from the invoice
// sweep's QueueDefault, so neither client dequeues the other's jobs.
const financialSweepQueue = "financial_sweeps"

const (
	defaultExpenseGenerationCron = "CRON_TZ=UTC 0 30 6 * * *" // daily 06:30 UTC
	defaultReconcileInterval     = 15 * time.Minute
	defaultPromiseEvaluationCron = "CRON_TZ=UTC 0 0 7 * * *" // daily 07:00 UTC
)

var sweepCronParser = cron.NewParser(
	cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
)

// ReconcileSweeper runs one pass of the mobile-money payment reconciliation sweep
// (P0-4). Implemented by *reconciliation.Sweeper.
type ReconcileSweeper interface {
	SweepOnce(ctx context.Context) (int, error)
}

// ExpenseGenerationJobArgs triggers one recurring-expense generation pass across all tenants.
type ExpenseGenerationJobArgs struct{}

// Kind implements river.JobArgs.
func (ExpenseGenerationJobArgs) Kind() string { return "financial_recurring_expense_generation" }

// PaymentReconciliationJobArgs triggers one stuck-pending payment reconciliation pass.
type PaymentReconciliationJobArgs struct{}

// Kind implements river.JobArgs.
func (PaymentReconciliationJobArgs) Kind() string { return "financial_payment_reconciliation" }

type expenseGenerationWorker struct {
	river.WorkerDefaults[ExpenseGenerationJobArgs]
	svc    financialServices.RecurringExpenseScheduleServiceInterface
	logger *slog.Logger
}

func (w *expenseGenerationWorker) Work(ctx context.Context, _ *river.Job[ExpenseGenerationJobArgs]) error {
	generated, failed, err := w.svc.GenerateDueExpenses(ctx, time.Now().UTC())
	if w.logger != nil && (generated > 0 || failed > 0 || err != nil) {
		w.logger.Info("financial recurring-expense generation pass", "generated", generated, "failed", failed, "error", err)
	}
	return err
}

type paymentReconciliationWorker struct {
	river.WorkerDefaults[PaymentReconciliationJobArgs]
	sweeper ReconcileSweeper
	logger  *slog.Logger
}

func (w *paymentReconciliationWorker) Work(ctx context.Context, _ *river.Job[PaymentReconciliationJobArgs]) error {
	reconciled, err := w.sweeper.SweepOnce(ctx)
	if w.logger != nil && (reconciled > 0 || err != nil) {
		w.logger.Info("financial payment-reconciliation sweep", "reconciled", reconciled, "error", err)
	}
	return err
}

// PromiseEvaluator runs one payment-promise evaluation pass across tenants.
// Implemented by *financialServices.PaymentPromiseEvaluator.
type PromiseEvaluator interface {
	Evaluate(ctx context.Context) (financialServices.PromiseEvaluationResult, error)
}

// PromiseEvaluationJobArgs triggers one payment-promise evaluation pass.
type PromiseEvaluationJobArgs struct{}

// Kind implements river.JobArgs.
func (PromiseEvaluationJobArgs) Kind() string { return "financial_payment_promise_evaluation" }

type promiseEvaluationWorker struct {
	river.WorkerDefaults[PromiseEvaluationJobArgs]
	evaluator PromiseEvaluator
	logger    *slog.Logger
}

func (w *promiseEvaluationWorker) Work(ctx context.Context, _ *river.Job[PromiseEvaluationJobArgs]) error {
	res, err := w.evaluator.Evaluate(ctx)
	if w.logger != nil && (res.Resolved > 0 || res.Errored > 0 || err != nil) {
		w.logger.Info("payment-promise evaluation sweep",
			"tenants_swept", res.TenantsSwept, "evaluated", res.Evaluated,
			"resolved", res.Resolved, "errored", res.Errored, "error", err)
	}
	return err
}

// FinancialSweepJobConfig builds the River config for the always-on financial sweeps. expenseCron
// empty → daily 06:30 UTC; reconcileInterval <=0 → every 15m. expenseSvc / sweeper / promiseEvaluator
// may be nil to disable that job. promiseInterval > 0 overrides the daily promise cron with a fixed
// interval (for smoke runs). Returns an error if a cron expression is invalid.
func FinancialSweepJobConfig(workers *river.Workers, expenseSvc financialServices.RecurringExpenseScheduleServiceInterface, sweeper ReconcileSweeper, promiseEvaluator PromiseEvaluator, expenseCron string, reconcileInterval, promiseInterval time.Duration, logger *slog.Logger) (*river.Config, error) {
	if expenseCron == "" {
		expenseCron = defaultExpenseGenerationCron
	}
	if reconcileInterval <= 0 {
		reconcileInterval = defaultReconcileInterval
	}

	if workers == nil { // standalone (tests); the process registers into the shared JobHost
		workers = river.NewWorkers()
	}
	var periodic []*river.PeriodicJob

	if expenseSvc != nil {
		schedule, err := sweepCronParser.Parse(expenseCron)
		if err != nil {
			return nil, fmt.Errorf("parse expense-generation cron %q: %w", expenseCron, err)
		}
		river.AddWorker(workers, &expenseGenerationWorker{svc: expenseSvc, logger: logger})
		periodic = append(periodic, river.NewPeriodicJob(
			schedule,
			func() (river.JobArgs, *river.InsertOpts) {
				return ExpenseGenerationJobArgs{}, &river.InsertOpts{Queue: financialSweepQueue}
			},
			&river.PeriodicJobOpts{RunOnStart: false},
		))
	}

	if sweeper != nil {
		river.AddWorker(workers, &paymentReconciliationWorker{sweeper: sweeper, logger: logger})
		periodic = append(periodic, river.NewPeriodicJob(
			river.PeriodicInterval(reconcileInterval),
			func() (river.JobArgs, *river.InsertOpts) {
				return PaymentReconciliationJobArgs{}, &river.InsertOpts{Queue: financialSweepQueue}
			},
			&river.PeriodicJobOpts{RunOnStart: true},
		))
	}

	if promiseEvaluator != nil {
		river.AddWorker(workers, &promiseEvaluationWorker{evaluator: promiseEvaluator, logger: logger})
		var promiseSchedule river.PeriodicSchedule
		if promiseInterval > 0 {
			promiseSchedule = river.PeriodicInterval(promiseInterval)
		} else {
			schedule, err := sweepCronParser.Parse(defaultPromiseEvaluationCron)
			if err != nil {
				return nil, fmt.Errorf("parse promise-evaluation cron %q: %w", defaultPromiseEvaluationCron, err)
			}
			promiseSchedule = schedule
		}
		periodic = append(periodic, river.NewPeriodicJob(
			promiseSchedule,
			func() (river.JobArgs, *river.InsertOpts) {
				return PromiseEvaluationJobArgs{}, &river.InsertOpts{Queue: financialSweepQueue}
			},
			// RunOnStart only when an interval override is set (smoke runs); the
			// daily cron waits for its scheduled time.
			&river.PeriodicJobOpts{RunOnStart: promiseInterval > 0},
		))
	}

	return &river.Config{
		Schema:       "jobs",
		Logger:       logger,
		Queues:       map[string]river.QueueConfig{financialSweepQueue: {MaxWorkers: 1}},
		Workers:      workers,
		PeriodicJobs: periodic,
	}, nil
}
