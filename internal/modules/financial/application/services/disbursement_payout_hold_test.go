package services

import (
	"context"
	"errors"
	"testing"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakePayoutHolds map[sharedDomain.ID]string

func (f fakePayoutHolds) PayoutHoldReason(_ context.Context, _, ownerID sharedDomain.ID) (string, error) {
	return f[ownerID], nil
}

func TestCheckPayoutHold(t *testing.T) {
	held, cleared := sharedDomain.NewID(), sharedDomain.NewID()
	s := &DisbursementService{}
	ctx, tenant := context.Background(), sharedDomain.NewID()
	if err := s.checkPayoutHold(ctx, &domain.Disbursement{PayeeType: domain.PayeeTypeOwner, PayeeID: held}, tenant); err != nil {
		t.Fatalf("without a checker nothing is held: %v", err)
	}
	s.SetPayoutHoldChecker(fakePayoutHolds{held: "succession_not_verified"})
	err := s.checkPayoutHold(ctx, &domain.Disbursement{PayeeType: domain.PayeeTypeOwner, PayeeID: held}, tenant)
	var de *sharedDomain.DomainError
	if !errors.As(err, &de) || de.Type != ErrCodePayoutHeld || de.Message != "succession_not_verified" {
		t.Fatalf("a held owner: %v", err)
	}
	if err := s.checkPayoutHold(ctx, &domain.Disbursement{PayeeType: domain.PayeeTypeOwner, PayeeID: cleared}, tenant); err != nil {
		t.Errorf("a cleared owner is paid: %v", err)
	}
	if err := s.checkPayoutHold(ctx, &domain.Disbursement{PayeeType: domain.PayeeTypeVendor, PayeeID: held}, tenant); err != nil {
		t.Errorf("only owners are held: %v", err)
	}
}
