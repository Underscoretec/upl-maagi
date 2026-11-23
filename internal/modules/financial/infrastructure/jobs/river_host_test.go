package jobs

import (
	"context"
	"testing"
	"time"

	"github.com/riverqueue/river"
)

type hostArgsA struct{}

func (hostArgsA) Kind() string { return "host_test_a" }

type hostWorkerA struct{ river.WorkerDefaults[hostArgsA] }

func (hostWorkerA) Work(context.Context, *river.Job[hostArgsA]) error { return nil }

func periodicEvery(d time.Duration, queue string) *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(d),
		func() (river.JobArgs, *river.InsertOpts) { return hostArgsA{}, &river.InsertOpts{Queue: queue} }, nil)
}

func TestJobHost_MergesModulesIntoOneConfig(t *testing.T) {
	h := NewJobHost(nil)
	river.AddWorker(h.Workers(), hostWorkerA{})
	if err := h.Add("a", &river.Config{Workers: h.Workers(), Queues: map[string]river.QueueConfig{"qa": {MaxWorkers: 1}},
		PeriodicJobs: []*river.PeriodicJob{periodicEvery(time.Hour, "qa")}}); err != nil {
		t.Fatal(err)
	}
	if err := h.Add("b", &river.Config{Workers: h.Workers(), Queues: map[string]river.QueueConfig{"qb": {MaxWorkers: 3}},
		PeriodicJobs: []*river.PeriodicJob{periodicEvery(time.Minute, "qb"), periodicEvery(time.Minute, "qb")}}); err != nil {
		t.Fatal(err)
	}
	cfg := h.Config()
	if cfg.Schema != RiverSchema || cfg.Workers != h.Workers() {
		t.Fatalf("merged config must use the jobs schema and the shared workers")
	}
	if len(cfg.Queues) != 2 || cfg.Queues["qb"].MaxWorkers != 3 {
		t.Fatalf("queues not merged with their own concurrency: %+v", cfg.Queues)
	}
	if len(cfg.PeriodicJobs) != 3 || h.PeriodicJobCount() != 3 {
		t.Fatalf("periodic jobs not merged: %d", len(cfg.PeriodicJobs))
	}
}

func TestJobHost_RejectsDuplicateQueueAndForeignWorkers(t *testing.T) {
	h := NewJobHost(nil)
	if err := h.Add("a", &river.Config{Workers: h.Workers(), Queues: map[string]river.QueueConfig{"q": {MaxWorkers: 1}}}); err != nil {
		t.Fatal(err)
	}
	if err := h.Add("b", &river.Config{Workers: h.Workers(), Queues: map[string]river.QueueConfig{"q": {MaxWorkers: 1}}}); err == nil {
		t.Fatal("a queue registered by two modules must be rejected")
	}
	if err := h.Add("c", &river.Config{Workers: river.NewWorkers(), Queues: map[string]river.QueueConfig{"qc": {MaxWorkers: 1}}}); err == nil {
		t.Fatal("a config built with its own workers would lose them: must be rejected")
	}
}

func TestJobHost_StartWithNothingRegisteredIsANoOp(t *testing.T) {
	h := NewJobHost(nil)
	if err := h.Start(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if h.Client() != nil {
		t.Fatal("no client when nothing is registered")
	}
}
