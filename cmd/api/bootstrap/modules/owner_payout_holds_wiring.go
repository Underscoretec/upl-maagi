package modules

import (
	"context"
	"errors"

	"maagi/cmd/api/bootstrap"
	financialServices "maagi/internal/modules/financial/application/services"
	ownerServices "maagi/internal/modules/owner/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// ownerPayoutHoldsAdapter gives the financial module the payout holds of the owner module (owner and
// renter onboarding redesign §3.5): a succession owner is paid once its case and its legal representative
// are verified. It resolves the owner module on use, so module start order does not matter.
type ownerPayoutHoldsAdapter struct {
	app *bootstrap.Application
}

var (
	_ financialServices.PayoutHoldChecker = ownerPayoutHoldsAdapter{}
	_ financialServices.HeldPayeeLister   = ownerPayoutHoldsAdapter{}
)

func (a ownerPayoutHoldsAdapter) service() (*ownerServices.OwnerSuccessionService, error) {
	owner, ok := a.app.ModuleRegistry.GetModule("Owner").(*OwnerModule)
	if !ok || owner == nil {
		return nil, errors.New("the owner module is not available to check payout holds")
	}
	return owner.successionService(a.app), nil
}

func (a ownerPayoutHoldsAdapter) PayoutHoldReason(ctx context.Context, tenantID, ownerID sharedDomain.ID) (string, error) {
	svc, err := a.service()
	if err != nil {
		return "", err
	}
	return svc.PayoutHoldReason(ctx, tenantID, ownerID)
}

func (a ownerPayoutHoldsAdapter) HeldPayees(ctx context.Context, tenantID sharedDomain.ID) ([]financialServices.HeldPayee, error) {
	svc, err := a.service()
	if err != nil {
		return nil, err
	}
	held, err := svc.HeldPayees(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	out := make([]financialServices.HeldPayee, 0, len(held))
	for _, h := range held {
		out = append(out, financialServices.HeldPayee{OwnerID: h.OwnerID, Label: h.Label, Reason: h.Reason})
	}
	return out, nil
}
