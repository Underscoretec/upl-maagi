package services

import (
	"encoding/json"
	"testing"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// civTestCatalog is a CIV-shaped fee catalog exercising every calc kind +
// applies_when gate. (registration's dual fixed/proportional mode by rent band
// is a composition-rule-override follow-up; here it is the proportional mode.)
func civTestCatalog() []CatalogFeeInput {
	commercialOrHighRent := json.RawMessage(`{"any_of":[{"monthly_rent_gte":500000},{"lease_type":"commercial"}]}`)
	return []CatalogFeeInput{
		{Code: "agency_fee", DefaultKind: "percent_of_base", Base: "monthly_rent", DefaultAmount: "10000", Currency: "XOF", CommissionEligible: true, DisplayOrder: 210},
		{Code: "application_fee", DefaultKind: "fixed", DefaultAmount: "10000", Currency: "XOF", DisplayOrder: 220, AppliesWhen: json.RawMessage(`{"billing_role":"first"}`)},
		{Code: "legalization_fee", DefaultKind: "fixed", DefaultAmount: "5000", Currency: "XOF", DisplayOrder: 230, AppliesWhen: json.RawMessage(`{"lease_type":"residential","monthly_rent_lt":500000,"first_payment_composition_choice":"legalisation"}`)},
		{Code: "registration_fee", DefaultKind: "percent_of_base", Base: "monthly_rent_times_lease_months", DefaultAmount: "250", Currency: "XOF", DisplayOrder: 240, AppliesWhen: commercialOrHighRent},
		{Code: "stamp_duty", DefaultKind: "fixed_per_unit", DefaultAmount: "500", DefaultQuantity: 15, Currency: "XOF", DisplayOrder: 250, AppliesWhen: commercialOrHighRent},
		{Code: "key_money", DefaultKind: "operator_input", DefaultAmount: "0", Currency: "XOF", DisplayOrder: 260, AppliesWhen: json.RawMessage(`{"lease_type":"commercial"}`)},
	}
}

func TestComposeFees_ResidentialEnregistrement_GatesOutRegAndStamp(t *testing.T) {
	specs, err := ComposeFees(civTestCatalog(), FeeCompositionContext{
		LeaseType: "residential", MonthlyRent: 200_000, LeaseMonths: 12,
		BillingRole: "first", CompositionChoice: "enregistrement", Locale: "fr",
	})
	if err != nil {
		t.Fatal(err)
	}
	codes := specCodes(specs)
	assertCodes(t, codes, []string{"agency_fee", "application_fee"}) // reg/stamp excluded (<500k), legalization excluded (enregistrement), key_money skipped
	assertAmount(t, specs, 200_000, "agency_fee", 200_000)           // 100% of rent
	assertAmount(t, specs, 200_000, "application_fee", 10_000)
}

func TestComposeFees_ResidentialLegalisation_AddsLegalizationFee(t *testing.T) {
	specs, err := ComposeFees(civTestCatalog(), FeeCompositionContext{
		LeaseType: "residential", MonthlyRent: 200_000, LeaseMonths: 12,
		BillingRole: "first", CompositionChoice: "legalisation", Locale: "fr",
	})
	if err != nil {
		t.Fatal(err)
	}
	assertCodes(t, specCodes(specs), []string{"agency_fee", "application_fee", "legalization_fee"})
	assertAmount(t, specs, 200_000, "legalization_fee", 5_000)
}

func TestComposeFees_Commercial_IncludesProportionalRegAndStamp_SkipsOperatorInput(t *testing.T) {
	specs, err := ComposeFees(civTestCatalog(), FeeCompositionContext{
		LeaseType: "commercial", MonthlyRent: 400_000, LeaseMonths: 36,
		BillingRole: "first", Locale: "fr",
	})
	if err != nil {
		t.Fatal(err)
	}
	// key_money (operator_input) is skipped even though its applies_when matches.
	assertCodes(t, specCodes(specs), []string{"agency_fee", "application_fee", "registration_fee", "stamp_duty"})
	assertAmount(t, specs, 400_000, "agency_fee", 400_000)
	assertAmount(t, specs, 400_000, "registration_fee", 360_000) // 2.5% × 400k × 36
	assertAmount(t, specs, 400_000, "stamp_duty", 7_500)         // 500 × 15
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func specCodes(specs []domain.FeeSpec) []string {
	out := make([]string, len(specs))
	for i, s := range specs {
		out[i] = s.Code
	}
	return out
}

func assertCodes(t *testing.T, got, want []string) {
	t.Helper()
	set := map[string]bool{}
	for _, c := range got {
		set[c] = true
	}
	if len(got) != len(want) {
		t.Fatalf("codes: got %v, want %v", got, want)
	}
	for _, w := range want {
		if !set[w] {
			t.Fatalf("codes: missing %q (got %v)", w, got)
		}
	}
}

func assertAmount(t *testing.T, specs []domain.FeeSpec, rent int64, code string, want int64) {
	t.Helper()
	for _, s := range specs {
		if s.Code != code {
			continue
		}
		line, err := domain.ComposeFeeLine(s, sharedDomain.NewMoneyFromMinorUnits(rent, "XOF"))
		if err != nil {
			t.Fatalf("%s: ComposeFeeLine: %v", code, err)
		}
		got := int64(float64(line.UnitPrice.Amount) * line.Quantity)
		if got != want {
			t.Fatalf("%s: got %d, want %d", code, got, want)
		}
		return
	}
	t.Fatalf("%s: not in composed specs", code)
}

func TestComposeFees_FixedPerPrepaidMonth_QuantityIsPrepaidMonths(t *testing.T) {
	// A recurring monthly charge (charges locatives) bills amount × prepaid months on the first invoice.
	catalog := []CatalogFeeInput{{
		Code: "recurring_fees", Currency: "XOF", DefaultKind: "fixed_per_prepaid_month", DefaultAmount: "30000",
	}}
	specs, err := ComposeFees(catalog, FeeCompositionContext{
		LeaseType: "residential", MonthlyRent: 250_000, PrepaidMonths: 2, BillingRole: "first",
	})
	if err != nil {
		t.Fatalf("ComposeFees: %v", err)
	}
	if len(specs) != 1 {
		t.Fatalf("expected 1 spec, got %d", len(specs))
	}
	if specs[0].Quantity != 2 {
		t.Fatalf("quantity = %v, want 2 (prepaid months)", specs[0].Quantity)
	}
	if specs[0].FixedAmount != 30_000 {
		t.Fatalf("unit amount = %d, want 30000", specs[0].FixedAmount)
	}
}
