package domain

import (
	"encoding/json"
	"testing"

	"maagi/internal/shared/customizations"
)

func ov(m map[string]string) customizations.EntityOverrides {
	o := customizations.EntityOverrides{Overrides: map[string]json.RawMessage{}}
	for k, v := range m {
		o.Overrides[k] = json.RawMessage(v)
	}
	return o
}

func TestEntityOverridesToPaymentProfile_Empty(t *testing.T) {
	if p := EntityOverridesToPaymentProfile(customizations.EntityOverrides{}); p != nil {
		t.Fatalf("empty overrides → nil, got %+v", p)
	}
	// Only non-payment-profile keys → nil (contributes nothing).
	if p := EntityOverridesToPaymentProfile(ov(map[string]string{"localization.default_currency": `"XOF"`})); p != nil {
		t.Fatalf("no payment-profile keys → nil, got %+v", p)
	}
}

func TestEntityOverridesToPaymentProfile_Sparse(t *testing.T) {
	p := EntityOverridesToPaymentProfile(ov(map[string]string{
		"billing.payment_schedule.billing_basis":        `"arrears"`,
		"billing.payment_schedule.due_day":              `5`,
		"billing.first_payment.security_deposit_months": `3`,
		"billing.first_payment.advance_rent_months":     `0`, // explicit 0 → pointer to 0, not "unset"
		"billing.first_payment.additional_charge_codes": `["agency_fee","notary_fee"]`,
	}))
	if p == nil {
		t.Fatal("expected a non-nil sparse profile")
	}
	if p.Basis != BillingBasis("arrears") {
		t.Errorf("basis = %q", p.Basis)
	}
	if p.DueDay != 5 {
		t.Errorf("due_day = %d", p.DueDay)
	}
	if p.FirstPayment.DepositMonths != 3 {
		t.Errorf("deposit = %d", p.FirstPayment.DepositMonths)
	}
	if p.FirstPayment.PrepaidRentMonths == nil || *p.FirstPayment.PrepaidRentMonths != 0 {
		t.Errorf("advance = %v, want pointer to 0", p.FirstPayment.PrepaidRentMonths)
	}
	if len(p.FirstPayment.FeeCodes) != 2 || p.FirstPayment.FeeCodes[0] != "agency_fee" {
		t.Errorf("fee_codes = %v", p.FirstPayment.FeeCodes)
	}
	// Untouched fields stay zero so the resolver inherits them.
	if p.Frequency != "" || p.GraceDays != nil || p.LeadTimeDays != nil {
		t.Errorf("untouched fields should be zero: freq=%q grace=%v lead=%v", p.Frequency, p.GraceDays, p.LeadTimeDays)
	}
}

func TestEntityOverridesToPaymentProfile_GraceLeadPointers(t *testing.T) {
	p := EntityOverridesToPaymentProfile(ov(map[string]string{
		"billing.payment_schedule.grace_period_days": `0`,
		"billing.payment_schedule.lead_time_days":    `21`,
	}))
	if p == nil || p.GraceDays == nil || *p.GraceDays != 0 {
		t.Fatalf("grace = %v, want pointer to 0", p)
	}
	if p.LeadTimeDays == nil || *p.LeadTimeDays != 21 {
		t.Fatalf("lead = %v, want pointer to 21", p.LeadTimeDays)
	}
}

func TestPaymentProfileOverrideWrites_RoundTrip(t *testing.T) {
	grace := 5
	prepaid := 0 // explicit 0 → pointer round-trips
	orig := &PaymentProfile{
		Basis: "arrears", Frequency: "monthly", DueDay: 5, DueDayOverflow: "clamp",
		GraceDays: &grace,
		FirstPayment: FirstPaymentConfig{
			DepositMonths: 3, PrepaidRentMonths: &prepaid, FeeCodes: []string{"agency_fee"},
		},
	}
	writes := PaymentProfileOverrideWrites(orig)
	// Apply onto an empty map (merge; nil Values clear — here the unset fields).
	merged := customizations.MergeOverrides(map[string]json.RawMessage{}, writes)
	got := EntityOverridesToPaymentProfile(customizations.EntityOverrides{Overrides: merged})
	if got == nil {
		t.Fatal("round-trip produced nil")
	}
	if got.Basis != orig.Basis || got.Frequency != orig.Frequency || got.DueDay != orig.DueDay || got.DueDayOverflow != orig.DueDayOverflow {
		t.Errorf("schedule fields diverged: %+v", got)
	}
	if got.GraceDays == nil || *got.GraceDays != 5 {
		t.Errorf("grace = %v", got.GraceDays)
	}
	if got.FirstPayment.DepositMonths != 3 {
		t.Errorf("deposit = %d", got.FirstPayment.DepositMonths)
	}
	if got.FirstPayment.PrepaidRentMonths == nil || *got.FirstPayment.PrepaidRentMonths != 0 {
		t.Errorf("prepaid = %v, want pointer to 0", got.FirstPayment.PrepaidRentMonths)
	}
	if len(got.FirstPayment.FeeCodes) != 1 || got.FirstPayment.FeeCodes[0] != "agency_fee" {
		t.Errorf("fee_codes = %v", got.FirstPayment.FeeCodes)
	}
	// nil profile → all 9 keys are clears (no overrides).
	nilWrites := PaymentProfileOverrideWrites(nil)
	if len(nilWrites) != 9 {
		t.Fatalf("nil profile → %d writes, want 9 clears", len(nilWrites))
	}
	cleared := customizations.MergeOverrides(map[string]json.RawMessage{"billing.payment_schedule.due_day": json.RawMessage(`9`)}, nilWrites)
	if _, ok := cleared["billing.payment_schedule.due_day"]; ok {
		t.Errorf("nil profile should clear existing PP keys")
	}
}

// Config consolidation A — delta storage: only fields that differ from the inherited default are written.

func TestPaymentProfileDeltaWrites_MatchesDefault_AllClear(t *testing.T) {
	def := DefaultPaymentProfile() // advance / monthly / 1 / clamp
	// A lease whose profile equals the inherited default in every field → every write is a CLEAR
	// (no Value), so the caller stores NO row.
	writes := PaymentProfileDeltaWrites(def, def)
	for _, w := range writes {
		if w.Value != nil {
			t.Fatalf("field %s should be a clear when equal to default, got value %s", w.Key, string(w.Value))
		}
	}
}

func TestPaymentProfileDeltaWrites_OnlyDifferingFieldsSet(t *testing.T) {
	def := DefaultPaymentProfile() // advance / monthly / 1 / clamp
	p := def
	p.Basis = BillingBasisArrears // the ONLY genuine difference

	set := map[string]bool{}
	for _, w := range PaymentProfileDeltaWrites(p, def) {
		if w.Value != nil {
			set[w.Key] = true
		}
	}
	if !set["billing.payment_schedule.billing_basis"] {
		t.Errorf("billing_basis differs → must be set")
	}
	// frequency/due_day/overflow all match the default → must NOT be set.
	for _, k := range []string{"billing.payment_schedule.frequency", "billing.payment_schedule.due_day", "billing.payment_schedule.day_overflow_policy"} {
		if set[k] {
			t.Errorf("%s matches default → must not be a stored delta", k)
		}
	}
}

func TestPaymentProfileDeltaWrites_UnsetFieldIsNotAnOverride(t *testing.T) {
	def := DefaultPaymentProfile()
	// An all-zero profile means "inherit everything" — no field is a delta even though the defaults
	// are non-zero. (Guards the bug where 0 != default 1 would wrongly store due_day=0.)
	for _, w := range PaymentProfileDeltaWrites(PaymentProfile{}, def) {
		if w.Value != nil {
			t.Fatalf("unset field %s must not be stored as an override", w.Key)
		}
	}
}

func TestApplyEntityOverridesOnto_MergesDeltaOverBase(t *testing.T) {
	base := DefaultPaymentProfile() // advance / monthly / 1 / clamp
	// A sparse delta that only flips basis → merge keeps every other base field.
	merged := ApplyEntityOverridesOnto(base, ov(map[string]string{
		"billing.payment_schedule.billing_basis": `"arrears"`,
	}))
	if merged.Basis != BillingBasisArrears {
		t.Errorf("basis should come from the delta: got %q", merged.Basis)
	}
	if merged.Frequency != base.Frequency || merged.DueDay != base.DueDay || merged.DueDayOverflow != base.DueDayOverflow {
		t.Errorf("non-delta fields must keep the base: got %+v", merged)
	}
}

// Round-trip: a profile → its delta vs default → written to a map → merged back over the default
// reconstructs the original profile.
func TestDelta_RoundTrip_ReconstructsProfile(t *testing.T) {
	def := DefaultPaymentProfile()
	orig := def
	orig.Basis = BillingBasisArrears
	orig.Frequency = PaymentFrequencyQuarterly

	m := map[string]json.RawMessage{}
	for _, w := range PaymentProfileDeltaWrites(orig, def) {
		if w.Value != nil {
			m[w.Key] = w.Value
		}
	}
	got := ApplyEntityOverridesOnto(def, customizations.EntityOverrides{Overrides: m})
	if got.Basis != orig.Basis || got.Frequency != orig.Frequency || got.DueDay != orig.DueDay || got.DueDayOverflow != orig.DueDayOverflow {
		t.Fatalf("round-trip mismatch:\n orig=%+v\n got =%+v", orig, got)
	}
}
