package resolvers

import (
	"context"
	"testing"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeChargeL1 struct{ out customizations.ChargeSchedule }

func (f fakeChargeL1) GetChargeScheduleForTenant(context.Context, sharedDomain.ID) (customizations.ChargeSchedule, error) {
	return f.out, nil
}

type fakeChargeL2 struct{ out customizations.ChargeSchedule }

func (f fakeChargeL2) GetChargeScheduleOverride(context.Context, sharedDomain.ID) (customizations.ChargeSchedule, error) {
	return f.out, nil
}

func item(code string, amt int64) customizations.ChargeScheduleItem {
	return customizations.ChargeScheduleItem{Code: code, Label: code, DefaultAmount: sharedDomain.Money{Amount: amt, Currency: "XOF"}}
}

func codes(s customizations.ChargeSchedule) []string {
	out := make([]string, 0, len(s))
	for _, i := range s {
		out = append(out, i.Code)
	}
	return out
}

func TestChargeScheduleResolver_L2AddsAndOverridesByCode(t *testing.T) {
	l1 := customizations.ChargeSchedule{item("key_replacement", 25000), item("cleaning_standard", 50000)}
	// L2 overrides cleaning_standard's amount and ADDS a new badge code.
	l2 := customizations.ChargeSchedule{item("cleaning_standard", 60000), item("badge_replacement", 15000)}
	r := NewChargeScheduleResolver(fakeChargeL2{out: l2}, fakeChargeL1{out: l1})

	got, err := r.Resolve(context.Background(), sharedDomain.NewID())
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	// key_replacement (L1) kept, cleaning_standard overridden, badge appended.
	want := []string{"key_replacement", "cleaning_standard", "badge_replacement"}
	if len(got) != len(want) {
		t.Fatalf("expected %v, got %v", want, codes(got))
	}
	for i := range want {
		if got[i].Code != want[i] {
			t.Fatalf("order mismatch: expected %v, got %v", want, codes(got))
		}
	}
	for _, it := range got {
		if it.Code == "cleaning_standard" && it.DefaultAmount.Amount != 60000 {
			t.Fatalf("L2 should override cleaning_standard amount to 60000, got %d", it.DefaultAmount.Amount)
		}
	}
}

func TestChargeScheduleResolver_EmptyWhenNoLayers(t *testing.T) {
	r := NewChargeScheduleResolver(fakeChargeL2{}, fakeChargeL1{})
	got, err := r.Resolve(context.Background(), sharedDomain.NewID())
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty schedule, got %v", codes(got))
	}
}
