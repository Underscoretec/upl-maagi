package domain_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "maagi/internal/modules/tax/domain"
)

// The shipped Côte d'Ivoire pack resolves for every year with its taxpayer categories, and every category
// points at a declaration window, an instalment split and rates of that year.
func TestCIPackResolvesWithTaxpayerCategories(t *testing.T) {
	loadCIPack()
	require.NoError(t, domain.ValidateCatalog(ciPack.Catalog))
	for _, year := range []int{2025, 2026, 2027} {
		rs, err := domain.ResolveRuleSet(ciPack.Catalog, ciPack.Context, "CI", year)
		require.NoError(t, err, year)
		codes := []string{}
		for _, c := range rs.TaxpayerCategories {
			codes = append(codes, c.Code)
		}
		assert.Equal(t, []string{"individual", "individual_enterprise", "legal_entity", "large_enterprise", "medium_enterprise"}, codes)
		found := false
		for _, b := range rs.Basis {
			found = found || b.RuleKey == domain.RuleKeyTaxpayerCategories
		}
		assert.True(t, found, "the categories entry is part of the basis")
		large, _ := rs.TaxpayerCategories.Find(tpLargeEnterprise)
		assert.Equal(t, "Grande entreprise", large.Label("fr"))
		assert.Equal(t, "Large enterprise", large.Label("de"), "English when the language has no label")
	}
}

// A second country with its own categories works without code changes: its codes, its windows, its
// instalments and its rates come from its pack.
func TestAnotherCountrysCategoriesNeedNoCode(t *testing.T) {
	cats := domain.TaxpayerCategories{
		{Code: "resident", Labels: map[string]string{"en": "Resident"}, DefaultFor: domain.LegalIdentityNaturalPerson,
			LegalIdentities:     []string{domain.LegalIdentityNaturalPerson},
			DeclarationCategory: "persons", InstalmentCategory: "persons",
			RateCategories: map[domain.AssetHolding]string{domain.AssetHoldingPersonal: "persons"}, DefaultAssetHolding: domain.AssetHoldingPersonal},
		{Code: "corporation", Labels: map[string]string{"en": "Corporation"}, DefaultFor: domain.LegalIdentityLegalEntity,
			Subcategories:       []domain.TaxpayerSubcategory{{Code: "bank", DeclarationCategory: "banks"}},
			DeclarationCategory: "companies", InstalmentCategory: "companies",
			RateCategories: map[domain.AssetHolding]string{domain.AssetHoldingEnterprise: "companies"}, DefaultAssetHolding: domain.AssetHoldingEnterprise},
	}
	assert.Equal(t, domain.TaxpayerType("resident"), cats.DefaultFor("individual"))
	assert.Equal(t, domain.TaxpayerType("corporation"), cats.DefaultFor("trust"))
	w, ok := cats.DeclarationCategoryFor("corporation", "bank")
	assert.True(t, ok)
	assert.Equal(t, "banks", w)
	rate, err := cats.ResolveRateCategory("corporation", "")
	require.NoError(t, err)
	assert.Equal(t, "companies", rate)
	// Côte d'Ivoire's codes mean nothing there.
	assertFiscalCode(t, cats.ValidateProfile(tpLegalEntity, "", "company"), domain.ErrCodeInvalidTaxpayerType)
	assertFiscalCode(t, cats.ValidateProfile("resident", "", "company"), domain.ErrCodeClassificationLegalIdentity)

	rs := &domain.RuleSet{ID: "xx-2027", FiscalYear: 2027, EffectiveFrom: "2027-01-01", VerificationStatus: domain.VerificationUnverified,
		Categories: []domain.RuleCategory{{Code: "land_tax"}},
		Rates: []domain.RuleRate{
			{Category: "land_tax", TaxpayerType: "persons", RateBps: 100, Base: domain.BaseAnnualRentalValue},
			{Category: "land_tax", TaxpayerType: "companies", RateBps: 200, Base: domain.BaseAnnualRentalValue},
		},
		Calendar: domain.RuleCalendar{
			DeclarationWindows: []domain.DeclarationWindow{
				{TaxpayerCategory: "persons", Start: "2027-03-01", End: "2027-03-31"},
				{TaxpayerCategory: "companies", Start: "2027-04-01", End: "2027-04-30"},
				{TaxpayerCategory: "banks", Start: "2027-02-01", End: "2027-02-28"},
			},
			InstalmentSplits: []domain.InstalmentSplit{
				{TaxpayerCategory: "persons", Percentages: []int{100}, Dates: []string{"2027-06-30"}},
				{TaxpayerCategory: "companies", Percentages: []int{100}, Dates: []string{"2027-06-30"}},
			},
		},
		TaxpayerCategories: cats,
	}
	require.NoError(t, rs.Validate())
	est, err := domain.EstimateTax(domain.EstimateInput{RuleSet: rs, Classification: "corporation", AnnualRentalValue: xof(1_000_000)})
	require.NoError(t, err)
	assert.Equal(t, "companies", est.RateCategory)
	assert.Equal(t, int64(20_000), est.Total.Amount)
}

// A rule set whose categories point at a window, a split or rates the year does not have is invalid.
func TestTaxpayerCategoriesMustMatchTheYear(t *testing.T) {
	loadCIPack()
	base, err := domain.ResolveRuleSet(ciPack.Catalog, ciPack.Context, "CI", 2027)
	require.NoError(t, err)
	mutate := func(f func(c *domain.TaxpayerCategory)) *domain.RuleSet {
		rs := *base
		rs.TaxpayerCategories = append(domain.TaxpayerCategories{}, base.TaxpayerCategories...)
		c := rs.TaxpayerCategories[0]
		c.RateCategories = map[domain.AssetHolding]string{}
		for k, v := range base.TaxpayerCategories[0].RateCategories {
			c.RateCategories[k] = v
		}
		f(&c)
		rs.TaxpayerCategories[0] = c
		return &rs
	}
	assertFiscalCode(t, mutate(func(c *domain.TaxpayerCategory) { c.DeclarationCategory = "nowhere" }).Validate(), domain.ErrCodeInvalidCalendar)
	assertFiscalCode(t, mutate(func(c *domain.TaxpayerCategory) { c.InstalmentCategory = "nowhere" }).Validate(), domain.ErrCodeInvalidCalendar)
	assertFiscalCode(t, mutate(func(c *domain.TaxpayerCategory) { c.RateCategories[domain.AssetHoldingPersonal] = "nobody" }).Validate(), domain.ErrCodeInvalidCalendar)
	assertFiscalCode(t, mutate(func(c *domain.TaxpayerCategory) { c.DefaultAssetHolding = domain.AssetHoldingEnterprise }).Validate(), domain.ErrCodeInvalidCatalog)
}

func TestTaxpayerCategoriesEntryValidation(t *testing.T) {
	entry := func(cats any) domain.CatalogEntry {
		raw, _ := json.Marshal(map[string]any{"categories": cats})
		return domain.CatalogEntry{ID: "x.categories.v1", RuleKey: domain.RuleKeyTaxpayerCategories, Value: raw,
			EffectiveFromFiscalYear: 2027, Version: 1, Source: "law", VerificationStatus: domain.VerificationUnverified}
	}
	ok := map[string]any{"code": "resident", "declaration_category": "persons", "instalment_category": "persons",
		"rate_categories": map[string]string{"personal": "persons"}}
	require.NoError(t, entry([]any{ok}).Validate())

	bad := []map[string]any{
		{"code": "Resident!", "declaration_category": "p", "instalment_category": "p", "rate_categories": map[string]string{"personal": "p"}},
		{"code": "resident", "instalment_category": "p", "rate_categories": map[string]string{"personal": "p"}},
		{"code": "resident", "declaration_category": "p", "instalment_category": "p", "rate_categories": map[string]string{"rented": "p"}},
		{"code": "resident", "declaration_category": "p", "instalment_category": "p", "rate_categories": map[string]string{"personal": "p"}, "legal_identities": []string{"robot"}},
		{"code": "resident", "declaration_category": "p", "instalment_category": "p", "rate_categories": map[string]string{"personal": "p"},
			"legal_identities": []string{"natural_person"}, "default_for": "legal_entity"},
		{"code": "resident", "declaration_category": "p", "instalment_category": "p", "rate_categories": map[string]string{"personal": "p"},
			"subcategories": []map[string]any{{"code": "a"}}},
	}
	for _, c := range bad {
		assertFiscalCode(t, entry([]any{c}).Validate(), domain.ErrCodeInvalidCatalog)
	}
	assertFiscalCode(t, entry([]any{}).Validate(), domain.ErrCodeInvalidCatalog)
	assertFiscalCode(t, entry([]any{ok, ok}).Validate(), domain.ErrCodeInvalidCatalog)
}

// The supplementary declaration triggers are labelled per language in the shipped pack.
func TestCIPackTriggerLabelsPerLanguage(t *testing.T) {
	loadCIPack()
	rs, err := domain.ResolveRuleSet(ciPack.Catalog, ciPack.Context, "CI", 2027)
	require.NoError(t, err)
	require.NotEmpty(t, rs.SupplementaryTriggers)
	for _, tr := range rs.SupplementaryTriggers {
		assert.NotEmpty(t, tr.Labels["en"], tr.Code)
		assert.NotEmpty(t, tr.Labels["fr"], tr.Code)
		assert.Empty(t, tr.Label, "no single-language label any more")
	}
	// The taxes are named per language too (rules context tax_labels).
	for _, c := range rs.Categories {
		assert.NotEmpty(t, c.Labels["en"], c.Code)
		assert.NotEmpty(t, c.Labels["fr"], c.Code)
	}
}
