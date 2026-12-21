package domain_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "maagi/internal/modules/tax/domain"
	shared "maagi/internal/shared/domain"
)

func jv(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return b
}

func intp(v int) *int { return &v }

// testCatalog is a small catalog with the TVHA history of the worked example: 2% on the rental value
// until the 2026 fiscal annex, then 0.2% on the market value.
func testCatalog(t *testing.T) []domain.CatalogEntry {
	t.Helper()
	rec := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	rate := func(id, key string, types []string, bps int, base string, from int, to *int, version int, supersedes string) domain.CatalogEntry {
		return domain.CatalogEntry{
			ID: id, RuleKey: key, AppliesTo: domain.CatalogAppliesTo{TaxpayerTypes: types, Condition: "income_producing", AppliesWhen: ""},
			Value:                   jv(t, domain.RateValue{RateBps: bps, Base: base}),
			EffectiveFromFiscalYear: from, EffectiveToFiscalYear: to, Version: version, Supersedes: supersedes,
			Source: "test source", VerificationStatus: domain.VerificationUnverified, RecordedAt: rec,
		}
	}
	all := []string{"individual", "individual_enterprise", "legal_entity"}
	tvha1 := rate("tvha.v1", "rate.tvha", all, 200, domain.BaseAnnualRentalValue, 2025, intp(2025), 1, "")
	tvha2 := rate("tvha.v2", "rate.tvha", all, 20, domain.BaseMarketValue, 2026, nil, 2, "tvha.v1")
	tvha1.AppliesTo.AppliesWhen, tvha2.AppliesTo.AppliesWhen = domain.AppliesWhenWhereApplicable, domain.AppliesWhenWhereApplicable
	m := shared.Money{Amount: 3_000_000, Currency: "XOF"}
	fee := domain.FeeScale{Method: domain.FeeMethodPerSlice, VATApplies: true, VATRate: 0.18,
		Brackets: []domain.FeeBracket{{UpTo: &m, Rate: 0.005}, {Rate: 0.001}}}
	return []domain.CatalogEntry{
		rate("irf.ind.v1", "rate.irf", []string{"individual"}, 300, domain.BaseAnnualRentalValue, 2025, nil, 1, ""),
		rate("irf.ent.v1", "rate.irf", []string{"individual_enterprise", "legal_entity"}, 400, domain.BaseAnnualRentalValue, 2025, nil, 1, ""),
		rate("ipf.ind.v1", "rate.ipf", []string{"individual"}, 900, domain.BaseAnnualRentalValue, 2025, nil, 1, ""),
		rate("ipf.ent.v1", "rate.ipf", []string{"individual_enterprise", "legal_entity"}, 1100, domain.BaseAnnualRentalValue, 2025, nil, 1, ""),
		tvha1, tvha2,
		{ID: "fee.v1", RuleKey: domain.RuleKeyFeeScale, Value: jv(t, fee), EffectiveFromFiscalYear: 2025, Version: 1, Source: "decree",
			VerificationStatus: domain.VerificationUnverified, RecordedAt: rec},
		{ID: "wh.v1", RuleKey: domain.RuleKeyWithholding, Value: jv(t, map[string]int{"day_of_month": 15}), EffectiveFromFiscalYear: 2025, Version: 1, Source: "calendar",
			VerificationStatus: domain.VerificationUnverified, RecordedAt: rec},
	}
}

func testContext() domain.RulesContext {
	return domain.RulesContext{
		LegalReferences:  []domain.LegalReference{{Ref: "1", Citation: "ref"}},
		InternalDefaults: domain.InternalDefaults{ReminderDays: []int{30, 15, 7, 1}, SupplementaryInternalDay: 30},
	}
}

func rateOf(t *testing.T, rs *domain.RuleSet, category string, class domain.TaxpayerType) domain.RuleRate {
	t.Helper()
	r, ok := rs.RateFor(category, string(class))
	require.True(t, ok, "%s/%s", category, class)
	return r
}

// The worked example: TVHA history across fiscal years.
func TestResolveRuleSet_TVHAHistory(t *testing.T) {
	cat := testCatalog(t)

	rs2025, err := domain.ResolveRuleSet(cat, testContext(), "ci", 2025)
	require.NoError(t, err)
	assert.Equal(t, "ci-2025", rs2025.ID)
	for _, c := range []domain.TaxpayerType{tpIndividual, tpIndividualEnterprise, tpLegalEntity} {
		r := rateOf(t, rs2025, "tvha", c)
		assert.Equal(t, 200, r.RateBps, string(c))
		assert.Equal(t, domain.BaseAnnualRentalValue, r.Base, "2025: on the rental value")
		assert.Equal(t, "tvha.v1", r.CatalogEntryID)
		assert.Equal(t, 1, r.CatalogVersion)
	}

	for _, year := range []int{2026, 2027, 2040} {
		rs, err := domain.ResolveRuleSet(cat, testContext(), "ci", year)
		require.NoError(t, err, year)
		r := rateOf(t, rs, "tvha", tpIndividual)
		assert.Equal(t, 20, r.RateBps, year)
		assert.Equal(t, domain.BaseMarketValue, r.Base, "2026 on: on the market value")
		assert.Equal(t, "tvha.v2", r.CatalogEntryID)
		assert.Equal(t, 2, rs.RuleVersion, "the highest entry version resolved")
	}

	// Rates that did not change keep one entry across the years.
	a := rateOf(t, rs2025, "irf", tpIndividual)
	rs2026, _ := domain.ResolveRuleSet(cat, testContext(), "ci", 2026)
	b := rateOf(t, rs2026, "irf", tpIndividual)
	assert.Equal(t, a.CatalogEntryID, b.CatalogEntryID)
	assert.Equal(t, 300, b.RateBps)
	assert.Equal(t, 400, rateOf(t, rs2026, "irf", tpLegalEntity).RateBps)

	// A year before any entry resolves to nothing, not to a guess.
	rs2024, err := domain.ResolveRuleSet(cat, testContext(), "ci", 2024)
	require.NoError(t, err)
	assert.Empty(t, rs2024.Rates)
	assert.Nil(t, rs2024.FeeScale)
	assert.Empty(t, rs2024.Basis)
	assert.Equal(t, domain.VerificationUnverified, rs2024.VerificationStatus)
}

func TestResolveRuleSet_BasisAndSnapshotShape(t *testing.T) {
	rs, err := domain.ResolveRuleSet(testCatalog(t), testContext(), "CI", 2026)
	require.NoError(t, err)
	assert.Equal(t, "CI", rs.CountryCode)
	assert.Equal(t, "2026-01-01", rs.EffectiveFrom)
	assert.Equal(t, "2026-12-31", rs.EffectiveTo)
	require.NotNil(t, rs.FeeScale)
	assert.Equal(t, 15, rs.Calendar.WithholdingRemittanceDayOfMonth)
	assert.Equal(t, rs.LegalReferences, testContext().LegalReferences)

	ids := map[string]int{}
	for _, b := range rs.Basis {
		ids[b.EntryID] = b.Version
	}
	assert.Equal(t, map[string]int{"irf.ind.v1": 1, "irf.ent.v1": 1, "ipf.ind.v1": 1, "ipf.ent.v1": 1, "tvha.v2": 2, "fee.v1": 1, "wh.v1": 1}, ids,
		"every resolved entry is listed, a superseded one is not")
	assert.Contains(t, rs.Source, "decree")

	// Categories come from the rate entries, with the base the rule specifies.
	bases := map[string]string{}
	for _, c := range rs.Categories {
		bases[c.Code] = *c.Base
	}
	assert.Equal(t, map[string]string{"irf": "annual_rental_value", "ipf": "annual_rental_value", "tvha": "market_value"}, bases)

	// The resolver is deterministic and does not mutate the catalog.
	again, err := domain.ResolveRuleSet(testCatalog(t), testContext(), "CI", 2026)
	require.NoError(t, err)
	a, _ := json.Marshal(rs)
	b, _ := json.Marshal(again)
	assert.JSONEq(t, string(a), string(b))
}

func TestResolveRuleSet_VerifiedOnlyIfEveryEntryIs(t *testing.T) {
	cat := testCatalog(t)
	by, at := "tax.specialist@example.test", time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	verify := func(e *domain.CatalogEntry) {
		e.VerificationStatus, e.VerifiedBy, e.VerifiedAt = domain.VerificationVerified, &by, &at
	}
	for i := range cat {
		verify(&cat[i])
	}
	rs, err := domain.ResolveRuleSet(cat, testContext(), "CI", 2026)
	require.NoError(t, err)
	assert.Equal(t, domain.VerificationVerified, rs.VerificationStatus)
	require.NotNil(t, rs.VerifiedBy)
	assert.Equal(t, by, *rs.VerifiedBy)
	assert.True(t, rs.CanDriveAutomation())

	// One unverified entry in force keeps the whole rule set unverified...
	cat[0].VerificationStatus, cat[0].VerifiedBy, cat[0].VerifiedAt = domain.VerificationUnverified, nil, nil
	rs, err = domain.ResolveRuleSet(cat, testContext(), "CI", 2026)
	require.NoError(t, err)
	assert.Equal(t, domain.VerificationUnverified, rs.VerificationStatus)
	assert.False(t, rs.CanDriveAutomation())

	// ...but an unverified entry that is not in force that year does not matter.
	for i := range cat {
		verify(&cat[i])
	}
	for i := range cat {
		if cat[i].ID == "tvha.v1" {
			cat[i].VerificationStatus, cat[i].VerifiedBy, cat[i].VerifiedAt = domain.VerificationUnverified, nil, nil
		}
	}
	rs2026, _ := domain.ResolveRuleSet(cat, testContext(), "CI", 2026)
	assert.Equal(t, domain.VerificationVerified, rs2026.VerificationStatus, "the superseded 2025 entry is not in force in 2026")
	rs2025, _ := domain.ResolveRuleSet(cat, testContext(), "CI", 2025)
	assert.Equal(t, domain.VerificationUnverified, rs2025.VerificationStatus)

	// A verified status without who and when does not count.
	cat[1].VerifiedBy = nil
	rs2026, _ = domain.ResolveRuleSet(cat, testContext(), "CI", 2026)
	assert.Equal(t, domain.VerificationUnverified, rs2026.VerificationStatus)
}

func TestResolveRuleSet_HighestVersionWins(t *testing.T) {
	cat := testCatalog(t)
	// A second correction of the individual IRF from 2027, version 2, superseding the first.
	cat = append(cat, domain.CatalogEntry{
		ID: "irf.ind.v2", RuleKey: "rate.irf", AppliesTo: domain.CatalogAppliesTo{TaxpayerTypes: []string{"individual"}},
		Value:                   jv(t, domain.RateValue{RateBps: 350, Base: domain.BaseAnnualRentalValue}),
		EffectiveFromFiscalYear: 2027, Version: 2, Supersedes: "irf.ind.v1", Source: "annex 2027",
		VerificationStatus: domain.VerificationUnverified, RecordedAt: time.Now(),
	})
	rs2026, err := domain.ResolveRuleSet(cat, testContext(), "CI", 2026)
	require.NoError(t, err)
	assert.Equal(t, 300, rateOf(t, rs2026, "irf", tpIndividual).RateBps)
	rs2027, err := domain.ResolveRuleSet(cat, testContext(), "CI", 2027)
	require.NoError(t, err)
	r := rateOf(t, rs2027, "irf", tpIndividual)
	assert.Equal(t, 350, r.RateBps, "overlapping entries: the highest version in force wins")
	assert.Equal(t, "irf.ind.v2", r.CatalogEntryID)
	// The old entry is untouched (never edited in place).
	assert.Equal(t, 300, mustRate(t, cat[0]).RateBps)
}

func mustRate(t *testing.T, e domain.CatalogEntry) domain.RateValue {
	t.Helper()
	var v domain.RateValue
	require.NoError(t, json.Unmarshal(e.Value, &v))
	return v
}

func TestValidateCatalog(t *testing.T) {
	good := testCatalog(t)
	require.NoError(t, domain.ValidateCatalog(good))

	mutate := func(f func(c []domain.CatalogEntry) []domain.CatalogEntry) error {
		return domain.ValidateCatalog(f(testCatalog(t)))
	}
	bad := map[string]func(c []domain.CatalogEntry) []domain.CatalogEntry{
		"duplicate id": func(c []domain.CatalogEntry) []domain.CatalogEntry { return append(c, c[0]) },
		"unknown rule key": func(c []domain.CatalogEntry) []domain.CatalogEntry {
			c[0].RuleKey = "rate"
			c[0].Value = json.RawMessage(`{}`)
			return c
		},
		"no source":        func(c []domain.CatalogEntry) []domain.CatalogEntry { c[0].Source = " "; return c },
		"version zero":     func(c []domain.CatalogEntry) []domain.CatalogEntry { c[0].Version = 0; return c },
		"end before start": func(c []domain.CatalogEntry) []domain.CatalogEntry { c[0].EffectiveToFiscalYear = intp(2020); return c },
		"bad status":       func(c []domain.CatalogEntry) []domain.CatalogEntry { c[0].VerificationStatus = "maybe"; return c },
		"rate above 100 pct": func(c []domain.CatalogEntry) []domain.CatalogEntry {
			c[0].Value = jv(t, domain.RateValue{RateBps: 10001, Base: domain.BaseAnnualRentalValue})
			return c
		},
		"rate without a base": func(c []domain.CatalogEntry) []domain.CatalogEntry {
			c[0].Value = jv(t, domain.RateValue{RateBps: 100})
			return c
		},
		"rate without types":   func(c []domain.CatalogEntry) []domain.CatalogEntry { c[0].AppliesTo.TaxpayerTypes = nil; return c },
		"supersedes missing":   func(c []domain.CatalogEntry) []domain.CatalogEntry { c[5].Supersedes = "nope"; return c },
		"supersedes not older": func(c []domain.CatalogEntry) []domain.CatalogEntry { c[5].Version = 1; return c },
		"supersedes other key": func(c []domain.CatalogEntry) []domain.CatalogEntry { c[5].Supersedes = "irf.ind.v1"; return c },
	}
	for name, f := range bad {
		err := mutate(f)
		require.Error(t, err, name)
		var fe *domain.FiscalError
		require.ErrorAs(t, err, &fe, name)
		assert.Equal(t, domain.ErrCodeInvalidCatalog, fe.Code, name)
	}
}

func TestCatalogEntryInForce(t *testing.T) {
	e := domain.CatalogEntry{EffectiveFromFiscalYear: 2025, EffectiveToFiscalYear: intp(2025)}
	assert.False(t, e.InForce(2024))
	assert.True(t, e.InForce(2025))
	assert.False(t, e.InForce(2026))
	open := domain.CatalogEntry{EffectiveFromFiscalYear: 2026}
	assert.True(t, open.InForce(2026))
	assert.True(t, open.InForce(2099))
	assert.False(t, open.InForce(2025))
}

// EstimateTax uses the base the rule specifies: the rental value in 2025, the market value from 2026.
func TestEstimateTax_TVHABaseFollowsTheRule(t *testing.T) {
	cat := testCatalog(t)
	rental, market := xof(7_200_000), xof(100_000_000)
	in := func(rs *domain.RuleSet, mv *shared.Money) domain.EstimateInput {
		return domain.EstimateInput{
			RuleSet: rs, Classification: tpIndividual,
			AssetHolding: domain.AssetHoldingPersonal, AnnualRentalValue: rental, MarketValue: mv, IncludeWhereApplicable: true,
		}
	}

	rs2025 := resolveForEstimate(t, cat, 2025)
	est, err := domain.EstimateTax(in(rs2025, nil))
	require.NoError(t, err, "2025 TVHA is on the rental value: no market value needed")
	tvha := lineFor(t, est, "tvha")
	assert.Equal(t, domain.BaseAnnualRentalValue, tvha.Base)
	assert.Equal(t, int64(144_000), tvha.Amount.Amount, "2% of 7,200,000")
	assert.Equal(t, "tvha.v1", tvha.CatalogEntryID)

	rs2026 := resolveForEstimate(t, cat, 2026)
	est, err = domain.EstimateTax(in(rs2026, &market))
	require.NoError(t, err)
	tvha = lineFor(t, est, "tvha")
	assert.Equal(t, domain.BaseMarketValue, tvha.Base)
	assert.Equal(t, int64(200_000), tvha.Amount.Amount, "0.2% of 100,000,000")
	assert.Equal(t, "tvha.v2", tvha.CatalogEntryID)
	assert.Equal(t, 2, tvha.CatalogVersion)

	// A missing market value where the rule needs one is an error, never zero.
	_, err = domain.EstimateTax(in(rs2026, nil))
	assertFiscalCode(t, err, domain.ErrCodeMarketValueRequired)
	// Without TVHA the market value is not needed.
	noTVHA := in(rs2026, nil)
	noTVHA.IncludeWhereApplicable = false
	est, err = domain.EstimateTax(noTVHA)
	require.NoError(t, err)
	assert.Len(t, est.Lines, 2)
}

func TestEstimateIsAProjectionWithItsBasis(t *testing.T) {
	cat := testCatalog(t)
	rs := resolveForEstimate(t, cat, 2026)
	market := xof(10_000_000)
	est, err := domain.EstimateTax(domain.EstimateInput{
		RuleSet: rs, Classification: tpLegalEntity,
		AnnualRentalValue: xof(1_000_000), MarketValue: &market, IncludeWhereApplicable: true,
	})
	require.NoError(t, err)
	assert.True(t, est.Projection)
	assert.Equal(t, domain.EstimateNoteAuthorityFinal, est.Note)
	ids := []string{}
	for _, b := range est.Basis {
		ids = append(ids, b.EntryID)
	}
	assert.ElementsMatch(t, []string{"irf.ent.v1", "ipf.ent.v1", "tvha.v2"}, ids, "the catalog entries the estimate rests on")
}

// resolveForEstimate resolves the small test catalog (which has no calendar) and gives the rule set Côte
// d'Ivoire's taxpayer categories, which the estimate reads.
func resolveForEstimate(t *testing.T, cat []domain.CatalogEntry, year int) *domain.RuleSet {
	t.Helper()
	rs, err := domain.ResolveRuleSet(cat, testContext(), "CI", year)
	require.NoError(t, err)
	rs.TaxpayerCategories = ciCategories()
	return rs
}
