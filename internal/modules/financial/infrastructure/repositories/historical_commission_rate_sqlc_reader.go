package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	domain "maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// historical_commission_rate_sqlc_reader.go holds the sqlc/pgx READ
// implementation for HistoricalCommissionRateRepository — kept in its own file
// alongside historical_commission_rate_repository.go (dispatch) and
// historical_commission_rate_sqlc_writer.go (writes), now that GORM has been
// removed entirely (Phase B). The read runs through the generated querier
// bound to a database.RunInTenantTx (SET LOCAL ROLE + app.current_tenant_id),
// so RLS enforces the same tenant isolation the former GORM path gets from
// TenantContextMiddleware. The query carries no tenant_id predicate by design —
// RLS scopes it — and the not-found semantics match the former GORM path
// exactly: FindRateAt returns (nil, nil), NOT an error, when no row covers the
// date.

// findRateAtSQLC mirrors FindRateAt over the pilot pool. Returns (nil, nil) when
// no row covers asOf for the owner (pgx.ErrNoRows), matching the GORM path.
func (r *HistoricalCommissionRateRepository) findRateAtSQLC(
	ctx context.Context,
	ownerID sharedDomain.ID,
	asOf time.Time,
	tenantID sharedDomain.ID,
) (*domain.HistoricalCommissionRate, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *domain.HistoricalCommissionRate
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).FindHistoricalCommissionRateAt(ctx,
				financialdb.FindHistoricalCommissionRateAtParams{
					OwnerID: idToPgUUID(ownerID),
					AsOf:    pgTimestamptzFromTime(asOf),
				})
			if err != nil {
				return err
			}
			result = historicalCommissionRateRowToDomain(row)
			return nil
		})
	if errors.Is(err, pgx.ErrNoRows) {
		// No row covers asOf — the GORM path returns (nil, nil) here too.
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("historical_commission_rate_repository: FindRateAt: %w", err)
	}
	return result, nil
}

// historicalCommissionRateRowToDomain maps a generated sqlc row onto the domain
// entity, producing the same shape the GORM path returns from FindRateAt.
func historicalCommissionRateRowToDomain(row financialdb.FinancialHistoricalCommissionRate) *domain.HistoricalCommissionRate {
	hcr := &domain.HistoricalCommissionRate{
		PeriodStart:       row.PeriodStart.Time,
		PeriodEnd:         row.PeriodEnd.Time,
		Rate:              numericToFloat(row.Rate),
		PropertyID:        pgUUIDToIDPtr(row.PropertyID),
		SourceStatementID: pgTextPtr(row.SourceStatementID),
		Notes:             pgTextPtr(row.Notes),
		CreatedBy:         pgUUIDToIDPtr(row.CreatedBy),
	}
	hcr.ID = pgUUIDToID(row.ID)
	hcr.TenantID = pgUUIDToID(row.TenantID)
	hcr.OwnerID = pgUUIDToID(row.OwnerID)
	if row.CreatedAt.Valid {
		hcr.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt.Valid {
		hcr.UpdatedAt = row.UpdatedAt.Time
	}
	return hcr
}

// numericToFloat converts a pgtype.Numeric read from a NUMERIC column to float64,
// matching how the GORM path scans numeric(5,2) into the domain's float64 Rate.
// A SQL NULL (never expected — rate is NOT NULL) maps to 0.
func numericToFloat(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return 0
	}
	return f.Float64
}

// pgTextPtr converts a nullable pgtype.Text to *string (SQL NULL ⇒ nil), matching
// how GORM reads a nullable text column into a *string domain field.
// (pgTextPtr lives in bank_catalog_sqlc_reader.go — same package.)
