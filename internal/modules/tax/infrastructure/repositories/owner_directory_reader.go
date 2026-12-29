package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// OwnerTaxProfileReader tells the owner directory which owners have a tax profile and whether it is
// complete (a taxpayer category and a tax number) — owner and renter onboarding redesign §3.8.
type OwnerTaxProfileReader struct {
	pool *pgxpool.Pool
}

// NewOwnerTaxProfileReader constructs the reader.
func NewOwnerTaxProfileReader(pool *pgxpool.Pool) *OwnerTaxProfileReader {
	return &OwnerTaxProfileReader{pool: pool}
}

// OwnerTaxProfiles returns the owners with a complete tax profile and those with an incomplete one.
func (r *OwnerTaxProfileReader) OwnerTaxProfiles(ctx context.Context, tenantID sharedDomain.ID) (complete, incomplete []sharedDomain.ID, err error) {
	err = database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).ListOwnerTaxProfileStates(ctx, pgconv.IDToPgUUID(tenantID))
		for _, row := range rows {
			if row.Complete {
				complete = append(complete, pgconv.PgUUIDToID(row.OwnerID))
			} else {
				incomplete = append(incomplete, pgconv.PgUUIDToID(row.OwnerID))
			}
		}
		return err
	})
	return complete, incomplete, err
}
