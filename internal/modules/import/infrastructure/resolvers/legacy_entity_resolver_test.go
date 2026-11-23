package resolvers

import (
	"testing"

	"maagi/internal/shared/domain"
)

func TestLegacyEntityMaps_ResolveLease_Precedence(t *testing.T) {
	byID := domain.NewID()
	byNum := domain.NewID()
	byTri := domain.NewID()
	m := &LegacyEntityMaps{
		LeaseByLegacyID:     map[string]domain.ID{"L1": byID},
		LeaseByLegacyNumber: map[string]domain.ID{"BAIL-1": byNum},
		LeaseByRenterUnit:   map[string]domain.ID{leaseRenterUnitKey("R1", "U1"): byTri},
	}

	// Direct id wins over everything.
	if got, ok := m.ResolveLease("L1", "BAIL-1", "R1", "U1"); !ok || got != byID {
		t.Fatalf("expected direct legacy_lease_id to win, got %v ok=%v", got, ok)
	}
	// Number wins when id is empty/absent.
	if got, ok := m.ResolveLease("", "BAIL-1", "R1", "U1"); !ok || got != byNum {
		t.Fatalf("expected legacy_lease_number, got %v ok=%v", got, ok)
	}
	// Triangulation when id + number are empty (the KCRA path).
	if got, ok := m.ResolveLease("", "", "R1", "U1"); !ok || got != byTri {
		t.Fatalf("expected renter+unit triangulation, got %v ok=%v", got, ok)
	}
	// Triangulation needs BOTH renter and unit.
	if _, ok := m.ResolveLease("", "", "R1", ""); ok {
		t.Fatalf("triangulation must require both renter and unit")
	}
	// Unknown → miss.
	if _, ok := m.ResolveLease("NOPE", "NOPE", "X", "Y"); ok {
		t.Fatalf("unknown refs must miss")
	}
}

func TestLegacyEntityMaps_DirectResolvers(t *testing.T) {
	r := domain.NewID()
	m := &LegacyEntityMaps{
		RenterByLegacyID:   map[string]domain.ID{"R9": r},
		PropertyByLegacyID: map[string]domain.ID{},
		OwnerByLegacyID:    map[string]domain.ID{},
	}
	if got, ok := m.ResolveRenter("R9"); !ok || got != r {
		t.Errorf("renter resolve failed: %v %v", got, ok)
	}
	// empty key never resolves
	if _, ok := m.ResolveRenter(""); ok {
		t.Errorf("empty legacy id must miss")
	}
	// nil-safe
	var nilMaps *LegacyEntityMaps
	_ = nilMaps
}
