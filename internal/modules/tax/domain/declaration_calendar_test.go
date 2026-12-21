package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "maagi/internal/modules/tax/domain"
	shared "maagi/internal/shared/domain"
)

func TestStatutoryCalendarFY2027(t *testing.T) {
	cal, err := ciTemplate().Snapshot(2027)
	require.NoError(t, err)

	ind, _ := cal.DeclarationWindowFor("individual")
	assert.Equal(t, "2026-10-01", ind.Start)
	assert.Equal(t, "2026-11-15", ind.End)
	assert.False(t, ind.AnnualRequired, "unchanged individual property: annual review only")

	co, _ := cal.DeclarationWindowFor("legal_entity")
	assert.Equal(t, "2027-01-15", co.End)
	assert.True(t, co.AnnualRequired)
	for cat, want := range map[string]string{"dge_dme_industrial": "2027-01-10", "dge_dme_commercial": "2027-01-15", "dge_dme_services": "2027-01-20"} {
		w, ok := cal.DeclarationWindowFor(cat)
		require.True(t, ok, cat)
		assert.Equal(t, want, w.End, cat)
		assert.True(t, w.AnnualRequired)
	}

	// Instalments fall in the fiscal year itself.
	split, ok := cal.InstalmentSplitFor("individual")
	require.True(t, ok)
	assert.Equal(t, []int{25, 25, 25, 25}, split.Percentages)
	assert.Equal(t, []string{"2027-03-15", "2027-06-15", "2027-09-15", "2027-12-15"}, split.Dates)
	for _, cat := range []string{"individual_enterprise", "legal_entity"} {
		sp, ok := cal.InstalmentSplitFor(cat)
		require.True(t, ok, cat)
		assert.Equal(t, []int{50, 50}, sp.Percentages)
		assert.Equal(t, []string{"2027-03-15", "2027-06-15"}, sp.Dates)
	}

	// No rolling statutory number of days for a supplementary declaration; the rule is unconfirmed.
	assert.Nil(t, cal.Supplementary.StatutoryDays)
	assert.Equal(t, "next_ordinary_campaign", cal.Supplementary.StatutoryRule)
	assert.False(t, cal.Supplementary.StatutoryRuleConfirmed)
	assert.Equal(t, 15, cal.WithholdingRemittanceDayOfMonth)

	// FY2026: the individual window was in autumn 2025.
	cal26, err := ciTemplate().Snapshot(2026)
	require.NoError(t, err)
	ind26, _ := cal26.DeclarationWindowFor("individual")
	assert.Equal(t, "2025-10-01", ind26.Start)
	assert.Equal(t, "2025-11-15", ind26.End)
}

func TestInternalCalendarSnapshot(t *testing.T) {
	ic, err := ciTemplate().InternalSnapshot(2027)
	require.NoError(t, err)
	assert.Equal(t, []int{30, 15, 7, 1}, ic.ReminderDays)
	assert.Equal(t, 30, ic.SupplementaryInternalDay)

	got := map[string]string{}
	for _, tg := range ic.Targets {
		got[tg.TaxpayerCategory+"."+tg.Step] = tg.Date
	}
	assert.Equal(t, map[string]string{
		"individual.review":        "2026-09-01",
		"individual.preparation":   "2026-10-01",
		"individual.approval":      "2026-10-31",
		"individual.filing":        "2026-11-05",
		"legal_entity.review":      "2026-12-01",
		"legal_entity.preparation": "2026-12-15",
		"legal_entity.approval":    "2027-01-05", // 10 days before 15 January
		"legal_entity.filing":      "2027-01-10", // 5 days before 15 January
	}, got)
}

func TestInternalOverridesNeverTouchStatutoryDates(t *testing.T) {
	tpl := ciTemplate()
	statutory, err := tpl.Snapshot(2027)
	require.NoError(t, err)
	ic, err := tpl.InternalSnapshot(2027)
	require.NoError(t, err)

	days := 20
	got := ic.WithOverrides(2027, statutory, domain.InternalOverrides{
		ReminderDays:             []int{3, 14},
		SupplementaryInternalDay: 21,
		Targets: map[string]domain.InternalOverride{
			"individual.review":     {MonthDay: "08-15"},
			"legal_entity.approval": {DaysBeforeDeadline: &days},
			"individual.filing":     {MonthDay: "13-45"}, // unreadable: keeps the pack's date
		},
	})
	assert.Equal(t, []int{14, 3}, got.ReminderDays, "largest first")
	assert.Equal(t, 21, got.SupplementaryInternalDay)
	dates := map[string]string{}
	for _, tg := range got.Targets {
		dates[tg.TaxpayerCategory+"."+tg.Step] = tg.Date
	}
	assert.Equal(t, "2026-08-15", dates["individual.review"])
	assert.Equal(t, "2026-12-26", dates["legal_entity.approval"])
	assert.Equal(t, "2026-11-05", dates["individual.filing"])
	// The input is untouched and the statutory calendar is a separate value.
	assert.Equal(t, "2026-09-01", ic.Targets[0].Date)
	co, _ := statutory.DeclarationWindowFor("legal_entity")
	assert.Equal(t, "2027-01-15", co.End)

	// Without overrides the pack's defaults stand.
	same := ic.WithOverrides(2027, statutory, domain.InternalOverrides{})
	assert.Equal(t, ic, same)
}

func TestTaxpayerClassificationDrivesTheCalendar(t *testing.T) {
	cats := ciCategories()
	cases := []struct {
		t        domain.TaxpayerType
		sector   string
		window   string
		ok       bool
		instal   string
		instalOK bool
	}{
		{tpIndividual, "", "individual", true, "individual", true},
		{tpIndividualEnterprise, "", "legal_entity", true, "individual_enterprise", true},
		{tpLegalEntity, "", "legal_entity", true, "legal_entity", true},
		{tpLargeEnterprise, "industrial", "dge_dme_industrial", true, "legal_entity", true},
		{tpMediumEnterprise, "services", "dge_dme_services", true, "legal_entity", true},
		{tpLargeEnterprise, "", "legal_entity", true, "legal_entity", true}, // no sector: the general company deadline
		{domain.TaxpayerTypeUnknown, "", "", false, "", false},
		{"martian", "", "", false, "", false}, // not one of the country's categories
	}
	for _, c := range cases {
		w, ok := cats.DeclarationCategoryFor(c.t, c.sector)
		assert.Equal(t, c.ok, ok, string(c.t))
		assert.Equal(t, c.window, w, string(c.t))
		i, iok := cats.InstalmentCategoryFor(c.t)
		assert.Equal(t, c.instalOK, iok, string(c.t))
		assert.Equal(t, c.instal, i, string(c.t))
	}
}

func TestTaxpayerSubcategoryIsOptional(t *testing.T) {
	cats := ciCategories()
	tenant, owner, user := shared.NewID(), shared.NewID(), shared.NewID()
	acct, err := domain.NewPropertyTaxAccount(tenant, owner, user, "CI", nil)
	require.NoError(t, err)

	// A DGE without a sector saves: the calendar then follows the general company deadline.
	large := tpLargeEnterprise
	require.NoError(t, acct.SetTaxpayerProfile(cats, "company", &large, nil, nil, user))
	assert.Equal(t, tpLargeEnterprise, acct.TaxpayerType)
	assert.Equal(t, "", acct.TaxpayerSubcategory)
	cat, ok := cats.DeclarationCategoryFor(acct.TaxpayerType, acct.TaxpayerSubcategory)
	assert.True(t, ok)
	assert.Equal(t, "legal_entity", cat)

	// A subcategory the category does not have is refused.
	bad := "mining"
	assertFiscalCode(t, acct.SetTaxpayerProfile(cats, "company", &large, nil, &bad, user), domain.ErrCodeInvalidTaxpayerSubcategory)

	sector := "commercial"
	require.NoError(t, acct.SetTaxpayerProfile(cats, "company", &large, nil, &sector, user))
	assert.Equal(t, "commercial", acct.TaxpayerSubcategory)
	cat, _ = cats.DeclarationCategoryFor(acct.TaxpayerType, acct.TaxpayerSubcategory)
	assert.Equal(t, "dge_dme_commercial", cat)

	// Moving to a medium enterprise keeps the sector (it has the same subcategories); moving to a type
	// without subcategories clears it.
	medium := tpMediumEnterprise
	require.NoError(t, acct.SetTaxpayerProfile(cats, "company", &medium, nil, nil, user))
	assert.Equal(t, "commercial", acct.TaxpayerSubcategory)
	company := tpLegalEntity
	require.NoError(t, acct.SetTaxpayerProfile(cats, "company", &company, nil, nil, user))
	assert.Equal(t, "", acct.TaxpayerSubcategory)
	// A company has no subcategory to give.
	assertFiscalCode(t, acct.SetTaxpayerProfile(cats, "company", &company, nil, &sector, user), domain.ErrCodeInvalidTaxpayerSubcategory)
}

func TestRuleSetCalendarValidation(t *testing.T) {
	cal, err := ciTemplate().Snapshot(2027)
	require.NoError(t, err)
	assert.NoError(t, cal.Validate())

	bad := cal
	bad.InstalmentSplits = []domain.InstalmentSplit{{TaxpayerCategory: "x", Percentages: []int{50, 50}, Dates: []string{"2027-03-15"}}}
	assert.Error(t, bad.Validate(), "one date per instalment")
	bad = cal
	bad.WithholdingRemittanceDayOfMonth = 40
	assert.Error(t, bad.Validate())
}
