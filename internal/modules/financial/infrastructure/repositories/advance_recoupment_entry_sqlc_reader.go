package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// advance_recoupment_entry_sqlc_reader.go holds the sqlc/pgx READ implementation
// for AdvanceRecoupmentEntryRepository — kept in its own file alongside
// advance_recoupment_entry_repository.go (dispatch) and
// advance_recoupment_entry_sqlc_writer.go (writes), now that GORM has been
// removed entirely (Phase B). RLS on the RunInTenantTx connection scopes rows
// to the caller's tenant.

// listByAdvanceSQLC mirrors ListByAdvance over the pilot pool.
func (r *AdvanceRecoupmentEntryRepository) listByAdvanceSQLC(ctx context.Context, advanceID, tenantID sharedDomain.ID) ([]*domain.AdvanceRecoupmentEntry, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result []*domain.AdvanceRecoupmentEntry
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListAdvanceRecoupmentsByAdvance(ctx, idToPgUUID(advanceID))
			if err != nil {
				return err
			}
			result = make([]*domain.AdvanceRecoupmentEntry, 0, len(rows))
			for i := range rows {
				result = append(result, advanceRecoupmentEntryRowToDomain(rows[i]))
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to list recoupment entries: %w", err)
	}
	return result, nil
}

// advanceRecoupmentEntryRowToDomain maps a generated sqlc row onto the domain
// entity, producing the same shape the GORM path returns.
func advanceRecoupmentEntryRowToDomain(row financialdb.FinancialOwnerAdvanceRecoupment) *domain.AdvanceRecoupmentEntry {
	e := &domain.AdvanceRecoupmentEntry{
		AdvanceID:      pgUUIDToID(row.AdvanceID),
		PaymentID:      pgUUIDToID(row.PaymentID),
		TransactionID:  pgUUIDToID(row.TransactionID),
		Amount:         row.Amount,
		RemainingAfter: row.RemainingAfter,
	}
	if row.RecoupedAt.Valid {
		e.RecoupedAt = row.RecoupedAt.Time
	}
	e.ID = pgUUIDToID(row.ID)
	e.TenantID = pgUUIDToID(row.TenantID)
	e.CreatedBy = pgUUIDToID(row.CreatedBy)
	e.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if row.CreatedAt.Valid {
		e.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		e.UpdatedAt = row.UpdatedAt.Time
	}
	return e
}
