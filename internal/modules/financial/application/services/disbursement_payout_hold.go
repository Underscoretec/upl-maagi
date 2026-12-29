package services

import (
	"context"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// disbursement_payout_hold.go — payouts held for an owner whose succession is not cleared (owner and
// renter onboarding redesign §3.5): the deposit or payment of a disbursement to such an owner waits.

// PayoutHoldChecker says why payouts to an owner are held ("" when they may be paid). Implemented by the
// owner module: a succession owner is paid once its case and its legal representative are verified
// (owner and renter onboarding redesign §3.5).
type PayoutHoldChecker interface {
	PayoutHoldReason(ctx context.Context, tenantID, ownerID sharedDomain.ID) (string, error)
}

// ErrCodePayoutHeld refuses money going out to an owner whose payouts are held; the message carries the
// reason (succession_not_verified, representative_not_verified).
const ErrCodePayoutHeld = "financial.disbursement.payout_held"

// SetPayoutHoldChecker wires the owner payout holds checked before money goes out.
func (s *DisbursementService) SetPayoutHoldChecker(c PayoutHoldChecker) {
	s.payoutHolds = c
}

// checkPayoutHold refuses money going out to an owner whose payouts are held. Statements, collections and
// the disbursement itself carry on; only the deposit or payment waits.
func (s *DisbursementService) checkPayoutHold(ctx context.Context, d *domain.Disbursement, tenantID sharedDomain.ID) error {
	if s.payoutHolds == nil || d.PayeeType != domain.PayeeTypeOwner || d.PayeeID.IsEmpty() {
		return nil
	}
	reason, err := s.payoutHolds.PayoutHoldReason(ctx, tenantID, d.PayeeID)
	if err != nil {
		return err
	}
	if reason != "" {
		return sharedDomain.NewDomainError(ErrCodePayoutHeld, reason)
	}
	return nil
}
