package domain_test

import (
	"strings"
	"testing"
	"time"

	"maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// activatableLease returns a freshly-signed lease whose date window covers
// "now" — i.e. all of the activation gate's invariants are satisfied except
// the ones each test deliberately violates.
func activatableLease() *domain.Lease {
	signed := time.Now().Add(-24 * time.Hour)
	l := &domain.Lease{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()),
		PropertyID:    sharedDomain.NewID(),
		Status:        domain.LeaseStatusPending,
		SignedDate:    &signed,
		StartDate:     time.Now().Add(-1 * time.Hour),
		EndDate:       time.Now().Add(30 * 24 * time.Hour),
	}
	return l
}

// TestLease_Activate_HappyPath — a properly-signed, in-window pending lease
// transitions to active and MoveInDate is auto-populated.
func TestLease_Activate_HappyPath(t *testing.T) {
	l := activatableLease()
	by := sharedDomain.NewID()

	if err := l.Activate(by); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if l.Status != domain.LeaseStatusActive {
		t.Errorf("Status = %s, want active", l.Status)
	}
	if l.MoveInDate == nil {
		t.Error("MoveInDate not auto-populated on activation")
	}
}

// TestLease_Activate_UnsignedLease_Rejects — without a SignedDate the
// activation must error out so the gate isn't bypassed.
func TestLease_Activate_UnsignedLease_Rejects(t *testing.T) {
	l := activatableLease()
	l.SignedDate = nil

	err := l.Activate(sharedDomain.NewID())
	if err == nil {
		t.Fatal("expected error for unsigned lease, got nil")
	}
	if !strings.Contains(err.Error(), "must be signed") {
		t.Errorf("error = %q, want it to mention signing requirement", err.Error())
	}
}

// TestLease_Activate_GrandfatheredUnsigned_Allows — F5 short-circuit.
// Legacy/imported leases (ImportGrandfatheredAt set) skip the signed-date
// check because legacy data typically has no digital signed contract.
func TestLease_Activate_GrandfatheredUnsigned_Allows(t *testing.T) {
	l := activatableLease()
	l.SignedDate = nil
	now := time.Now()
	l.ImportGrandfatheredAt = &now

	if err := l.Activate(sharedDomain.NewID()); err != nil {
		t.Fatalf("grandfathered unsigned lease should activate: %v", err)
	}
	if l.Status != domain.LeaseStatusActive {
		t.Errorf("Status = %s, want active", l.Status)
	}
}

// TestLease_Activate_GrandfatheredBeforeStartDate_StillRejects — the
// date-window check must apply even for grandfathered leases. F5's
// short-circuit covers signed_at + first-payment only; "is the lease
// currently within its valid period" is orthogonal to provenance.
func TestLease_Activate_GrandfatheredBeforeStartDate_StillRejects(t *testing.T) {
	l := activatableLease()
	now := time.Now()
	l.ImportGrandfatheredAt = &now
	l.StartDate = now.Add(72 * time.Hour) // tomorrow + change

	err := l.Activate(sharedDomain.NewID())
	if err == nil {
		t.Fatal("expected date-window rejection even for grandfathered lease")
	}
	if !strings.Contains(err.Error(), "before start date") {
		t.Errorf("error = %q, want date-window failure", err.Error())
	}
}

// TestLease_Activate_GrandfatheredExpired_StillRejects — same rationale
// as the start-date case, opposite end of the window.
func TestLease_Activate_GrandfatheredExpired_StillRejects(t *testing.T) {
	l := activatableLease()
	now := time.Now()
	l.ImportGrandfatheredAt = &now
	l.EndDate = now.Add(-24 * time.Hour) // ended yesterday

	err := l.Activate(sharedDomain.NewID())
	if err == nil {
		t.Fatal("expected date-window rejection for expired grandfathered lease")
	}
	if !strings.Contains(err.Error(), "expired") {
		t.Errorf("error = %q, want expired failure", err.Error())
	}
}

// TestLease_Activate_WrongStatus_Rejects — only pending leases activate.
func TestLease_Activate_WrongStatus_Rejects(t *testing.T) {
	l := activatableLease()
	l.Status = domain.LeaseStatusTerminated

	err := l.Activate(sharedDomain.NewID())
	if err == nil {
		t.Fatal("expected transition error from terminated → active")
	}
}
