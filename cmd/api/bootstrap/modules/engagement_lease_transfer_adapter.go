package modules

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	engagementServices "maagi/internal/modules/engagement/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// engagementLeaseTransferAdapter moves a property's current leases to the
// engagement that replaces theirs (engagement → rental bridge, in the
// composition root). Runs on the handover's transaction when there is one
// (InTenantTx joins the ambient tx), so the engagements and the leases change
// together.
type engagementLeaseTransferAdapter struct {
	pool *pgxpool.Pool
}

func (a engagementLeaseTransferAdapter) TransferCurrentLeases(ctx context.Context, tenantID, fromEngagementID, toEngagementID sharedDomain.ID) (int, error) {
	var moved int64
	err := database.InTenantTx(ctx, a.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			tag, err := tx.Exec(ctx,
				`UPDATE rental.leases SET engagement_id = $2, updated_at = now()
				 WHERE engagement_id = $1 AND status IN ('draft', 'pending', 'active')`,
				fromEngagementID.String(), toEngagementID.String())
			if err != nil {
				return err
			}
			moved = tag.RowsAffected()
			// The renter accounts of those leases follow them.
			_, err = tx.Exec(ctx,
				`UPDATE financial.renter_accounts ra SET engagement_id = $2, updated_at = now()
				 FROM rental.leases l
				 WHERE ra.lease_id = l.id AND l.engagement_id = $2 AND ra.engagement_id = $1`,
				fromEngagementID.String(), toEngagementID.String())
			return err
		})
	return int(moved), err
}

var _ engagementServices.EngagementLeaseTransfer = engagementLeaseTransferAdapter{}
