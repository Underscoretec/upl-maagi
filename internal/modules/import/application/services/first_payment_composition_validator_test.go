package services_test

import (
	"testing"

	"maagi/internal/modules/import/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// TestCompositionValidate_Clean — the typical Ivorian setup: 2-month
// security deposit + 2 months prepaid + agency fee. CSV row matches exact.
func TestCompositionValidate_Clean(t *testing.T) {
	v := services.NewFirstPaymentCompositionValidator()
	in := services.CompositionInput{
		SecurityDeposit:   sharedDomain.Money{Amount: 300000, Currency: "XOF"},
		MonthlyRent:       sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		PrepaidRentMonths: 2,
		OneOffFees:        sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		ReceiptAmount:     sharedDomain.Money{Amount: 750000, Currency: "XOF"},
	}
	got, err := v.Validate(in)
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if got.Outcome != services.CompositionClean {
		t.Errorf("Outcome = %v, want CompositionClean", got.Outcome)
	}
	if got.ExpectedTotal.Amount != 750000 {
		t.Errorf("ExpectedTotal = %d, want 750000", got.ExpectedTotal.Amount)
	}
}

// TestCompositionValidate_WithinTolerance — receipt amount within ±1 XOF
// of expected. Source-system rounding (USD-style 2-decimal exponent) shows
// up as 1-unit drift; the validator should treat it as clean.
func TestCompositionValidate_WithinTolerance(t *testing.T) {
	v := services.NewFirstPaymentCompositionValidator()
	// Expected = 750000. CSV row = 750001 (1 unit over).
	in := services.CompositionInput{
		SecurityDeposit:   sharedDomain.Money{Amount: 300000, Currency: "XOF"},
		MonthlyRent:       sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		PrepaidRentMonths: 2,
		OneOffFees:        sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		ReceiptAmount:     sharedDomain.Money{Amount: 750001, Currency: "XOF"},
		Tolerance:         1,
	}
	got, _ := v.Validate(in)
	if got.Outcome != services.CompositionClean {
		t.Errorf("Outcome = %v, want CompositionClean (within tolerance)", got.Outcome)
	}
}

// TestCompositionValidate_Excess — receipt exceeds expected by a non-
// trivial amount (10%); operator review required.
func TestCompositionValidate_Excess(t *testing.T) {
	v := services.NewFirstPaymentCompositionValidator()
	in := services.CompositionInput{
		SecurityDeposit:   sharedDomain.Money{Amount: 300000, Currency: "XOF"},
		MonthlyRent:       sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		PrepaidRentMonths: 2,
		OneOffFees:        sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		ReceiptAmount:     sharedDomain.Money{Amount: 825000, Currency: "XOF"}, // 75K excess (10%)
	}
	got, _ := v.Validate(in)
	if got.Outcome != services.CompositionExcess {
		t.Errorf("Outcome = %v, want CompositionExcess", got.Outcome)
	}
	if got.Excess.Amount != 75000 {
		t.Errorf("Excess = %d, want 75000", got.Excess.Amount)
	}
	if got.Reason == "" {
		t.Error("Reason should be populated")
	}
}

// TestCompositionValidate_Partial — receipt < expected but ≥ 50%.
// Multi-installment first-payment installment path.
func TestCompositionValidate_Partial(t *testing.T) {
	v := services.NewFirstPaymentCompositionValidator()
	// Expected 750K, receipt 400K (53%). Should be Partial.
	in := services.CompositionInput{
		SecurityDeposit:   sharedDomain.Money{Amount: 300000, Currency: "XOF"},
		MonthlyRent:       sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		PrepaidRentMonths: 2,
		OneOffFees:        sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		ReceiptAmount:     sharedDomain.Money{Amount: 400000, Currency: "XOF"},
	}
	got, _ := v.Validate(in)
	if got.Outcome != services.CompositionPartial {
		t.Errorf("Outcome = %v, want CompositionPartial", got.Outcome)
	}
	if got.Shortfall.Amount != 350000 {
		t.Errorf("Shortfall = %d, want 350000", got.Shortfall.Amount)
	}
}

// TestCompositionValidate_LikelyMisclassified_TooSmall — receipt is less
// than 50% of expected. Probably a single recurring payment that landed
// in the first-payment slot.
func TestCompositionValidate_LikelyMisclassified_TooSmall(t *testing.T) {
	v := services.NewFirstPaymentCompositionValidator()
	// Expected 750K, receipt 150K (20%). Should be LikelyMisclassified.
	in := services.CompositionInput{
		SecurityDeposit:   sharedDomain.Money{Amount: 300000, Currency: "XOF"},
		MonthlyRent:       sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		PrepaidRentMonths: 2,
		OneOffFees:        sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		ReceiptAmount:     sharedDomain.Money{Amount: 150000, Currency: "XOF"},
	}
	got, _ := v.Validate(in)
	if got.Outcome != services.CompositionLikelyMisclassified {
		t.Errorf("Outcome = %v, want CompositionLikelyMisclassified", got.Outcome)
	}
}

// TestCompositionValidate_LikelyMisclassified_TooLarge — receipt is more
// than 2× expected. Probably two installments concatenated or a different
// lease's data.
func TestCompositionValidate_LikelyMisclassified_TooLarge(t *testing.T) {
	v := services.NewFirstPaymentCompositionValidator()
	// Expected 750K, receipt 1.6M (213%). Should be LikelyMisclassified.
	in := services.CompositionInput{
		SecurityDeposit:   sharedDomain.Money{Amount: 300000, Currency: "XOF"},
		MonthlyRent:       sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		PrepaidRentMonths: 2,
		OneOffFees:        sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		ReceiptAmount:     sharedDomain.Money{Amount: 1600000, Currency: "XOF"},
	}
	got, _ := v.Validate(in)
	if got.Outcome != services.CompositionLikelyMisclassified {
		t.Errorf("Outcome = %v, want CompositionLikelyMisclassified", got.Outcome)
	}
}

// TestCompositionValidate_PromotionalLease — when prepaid_rent_months = 0
// AND security_deposit = 0 (promotional lease where everything was waived
// EXCEPT the agency fee), the expected total reduces to fees only.
func TestCompositionValidate_PromotionalLease(t *testing.T) {
	v := services.NewFirstPaymentCompositionValidator()
	in := services.CompositionInput{
		SecurityDeposit:   sharedDomain.Money{Amount: 0, Currency: "XOF"},
		MonthlyRent:       sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		PrepaidRentMonths: 0,
		OneOffFees:        sharedDomain.Money{Amount: 50000, Currency: "XOF"},
		ReceiptAmount:     sharedDomain.Money{Amount: 50000, Currency: "XOF"},
	}
	got, _ := v.Validate(in)
	if got.Outcome != services.CompositionClean {
		t.Errorf("Outcome = %v, want CompositionClean", got.Outcome)
	}
	if got.ExpectedTotal.Amount != 50000 {
		t.Errorf("ExpectedTotal = %d, want 50000", got.ExpectedTotal.Amount)
	}
}

// TestCompositionValidate_CurrencyRequired — empty currency on receipt is
// a programmer error; validator surfaces it loudly.
func TestCompositionValidate_CurrencyRequired(t *testing.T) {
	v := services.NewFirstPaymentCompositionValidator()
	_, err := v.Validate(services.CompositionInput{
		ReceiptAmount: sharedDomain.Money{Amount: 750000, Currency: ""},
	})
	if err == nil {
		t.Fatal("expected error for empty currency, got nil")
	}
}

// TestCompositionOutcome_String — exhaustive string-mapping check used by
// import summary counters.
func TestCompositionOutcome_String(t *testing.T) {
	cases := map[services.CompositionOutcome]string{
		services.CompositionClean:                "first_payment_clean",
		services.CompositionExcess:               "first_payment_excess",
		services.CompositionPartial:              "first_payment_partial",
		services.CompositionLikelyMisclassified: "first_payment_likely_misclassified",
	}
	for k, want := range cases {
		if got := k.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", k, got, want)
		}
	}
}
