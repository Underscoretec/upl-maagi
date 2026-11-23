package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// LedgerAdjustmentRepository implements domain.LedgerAdjustmentRepository on
// sqlc/pgx. Reads (GetByID, List, GetPendingApprovals) run through the generated
// querier in ledger_adjustment_sqlc_reader.go; writes (Create, Update) delegate
// to the ctx-only pgx siblings in ledger_adjustment_pgx_writer.go. All paths run
// under database.RunInTenantTx / InTenantTx so RLS enforces tenant isolation.
type LedgerAdjustmentRepository struct {
	pilotPool *pgxpool.Pool
}

// NewLedgerAdjustmentRepository creates a new sqlc/pgx-backed repository. The
// pool is the always-on RLS-subject pool (app.PilotPgxPool).
func NewLedgerAdjustmentRepository(pilotPool *pgxpool.Pool) domain.LedgerAdjustmentRepository {
	return &LedgerAdjustmentRepository{pilotPool: pilotPool}
}

// Create persists a new adjustment (delegates to the pgx CreateCtx sibling).
func (r *LedgerAdjustmentRepository) Create(ctx context.Context, adj *domain.LedgerAdjustment) error {
	return r.CreateCtx(ctx, adj)
}

// Update saves state changes to an existing adjustment, scoped by id AND
// tenant_id (delegates to the pgx UpdateCtx sibling, which preserves the
// optimistic-concurrency not-found-or-stale check).
func (r *LedgerAdjustmentRepository) Update(ctx context.Context, adj *domain.LedgerAdjustment) error {
	return r.UpdateCtx(ctx, adj)
}

// GetByID retrieves a single adjustment by primary key within the given tenant.
func (r *LedgerAdjustmentRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.LedgerAdjustment, error) {
	return r.getByIDSQLC(ctx, id, tenantID)
}

// List returns a filtered, paginated set of adjustments together with the total count.
func (r *LedgerAdjustmentRepository) List(
	ctx context.Context,
	tenantID sharedDomain.ID,
	filter domain.LedgerAdjustmentFilter,
	page, limit int,
) ([]*domain.LedgerAdjustment, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return r.listSQLC(ctx, tenantID, filter, page, limit)
}

// GetPendingApprovals returns adjustments in pending_approval status, ordered oldest-first.
func (r *LedgerAdjustmentRepository) GetPendingApprovals(
	ctx context.Context,
	tenantID sharedDomain.ID,
	page, limit int,
) ([]*domain.LedgerAdjustment, int64, error) {
	return r.getPendingApprovalsSQLC(ctx, tenantID, page, limit)
}
