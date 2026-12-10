package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fixedRules struct {
	rules []*financialDomain.CommissionRule
}

func (f fixedRules) InEffectRules(context.Context, sharedDomain.ID, financialDomain.CommissionScopeChain, financialDomain.CommissionKind, time.Time) ([]*financialDomain.CommissionRule, error) {
	return f.rules, nil
}

// acceptWithRules accepts a 50 000 000 XOF offer on a listing at 5% and returns
// the commission rate the transaction was posted at.
func acceptWithRules(t *testing.T, rules ...*financialDomain.CommissionRule) float64 {
	t.Helper()
	offer, listing := makeAcceptableOffer(t)
	for _, r := range rules {
		if r.Scope == financialDomain.CommissionScopeEngagement {
			id := listing.EngagementID
			r.ScopeID = &id
		}
	}
	svc := NewSalesOfferService(&stubOfferRepo{offer: offer}, &stubListingRepo{listing: listing}).
		WithCommissionResolver(financialServices.NewCommissionResolver(fixedRules{rules: rules}))
	var rate float64
	svc.altBOverrideForTest = func(_ context.Context, req financialServices.CreateTransactionRequest, _ sharedDomain.ID) error {
		rate = req.CommissionRate
		return nil
	}
	_, err := svc.AcceptOffer(context.Background(), offer.TenantID, offer.ID, offer.CreatedBy)
	require.NoError(t, err)
	return rate
}

func engagementRule(calc financialDomain.CommissionCalcType) *financialDomain.CommissionRule {
	return &financialDomain.CommissionRule{Scope: financialDomain.CommissionScopeEngagement, Kind: financialDomain.CommissionKindManagement, CalcType: calc}
}

// The sale is charged at its sales engagement's commission.
func TestAcceptOffer_ChargesTheSalesEngagementCommission(t *testing.T) {
	pct := engagementRule(financialDomain.CommissionCalcPercentage)
	pct.RateBP = 300
	assert.InDelta(t, 3.0, acceptWithRules(t, pct), 0.0001, "percentage of the sale price")

	fixed := engagementRule(financialDomain.CommissionCalcFixed)
	fixed.Amount = &sharedDomain.Money{Amount: 1_000_000, Currency: "XOF"}
	assert.InDelta(t, 2.0, acceptWithRules(t, fixed), 0.0001, "a 1 000 000 fee on 50 000 000 is 2%")

	tiered := engagementRule(financialDomain.CommissionCalcTiered)
	tiered.Tiers = []financialDomain.CommissionTier{{UpTo: 30_000_000, RateBP: 500}, {UpTo: 0, RateBP: 400}}
	assert.InDelta(t, 4.0, acceptWithRules(t, tiered), 0.0001, "flat-by-band: the price's band rate")

	zero := engagementRule(financialDomain.CommissionCalcFixed)
	zero.Amount = &sharedDomain.Money{Amount: 0, Currency: "XOF"}
	assert.InDelta(t, 0.0, acceptWithRules(t, zero), 0.0001, "a zero fee charges nothing")
}

// Without an engagement rule — or with only the agency default, a rental rate —
// the listing's rate applies.
func TestAcceptOffer_FallsBackToTheListingRate(t *testing.T) {
	assert.InDelta(t, 5.0, acceptWithRules(t), 0.0001)
	agencyDefault := &financialDomain.CommissionRule{Scope: financialDomain.CommissionScopeTenant, Kind: financialDomain.CommissionKindManagement,
		CalcType: financialDomain.CommissionCalcPercentage, RateBP: 1000}
	assert.InDelta(t, 5.0, acceptWithRules(t, agencyDefault), 0.0001)
}
