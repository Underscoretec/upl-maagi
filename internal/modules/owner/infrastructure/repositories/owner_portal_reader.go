package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// OwnerPortalReader holds the cross-schema reads OwnerPortalService needs but
// that don't belong to the owner portal repository. It lets the service stay
// free of a persistence driver — replacing its former s.db.WithContext(ctx).Raw
// GORM queries. Reads run through database.InTenantTx so the tenant RLS GUC is
// set (both tenant.organizations and identity.* are RLS-fenced).
type OwnerPortalReader struct {
	pilotPool *pgxpool.Pool
}

// NewOwnerPortalReader builds a reader over the RLS-fenced pool.
func NewOwnerPortalReader(pool *pgxpool.Pool) *OwnerPortalReader {
	return &OwnerPortalReader{pilotPool: pool}
}

// AgencyAdminUserID resolves the agency admin user for a tenant, used when an
// owner sends a message to the agency. It first reads tenant.organizations'
// admin_user_id; if that is missing/unparseable it falls back to any active user
// with an admin-like role. Returns an error when neither source yields a user.
func (r *OwnerPortalReader) AgencyAdminUserID(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.ID, error) {
	tenant := tenantID.String()
	role := database.UserRoleFromContext(ctx)

	var resolved sharedDomain.ID
	err := database.InTenantTx(ctx, r.pilotPool, tenant, role, func(ctx context.Context, tx pgx.Tx) error {
		q := ownerdb.New(tx)
		// Prefer the explicit admin_user_id on the tenant organization.
		adminUserID, scanErr := q.GetTenantAdminUserID(ctx, pgconv.IDToPgUUID(tenantID))
		if scanErr != nil && !errors.Is(scanErr, pgx.ErrNoRows) {
			return scanErr
		}
		if id := pgconv.PgUUIDToID(adminUserID); !id.IsEmpty() {
			resolved = id
			return nil
		}

		// Fall back to any active user holding an admin-like role.
		userID, scanErr := q.FindActiveAdminUser(ctx, pgconv.IDToPgUUID(tenantID))
		if scanErr != nil {
			if errors.Is(scanErr, pgx.ErrNoRows) {
				return fmt.Errorf("no agency admin found for tenant")
			}
			return fmt.Errorf("failed to find agency admin: %w", scanErr)
		}
		resolved = pgconv.PgUUIDToID(userID)
		if resolved.IsEmpty() {
			return fmt.Errorf("no agency admin found for tenant")
		}
		return nil
	})
	if err != nil {
		return sharedDomain.ID{}, err
	}
	return resolved, nil
}
