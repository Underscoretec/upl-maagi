package repositories

import (
	"context"
	"time"

	domain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

// RenterAccountRepository implements domain.RenterAccountRepository on sqlc/pgx.
//
// Reads (GetByID, GetByRenterID, GetByLeaseID, GetActiveByRenter; the aggregates
// GetTotalOutstanding/CountByStatus/CountAll; the paginated lists FindAll,
// FindByStatus, FindByProperty, FindInArrears, FindAwaitingRefund,
// FindOverdueRefunds; and the dynamic FindFiltered) run through the generated
// querier in renter_account_sqlc_reader.go. Writes (Create, Update) delegate to
// the ctx-only pgx siblings in renter_account_pgx_writer.go. All paths run under
// database.RunInTenantTx / InTenantTx so RLS enforces tenant isolation.
type RenterAccountRepository struct {
	pilotPool *pgxpool.Pool
}

// NewRenterAccountRepository creates a new sqlc/pgx-backed renter account
// repository over the always-on RLS-subject pool (app.PilotPgxPool).
func NewRenterAccountRepository(pilotPool *pgxpool.Pool) domain.RenterAccountRepository {
	return &RenterAccountRepository{pilotPool: pilotPool}
}

// Create persists a new renter account (delegates to the pgx CreateCtx sibling).
func (r *RenterAccountRepository) Create(ctx context.Context, account *domain.RenterAccount) error {
	return r.CreateCtx(ctx, account)
}

func (r *RenterAccountRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	return r.getByIDSQLC(ctx, id, tenantID)
}

func (r *RenterAccountRepository) GetByRenterID(ctx context.Context, renterID, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	return r.getByRenterIDSQLC(ctx, renterID, tenantID)
}

func (r *RenterAccountRepository) GetByLeaseID(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	return r.getByLeaseIDSQLC(ctx, leaseID, tenantID)
}

func (r *RenterAccountRepository) GetActiveByRenter(ctx context.Context, renterID, tenantID sharedDomain.ID) (*domain.RenterAccount, error) {
	return r.getActiveByRenterSQLC(ctx, renterID, tenantID)
}

// Update persists state changes (delegates to the pgx UpdateCtx sibling). The
// updated_at stamp is refreshed here to preserve the GORM path's behaviour.
func (r *RenterAccountRepository) Update(ctx context.Context, account *domain.RenterAccount) error {
	account.UpdatedAt = time.Now().UTC()
	return r.UpdateCtx(ctx, account)
}

func (r *RenterAccountRepository) FindAll(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	return r.findAllSQLC(ctx, tenantID, limit, offset)
}

func (r *RenterAccountRepository) FindByStatus(ctx context.Context, status domain.RenterAccountStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	return r.findByStatusSQLC(ctx, status, tenantID, limit, offset)
}

func (r *RenterAccountRepository) FindByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	return r.findByPropertySQLC(ctx, propertyID, tenantID, limit, offset)
}

func (r *RenterAccountRepository) FindInArrears(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	return r.FindByStatus(ctx, domain.RenterAccountStatusInArrears, tenantID, limit, offset)
}

func (r *RenterAccountRepository) FindAwaitingRefund(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	return r.FindByStatus(ctx, domain.RenterAccountStatusAwaitingRefund, tenantID, limit, offset)
}

func (r *RenterAccountRepository) FindOverdueRefunds(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	now := time.Now().UTC()
	return r.findOverdueRefundsSQLC(ctx, tenantID, now, limit, offset)
}

func (r *RenterAccountRepository) GetTotalOutstanding(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return r.getTotalOutstandingSQLC(ctx, tenantID)
}

func (r *RenterAccountRepository) CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[domain.RenterAccountStatus]int64, error) {
	return r.countByStatusSQLC(ctx, tenantID)
}

func (r *RenterAccountRepository) CountAll(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return r.countAllSQLC(ctx, tenantID)
}

// FindFiltered returns renter accounts matching the provided filters (P10b).
//
// Filter mapping:
//   - status        → financial.renter_accounts.status (exact match)
//   - property_id   → financial.renter_accounts.property_id (exact UUID)
//   - property_code → property.properties.property_code (ILIKE, via LEFT JOIN)
//   - renter_code   → rental.renters.renter_code (ILIKE, via LEFT JOIN on renter_id)
//   - q             → renter_name ILIKE or renter_email ILIKE (OR)
//   - date_from/to  → updated_at range (updated_at used as last-activity proxy)
//   - amount_min/max → abs((balance->>'amount')::numeric) (minor units)
//
// All filters are AND-ed together. Nil/zero fields are skipped.
func (r *RenterAccountRepository) FindFiltered(ctx context.Context, tenantID sharedDomain.ID, filters domain.RenterAccountFilters, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	return r.findFilteredSQLC(ctx, tenantID, filters, limit, offset)
}
