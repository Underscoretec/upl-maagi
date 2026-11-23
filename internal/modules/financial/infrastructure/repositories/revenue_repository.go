package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// RevenueRepository implements domain.RevenueRepository entirely on sqlc/pgx —
// Phase B (GORM-exit), following the disbursement pilot template. All reads
// (CRUD point reads, the paginated list reads, and the aggregates wave) run
// through the generated querier bound to database.RunInTenantTx (SET LOCAL
// ROLE + app.current_tenant_id), so RLS enforces tenant isolation the same
// way TenantContextMiddleware's GORM tx used to. The read bodies live in
// revenue_sqlc_reader.go; the write bodies (Create/Update/Delete) live in
// revenue_sqlc_writer.go. There is no GORM anywhere in this repository.
type RevenueRepository struct {
	pilotPool *pgxpool.Pool
}

// NewRevenueRepository creates a new RevenueRepository bound to the sqlc pilot
// pgx pool. pool must be non-nil in production (see
// cmd/api/bootstrap/modules/financial.go); tests may pass a real
// testcontainer-backed pool.
func NewRevenueRepository(pool *pgxpool.Pool) domain.RevenueRepository {
	return &RevenueRepository{pilotPool: pool}
}

// Create creates a new revenue record.
func (r *RevenueRepository) Create(ctx context.Context, revenue *domain.Revenue) error {
	return r.createSQLC(ctx, revenue)
}

// GetByID retrieves a revenue record by ID.
func (r *RevenueRepository) GetByID(ctx context.Context, id sharedDomain.ID) (*domain.Revenue, error) {
	return r.getByIDSQLC(ctx, id)
}

// Update updates an existing revenue record.
func (r *RevenueRepository) Update(ctx context.Context, revenue *domain.Revenue) error {
	return r.updateSQLC(ctx, revenue)
}

// Delete deletes a revenue record by ID.
func (r *RevenueRepository) Delete(ctx context.Context, id sharedDomain.ID) error {
	return r.deleteSQLC(ctx, id)
}

// GetByTenant retrieves revenue records by tenant ID with pagination.
func (r *RevenueRepository) GetByTenant(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Revenue, int64, error) {
	return r.getByTenantSQLC(ctx, tenantID, limit, offset)
}

// GetByPeriod retrieves revenue records by period with pagination.
func (r *RevenueRepository) GetByPeriod(ctx context.Context, tenantID sharedDomain.ID, period string, limit, offset int) ([]*domain.Revenue, int64, error) {
	return r.getByPeriodSQLC(ctx, tenantID, period, limit, offset)
}

// GetBySource retrieves revenue records by source with pagination.
func (r *RevenueRepository) GetBySource(ctx context.Context, source string, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Revenue, int64, error) {
	return r.getBySourceSQLC(ctx, source, tenantID, limit, offset)
}

// GetByDateRange retrieves revenue records within a date range.
func (r *RevenueRepository) GetByDateRange(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time) ([]*domain.Revenue, error) {
	return r.getByDateRangeSQLC(ctx, tenantID, startDate, endDate)
}

// GetRevenueStats retrieves revenue statistics for a tenant.
func (r *RevenueRepository) GetRevenueStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.RevenueStats, error) {
	return r.getRevenueStatsSQLC(ctx, tenantID, from, to)
}

// GetRevenueByCategory retrieves revenue grouped by category.
func (r *RevenueRepository) GetRevenueByCategory(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) ([]*domain.CategoryRevenue, error) {
	return r.getRevenueByCategorySQLC(ctx, tenantID, from, to)
}

// GetRevenueGrowth retrieves revenue growth data over time.
func (r *RevenueRepository) GetRevenueGrowth(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time, period string) ([]*domain.RevenueGrowth, error) {
	return r.getRevenueGrowthSQLC(ctx, tenantID, from, to, period)
}

// GetProjectedRevenue retrieves projected revenue data.
func (r *RevenueRepository) GetProjectedRevenue(ctx context.Context, tenantID sharedDomain.ID, months int) ([]*domain.RevenueProjection, error) {
	return r.getProjectedRevenueSQLC(ctx, tenantID, months)
}
