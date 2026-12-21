package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "maagi/internal/modules/tax/domain"
	shared "maagi/internal/shared/domain"
)

func ciRates() []domain.RuleRate {
	cond := "income_producing_property_ordinary_regime"
	r := func(cat, tt string, bps int, base, when string) domain.RuleRate {
		return domain.RuleRate{Category: cat, TaxpayerType: tt, RateBps: bps, Base: base, AppliesWhen: when, Condition: cond}
	}
	return []domain.RuleRate{
		r("irf", "individual", 300, domain.BaseAnnualRentalValue, ""),
		r("irf", "legal_entity", 400, domain.BaseAnnualRentalValue, ""),
		r("ipf", "individual", 900, domain.BaseAnnualRentalValue, ""),
		r("ipf", "legal_entity", 1100, domain.BaseAnnualRentalValue, ""),
		r("tvha", "individual", 20, domain.BaseMarketValue, domain.AppliesWhenWhereApplicable),
		r("tvha", "legal_entity", 20, domain.BaseMarketValue, domain.AppliesWhenWhereApplicable),
		r("irf", "individual_enterprise", 400, domain.BaseAnnualRentalValue, ""),
		r("ipf", "individual_enterprise", 1100, domain.BaseAnnualRentalValue, ""),
		r("tvha", "individual_enterprise", 20, domain.BaseMarketValue, domain.AppliesWhenWhereApplicable),
	}
}

// estimate runs EstimateTax with the default holding of the classification (an individual enterprise
// holds the property as an enterprise asset here) and a confirmed classification.
func estimate(rs *domain.RuleSet, t domain.TaxpayerType, annual shared.Money, market *shared.Money, tvha bool) (*domain.TaxEstimate, error) {
	var h domain.AssetHolding
	if rs != nil {
		h = rs.TaxpayerCategories.DefaultAssetHolding(t)
	}
	if t == tpIndividualEnterprise {
		h = domain.AssetHoldingEnterprise
	}
	return domain.EstimateTax(domain.EstimateInput{
		RuleSet: rs, Classification: t, AssetHolding: h,
		AnnualRentalValue: annual, MarketValue: market, IncludeWhereApplicable: tvha,
	})
}

func ciRuleSet() *domain.RuleSet {
	return &domain.RuleSet{
		ID: "ci-2027", FiscalYear: 2027, EffectiveFrom: "2027-01-01", VerificationStatus: domain.VerificationUnverified,
		Categories: ciTaxes(), Rates: ciRates(), FeeScale: civScale(domain.FeeMethodPerSlice),
		TaxpayerCategories: ciCategories(),
	}
}

// ciTaxes are the tax categories of the CI rule set (the estimate loops over them).
func ciTaxes() []domain.RuleCategory {
	return []domain.RuleCategory{{Code: "ipf", Label: "IPF"}, {Code: "irf", Label: "IRF"}, {Code: "tvha", Label: "TVHA"}}
}

func lineFor(t *testing.T, e *domain.TaxEstimate, category string) domain.TaxEstimateLine {
	t.Helper()
	for _, l := range e.Lines {
		if l.Category == category {
			return l
		}
	}
	t.Fatalf("no %s line", category)
	return domain.TaxEstimateLine{}
}

func TestEstimateTax_IndividualAndCompany(t *testing.T) {
	rs := ciRuleSet()

	est, err := estimate(rs, tpIndividual, xof(7_200_000), nil, false)
	require.NoError(t, err)
	assert.True(t, est.Projection)
	assert.True(t, est.UnverifiedRates)
	require.Len(t, est.Lines, 2, "TVHA is never added on its own")
	assert.Equal(t, int64(216_000), lineFor(t, est, "irf").Amount.Amount)
	assert.Equal(t, int64(648_000), lineFor(t, est, "ipf").Amount.Amount)
	assert.Equal(t, 300, lineFor(t, est, "irf").RateBps)
	assert.Equal(t, domain.BaseAnnualRentalValue, lineFor(t, est, "irf").Base)
	assert.Equal(t, "income_producing_property_ordinary_regime", lineFor(t, est, "irf").Condition)
	assert.Equal(t, int64(864_000), est.Total.Amount)

	est, err = estimate(rs, tpLegalEntity, xof(7_200_000), nil, false)
	require.NoError(t, err)
	assert.Equal(t, int64(288_000), lineFor(t, est, "irf").Amount.Amount)
	assert.Equal(t, int64(792_000), lineFor(t, est, "ipf").Amount.Amount)
	assert.Equal(t, int64(1_080_000), est.Total.Amount)
}

func TestCombinedRates(t *testing.T) {
	rs := ciRuleSet()
	ind, ok := rs.CombinedRentalValueBps("individual")
	require.True(t, ok)
	assert.Equal(t, 1200, ind, "3% + 9%")
	co, ok := rs.CombinedRentalValueBps("legal_entity")
	require.True(t, ok)
	assert.Equal(t, 1500, co, "4% + 11%")
	_, ok = (&domain.RuleSet{}).CombinedRentalValueBps("individual")
	assert.False(t, ok)
}

func TestEstimateTax_DGEAndDMEUseCompanyRate(t *testing.T) {
	rs := ciRuleSet()
	for _, tt := range []domain.TaxpayerType{tpLargeEnterprise, tpMediumEnterprise} {
		est, err := estimate(rs, tt, xof(1_000_000), nil, false)
		require.NoError(t, err)
		assert.Equal(t, 400, lineFor(t, est, "irf").RateBps)
		assert.Equal(t, int64(150_000), est.Total.Amount)
	}
	// A pack that gives DGEs their own rate category uses it.
	cats := ciCategories()
	for i := range cats {
		if cats[i].Code == string(tpLargeEnterprise) {
			cats[i].RateCategories = map[domain.AssetHolding]string{domain.AssetHoldingEnterprise: "large_enterprise"}
		}
	}
	rs.TaxpayerCategories = cats
	for _, r := range ciRates() {
		if r.TaxpayerType == "legal_entity" {
			r.TaxpayerType = "large_enterprise"
			if r.Category == "irf" {
				r.RateBps = 500
			}
			rs.Rates = append(rs.Rates, r)
		}
	}
	est, err := estimate(rs, tpLargeEnterprise, xof(1_000_000), nil, false)
	require.NoError(t, err)
	assert.Equal(t, 500, lineFor(t, est, "irf").RateBps)
}

func TestEstimateTax_TVHAOnlyWhenAsked(t *testing.T) {
	rs := ciRuleSet()
	market := xof(100_000_000)

	est, err := estimate(rs, tpIndividual, xof(7_200_000), &market, false)
	require.NoError(t, err)
	assert.Len(t, est.Lines, 2, "a market value alone does not add TVHA")

	est, err = estimate(rs, tpIndividual, xof(7_200_000), &market, true)
	require.NoError(t, err)
	require.Len(t, est.Lines, 3)
	tvha := lineFor(t, est, "tvha")
	assert.Equal(t, int64(200_000), tvha.Amount.Amount, "0.2% of the market value")
	assert.Equal(t, domain.BaseMarketValue, tvha.Base)
	assert.Equal(t, domain.AppliesWhenWhereApplicable, tvha.AppliesWhen)
	assert.Equal(t, int64(1_064_000), est.Total.Amount)

	_, err = estimate(rs, tpIndividual, xof(7_200_000), nil, true)
	assertFiscalCode(t, err, domain.ErrCodeMarketValueRequired)
	eur := shared.Money{Amount: 1, Currency: "EUR"}
	_, err = estimate(rs, tpIndividual, xof(7_200_000), &eur, true)
	assertFiscalCode(t, err, domain.ErrCodeFeeCurrencyMismatch)
}

func TestEstimateTax_Errors(t *testing.T) {
	rs := ciRuleSet()
	_, err := estimate(rs, domain.TaxpayerTypeUnknown, xof(1), nil, false)
	assertFiscalCode(t, err, domain.ErrCodeTaxpayerTypeRequired)
	_, err = estimate(rs, tpIndividual, xof(-1), nil, false)
	assertFiscalCode(t, err, domain.ErrCodeInvalidAnnualRentalValue)
	_, err = estimate(&domain.RuleSet{ID: "x", Categories: ciTaxes(), TaxpayerCategories: ciCategories()}, tpIndividual, xof(1), nil, false)
	assertFiscalCode(t, err, domain.ErrCodeRateNotFound)
	// A category the country does not have is refused, never estimated.
	_, err = estimate(rs, "martian", xof(1), nil, false)
	assertFiscalCode(t, err, domain.ErrCodeInvalidTaxpayerType)
	_, err = estimate(nil, tpIndividual, xof(1), nil, false)
	assertFiscalCode(t, err, domain.ErrCodeRuleSetNotFound)
}

func TestEstimateTax_RoundsHalfUpInIntegers(t *testing.T) {
	rs := ciRuleSet()
	// 3% of 1,050 = 31.5 -> 32; 9% of 1,050 = 94.5 -> 95.
	est, err := estimate(rs, tpIndividual, xof(1_050), nil, false)
	require.NoError(t, err)
	assert.Equal(t, int64(32), lineFor(t, est, "irf").Amount.Amount)
	assert.Equal(t, int64(95), lineFor(t, est, "ipf").Amount.Amount)
}

func TestRuleRateValidate(t *testing.T) {
	good := domain.RuleRate{Category: "irf", TaxpayerType: "individual", RateBps: 300, Base: domain.BaseAnnualRentalValue}
	assert.NoError(t, good.Validate())
	bad := good
	bad.RateBps = 10_001
	assert.Error(t, bad.Validate())
	bad = good
	bad.Base = "vibes"
	assert.Error(t, bad.Validate())
	bad = good
	bad.Category = ""
	assert.Error(t, bad.Validate())
	rs := ciRuleSet()
	rs.EffectiveTo = ""
	rs.Rates[0].RateBps = -1
	assert.Error(t, rs.Validate())
}

// --- declaration fee policy ------------------------------------------------------------------------

func perSliceFee(t *testing.T, value int64) (*domain.FeeScale, *domain.DeclarationFee) {
	t.Helper()
	scale := civScale(domain.FeeMethodPerSlice)
	fee, err := scale.CalculateDeclarationFee(xof(value))
	require.NoError(t, err)
	return scale, fee
}

func TestAssess_ScaleDiscountWaived(t *testing.T) {
	scale, fee := perSliceFee(t, 7_200_000) // 30,600 + VAT 5,508 = 36,108

	a := scale.Assess(fee, domain.ResolveFeePolicy(scale, nil, nil))
	assert.Equal(t, domain.FeePolicySourceDefault, a.Policy.Source)
	assert.Equal(t, int64(30_600), a.Charged.ExclVAT.Amount)
	assert.Equal(t, int64(0), a.Forgone.InclVAT.Amount)

	half, err := domain.NewFeePolicy(domain.FeePolicyDiscount, 50)
	require.NoError(t, err)
	a = scale.Assess(fee, domain.ResolveFeePolicy(scale, &half, nil))
	assert.Equal(t, domain.FeePolicySourceAgency, a.Policy.Source)
	assert.Equal(t, int64(30_600), a.Scale.ExclVAT.Amount)
	assert.Equal(t, int64(15_300), a.Charged.ExclVAT.Amount)
	assert.Equal(t, int64(2_754), a.Charged.VAT.Amount, "VAT follows the charged fee")
	assert.Equal(t, int64(18_054), a.Charged.InclVAT.Amount)
	assert.Equal(t, int64(15_300), a.Forgone.ExclVAT.Amount)
	assert.Equal(t, int64(2_754), a.Forgone.VAT.Amount)
	assert.Equal(t, int64(18_054), a.Forgone.InclVAT.Amount)
	assert.Equal(t, a.Scale.InclVAT.Amount, a.Charged.InclVAT.Amount+a.Forgone.InclVAT.Amount)

	waived := domain.FeePolicy{Kind: domain.FeePolicyWaived}
	a = scale.Assess(fee, domain.ResolveFeePolicy(scale, &waived, nil))
	assert.Equal(t, int64(0), a.Charged.InclVAT.Amount)
	assert.Equal(t, int64(36_108), a.Forgone.InclVAT.Amount)
	assert.Equal(t, int64(30_600), a.Forgone.ExclVAT.Amount)
}

func TestAssess_DiscountNeverRaisesTheFee(t *testing.T) {
	scale, fee := perSliceFee(t, 7_200_000)
	for pct := 0; pct <= 100; pct += 10 {
		p, err := domain.NewFeePolicy(domain.FeePolicyDiscount, pct)
		require.NoError(t, err)
		a := scale.Assess(fee, domain.AppliedFeePolicy{FeePolicy: p, Source: domain.FeePolicySourceAgency})
		assert.LessOrEqual(t, a.Charged.InclVAT.Amount, a.Scale.InclVAT.Amount, "discount %d", pct)
		assert.GreaterOrEqual(t, a.Forgone.InclVAT.Amount, int64(0))
	}
}

func TestResolveFeePolicy_OwnerOverrideWinsAndCountryCaps(t *testing.T) {
	scale := civScale(domain.FeeMethodPerSlice)
	agency := domain.FeePolicy{Kind: domain.FeePolicyDiscount, DiscountPercent: 30}
	owner := domain.FeePolicy{Kind: domain.FeePolicyWaived}

	got := domain.ResolveFeePolicy(scale, &agency, &owner)
	assert.Equal(t, domain.FeePolicyWaived, got.Kind)
	assert.Equal(t, domain.FeePolicySourceOwner, got.Source)

	got = domain.ResolveFeePolicy(scale, &agency, nil)
	assert.Equal(t, domain.FeePolicySourceAgency, got.Source)
	assert.Equal(t, 30, got.DiscountPercent)

	// A country that only allows the scale and discounts: a waiver is ignored, never honoured.
	scale.AgencyPolicies = []domain.FeePolicyKind{domain.FeePolicyScale, domain.FeePolicyDiscount}
	assert.False(t, scale.Allows(domain.FeePolicyWaived))
	assert.True(t, scale.Allows(domain.FeePolicyDiscount))
	got = domain.ResolveFeePolicy(scale, &agency, &owner)
	assert.Equal(t, domain.FeePolicySourceAgency, got.Source, "the disallowed owner override falls back to the agency")
	waivedAgency := domain.FeePolicy{Kind: domain.FeePolicyWaived}
	got = domain.ResolveFeePolicy(scale, &waivedAgency, nil)
	assert.Equal(t, domain.FeePolicyScale, got.Kind)
	assert.Equal(t, domain.FeePolicySourceDefault, got.Source)
}

func TestNewFeePolicyValidation(t *testing.T) {
	_, err := domain.NewFeePolicy("free", 0)
	assertFiscalCode(t, err, domain.ErrCodeInvalidFeePolicy)
	_, err = domain.NewFeePolicy(domain.FeePolicyDiscount, 101)
	assertFiscalCode(t, err, domain.ErrCodeInvalidDiscountPercent)
	_, err = domain.NewFeePolicy(domain.FeePolicyDiscount, -1)
	assertFiscalCode(t, err, domain.ErrCodeInvalidDiscountPercent)
	p, err := domain.NewFeePolicy(domain.FeePolicyWaived, 40)
	require.NoError(t, err)
	assert.Equal(t, 0, p.DiscountPercent, "the percent only matters for a discount")
}

func TestAccountDeclarationFeeOverride(t *testing.T) {
	tenant, owner, user := shared.NewID(), shared.NewID(), shared.NewID()
	acct, err := domain.NewPropertyTaxAccount(tenant, owner, user, "CI", nil)
	require.NoError(t, err)
	assert.Nil(t, acct.DeclarationFeeOverride(), "no override: the agency setting applies")

	scale := civScale(domain.FeeMethodPerSlice)
	require.NoError(t, acct.SetDeclarationFeeOverride(&domain.FeePolicy{Kind: domain.FeePolicyDiscount, DiscountPercent: 25}, scale, user))
	got := acct.DeclarationFeeOverride()
	require.NotNil(t, got)
	assert.Equal(t, domain.FeePolicyDiscount, got.Kind)
	assert.Equal(t, 25, got.DiscountPercent)

	require.NoError(t, acct.SetDeclarationFeeOverride(&domain.FeePolicy{Kind: domain.FeePolicyWaived, DiscountPercent: 25}, scale, user))
	assert.Nil(t, acct.DeclarationFeeDiscountPercent, "percent cleared for a waiver")

	assertFiscalCode(t, acct.SetDeclarationFeeOverride(&domain.FeePolicy{Kind: domain.FeePolicyDiscount, DiscountPercent: 200}, scale, user), domain.ErrCodeInvalidDiscountPercent)
	capped := civScale(domain.FeeMethodPerSlice)
	capped.AgencyPolicies = []domain.FeePolicyKind{domain.FeePolicyScale}
	assertFiscalCode(t, acct.SetDeclarationFeeOverride(&domain.FeePolicy{Kind: domain.FeePolicyWaived}, capped, user), domain.ErrCodeFeePolicyNotAllowed)

	require.NoError(t, acct.SetDeclarationFeeOverride(nil, nil, user))
	assert.Nil(t, acct.DeclarationFeeOverride())
}

// --- taxpayer type from the owner ------------------------------------------------------------------

// --- fiscal profile change reason ------------------------------------------------------------------

func TestChangeReasonRequiredAfterFirstVersion(t *testing.T) {
	tenant, property, user := shared.NewID(), shared.NewID(), shared.NewID()
	next, err := domain.NewPropertyFiscalProfile(tenant, property, nil, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), builtResidential(), "   ", user)
	require.NoError(t, err)
	assertFiscalCode(t, next.RequireChangeReason(), domain.ErrCodeChangeReasonRequired)

	withReason, err := domain.NewPropertyFiscalProfile(tenant, property, nil, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), builtResidential(), " Change of use ", user)
	require.NoError(t, err)
	assert.NoError(t, withReason.RequireChangeReason())
	assert.Equal(t, "Change of use", withReason.ChangeReason)
}

// --- calendar template -----------------------------------------------------------------------------

func ciTemplate() domain.CalendarTemplate {
	d10, d5 := 10, 5
	return domain.CalendarTemplate{
		DeclarationWindows: []domain.TemplateWindow{
			{TaxpayerCategory: "individual", Start: "10-01", End: "11-15", YearOffset: -1, AnnualRequired: false},
			{TaxpayerCategory: "legal_entity", Start: "01-15", End: "01-15", YearOffset: 0, AnnualRequired: true},
			{TaxpayerCategory: "dge_dme_industrial", Start: "01-10", End: "01-10", YearOffset: 0, AnnualRequired: true},
			{TaxpayerCategory: "dge_dme_commercial", Start: "01-15", End: "01-15", YearOffset: 0, AnnualRequired: true},
			{TaxpayerCategory: "dge_dme_services", Start: "01-20", End: "01-20", YearOffset: 0, AnnualRequired: true},
		},
		InstalmentSplits: []domain.InstalmentSplit{
			{TaxpayerCategory: "individual", Percentages: []int{25, 25, 25, 25}, Dates: []string{"03-15", "06-15", "09-15", "12-15"}},
			{TaxpayerCategory: "individual_enterprise", Percentages: []int{50, 50}, Dates: []string{"03-15", "06-15"}},
			{TaxpayerCategory: "legal_entity", Percentages: []int{50, 50}, Dates: []string{"03-15", "06-15"}},
		},
		Supplementary:                   domain.SupplementaryRule{StatutoryRule: "next_ordinary_campaign"},
		WithholdingRemittanceDayOfMonth: 15,
		InternalTargets: []domain.TemplateTarget{
			{TaxpayerCategory: "individual", Step: domain.StepReview, MonthDay: "09-01", YearOffset: -1},
			{TaxpayerCategory: "individual", Step: domain.StepPreparation, MonthDay: "10-01", YearOffset: -1},
			{TaxpayerCategory: "individual", Step: domain.StepApproval, MonthDay: "10-31", YearOffset: -1},
			{TaxpayerCategory: "individual", Step: domain.StepFiling, MonthDay: "11-05", YearOffset: -1},
			{TaxpayerCategory: "legal_entity", Step: domain.StepReview, MonthDay: "12-01", YearOffset: -1},
			{TaxpayerCategory: "legal_entity", Step: domain.StepPreparation, MonthDay: "12-15", YearOffset: -1},
			{TaxpayerCategory: "legal_entity", Step: domain.StepApproval, YearOffset: 0, DaysBeforeDeadline: &d10},
			{TaxpayerCategory: "legal_entity", Step: domain.StepFiling, YearOffset: 0, DaysBeforeDeadline: &d5},
		},
		InternalDefaults: domain.InternalDefaults{ReminderDays: []int{30, 15, 7, 1}, SupplementaryInternalDay: 30},
		Source:           "assumptions",
	}
}

func TestCalendarTemplateSnapshot(t *testing.T) {
	tpl := ciTemplate()

	c2027, err := tpl.Snapshot(2027)
	require.NoError(t, err)
	ind, ok := c2027.DeclarationWindowFor("individual")
	require.True(t, ok)
	assert.Equal(t, "2026-10-01", ind.Start, "individual owners file the year before the fiscal year")
	assert.Equal(t, "2026-11-15", ind.End)
	co, _ := c2027.DeclarationWindowFor("legal_entity")
	assert.Equal(t, "2027-01-15", co.Start)
	assert.Equal(t, "2027-01-15", co.End)
	ind10, _ := c2027.DeclarationWindowFor("dge_dme_industrial")
	assert.Equal(t, "2027-01-10", ind10.Start)
	svc, _ := c2027.DeclarationWindowFor("dge_dme_services")
	assert.Equal(t, "2027-01-20", svc.Start)
	require.Len(t, c2027.InstalmentSplits, 3)
	assert.Equal(t, "assumptions", c2027.Source)

	// The same template generates any other year, including next year's rule set.
	c2026, err := tpl.Snapshot(2026)
	require.NoError(t, err)
	ind, _ = c2026.DeclarationWindowFor("individual")
	assert.Equal(t, "2025-10-01", ind.Start)
	c2035, err := tpl.Snapshot(2035)
	require.NoError(t, err)
	co, _ = c2035.DeclarationWindowFor("legal_entity")
	assert.Equal(t, "2035-01-15", co.Start)

	// The snapshot does not alias the template's slices.
	c2027.InstalmentSplits[0].Percentages[0] = 99
	assert.Equal(t, 25, tpl.InstalmentSplits[0].Percentages[0])
}

func TestCalendarTemplateSnapshot_EndInAnotherYearAndErrors(t *testing.T) {
	endOffset := 0
	tpl := domain.CalendarTemplate{DeclarationWindows: []domain.TemplateWindow{
		{TaxpayerCategory: "x", Start: "12-15", End: "01-10", YearOffset: -1, EndYearOffset: &endOffset},
	}}
	c, err := tpl.Snapshot(2027)
	require.NoError(t, err)
	assert.Equal(t, "2026-12-15", c.DeclarationWindows[0].Start)
	assert.Equal(t, "2027-01-10", c.DeclarationWindows[0].End)

	// 29 February exists only in leap years.
	leap := domain.CalendarTemplate{DeclarationWindows: []domain.TemplateWindow{{TaxpayerCategory: "x", Start: "02-29", End: "02-29"}}}
	_, err = leap.Snapshot(2028)
	assert.NoError(t, err)
	_, err = leap.Snapshot(2027)
	assertFiscalCode(t, err, domain.ErrCodeInvalidCalendar)

	_, err = (domain.CalendarTemplate{DeclarationWindows: []domain.TemplateWindow{{TaxpayerCategory: "x", Start: "13-40", End: "01-01"}}}).Snapshot(2027)
	assertFiscalCode(t, err, domain.ErrCodeInvalidCalendar)
	// An end before the start is refused.
	_, err = (domain.CalendarTemplate{DeclarationWindows: []domain.TemplateWindow{{TaxpayerCategory: "x", Start: "11-15", End: "10-01"}}}).Snapshot(2027)
	assertFiscalCode(t, err, domain.ErrCodeInvalidCalendar)
	_, err = ciTemplate().Snapshot(0)
	assertFiscalCode(t, err, domain.ErrCodeInvalidCalendar)
	_, err = (domain.CalendarTemplate{InstalmentSplits: []domain.InstalmentSplit{{TaxpayerCategory: "x", Percentages: []int{50, 40}}}}).Snapshot(2027)
	assertFiscalCode(t, err, domain.ErrCodeInvalidCalendar)
}
