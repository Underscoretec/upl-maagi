package domain_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "maagi/internal/modules/tax/domain"
)

func ciResolvedRuleSet(t *testing.T, year int) *domain.RuleSet {
	t.Helper()
	loadCIPack()
	rs, err := domain.ResolveRuleSet(ciPack.Catalog, ciPack.Context, "CI", year)
	require.NoError(t, err)
	return rs
}

func TestRentWithholding_CIRuleFromThePack(t *testing.T) {
	for _, year := range []int{2025, 2026, 2027} {
		rs := ciResolvedRuleSet(t, year)
		r := rs.RentWithholding
		require.NotNil(t, r, "fiscal year %d", year)
		assert.Equal(t, "ci.withholding.rent_at_source.v4", r.CatalogEntryID)
		assert.True(t, r.RequiresRenterTaxNumber, "a renter withholds only once its NCC is recorded")

		// The rate follows the owner: 12% for an individual, 15% for a company.
		cats := rs.TaxpayerCategories
		individual, err := cats.ResolveRateCategory(tpIndividual, cats.DefaultAssetHolding(tpIndividual))
		require.NoError(t, err)
		company, err := cats.ResolveRateCategory(tpLegalEntity, cats.DefaultAssetHolding(tpLegalEntity))
		require.NoError(t, err)
		bps, ok := r.RateBpsFor(individual)
		assert.True(t, ok)
		assert.Equal(t, 1200, bps)
		bps, ok = r.RateBpsFor(company)
		assert.True(t, ok)
		assert.Equal(t, 1500, bps)

		// Every renter that is not a private individual may withhold, sole proprietors included, whatever
		// the lease type.
		for _, rt := range []string{"company", "individual_enterprise", "nonprofit", "public_body", "other_organization"} {
			assert.True(t, r.AllowsRenterType(rt), rt)
		}
		assert.False(t, r.AllowsRenterType("individual"))
		assert.True(t, r.AllowsLeaseType("residential"))
		assert.True(t, r.AllowsLeaseType("commercial"))

		assert.Equal(t, []string{"irf", "ipf"}, r.CreditsComponents)
		assert.Len(t, r.Proofs, 2)
	}
}

func TestRentWithholding_LabelCarriesTheRate(t *testing.T) {
	r := ciResolvedRuleSet(t, 2026).RentWithholding
	assert.Equal(t, "Acompte IRL retenu à la source (12 %)", r.Label("fr", 1200))
	assert.Equal(t, "Rental income tax withheld at source (15%)", r.Label("en", 1500))
	assert.Equal(t, "Rental income tax withheld at source (12.5%)", r.Label("de", 1250), "an unknown language falls back to English")
}

func TestRentWithholding_LeaseTypeFilter(t *testing.T) {
	r := &domain.RentWithholdingRule{LeaseTypes: []string{"commercial"}}
	assert.True(t, r.AllowsLeaseType("commercial"))
	assert.False(t, r.AllowsLeaseType("residential"))
	var none *domain.RentWithholdingRule
	assert.False(t, none.AllowsLeaseType("commercial"), "no rule, no withholding")
	assert.False(t, none.AllowsRenterType("company"))
}

func TestRentWithholding_Validate(t *testing.T) {
	valid := func() domain.RentWithholdingRule {
		return domain.RentWithholdingRule{
			RateBpsByRateCategory: map[string]int{"individual": 1200},
			Base:                  "rent",
			RenterTypes:           []string{"company"},
			Labels:                map[string]string{"en": "Withheld ({rate})"},
			Proofs:                []domain.RentWithholdingProof{{Code: "payment_receipt", Labels: map[string]string{"en": "Receipt"}}},
			CreditsComponents:     []string{"irf"},
		}
	}
	require.NoError(t, valid().Validate())
	cases := map[string]func(*domain.RentWithholdingRule){
		"no rate":          func(r *domain.RentWithholdingRule) { r.RateBpsByRateCategory = nil },
		"zero rate":        func(r *domain.RentWithholdingRule) { r.RateBpsByRateCategory = map[string]int{"individual": 0} },
		"base not rent":    func(r *domain.RentWithholdingRule) { r.Base = "gross" },
		"no renter types":  func(r *domain.RentWithholdingRule) { r.RenterTypes = nil },
		"unknown renter":   func(r *domain.RentWithholdingRule) { r.RenterTypes = []string{"embassy"} },
		"unknown lease":    func(r *domain.RentWithholdingRule) { r.LeaseTypes = []string{"office"} },
		"no english label": func(r *domain.RentWithholdingRule) { r.Labels = map[string]string{"fr": "Retenue"} },
		"repeated proof":   func(r *domain.RentWithholdingRule) { r.Proofs = append(r.Proofs, r.Proofs[0]) },
		"bad credits code": func(r *domain.RentWithholdingRule) { r.CreditsComponents = []string{"IRF"} },
		"subcategory without a rate": func(r *domain.RentWithholdingRule) {
			r.RateCategoryBySubcategory = map[string]string{"sci_location": "pensioner"}
		},
	}
	for name, mutate := range cases {
		r := valid()
		mutate(&r)
		assert.Error(t, r.Validate(), name)
	}
}

func TestRentWithholding_RateMustBeARateCategory(t *testing.T) {
	loadCIPack()
	catalog := append([]domain.CatalogEntry(nil), ciPack.Catalog...)
	for i, e := range catalog {
		if e.RuleKey == domain.RuleKeyRentWithholding {
			var v map[string]any
			require.NoError(t, json.Unmarshal(e.Value, &v))
			v["rate_bps_by_rate_category"] = map[string]int{"pensioner": 1000}
			raw, _ := json.Marshal(v)
			catalog[i].Value = raw
		}
	}
	_, err := domain.ResolveRuleSet(catalog, ciPack.Context, "CI", 2026)
	assert.Error(t, err, "a rate for a category the taxpayer categories do not have is refused")
}

func TestRentWithholding_SubcategoryMustExist(t *testing.T) {
	loadCIPack()
	catalog := append([]domain.CatalogEntry(nil), ciPack.Catalog...)
	for i, e := range catalog {
		if e.RuleKey == domain.RuleKeyRentWithholding {
			var v map[string]any
			require.NoError(t, json.Unmarshal(e.Value, &v))
			v["rate_category_by_subcategory"] = map[string]string{"sci_unknown_kind": "individual"}
			raw, _ := json.Marshal(v)
			catalog[i].Value = raw
		}
	}
	_, err := domain.ResolveRuleSet(catalog, ciPack.Context, "CI", 2026)
	assert.Error(t, err, "a subcategory the taxpayer categories do not have is refused")
}

func TestRentWithholdingRateBps_FollowsTheOwner(t *testing.T) {
	rs := ciResolvedRuleSet(t, 2026)
	cases := []struct {
		name         string
		taxpayerType domain.TaxpayerType
		subcategory  string
		ownerType    string
		want         int
	}{
		{"individual owner without a tax profile", "", "", "individual", 1200},
		{"company owner without a tax profile", "", "", "company", 1500},
		{"joint tenancy is a legal entity", "", "", "joint_tenancy", 1500},
		{"an individual business pays the enterprise rate", tpIndividualEnterprise, "", "individual", 1500},
		{"the profile wins over the owner type", tpIndividual, "", "company", 1200},
		{"a large enterprise pays the company rate", tpLargeEnterprise, "", "company", 1500},
		{"an SCI letting its property pays the individual rate", tpLegalEntity, "sci_location", "company", 1200},
		{"an SCI of another kind pays the company rate", tpLegalEntity, "sci_gestion", "company", 1500},
		{"a building-and-selling SCI pays the company rate", tpLegalEntity, "sci_construction_vente", "company", 1500},
		{"a co-ownership SCI pays the company rate", tpLegalEntity, "sci_copropriete", "company", 1500},
		{"a sector subcategory keeps the category's rate", tpLargeEnterprise, "services", "company", 1500},
		{"a sole proprietor without a tax profile pays the enterprise rate", "", "", "individual_enterprise", 1500},
		{"an association owner without a tax profile pays the company rate", "", "", "nonprofit", 1500},
	}
	for _, c := range cases {
		bps, ok, err := rs.RentWithholdingRateBps(c.taxpayerType, c.subcategory, c.ownerType)
		require.NoError(t, err, c.name)
		assert.True(t, ok, c.name)
		assert.Equal(t, c.want, bps, c.name)
	}

	_, ok, err := rs.RentWithholdingRateBps("", "", "")
	assert.True(t, ok)
	assert.Error(t, err, "an owner of unknown type has no rate")

	var none *domain.RuleSet
	_, ok, err = none.RentWithholdingRateBps("", "", "individual")
	assert.False(t, ok)
	assert.NoError(t, err)
}
