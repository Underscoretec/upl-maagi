package services

// Wave 2 — OwnerStatementService.FindIssuedStatementForPayment
//
// Called by PaymentService.Reverse (Wave 2) to determine whether a reversed
// payment was already captured in a published (issued/sent/viewed/finalized)
// owner statement. When a match is found, the caller will invoke Supersede to
// generate a corrected revision. When no match is found (nil, nil), the
// reversal completes without touching owner statements.
//
// This file is a thin service-layer wrapper around the repository method
// FinancialRepository.FindIssuedStatementForLeasePayment, which contains the
// multi-hop SQL join across rental.leases → property_management → owner schemas.

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// FindIssuedStatementForPayment returns the ID of the first owner statement
// in status {issued, sent, viewed, finalized} whose period includes paidDate
// AND whose lease set includes leaseID. Returns nil, nil if no such statement
// exists. Satisfies the OwnerStatementSuperseder interface consumed by
// PaymentService.Reverse (rental module).
func (s *OwnerStatementService) FindIssuedStatementForPayment(
	ctx context.Context,
	paidDate time.Time,
	leaseID, tenantID domain.ID,
) (*domain.ID, error) {
	return s.financialRepo.FindIssuedStatementForLeasePayment(ctx, tenantID, leaseID, paidDate)
}
