package domain

import "testing"

func TestIsValidPaymentMethod(t *testing.T) {
	t.Parallel()

	validCases := []struct {
		name  string
		input string
	}{
		{"card", "card"},
		{"bank_transfer", "bank_transfer"},
		{"bank_deposit", "bank_deposit"},
		{"orange_money", "orange_money"},
		{"wave", "wave"},
		{"moov_money", "moov_money"},
		{"mtn_momo", "mtn_momo"},
		{"crypto", "crypto"},
		{"cash", "cash"},
		{"check", "check"},
		{"other", "other"},
	}

	for _, tc := range validCases {
		tc := tc
		t.Run("valid_"+tc.name, func(t *testing.T) {
			t.Parallel()
			if !IsValidPaymentMethod(tc.input) {
				t.Errorf("IsValidPaymentMethod(%q) = false; want true", tc.input)
			}
		})
	}

	invalidCases := []struct {
		name  string
		input string
	}{
		{"empty_string", ""},
		{"invalid_method", "invalid_method"},
		{"uppercase_BANK_TRANSFER", "BANK_TRANSFER"},
		{"mixed_case_Cash", "Cash"},
		{"partial_match", "bank"},
	}

	for _, tc := range invalidCases {
		tc := tc
		t.Run("invalid_"+tc.name, func(t *testing.T) {
			t.Parallel()
			if IsValidPaymentMethod(tc.input) {
				t.Errorf("IsValidPaymentMethod(%q) = true; want false", tc.input)
			}
		})
	}
}

func TestValidPaymentMethods_Count(t *testing.T) {
	t.Parallel()
	methods := ValidPaymentMethods()
	// There should be exactly 12 entries matching the PaymentMethod constants
	// (incl. mtn_momo + other, added to match the catalog, and pispi — see the
	// drift-guard test in application/services/payment_method_catalog_drift_test.go).
	const wantCount = 12
	if len(methods) != wantCount {
		t.Errorf("ValidPaymentMethods() returned %d methods; want %d", len(methods), wantCount)
	}
}

func TestValidPaymentMethods_ContainsBankDeposit(t *testing.T) {
	t.Parallel()
	for _, m := range ValidPaymentMethods() {
		if m == PaymentMethodBankDeposit {
			return
		}
	}
	t.Error("ValidPaymentMethods() does not contain bank_deposit (KCRA regression)")
}
