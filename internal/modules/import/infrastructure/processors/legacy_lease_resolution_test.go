package processors

import (
	"context"
	"testing"

	"maagi/internal/modules/import/infrastructure/resolvers"
	"maagi/internal/shared/domain"
)

// The shared legacyLeaseResolution.effectiveLeaseIdentifier is the single resolution point for the
// three invoice-client importers (invoice, renter_payment_invoice, renter_opening_balance), so its
// behaviour is covered once here.

func TestEffectiveLeaseIdentifier_ExplicitLeaseIDWins(t *testing.T) {
	l := &legacyLeaseResolution{maps: &resolvers.LegacyEntityMaps{}} // empty maps — would not resolve
	got, err := l.effectiveLeaseIdentifier(map[string]string{
		"lease_id":         "BAIL-123",
		"legacy_renter_id": "9", "legacy_unit_id": "9", // present but ignored
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "BAIL-123" {
		t.Errorf("expected explicit lease_id to win, got %q", got)
	}
}

func TestEffectiveLeaseIdentifier_NilMapsReturnsLeaseID(t *testing.T) {
	l := &legacyLeaseResolution{} // no resolver wired → maps nil
	got, err := l.effectiveLeaseIdentifier(map[string]string{"lease_id": "", "legacy_renter_id": "1", "legacy_unit_id": "2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("expected blank lease_id passthrough when no maps, got %q", got)
	}
}

func TestEffectiveLeaseIdentifier_TriangulationResolves(t *testing.T) {
	leaseID := domain.NewID()
	l := &legacyLeaseResolution{maps: &resolvers.LegacyEntityMaps{
		LeaseByRenterUnit: map[string]domain.ID{"133\x1f30": leaseID},
	}}
	got, err := l.effectiveLeaseIdentifier(map[string]string{"legacy_renter_id": "133", "legacy_unit_id": "30"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != leaseID.String() {
		t.Errorf("expected triangulated lease %s, got %q", leaseID, got)
	}
}

func TestEffectiveLeaseIdentifier_DirectLegacyLeaseID(t *testing.T) {
	leaseID := domain.NewID()
	l := &legacyLeaseResolution{maps: &resolvers.LegacyEntityMaps{
		LeaseByLegacyID: map[string]domain.ID{"L-900": leaseID},
	}}
	got, err := l.effectiveLeaseIdentifier(map[string]string{"legacy_lease_id": "L-900"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != leaseID.String() {
		t.Errorf("expected legacy lease %s, got %q", leaseID, got)
	}
}

func TestEffectiveLeaseIdentifier_PresentButUnresolvedErrors(t *testing.T) {
	l := &legacyLeaseResolution{maps: &resolvers.LegacyEntityMaps{LeaseByRenterUnit: map[string]domain.ID{}}}
	if _, err := l.effectiveLeaseIdentifier(map[string]string{"legacy_renter_id": "999", "legacy_unit_id": "888"}); err == nil {
		t.Fatal("expected error for present-but-unresolved legacy ids, got nil")
	}
}

func TestEffectiveLeaseIdentifier_NoLegacyRefsReturnsBlank(t *testing.T) {
	// Maps prefetched but the row carries no legacy refs → blank lease_id returned so the caller's
	// renter_code path runs unchanged (not an error).
	l := &legacyLeaseResolution{maps: &resolvers.LegacyEntityMaps{}}
	got, err := l.effectiveLeaseIdentifier(map[string]string{"renter_code": "RNT-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("expected blank lease_id, got %q", got)
	}
}

// A lone legacy_renter_id (no unit) is NOT a triangulation ref → no error, blank passthrough.
func TestEffectiveLeaseIdentifier_PartialTriangulationRefIsNotAnError(t *testing.T) {
	l := &legacyLeaseResolution{maps: &resolvers.LegacyEntityMaps{}}
	got, err := l.effectiveLeaseIdentifier(map[string]string{"legacy_renter_id": "133"}) // no legacy_unit_id
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("expected blank passthrough for partial ref, got %q", got)
	}
}

// ---------------------------------------------------------------------------
// hasLegacyLeaseRef + ValidateRecord must accept legacy-id-only rows (regression:
// the live no-bundle re-import rejected every invoice-client row at ValidateRecord
// because lease_id/renter_code were blank — the legacy ids are resolved later).
// ---------------------------------------------------------------------------

func TestHasLegacyLeaseRef(t *testing.T) {
	cases := []struct {
		name string
		rec  map[string]string
		want bool
	}{
		{"direct legacy_lease_id", map[string]string{"legacy_lease_id": "L1"}, true},
		{"legacy_lease_number", map[string]string{"legacy_lease_number": "BAIL-1"}, true},
		{"renter+unit triangulation", map[string]string{"legacy_renter_id": "133", "legacy_unit_id": "30"}, true},
		{"renter only (partial)", map[string]string{"legacy_renter_id": "133"}, false},
		{"unit only (partial)", map[string]string{"legacy_unit_id": "30"}, false},
		{"none", map[string]string{"renter_code": "R1"}, false},
	}
	for _, c := range cases {
		if got := hasLegacyLeaseRef(c.rec); got != c.want {
			t.Errorf("%s: hasLegacyLeaseRef=%v want %v", c.name, got, c.want)
		}
	}
}

func TestRenterPaymentInvoice_ValidateAcceptsLegacyOnlyRow(t *testing.T) {
	p := NewRenterPaymentInvoiceImportProcessor(nil, nil, nil)
	rec := map[string]string{"legacy_renter_id": "133", "legacy_unit_id": "30", "amount_paid": "1000"}
	if errs := p.ValidateRecord(context.Background(), rec); len(errs) != 0 {
		t.Errorf("expected legacy-only row to validate, got %v", errs)
	}
	// And a row with NO lease ref at all is still rejected.
	if errs := p.ValidateRecord(context.Background(), map[string]string{"amount_paid": "1000"}); len(errs) == 0 {
		t.Error("expected rejection when no lease_id/renter_code/legacy ids present")
	}
}

func TestInvoice_ValidateAcceptsLegacyOnlyRow(t *testing.T) {
	p := NewInvoiceImportProcessor(nil, nil)
	rec := map[string]string{
		"legacy_invoice_id": "FAC-1", "legacy_renter_id": "133", "legacy_unit_id": "30",
		"currency": "XOF", "total_amount": "1000", "issue_date": "2025-01-01",
	}
	for _, e := range p.ValidateRecord(context.Background(), rec) {
		if e.Column == "lease_id" {
			t.Errorf("legacy-only invoice row rejected for lease_id: %v", e)
		}
	}
}

func TestRenterOpeningBalance_ValidateAcceptsLegacyOnlyRow(t *testing.T) {
	p := NewRenterOpeningBalanceImportProcessor(nil, nil, nil)
	rec := map[string]string{
		"legacy_renter_id": "133", "legacy_unit_id": "30",
		"balance": "-150000", "as_of_date": "2025-12-31",
	}
	for _, e := range p.ValidateRecord(context.Background(), rec) {
		if e.Column == "renter_code" {
			t.Errorf("legacy-only opening-balance row rejected for renter_code: %v", e)
		}
	}
}
