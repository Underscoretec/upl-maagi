package services

import (
	"context"
	"testing"

	rentalDomain "maagi/internal/modules/rental/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
)

type fakeTenantDefaults struct {
	pp *tenantDomain.PaymentProfileSnapshot
}

func (f fakeTenantDefaults) GetLeaseDefaults(_ context.Context, _ domain.ID) (tenantDomain.LeaseDefaults, error) {
	return tenantDomain.LeaseDefaults{PaymentProfile: f.pp}, nil
}

// The C3.5-safety property: a lease with NO per-lease override (nil Settings — the default-matching lease
// post-column-drop) must still resolve its tenant's L2 default, not the L0 floor. This is exactly what the
// old short-circuit Resolve(L0, nil, nil, nil) got wrong.
func TestLeaseEffectiveProfileResolver_NilSettingsResolvesL2(t *testing.T) {
	// Tenant (L2) sets arrears + quarterly; platform (L0) default is advance/monthly.
	tenantPP := &tenantDomain.PaymentProfileSnapshot{Basis: "arrears", Frequency: "quarterly", DueDay: 1, DueDayOverflow: "clamp"}
	r := NewLeaseEffectiveProfileResolver(NewLeaseSettingsResolver()).
		WithTenantDefaults(fakeTenantDefaults{pp: tenantPP})

	lease := &rentalDomain.Lease{TenantID: domain.NewID()} // Settings nil → inherits

	got := r.ResolveForLease(context.Background(), lease)
	if got.Basis != rentalDomain.BillingBasisArrears {
		t.Errorf("basis: got %q, want arrears (the L2 default) — short-circuit would have given advance (L0)", got.Basis)
	}
	if got.Frequency != rentalDomain.PaymentFrequencyQuarterly {
		t.Errorf("frequency: got %q, want quarterly (L2)", got.Frequency)
	}
}

// A per-lease (L3) override still wins over the tenant default.
func TestLeaseEffectiveProfileResolver_LeaseOverrideWins(t *testing.T) {
	tenantPP := &tenantDomain.PaymentProfileSnapshot{Basis: "arrears", Frequency: "quarterly", DueDay: 1, DueDayOverflow: "clamp"}
	r := NewLeaseEffectiveProfileResolver(NewLeaseSettingsResolver()).
		WithTenantDefaults(fakeTenantDefaults{pp: tenantPP})

	lease := &rentalDomain.Lease{TenantID: domain.NewID(), Settings: &rentalDomain.LeaseSettings{
		PaymentProfile: &rentalDomain.PaymentProfile{Frequency: rentalDomain.PaymentFrequencyMonthly}, // L3 flips frequency back
	}}

	got := r.ResolveForLease(context.Background(), lease)
	if got.Frequency != rentalDomain.PaymentFrequencyMonthly {
		t.Errorf("frequency: got %q, want monthly (L3 override wins)", got.Frequency)
	}
	if got.Basis != rentalDomain.BillingBasisArrears {
		t.Errorf("basis: got %q, want arrears (inherited from L2, not overridden at L3)", got.Basis)
	}
}

// No readers wired → falls through to the L0 Go default (safe).
func TestLeaseEffectiveProfileResolver_NoReaders(t *testing.T) {
	r := NewLeaseEffectiveProfileResolver(NewLeaseSettingsResolver())
	got := r.ResolveForLease(context.Background(), &rentalDomain.Lease{TenantID: domain.NewID()})
	def := rentalDomain.DefaultPaymentProfile()
	if got.Basis != def.Basis || got.Frequency != def.Frequency {
		t.Errorf("no readers → L0 default; got %+v", got)
	}
}
