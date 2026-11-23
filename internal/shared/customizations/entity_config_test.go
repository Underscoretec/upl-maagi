package customizations

import (
	"context"
	"encoding/json"
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

func TestMergeOverrides_SetAndClear(t *testing.T) {
	base := map[string]json.RawMessage{
		"billing.payment_schedule.due_day":              json.RawMessage(`1`),
		"billing.first_payment.security_deposit_months": json.RawMessage(`2`),
	}
	writes := []ConfigKnobWrite{
		{Key: "billing.payment_schedule.due_day", Value: json.RawMessage(`5`)},        // overwrite
		{Key: "billing.first_payment.security_deposit_months", Value: json.RawMessage(`null`)}, // clear
		{Key: "billing.renewal.advance_rent_months", Value: json.RawMessage(`1`)},     // add
	}
	got := MergeOverrides(base, writes)

	if string(got["billing.payment_schedule.due_day"]) != "5" {
		t.Errorf("due_day = %s, want 5", got["billing.payment_schedule.due_day"])
	}
	if _, ok := got["billing.first_payment.security_deposit_months"]; ok {
		t.Errorf("security_deposit_months should be cleared by null")
	}
	if string(got["billing.renewal.advance_rent_months"]) != "1" {
		t.Errorf("advance_rent_months = %s, want 1", got["billing.renewal.advance_rent_months"])
	}
	// base must be untouched (pure)
	if string(base["billing.payment_schedule.due_day"]) != "1" {
		t.Errorf("MergeOverrides mutated base")
	}
}

func TestMergeOverrides_EmptyAndWhitespaceNullClear(t *testing.T) {
	base := map[string]json.RawMessage{"k": json.RawMessage(`"v"`)}
	got := MergeOverrides(base, []ConfigKnobWrite{
		{Key: "k", Value: json.RawMessage("  null ")}, // whitespace-padded null still clears
	})
	if _, ok := got["k"]; ok {
		t.Errorf("whitespace null should clear the key")
	}
}

func TestEntityOverrides_Get_Canonicalizes(t *testing.T) {
	o := EntityOverrides{Overrides: map[string]json.RawMessage{"billing.payment_schedule.due_day": json.RawMessage(`3`)}}
	if v, ok := o.Get("billing.payment_schedule.due_day"); !ok || string(v) != "3" {
		t.Errorf("Get = %s,%v", v, ok)
	}
	var empty EntityOverrides
	if _, ok := empty.Get("x"); ok {
		t.Errorf("empty overrides must miss")
	}
}

func TestKnownEntityKind(t *testing.T) {
	for _, k := range []string{EntityKindLease, EntityKindProperty, EntityKindOwner, EntityKindUnit} {
		if !KnownEntityKind(k) {
			t.Errorf("%q should be known", k)
		}
	}
	if KnownEntityKind("galaxy") {
		t.Errorf("unknown kind reported known")
	}
}

func TestEntityOwnership(t *testing.T) {
	r := NewEntityOwnership()
	ownerTenant := sharedDomain.NewID()
	r.Register(EntityKindLease, func(_ context.Context, tenantID, _ sharedDomain.ID) (bool, error) {
		return tenantID == ownerTenant, nil // "belongs" only to ownerTenant
	})

	exists, known, err := r.Exists(context.Background(), EntityKindLease, ownerTenant, sharedDomain.NewID())
	if err != nil || !known || !exists {
		t.Fatalf("owner tenant → exists: %v,%v,%v", exists, known, err)
	}
	exists, known, err = r.Exists(context.Background(), EntityKindLease, sharedDomain.NewID(), sharedDomain.NewID())
	if err != nil || !known || exists {
		t.Fatalf("other tenant → not exists: %v,%v,%v", exists, known, err)
	}

	// Unregistered kind → known=false (no check), not an error.
	_, known, err = r.Exists(context.Background(), EntityKindProperty, ownerTenant, sharedDomain.NewID())
	if err != nil || known {
		t.Fatalf("unregistered kind should be known=false, got known=%v err=%v", known, err)
	}

	if got := r.Registered(); len(got) != 1 || got[0] != EntityKindLease {
		t.Errorf("Registered = %v, want [lease]", got)
	}
}

func TestEntityOwnership_UnknownKindPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Errorf("Register with an unknown kind should panic")
		}
	}()
	NewEntityOwnership().Register("galaxy", nil)
}
