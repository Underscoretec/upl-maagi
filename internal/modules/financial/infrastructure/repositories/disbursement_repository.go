package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// DisbursementRepository implements domain.DisbursementRepository entirely on
// sqlc/pgx — the Phase B GORM-exit pilot/template for the financial module.
// Fixed-shape reads (FindByID) and the variable-filter List both run through
// the generated querier bound to database.RunInTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces tenant isolation the same way
// TenantContextMiddleware's GORM tx used to. The read bodies live in
// disbursement_sqlc_reader.go; the write bodies (Create/Update) live in
// disbursement_sqlc_writer.go. There is no GORM anywhere in this repository.
type DisbursementRepository struct {
	pilotPool *pgxpool.Pool
}

// NewDisbursementRepository creates a new DisbursementRepository bound to the
// sqlc pilot pgx pool. pool must be non-nil in production (see
// cmd/api/bootstrap/modules/financial.go); tests may pass a real
// testcontainer-backed pool (see internal/shared/integration_tests/sqlc_pilot
// and internal/modules/financial/integration_tests' sharedPilotPool).
func NewDisbursementRepository(pool *pgxpool.Pool) domain.DisbursementRepository {
	return &DisbursementRepository{pilotPool: pool}
}

// Create persists a new Disbursement.
// The aggregate's TenantID must be set by the caller (from JWT context) before
// calling Create; it is written to the database as-is.
func (r *DisbursementRepository) Create(ctx context.Context, d *domain.Disbursement) error {
	return r.createSQLC(ctx, d)
}

// FindByID retrieves a Disbursement scoped to the given tenantID.
// Returns ErrDisbursementNotFound when the row does not exist or belongs to a
// different tenant (belt-and-braces on top of RLS).
func (r *DisbursementRepository) FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Disbursement, error) {
	return r.findByIDSQLC(ctx, id, tenantID)
}

// Update persists state changes to an existing Disbursement. See
// UpdateDisbursement in queries/disbursement.sql for the exact WHERE-clause
// parity notes (id+tenant_id only — the GORM path's documented updated_at
// optimistic-lock was never actually enforced; ErrDisbursementConcurrentUpdate
// is returned only when the row is not found for this id+tenant_id).
func (r *DisbursementRepository) Update(ctx context.Context, d *domain.Disbursement) error {
	return r.updateSQLC(ctx, d)
}

// List returns a page of Disbursements matching filters together with the
// total matching count (before pagination).
//
// All queries are defensively scoped by tenant_id in addition to RLS.
// Pagination defaults: Page=1, PageSize=25; cap: PageSize max 100.
func (r *DisbursementRepository) List(
	ctx context.Context,
	filters domain.DisbursementFilters,
	tenantID sharedDomain.ID,
) ([]*domain.Disbursement, int64, error) {
	page := filters.Page
	if page <= 0 {
		page = 1
	}
	pageSize := filters.PageSize
	if pageSize <= 0 {
		pageSize = 25
	}
	if pageSize > 100 {
		pageSize = 100
	}
	filters.Page = page
	filters.PageSize = pageSize
	return r.listSQLC(ctx, filters, tenantID)
}
