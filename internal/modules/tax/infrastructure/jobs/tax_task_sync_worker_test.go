package jobs

import (
	"context"
	"errors"
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

type fakeTaxTaskSyncer struct{ synced []sharedDomain.ID }

func (f *fakeTaxTaskSyncer) Sync(_ context.Context, id sharedDomain.ID) error {
	f.synced = append(f.synced, id)
	if len(f.synced) == 1 {
		return errors.New("first agency fails")
	}
	return nil
}

type fakeTenants struct{ ids []sharedDomain.ID }

func (f fakeTenants) ListActiveTenantIDs(context.Context) ([]sharedDomain.ID, error) {
	return f.ids, nil
}

func TestRunTaxTaskSyncAll_GoesOnAfterAFailingAgency(t *testing.T) {
	a, b := sharedDomain.NewID(), sharedDomain.NewID()
	svc := &fakeTaxTaskSyncer{}
	if err := RunTaxTaskSyncAll(context.Background(), svc, fakeTenants{ids: []sharedDomain.ID{a, b}}, nil); err != nil {
		t.Fatalf("RunTaxTaskSyncAll: %v", err)
	}
	if len(svc.synced) != 2 || svc.synced[1] != b {
		t.Fatalf("expected both agencies synced, got %v", svc.synced)
	}
}

func TestTaxTaskSyncArgs_ShareTheTenSecondWindow(t *testing.T) {
	id := sharedDomain.NewID()
	t0 := time.Date(2026, 12, 25, 6, 0, 0, 0, time.UTC)
	if TaxTaskSyncArgs(id, t0) != TaxTaskSyncArgs(id, t0.Add(9*time.Second)) {
		t.Fatal("requests in the same window should share one job")
	}
	if TaxTaskSyncArgs(id, t0) == TaxTaskSyncArgs(id, t0.Add(10*time.Second)) {
		t.Fatal("a request in the next window should get its own job")
	}
}

func TestTaxTaskSyncJobConfig_DefaultCron(t *testing.T) {
	cfg, err := TaxTaskSyncJobConfig(nil, &fakeTaxTaskSyncer{}, fakeTenants{}, "", nil)
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	if len(cfg.PeriodicJobs) != 1 {
		t.Fatalf("expected the nightly pass, got %d periodic jobs", len(cfg.PeriodicJobs))
	}
	if _, err := TaxTaskSyncJobConfig(nil, &fakeTaxTaskSyncer{}, fakeTenants{}, "not a cron", nil); err == nil {
		t.Fatal("expected a bad cron to be refused")
	}
}
