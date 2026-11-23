package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PropertyOwnerReader resolves a property's owner_id from the property schema,
// tenant-scoped via RLS. It lets financial services look up a property owner
// without a GORM handle — replacing the raw `s.db.Raw("SELECT owner_id FROM
// property.properties WHERE id = ? AND tenant_id = ?")` reads that previously
// coupled those services to *gorm.DB. It reads through database.InTenantTx so it
// enlists in the caller's unit-of-work when one is present, else opens its own
// tenant-scoped tx.
type PropertyOwnerReader struct {
	pilotPool *pgxpool.Pool
}

// NewPropertyOwnerReader builds a PropertyOwnerReader over the RLS-fenced pool.
func NewPropertyOwnerReader(pool *pgxpool.Pool) *PropertyOwnerReader {
	return &PropertyOwnerReader{pilotPool: pool}
}

// OwnerIDForProperty returns the owner_id of the given property within the
// tenant, or an empty ID when the property is not found (mirroring the prior
// GORM query's "no row" behavior, which callers treat as "skip"). A genuine
// query error is returned to the caller.
func (r *PropertyOwnerReader) OwnerIDForProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID) (sharedDomain.ID, error) {
	var ownerID sharedDomain.ID
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			var u pgtype.UUID
			row := tx.QueryRow(ctx,
				"SELECT owner_id FROM property.properties WHERE id = $1 AND tenant_id = $2",
				idToPgUUID(propertyID), idToPgUUID(tenantID))
			if scanErr := row.Scan(&u); scanErr != nil {
				if errors.Is(scanErr, pgx.ErrNoRows) {
					return nil // not found → empty ID, no error
				}
				return scanErr
			}
			ownerID = pgUUIDToID(u)
			return nil
		})
	return ownerID, err
}
