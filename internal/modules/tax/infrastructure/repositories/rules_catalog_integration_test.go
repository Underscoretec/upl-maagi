//go:build integration

package repositories

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	taxDomain "maagi/internal/modules/tax/domain"
)

func TestCountryTaxConfigL1Reader_RatesAndCalendar_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	reader := NewCountryTaxConfigL1Reader(pool)

	sets, skipped, err := reader.LoadRuleSets(context.Background())
	require.NoError(t, err)
	assert.Empty(t, skipped)
	byYear := map[int]taxDomain.RuleSet{}
	for _, rs := range sets["CI"] {
		byYear[rs.FiscalYear] = rs
	}
	require.Len(t, byYear, 3)

	rs := byYear[2027]
	assert.Equal(t, taxDomain.VerificationUnverified, rs.VerificationStatus)
	assert.Contains(t, rs.Source, "African Tax Legislation Atlas")
	for _, tc := range []struct {
		category, taxpayer string
		bps                int
		base               string
	}{
		{"irf", "individual", 300, "annual_rental_value"},
		{"irf", "individual_enterprise", 400, "annual_rental_value"},
		{"irf", "legal_entity", 400, "annual_rental_value"},
		{"ipf", "individual", 900, "annual_rental_value"},
		{"ipf", "individual_enterprise", 1100, "annual_rental_value"},
		{"ipf", "legal_entity", 1100, "annual_rental_value"},
		{"tvha", "individual", 20, "market_value"},
		{"tvha", "individual_enterprise", 20, "market_value"},
		{"tvha", "legal_entity", 20, "market_value"},
	} {
		r, ok := rs.RateFor(tc.category, tc.taxpayer)
		require.True(t, ok, tc.category+tc.taxpayer)
		assert.Equal(t, tc.bps, r.RateBps, tc.category+tc.taxpayer)
		assert.Equal(t, tc.base, r.Base, tc.category+tc.taxpayer)
		assert.NotEmpty(t, r.Condition)
		assert.NotEmpty(t, r.CatalogEntryID, "each resolved rule records its catalog entry")
	}
	ie, _ := rs.RateFor("irf", "individual_enterprise")
	assert.Contains(t, ie.Source, "no separate legal personality")
	for class, want := range map[string]int{"individual": 1200, "individual_enterprise": 1500, "legal_entity": 1500} {
		combined, ok := rs.CombinedRentalValueBps(class)
		require.True(t, ok)
		assert.Equal(t, want, combined, class)
	}
	// The taxpayer categories come from the pack: a DGE pays the company rates and, without a sector,
	// files with the companies.
	require.Len(t, rs.TaxpayerCategories, 5)
	rate, err := rs.TaxpayerCategories.ResolveRateCategory("large_enterprise", "")
	require.NoError(t, err)
	assert.Equal(t, "legal_entity", rate)
	decl, _ := rs.TaxpayerCategories.DeclarationCategoryFor("large_enterprise", "")
	assert.Equal(t, "legal_entity", decl)
	decl, _ = rs.TaxpayerCategories.DeclarationCategoryFor("medium_enterprise", "services")
	assert.Equal(t, "dge_dme_services", decl)

	// The TVHA history: 2% on the rental value in 2025, 0.2% on the market value from 2026.
	rs25 := byYear[2025]
	tvha2025, _ := rs25.RateFor("tvha", "individual")
	assert.Equal(t, 200, tvha2025.RateBps)
	assert.Equal(t, "annual_rental_value", tvha2025.Base)
	assert.Equal(t, "ci.rate.tvha.v1", tvha2025.CatalogEntryID)
	rs26 := byYear[2026]
	tvha2026, _ := rs26.RateFor("tvha", "legal_entity")
	assert.Equal(t, 20, tvha2026.RateBps)
	assert.Equal(t, "market_value", tvha2026.Base)
	assert.Equal(t, "ci.rate.tvha.v2", tvha2026.CatalogEntryID)
	assert.Equal(t, 2, tvha2026.CatalogVersion)
	assert.Contains(t, tvha2026.Source, "2026 fiscal annex")

	// Concrete ISO dates per year, resolved from the catalog.
	w, ok := rs.Calendar.DeclarationWindowFor("individual")
	require.True(t, ok)
	assert.Equal(t, "2026-10-01", w.Start)
	assert.Equal(t, "2026-11-15", w.End)
	assert.False(t, w.AnnualRequired)
	co, _ := rs.Calendar.DeclarationWindowFor("legal_entity")
	assert.Equal(t, "2027-01-15", co.Start)
	w2026, _ := byYear[2026].Calendar.DeclarationWindowFor("individual")
	assert.Equal(t, "2025-10-01", w2026.Start)
	w2025, _ := byYear[2025].Calendar.DeclarationWindowFor("individual")
	assert.Equal(t, "2024-10-01", w2025.Start)

	// Statutory dates and internal targets are kept apart; the supplementary rule has no rolling days.
	assert.Nil(t, rs.Calendar.Supplementary.StatutoryDays)
	assert.Equal(t, "next_ordinary_campaign", rs.Calendar.Supplementary.StatutoryRule)
	assert.False(t, rs.Calendar.Supplementary.StatutoryRuleConfirmed)
	assert.Equal(t, 15, rs.Calendar.WithholdingRemittanceDayOfMonth)
	split, _ := rs.Calendar.InstalmentSplitFor("individual")
	assert.Equal(t, []string{"2027-03-15", "2027-06-15", "2027-09-15", "2027-12-15"}, split.Dates)
	assert.Equal(t, []int{30, 15, 7, 1}, rs.InternalCalendar.ReminderDays)
	assert.Equal(t, 30, rs.InternalCalendar.SupplementaryInternalDay)
	assert.Len(t, rs.InternalCalendar.Targets, 8)
	assert.Equal(t, "CI", rs.CountryCode)
	assert.Len(t, rs.LegalReferences, 6)
	assert.Empty(t, rs.OfficialExtensions)

	// The fee scale (effective from 2025) carries the agency policies the country allows.
	for _, year := range []int{2025, 2026, 2027} {
		require.NotNil(t, byYear[year].FeeScale, year)
		assert.True(t, byYear[year].FeeScale.Allows(taxDomain.FeePolicyWaived))
	}
	assert.ElementsMatch(t, []taxDomain.FeePolicyKind{taxDomain.FeePolicyScale, taxDomain.FeePolicyDiscount, taxDomain.FeePolicyWaived}, rs.FeeScale.AgencyPolicies)
}

// The stored yearly rule sets ARE the resolver's output: resolving the catalog for each year reproduces
// them exactly, and every resolved rule names the catalog entry it came from.
func TestStoredRuleSetsEqualResolverOutput_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	reader := NewCountryTaxConfigL1Reader(pool)

	catalogs, contexts, skipped, err := reader.LoadRulesCatalogs(context.Background())
	require.NoError(t, err)
	assert.Empty(t, skipped)
	catalog, ok := catalogs["CI"]
	require.True(t, ok)

	sets, _, err := reader.LoadRuleSets(context.Background())
	require.NoError(t, err)
	require.Len(t, sets["CI"], 3)
	// Every country with a catalog, not only Côte d'Ivoire: its stored rule sets are the resolver's output.
	for cc, cat := range catalogs {
		require.NoError(t, taxDomain.ValidateCatalog(cat), cc)
		require.NotEmpty(t, sets[cc], "%s has a catalog but no rule sets", cc)
		for _, stored := range sets[cc] {
			resolved, err := taxDomain.ResolveRuleSet(cat, contexts[cc], cc, stored.FiscalYear)
			require.NoError(t, err, "%s %d", cc, stored.FiscalYear)
			want, _ := json.Marshal(resolved)
			got, _ := json.Marshal(stored)
			assert.JSONEq(t, string(want), string(got), "stored rule set %s must equal the resolver output", stored.ID)
		}
	}
	for _, stored := range sets["CI"] {
		resolved, err := taxDomain.ResolveRuleSet(catalog, contexts["CI"], "CI", stored.FiscalYear)
		require.NoError(t, err, stored.FiscalYear)
		want, _ := json.Marshal(resolved)
		got, _ := json.Marshal(stored)
		assert.JSONEq(t, string(want), string(got), "stored rule set %s must equal the resolver output", stored.ID)

		ids := map[string]bool{}
		for _, b := range stored.Basis {
			ids[b.EntryID] = true
		}
		for _, r := range stored.Rates {
			assert.True(t, ids[r.CatalogEntryID], "%s %s/%s names an entry in the basis", stored.ID, r.Category, r.TaxpayerType)
		}
	}

	// All seeded entries are unverified, so no rule set can drive automation.
	for _, e := range catalog {
		assert.Equal(t, taxDomain.VerificationUnverified, e.VerificationStatus, e.ID)
	}
	for _, rs := range sets["CI"] {
		assert.Equal(t, taxDomain.VerificationUnverified, rs.VerificationStatus)
		assert.False(t, rs.CanDriveAutomation())
	}

	// The TVHA entries form a version chain: the 2026 annex entry supersedes the earlier one.
	byID := map[string]taxDomain.CatalogEntry{}
	for _, e := range catalog {
		byID[e.ID] = e
	}
	v2 := byID["ci.rate.tvha.v2"]
	assert.Equal(t, "ci.rate.tvha.v1", v2.Supersedes)
	require.NotNil(t, byID["ci.rate.tvha.v1"].EffectiveToFiscalYear)
	assert.Equal(t, 2025, *byID["ci.rate.tvha.v1"].EffectiveToFiscalYear)
	assert.Nil(t, v2.EffectiveToFiscalYear)
}

// The Côte d'Ivoire pack ships its tax authority and the reader returns it.
func TestCountryTaxConfigL1Reader_LoadTaxAuthorities_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	auths, skipped, err := NewCountryTaxConfigL1Reader(pool).LoadTaxAuthorities(context.Background())
	require.NoError(t, err)
	assert.Empty(t, skipped)
	ci, ok := auths["CI"]
	require.True(t, ok)
	assert.Equal(t, "Direction Générale des Impôts", ci.Name["fr"])
	assert.Equal(t, "DGI", ci.ShortName["en"])
	assert.Equal(t, "Taxpayer account number (NCC)", ci.IdentifierLabel["en"])
	assert.Len(t, ci.TaxCentres, 6)
	assert.Equal(t, "abidjan_plateau", ci.TaxCentres[0].Code)
}

// Every active country of the pack has its currency; Côte d'Ivoire's is the CFA franc.
func TestCountryTaxConfigL1Reader_LoadCountryCurrencies_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	curs, err := NewCountryTaxConfigL1Reader(pool).LoadCountryCurrencies(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "XOF", curs["CI"])
	assert.Equal(t, "GHS", curs["GH"], "another country keeps its own currency")
}
