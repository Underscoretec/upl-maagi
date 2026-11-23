package jobs

import (
	"testing"
	"time"
)

// TestTaxInstallmentJobConfig_DefaultCron verifies the cron→River PeriodicSchedule wiring: the
// default expression parses, yields one periodic job, and the schedule fires daily at 07:00 UTC.
func TestTaxInstallmentJobConfig_DefaultCron(t *testing.T) {
	cfg, err := TaxInstallmentJobConfig(nil, nil, "", 0, nil)
	if err != nil {
		t.Fatalf("build config: %v", err)
	}
	if len(cfg.PeriodicJobs) != 1 {
		t.Fatalf("expected 1 periodic job, got %d", len(cfg.PeriodicJobs))
	}
	if _, ok := cfg.Queues[taxQueue]; !ok {
		t.Fatalf("expected a %q queue", taxQueue)
	}

	// Default schedule: next run after 2026-01-01T00:00:00Z is 07:00:00Z the same day.
	sched, err := cronParser.Parse(defaultInstallmentDueCron)
	if err != nil {
		t.Fatalf("parse default cron: %v", err)
	}
	next := sched.Next(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	want := time.Date(2026, 1, 1, 7, 0, 0, 0, time.UTC)
	if !next.Equal(want) {
		t.Fatalf("next run = %s, want %s", next, want)
	}
}

// TestTaxInstallmentJobConfig_InvalidCron ensures a bad expression is a build error, not a panic.
func TestTaxInstallmentJobConfig_InvalidCron(t *testing.T) {
	if _, err := TaxInstallmentJobConfig(nil, nil, "not a cron", 0, nil); err == nil {
		t.Fatal("expected error for invalid cron expression")
	}
}
