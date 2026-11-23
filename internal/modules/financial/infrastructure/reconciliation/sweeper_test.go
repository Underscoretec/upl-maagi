package reconciliation

import (
	"context"
	"errors"
	"testing"
	"time"

	"maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeLister struct {
	items []repositories.StuckPayment
	err   error
}

func (f fakeLister) ListStuckPending(context.Context, time.Time, int) ([]repositories.StuckPayment, error) {
	return f.items, f.err
}

type fakeReconciler struct {
	calls  int
	failID sharedDomain.ID
}

func (f *fakeReconciler) ReconcileStuckPayment(_ context.Context, paymentID, _ sharedDomain.ID, _ string, _ time.Time) error {
	f.calls++
	if !f.failID.IsEmpty() && paymentID == f.failID {
		return errors.New("boom")
	}
	return nil
}

func TestSweepOnce_ReconcilesAllAndSkipsErrors(t *testing.T) {
	a := sharedDomain.NewID()
	b := sharedDomain.NewID()
	c := sharedDomain.NewID()
	lister := fakeLister{items: []repositories.StuckPayment{
		{ID: a, TenantID: sharedDomain.NewID(), Provider: "orange_money"},
		{ID: b, TenantID: sharedDomain.NewID(), Provider: "orange_money"},
		{ID: c, TenantID: sharedDomain.NewID(), Provider: "orange_money"},
	}}
	rec := &fakeReconciler{failID: b}
	s := NewSweeper(lister, rec, Config{}, nil)

	processed, err := s.SweepOnce(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.calls != 3 {
		t.Fatalf("expected all 3 payments attempted, got %d", rec.calls)
	}
	if processed != 2 {
		t.Fatalf("expected 2 reconciled (1 failed skipped), got %d", processed)
	}
}

func TestSweepOnce_Empty(t *testing.T) {
	s := NewSweeper(fakeLister{}, &fakeReconciler{}, Config{}, nil)
	processed, err := s.SweepOnce(context.Background())
	if err != nil || processed != 0 {
		t.Fatalf("expected (0,nil), got (%d,%v)", processed, err)
	}
}

func TestSweepOnce_ListerError(t *testing.T) {
	s := NewSweeper(fakeLister{err: errors.New("db down")}, &fakeReconciler{}, Config{}, nil)
	if _, err := s.SweepOnce(context.Background()); err == nil {
		t.Fatalf("expected error from lister to propagate")
	}
}

func TestConfigDefaults(t *testing.T) {
	s := NewSweeper(fakeLister{}, &fakeReconciler{}, Config{}, nil)
	if s.cfg.BatchSize != 100 || s.cfg.MinAge != 15*time.Minute || s.cfg.MaxAge != 24*time.Hour {
		t.Fatalf("defaults not applied: %+v", s.cfg)
	}
}
