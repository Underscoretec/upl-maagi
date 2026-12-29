package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// OwnerPayoutAccountReader tells the owner directory which owners have a payout account — owner and
// renter onboarding redesign §3.8.
type OwnerPayoutAccountReader struct {
	pool *pgxpool.Pool
}

// NewOwnerPayoutAccountReader constructs the reader.
func NewOwnerPayoutAccountReader(pool *pgxpool.Pool) *OwnerPayoutAccountReader {
	return &OwnerPayoutAccountReader{pool: pool}
}

// OwnerIDsWithPayoutAccount returns the owners with at least one payout account.
func (r *OwnerPayoutAccountReader) OwnerIDsWithPayoutAccount(ctx context.Context, tenantID sharedDomain.ID) ([]sharedDomain.ID, error) {
	var out []sharedDomain.ID
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := financialsqlc.NewQuerier(tx).ListOwnersWithPayoutAccount(ctx, pgconv.IDToPgUUID(tenantID))
		for _, row := range rows {
			out = append(out, pgconv.PgUUIDToID(row))
		}
		return err
	})
	return out, err
}
