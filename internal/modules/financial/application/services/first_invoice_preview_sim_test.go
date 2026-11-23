package services_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	services "maagi/internal/modules/financial/application/services"
)

// The simulator core: same resolved config, two lease types → different fees apply (via applies_when),
// and each fee's RULE + why-it-did/didn't-apply + computed amount is surfaced. This is what answers
// "residential or commercial?" and "show the rules, not just the values".
func simCatalog() []services.PreviewFee {
	return []services.PreviewFee{
		{CatalogFeeInput: services.CatalogFeeInput{
			Code: "agency_fee", DefaultKind: "fixed", DefaultAmount: "50000", Currency: "XOF",
			Translations: map[string]string{"fr": "Frais d'agence"},
		}, Level: "country"},
		{CatalogFeeInput: services.CatalogFeeInput{
			Code: "commercial_lease_fee", DefaultKind: "fixed", DefaultAmount: "100000", Currency: "XOF",
			Translations: map[string]string{"fr": "Frais bail commercial"},
			AppliesWhen:  json.RawMessage(`{"lease_type":"commercial"}`),
		}, Level: "country"},
		{CatalogFeeInput: services.CatalogFeeInput{
			Code: "key_money", DefaultKind: "operator_input", DefaultAmount: "0", Currency: "XOF",
			Translations: map[string]string{"fr": "Pas-de-porte"},
		}, Level: "tenant"},
	}
}

func profile() services.PreviewProfileInput {
	return services.PreviewProfileInput{
		Basis: "advance", Frequency: "monthly", DueDay: 1, DayOverflow: "clamp",
		DepositMonths: 2, PrepaidMonths: 1,
		FeeCodes:   []string{"agency_fee", "commercial_lease_fee", "key_money"},
		Provenance: map[string]string{"security_deposit_months": "tenant", "billing_basis": "tenant"},
	}
}

func ruleByCode(p *services.FirstInvoicePreview, code string) services.PreviewFeeRule {
	for _, r := range p.FeeRules {
		if r.Code == code {
			return r
		}
	}
	return services.PreviewFeeRule{}
}

func TestComposeFirstInvoicePreview_Residential(t *testing.T) {
	p, err := services.ComposeFirstInvoicePreview(profile(), simCatalog(), 150_000, "XOF", "residential", "", "fr")
	require.NoError(t, err)

	// prepaid 150k + deposit 300k + agency_fee 50k = 500k (commercial fee excluded, key_money operator-input)
	assert.Equal(t, int64(500_000), p.TotalMinor)
	assert.Equal(t, "residential", p.LeaseType)

	agency := ruleByCode(p, "agency_fee")
	assert.True(t, agency.Applied)
	assert.Equal(t, int64(50_000), agency.ComputedMinor)

	comm := ruleByCode(p, "commercial_lease_fee")
	assert.True(t, comm.InFeeCodes)
	assert.False(t, comm.Applied, "commercial fee must NOT apply to a residential lease")
	assert.Contains(t, comm.Reason, "applies_when")

	key := ruleByCode(p, "key_money")
	assert.False(t, key.Applied)
	assert.Contains(t, key.Reason, "operator-input")

	// provenance surfaces: deposit came from the tenant layer
	var depositLevel string
	for _, f := range p.ProfileRules {
		if f.Name == "security_deposit_months" {
			depositLevel = f.Level
		}
	}
	assert.Equal(t, "tenant", depositLevel)
}

func TestComposeFirstInvoicePreview_Commercial(t *testing.T) {
	p, err := services.ComposeFirstInvoicePreview(profile(), simCatalog(), 150_000, "XOF", "commercial", "", "fr")
	require.NoError(t, err)

	// prepaid 150k + deposit 300k + agency_fee 50k + commercial_lease_fee 100k = 600k
	assert.Equal(t, int64(600_000), p.TotalMinor)

	comm := ruleByCode(p, "commercial_lease_fee")
	assert.True(t, comm.Applied, "commercial fee applies to a commercial lease")
	assert.Equal(t, int64(100_000), comm.ComputedMinor)
}

func TestComposeFirstInvoicePreview_PerLeaseInputs(t *testing.T) {
	in := profile()
	in.AmountByCode = map[string]int64{"key_money": 500_000}
	in.CustomLines = []services.CustomFirstPaymentLine{{Label: "Remise", Amount: 50_000, Discount: true}}
	p, err := services.ComposeFirstInvoicePreview(in, simCatalog(), 150_000, "XOF", "commercial", "", "fr")
	require.NoError(t, err)

	// 600k (commercial baseline) + key money 500k − discount 50k
	assert.Equal(t, int64(1_050_000), p.TotalMinor)
	key := ruleByCode(p, "key_money")
	assert.True(t, key.Applied, "key money applies once a negotiated amount is given")
	assert.Equal(t, int64(500_000), key.ComputedMinor)
	assert.Empty(t, key.Reason)
}

func TestFeeCodeSelection_EmptyMeansAllForFirstOnly(t *testing.T) {
	first := services.ComposeFirstInvoiceRules(services.PreviewProfileInput{}, simCatalog(), "XOF", "residential", "")
	for _, r := range first.FeeRules {
		assert.True(t, r.InFeeCodes, "first invoice, empty fee_codes: %s is selected", r.Code)
	}
	renewal := services.ComposeRenewalRules(services.PreviewProfileInput{}, simCatalog(), "XOF", "residential", "")
	for _, r := range renewal.FeeRules {
		assert.False(t, r.InFeeCodes, "renewal keeps explicit selection: %s", r.Code)
	}
}

// An optional catalog fee outside the default selection (an application fee the agency did not put in
// first_payment.fee_codes) is billed once the lease gives it an amount, like negotiated key money.
func TestComposeFirstInvoicePreview_OptionalFeeTurnedOnForTheLease(t *testing.T) {
	catalog := append(simCatalog(), services.PreviewFee{CatalogFeeInput: services.CatalogFeeInput{
		Code: "application_fee", DefaultKind: "percent_of_monthly_rent", DefaultAmount: "1000", Currency: "XOF",
	}, Level: "country"})
	in := profile() // fee_codes: agency_fee, commercial_lease_fee, key_money — not application_fee

	p, err := services.ComposeFirstInvoicePreview(in, catalog, 150_000, "XOF", "residential", "", "fr")
	require.NoError(t, err)
	assert.Equal(t, int64(500_000), p.TotalMinor, "not selected and no lease amount: not billed")

	in.AmountByCode = map[string]int64{"application_fee": 15_000}
	p, err = services.ComposeFirstInvoicePreview(in, catalog, 150_000, "XOF", "residential", "", "fr")
	require.NoError(t, err)
	assert.Equal(t, int64(515_000), p.TotalMinor)
	assert.True(t, ruleByCode(p, "application_fee").Applied)
}
