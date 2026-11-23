package services_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	services "maagi/internal/modules/financial/application/services"
)

// Renewal composition uses the same engine as the first invoice but billing_role=renewal, with its own
// profile: typically NO re-collected deposit and only the renewal fee set. Reuses simCatalog() from
// first_invoice_preview_sim_test.go.
func renewalProfile(recollectDeposit bool) services.PreviewProfileInput {
	deposit := 0
	if recollectDeposit {
		deposit = 2
	}
	return services.PreviewProfileInput{
		Basis: "advance", Frequency: "monthly", DueDay: 1, DayOverflow: "clamp",
		DepositMonths: deposit, PrepaidMonths: 1,
		FeeCodes:   []string{"agency_fee"}, // a renewal fee set — just agency_fee here
		Provenance: map[string]string{"advance_rent_months": "platform", "fee_codes": "tenant"},
	}
}

func TestComposeRenewalPreview_NoDepositRecollection(t *testing.T) {
	// 1 month advance (150k) + agency_fee 50k, NO deposit (recollect=false) = 200k, billing_role=renewal.
	p, err := services.ComposeRenewalPreview(renewalProfile(false), simCatalog(), 150_000, "XOF", "residential", "", "fr")
	require.NoError(t, err)

	assert.Equal(t, "renewal", p.BillingRole)
	assert.Equal(t, 0, p.DepositMonths)
	assert.Equal(t, int64(200_000), p.TotalMinor)

	agency := ruleByCode(p, "agency_fee")
	assert.True(t, agency.Applied)
	assert.Equal(t, int64(50_000), agency.ComputedMinor)

	// the commercial fee is not selected for renewal → excluded with the right reason
	comm := ruleByCode(p, "commercial_lease_fee")
	assert.False(t, comm.InFeeCodes)
	assert.Contains(t, comm.Reason, "not selected")
}

func TestComposeRenewalPreview_WithDepositRecollection(t *testing.T) {
	// recollect=true → deposit 2×150k=300k + advance 150k + agency 50k = 500k.
	p, err := services.ComposeRenewalPreview(renewalProfile(true), simCatalog(), 150_000, "XOF", "residential", "", "fr")
	require.NoError(t, err)
	assert.Equal(t, 2, p.DepositMonths)
	assert.Equal(t, int64(500_000), p.TotalMinor)
}

func TestComposeRenewalRules_RulesOnly(t *testing.T) {
	p := services.ComposeRenewalRules(renewalProfile(false), simCatalog(), "XOF", "residential", "")
	assert.Equal(t, "renewal", p.BillingRole)
	assert.True(t, p.RulesOnly)
	assert.Nil(t, p.Lines)
	assert.Equal(t, int64(0), p.TotalMinor)
	assert.NotEmpty(t, p.FeeRules)
}
