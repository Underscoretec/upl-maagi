package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "maagi/internal/modules/tax/domain"
	shared "maagi/internal/shared/domain"
)

// The matrix of the product owner (2026, income-producing property, base = fiscal rental value):
// individual 3% + 9% = 12%; individual enterprise 4% + 11% = 15%; company 4% + 11% = 15%.
func TestRatesMatrix(t *testing.T) {
	rs := ciRuleSet()
	cases := []struct {
		category domain.TaxpayerType
		irf, ipf int
		combined int
	}{
		{tpIndividual, 300, 900, 1200},
		{tpIndividualEnterprise, 400, 1100, 1500},
		{tpLegalEntity, 400, 1100, 1500},
	}
	for _, c := range cases {
		irf, ok := rs.RateFor("irf", string(c.category))
		require.True(t, ok, string(c.category))
		ipf, _ := rs.RateFor("ipf", string(c.category))
		assert.Equal(t, c.irf, irf.RateBps, string(c.category))
		assert.Equal(t, c.ipf, ipf.RateBps, string(c.category))
		combined, ok := rs.CombinedRentalValueBps(string(c.category))
		require.True(t, ok)
		assert.Equal(t, c.combined, combined)
	}
}

func TestIndividualEnterpriseHasNoFallbackToIndividualRates(t *testing.T) {
	rs := ciRuleSet()
	rs.Rates = ciRatesWithout("individual_enterprise")
	_, ok := rs.RateFor("irf", string(tpIndividualEnterprise))
	assert.False(t, ok, "no rate listed for an individual enterprise: no silent fallback")
	_, err := domain.EstimateTax(domain.EstimateInput{
		RuleSet: rs, Classification: tpIndividualEnterprise, AssetHolding: domain.AssetHoldingEnterprise,
		AnnualRentalValue: xof(1_000_000),
	})
	assertFiscalCode(t, err, domain.ErrCodeRateNotFound)
	// DGE and DME pay the company rates: the pack says so.
	for _, c := range []domain.TaxpayerType{tpLargeEnterprise, tpMediumEnterprise} {
		rate, err := rs.TaxpayerCategories.ResolveRateCategory(c, "")
		require.NoError(t, err)
		assert.Equal(t, "legal_entity", rate)
		_, ok = rs.RateFor("irf", rate)
		assert.True(t, ok)
	}
}

func ciRatesWithout(taxpayer string) []domain.RuleRate {
	var out []domain.RuleRate
	for _, r := range ciRates() {
		if r.TaxpayerType != taxpayer {
			out = append(out, r)
		}
	}
	return out
}

func TestResolveRateCategory(t *testing.T) {
	cats := ciCategories()
	type c struct {
		class  domain.TaxpayerType
		hold   domain.AssetHolding
		want   string
		errMsg string
	}
	cases := []c{
		{tpIndividual, domain.AssetHoldingPersonal, "individual", ""},
		{tpIndividual, "", "individual", ""},
		{tpIndividual, domain.AssetHoldingEnterprise, "", domain.ErrCodeEnterpriseAssetNeedsEnterprise},
		{tpIndividualEnterprise, domain.AssetHoldingEnterprise, "individual_enterprise", ""},
		{tpIndividualEnterprise, domain.AssetHoldingPersonal, "individual", ""},
		{tpIndividualEnterprise, "", "", domain.ErrCodeAssetHoldingRequired},
		{tpLegalEntity, domain.AssetHoldingEnterprise, "legal_entity", ""},
		{tpLegalEntity, "", "legal_entity", ""},
		{tpLegalEntity, domain.AssetHoldingPersonal, "", domain.ErrCodePersonalAssetCompanyTaxpayer},
		{tpLargeEnterprise, domain.AssetHoldingEnterprise, "legal_entity", ""},
		{tpMediumEnterprise, domain.AssetHoldingPersonal, "", domain.ErrCodePersonalAssetCompanyTaxpayer},
		{domain.TaxpayerTypeUnknown, domain.AssetHoldingPersonal, "", domain.ErrCodeTaxpayerTypeRequired},
		{"martian", domain.AssetHoldingPersonal, "", domain.ErrCodeInvalidTaxpayerType},
		{tpIndividual, "everything", "", domain.ErrCodeInvalidAssetHolding},
	}
	for _, tc := range cases {
		got, err := cats.ResolveRateCategory(tc.class, tc.hold)
		if tc.errMsg != "" {
			assertFiscalCode(t, err, tc.errMsg)
			continue
		}
		require.NoError(t, err, "%s/%s", tc.class, tc.hold)
		assert.Equal(t, tc.want, got, "%s/%s", tc.class, tc.hold)
	}
}

func TestEstimateTax_UsesClassificationAndHolding(t *testing.T) {
	rs := ciRuleSet()
	in := func(c domain.TaxpayerType, h domain.AssetHolding) domain.EstimateInput {
		return domain.EstimateInput{RuleSet: rs, Classification: c, AssetHolding: h, AnnualRentalValue: xof(7_200_000)}
	}

	// An individual enterprise: enterprise assets at 15%, personal assets at the individual 12%.
	est, err := domain.EstimateTax(in(tpIndividualEnterprise, domain.AssetHoldingEnterprise))
	require.NoError(t, err)
	assert.Equal(t, "individual_enterprise", est.RateCategory)
	assert.Equal(t, int64(1_080_000), est.Total.Amount)

	est, err = domain.EstimateTax(in(tpIndividualEnterprise, domain.AssetHoldingPersonal))
	require.NoError(t, err)
	assert.Equal(t, "individual", est.RateCategory)
	assert.Equal(t, int64(864_000), est.Total.Amount)

	// A missing or inconsistent input never produces a guessed amount: the estimate says what is wrong.
	_, err = domain.EstimateTax(in(tpIndividualEnterprise, ""))
	assertFiscalCode(t, err, domain.ErrCodeAssetHoldingRequired)
	_, err = domain.EstimateTax(in(tpIndividual, domain.AssetHoldingEnterprise))
	assertFiscalCode(t, err, domain.ErrCodeEnterpriseAssetNeedsEnterprise)
	_, err = domain.EstimateTax(in(tpLegalEntity, domain.AssetHoldingPersonal))
	assertFiscalCode(t, err, domain.ErrCodePersonalAssetCompanyTaxpayer)
	_, err = domain.EstimateTax(in(domain.TaxpayerTypeUnknown, domain.AssetHoldingPersonal))
	assertFiscalCode(t, err, domain.ErrCodeTaxpayerTypeRequired)
}

func TestLegalIdentityLimitsTheClassification(t *testing.T) {
	cats := ciCategories()
	// A natural person can be an individual, an individual enterprise, or a company-type taxpayer.
	for _, c := range []domain.TaxpayerType{tpIndividual, tpIndividualEnterprise, tpLegalEntity} {
		assert.NoError(t, cats.ValidateProfile(c, "", "individual"), string(c))
	}
	// A legal entity (joint tenancy included) cannot be an individual or an individual enterprise.
	for _, ot := range []string{"company", "trust", "partnership", "joint_tenancy"} {
		assertFiscalCode(t, cats.ValidateProfile(tpIndividual, "", ot), domain.ErrCodeClassificationLegalIdentity)
		assertFiscalCode(t, cats.ValidateProfile(tpIndividualEnterprise, "", ot), domain.ErrCodeClassificationLegalIdentity)
		assert.NoError(t, cats.ValidateProfile(tpLegalEntity, "", ot))
		assert.NoError(t, cats.ValidateProfile(tpLargeEnterprise, "", ot))
	}
	// An owner without a known type is not blocked.
	assert.NoError(t, cats.ValidateProfile(tpIndividualEnterprise, "", ""))
}

func TestDefaultAssetHoldingAndValidation(t *testing.T) {
	cats := ciCategories()
	assert.Equal(t, domain.AssetHoldingEnterprise, cats.DefaultAssetHolding(tpLegalEntity))
	assert.Equal(t, domain.AssetHoldingEnterprise, cats.DefaultAssetHolding(tpLargeEnterprise))
	assert.Equal(t, domain.AssetHoldingEnterprise, cats.DefaultAssetHolding(tpMediumEnterprise))
	assert.Equal(t, domain.AssetHoldingPersonal, cats.DefaultAssetHolding(tpIndividual))
	assert.Equal(t, domain.AssetHolding(""), cats.DefaultAssetHolding(tpIndividualEnterprise), "no default: the entrepreneur chooses")
	assert.Equal(t, domain.AssetHolding(""), cats.DefaultAssetHolding(domain.TaxpayerTypeUnknown))

	// Saving only refuses a value that is not a holding at all; an unset one is fine.
	assert.NoError(t, domain.ValidateAssetHolding(""))
	assert.NoError(t, domain.ValidateAssetHolding(domain.AssetHoldingPersonal))
	assert.NoError(t, domain.ValidateAssetHolding(domain.AssetHoldingEnterprise))
	assertFiscalCode(t, domain.ValidateAssetHolding("x"), domain.ErrCodeInvalidAssetHolding)
}

func TestPrefillClassification(t *testing.T) {
	tenant, owner, user := shared.NewID(), shared.NewID(), shared.NewID()
	acct, err := domain.NewPropertyTaxAccount(tenant, owner, user, "CI", nil)
	require.NoError(t, err)

	acct.PrefillClassification(tpLegalEntity)
	assert.Equal(t, tpLegalEntity, acct.TaxpayerType)

	// An unknown owner type pre-fills nothing.
	acct2, _ := domain.NewPropertyTaxAccount(tenant, owner, user, "CI", nil)
	acct2.PrefillClassification(domain.TaxpayerTypeUnknown)
	assert.Equal(t, domain.TaxpayerTypeUnknown, acct2.TaxpayerType)

	// The agency changes it freely.
	ie := tpIndividualEnterprise
	require.NoError(t, acct.SetTaxpayerProfile(ciCategories(), "individual", &ie, nil, nil, user))
	assert.Equal(t, ie, acct.TaxpayerType)
}

func TestOwnerTypeMapsToTheClassification(t *testing.T) {
	cases := map[string]domain.TaxpayerType{
		"individual":            tpIndividual,
		"company":               tpLegalEntity,
		"trust":                 tpLegalEntity,
		"partnership":           tpLegalEntity,
		"joint_tenancy":         tpLegalEntity,          // indivision: a company-like owner with a representative
		"individual_enterprise": tpIndividualEnterprise, // a sole proprietor gets its own category
		"nonprofit":             tpLegalEntity,
		"public_body":           tpLegalEntity,
		"other_organization":    tpLegalEntity,
		"":                      domain.TaxpayerTypeUnknown,
		"martian":               domain.TaxpayerTypeUnknown,
	}
	for in, want := range cases {
		assert.Equal(t, want, ciCategories().DefaultFor(in), in)
	}
}

func TestSCIKindsNeedTheSCILegalForm(t *testing.T) {
	c, ok := ciCategories().Find(tpLegalEntity)
	require.True(t, ok)
	for _, code := range []string{"sci_location", "sci_construction_vente", "sci_copropriete", "sci_gestion"} {
		sub, ok := c.Subcategory(code)
		require.True(t, ok, code)
		assert.True(t, sub.AllowsLegalForm("sci"), code)
		assert.False(t, sub.AllowsLegalForm(""), "%s needs a known legal form", code)
		assert.False(t, sub.AllowsLegalForm("sarl"), code)
	}
	large, ok := ciCategories().Find(tpLargeEnterprise)
	require.True(t, ok)
	sector, ok := large.Subcategory("services")
	require.True(t, ok)
	assert.True(t, sector.AllowsLegalForm(""), "a sector subcategory is for any legal form")
}
