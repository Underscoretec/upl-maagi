package modules

// CFG.v2 — unit coverage for leaseCompositionAdapter.PreviewCountryFirstInvoice:
// the platform-admin country first-invoice simulator composes from L0→L1 only
// (no tenant), reusing the same pure composition engine as the tenant previewer.
// Provenance must collapse to platform|country; scope must be "country".

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
)

// fakeCountryByCodeReader is a two-method fake for countryPackByCodeReader.
type fakeCountryByCodeReader struct {
	profile *tenantDomain.PaymentProfileSnapshot
	fees    []tenantDomain.CatalogFee
	err     error
}

func (f *fakeCountryByCodeReader) GetPaymentProfileForCountry(_ context.Context, _ string) (*tenantDomain.PaymentProfileSnapshot, error) {
	return f.profile, f.err
}

func (f *fakeCountryByCodeReader) GetFeeCatalogForCountry(_ context.Context, _ string) ([]tenantDomain.CatalogFee, error) {
	return f.fees, f.err
}

func ciCountrySnapshot() *tenantDomain.PaymentProfileSnapshot {
	return &tenantDomain.PaymentProfileSnapshot{
		Basis:          "advance",
		Frequency:      "monthly",
		DueDay:         5,
		DueDayOverflow: "clamp",
		FirstPayment: tenantDomain.FirstPaymentConfigSnapshot{
			DepositMonths: 2,
			FeeCodes:      []string{"agency_fee"},
		},
	}
}

func ciCountryFees() []tenantDomain.CatalogFee {
	return []tenantDomain.CatalogFee{{
		Code: "agency_fee", Translations: map[string]string{"fr": "Frais d'agence"},
		DefaultAmount: "50000", Currency: "XOF", DefaultKind: "fixed",
	}}
}

func assertPlatformOrCountryProvenance(t *testing.T, out *financialServices.FirstInvoicePreview) {
	t.Helper()
	for _, pr := range out.ProfileRules {
		assert.Contains(t, []string{"platform", "country"}, pr.Level, "profile rule %q level", pr.Name)
	}
	for _, fr := range out.FeeRules {
		assert.Contains(t, []string{"platform", "country"}, fr.Level, "fee rule %q level", fr.Code)
	}
}

func newCountrySimAdapter(reader countryPackByCodeReader) *leaseCompositionAdapter {
	return &leaseCompositionAdapter{
		settings:      rentalServices.NewLeaseSettingsResolver(),
		countryByCode: reader,
	}
}

func TestPreviewCountryFirstInvoice_RulesOnly(t *testing.T) {
	a := newCountrySimAdapter(&fakeCountryByCodeReader{profile: ciCountrySnapshot(), fees: ciCountryFees()})

	out, err := a.PreviewCountryFirstInvoice(context.Background(), "CI", 0, "XOF", "residential", "")
	require.NoError(t, err)
	require.NotNil(t, out)

	assert.True(t, out.RulesOnly, "rent=0 → rules-only")
	assert.Equal(t, "country", out.Scope)
	assert.NotEmpty(t, out.ProfileRules)
	assert.NotEmpty(t, out.FeeRules)
	assert.Empty(t, out.Lines, "rules-only has no computed lines")
	assert.Zero(t, out.TotalMinor)
	assertPlatformOrCountryProvenance(t, out)

	// The country pack set the agency fee → it carries country provenance.
	var sawCountryFee bool
	for _, fr := range out.FeeRules {
		if fr.Code == "agency_fee" && fr.Level == "country" {
			sawCountryFee = true
		}
	}
	assert.True(t, sawCountryFee, "agency_fee should be tagged country (defined by the pack)")
}

func TestPreviewCountryFirstInvoice_WithRent(t *testing.T) {
	a := newCountrySimAdapter(&fakeCountryByCodeReader{profile: ciCountrySnapshot(), fees: ciCountryFees()})

	out, err := a.PreviewCountryFirstInvoice(context.Background(), "CI", 150_000, "XOF", "residential", "")
	require.NoError(t, err)
	require.NotNil(t, out)

	assert.False(t, out.RulesOnly)
	assert.Equal(t, "country", out.Scope)
	assert.NotEmpty(t, out.Lines, "with a rent the composition produces lines (deposit + fees)")
	assert.Positive(t, out.TotalMinor)
	assertPlatformOrCountryProvenance(t, out)
}

func TestPreviewCountryFirstInvoice_NilPack_PlatformDefaultsOnly(t *testing.T) {
	// No country pack for this code → compose from L0 platform defaults only; every profile rule is platform.
	a := newCountrySimAdapter(&fakeCountryByCodeReader{profile: nil, fees: nil})

	out, err := a.PreviewCountryFirstInvoice(context.Background(), "ZZ", 0, "XOF", "residential", "")
	require.NoError(t, err)
	require.NotNil(t, out)
	assert.Equal(t, "country", out.Scope)
	for _, pr := range out.ProfileRules {
		assert.Equal(t, "platform", pr.Level, "with no pack, profile rule %q must be platform", pr.Name)
	}
}

func TestPreviewCountryFirstInvoice_NilReader_DoesNotPanic(t *testing.T) {
	a := newCountrySimAdapter(nil)
	out, err := a.PreviewCountryFirstInvoice(context.Background(), "CI", 0, "XOF", "residential", "")
	require.NoError(t, err)
	require.NotNil(t, out)
	assert.Equal(t, "country", out.Scope)
}
