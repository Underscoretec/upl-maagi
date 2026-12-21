package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// advance_recoupment_entry_sqlc_writer.go holds the sqlc/pgx WRITE
// implementation for AdvanceRecoupmentEntryRepository (Phase B — GORM-exit,
// following the disbursement pilot template). AdvanceRecoupmentEntry is
// append-only (Create is the ONLY write in the domain interface — no Update or
// SoftDelete) and has no BeforeCreate hook: NewAdvanceRecoupmentEntry sets
// id/created_at/updated_at/created_by/updated_by/tenant_id via
// sharedDomain.NewEntity at construction time, so this mirrors a plain
// db.Create(entry) with all 12 columns always written.

// createSQLC inserts a new AdvanceRecoupmentEntry over the pilot pool. Mirrors
// AdvanceRecoupmentEntryRepository.Create's plain db.Create(entry) — see
// CreateAdvanceRecoupmentEntry in queries/owner_advance_recoupment.sql for the
// exact column parity notes.
func (r *AdvanceRecoupmentEntryRepository) createSQLC(ctx context.Context, entry *domain.AdvanceRecoupmentEntry) error {
	userRole := database.UserRoleFromContext(ctx)
	// InTenantTx: joins the caller's unit of work when the ctx carries one (an
	// advance recovery writes the entry with its ledger posting), else opens one.
	err := database.InTenantTx(ctx, r.pilotPool, entry.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).CreateAdvanceRecoupmentEntry(ctx, advanceRecoupmentEntryToCreateParams(entry))
		})
	if err != nil {
		return sharedDomain.NewDomainError("recoupment_create_failed",
			fmt.Sprintf("failed to create advance recoupment entry: %s", err.Error()))
	}
	return nil
}

// advanceRecoupmentEntryToCreateParams maps a domain.AdvanceRecoupmentEntry
// onto CreateAdvanceRecoupmentEntry's params, mirroring GORM's column set
// exactly (all 12 columns are always sent; AdvanceRecoupmentEntry has no hooks
// to replicate).
func advanceRecoupmentEntryToCreateParams(entry *domain.AdvanceRecoupmentEntry) financialdb.CreateAdvanceRecoupmentEntryParams {
	return financialdb.CreateAdvanceRecoupmentEntryParams{
		ID:        idToPgUUID(entry.ID),
		TenantID:  idToPgUUID(entry.TenantID),
		CreatedAt: pgTimestamptzFromTime(entry.CreatedAt),
		UpdatedAt: pgTimestamptzFromTime(entry.UpdatedAt),
		CreatedBy: idToPgUUID(entry.CreatedBy),
		UpdatedBy: idToPgUUID(entry.UpdatedBy),

		AdvanceID:     idToPgUUID(entry.AdvanceID),
		PaymentID:     idToPgUUID(entry.PaymentID),
		TransactionID: idToPgUUID(entry.TransactionID),

		Amount:         entry.Amount,
		RemainingAfter: entry.RemainingAfter,
		RecoupedAt:     pgTimestamptzFromTime(entry.RecoupedAt),
	}
}
