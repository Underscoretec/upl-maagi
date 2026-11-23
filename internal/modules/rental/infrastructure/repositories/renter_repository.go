package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// RenterProfileRepositoryImpl is the sqlc/pgx implementation of the
// RenterProfileRepository interface over the RLS-fenced pilot pool. Reads reuse
// scanRenterRow (renter_pgx_reader.go / renter_pgx_queries.go) which runs the
// AfterFind hook; writes reuse CreateOnTx/UpdateOnTx (renter_pgx_writer.go) which
// run the BeforeSave hook — preserving the value-object ↔ column sync the GORM
// lifecycle hooks used to perform.
type RenterProfileRepositoryImpl struct {
	pilotPool *pgxpool.Pool
}

// NewRenterProfileRepository creates a new pgx-backed renter profile repository.
func NewRenterProfileRepository(pilotPool *pgxpool.Pool) rentalDomain.RenterProfileRepository {
	return &RenterProfileRepositoryImpl{pilotPool: pilotPool}
}

// ListWithFilters returns a filtered, paginated page of renters.
func (r *RenterProfileRepositoryImpl) ListWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.RenterListFilters, offset, limit int) ([]*rentalDomain.RenterProfile, error) {
	return r.listWithFiltersPgx(ctx, tenantID, filters, offset, limit)
}

// CountWithFilters returns the count of renters matching the filters.
func (r *RenterProfileRepositoryImpl) CountWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.RenterListFilters) (int64, error) {
	return r.countWithFiltersPgx(ctx, tenantID, filters)
}
