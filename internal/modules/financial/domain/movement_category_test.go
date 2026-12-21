package domain

import (
	"testing"
)

func TestIsValidFinancialMovementCategory(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		// All eleven declared values must be valid (Wave 3 added CategoryTaxPayment)
		{string(CategoryRentCollection), true},
		{string(CategoryOwnerPeriodPayout), true},
		{string(CategoryOwnerAdvanceDisburse), true},
		{string(CategoryOwnerAdvanceRecoup), true},
		{string(CategoryAgencyCommissionEarned), true},
		{string(CategoryVendorPayment), true},
		{string(CategorySalesCommission), true},
		{string(CategoryRenterRefund), true},
		{string(CategoryManualAdjustment), true},
		{string(CategoryTaxPayment), true},
		{string(CategoryDepositApplication), true},
		{string(CategoryUnknown), true},

		// Invalid inputs must return false
		{"invalid", false},
		{"", false},
		// Uppercase variants must not match (comparison is case-sensitive)
		{"RENT_COLLECTION", false},
		{"Unknown", false},
		{"UNKNOWN", false},
		{"Rent_Collection", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := IsValidFinancialMovementCategory(tt.input)
			if got != tt.want {
				t.Errorf("IsValidFinancialMovementCategory(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestValidFinancialMovementCategories_Count(t *testing.T) {
	all := ValidFinancialMovementCategories()
	// Wave 3 added CategoryTaxPayment → 11. #1168 added CategoryRenterCharge +
	// CategoryRenterPayment → 13. Increment 2 added CategoryDepositApplication → 14.
	// Renter-credit lifecycle added CategoryCreditApplication → 15.
	// The review bucket added CategoryReviewHold + CategoryReviewRelease → 17.
	// The yearly tax management fee added CategoryAgencyFee → 18.
	const wantCount = 18
	if len(all) != wantCount {
		t.Errorf("ValidFinancialMovementCategories() returned %d values, want %d", len(all), wantCount)
	}
}

func TestValidFinancialMovementCategories_DeclarationOrder(t *testing.T) {
	// Verifies that the slice matches the documented declaration order so that
	// callers building error messages see a stable, predictable list.
	// Wave 3 added CategoryTaxPayment (positioned after CategoryManualAdjustment,
	// before CategoryUnknown).
	want := []FinancialMovementCategory{
		CategoryRentCollection,
		CategoryOwnerPeriodPayout,
		CategoryOwnerAdvanceDisburse,
		CategoryOwnerAdvanceRecoup,
		CategoryAgencyCommissionEarned,
		CategoryVendorPayment,
		CategorySalesCommission,
		CategoryRenterRefund,
		CategoryRenterCharge,
		CategoryRenterPayment,
		CategoryManualAdjustment,
		CategoryTaxPayment,
		CategoryDepositApplication,
		CategoryCreditApplication,
		CategoryReviewHold,
		CategoryReviewRelease,
		CategoryAgencyFee,
		CategoryUnknown,
	}

	got := ValidFinancialMovementCategories()

	if len(got) != len(want) {
		t.Fatalf("length mismatch: got %d, want %d", len(got), len(want))
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("index %d: got %q, want %q", i, got[i], w)
		}
	}
}

func TestValidFinancialMovementCategories_AllAreValid(t *testing.T) {
	// Every value returned by the helper must itself pass IsValidFinancialMovementCategory.
	for _, c := range ValidFinancialMovementCategories() {
		if !IsValidFinancialMovementCategory(string(c)) {
			t.Errorf("category %q is in ValidFinancialMovementCategories() but IsValid returns false", c)
		}
	}
}
