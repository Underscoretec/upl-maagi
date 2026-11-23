package services

import (
	"context"
	"errors"
	"testing"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
)

type fakeEntityWriter struct {
	calls int
	last  []customizations.ConfigKnobWrite
	ref   customizations.EntityRef
	err   error // when set, ApplyEntityOverrides returns it
}

func (f *fakeEntityWriter) ApplyEntityOverrides(_ context.Context, ref customizations.EntityRef, _ *domain.ID, _ string, writes []customizations.ConfigKnobWrite) error {
	f.calls++
	f.ref = ref
	f.last = writes
	return f.err
}

// fakeTxManager runs the unit-of-work inline (fn(ctx)) and surfaces its error —
// enough to prove persistLeaseWithOverrideSync propagates a sync failure in the
// atomic path (the real rollback is DB-level, covered by the import validation +
// the InTenantTx savepoint tests).
type fakeTxManager struct{ calls int }

func (m *fakeTxManager) WithinTenantTx(ctx context.Context, _ string, fn func(ctx context.Context) error) error {
	m.calls++
	return fn(ctx)
}

// C3.2: the store sync writes ONLY when the lease overrides a default — a default-inheriting lease
// (nil / all-zero settings) gets no store write.
func TestSyncLeaseOverridesToStore_OnlyWhenOverridden(t *testing.T) {
	tenant := domain.NewID()
	ctx := context.Background()

	mk := func(settings *rentalDomain.LeaseSettings) *rentalDomain.Lease {
		l := &rentalDomain.Lease{ID: domain.NewID()}
		l.Settings = settings
		return l
	}

	t.Run("nil settings → no write", func(t *testing.T) {
		w := &fakeEntityWriter{}
		s := &LeaseService{entityConfigWriter: w}
		s.syncLeaseOverridesToStore(ctx, mk(nil), tenant)
		if w.calls != 0 {
			t.Fatalf("calls=%d, want 0 (no override)", w.calls)
		}
	})

	t.Run("all-zero settings → no write", func(t *testing.T) {
		w := &fakeEntityWriter{}
		s := &LeaseService{entityConfigWriter: w}
		s.syncLeaseOverridesToStore(ctx, mk(&rentalDomain.LeaseSettings{PaymentProfile: &rentalDomain.PaymentProfile{}}), tenant)
		if w.calls != 0 {
			t.Fatalf("calls=%d, want 0 (all-zero is not a real override)", w.calls)
		}
	})

	t.Run("real override → one write, correct ref + a set value", func(t *testing.T) {
		w := &fakeEntityWriter{}
		s := &LeaseService{entityConfigWriter: w}
		lease := mk(&rentalDomain.LeaseSettings{PaymentProfile: &rentalDomain.PaymentProfile{Basis: "arrears", DueDay: 5}})
		s.syncLeaseOverridesToStore(ctx, lease, tenant)
		if w.calls != 1 {
			t.Fatalf("calls=%d, want 1", w.calls)
		}
		if w.ref.Type != customizations.EntityKindLease || w.ref.TenantID != tenant || w.ref.ID != lease.GetID() {
			t.Errorf("ref = %+v", w.ref)
		}
		var setBasis bool
		for _, write := range w.last {
			if write.Key == "billing.payment_schedule.billing_basis" && len(write.Value) > 0 {
				setBasis = true
			}
		}
		if !setBasis {
			t.Errorf("expected billing_basis set in writes: %+v", w.last)
		}
	})

	t.Run("nil writer → no-op (pre-C3)", func(t *testing.T) {
		s := &LeaseService{} // entityConfigWriter nil
		s.syncLeaseOverridesToStore(ctx, mk(&rentalDomain.LeaseSettings{PaymentProfile: &rentalDomain.PaymentProfile{DueDay: 5}}), tenant)
		// no panic = pass
	})

	// Config consolidation A: a lease whose profile equals the INHERITED DEFAULT (no resolver wired →
	// default = DefaultPaymentProfile) writes NO row — the store holds only genuine deltas.
	t.Run("equals inherited default → no write (delta model)", func(t *testing.T) {
		w := &fakeEntityWriter{}
		s := &LeaseService{entityConfigWriter: w} // no resolver → inherited default = DefaultPaymentProfile()
		def := rentalDomain.DefaultPaymentProfile()
		s.syncLeaseOverridesToStore(ctx, mk(&rentalDomain.LeaseSettings{PaymentProfile: &def}), tenant)
		if w.calls != 0 {
			t.Fatalf("calls=%d, want 0 (profile equals the inherited default — redundant, no row)", w.calls)
		}
	})

	// A lease that differs from the default in ONE field writes exactly that field (delta), not the rest.
	t.Run("one differing field → single-key delta", func(t *testing.T) {
		w := &fakeEntityWriter{}
		s := &LeaseService{entityConfigWriter: w}
		pp := rentalDomain.DefaultPaymentProfile()
		pp.Basis = rentalDomain.BillingBasisArrears // only this differs
		s.syncLeaseOverridesToStore(ctx, mk(&rentalDomain.LeaseSettings{PaymentProfile: &pp}), tenant)
		if w.calls != 1 {
			t.Fatalf("calls=%d, want 1", w.calls)
		}
		var setKeys []string
		for _, write := range w.last {
			if len(write.Value) > 0 {
				setKeys = append(setKeys, write.Key)
			}
		}
		if len(setKeys) != 1 || setKeys[0] != "billing.payment_schedule.billing_basis" {
			t.Errorf("expected exactly billing_basis as the delta, got %v", setKeys)
		}
	})
}

// C3.2b in-tx hardening: with a txManager wired, persistLeaseWithOverrideSync runs persist + sync in one
// unit-of-work and PROPAGATES a sync failure (so the lease rolls back). Without a txManager it falls back
// to sequential persist + best-effort sync (a sync failure is swallowed, lease still persists).
func TestPersistLeaseWithOverrideSync_Atomicity(t *testing.T) {
	tenant := domain.NewID()
	ctx := context.Background()
	overridden := &rentalDomain.LeaseSettings{PaymentProfile: &rentalDomain.PaymentProfile{Basis: "arrears", DueDay: 5}}
	mkLease := func() *rentalDomain.Lease {
		l := &rentalDomain.Lease{ID: domain.NewID()}
		l.Settings = overridden
		return l
	}
	okPersist := func(context.Context) error { return nil }

	t.Run("txManager + sync fails → error propagates (lease would roll back)", func(t *testing.T) {
		syncErr := errors.New("store boom")
		w := &fakeEntityWriter{err: syncErr}
		tm := &fakeTxManager{}
		s := &LeaseService{entityConfigWriter: w, txManager: tm}
		err := s.persistLeaseWithOverrideSync(ctx, tenant, mkLease(), okPersist)
		if !errors.Is(err, syncErr) {
			t.Fatalf("err=%v, want the sync error to propagate", err)
		}
		if tm.calls != 1 {
			t.Fatalf("txManager calls=%d, want 1 (persist+sync wrapped in one tx)", tm.calls)
		}
	})

	t.Run("txManager + persist fails → sync never attempted", func(t *testing.T) {
		persistErr := errors.New("persist boom")
		w := &fakeEntityWriter{}
		s := &LeaseService{entityConfigWriter: w, txManager: &fakeTxManager{}}
		err := s.persistLeaseWithOverrideSync(ctx, tenant, mkLease(), func(context.Context) error { return persistErr })
		if !errors.Is(err, persistErr) {
			t.Fatalf("err=%v, want persist error", err)
		}
		if w.calls != 0 {
			t.Fatalf("writer calls=%d, want 0 (persist failed first)", w.calls)
		}
	})

	t.Run("no txManager + sync fails → swallowed, persist succeeds (best-effort)", func(t *testing.T) {
		w := &fakeEntityWriter{err: errors.New("store boom")}
		s := &LeaseService{entityConfigWriter: w} // no txManager
		err := s.persistLeaseWithOverrideSync(ctx, tenant, mkLease(), okPersist)
		if err != nil {
			t.Fatalf("err=%v, want nil (best-effort swallows the sync failure)", err)
		}
		if w.calls != 1 {
			t.Fatalf("writer calls=%d, want 1 (sync attempted)", w.calls)
		}
	})
}
