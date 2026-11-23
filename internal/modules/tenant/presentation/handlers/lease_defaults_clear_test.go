package handlers

import (
	"testing"

	tenantDomain "maagi/internal/modules/tenant/domain"
)

// ─── Fixtures ────────────────────────────────────────────────────────────────

func leaseDefaultsWithFullProfile() tenantDomain.LeaseDefaults {
	grace := 5
	prepaid := 2
	return tenantDomain.LeaseDefaults{
		PaymentProfile: &tenantDomain.PaymentProfileSnapshot{
			Basis:          "advance",
			Frequency:      "monthly",
			DueDay:         1,
			DueDayOverflow: "clamp",
			GraceDays:      &grace,
			FirstPayment: tenantDomain.FirstPaymentConfigSnapshot{
				DepositMonths:     2,
				PrepaidRentMonths: &prepaid,
				FeeCodes:          []string{"agency_fee", "notary_fee"},
			},
		},
	}
}

// ─── Tests ───────────────────────────────────────────────────────────────────

func TestApplyClears_SingleScalarField_ClearsToZero(t *testing.T) {
	ld := leaseDefaultsWithFullProfile()

	if err := applyClears(&ld, []string{"payment_profile.basis"}); err != nil {
		t.Fatalf("applyClears: unexpected error %+v", err)
	}
	if ld.PaymentProfile.Basis != "" {
		t.Errorf("basis: got %q, want empty", ld.PaymentProfile.Basis)
	}
	// Sibling fields must NOT be touched.
	if ld.PaymentProfile.Frequency != "monthly" {
		t.Errorf("frequency: got %q, want 'monthly' (untouched)", ld.PaymentProfile.Frequency)
	}
}

func TestApplyClears_PointerField_ClearsToNil(t *testing.T) {
	ld := leaseDefaultsWithFullProfile()

	if err := applyClears(&ld, []string{"payment_profile.grace_days"}); err != nil {
		t.Fatalf("applyClears: unexpected error %+v", err)
	}
	if ld.PaymentProfile.GraceDays != nil {
		t.Errorf("grace_days: got %d, want nil", *ld.PaymentProfile.GraceDays)
	}
}

func TestApplyClears_NestedField_ClearsWithoutAffectingSiblings(t *testing.T) {
	ld := leaseDefaultsWithFullProfile()

	err := applyClears(&ld, []string{"payment_profile.first_payment.prepaid_rent_months"})
	if err != nil {
		t.Fatalf("applyClears: unexpected error %+v", err)
	}
	if ld.PaymentProfile.FirstPayment.PrepaidRentMonths != nil {
		t.Errorf("prepaid_rent_months: got %d, want nil", *ld.PaymentProfile.FirstPayment.PrepaidRentMonths)
	}
	if ld.PaymentProfile.FirstPayment.DepositMonths != 2 {
		t.Errorf("deposit_months: got %d, want 2 (untouched)", ld.PaymentProfile.FirstPayment.DepositMonths)
	}
	if len(ld.PaymentProfile.FirstPayment.FeeCodes) != 2 {
		t.Errorf("fee_codes: got len=%d, want 2 (untouched)", len(ld.PaymentProfile.FirstPayment.FeeCodes))
	}
}

func TestApplyClears_FeeCodes_ClearsToNil(t *testing.T) {
	ld := leaseDefaultsWithFullProfile()

	err := applyClears(&ld, []string{"payment_profile.first_payment.fee_codes"})
	if err != nil {
		t.Fatalf("applyClears: unexpected error %+v", err)
	}
	if ld.PaymentProfile.FirstPayment.FeeCodes != nil {
		t.Errorf("fee_codes: got %v, want nil", ld.PaymentProfile.FirstPayment.FeeCodes)
	}
}

func TestApplyClears_MultiplePaths_AppliedInOrder(t *testing.T) {
	ld := leaseDefaultsWithFullProfile()

	err := applyClears(&ld, []string{
		"payment_profile.basis",
		"payment_profile.due_day",
		"payment_profile.grace_days",
		"payment_profile.first_payment.deposit_months",
	})
	if err != nil {
		t.Fatalf("applyClears: unexpected error %+v", err)
	}
	if ld.PaymentProfile.Basis != "" || ld.PaymentProfile.DueDay != 0 ||
		ld.PaymentProfile.GraceDays != nil || ld.PaymentProfile.FirstPayment.DepositMonths != 0 {
		t.Errorf("not all paths cleared: %+v", ld.PaymentProfile)
	}
	// Untouched fields keep their values.
	if ld.PaymentProfile.Frequency != "monthly" {
		t.Errorf("frequency: got %q, want 'monthly'", ld.PaymentProfile.Frequency)
	}
}

func TestApplyClears_UnknownPath_ReturnsErrorWithCode(t *testing.T) {
	ld := leaseDefaultsWithFullProfile()

	err := applyClears(&ld, []string{"payment_profile.bogus_field"})
	if err == nil {
		t.Fatal("applyClears: expected error for unknown path, got nil")
	}
	if err.Code != "TENANT_LEASE_DEFAULTS_UNKNOWN_CLEAR_PATH" {
		t.Errorf("error code: got %q, want TENANT_LEASE_DEFAULTS_UNKNOWN_CLEAR_PATH", err.Code)
	}
}

func TestApplyClears_NoPaymentProfileAtL2_IsNoOp(t *testing.T) {
	// Tenant has nothing at L2 — clearing is meaningless but not an error
	// (the intent is already achieved).
	ld := tenantDomain.LeaseDefaults{}

	err := applyClears(&ld, []string{
		"payment_profile.basis",
		"payment_profile.grace_days",
	})
	if err != nil {
		t.Fatalf("applyClears on empty L2: unexpected error %+v", err)
	}
	if ld.PaymentProfile != nil {
		t.Errorf("payment_profile: got %+v, want nil (unchanged)", ld.PaymentProfile)
	}
}

func TestApplyClears_EmptyPathList_IsNoOp(t *testing.T) {
	ld := leaseDefaultsWithFullProfile()
	original := *ld.PaymentProfile

	if err := applyClears(&ld, nil); err != nil {
		t.Fatalf("applyClears(nil): %+v", err)
	}
	if ld.PaymentProfile.Basis != original.Basis || ld.PaymentProfile.DueDay != original.DueDay {
		t.Errorf("payment_profile mutated when clear list was nil: %+v", ld.PaymentProfile)
	}
}
