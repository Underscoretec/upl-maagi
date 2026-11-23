package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
)

// RenterLeaseUnit is one lease of a renter as needed by consumers that scope
// data to the renter's own units (e.g. the maintenance renter portal).
type RenterLeaseUnit struct {
	LeaseID    domain.ID
	PropertyID domain.ID
	UnitID     *domain.ID // nil when the lease carries no unit (single-unit property)
	Status     string
}

// RenterLeaseUnitReader reads a renter's active and pending leases (tenant-scoped,
// RLS-enforced via the tenant tx).
type RenterLeaseUnitReader struct {
	pool *pgxpool.Pool
}

// NewRenterLeaseUnitReader creates the reader over the pgx pool.
func NewRenterLeaseUnitReader(pool *pgxpool.Pool) *RenterLeaseUnitReader {
	return &RenterLeaseUnitReader{pool: pool}
}

// ListActiveAndPending returns the renter's non-deleted leases whose status is
// active or pending. renterID is the renter PROFILE id (rental.leases.renter_id).
func (r *RenterLeaseUnitReader) ListActiveAndPending(ctx context.Context, tenantID, renterID domain.ID) ([]RenterLeaseUnit, error) {
	var out []RenterLeaseUnit
	err := runInTenantTx(ctx, r.pool, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, property_id, unit_id, status
			FROM rental.leases
			WHERE tenant_id = $1
			  AND renter_id = $2
			  AND status IN ('active', 'pending')
			  AND deleted_at IS NULL`,
			idToPgUUID(tenantID), idToPgUUID(renterID))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, propertyID, unitID pgtype.UUID
			var status string
			if err := rows.Scan(&id, &propertyID, &unitID, &status); err != nil {
				return err
			}
			l := RenterLeaseUnit{LeaseID: pgUUIDToID(id), PropertyID: pgUUIDToID(propertyID), Status: status}
			if unitID.Valid {
				u := pgUUIDToID(unitID)
				l.UnitID = &u
			}
			out = append(out, l)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list renter leases: %w", err)
	}
	return out, nil
}
