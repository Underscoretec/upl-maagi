package modules

import (
	"context"
	"math"
	"time"

	engagementServices "maagi/internal/modules/engagement/application/services"
	engagementDomain "maagi/internal/modules/engagement/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// tenantCurrencyReader resolves the tenant's currency (tenant repository).
type tenantCurrencyReader interface {
	GetTenantCurrency(ctx context.Context, tenantID sharedDomain.ID) (string, error)
}

// engagementCommissionSyncAdapter writes the engagement page's commission as the
// engagement-scope commission rule payments use (engagement → financial bridge,
// in the composition root). A change to an engagement that already has a rule is
// dated from today unless the caller gives a date, so earlier periods keep the
// previous rate; a first rate applies from the start.
type engagementCommissionSyncAdapter struct {
	svc      *financialServices.CommissionRuleService
	currency tenantCurrencyReader
	now      func() time.Time
}

func (a engagementCommissionSyncAdapter) SetEngagementCommission(
	ctx context.Context, tenantID, engagementID sharedDomain.ID, c engagementServices.EngagementCommission,
) error {
	id := engagementID
	rule := &financialDomain.CommissionRule{
		Scope:   financialDomain.CommissionScopeEngagement,
		ScopeID: &id,
		Kind:    financialDomain.CommissionKindManagement,
	}
	currency := "XOF"
	if a.currency != nil {
		if cur, err := a.currency.GetTenantCurrency(ctx, tenantID); err == nil && cur != "" {
			currency = cur
		}
	}
	switch {
	case c.Type == engagementDomain.CommissionTypeTiered && len(c.Tiers) > 0:
		rule.CalcType = financialDomain.CommissionCalcTiered
		rule.TierMode = financialDomain.CommissionTierMode(c.TierMode)
		for _, b := range c.Tiers {
			t := financialDomain.CommissionTier{RateBP: int(math.Round(b.Rate * 100))}
			if b.UpTo != nil {
				m, err := sharedDomain.NewMoney(*b.UpTo, currency) // major → minor units
				if err != nil {
					return err
				}
				t.UpTo = m.Amount
			}
			rule.Tiers = append(rule.Tiers, t)
		}
	case c.Type == "fixed" && c.Amount != nil:
		m, err := sharedDomain.NewMoney(*c.Amount, currency)
		if err != nil {
			return err
		}
		rule.CalcType = financialDomain.CommissionCalcFixed
		rule.Amount = &m
	case c.Rate != nil:
		rule.CalcType = financialDomain.CommissionCalcPercentage
		rule.RateBP = int(math.Round(*c.Rate * 100))
	default:
		return nil // no commission value to set
	}

	rule.EffectiveFrom = c.EffectiveFrom
	if rule.EffectiveFrom == nil {
		scope, kind := rule.Scope, rule.Kind
		existing, err := a.svc.List(ctx, tenantID, financialDomain.CommissionRuleFilter{
			Scope: &scope, ScopeID: &id, Kind: &kind, IncludeExpired: true,
		})
		if err != nil {
			return err
		}
		if len(existing) > 0 {
			now := time.Now
			if a.now != nil {
				now = a.now
			}
			t := now().UTC()
			today := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
			rule.EffectiveFrom = &today
		}
	}
	_, err := a.svc.Create(ctx, tenantID, rule)
	return err
}

var _ engagementServices.EngagementCommissionSync = engagementCommissionSyncAdapter{}
