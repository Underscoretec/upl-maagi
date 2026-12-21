package domain_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "maagi/internal/modules/tax/domain"
	shared "maagi/internal/shared/domain"
)

func xof(a int64) shared.Money { return shared.Money{Amount: a, Currency: "XOF"} }

// civScale is the Côte d'Ivoire declaration fee scale (decree 2024-1115 article 9). XOF has no minor
// unit, so 3,000,000 FCFA is 3,000,000 in minor units.
func civScale(method domain.FeeMethod) *domain.FeeScale {
	b := func(upTo int64, rate float64) domain.FeeBracket {
		m := xof(upTo)
		return domain.FeeBracket{UpTo: &m, Rate: rate}
	}
	return &domain.FeeScale{
		Method:     method,
		VATApplies: true,
		VATRate:    0.18,
		Brackets: []domain.FeeBracket{
			b(3_000_000, 0.005), b(6_000_000, 0.004), b(12_000_000, 0.003), b(24_000_000, 0.002),
			{UpTo: nil, Rate: 0.001},
		},
	}
}

// TestCalculateDeclarationFee_Section54Table reproduces the table of §5.4 of the property tax redesign.
func TestCalculateDeclarationFee_Section54Table(t *testing.T) {
	cases := []struct {
		value, wholeBracket, perSlice int64
	}{
		{2_400_000, 12_000, 12_000},
		{3_000_000, 15_000, 15_000},
		{3_300_000, 13_200, 16_200},
		{6_000_000, 24_000, 27_000},
		{7_200_000, 21_600, 30_600},
		{12_000_000, 36_000, 45_000},
		{13_000_000, 26_000, 47_000},
		{30_000_000, 30_000, 75_000},
	}
	for _, c := range cases {
		per, err := civScale(domain.FeeMethodPerSlice).CalculateDeclarationFee(xof(c.value))
		require.NoError(t, err)
		assert.Equal(t, c.perSlice, per.ExclVAT.Amount, "per slice %d", c.value)
		assert.Equal(t, domain.FeeMethodPerSlice, per.Method)

		whole, err := civScale(domain.FeeMethodWholeBracket).CalculateDeclarationFee(xof(c.value))
		require.NoError(t, err)
		assert.Equal(t, c.wholeBracket, whole.ExclVAT.Amount, "whole bracket %d", c.value)
		assert.Equal(t, domain.FeeMethodWholeBracket, whole.Method)
	}
}

func TestCalculateDeclarationFee_PerSliceBreakdownAndVAT(t *testing.T) {
	fee, err := civScale(domain.FeeMethodPerSlice).CalculateDeclarationFee(xof(7_200_000))
	require.NoError(t, err)

	// 15,000 + 12,000 + 3,600 = 30,600, three slices.
	require.Len(t, fee.Slices, 3)
	assert.Equal(t, int64(15_000), fee.Slices[0].Amount.Amount)
	assert.Equal(t, int64(12_000), fee.Slices[1].Amount.Amount)
	assert.Equal(t, int64(3_600), fee.Slices[2].Amount.Amount)
	assert.Equal(t, int64(1_200_000), fee.Slices[2].Base.Amount)

	assert.True(t, fee.VATApplies)
	assert.Equal(t, int64(5_508), fee.VAT.Amount, "18% of 30,600")
	assert.Equal(t, int64(36_108), fee.InclVAT.Amount)
	assert.Equal(t, "XOF", fee.ExclVAT.Currency)
}

func TestCalculateDeclarationFee_NoVAT(t *testing.T) {
	scale := civScale(domain.FeeMethodPerSlice)
	scale.VATApplies = false
	fee, err := scale.CalculateDeclarationFee(xof(3_000_000))
	require.NoError(t, err)
	assert.Equal(t, int64(15_000), fee.ExclVAT.Amount)
	assert.Equal(t, int64(0), fee.VAT.Amount)
	assert.Equal(t, int64(15_000), fee.InclVAT.Amount)
	assert.False(t, fee.VATApplies)
}

// Per slice never falls when the value rises; whole bracket does at each bracket edge.
func TestCalculateDeclarationFee_Monotonicity(t *testing.T) {
	per, _ := civScale(domain.FeeMethodPerSlice).CalculateDeclarationFee(xof(3_000_000))
	perAbove, _ := civScale(domain.FeeMethodPerSlice).CalculateDeclarationFee(xof(3_000_001))
	assert.GreaterOrEqual(t, perAbove.ExclVAT.Amount, per.ExclVAT.Amount)

	whole, _ := civScale(domain.FeeMethodWholeBracket).CalculateDeclarationFee(xof(3_000_000))
	wholeAbove, _ := civScale(domain.FeeMethodWholeBracket).CalculateDeclarationFee(xof(3_000_001))
	assert.Less(t, wholeAbove.ExclVAT.Amount, whole.ExclVAT.Amount, "whole bracket drops at the edge")
}

func TestCalculateDeclarationFee_ZeroValue(t *testing.T) {
	for _, m := range []domain.FeeMethod{domain.FeeMethodPerSlice, domain.FeeMethodWholeBracket} {
		fee, err := civScale(m).CalculateDeclarationFee(xof(0))
		require.NoError(t, err)
		assert.Equal(t, int64(0), fee.ExclVAT.Amount)
		assert.Equal(t, int64(0), fee.InclVAT.Amount)
	}
}

func TestCalculateDeclarationFee_Errors(t *testing.T) {
	scale := civScale(domain.FeeMethodPerSlice)

	_, err := scale.CalculateDeclarationFee(xof(-1))
	assertFiscalCode(t, err, domain.ErrCodeInvalidAnnualRentalValue)

	_, err = scale.CalculateDeclarationFee(shared.Money{Amount: 1000, Currency: "EUR"})
	assertFiscalCode(t, err, domain.ErrCodeFeeCurrencyMismatch)

	_, err = (&domain.FeeScale{Method: "bogus", Brackets: scale.Brackets}).CalculateDeclarationFee(xof(1))
	assertFiscalCode(t, err, domain.ErrCodeInvalidFeeScale)

	_, err = (&domain.FeeScale{Method: domain.FeeMethodPerSlice}).CalculateDeclarationFee(xof(1))
	assertFiscalCode(t, err, domain.ErrCodeInvalidFeeScale)

	var rs *domain.RuleSet
	_, err = rs.CalculateDeclarationFee(xof(1))
	assertFiscalCode(t, err, domain.ErrCodeNoFeeScale)
	_, err = (&domain.RuleSet{}).CalculateDeclarationFee(xof(1))
	assertFiscalCode(t, err, domain.ErrCodeNoFeeScale)
}

func TestFeeScaleValidate(t *testing.T) {
	m := func(a int64) *shared.Money { v := xof(a); return &v }
	bad := map[string][]domain.FeeBracket{
		"descending":            {{UpTo: m(6), Rate: 0.1}, {UpTo: m(3), Rate: 0.1}, {Rate: 0.1}},
		"open bracket in front": {{Rate: 0.1}, {UpTo: m(3), Rate: 0.1}},
		"last bracket bounded":  {{UpTo: m(3), Rate: 0.1}},
		"rate above 1":          {{UpTo: m(3), Rate: 1.5}, {Rate: 0.1}},
		"mixed currency":        {{UpTo: m(3), Rate: 0.1}, {UpTo: &shared.Money{Amount: 9, Currency: "EUR"}, Rate: 0.1}, {Rate: 0.1}},
	}
	for name, brackets := range bad {
		fs := domain.FeeScale{Method: domain.FeeMethodPerSlice, Brackets: brackets}
		assert.Error(t, fs.Validate(), name)
	}
	assert.NoError(t, civScale(domain.FeeMethodPerSlice).Validate())
}

// TestCanDriveAutomation covers the activation guard (§3.1): nothing unverified may drive automation.
func TestCanDriveAutomation(t *testing.T) {
	who := "tax.specialist@example.test"
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

	assert.False(t, (*domain.RuleSet)(nil).CanDriveAutomation())
	assert.False(t, (&domain.RuleSet{VerificationStatus: domain.VerificationUnverified}).CanDriveAutomation())
	assert.False(t, (&domain.RuleSet{}).CanDriveAutomation(), "no status is not verified")
	assert.False(t, (&domain.RuleSet{VerificationStatus: "other"}).CanDriveAutomation())
	// Verified without the record of who and when is a data error: still not allowed.
	assert.False(t, (&domain.RuleSet{VerificationStatus: domain.VerificationVerified}).CanDriveAutomation())
	assert.False(t, (&domain.RuleSet{VerificationStatus: domain.VerificationVerified, VerifiedBy: &who}).CanDriveAutomation())

	rs := &domain.RuleSet{VerificationStatus: domain.VerificationVerified, VerifiedBy: &who, VerifiedAt: &at}
	assert.True(t, rs.CanDriveAutomation())
	assert.False(t, rs.ShowsUnverifiedLabel())
	assert.True(t, (&domain.RuleSet{VerificationStatus: domain.VerificationUnverified}).ShowsUnverifiedLabel())
}

func TestRuleSetAppliesOnAndValidate(t *testing.T) {
	rs := domain.RuleSet{
		ID: "ci-2027", FiscalYear: 2027, EffectiveFrom: "2027-01-01", EffectiveTo: "2027-12-31",
		VerificationStatus: domain.VerificationUnverified,
	}
	require.NoError(t, rs.Validate())
	assert.True(t, rs.AppliesOn(time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)))
	assert.True(t, rs.AppliesOn(time.Date(2027, 12, 31, 23, 0, 0, 0, time.UTC)))
	assert.False(t, rs.AppliesOn(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)))
	assert.False(t, rs.AppliesOn(time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC)))

	rs.EffectiveTo = ""
	assert.True(t, rs.AppliesOn(time.Date(2040, 1, 1, 0, 0, 0, 0, time.UTC)), "open-ended")

	bad := rs
	bad.EffectiveFrom = "01/01/2027"
	assert.Error(t, bad.Validate())
	bad = rs
	bad.VerificationStatus = "maybe"
	assert.Error(t, bad.Validate())
	bad = rs
	bad.ID = ""
	assert.Error(t, bad.Validate())
}

// TestRuleSetJSONShape pins the L1 pack JSON contract the reader unmarshals.
func TestRuleSetJSONShape(t *testing.T) {
	raw := `{
	  "id": "ci-2027", "fiscal_year": 2027, "effective_from": "2027-01-01", "effective_to": "2027-12-31",
	  "source": "CGI", "verification_status": "unverified", "verified_by": null, "verified_at": null,
	  "categories": [{"code": "irf", "label": "IRF", "base": "annual_rental_value", "source": "CGI art. 154"}],
	  "rates": [],
	  "calendar": {
	    "declaration_windows": [{"taxpayer_category": "individual", "start": "2026-10-01", "end": "2026-11-15"}],
	    "instalment_splits": [{"taxpayer_category": "individual", "percentages": [25, 25, 25, 25]}]
	  },
	  "fee_scale": {"method": "per_slice", "vat_applies": true, "vat_rate": 0.18,
	    "brackets": [{"up_to": {"amount": 3000000, "currency": "XOF"}, "rate": 0.005}, {"up_to": null, "rate": 0.001}],
	    "source": "decree"},
	  "supplementary_triggers": [{"code": "property_transfer", "label": "Cession de l'immeuble", "source": "CGI art. 177"}]
	}`
	var rs domain.RuleSet
	require.NoError(t, json.Unmarshal([]byte(raw), &rs))
	require.NoError(t, rs.Validate())
	assert.Equal(t, domain.VerificationUnverified, rs.VerificationStatus)
	assert.Nil(t, rs.VerifiedBy)
	assert.Nil(t, rs.VerifiedAt)
	require.NotNil(t, rs.FeeScale)
	require.Len(t, rs.FeeScale.Brackets, 2)
	assert.Nil(t, rs.FeeScale.Brackets[1].UpTo)
	assert.Equal(t, int64(3_000_000), rs.FeeScale.Brackets[0].UpTo.Amount)
	assert.False(t, rs.CanDriveAutomation())

	fee, err := rs.CalculateDeclarationFee(xof(3_300_000))
	require.NoError(t, err)
	// 3,000,000 at 0.5% + 300,000 at 0.1% (two-bracket test scale).
	assert.Equal(t, int64(15_300), fee.ExclVAT.Amount)
}

func TestCountryRuleSetRegistry(t *testing.T) {
	domain.SetCountryRuleSets(map[string][]domain.RuleSet{
		"ci": {
			{ID: "ci-2026", FiscalYear: 2026},
			{ID: "ci-2027", FiscalYear: 2027},
		},
	})
	t.Cleanup(func() { domain.SetCountryRuleSets(map[string][]domain.RuleSet{"zz": {}}) })

	got := domain.GetCountryRuleSets("CI")
	require.Len(t, got, 2)
	assert.Equal(t, "ci-2027", got[0].ID, "newest fiscal year first")

	rs, ok := domain.GetCountryRuleSet("ci", "ci-2026")
	require.True(t, ok)
	assert.Equal(t, 2026, rs.FiscalYear)

	_, ok = domain.GetCountryRuleSet("CI", "missing")
	assert.False(t, ok)
	assert.Empty(t, domain.GetCountryRuleSets("SN"))

	// An empty map never blanks what is loaded.
	domain.SetCountryRuleSets(nil)
	assert.Len(t, domain.GetCountryRuleSets("CI"), 2)
}

func assertFiscalCode(t *testing.T, err error, code string) {
	t.Helper()
	var fe *domain.FiscalError
	require.True(t, errors.As(err, &fe), "expected FiscalError, got %v", err)
	assert.Equal(t, code, fe.Code)
}
