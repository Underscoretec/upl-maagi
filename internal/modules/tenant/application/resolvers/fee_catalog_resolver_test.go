package resolvers

import (
	"context"
	"errors"
	"testing"

	"maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Fakes ───────────────────────────────────────────────────────────────────

type fakeTenantReader struct {
	out domain.LeaseDefaults
	err error
}

func (f fakeTenantReader) GetLeaseDefaults(_ context.Context, _ sharedDomain.ID) (domain.LeaseDefaults, error) {
	return f.out, f.err
}

type fakePackReader struct {
	fees []domain.CatalogFee
	err  error
}

func (f fakePackReader) GetFeeCatalogForTenant(_ context.Context, _ sharedDomain.ID) ([]domain.CatalogFee, error) {
	return f.fees, f.err
}

func (f fakePackReader) GetPaymentProfileForTenant(_ context.Context, _ sharedDomain.ID) (*domain.PaymentProfileSnapshot, error) {
	return nil, nil
}

func (f fakePackReader) GetUISchemasForTenant(_ context.Context, _ sharedDomain.ID) (customizations.UISchemaSet, error) {
	return nil, nil
}

func (f fakePackReader) GetPaymentMethodsForTenant(_ context.Context, _ sharedDomain.ID) (customizations.PaymentMethodSet, error) {
	return nil, nil
}

// ─── Fixtures ────────────────────────────────────────────────────────────────

func fee(code, fr, amount string) domain.CatalogFee {
	return domain.CatalogFee{
		Code:          code,
		Translations:  map[string]string{"fr": fr},
		DefaultAmount: amount,
		Currency:      "XOF",
		DefaultKind:   "fixed",
	}
}

// ─── MergeFeeCatalogByCode tests ─────────────────────────────────────────────

func TestMergeFeeCatalogByCode_OverrideReplacesByCode(t *testing.T) {
	base := []domain.CatalogFee{
		fee("agency_fee", "Frais d'agence", "50000"),
		fee("notary_fee", "Frais de notaire", "30000"),
	}
	override := []domain.CatalogFee{
		fee("agency_fee", "Frais d'agence", "75000"), // amount bumped
	}

	got := MergeFeeCatalogByCode(base, override)
	if len(got) != 2 {
		t.Fatalf("got len=%d, want 2", len(got))
	}
	if got[0].Code != "agency_fee" || got[0].DefaultAmount != "75000" {
		t.Errorf("agency_fee not replaced: got %+v", got[0])
	}
	if got[1].Code != "notary_fee" {
		t.Errorf("notary_fee not preserved: got %+v", got[1])
	}
}

func TestMergeFeeCatalogByCode_NewCodeAppended(t *testing.T) {
	base := []domain.CatalogFee{fee("agency_fee", "Frais d'agence", "50000")}
	override := []domain.CatalogFee{fee("pool_maintenance", "Entretien piscine", "10000")}

	got := MergeFeeCatalogByCode(base, override)
	if len(got) != 2 || got[1].Code != "pool_maintenance" {
		t.Errorf("new code not appended: got %+v", got)
	}
}

func TestMergeFeeCatalogByCode_EmptyOverridePreservesBase(t *testing.T) {
	base := []domain.CatalogFee{fee("agency_fee", "Frais d'agence", "50000")}

	got := MergeFeeCatalogByCode(base, nil)
	if len(got) != 1 || got[0].Code != "agency_fee" {
		t.Errorf("base not preserved: got %+v", got)
	}
}

func TestMergeFeeCatalogByCode_DoesNotMutateInputs(t *testing.T) {
	base := []domain.CatalogFee{fee("agency_fee", "Frais d'agence", "50000")}
	override := []domain.CatalogFee{fee("agency_fee", "Frais d'agence", "99999")}

	_ = MergeFeeCatalogByCode(base, override)

	if base[0].DefaultAmount != "50000" {
		t.Errorf("base mutated: %+v", base[0])
	}
	if override[0].DefaultAmount != "99999" {
		t.Errorf("override mutated: %+v", override[0])
	}
}

// ─── Resolve integration tests ──────────────────────────────────────────────

func TestResolve_NoOverrides_ReturnsPlatformDefault(t *testing.T) {
	platform := []domain.CatalogFee{fee("agency_fee", "Frais d'agence", "50000")}
	r := NewFeeCatalogResolver(
		fakeTenantReader{out: domain.LeaseDefaults{}},
		NoOpCountryPackReader{},
		platform,
	)

	got, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(got) != 1 || got[0].Code != "agency_fee" || got[0].DefaultAmount != "50000" {
		t.Errorf("got %+v, want platform default unchanged", got)
	}
}

func TestResolve_TenantOverridesAmount(t *testing.T) {
	platform := []domain.CatalogFee{
		fee("agency_fee", "Frais d'agence", "50000"),
		fee("notary_fee", "Frais de notaire", "30000"),
	}
	tenant := domain.LeaseDefaults{
		FeeCatalog: []domain.CatalogFee{
			fee("agency_fee", "Frais d'agence", "75000"),
		},
	}
	r := NewFeeCatalogResolver(fakeTenantReader{out: tenant}, NoOpCountryPackReader{}, platform)

	got, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got[0].DefaultAmount != "75000" {
		t.Errorf("agency_fee not overridden by tenant: got %+v", got[0])
	}
	if got[1].Code != "notary_fee" || got[1].DefaultAmount != "30000" {
		t.Errorf("notary_fee not preserved: got %+v", got[1])
	}
}

func TestResolve_TenantAddsCustomCode(t *testing.T) {
	platform := []domain.CatalogFee{fee("agency_fee", "Frais d'agence", "50000")}
	tenant := domain.LeaseDefaults{
		FeeCatalog: []domain.CatalogFee{
			fee("pool_maintenance", "Entretien piscine", "10000"),
		},
	}
	r := NewFeeCatalogResolver(fakeTenantReader{out: tenant}, NoOpCountryPackReader{}, platform)

	got, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got len=%d, want 2", len(got))
	}
	codes := []string{got[0].Code, got[1].Code}
	if codes[0] != "agency_fee" || codes[1] != "pool_maintenance" {
		t.Errorf("ordering wrong: got %v, want [agency_fee, pool_maintenance]", codes)
	}
}

func TestResolve_CountryPackContributesL1(t *testing.T) {
	platform := []domain.CatalogFee{} // empty L0
	packFees := []domain.CatalogFee{
		fee("agency_fee", "Frais d'agence", "50000"),
		fee("notary_fee", "Frais de notaire", "30000"),
	}
	r := NewFeeCatalogResolver(
		fakeTenantReader{out: domain.LeaseDefaults{}},
		fakePackReader{fees: packFees},
		platform,
	)

	got, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("L1 not contributed: got %+v", got)
	}
}

func TestResolve_TenantOverridesPackEntry(t *testing.T) {
	// L0: empty. L1 (pack): agency_fee=50000. L2 (tenant): agency_fee=75000.
	// Expect L2 to win.
	r := NewFeeCatalogResolver(
		fakeTenantReader{out: domain.LeaseDefaults{
			FeeCatalog: []domain.CatalogFee{fee("agency_fee", "Frais d'agence", "75000")},
		}},
		fakePackReader{fees: []domain.CatalogFee{fee("agency_fee", "Frais d'agence", "50000")}},
		nil,
	)

	got, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(got) != 1 || got[0].DefaultAmount != "75000" {
		t.Errorf("tenant L2 should override pack L1: got %+v", got)
	}
}

func TestResolve_TenantErrorPropagates(t *testing.T) {
	r := NewFeeCatalogResolver(
		fakeTenantReader{err: errors.New("db-down")},
		NoOpCountryPackReader{},
		nil,
	)
	_, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err == nil {
		t.Fatal("expected error from tenant reader, got nil")
	}
}

func TestResolve_PackErrorPropagates(t *testing.T) {
	r := NewFeeCatalogResolver(
		fakeTenantReader{out: domain.LeaseDefaults{}},
		fakePackReader{err: errors.New("pack-store-down")},
		nil,
	)
	_, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err == nil {
		t.Fatal("expected error from pack reader, got nil")
	}
}

func TestResolve_NilPackReader_DefaultsToNoOp(t *testing.T) {
	// Passing nil should not panic — constructor swaps in NoOpCountryPackReader.
	r := NewFeeCatalogResolver(fakeTenantReader{out: domain.LeaseDefaults{}}, nil, nil)
	if _, err := r.Resolve(context.Background(), sharedDomain.ID{}); err != nil {
		t.Fatalf("Resolve with nil pack reader: %v", err)
	}
}
