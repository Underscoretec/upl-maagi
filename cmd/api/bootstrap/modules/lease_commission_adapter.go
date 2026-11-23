package modules

import (
	"context"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// leaseCommissionOverrideAdapter bridges the rental LeaseService's consumer-owned
// LeaseCommissionOverrideWriter port to the financial CommissionRuleService, so a
// per-lease commission override entered in the create-lease wizard is persisted as
// a lease-scope financial.commission_rules row. Keeps the rental module free of a
// financial-domain import (the mapping lives here in the composition root).
type leaseCommissionOverrideAdapter struct {
	svc *financialServices.CommissionRuleService
}

func (a leaseCommissionOverrideAdapter) WriteLeaseCommissionOverride(
	ctx context.Context, tenantID, leaseID sharedDomain.ID,
	calcType string, ratePercent float64, amount *sharedDomain.Money,
) error {
	id := leaseID
	rule := &financialDomain.CommissionRule{
		Scope:   financialDomain.CommissionScopeLease,
		ScopeID: &id,
		Kind:    financialDomain.CommissionKindManagement,
	}
	if calcType == "fixed" {
		rule.CalcType = financialDomain.CommissionCalcFixed
		rule.Amount = amount
	} else {
		rule.CalcType = financialDomain.CommissionCalcPercentage
		rule.RateBP = int(ratePercent*100 + 0.5)
	}
	_, err := a.svc.Create(ctx, tenantID, rule)
	return err
}

var _ rentalServices.LeaseCommissionOverrideWriter = leaseCommissionOverrideAdapter{}
