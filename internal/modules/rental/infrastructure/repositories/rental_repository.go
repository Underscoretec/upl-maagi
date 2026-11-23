package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/infrastructure/database"
)

// RentalRepositoryImpl implements the aggregate RentalRepository interface over
// the RLS-fenced pilot pool. All sub-repositories are pgx-backed.
type RentalRepositoryImpl struct {
	pilotPool         *pgxpool.Pool
	leaseRepo         rentalDomain.LeaseRepository
	rentPaymentRepo   rentalDomain.RentPaymentRepository
	renterProfileRepo rentalDomain.RenterProfileRepository
	statisticsRepo    rentalDomain.StatisticsRepository
}

// NewRentalRepository creates a new aggregate rental repository.
func NewRentalRepository(pilotPool *pgxpool.Pool) rentalDomain.RentalRepository {
	return newRentalRepository(pilotPool, NewLeaseRepository(pilotPool))
}

// NewRentalRepositoryWithStoreHydration is NewRentalRepository with the C3.3 reader
// cutover enabled on its lease repository — every lease read through the aggregate
// overlays PaymentProfile from the centralized L3 store (config.entity_configs).
// Bootstrap uses this for the live rental module.
func NewRentalRepositoryWithStoreHydration(pilotPool *pgxpool.Pool) rentalDomain.RentalRepository {
	return newRentalRepository(pilotPool, NewLeaseRepositoryWithStoreHydration(pilotPool))
}

func newRentalRepository(pilotPool *pgxpool.Pool, leaseRepo rentalDomain.LeaseRepository) rentalDomain.RentalRepository {
	return &RentalRepositoryImpl{
		pilotPool:         pilotPool,
		leaseRepo:         leaseRepo,
		rentPaymentRepo:   NewRentPaymentRepository(pilotPool),
		renterProfileRepo: NewRenterProfileRepository(pilotPool),
		statisticsRepo:    NewStatisticsRepository(pilotPool),
	}
}

// Leases returns the lease repository
func (r *RentalRepositoryImpl) Leases() rentalDomain.LeaseRepository {
	return r.leaseRepo
}

// RentPayments returns the rent payment repository
func (r *RentalRepositoryImpl) RentPayments() rentalDomain.RentPaymentRepository {
	return r.rentPaymentRepo
}

// RenterProfiles returns the renter profile repository
func (r *RentalRepositoryImpl) RenterProfiles() rentalDomain.RenterProfileRepository {
	return r.renterProfileRepo
}

// Statistics returns the statistics repository
func (r *RentalRepositoryImpl) Statistics() rentalDomain.StatisticsRepository {
	return r.statisticsRepo
}

// WithTransaction executes fn inside a pgx transaction. The tx is stashed in ctx
// (RunInTenantTx), so the ctx-only sub-repositories enlist in it automatically;
// the tx-repo is also placed under the legacy "rental_repo" key for callers that
// still resolve it that way.
func (r *RentalRepositoryImpl) WithTransaction(ctx context.Context, fn func(context.Context) error) error {
	return database.RunInTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(txCtx context.Context, _ pgx.Tx) error {
			txCtx = context.WithValue(txCtx, rentalRepoCtxKey, r)
			return fn(txCtx)
		})
}

type rentalRepoCtxKeyType struct{}

var rentalRepoCtxKey = rentalRepoCtxKeyType{}
