package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// OwnerAdvanceRepository implements domain.OwnerAdvanceRepository on pgx/sqlc.
//
// Reads run on the sqlc siblings in owner_advance_sqlc_reader.go; writes run on
// the pgx CreateCtx/UpdateCtx primitives in owner_advance_pgx_writer.go, each
// enlisting in the ambient unit-of-work via database.InTenantTx. GORM has been
// removed: the pilot pool is mandatory (cmd/api/main.go fatals without it), so
// the old nil-pool GORM fallback was dead code.
type OwnerAdvanceRepository struct {
	pilotPool *pgxpool.Pool
}

// NewOwnerAdvanceRepository creates a new pgx-backed OwnerAdvanceRepository.
func NewOwnerAdvanceRepository(pilotPool *pgxpool.Pool) domain.OwnerAdvanceRepository {
	return &OwnerAdvanceRepository{pilotPool: pilotPool}
}

// Create persists a new advance record.
func (r *OwnerAdvanceRepository) Create(ctx context.Context, advance *domain.OwnerAdvance) error {
	return r.CreateCtx(ctx, advance)
}

// Update saves changes to an existing advance scoped by tenant_id.
func (r *OwnerAdvanceRepository) Update(ctx context.Context, advance *domain.OwnerAdvance) error {
	return r.UpdateCtx(ctx, advance)
}

// GetByID retrieves a single advance by primary key within the given tenant.
func (r *OwnerAdvanceRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.OwnerAdvance, error) {
	return r.getByIDSQLC(ctx, id, tenantID)
}

// List returns a filtered, paginated list of advances plus the total count.
func (r *OwnerAdvanceRepository) List(ctx context.Context, tenantID sharedDomain.ID, filter domain.OwnerAdvanceFilter, page, limit int) ([]*domain.OwnerAdvance, int64, error) {
	return r.listSQLC(ctx, tenantID, filter, page, limit)
}

// GetOpenByOwner returns all advances in a recoupable state for the given owner,
// ordered FIFO (oldest RequestedAt first) for recoupment drain.
func (r *OwnerAdvanceRepository) GetOpenByOwner(ctx context.Context, ownerID, tenantID sharedDomain.ID) ([]*domain.OwnerAdvance, error) {
	return r.getOpenByOwnerSQLC(ctx, ownerID, tenantID)
}

// GetAgingReport computes the aging bucket summary as of asOf.
func (r *OwnerAdvanceRepository) GetAgingReport(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time) (*domain.AdvanceAgingReport, error) {
	return r.getAgingReportSQLC(ctx, tenantID, asOf)
}

// GetTopOwnersByOutstanding returns the top `limit` owners ranked by outstanding
// advance balance (Phase 11 — Reporting).
func (r *OwnerAdvanceRepository) GetTopOwnersByOutstanding(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]domain.OwnerAdvanceExposureEntry, error) {
	return r.getTopOwnersByOutstandingSQLC(ctx, tenantID, limit)
}
