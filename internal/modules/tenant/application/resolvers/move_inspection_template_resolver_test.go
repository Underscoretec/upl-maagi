package resolvers

import (
	"context"
	"errors"
	"testing"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Fakes ───────────────────────────────────────────────────────────────────

type fakeMoveTplL2 struct {
	out customizations.MoveInspectionTemplate
	err error
}

func (f fakeMoveTplL2) GetMoveInspectionTemplateOverride(_ context.Context, _ sharedDomain.ID) (customizations.MoveInspectionTemplate, error) {
	return f.out, f.err
}

type fakeMoveTplL1 struct {
	out customizations.MoveInspectionTemplate
	err error
}

func (f fakeMoveTplL1) GetMoveInspectionTemplateForTenant(_ context.Context, _ sharedDomain.ID) (customizations.MoveInspectionTemplate, error) {
	return f.out, f.err
}

func meters(codes ...string) []customizations.InspectionMeter {
	out := make([]customizations.InspectionMeter, 0, len(codes))
	for _, c := range codes {
		out = append(out, customizations.InspectionMeter{Code: c})
	}
	return out
}

func meterCodes(t customizations.MoveInspectionTemplate) []string {
	out := make([]string, 0, len(t.Meters))
	for _, m := range t.Meters {
		out = append(out, m.Code)
	}
	return out
}

func eq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ─── Resolve: L0 floor ───────────────────────────────────────────────────────

func TestMoveInspectionTemplateResolver_L0DefaultWhenNoOverrides(t *testing.T) {
	r := NewMoveInspectionTemplateResolver(fakeMoveTplL2{}, fakeMoveTplL1{})
	got, err := r.Resolve(context.Background(), sharedDomain.NewID(), false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// L0 default meters are electricity/water/gas; scale is the 4-level set.
	if !eq(meterCodes(got), []string{"electricity", "water", "gas"}) {
		t.Fatalf("expected L0 default meters, got %v", meterCodes(got))
	}
	if len(got.Rooms) == 0 || len(got.ConditionScale) == 0 {
		t.Fatalf("L0 default must carry rooms and a condition scale")
	}
}

func TestMoveInspectionTemplateResolver_FurnishedCarriesToL0(t *testing.T) {
	r := NewMoveInspectionTemplateResolver(fakeMoveTplL2{}, fakeMoveTplL1{})
	furnished, _ := r.Resolve(context.Background(), sharedDomain.NewID(), true)
	if !furnished.Furnished {
		t.Fatalf("furnished flag must be carried onto the resolved template")
	}
	// Furnished kitchen gains an appliances item vs the unfurnished default.
	plain, _ := r.Resolve(context.Background(), sharedDomain.NewID(), false)
	count := func(tpl customizations.MoveInspectionTemplate) int {
		n := 0
		for _, room := range tpl.Rooms {
			n += len(room.Items)
		}
		return n
	}
	if count(furnished) <= count(plain) {
		t.Fatalf("furnished variant must add items (%d) over unfurnished (%d)", count(furnished), count(plain))
	}
}

// ─── Resolve: L1 replaces, L2 wins ───────────────────────────────────────────

func TestMoveInspectionTemplateResolver_L1ReplacesMetersSection(t *testing.T) {
	// L1 provides only meters → replaces meters, inherits L0 scale+rooms.
	l1 := customizations.MoveInspectionTemplate{Meters: meters("electricity", "water")}
	r := NewMoveInspectionTemplateResolver(fakeMoveTplL2{}, fakeMoveTplL1{out: l1})
	got, err := r.Resolve(context.Background(), sharedDomain.NewID(), false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !eq(meterCodes(got), []string{"electricity", "water"}) {
		t.Fatalf("L1 should replace the meters section, got %v", meterCodes(got))
	}
	if len(got.Rooms) == 0 || len(got.ConditionScale) == 0 {
		t.Fatalf("sections L1 did not provide must inherit L0 (rooms/scale missing)")
	}
}

func TestMoveInspectionTemplateResolver_L2OverridesL1(t *testing.T) {
	l1 := customizations.MoveInspectionTemplate{Meters: meters("electricity", "water")}
	l2 := customizations.MoveInspectionTemplate{Meters: meters("electricity")}
	r := NewMoveInspectionTemplateResolver(fakeMoveTplL2{out: l2}, fakeMoveTplL1{out: l1})
	got, _ := r.Resolve(context.Background(), sharedDomain.NewID(), false)
	if !eq(meterCodes(got), []string{"electricity"}) {
		t.Fatalf("L2 meters must win over L1, got %v", meterCodes(got))
	}
}

// ─── Resolve: error propagation ──────────────────────────────────────────────

func TestMoveInspectionTemplateResolver_LayerErrorPropagates(t *testing.T) {
	r := NewMoveInspectionTemplateResolver(fakeMoveTplL2{}, fakeMoveTplL1{err: errors.New("boom")})
	if _, err := r.Resolve(context.Background(), sharedDomain.NewID(), false); err == nil {
		t.Fatalf("expected the L1 reader error to propagate")
	}
}
