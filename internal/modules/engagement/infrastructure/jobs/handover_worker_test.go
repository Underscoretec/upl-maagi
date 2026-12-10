package jobs

import (
	"context"
	"testing"
	"time"

	"github.com/riverqueue/river"
)

type countingRunner struct {
	calls, fees int
	asOf        time.Time
}

func (c *countingRunner) RunDueHandovers(_ context.Context, asOf time.Time, _ int) (int, error) {
	c.calls++
	c.asOf = asOf
	return 1, nil
}

func (c *countingRunner) ChargeDueTaxFees(_ context.Context, _ time.Time, _ int) (int, error) {
	c.fees++
	return 1, nil
}

func TestHandoverJobConfig_DailyAfterMidnight(t *testing.T) {
	cfg, err := HandoverJobConfig(nil, &countingRunner{}, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.PeriodicJobs) != 1 {
		t.Fatalf("periodic jobs = %d, want 1", len(cfg.PeriodicJobs))
	}
	if _, ok := cfg.Queues[engagementQueue]; !ok {
		t.Fatalf("missing %q queue", engagementQueue)
	}
	sched, _ := cronParser.Parse(defaultHandoverCron)
	next := sched.Next(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	if want := time.Date(2026, 12, 1, 0, 5, 0, 0, time.UTC); !next.Equal(want) {
		t.Fatalf("next run = %s, want %s", next, want)
	}
}

func TestHandoverJobConfig_InvalidCron(t *testing.T) {
	if _, err := HandoverJobConfig(nil, &countingRunner{}, "not a cron", nil); err == nil {
		t.Fatal("expected an error for an invalid cron expression")
	}
}

func TestHandoverWorker_RunsWithTodayUTC(t *testing.T) {
	r := &countingRunner{}
	w := &handoverWorker{runner: r, now: func() time.Time { return time.Date(2026, 12, 1, 1, 0, 0, 0, time.FixedZone("x", 3600)) }}
	if err := w.Work(context.Background(), &river.Job[HandoverJobArgs]{}); err != nil {
		t.Fatal(err)
	}
	if r.calls != 1 || r.fees != 1 || r.asOf.Location() != time.UTC {
		t.Fatalf("calls=%d asOf=%s", r.calls, r.asOf)
	}
}
