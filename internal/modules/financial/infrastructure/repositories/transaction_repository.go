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

// TransactionRepository implements domain.TransactionRepository on pgx/sqlc.
//
// Reads run on the sqlc siblings in transaction_sqlc_reader.go; writes run on
// the pgx *OnTx primitives in transaction_pgx_writer.go via database.InTenantTx
// (reuse the ambient unit-of-work tx when present, else open a tenant-scoped
// one — matching the previous GORM autocommit-or-enlist semantics). GORM has
// been removed: the pilot pool is mandatory (cmd/api/main.go fatals without it),
// so the old nil-pool GORM fallback was dead code.
type TransactionRepository struct {
	pilotPool *pgxpool.Pool
}

// NewTransactionRepository creates a new pgx-backed TransactionRepository.
func NewTransactionRepository(pilotPool *pgxpool.Pool) domain.TransactionRepository {
	return &TransactionRepository{pilotPool: pilotPool}
}

// Create creates a new transaction.
func (r *TransactionRepository) Create(ctx context.Context, transaction *domain.Transaction) error {
	return database.InTenantTx(ctx, r.pilotPool, transaction.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.CreateTransactionOnTx(ctx, tx, transaction)
		})
}

// GetByID retrieves a transaction by ID.
func (r *TransactionRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Transaction, error) {
	return r.getByIDSQLC(ctx, id)
}

// Update updates an existing transaction.
func (r *TransactionRepository) Update(ctx context.Context, transaction *domain.Transaction) error {
	return database.InTenantTx(ctx, r.pilotPool, transaction.TenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.UpdateTransactionOnTx(ctx, tx, transaction)
		})
}

// Delete hard-deletes a transaction by ID (RLS-scoped via the ctx tenant).
func (r *TransactionRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return database.InTenantTx(ctx, r.pilotPool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return r.DeleteTransactionOnTx(ctx, tx, id)
		})
}

// GetByTenant retrieves transactions by tenant ID with pagination.
func (r *TransactionRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return r.getByTenantSQLC(ctx, tenantID, limit, offset)
}

// GetByProperty retrieves transactions for a property with pagination.
func (r *TransactionRepository) GetByProperty(ctx context.Context, propertyID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return r.getByPropertySQLC(ctx, propertyID, tenantID, limit, offset)
}

// GetByAgent retrieves transactions for an agent with pagination.
func (r *TransactionRepository) GetByAgent(ctx context.Context, agentID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return r.getByAgentSQLC(ctx, agentID, tenantID, limit, offset)
}

// GetByClient retrieves transactions for a client with pagination.
func (r *TransactionRepository) GetByClient(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return r.getByClientSQLC(ctx, clientID, tenantID, limit, offset)
}

// GetByType retrieves transactions of a given type with pagination.
func (r *TransactionRepository) GetByType(ctx context.Context, transactionType string, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Transaction, int64, error) {
	return r.getByTypeSQLC(ctx, transactionType, tenantID, limit, offset)
}

// GetByDateRange retrieves transactions within a date range with pagination.
func (r *TransactionRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Transaction, int64, error) {
	return r.getByDateRangeSQLC(ctx, tenantID, startDate, endDate, limit, offset)
}

// FindByPropertyOwnerDate returns the transaction matching a property, owner and
// date (used by the disbursement import dedup).
func (r *TransactionRepository) FindByPropertyOwnerDate(ctx context.Context, propertyID, ownerID sharedDomain.ID, date time.Time, tenantID sharedDomain.ID) (*domain.Transaction, error) {
	return r.findByPropertyOwnerDateSQLC(ctx, propertyID, ownerID, date, tenantID)
}

// GetCommissionTransactions retrieves commission transactions for an agent in a window.
func (r *TransactionRepository) GetCommissionTransactions(ctx context.Context, agentID, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.Transaction, error) {
	return r.getCommissionTransactionsSQLC(ctx, agentID, tenantID, from, to)
}

// GetUnpaidCommissions retrieves transactions with unpaid commissions.
func (r *TransactionRepository) GetUnpaidCommissions(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.Transaction, error) {
	return r.getUnpaidCommissionsSQLC(ctx, tenantID)
}

// GetTransactionStats retrieves transaction statistics for a tenant.
func (r *TransactionRepository) GetTransactionStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.TransactionStats, error) {
	return r.getTransactionStatsSQLC(ctx, tenantID, from, to)
}

// FindByIdempotencyKey returns the transaction for an idempotency key, if any.
func (r *TransactionRepository) FindByIdempotencyKey(ctx context.Context, tenantID sharedDomain.ID, key string) (*domain.Transaction, error) {
	return r.findByIdempotencyKeySQLC(ctx, tenantID, key)
}

// GetAgentPerformance retrieves agent performance aggregates for a tenant.
func (r *TransactionRepository) GetAgentPerformance(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.AgentPerformance, error) {
	return r.getAgentPerformanceSQLC(ctx, tenantID, from, to)
}
