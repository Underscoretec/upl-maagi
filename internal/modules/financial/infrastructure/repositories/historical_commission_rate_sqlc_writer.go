package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// historical_commission_rate_sqlc_writer.go holds the sqlc/pgx WRITE
// implementation for HistoricalCommissionRateRepository (Phase B — GORM-exit,
// following the disbursement pilot template). Unlike Disbursement/
// PaymentDestination/AdvanceRecoupmentEntry, HistoricalCommissionRate has NO
// constructor-time id/created_at/updated_at assignment — NewHistoricalCommissionRate
// leaves them at their Go zero values and relies on GORM's per-field defaults:
// - id has `` — GORM omits a zero PK from
//   the INSERT so Postgres applies the DEFAULT, then reads the generated value
//   back via RETURNING.
// - created_at/updated_at have ``/`autoUpdateTime` — GORM
//   stamps both to time.Now() in Go before the INSERT when they are zero.
// createSQLC reproduces both behaviours explicitly in Go (generate the ID,
// stamp both timestamps when unset) before binding params — there is no
// server-side DEFAULT to lean on for created_at/updated_at, and mirroring the
// ID generation in Go (rather than a bare RETURNING) keeps this a plain :exec
// like the other Phase B writers. The row's ID/CreatedAt/UpdatedAt fields are
// mutated in place, matching GORM's Create(row) which populates row.ID after
// insert (no known call site reads it back, but the parity is kept for
// correctness — see owner_disbursement_import_processor.go's Create call).

// createSQLC inserts a new HistoricalCommissionRate over the pilot pool.
// Mirrors HistoricalCommissionRateRepository.Create's plain db.Create(row),
// including GORM's PK-default and auto-timestamp behaviour (see above).
func (r *HistoricalCommissionRateRepository) createSQLC(ctx context.Context, row *domain.HistoricalCommissionRate) error {
	if row.ID.IsEmpty() {
		row.ID = sharedDomain.NewID()
	}
	now := time.Now().UTC()
	if row.CreatedAt.IsZero() {
		row.CreatedAt = now
	}
	row.UpdatedAt = now

	params, err := historicalCommissionRateToCreateParams(row)
	if err != nil {
		return fmt.Errorf("historical_commission_rate_repository: Create: %w", err)
	}

	userRole := database.UserRoleFromContext(ctx)
	err = database.RunInTenantTx(ctx, r.pilotPool, row.TenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return financialsqlc.NewQuerier(tx).CreateHistoricalCommissionRate(ctx, params)
		})
	if err != nil {
		return fmt.Errorf("historical_commission_rate_repository: Create: %w", err)
	}
	return nil
}

// historicalCommissionRateToCreateParams maps a domain.HistoricalCommissionRate
// onto CreateHistoricalCommissionRate's params, mirroring GORM's column set
// exactly (there is no updated_by column/domain field on this table).
func historicalCommissionRateToCreateParams(row *domain.HistoricalCommissionRate) (financialdb.CreateHistoricalCommissionRateParams, error) {
	rate, err := pgNumericFromFloat(row.Rate)
	if err != nil {
		return financialdb.CreateHistoricalCommissionRateParams{}, fmt.Errorf("failed to convert rate to numeric: %w", err)
	}
	return financialdb.CreateHistoricalCommissionRateParams{
		ID:                idToPgUUID(row.ID),
		TenantID:          idToPgUUID(row.TenantID),
		OwnerID:           idToPgUUID(row.OwnerID),
		PropertyID:        optionalPgUUID(row.PropertyID),
		PeriodStart:       pgDateFromTime(row.PeriodStart),
		PeriodEnd:         pgDateFromTime(row.PeriodEnd),
		Rate:              rate,
		SourceStatementID: nullablePgText(row.SourceStatementID),
		Notes:             nullablePgText(row.Notes),
		CreatedAt:         pgTimestamptzFromTime(row.CreatedAt),
		UpdatedAt:         pgTimestamptzFromTime(row.UpdatedAt),
		CreatedBy:         optionalPgUUID(row.CreatedBy),
	}, nil
}
