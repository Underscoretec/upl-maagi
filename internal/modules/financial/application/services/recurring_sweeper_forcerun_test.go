package services

import (
	"context"
	"testing"
	"time"

	domain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// RunForTenant is the admin force-run: one tenant, as-of a chosen date, optional
// single-renter filter, NOT flag-gated.

func TestRecurringSweeper_RunForTenant_AllRenters_NotFlagGated(t *testing.T) {
	tid := sharedDomain.NewID()
	planner := fakePlanner{byTenant: map[string][]PlannedRecurringLease{
		tid.String(): {onePlan(1, period(2026, time.October)), onePlan(1, period(2026, time.October))},
	}}
	issuer := &fakeIssuer{fn: func(GenerateRecurringInvoiceInput) (*domain.Invoice, error) {
		return &domain.Invoice{}, nil
	}}
	rls, sys := &passRLS{}, &passSys{}

	// enabledFalse proves the force-run ignores the scheduled-sweep flag gate.
	s := NewRecurringSweeper(fakeTenantLister{}, planner, issuer, rls, sys, enabledFalse)
	res, err := s.RunForTenant(context.Background(), tid, time.Date(2026, time.October, 31, 23, 59, 0, 0, time.UTC), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Issued != 2 || res.Errored != 0 {
		t.Fatalf("want Issued=2, got %+v", res)
	}
	if res.TenantsSwept != 1 {
		t.Errorf("want TenantsSwept=1, got %d", res.TenantsSwept)
	}
	if sys.calls != 0 {
		t.Errorf("RunForTenant is single-tenant; no system enumeration expected, got %d", sys.calls)
	}
}

func TestRecurringSweeper_RunForTenant_SingleRenterFilter(t *testing.T) {
	tid := sharedDomain.NewID()
	target := sharedDomain.NewID()

	planTarget := onePlan(1, period(2026, time.October))
	planTarget.ClientID = target
	planOther := onePlan(1, period(2026, time.October)) // a different renter

	planner := fakePlanner{byTenant: map[string][]PlannedRecurringLease{
		tid.String(): {planTarget, planOther},
	}}
	issuer := &fakeIssuer{fn: func(in GenerateRecurringInvoiceInput) (*domain.Invoice, error) {
		if in.ClientID != target {
			t.Errorf("generated for a non-target renter %s", in.ClientID)
		}
		return &domain.Invoice{}, nil
	}}
	rls, sys := &passRLS{}, &passSys{}

	s := NewRecurringSweeper(fakeTenantLister{}, planner, issuer, rls, sys, enabledTrue)
	res, err := s.RunForTenant(context.Background(), tid, time.Now().UTC(), &target)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Issued != 1 {
		t.Fatalf("want exactly the target renter's invoice issued (1), got %+v", res)
	}
	if issuer.calls != 1 {
		t.Errorf("issuer must run once (target renter only), got %d", issuer.calls)
	}
}

func TestRecurringSweeper_RunForTenant_IdempotentSkipCounted(t *testing.T) {
	tid := sharedDomain.NewID()
	planner := fakePlanner{byTenant: map[string][]PlannedRecurringLease{
		tid.String(): {onePlan(1, period(2026, time.October))},
	}}
	// nil invoice + nil error = idempotent skip (already issued).
	issuer := &fakeIssuer{fn: func(GenerateRecurringInvoiceInput) (*domain.Invoice, error) {
		return nil, nil
	}}
	rls, sys := &passRLS{}, &passSys{}

	s := NewRecurringSweeper(fakeTenantLister{}, planner, issuer, rls, sys, enabledTrue)
	res, err := s.RunForTenant(context.Background(), tid, time.Now().UTC(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Issued != 0 || res.Skipped != 1 {
		t.Fatalf("re-run must be idempotent: want Skipped=1 Issued=0, got %+v", res)
	}
}
