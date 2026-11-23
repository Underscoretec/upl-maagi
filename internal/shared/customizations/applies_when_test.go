package customizations

import (
	"encoding/json"
	"testing"
)

func strp(s string) *string { return &s }
func i64p(v int64) *int64   { return &v }

func TestPredicate_EmptyMatchesEverything(t *testing.T) {
	var p *Predicate // nil
	if !p.Matches(PredicateContext{LeaseType: "residential", MonthlyRent: 200_000}) {
		t.Error("nil predicate must match")
	}
	empty := &Predicate{}
	if !empty.IsEmpty() || !empty.Matches(PredicateContext{}) {
		t.Error("empty predicate must be empty + match")
	}
}

func TestPredicate_LeaseType(t *testing.T) {
	p := &Predicate{LeaseType: strp("commercial")}
	if !p.Matches(PredicateContext{LeaseType: "commercial"}) {
		t.Error("commercial should match")
	}
	if p.Matches(PredicateContext{LeaseType: "residential"}) {
		t.Error("residential should not match a commercial predicate")
	}
}

func TestPredicate_RentBands(t *testing.T) {
	// CIV residential split at 500,000.
	below := &Predicate{LeaseType: strp("residential"), MonthlyRentLT: i64p(500_000)}
	atOrAbove := &Predicate{LeaseType: strp("residential"), MonthlyRentGTE: i64p(500_000)}

	lo := PredicateContext{LeaseType: "residential", MonthlyRent: 200_000}
	hi := PredicateContext{LeaseType: "residential", MonthlyRent: 800_000}
	edge := PredicateContext{LeaseType: "residential", MonthlyRent: 500_000}

	if !below.Matches(lo) || below.Matches(hi) || below.Matches(edge) {
		t.Error("monthly_rent_lt=500k: matches 200k, not 800k, not the 500k edge")
	}
	if atOrAbove.Matches(lo) || !atOrAbove.Matches(hi) || !atOrAbove.Matches(edge) {
		t.Error("monthly_rent_gte=500k: not 200k, matches 800k + the 500k edge")
	}
}

func TestPredicate_Between(t *testing.T) {
	p := &Predicate{MonthlyRentBetween: &[2]int64{300_000, 600_000}} // [lo, hi)
	if !p.Matches(PredicateContext{MonthlyRent: 300_000}) {
		t.Error("lo bound is inclusive")
	}
	if p.Matches(PredicateContext{MonthlyRent: 600_000}) {
		t.Error("hi bound is exclusive")
	}
	if p.Matches(PredicateContext{MonthlyRent: 200_000}) {
		t.Error("below range")
	}
}

func TestPredicate_CompositionChoiceAndRole(t *testing.T) {
	p := &Predicate{CompositionChoice: strp("enregistrement"), BillingRole: strp("first")}
	if !p.Matches(PredicateContext{CompositionChoice: "enregistrement", BillingRole: "first"}) {
		t.Error("should match matching choice+role")
	}
	if p.Matches(PredicateContext{CompositionChoice: "legalisation", BillingRole: "first"}) {
		t.Error("legalisation track should not match")
	}
}

func TestPredicate_Combinators(t *testing.T) {
	// (residential AND <500k) OR commercial
	p := &Predicate{AnyOf: []Predicate{
		{AllOf: []Predicate{{LeaseType: strp("residential")}, {MonthlyRentLT: i64p(500_000)}}},
		{LeaseType: strp("commercial")},
	}}
	if !p.Matches(PredicateContext{LeaseType: "residential", MonthlyRent: 200_000}) {
		t.Error("residential <500k should match")
	}
	if !p.Matches(PredicateContext{LeaseType: "commercial", MonthlyRent: 9_000_000}) {
		t.Error("commercial should match")
	}
	if p.Matches(PredicateContext{LeaseType: "residential", MonthlyRent: 800_000}) {
		t.Error("residential ≥500k should not match")
	}

	not := &Predicate{Not: &Predicate{LeaseType: strp("commercial")}}
	if !not.Matches(PredicateContext{LeaseType: "residential"}) || not.Matches(PredicateContext{LeaseType: "commercial"}) {
		t.Error("not(commercial) should match residential only")
	}
}

func TestPredicate_UnmarshalsCountryPackJSON(t *testing.T) {
	// The shape carried in the country-pack config's fee-catalog applies_when.
	raw := `{"lease_type":"residential","monthly_rent_lt":500000,"first_payment_composition_choice":"enregistrement"}`
	var p Predicate
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !p.Matches(PredicateContext{LeaseType: "residential", MonthlyRent: 200_000, CompositionChoice: "enregistrement"}) {
		t.Error("parsed predicate should match the Enregistrement residential<500k lease")
	}
	if p.Matches(PredicateContext{LeaseType: "residential", MonthlyRent: 200_000, CompositionChoice: "legalisation"}) {
		t.Error("legalisation track should not match")
	}
}
