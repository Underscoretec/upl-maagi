package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func newTestPromise(t *testing.T, promised, snapshot int64, promisedDate time.Time) *PaymentPromise {
	t.Helper()
	snap := money(snapshot)
	p, err := NewPaymentPromise(
		sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		nil, nil, money(promised), promisedDate, PromiseChannelPhone, "", &snap, time.Now(),
	)
	if err != nil {
		t.Fatalf("NewPaymentPromise: %v", err)
	}
	return p
}

func TestNewPaymentPromise_Validation(t *testing.T) {
	now := time.Now()
	id := sharedDomain.NewID()
	snap := money(1000)

	// Zero amount rejected.
	if _, err := NewPaymentPromise(id, id, id, id, nil, nil, money(0), now, PromiseChannelPhone, "", &snap, now); err == nil {
		t.Fatal("expected error for zero amount")
	}
	// Empty renter rejected.
	if _, err := NewPaymentPromise(id, id, sharedDomain.ID{}, id, nil, nil, money(100), now, PromiseChannelPhone, "", &snap, now); err == nil {
		t.Fatal("expected error for empty renter")
	}
	// Invalid channel rejected.
	if _, err := NewPaymentPromise(id, id, id, id, nil, nil, money(100), now, PromiseChannel("carrier_pigeon"), "", &snap, now); err == nil {
		t.Fatal("expected error for invalid channel")
	}
	// Valid promise starts pending.
	p, err := NewPaymentPromise(id, id, id, id, nil, nil, money(100), now, PromiseChannelPhone, "note", &snap, now)
	if err != nil {
		t.Fatalf("valid promise: %v", err)
	}
	if p.Status != PromiseStatusPending {
		t.Fatalf("want pending, got %s", p.Status)
	}
}

func TestResolve_PaidMeetsPromise_IsKept(t *testing.T) {
	// Promised 120000 of a 360000 total; paid 120000 (outstanding now 240000) → kept.
	p := newTestPromise(t, 120000, 360000, time.Now().AddDate(0, 0, 5))
	changed := p.Resolve(240000, time.Now())
	if !changed || p.Status != PromiseStatusKept {
		t.Fatalf("want kept(changed), got %s changed=%v", p.Status, changed)
	}
	if p.ResolvedAt == nil {
		t.Fatal("kept promise should set resolved_at")
	}
}

func TestResolve_PartialBeforeDue_IsPartiallyKept(t *testing.T) {
	// Paid 60000 of promised 120000, before the due date → partially_kept (interim).
	p := newTestPromise(t, 120000, 360000, time.Now().AddDate(0, 0, 5))
	changed := p.Resolve(300000, time.Now())
	if !changed || p.Status != PromiseStatusPartiallyKept {
		t.Fatalf("want partially_kept(changed), got %s changed=%v", p.Status, changed)
	}
	if p.ResolvedAt != nil {
		t.Fatal("partially_kept is not terminal; resolved_at must stay nil")
	}
}

func TestResolve_PastDueUnderpaid_IsBroken(t *testing.T) {
	// Paid 60000 of 120000, due date passed → broken.
	p := newTestPromise(t, 120000, 360000, time.Now().AddDate(0, 0, -1))
	changed := p.Resolve(300000, time.Now())
	if !changed || p.Status != PromiseStatusBroken {
		t.Fatalf("want broken(changed), got %s changed=%v", p.Status, changed)
	}
}

func TestResolve_NothingPaidBeforeDue_StaysPending(t *testing.T) {
	p := newTestPromise(t, 120000, 360000, time.Now().AddDate(0, 0, 5))
	changed := p.Resolve(360000, time.Now())
	if changed || p.Status != PromiseStatusPending {
		t.Fatalf("want pending(unchanged), got %s changed=%v", p.Status, changed)
	}
}

func TestResolve_NoSnapshot_FallsBackToZeroBalance(t *testing.T) {
	now := time.Now()
	id := sharedDomain.NewID()
	p, err := NewPaymentPromise(id, id, id, id, nil, nil, money(120000), now.AddDate(0, 0, 5), PromiseChannelPhone, "", nil, now)
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	// With no snapshot, only a zero balance counts as kept.
	if changed := p.Resolve(100, now); changed {
		t.Fatalf("nonzero balance without snapshot should stay pending, got %s", p.Status)
	}
	if changed := p.Resolve(0, now); !changed || p.Status != PromiseStatusKept {
		t.Fatalf("zero balance should be kept, got %s changed=%v", p.Status, changed)
	}
}

func TestResolve_TerminalIsImmutable(t *testing.T) {
	p := newTestPromise(t, 100, 100, time.Now())
	if err := p.Cancel(sharedDomain.NewID(), time.Now()); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if changed := p.Resolve(0, time.Now()); changed || p.Status != PromiseStatusCancelled {
		t.Fatalf("cancelled promise must not change, got %s changed=%v", p.Status, changed)
	}
}

func TestMarkKeptAndCancel_RejectTerminal(t *testing.T) {
	p := newTestPromise(t, 100, 100, time.Now())
	by := sharedDomain.NewID()
	if err := p.MarkKept(by, time.Now()); err != nil {
		t.Fatalf("mark kept: %v", err)
	}
	if !p.IsTerminal() || p.Status != PromiseStatusKept {
		t.Fatalf("want kept terminal, got %s", p.Status)
	}
	if err := p.Cancel(by, time.Now()); err == nil {
		t.Fatal("cancel on a kept promise should error")
	}
}
