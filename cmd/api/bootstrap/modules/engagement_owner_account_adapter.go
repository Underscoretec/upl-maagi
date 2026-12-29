package modules

import (
	"context"

	engagementServices "maagi/internal/modules/engagement/application/services"
	financialServices "maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// engagementOwnerAccountAdapter opens the owner's ledger account when one of their
// engagements activates (EngagementService → OwnerAccountService.EnsureAccount). A
// failure is logged, not returned: the activation stands and the startup pass opens
// the missing account.
type engagementOwnerAccountAdapter struct {
	accounts *financialServices.OwnerAccountService
	logger   sharedDomain.Logger
}

func (a engagementOwnerAccountAdapter) EnsureOwnerAccount(ctx context.Context, tenantID, ownerID, by sharedDomain.ID, commissionRate *float64) {
	if a.accounts == nil || ownerID.IsEmpty() {
		return
	}
	if by.IsEmpty() {
		by = tenantID // system stand-in for the audit trail
	}
	account, created, err := a.accounts.EnsureAccount(ctx, ownerID, tenantID, by, "engagement activated",
		financialServices.EnsureAccountOptions{CommissionRate: commissionRate})
	if a.logger == nil {
		return
	}
	if err != nil {
		a.logger.Warn("could not open the owner account on engagement activation",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return
	}
	if created {
		a.logger.Info("Owner account opened on engagement activation",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
			sharedDomain.Field{Key: "account_id", Value: account.ID.String()})
	}
}

var _ engagementServices.OwnerLedgerAccountOpener = engagementOwnerAccountAdapter{}
