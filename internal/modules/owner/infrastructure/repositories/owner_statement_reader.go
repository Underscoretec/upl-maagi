package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	ownerdb "maagi/internal/modules/owner/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/database/pgconv"
)

// OwnerStatementReader holds the ad-hoc owner-statement read queries that
// OwnerStatementService used to run inline. It runs on the pgx pilot pool
// (owner GORM-exit Phase 3): each query opens its own tenant-scoped pgx
// transaction via database.RunInTenantTx. Because each read runs in its own
// pilot transaction, a failing SELECT can only poison that throwaway tx — it can
// never poison the caller's request transaction, so the former GORM
// queryInSavepoint poison-guard is no longer needed for these reads. Both queries
// read committed data (existing statements / active leases), so the pilot-pool
// connection sees exactly what a committed read should.
type OwnerStatementReader struct {
	pilotPool *pgxpool.Pool
}

// NewOwnerStatementReader builds the reader over the pgx pilot pool.
func NewOwnerStatementReader(pilotPool *pgxpool.Pool) *OwnerStatementReader {
	return &OwnerStatementReader{pilotPool: pilotPool}
}

// StatementExistsForBatchAndOwner reports whether a non-deleted owner statement
// already exists for the (tenant, batch, owner, period-start) tuple. Read-only.
func (r *OwnerStatementReader) StatementExistsForBatchAndOwner(
	ctx context.Context,
	tenantID sharedDomain.ID,
	batchID sharedDomain.ID,
	ownerID sharedDomain.ID,
	periodStart time.Time,
) (bool, error) {
	var count int64
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			n, err := ownerdb.New(tx).StatementExistsForBatchAndOwner(ctx, ownerdb.StatementExistsForBatchAndOwnerParams{
				TenantID:        pgconv.IDToPgUUID(tenantID),
				PaymentBatchID:  pgconv.IDToPgUUID(batchID),
				OwnerID:         pgconv.IDToPgUUID(ownerID),
				PeriodStartDate: pgconv.PgTimestamptz(periodStart),
			})
			count = n
			return err
		})
	if err != nil {
		return false, fmt.Errorf("StatementExistsForBatchAndOwner: %w", err)
	}
	return count > 0, nil
}

// ActiveLeasePropertyIDs returns the subset of propertyIDs (text UUIDs) that have
// at least one active lease for the tenant.
func (r *OwnerStatementReader) ActiveLeasePropertyIDs(
	ctx context.Context,
	tenantID sharedDomain.ID,
	propertyIDs []string,
) ([]string, error) {
	if len(propertyIDs) == 0 {
		return nil, nil
	}
	var out []string
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			ids, err := ownerdb.New(tx).ActiveLeasePropertyIDs(ctx, ownerdb.ActiveLeasePropertyIDsParams{
				Column1:  pgconv.UUIDStringsToPg(propertyIDs),
				TenantID: pgconv.IDToPgUUID(tenantID),
			})
			out = ids
			return err
		})
	if err != nil {
		return nil, err
	}
	return out, nil
}
