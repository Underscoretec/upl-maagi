package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Fakes ───────────────────────────────────────────────────────────────────

type fakeTenantLister struct {
	ids []sharedDomain.ID
	err error
}

func (f fakeTenantLister) ListActiveTenantIDs(context.Context) ([]sharedDomain.ID, error) {
	return f.ids, f.err
}

type fakePlanner struct {
	byTenant map[string][]PlannedRecurringLease
	err      error
}

func (f fakePlanner) PlanForTenant(_ context.Context, tenantID sharedDomain.ID, _ time.Time, _ GenerationFill) ([]PlannedRecurringLease, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.byTenant[tenantID.String()], nil
}

type fakeIssuer struct {
	calls int
	fn    func(in GenerateRecurringInvoiceInput) (*domain.Invoice, error)
	pgx   bool // when true, the sweeper skips its GORM RLS wrapper
}

// UsesPgxWritePath satisfies RecurringInvoiceIssuer; false keeps these tests on
// the GORM-wrapped path (unchanged behaviour).
func (f *fakeIssuer) UsesPgxWritePath() bool { return f.pgx }

func (f *fakeIssuer) Generate(_ context.Context, in GenerateRecurringInvoiceInput) (*domain.Invoice, error) {
	f.calls++
	return f.fn(in)
}

type passRLS struct{ tenantCalls int }

func (p *passRLS) RunInTenant(ctx context.Context, _ sharedDomain.ID, fn func(context.Context) error) error {
	p.tenantCalls++
	return fn(ctx)
}

type passSys struct{ calls int }

func (p *passSys) RunInSystem(ctx context.Context, fn func(context.Context) error) error {
	p.calls++
	return fn(ctx)
}

func enabledTrue() bool  { return true }
func enabledFalse() bool { return false }

func onePlan(months int, periods ...DueRecurringPeriod) PlannedRecurringLease {
	return PlannedRecurringLease{
		LeaseID:        sharedDomain.NewID(),
		ClientID:       sharedDomain.NewID(),
		ClientName:     "Jean",
		Currency:       "XOF",
		MonthlyRent:    sharedDomain.NewMoneyFromMinorUnits(150_000, "XOF"),
		MonthsInPeriod: months,
		By:             sharedDomain.NewID(),
		DuePeriods:     periods,
	}
}

func period(y int, m time.Month) DueRecurringPeriod {
	start := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
	return DueRecurringPeriod{PeriodStart: start, PeriodEnd: start.AddDate(0, 1, -1), DueDate: start}
}

// ─── Tests ───────────────────────────────────────────────────────────────────

func TestRecurringSweeper_IssuesEachDuePeriod(t *testing.T) {
	tid := sharedDomain.NewID()
	planner := fakePlanner{byTenant: map[string][]PlannedRecurringLease{
		tid.String(): {onePlan(1, period(2026, time.October), period(2026, time.November))},
	}}
	issuer := &fakeIssuer{fn: func(GenerateRecurringInvoiceInput) (*domain.Invoice, error) {
		return &domain.Invoice{}, nil
	}}
	rls, sys := &passRLS{}, &passSys{}

	s := NewRecurringSweeper(fakeTenantLister{ids: []sharedDomain.ID{tid}}, planner, issuer, rls, sys, enabledTrue)
	res, err := s.Sweep(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Issued != 2 || res.Skipped != 0 || res.Errored != 0 {
		t.Fatalf("want Issued=2, got %+v", res)
	}
	if issuer.calls != 2 {
		t.Errorf("issuer should be called once per due period, got %d", issuer.calls)
	}
	if sys.calls != 1 {
		t.Errorf("tenant enumeration must run in exactly one system context, got %d", sys.calls)
	}
	// One read/plan context per tenant + one write context per lease (so each
	// lease's backfill commits independently). One tenant, one lease → 2.
	if rls.tenantCalls != 2 {
		t.Errorf("want 1 plan context + 1 per-lease context = 2 RLS contexts, got %d", rls.tenantCalls)
	}
}

func TestRecurringSweeper_FlagOff_IsNoOp(t *testing.T) {
	issuer := &fakeIssuer{fn: func(GenerateRecurringInvoiceInput) (*domain.Invoice, error) {
		t.Fatal("issuer must not be called when the flag is off")
		return nil, nil
	}}
	rls, sys := &passRLS{}, &passSys{}
	s := NewRecurringSweeper(fakeTenantLister{ids: []sharedDomain.ID{sharedDomain.NewID()}},
		fakePlanner{}, issuer, rls, sys, enabledFalse)

	res, err := s.Sweep(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res != (SweepResult{}) {
		t.Fatalf("flag off must be a pure no-op, got %+v", res)
	}
	if sys.calls != 0 || rls.tenantCalls != 0 {
		t.Errorf("flag off must not touch the DB (sys=%d rls=%d)", sys.calls, rls.tenantCalls)
	}
}

func TestRecurringSweeper_IdempotentSkipCounted(t *testing.T) {
	tid := sharedDomain.NewID()
	planner := fakePlanner{byTenant: map[string][]PlannedRecurringLease{
		tid.String(): {onePlan(1, period(2026, time.October))},
	}}
	// Generator reports the idempotent skip as (nil, nil).
	issuer := &fakeIssuer{fn: func(GenerateRecurringInvoiceInput) (*domain.Invoice, error) {
		return nil, nil
	}}
	s := NewRecurringSweeper(fakeTenantLister{ids: []sharedDomain.ID{tid}}, planner, issuer, &passRLS{}, &passSys{}, enabledTrue)

	res, _ := s.Sweep(context.Background())
	if res.Skipped != 1 || res.Issued != 0 {
		t.Fatalf("want Skipped=1, got %+v", res)
	}
}

func TestRecurringSweeper_PerLeaseErrorIsolatedAndCounted(t *testing.T) {
	tid := sharedDomain.NewID()
	planner := fakePlanner{byTenant: map[string][]PlannedRecurringLease{
		tid.String(): {onePlan(1, period(2026, time.October), period(2026, time.November), period(2026, time.December))},
	}}
	// Fail the middle period; the others must still be issued.
	calls := 0
	issuer := &fakeIssuer{fn: func(GenerateRecurringInvoiceInput) (*domain.Invoice, error) {
		calls++
		if calls == 2 {
			return nil, errors.New("boom")
		}
		return &domain.Invoice{}, nil
	}}
	s := NewRecurringSweeper(fakeTenantLister{ids: []sharedDomain.ID{tid}}, planner, issuer, &passRLS{}, &passSys{}, enabledTrue)

	res, err := s.Sweep(context.Background())
	if err != nil {
		t.Fatalf("a per-lease error must not fail the whole sweep: %v", err)
	}
	if res.Issued != 2 || res.Errored != 1 {
		t.Fatalf("want Issued=2, Errored=1, got %+v", res)
	}
}

func TestRecurringSweeper_CommitsPerLease(t *testing.T) {
	tid := sharedDomain.NewID()
	// Two leases, one due period each.
	planner := fakePlanner{byTenant: map[string][]PlannedRecurringLease{
		tid.String(): {
			onePlan(1, period(2026, time.October)),
			onePlan(1, period(2026, time.November)),
		},
	}}
	issuer := &fakeIssuer{fn: func(GenerateRecurringInvoiceInput) (*domain.Invoice, error) {
		return &domain.Invoice{}, nil
	}}
	rls := &passRLS{}
	s := NewRecurringSweeper(fakeTenantLister{ids: []sharedDomain.ID{tid}}, planner, issuer, rls, &passSys{}, enabledTrue)

	res, err := s.Sweep(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Issued != 2 {
		t.Fatalf("want Issued=2 (one per lease), got %+v", res)
	}
	// A tenant's backlog must NOT be one transaction: 1 plan context + 1 per lease.
	if rls.tenantCalls != 3 {
		t.Errorf("want 1 plan context + 2 per-lease contexts = 3, got %d", rls.tenantCalls)
	}
}

func TestRecurringSweeper_TenantEnumerationErrorIsFatal(t *testing.T) {
	s := NewRecurringSweeper(fakeTenantLister{err: errors.New("db down")},
		fakePlanner{}, &fakeIssuer{fn: func(GenerateRecurringInvoiceInput) (*domain.Invoice, error) { return nil, nil }},
		&passRLS{}, &passSys{}, enabledTrue)

	if _, err := s.Sweep(context.Background()); err == nil {
		t.Fatal("tenant enumeration failure must surface as a fatal sweep error")
	}
}

type fixedGoLive struct{ gl GoLive }

func (f fixedGoLive) GoLiveForTenant(context.Context, sharedDomain.ID) (GoLive, error) {
	return f.gl, nil
}

func TestForwardFill_UsesTheAgencysGoLiveAsAFloor(t *testing.T) {
	s := &RecurringSweeper{}
	if got := s.forwardFill(context.Background(), sharedDomain.NewID()); !got.BillingStarts.IsZero() {
		t.Errorf("no reader: want no floor, got %v", got.BillingStarts)
	}

	dec := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	s.SetGoLiveReader(fixedGoLive{GoLive{Month: dec}})
	if got := s.forwardFill(context.Background(), sharedDomain.NewID()); got.Mode != GenerationFillForward || !got.BillingStarts.Equal(dec) {
		t.Errorf("want forward fill floored at %v, got %+v", dec, got)
	}

	s.SetGoLiveReader(fixedGoLive{})
	if got := s.forwardFill(context.Background(), sharedDomain.NewID()); !got.BillingStarts.IsZero() || got.Hold {
		t.Errorf("no go-live recorded: want no floor, got %+v", got)
	}

	s.SetGoLiveReader(fixedGoLive{GoLive{Hold: true}})
	if got := s.forwardFill(context.Background(), sharedDomain.NewID()); !got.Hold {
		t.Errorf("an agency on hold: want a held forward fill, got %+v", got)
	}
}
