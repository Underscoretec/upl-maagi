package services_test

import (
	"fmt"
	"testing"

	"maagi/internal/modules/rental/application/services"
	rentaldomain "maagi/internal/modules/rental/domain"
	shareddomain "maagi/internal/shared/domain"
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

func TestBuildFirstPaymentSnapshot_HappyPath(t *testing.T) {
	t.Parallel()

	profile := rentaldomain.DefaultPaymentProfile()
	profile.FirstPayment.FeeCodes = []string{"agency_fee"}

	rent, err := shareddomain.NewMoney(150000, "XOF")
	if err != nil {
		t.Fatalf("NewMoney: %v", err)
	}
	deposit := shareddomain.NewMoneyFromMinorUnits(rent.Amount*int64(profile.FirstPayment.DepositMonths), rent.Currency)

	snapshot := services.BuildFirstPaymentSnapshot(profile, rent, deposit, "fr", nil)

	// Must contain the required keys.
	if _, ok := snapshot["deposit_months"]; !ok {
		t.Error("snapshot missing 'deposit_months'")
	}
	if _, ok := snapshot["prepaid_rent_months_resolved"]; !ok {
		t.Error("snapshot missing 'prepaid_rent_months_resolved'")
	}
	if _, ok := snapshot["monthly_rent"]; !ok {
		t.Error("snapshot missing 'monthly_rent'")
	}
	if _, ok := snapshot["currency"]; !ok {
		t.Error("snapshot missing 'currency'")
	}
	if _, ok := snapshot["fees"]; !ok {
		t.Error("snapshot missing 'fees'")
	}

	// deposit_months must match profile.
	if snapshot["deposit_months"] != profile.FirstPayment.DepositMonths {
		t.Errorf("snapshot deposit_months = %v, want %d",
			snapshot["deposit_months"], profile.FirstPayment.DepositMonths)
	}

	// prepaid_rent_months_resolved must match cadence default (monthly → 1).
	if snapshot["prepaid_rent_months_resolved"] != 1 {
		t.Errorf("snapshot prepaid_rent_months_resolved = %v, want 1", snapshot["prepaid_rent_months_resolved"])
	}

	// currency must match rent.
	if snapshot["currency"] != "XOF" {
		t.Errorf("snapshot currency = %v, want XOF", snapshot["currency"])
	}

	// monthly_rent must carry the correct amount string.
	rentMap, ok := snapshot["monthly_rent"].(map[string]any)
	if !ok {
		t.Fatalf("monthly_rent is not a map: %T", snapshot["monthly_rent"])
	}
	wantAmount := fmt.Sprintf("%d", rent.Amount)
	if rentMap["amount"] != wantAmount {
		t.Errorf("monthly_rent.amount = %v, want %q", rentMap["amount"], wantAmount)
	}

	// fees must contain a stub entry for agency_fee.
	fees, ok := snapshot["fees"].([]services.FirstPaymentSnapshotFee)
	if !ok {
		t.Fatalf("fees is not []FirstPaymentSnapshotFee: %T", snapshot["fees"])
	}
	if len(fees) != 1 {
		t.Fatalf("fees len = %d, want 1", len(fees))
	}
	if fees[0].Code != "agency_fee" {
		t.Errorf("fees[0].Code = %q, want %q", fees[0].Code, "agency_fee")
	}
}

func TestBuildFirstPaymentSnapshot_NoFees(t *testing.T) {
	t.Parallel()

	profile := rentaldomain.DefaultPaymentProfile()
	// Default has empty FeeCodes.

	rent, _ := shareddomain.NewMoney(200000, "XOF")
	deposit := shareddomain.NewMoneyFromMinorUnits(rent.Amount*int64(profile.FirstPayment.DepositMonths), rent.Currency)

	snapshot := services.BuildFirstPaymentSnapshot(profile, rent, deposit, "en", nil)

	fees, ok := snapshot["fees"].([]services.FirstPaymentSnapshotFee)
	if !ok {
		t.Fatalf("fees unexpected type: %T", snapshot["fees"])
	}
	if len(fees) != 0 {
		t.Errorf("expected empty fees slice, got %d entries", len(fees))
	}
}

func TestBuildFirstPaymentSnapshot_PrepaidRentMonthsExplicit(t *testing.T) {
	t.Parallel()

	profile := rentaldomain.DefaultPaymentProfile()
	v := 3
	profile.FirstPayment.PrepaidRentMonths = &v

	rent, _ := shareddomain.NewMoney(100000, "XOF")
	deposit := shareddomain.NewMoneyFromMinorUnits(rent.Amount*int64(profile.FirstPayment.DepositMonths), rent.Currency)

	snapshot := services.BuildFirstPaymentSnapshot(profile, rent, deposit, "fr", nil)

	if snapshot["prepaid_rent_months_resolved"] != 3 {
		t.Errorf("prepaid_rent_months_resolved = %v, want 3", snapshot["prepaid_rent_months_resolved"])
	}
}

// ─── Phase 7 — fee catalog resolution ──────────────────────────────────────────
// (lease-activation-flow design §8.2/§9): FeeCodes resolve to real amounts +
// locale-aware labels when a catalog entry is supplied, instead of the
// zero-amount stub.

func TestBuildFirstPaymentLineItems_FeeCatalog_Fixed(t *testing.T) {
	t.Parallel()

	profile := rentaldomain.DefaultPaymentProfile()
	profile.FirstPayment.FeeCodes = []string{"agency_fee"}

	rent, _ := shareddomain.NewMoney(150000, "XOF")
	deposit := shareddomain.NewMoneyFromMinorUnits(rent.Amount*int64(profile.FirstPayment.DepositMonths), rent.Currency)

	catalog := map[string]services.FeeCatalogEntry{
		"agency_fee": {
			Code:          "agency_fee",
			Translations:  map[string]string{"fr": "Frais d'agence", "en": "Agency fee"},
			DefaultAmount: "50000",
			Currency:      "XOF",
			DefaultKind:   "fixed",
		},
	}

	items := services.BuildFirstPaymentLineItems(profile, rent, deposit, 0, "fr", catalog)

	var feeLine *rentaldomain.LineItem
	for i := range items {
		if items[i].Code == "fee:agency_fee" {
			feeLine = &items[i]
		}
	}
	if feeLine == nil {
		t.Fatalf("expected a fee:agency_fee line item, got %+v", items)
	}
	if feeLine.Amount != 50000 {
		t.Errorf("fixed fee amount = %d, want 50000", feeLine.Amount)
	}
	if feeLine.Label != "Frais d'agence" {
		t.Errorf("fixed fee label = %q, want %q", feeLine.Label, "Frais d'agence")
	}
}

func TestBuildFirstPaymentLineItems_FeeCatalog_PercentOfMonthlyRent(t *testing.T) {
	t.Parallel()

	profile := rentaldomain.DefaultPaymentProfile()
	profile.FirstPayment.FeeCodes = []string{"commission"}

	rent, _ := shareddomain.NewMoney(150000, "XOF")
	deposit := shareddomain.NewMoneyFromMinorUnits(rent.Amount*int64(profile.FirstPayment.DepositMonths), rent.Currency)

	catalog := map[string]services.FeeCatalogEntry{
		"commission": {
			Code:          "commission",
			Translations:  map[string]string{"en": "Commission"},
			DefaultAmount: "1000", // 1000 bp = 10%
			Currency:      "XOF",
			DefaultKind:   "percent_of_monthly_rent",
		},
	}

	items := services.BuildFirstPaymentLineItems(profile, rent, deposit, 0, "en", catalog)

	var feeLine *rentaldomain.LineItem
	for i := range items {
		if items[i].Code == "fee:commission" {
			feeLine = &items[i]
		}
	}
	if feeLine == nil {
		t.Fatalf("expected a fee:commission line item, got %+v", items)
	}
	wantAmount := int64(15000) // 10% of 150000
	if feeLine.Amount != wantAmount {
		t.Errorf("percent_of_monthly_rent fee amount = %d, want %d", feeLine.Amount, wantAmount)
	}
	if feeLine.Label != "Commission" {
		t.Errorf("fee label = %q, want %q", feeLine.Label, "Commission")
	}
}

func TestBuildFirstPaymentLineItems_FeeCatalog_UnknownCodeFallsBackToStub(t *testing.T) {
	t.Parallel()

	profile := rentaldomain.DefaultPaymentProfile()
	profile.FirstPayment.FeeCodes = []string{"not_in_catalog"}

	rent, _ := shareddomain.NewMoney(150000, "XOF")
	deposit := shareddomain.NewMoneyFromMinorUnits(rent.Amount*int64(profile.FirstPayment.DepositMonths), rent.Currency)

	items := services.BuildFirstPaymentLineItems(profile, rent, deposit, 0, "fr", map[string]services.FeeCatalogEntry{})

	var feeLine *rentaldomain.LineItem
	for i := range items {
		if items[i].Code == "fee:not_in_catalog" {
			feeLine = &items[i]
		}
	}
	if feeLine == nil {
		t.Fatalf("expected a fee:not_in_catalog line item, got %+v", items)
	}
	if feeLine.Amount != 0 {
		t.Errorf("unresolved fee amount = %d, want 0 (stub fallback)", feeLine.Amount)
	}
	if feeLine.Label != "not_in_catalog" {
		t.Errorf("unresolved fee label = %q, want code as fallback", feeLine.Label)
	}
}

func TestBuildFirstPaymentSnapshot_FeeCatalog_ResolvesAmountAndLabel(t *testing.T) {
	t.Parallel()

	profile := rentaldomain.DefaultPaymentProfile()
	profile.FirstPayment.FeeCodes = []string{"agency_fee"}

	rent, _ := shareddomain.NewMoney(150000, "XOF")
	deposit := shareddomain.NewMoneyFromMinorUnits(rent.Amount*int64(profile.FirstPayment.DepositMonths), rent.Currency)

	catalog := map[string]services.FeeCatalogEntry{
		"agency_fee": {
			Code:          "agency_fee",
			Translations:  map[string]string{"fr": "Frais d'agence", "en": "Agency fee"},
			DefaultAmount: "50000",
			Currency:      "XOF",
			DefaultKind:   "fixed",
		},
	}

	snapshot := services.BuildFirstPaymentSnapshot(profile, rent, deposit, "fr", catalog)

	fees, ok := snapshot["fees"].([]services.FirstPaymentSnapshotFee)
	if !ok {
		t.Fatalf("fees is not []FirstPaymentSnapshotFee: %T", snapshot["fees"])
	}
	if len(fees) != 1 {
		t.Fatalf("fees len = %d, want 1", len(fees))
	}
	if fees[0].Amount != "50000" {
		t.Errorf("fees[0].Amount = %q, want %q", fees[0].Amount, "50000")
	}
	if fees[0].LabelResolved != "Frais d'agence" {
		t.Errorf("fees[0].LabelResolved = %q, want %q", fees[0].LabelResolved, "Frais d'agence")
	}
}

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
