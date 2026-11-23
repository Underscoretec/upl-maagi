package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// AgencyAccountRepository implements domain.AgencyAccountRepository on pgx/sqlc.
//
// Reads run on the sqlc siblings in agency_account_sqlc_reader.go; writes run on
// the pgx `*OnTx`/`*Ctx` primitives in agency_account_pgx_writer.go, each
// enlisting in the ambient unit-of-work via database.InTenantTx (reuse the ctx
// tx when present, else open a tenant-scoped one). GORM has been removed: the
// pilot pool is mandatory (cmd/api/main.go fatals without it), so the old
// nil-pool GORM fallback was dead code.
type AgencyAccountRepository struct {
	pilotPool *pgxpool.Pool
}

// NewAgencyAccountRepository creates a new pgx-backed agency account repository.
func NewAgencyAccountRepository(pilotPool *pgxpool.Pool) domain.AgencyAccountRepository {
	return &AgencyAccountRepository{pilotPool: pilotPool}
}

func (r *AgencyAccountRepository) Create(ctx context.Context, account *domain.AgencyAccount) error {
	return database.InTenantTx(ctx, r.pilotPool, account.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateOnTx(ctx, tx, account)
		})
}

func (r *AgencyAccountRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.AgencyAccount, error) {
	return r.getByIDSQLC(ctx, id, tenantID)
}

// GetByTenantID returns the commission_revenue agency account for a tenant.
// All existing callers (ledger stats, MTD calculations) expect the primary
// income-tracking account; use FindByTenantAndKind for the cash account.
func (r *AgencyAccountRepository) GetByTenantID(ctx context.Context, tenantID sharedDomain.ID) (*domain.AgencyAccount, error) {
	return r.getByKindSQLC(ctx, tenantID, domain.AgencyAccountKindCommissionRevenue, tenantID.String())
}

func (r *AgencyAccountRepository) Update(ctx context.Context, account *domain.AgencyAccount) error {
	return r.UpdateCtx(ctx, account)
}

// GetOrCreate finds the commission_revenue agency account for a tenant, or
// creates one if none exists.
func (r *AgencyAccountRepository) GetOrCreate(ctx context.Context, tenantID, createdBy sharedDomain.ID, currency string) (*domain.AgencyAccount, error) {
	return r.GetOrCreateCtx(ctx, tenantID, createdBy, currency)
}

// FindByTenantAndKind returns the agency account for the given tenant and kind.
// Returns a NotFoundError when no matching row exists.
func (r *AgencyAccountRepository) FindByTenantAndKind(ctx context.Context, tenantID sharedDomain.ID, kind domain.AgencyAccountKind) (*domain.AgencyAccount, error) {
	return r.getByKindSQLC(ctx, tenantID, kind, fmt.Sprintf("tenant=%s kind=%s", tenantID, kind))
}
