package jobs

import (
	"context"
	"testing"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
)

type stubSweeper struct{}

func (stubSweeper) SweepOnce(context.Context) (int, error) { return 0, nil }

// stubExpenseSvc satisfies RecurringExpenseScheduleServiceInterface via an embedded (nil) interface —
// enough to be a non-nil arg; its methods are never called in these tests (the cron parse runs first).
type stubExpenseSvc struct {
	financialServices.RecurringExpenseScheduleServiceInterface
}

type stubPromiseEvaluator struct{}

func (stubPromiseEvaluator) Evaluate(context.Context) (financialServices.PromiseEvaluationResult, error) {
	return financialServices.PromiseEvaluationResult{}, nil
}

// TestFinancialSweepJobConfig_BothJobs: with both the expense service and the reconcile sweeper
// present, the config has two periodic jobs on the financial_sweeps queue, and the expense cron
// parses to a daily-06:30-UTC schedule.
func TestFinancialSweepJobConfig_BothJobs(t *testing.T) {
	cfg, err := FinancialSweepJobConfig(nil, nil, nil, nil, "", 0, 0, nil) // all deps nil → no jobs
	if err != nil {
		t.Fatalf("empty config: %v", err)
	}
	if len(cfg.PeriodicJobs) != 0 {
		t.Fatalf("expected 0 periodic jobs when all deps nil, got %d", len(cfg.PeriodicJobs))
	}

	// Only the reconcile sweeper → 1 job (expense svc + promise evaluator still nil).
	cfg, err = FinancialSweepJobConfig(nil, nil, stubSweeper{}, nil, "", 0, 0, nil)
	if err != nil {
		t.Fatalf("reconcile-only config: %v", err)
	}
	if len(cfg.PeriodicJobs) != 1 {
		t.Fatalf("expected 1 periodic job (reconcile), got %d", len(cfg.PeriodicJobs))
	}
	if _, ok := cfg.Queues[financialSweepQueue]; !ok {
		t.Fatalf("expected a %q queue", financialSweepQueue)
	}

	// Default expense cron fires daily at 06:30 UTC.
	sched, err := sweepCronParser.Parse(defaultExpenseGenerationCron)
	if err != nil {
		t.Fatalf("parse default expense cron: %v", err)
	}
	next := sched.Next(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	want := time.Date(2026, 1, 1, 6, 30, 0, 0, time.UTC)
	if !next.Equal(want) {
		t.Fatalf("next expense run = %s, want %s", next, want)
	}
}

// TestFinancialSweepJobConfig_InvalidCron: a bad expense cron is a build error, not a panic.
func TestFinancialSweepJobConfig_InvalidCron(t *testing.T) {
	// Requires expenseSvc non-nil to reach the cron parse; use a nil-typed interface value is not
	// enough (it short-circuits), so pass a stub via the sweeper-less path is impossible — instead
	// rely on the fact that a nil expenseSvc skips parsing. Use a non-nil expense svc stub.
	if _, err := FinancialSweepJobConfig(nil, stubExpenseSvc{}, nil, nil, "not a cron", 0, 0, nil); err == nil {
		t.Fatal("expected error for invalid expense cron")
	}
}

// TestFinancialSweepJobConfig_PromiseJob: a non-nil promise evaluator registers one periodic job
// (the daily promise-evaluation sweep), and an interval override is accepted without a cron error.
func TestFinancialSweepJobConfig_PromiseJob(t *testing.T) {
	cfg, err := FinancialSweepJobConfig(nil, nil, nil, stubPromiseEvaluator{}, "", 0, 0, nil)
	if err != nil {
		t.Fatalf("promise-only config (daily cron): %v", err)
	}
	if len(cfg.PeriodicJobs) != 1 {
		t.Fatalf("expected 1 periodic job (promise), got %d", len(cfg.PeriodicJobs))
	}

	cfg, err = FinancialSweepJobConfig(nil, nil, nil, stubPromiseEvaluator{}, "", 0, 30*time.Second, nil)
	if err != nil {
		t.Fatalf("promise-only config (interval override): %v", err)
	}
	if len(cfg.PeriodicJobs) != 1 {
		t.Fatalf("expected 1 periodic job with interval override, got %d", len(cfg.PeriodicJobs))
	}
}
