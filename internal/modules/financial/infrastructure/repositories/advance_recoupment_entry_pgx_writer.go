package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	sharedDomain "maagi/internal/shared/domain"
)

// advance_recoupment_entry_pgx_writer.go — Bundle 5a-5 (ADDITIVE — no caller
// flipped yet): the pgx `*OnTx` write primitive for
// AdvanceRecoupmentEntryRepository, added ALONGSIDE the standalone createSQLC in
// advance_recoupment_entry_sqlc_writer.go (untouched, still the live path behind
// Create). Nothing here switches a caller; this exists so a later ledger-flip
// bundle can compose the recoupment-entry insert into the caller's single
// pgx.Tx (alongside the split rent-receipt ledger entries + advance/account
// balance updates), mirroring the 5a owner-advance writer.
//
// AdvanceRecoupmentEntry is append-only (Create is the ONLY write in the domain
// interface — no Update/Delete) and has no BeforeCreate hook, so only CreateOnTx
// is needed. It reuses the existing advanceRecoupmentEntryToCreateParams mapper.

// CreateOnTx inserts a new advance recoupment entry on a pgx transaction.
// Mirrors createSQLC's CreateAdvanceRecoupmentEntry call (reusing
// advanceRecoupmentEntryToCreateParams); NewAdvanceRecoupmentEntry sets
// id/audit/timestamps at construction time.
func (r *AdvanceRecoupmentEntryRepository) CreateOnTx(ctx context.Context, tx pgx.Tx, entry *domain.AdvanceRecoupmentEntry) error {
	if err := financialsqlc.NewQuerier(tx).CreateAdvanceRecoupmentEntry(ctx, advanceRecoupmentEntryToCreateParams(entry)); err != nil {
		return sharedDomain.NewDomainError("recoupment_create_failed",
			fmt.Sprintf("failed to create advance recoupment entry: %s", err.Error()))
	}
	return nil
}
