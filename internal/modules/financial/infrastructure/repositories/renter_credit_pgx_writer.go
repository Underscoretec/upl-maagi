package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
)

// renter_credit_pgx_writer.go — Bundle 5a-4 (additive): pgx write primitive
// for RenterCreditRepository, alongside the existing GORM AddCredit in
// renter_credit_repository.go — untouched, still the live path; nothing is
// flipped by this file. Mirrors invoice_pgx_writer.go's CreateOnTx shape: the
// caller supplies a tx (from database.RunInTenantTx) so the write commits
// atomically with whatever else runs in the same transaction (e.g. the
// invoice settlement that produced the overpayment).

// AddCreditOnTx records a credit movement (positive or negative) for a
// client on a pgx transaction. Mirrors RenterCreditRepository.AddCredit's
// GORM db.Create(&entry) via domain.NewRenterCreditEntry.
func (r *RenterCreditRepository) AddCreditOnTx(ctx context.Context, tx pgx.Tx, tenantID, clientID sharedDomain.ID, amount sharedDomain.Money, reason string, by sharedDomain.ID) error {
	entry := domain.NewRenterCreditEntry(clientID, tenantID, by, amount, reason)
	if err := financialsqlc.NewQuerier(tx).CreateRenterCreditEntry(ctx, renterCreditEntryToCreateParams(&entry)); err != nil {
		return fmt.Errorf("failed to add renter credit (pgx): %w", err)
	}
	return nil
}

// renterCreditEntryToCreateParams maps a domain.RenterCreditEntry onto
// CreateRenterCreditEntry's params, mirroring GORM's column set exactly.
func renterCreditEntryToCreateParams(e *domain.RenterCreditEntry) financialdb.CreateRenterCreditEntryParams {
	return financialdb.CreateRenterCreditEntryParams{
		ID:              idToPgUUID(e.ID),
		TenantID:        idToPgUUID(e.TenantID),
		ClientID:        idToPgUUID(e.ClientID),
		Amount:          e.Amount,
		Reason:          pgText(e.Reason),
		SourcePaymentID: optionalPgUUID(e.SourcePaymentID),
		CreatedAt:       pgTimestamptzFromTime(e.CreatedAt),
		UpdatedAt:       pgTimestamptzFromTime(e.UpdatedAt),
		CreatedBy:       idToPgUUID(e.CreatedBy),
		UpdatedBy:       idToPgUUID(e.UpdatedBy),
	}
}
