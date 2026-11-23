package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// CommissionRepository implements the domain.CommissionRepository interface on
// pgx/sqlc.
//
// Reads run on the sqlc siblings in commission_sqlc_reader.go; writes run on the
// pgx primitives in commission_pgx_writer.go (CreateCtx/UpdateCtx and the *OnTx
// primitives), each enlisting in the ambient unit-of-work via database.InTenantTx.
// GORM has been removed: the pilot pool is mandatory (cmd/api/main.go fatals
// without it), so the old nil-pool GORM fallback was dead code.
type CommissionRepository struct {
	pilotPool *pgxpool.Pool
}

// NewCommissionRepository creates a new pgx-backed CommissionRepository.
func NewCommissionRepository(pilotPool *pgxpool.Pool) domain.CommissionRepository {
	return &CommissionRepository{pilotPool: pilotPool}
}

// Create creates a new commission.
func (r *CommissionRepository) Create(ctx context.Context, commission *domain.Commission) error {
	return r.CreateCtx(ctx, commission)
}

// GetByID retrieves a commission by ID.
func (r *CommissionRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Commission, error) {
	return r.getByIDSQLC(ctx, id)
}

// Update updates an existing commission.
func (r *CommissionRepository) Update(ctx context.Context, commission *domain.Commission) error {
	return r.UpdateCtx(ctx, commission)
}

// Delete hard-deletes a commission by ID (RLS-scoped via the ctx tenant).
func (r *CommissionRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.DeleteOnTx(ctx, tx, id)
		})
}

// GetByTenant retrieves commissions by tenant ID with pagination.
func (r *CommissionRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	return r.getByTenantSQLC(ctx, tenantID, limit, offset)
}

// GetByAgent retrieves commissions for an agent with pagination.
func (r *CommissionRepository) GetByAgent(ctx context.Context, agentID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	return r.getByAgentSQLC(ctx, agentID, tenantID, limit, offset)
}

// GetByTransaction retrieves the commission for a transaction.
func (r *CommissionRepository) GetByTransaction(ctx context.Context, transactionID sharedDomain.ID) (*domain.Commission, error) {
	return r.getByTransactionSQLC(ctx, transactionID)
}

// GetByStatus retrieves commissions by status with pagination.
func (r *CommissionRepository) GetByStatus(ctx context.Context, status domain.CommissionStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Commission, int64, error) {
	return r.getByStatusSQLC(ctx, status, tenantID, limit, offset)
}

// GetByDateRange retrieves commissions within a date range with pagination.
func (r *CommissionRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Commission, int64, error) {
	return r.getByDateRangeSQLC(ctx, tenantID, startDate, endDate, limit, offset)
}

// GetUnpaidCommissions retrieves all unpaid commissions for an agent.
func (r *CommissionRepository) GetUnpaidCommissions(ctx context.Context, agentID, tenantID sharedDomain.ID) ([]*domain.Commission, error) {
	return r.getUnpaidCommissionsSQLC(ctx, agentID, tenantID)
}

// GetPaidCommissions retrieves paid commissions for an agent within a window.
func (r *CommissionRepository) GetPaidCommissions(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Commission, error) {
	return r.getPaidCommissionsSQLC(ctx, agentID, tenantID, from, to)
}

// GetCommissionStats retrieves commission statistics for a tenant.
func (r *CommissionRepository) GetCommissionStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.CommissionStats, error) {
	return r.getCommissionStatsSQLC(ctx, tenantID, from, to)
}

// GetAgentCommissionSummary retrieves the commission summary for an agent.
func (r *CommissionRepository) GetAgentCommissionSummary(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) (*domain.AgentCommissionSummary, error) {
	return r.getAgentCommissionSummarySQLC(ctx, agentID, tenantID, from, to)
}

// BulkMarkAsPaid transitions the given approved commissions to paid, stamping
// payment_id/paid_date (RLS-scoped via the ctx tenant).
func (r *CommissionRepository) BulkMarkAsPaid(ctx context.Context, commissionIDs []sharedDomain.ID, paymentID sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.BulkMarkAsPaidOnTx(ctx, tx, commissionIDs, paymentID)
		})
}
