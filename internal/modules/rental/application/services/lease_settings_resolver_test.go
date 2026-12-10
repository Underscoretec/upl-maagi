package services_test

import (
	"testing"

	"maagi/internal/modules/rental/application/services"
	rentaldomain "maagi/internal/modules/rental/domain"
)

// ─── helpers ─────────────────────────────────────────────────────────────────

func newResolver() *services.LeaseSettingsResolver {
	return services.NewLeaseSettingsResolver()
}

func defaultProfile() rentaldomain.PaymentProfile {
	return rentaldomain.DefaultPaymentProfile()
}

func profilePtr(p rentaldomain.PaymentProfile) *rentaldomain.PaymentProfile {
	return &p
}

// ─── Resolve — nil overrides ──────────────────────────────────────────────────

func TestResolve_AllNil_ReturnsPlatformDefault(t *testing.T) {
	t.Parallel()

	r := newResolver()
	got := r.Resolve(defaultProfile(), nil, nil, nil)
	want := defaultProfile()

	assertProfileEqual(t, want, got, "all-nil overrides should return platform default")
}

// ─── Resolve — tenant override ────────────────────────────────────────────────

func TestResolve_TenantOverridesFrequency(t *testing.T) {
	t.Parallel()

	r := newResolver()
	tenantOverride := rentaldomain.PaymentProfile{
		Frequency: rentaldomain.PaymentFrequencyQuarterly,
	}

	got := r.Resolve(defaultProfile(), nil, profilePtr(tenantOverride), nil)

	if got.Frequency != rentaldomain.PaymentFrequencyQuarterly {
		t.Errorf("Frequency = %q, want %q", got.Frequency, rentaldomain.PaymentFrequencyQuarterly)
	}
	// All other fields inherit from platform.
	if got.Basis != rentaldomain.BillingBasisAdvance {
		t.Errorf("Basis = %q, want %q (inherited from platform)", got.Basis, rentaldomain.BillingBasisAdvance)
	}
	if got.DueDay != 1 {
		t.Errorf("DueDay = %d, want 1 (inherited from platform)", got.DueDay)
	}
}

func TestResolve_TenantOverridesBasis(t *testing.T) {
	t.Parallel()

	r := newResolver()
	tenantOverride := rentaldomain.PaymentProfile{
		Basis: rentaldomain.BillingBasisArrears,
	}

	got := r.Resolve(defaultProfile(), nil, profilePtr(tenantOverride), nil)

	if got.Basis != rentaldomain.BillingBasisArrears {
		t.Errorf("Basis = %q, want %q", got.Basis, rentaldomain.BillingBasisArrears)
	}
	// Frequency unchanged.
	if got.Frequency != rentaldomain.PaymentFrequencyMonthly {
		t.Errorf("Frequency = %q, want monthly (inherited)", got.Frequency)
	}
}

func TestResolve_TenantOverridesDepositMonths(t *testing.T) {
	t.Parallel()

	r := newResolver()
	tenantOverride := rentaldomain.PaymentProfile{
		FirstPayment: rentaldomain.FirstPaymentConfig{
			DepositMonths: 3,
		},
	}

	got := r.Resolve(defaultProfile(), nil, profilePtr(tenantOverride), nil)

	if got.FirstPayment.DepositMonths != 3 {
		t.Errorf("DepositMonths = %d, want 3", got.FirstPayment.DepositMonths)
	}
}

func TestResolve_TenantOverridesFeeCodes(t *testing.T) {
	t.Parallel()

	r := newResolver()
	tenantOverride := rentaldomain.PaymentProfile{
		FirstPayment: rentaldomain.FirstPaymentConfig{
			FeeCodes: []string{"agency_fee", "inventory_fee"},
		},
	}

	got := r.Resolve(defaultProfile(), nil, profilePtr(tenantOverride), nil)

	if len(got.FirstPayment.FeeCodes) != 2 {
		t.Fatalf("FeeCodes length = %d, want 2", len(got.FirstPayment.FeeCodes))
	}
	if got.FirstPayment.FeeCodes[0] != "agency_fee" {
		t.Errorf("FeeCodes[0] = %q, want %q", got.FirstPayment.FeeCodes[0], "agency_fee")
	}
}

func TestResolve_TenantOverridesPrepaidRentMonths(t *testing.T) {
	t.Parallel()

	r := newResolver()
	v := 2
	tenantOverride := rentaldomain.PaymentProfile{
		FirstPayment: rentaldomain.FirstPaymentConfig{
			PrepaidRentMonths: &v,
		},
	}

	got := r.Resolve(defaultProfile(), nil, profilePtr(tenantOverride), nil)

	if got.FirstPayment.PrepaidRentMonths == nil {
		t.Fatal("PrepaidRentMonths = nil, want non-nil")
	}
	if *got.FirstPayment.PrepaidRentMonths != 2 {
		t.Errorf("*PrepaidRentMonths = %d, want 2", *got.FirstPayment.PrepaidRentMonths)
	}
}

// ─── Resolve — lease override ─────────────────────────────────────────────────

func TestResolve_LeaseOverridesDueDay(t *testing.T) {
	t.Parallel()

	r := newResolver()
	leaseOverride := rentaldomain.PaymentProfile{
		DueDay: 15,
	}

	got := r.Resolve(defaultProfile(), nil, nil, profilePtr(leaseOverride))

	if got.DueDay != 15 {
		t.Errorf("DueDay = %d, want 15", got.DueDay)
	}
	// Platform basis still applies.
	if got.Basis != rentaldomain.BillingBasisAdvance {
		t.Errorf("Basis = %q, want advance (inherited from platform)", got.Basis)
	}
}

func TestResolve_LeaseOverridesDepositMonths(t *testing.T) {
	t.Parallel()

	r := newResolver()
	leaseOverride := rentaldomain.PaymentProfile{
		FirstPayment: rentaldomain.FirstPaymentConfig{
			DepositMonths: 3,
		},
	}

	got := r.Resolve(defaultProfile(), nil, nil, profilePtr(leaseOverride))

	if got.FirstPayment.DepositMonths != 3 {
		t.Errorf("DepositMonths = %d, want 3", got.FirstPayment.DepositMonths)
	}
}

// ─── Resolve — three-tier priority ───────────────────────────────────────────

func TestResolve_LeaseTakesPrecedenceOverTenant(t *testing.T) {
	t.Parallel()

	r := newResolver()
	tenantOverride := rentaldomain.PaymentProfile{
		DueDay: 5,
	}
	leaseOverride := rentaldomain.PaymentProfile{
		DueDay: 20,
	}

	got := r.Resolve(defaultProfile(), nil, profilePtr(tenantOverride), profilePtr(leaseOverride))

	if got.DueDay != 20 {
		t.Errorf("DueDay = %d, want 20 (lease takes precedence over tenant)", got.DueDay)
	}
}

func TestResolve_TenantTakesPrecedenceOverPlatform(t *testing.T) {
	t.Parallel()

	r := newResolver()
	tenantOverride := rentaldomain.PaymentProfile{
		Basis: rentaldomain.BillingBasisArrears,
	}

	got := r.Resolve(defaultProfile(), nil, profilePtr(tenantOverride), nil)

	if got.Basis != rentaldomain.BillingBasisArrears {
		t.Errorf("Basis = %q, want arrears (tenant takes precedence over platform)", got.Basis)
	}
}

// LeaseNilDoesNotClearTenantPrepaidRentMonths verifies that a lease override
// with nil PrepaidRentMonths does NOT clear a tenant-level non-nil value.
func TestResolve_LeaseNilPrepaidDoesNotOverrideTenantNonNil(t *testing.T) {
	t.Parallel()

	r := newResolver()
	v := 2
	tenantOverride := rentaldomain.PaymentProfile{
		FirstPayment: rentaldomain.FirstPaymentConfig{
			PrepaidRentMonths: &v,
		},
	}
	// Lease override has nil PrepaidRentMonths — should NOT clear tenant's value.
	leaseOverride := rentaldomain.PaymentProfile{
		DueDay: 10,
	}

	got := r.Resolve(defaultProfile(), nil, profilePtr(tenantOverride), profilePtr(leaseOverride))

	if got.FirstPayment.PrepaidRentMonths == nil {
		t.Fatal("PrepaidRentMonths = nil, want non-nil (lease nil must not clear tenant's value)")
	}
	if *got.FirstPayment.PrepaidRentMonths != 2 {
		t.Errorf("*PrepaidRentMonths = %d, want 2 (inherited from tenant)", *got.FirstPayment.PrepaidRentMonths)
	}
}

// ─── Cadence-derived prepaid after Resolve ───────────────────────────────────

func TestResolve_CadenceDerivedPrepaidWhenNoOverride(t *testing.T) {
	t.Parallel()

	r := newResolver()
	// Tenant sets frequency=quarterly, no prepaid override.
	tenantOverride := rentaldomain.PaymentProfile{
		Frequency: rentaldomain.PaymentFrequencyQuarterly,
	}

	got := r.Resolve(defaultProfile(), nil, profilePtr(tenantOverride), nil)

	// PrepaidRentMonths is nil → cadence-derived → quarterly → 3
	effective := got.FirstPayment.EffectivePrepaidRentMonths(got.Frequency)
	if effective != 3 {
		t.Errorf("EffectivePrepaidRentMonths(quarterly) = %d, want 3", effective)
	}
}

func TestResolve_CadenceDerivedPrepaidAllFrequencies(t *testing.T) {
	t.Parallel()

	r := newResolver()
	cases := []struct {
		freq rentaldomain.PaymentFrequency
		want int
	}{
		{rentaldomain.PaymentFrequencyMonthly, 1},
		{rentaldomain.PaymentFrequencyBimonthly, 2},
		{rentaldomain.PaymentFrequencyQuarterly, 3},
		{rentaldomain.PaymentFrequencyQuadrimonthly, 4},
		{rentaldomain.PaymentFrequencySemiAnnually, 6},
		{rentaldomain.PaymentFrequencyAnnually, 12},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(string(tc.freq), func(t *testing.T) {
			t.Parallel()
			tenantOverride := rentaldomain.PaymentProfile{
				Frequency: tc.freq,
			}
			got := r.Resolve(defaultProfile(), nil, profilePtr(tenantOverride), nil)
			effective := got.FirstPayment.EffectivePrepaidRentMonths(got.Frequency)
			if effective != tc.want {
				t.Errorf("EffectivePrepaidRentMonths(%q) = %d, want %d", tc.freq, effective, tc.want)
			}
		})
	}
}

// ─── BuildFirstPaymentSnapshot ────────────────────────────────────────────────

// ─── Phase 7 — fee catalog resolution ──────────────────────────────────────────
// (lease-activation-flow design §8.2/§9): FeeCodes resolve to real amounts +
// locale-aware labels when a catalog entry is supplied, instead of the
// zero-amount stub.

// ─── helper ──────────────────────────────────────────────────────────────────

func assertProfileEqual(t *testing.T, want, got rentaldomain.PaymentProfile, msg string) {
	t.Helper()

	if got.Basis != want.Basis {
		t.Errorf("%s: Basis = %q, want %q", msg, got.Basis, want.Basis)
	}
	if got.Frequency != want.Frequency {
		t.Errorf("%s: Frequency = %q, want %q", msg, got.Frequency, want.Frequency)
	}
	if got.DueDay != want.DueDay {
		t.Errorf("%s: DueDay = %d, want %d", msg, got.DueDay, want.DueDay)
	}
	if got.DueDayOverflow != want.DueDayOverflow {
		t.Errorf("%s: DueDayOverflow = %q, want %q", msg, got.DueDayOverflow, want.DueDayOverflow)
	}
	if got.FirstPayment.DepositMonths != want.FirstPayment.DepositMonths {
		t.Errorf("%s: FirstPayment.DepositMonths = %d, want %d",
			msg, got.FirstPayment.DepositMonths, want.FirstPayment.DepositMonths)
	}
}

// ─── Resolve — L1 country tier (G5) ───────────────────────────────────────────

// TestResolve_CountryOverridesPlatform verifies the L1 country pack overrides
// the L0 platform default when no tenant/lease override is present.
func TestResolve_CountryOverridesPlatform(t *testing.T) {
	t.Parallel()

	r := newResolver()
	countryOverride := rentaldomain.PaymentProfile{
		DueDay:    25,
		Frequency: rentaldomain.PaymentFrequencyQuarterly,
	}

	got := r.Resolve(defaultProfile(), profilePtr(countryOverride), nil, nil)

	if got.DueDay != 25 {
		t.Errorf("DueDay = %d, want 25 (from country pack)", got.DueDay)
	}
	if got.Frequency != rentaldomain.PaymentFrequencyQuarterly {
		t.Errorf("Frequency = %q, want %q (from country pack)", got.Frequency, rentaldomain.PaymentFrequencyQuarterly)
	}
	// Unset country fields inherit from platform.
	if got.Basis != rentaldomain.BillingBasisAdvance {
		t.Errorf("Basis = %q, want %q (inherited from platform)", got.Basis, rentaldomain.BillingBasisAdvance)
	}
}

// TestResolve_TenantOverridesCountry verifies the L2 tenant override wins over
// the L1 country pack for the same field, while a field only the country sets
// still survives (per-field, not whole-object, precedence).
func TestResolve_TenantOverridesCountry(t *testing.T) {
	t.Parallel()

	r := newResolver()
	countryOverride := rentaldomain.PaymentProfile{
		DueDay:    25, // only the country sets this
		Frequency: rentaldomain.PaymentFrequencyQuarterly,
	}
	tenantOverride := rentaldomain.PaymentProfile{
		Frequency: rentaldomain.PaymentFrequencyMonthly, // tenant disagrees with country
	}

	got := r.Resolve(defaultProfile(), profilePtr(countryOverride), profilePtr(tenantOverride), nil)

	if got.Frequency != rentaldomain.PaymentFrequencyMonthly {
		t.Errorf("Frequency = %q, want %q (tenant beats country)", got.Frequency, rentaldomain.PaymentFrequencyMonthly)
	}
	if got.DueDay != 25 {
		t.Errorf("DueDay = %d, want 25 (country-only field survives)", got.DueDay)
	}
}

// TestResolve_FullPrecedence verifies the complete L0 < L1 < L2 < L3 ordering:
// each tier overrides the one below for the field it sets, and the lease (L3)
// has the final say.
func TestResolve_FullPrecedence(t *testing.T) {
	t.Parallel()

	r := newResolver()
	country := rentaldomain.PaymentProfile{DueDay: 10, FirstPayment: rentaldomain.FirstPaymentConfig{DepositMonths: 1}}
	tenant := rentaldomain.PaymentProfile{DueDay: 20, FirstPayment: rentaldomain.FirstPaymentConfig{DepositMonths: 2}}
	lease := rentaldomain.PaymentProfile{DueDay: 28}

	got := r.Resolve(defaultProfile(), profilePtr(country), profilePtr(tenant), profilePtr(lease))

	if got.DueDay != 28 {
		t.Errorf("DueDay = %d, want 28 (lease L3 wins)", got.DueDay)
	}
	// DepositMonths: lease doesn't set it → tenant (L2) wins over country (L1).
	if got.FirstPayment.DepositMonths != 2 {
		t.Errorf("DepositMonths = %d, want 2 (tenant beats country; lease unset)", got.FirstPayment.DepositMonths)
	}
}
