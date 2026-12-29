package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// OwnerEngagementReader tells the owner directory which owners have an active engagement, of a type or of
// any type — owner and renter onboarding redesign §3.8. Hand-written pgx like the rest of the module.
type OwnerEngagementReader struct {
	pool *pgxpool.Pool
}

// NewOwnerEngagementReader constructs the reader.
func NewOwnerEngagementReader(pool *pgxpool.Pool) *OwnerEngagementReader {
	return &OwnerEngagementReader{pool: pool}
}

// OwnerIDsWithEngagement returns the owners with an active engagement of engagementType (rental, tax,
// sales), or of any type when engagementType is empty.
func (r *OwnerEngagementReader) OwnerIDsWithEngagement(ctx context.Context, tenantID sharedDomain.ID, engagementType string) ([]sharedDomain.ID, error) {
	var out []sharedDomain.ID
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT DISTINCT owner_id::text FROM engagement.engagements
			WHERE tenant_id = $1 AND status = 'active' AND owner_id IS NOT NULL AND ($2 = '' OR engagement_type = $2)`,
			tenantID.String(), engagementType)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				return err
			}
			if id, err := sharedDomain.ParseID(s); err == nil {
				out = append(out, id)
			}
		}
		return rows.Err()
	})
	return out, err
}
