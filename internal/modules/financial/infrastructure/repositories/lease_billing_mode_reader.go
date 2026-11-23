package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// LeaseBillingModeReader resolves a lease's billing_mode from the rental schema,
// tenant-scoped via RLS. It lets the (driver-free) RenterAccountService copy a
// lease's billing_mode onto a new renter account without a GORM handle —
// replacing the raw `s.db.Raw("SELECT billing_mode FROM rental.leases WHERE id =
// ? LIMIT 1")` read that previously coupled the service to *gorm.DB. It reads
// through database.InTenantTx so it enlists in the caller's unit-of-work when one
// is present, else opens its own tenant-scoped tx (mirroring PropertyOwnerReader).
type LeaseBillingModeReader struct {
	pilotPool *pgxpool.Pool
}

// NewLeaseBillingModeReader builds a LeaseBillingModeReader over the RLS-fenced pool.
func NewLeaseBillingModeReader(pool *pgxpool.Pool) *LeaseBillingModeReader {
	return &LeaseBillingModeReader{pilotPool: pool}
}

// BillingModeForLease returns the billing_mode string of the given lease within
// the tenant, or "" when the lease is not found (mirroring the prior GORM
// query's "no row" behavior, which the caller treats as "fall back to the safe
// default"). A genuine query error is returned to the caller, which likewise
// falls back to the schedule default.
func (r *LeaseBillingModeReader) BillingModeForLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (string, error) {
	var mode string
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			row := tx.QueryRow(ctx,
				"SELECT billing_mode FROM rental.leases WHERE id = $1 AND tenant_id = $2 LIMIT 1",
				idToPgUUID(leaseID), idToPgUUID(tenantID))
			if scanErr := row.Scan(&mode); scanErr != nil {
				if errors.Is(scanErr, pgx.ErrNoRows) {
					return nil // not found → empty string, no error
				}
				return scanErr
			}
			return nil
		})
	return mode, err
}
