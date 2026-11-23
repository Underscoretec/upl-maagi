package services

import (
	"context"
	"fmt"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── OwnerClearedFundsReader (F2b-B scaffold) ─────────────────────────────────
//
// Derives a per-owner "cleared funds" balance over the existing append-only
// financial.ledger_entries — no new table. "Cleared funds" is the portion of
// rent already collected from renters that has not yet been paid out to the
// owner: Available = Collected (Σ rent_income + rent_collection) − PaidOut (Σ
// owner_period_payout). This is purely a READ model; it does not write
// anything. It backs both the GET /disbursements/cleared-funds observability
// endpoint and (when the global flag is on) the DisbursementService.Create
// clearance gate.

// ownerClearedFundsLedgerReader is the narrow, driver-free port this reader
// uses to sum ledger entries. Satisfied structurally by
// *repositories.LedgerRepository.SumOwnerClearedFunds — NOT part of
// domain.LedgerRepository (adding it there would force every mock/fake
// implementing that interface to grow a method it doesn't need; see
// ledger_repository.go's doc comment on SumOwnerClearedFunds).
type ownerClearedFundsLedgerReader interface {
	SumOwnerClearedFunds(ctx context.Context, ownerAccountID, tenantID sharedDomain.ID) (collected, paidOut sharedDomain.Money, err error)
}

// OwnerClearedFunds is the derived balance for one owner.
type OwnerClearedFunds struct {
	Collected sharedDomain.Money // Σ rent_income + rent_collection legs posted to the owner's account
	PaidOut   sharedDomain.Money // Σ owner_period_payout legs posted to the owner's account (non-negative magnitude)
	Available sharedDomain.Money // Collected − PaidOut
}

// OwnerClearedFundsReader resolves the derived cleared-funds balance for an
// owner (by owner/party ID, not by owner-account ID).
type OwnerClearedFundsReader interface {
	ClearedFundsForOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID) (OwnerClearedFunds, error)
}

// ownerClearedFundsReader is the default OwnerClearedFundsReader
// implementation: resolve the owner's active financial account, then sum the
// two ledger categories that make up cleared funds.
type ownerClearedFundsReader struct {
	ledgerRepo       ownerClearedFundsLedgerReader
	ownerAccountRepo domain.OwnerAccountRepository
}

// NewOwnerClearedFundsReader constructs the default OwnerClearedFundsReader.
func NewOwnerClearedFundsReader(
	ledgerRepo ownerClearedFundsLedgerReader,
	ownerAccountRepo domain.OwnerAccountRepository,
) OwnerClearedFundsReader {
	return &ownerClearedFundsReader{
		ledgerRepo:       ledgerRepo,
		ownerAccountRepo: ownerAccountRepo,
	}
}

// ClearedFundsForOwner resolves ownerID → active owner account, then sums the
// ledger. An owner with no active financial account has, by definition,
// cleared nothing yet — this returns a zero-valued OwnerClearedFunds WITHOUT
// an error, mirroring owner_statement_review_service.go's
// refreshLedgerTotals, which treats "no active account" the same way (logs
// and continues rather than failing the caller).
func (r *ownerClearedFundsReader) ClearedFundsForOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID) (OwnerClearedFunds, error) {
	account, err := r.ownerAccountRepo.GetActiveByOwner(ctx, ownerID, tenantID)
	if err != nil {
		return OwnerClearedFunds{}, nil
	}

	collected, paidOut, err := r.ledgerRepo.SumOwnerClearedFunds(ctx, account.ID, tenantID)
	if err != nil {
		return OwnerClearedFunds{}, fmt.Errorf("sum owner cleared funds: %w", err)
	}

	available, err := collected.Subtract(paidOut)
	if err != nil {
		return OwnerClearedFunds{}, fmt.Errorf("compute available cleared funds: %w", err)
	}

	return OwnerClearedFunds{
		Collected: collected,
		PaidOut:   paidOut,
		Available: available,
	}, nil
}
