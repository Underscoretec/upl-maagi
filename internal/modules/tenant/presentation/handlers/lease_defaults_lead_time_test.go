package handlers

import (
	"testing"

	tenantDomain "maagi/internal/modules/tenant/domain"
)

// mergePaymentProfilePatch + applyClears coverage for the lead_time_days knob
// (invoice-first rolling generator lead time), mirroring the grace_days paths.

func TestMergePaymentProfilePatch_LeadTimeDays_SetsValue(t *testing.T) {
	lead := 7
	merged, verr := mergePaymentProfilePatch(nil, &LeaseDefaultsPaymentProfilePatch{LeadTimeDays: &lead})
	if verr != nil {
		t.Fatalf("unexpected validation error: %+v", verr)
	}
	if merged.LeadTimeDays == nil || *merged.LeadTimeDays != 7 {
		t.Fatalf("lead_time_days: want 7, got %v", merged.LeadTimeDays)
	}
}

func TestMergePaymentProfilePatch_LeadTimeDays_ExplicitZeroHonoured(t *testing.T) {
	zero := 0
	merged, verr := mergePaymentProfilePatch(nil, &LeaseDefaultsPaymentProfilePatch{LeadTimeDays: &zero})
	if verr != nil {
		t.Fatalf("unexpected validation error: %+v", verr)
	}
	if merged.LeadTimeDays == nil || *merged.LeadTimeDays != 0 {
		t.Fatalf("explicit 0 lead_time_days must be preserved, got %v", merged.LeadTimeDays)
	}
}

func TestMergePaymentProfilePatch_LeadTimeDays_OutOfRangeRejected(t *testing.T) {
	for _, bad := range []int{-1, 91} {
		v := bad
		_, verr := mergePaymentProfilePatch(nil, &LeaseDefaultsPaymentProfilePatch{LeadTimeDays: &v})
		if verr == nil {
			t.Errorf("lead_time_days=%d should be rejected", bad)
			continue
		}
		if verr.Code != "TENANT_LEASE_DEFAULTS_INVALID_LEAD_TIME_DAYS" {
			t.Errorf("lead_time_days=%d: want INVALID_LEAD_TIME_DAYS code, got %q", bad, verr.Code)
		}
	}
}

func TestMergePaymentProfilePatch_LeadTimeDays_NilKeepsCurrent(t *testing.T) {
	cur := 21
	current := &tenantDomain.PaymentProfileSnapshot{LeadTimeDays: &cur}
	merged, verr := mergePaymentProfilePatch(current, &LeaseDefaultsPaymentProfilePatch{}) // no lead_time in patch
	if verr != nil {
		t.Fatalf("unexpected validation error: %+v", verr)
	}
	if merged.LeadTimeDays == nil || *merged.LeadTimeDays != 21 {
		t.Fatalf("nil patch must keep current lead_time_days=21, got %v", merged.LeadTimeDays)
	}
}

func TestApplyClears_LeadTimeDays_ClearsToNil(t *testing.T) {
	ld := leaseDefaultsWithFullProfile()
	lead := 14
	ld.PaymentProfile.LeadTimeDays = &lead

	if err := applyClears(&ld, []string{"payment_profile.lead_time_days"}); err != nil {
		t.Fatalf("applyClears: unexpected error %+v", err)
	}
	if ld.PaymentProfile.LeadTimeDays != nil {
		t.Errorf("lead_time_days: got %d, want nil (inherit default)", *ld.PaymentProfile.LeadTimeDays)
	}
	// Sibling untouched.
	if ld.PaymentProfile.GraceDays == nil {
		t.Error("grace_days must be untouched by clearing lead_time_days")
	}
}
