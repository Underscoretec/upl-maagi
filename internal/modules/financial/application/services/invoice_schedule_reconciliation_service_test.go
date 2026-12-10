package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeBackfiller struct {
	res  SweepResult
	err  error
	asOf time.Time
	fill GenerationFill
}

func (f *fakeBackfiller) RunForTenantWithFill(_ context.Context, _ sharedDomain.ID, asOf time.Time, _ *sharedDomain.ID, fill GenerationFill) (SweepResult, error) {
	f.asOf = asOf
	f.fill = fill
	return f.res, f.err
}

type fakeDrainer struct {
	// per-client: number of applications to return (0 = no-op), or error
	apps   map[sharedDomain.ID]int
	errs   map[sharedDomain.ID]bool
	called []sharedDomain.ID
}

func (f *fakeDrainer) ApplyAvailableCredit(_ context.Context, _, clientID, _ sharedDomain.ID, _ time.Time) ([]domain.CreditApplication, error) {
	f.called = append(f.called, clientID)
	if f.errs[clientID] {
		return nil, errors.New("drain boom")
	}
	n := f.apps[clientID]
	return make([]domain.CreditApplication, n), nil
}

type fakeClients struct {
	ids []sharedDomain.ID
	err error
}

func (f *fakeClients) ListActiveLeaseClientIDs(_ context.Context, _ sharedDomain.ID) ([]sharedDomain.ID, error) {
	return f.ids, f.err
}

func TestReconcile_BackfillThenDrain(t *testing.T) {
	c1, c2, c3 := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	bf := &fakeBackfiller{res: SweepResult{Issued: 7, Skipped: 20, Errored: 1}}
	dr := &fakeDrainer{
		apps: map[sharedDomain.ID]int{c1: 2, c2: 0}, // c1 drains 2, c2 no-op, c3 errors
		errs: map[sharedDomain.ID]bool{c3: true},
	}
	// c1 appears twice (two active leases) → must dedup.
	cl := &fakeClients{ids: []sharedDomain.ID{c1, c1, c2, c3}}

	svc := NewInvoiceScheduleReconciliationService(bf, dr, cl).
		WithClock(func() time.Time { return time.Date(2026, 10, 12, 9, 0, 0, 0, time.UTC) })

	rep, err := svc.Reconcile(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), ReconcileRange{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Backfill tallied.
	if rep.BackfillIssued != 7 || rep.BackfillSkipped != 20 || rep.BackfillErrored != 1 {
		t.Fatalf("backfill tally = %+v", rep)
	}
	// asOf is end of the current month (Oct 2026).
	if bf.asOf.Month() != time.October || bf.asOf.Day() != 31 {
		t.Fatalf("asOf = %v, want end of Oct 2026", bf.asOf)
	}
	// Dedup: c1 called once, not twice.
	if len(dr.called) != 3 { // c1, c2, c3 (deduped)
		t.Fatalf("drainer called %d times, want 3 (deduped): %v", len(dr.called), dr.called)
	}
	if rep.ClientsConsidered != 3 {
		t.Fatalf("ClientsConsidered = %d, want 3", rep.ClientsConsidered)
	}
	if rep.ClientsDrained != 1 { // only c1 had applications
		t.Fatalf("ClientsDrained = %d, want 1", rep.ClientsDrained)
	}
	if rep.CreditApplications != 2 {
		t.Fatalf("CreditApplications = %d, want 2", rep.CreditApplications)
	}
	if rep.DrainErrored != 1 { // c3
		t.Fatalf("DrainErrored = %d, want 1", rep.DrainErrored)
	}
}

func TestReconcile_BackfillError_Aborts(t *testing.T) {
	bf := &fakeBackfiller{err: errors.New("plan failed")}
	dr := &fakeDrainer{}
	cl := &fakeClients{}
	svc := NewInvoiceScheduleReconciliationService(bf, dr, cl)
	_, err := svc.Reconcile(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), ReconcileRange{})
	if err == nil {
		t.Fatal("expected backfill error to propagate")
	}
	if len(dr.called) != 0 {
		t.Fatalf("drain must not run after backfill failure; called=%v", dr.called)
	}
}

func ym(y int, m time.Month) time.Time { return time.Date(y, m, 1, 0, 0, 0, 0, time.UTC) }

func novemberClock() time.Time { return time.Date(2026, 11, 16, 4, 0, 0, 0, time.UTC) }

func TestReconcile_RangeFillsTheImportGapsAndGoLive(t *testing.T) {
	bf := &fakeBackfiller{}
	svc := NewInvoiceScheduleReconciliationService(bf, &fakeDrainer{}, &fakeClients{}).WithClock(novemberClock)

	rep, err := svc.Reconcile(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(),
		ReconcileRange{From: ym(2026, 1), To: ym(2026, 8), BillingStarts: time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := GenerationFill{Mode: GenerationFillRange, From: ym(2026, 1), To: ym(2026, 8), BillingStarts: ym(2026, 12)}
	if bf.fill != want {
		t.Fatalf("fill = %+v, want %+v", bf.fill, want)
	}
	if rep.From != "2026-01" || rep.To != "2026-08" || rep.BillingStarts != "2026-12" {
		t.Fatalf("report range = %s..%s, billing %s", rep.From, rep.To, rep.BillingStarts)
	}
}

func TestReconcile_RangeDefaults_ToCurrentMonthAndHold(t *testing.T) {
	bf := &fakeBackfiller{}
	svc := NewInvoiceScheduleReconciliationService(bf, &fakeDrainer{}, &fakeClients{}).WithClock(novemberClock)

	if _, err := svc.Reconcile(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), ReconcileRange{From: ym(2026, 1)}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bf.fill.To.Equal(ym(2026, 11)) || !bf.fill.BillingStarts.IsZero() || !bf.fill.Hold {
		t.Fatalf("fill = %+v; want to 2026-11 and a hold", bf.fill)
	}
}

// Without a go-live month nothing is billed after To: the run holds the
// agency (recorded in its report, read by the daily run) so an import can be
// validated against its files.
func TestReconcile_WithoutBillingStarts_HoldsTheAgency(t *testing.T) {
	bf := &fakeBackfiller{}
	svc := NewInvoiceScheduleReconciliationService(bf, &fakeDrainer{}, &fakeClients{}).WithClock(novemberClock)

	rep, err := svc.Reconcile(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), ReconcileRange{From: ym(2026, 1), To: ym(2026, 9)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := GenerationFill{Mode: GenerationFillRange, From: ym(2026, 1), To: ym(2026, 9), Hold: true}
	if bf.fill != want {
		t.Fatalf("fill = %+v, want %+v", bf.fill, want)
	}
	if !rep.BillingHold || rep.BillingStarts != "" || rep.To != "2026-09" {
		t.Fatalf("report = %+v; want a hold after 2026-09", rep)
	}
}

// A go-live later than next month is accepted: the daily run issues it when it
// comes due, and bills nothing before it.
func TestReconcile_LaterGoLive_IsAccepted(t *testing.T) {
	bf := &fakeBackfiller{}
	svc := NewInvoiceScheduleReconciliationService(bf, &fakeDrainer{}, &fakeClients{}).WithClock(novemberClock)

	rep, err := svc.Reconcile(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), ReconcileRange{To: ym(2026, 9), BillingStarts: ym(2027, 1)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bf.fill.Hold || !bf.fill.BillingStarts.Equal(ym(2027, 1)) || rep.BillingStarts != "2027-01" || rep.BillingHold {
		t.Fatalf("fill = %+v, report = %+v; want a go-live of 2027-01", bf.fill, rep)
	}
}

func TestReconcile_NoRange_FillsEveryMissingPeriod(t *testing.T) {
	bf := &fakeBackfiller{}
	svc := NewInvoiceScheduleReconciliationService(bf, &fakeDrainer{}, &fakeClients{})

	if _, err := svc.Reconcile(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), ReconcileRange{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bf.fill != (GenerationFill{Mode: GenerationFillAll}) {
		t.Fatalf("fill = %+v, want fill-all", bf.fill)
	}
}

func TestReconcile_InvalidRange_FailsBeforeTheBackfill(t *testing.T) {
	for name, rng := range map[string]ReconcileRange{
		"billing start not after to": {To: ym(2026, 8), BillingStarts: ym(2026, 8)},
		"from after to":              {From: ym(2026, 9), To: ym(2026, 8)},
	} {
		bf := &fakeBackfiller{}
		svc := NewInvoiceScheduleReconciliationService(bf, &fakeDrainer{}, &fakeClients{}).WithClock(novemberClock)

		if _, err := svc.Reconcile(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), rng); err == nil || !bf.asOf.IsZero() {
			t.Fatalf("%s: err = %v, backfill ran = %v; want an error and no backfill", name, err, !bf.asOf.IsZero())
		}
	}
}
