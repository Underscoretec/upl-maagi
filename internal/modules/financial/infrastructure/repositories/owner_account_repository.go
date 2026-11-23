package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	domain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// OwnerAccountRepository implements domain.OwnerAccountRepository on pgx/sqlc.
//
// Reads run on the sqlc siblings in owner_account_sqlc_reader.go; writes run on
// the pgx primitives in owner_account_pgx_writer.go (CreateCtx/UpdateCtx, each
// enlisting in the ambient unit-of-work via database.InTenantTx). GORM has been
// removed: the pilot pool is mandatory (cmd/api/main.go fatals without it), so
// the old nil-pool GORM fallback was dead code.
type OwnerAccountRepository struct {
	pilotPool *pgxpool.Pool
}

// NewOwnerAccountRepository creates a new pgx-backed owner account repository.
func NewOwnerAccountRepository(pilotPool *pgxpool.Pool) domain.OwnerAccountRepository {
	return &OwnerAccountRepository{pilotPool: pilotPool}
}

func (r *OwnerAccountRepository) Create(ctx context.Context, account *domain.OwnerAccount) error {
	return r.CreateCtx(ctx, account)
}

func (r *OwnerAccountRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.OwnerAccount, error) {
	return r.getByIDSQLC(ctx, id, tenantID)
}

func (r *OwnerAccountRepository) GetByOwnerID(ctx context.Context, ownerID, tenantID sharedDomain.ID) (*domain.OwnerAccount, error) {
	return r.getByOwnerIDSQLC(ctx, ownerID, tenantID)
}

func (r *OwnerAccountRepository) GetActiveByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID) (*domain.OwnerAccount, error) {
	return r.getActiveByOwnerSQLC(ctx, ownerID, tenantID)
}

func (r *OwnerAccountRepository) Update(ctx context.Context, account *domain.OwnerAccount) error {
	return r.UpdateCtx(ctx, account)
}

func (r *OwnerAccountRepository) FindAll(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.OwnerAccount, int64, error) {
	return r.findAllSQLC(ctx, tenantID, limit, offset)
}

func (r *OwnerAccountRepository) FindByStatus(ctx context.Context, status domain.OwnerAccountStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.OwnerAccount, int64, error) {
	return r.findByStatusSQLC(ctx, status, tenantID, limit, offset)
}

func (r *OwnerAccountRepository) FindPendingPayout(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.OwnerAccount, int64, error) {
	return r.FindByStatus(ctx, domain.OwnerAccountStatusPendingPayout, tenantID, limit, offset)
}

func (r *OwnerAccountRepository) GetTotalOwed(ctx context.Context, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return r.getTotalOwedSQLC(ctx, tenantID)
}

func (r *OwnerAccountRepository) CountByStatus(ctx context.Context, tenantID sharedDomain.ID) (map[domain.OwnerAccountStatus]int64, error) {
	return r.countByStatusSQLC(ctx, tenantID)
}

func (r *OwnerAccountRepository) CountAll(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	return r.countAllSQLC(ctx, tenantID)
}

// FindFiltered returns owner accounts matching the provided filters (P10b).
// All filters are AND-ed together; nil/zero fields are skipped. See
// findFilteredSQLC (owner_account_sqlc_reader.go) for the filter mapping.
func (r *OwnerAccountRepository) FindFiltered(ctx context.Context, tenantID sharedDomain.ID, filters domain.OwnerAccountFilters, limit, offset int) ([]*domain.OwnerAccount, int64, error) {
	return r.findFilteredSQLC(ctx, tenantID, filters, limit, offset)
}
