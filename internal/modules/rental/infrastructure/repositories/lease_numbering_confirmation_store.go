package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	rentalsqlc "maagi/internal/modules/rental/infrastructure/sqlc"
	rentaldb "maagi/internal/modules/rental/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
)

// LeaseNumberingConfirmationStore reads and writes the tenant-level
// lease_numbering_confirmed flag on tenant.organizations. These are targeted
// cross-schema operations kept out of the tenant domain module on purpose;
// housing them here in infrastructure keeps LeaseNumberingService free of a
// persistence driver. tenant.organizations is FORCE row-level security with a
// tenant_isolation policy (id = app.current_tenant()), so each call runs inside
// runInTenantTx(tenantID) which sets the app.current_tenant_id GUC.
type LeaseNumberingConfirmationStore struct {
	pool *pgxpool.Pool
}

// NewLeaseNumberingConfirmationStore builds the store over the pilot pgx pool.
func NewLeaseNumberingConfirmationStore(pool *pgxpool.Pool) *LeaseNumberingConfirmationStore {
	return &LeaseNumberingConfirmationStore{pool: pool}
}

// IsConfirmed returns the tenant's lease_numbering_confirmed flag (false when unset
// or when the tenant row is not visible).
func (s *LeaseNumberingConfirmationStore) IsConfirmed(ctx context.Context, tenantID domain.ID) (bool, error) {
	var confirmed bool
	err := runInTenantTx(ctx, s.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		v, e := rentalsqlc.NewQuerier(tx).GetLeaseNumberingConfirmed(ctx, idToPgUUID(tenantID))
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return nil
			}
			return e
		}
		confirmed = v
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("lease numbering: failed to read confirmation flag: %w", err)
	}
	return confirmed, nil
}

// SetConfirmed updates the tenant's lease_numbering_confirmed flag.
func (s *LeaseNumberingConfirmationStore) SetConfirmed(ctx context.Context, tenantID domain.ID, confirmed bool) error {
	return runInTenantTx(ctx, s.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		return rentalsqlc.NewQuerier(tx).SetLeaseNumberingConfirmed(ctx, rentaldb.SetLeaseNumberingConfirmedParams{
			ID:                      idToPgUUID(tenantID),
			LeaseNumberingConfirmed: confirmed,
		})
	})
}
