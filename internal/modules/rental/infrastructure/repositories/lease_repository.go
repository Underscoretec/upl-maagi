package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// LeaseRepositoryImpl is the sqlc/pgx implementation of the LeaseRepository
// interface over the RLS-fenced pilot pool. The read/write internals live in
// lease_pgx_reader.go (enriched list + scanLeaseRow), lease_pgx_writer.go
// (CreateOnTx/UpdateOnTx), and lease_pgx_queries.go (the remaining reads, CRUD,
// party loading, and Search). All access runs through database.InTenantTx
// (enlist-or-open), so a caller's ambient pgx unit-of-work composes.
type LeaseRepositoryImpl struct {
	pilotPool *pgxpool.Pool
}

// NewLeaseRepository creates a new pgx-backed lease repository. CFG.C3.5: since rental.leases.settings is
// dropped, every read hydrates a lease's L3 override from the centralized store (config.entity_configs) —
// there is no column-only mode anymore.
func NewLeaseRepository(pilotPool *pgxpool.Pool) rentalDomain.LeaseRepository {
	return &LeaseRepositoryImpl{pilotPool: pilotPool}
}

// NewLeaseRepositoryWithStoreHydration is retained as an alias of NewLeaseRepository (CFG.C3.5: store
// hydration is now unconditional — the old reversible gate is gone). Kept so existing wiring compiles.
func NewLeaseRepositoryWithStoreHydration(pilotPool *pgxpool.Pool) rentalDomain.LeaseRepository {
	return NewLeaseRepository(pilotPool)
}

// ListWithFilters lists leases with optional filters and enriched
// property/unit/renter info (see listWithFiltersPgx).
func (r *LeaseRepositoryImpl) ListWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters, offset, limit int) ([]*rentalDomain.Lease, error) {
	return r.listWithFiltersPgx(ctx, tenantID, filters, offset, limit)
}

// CountWithFilters counts leases matching the optional filters.
func (r *LeaseRepositoryImpl) CountWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters) (int64, error) {
	return r.countWithFiltersPgx(ctx, tenantID, filters)
}
