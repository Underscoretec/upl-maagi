package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// VendorAccountRepository implements domain.VendorAccountRepository entirely
// on sqlc/pgx — Phase B (GORM-exit), following the disbursement pilot
// template. All reads (GetByID, GetByVendorID, List, AgingReport) run through
// the generated querier bound to database.RunInTenantTx (SET LOCAL ROLE +
// app.current_tenant_id), so RLS enforces tenant isolation the same way
// TenantContextMiddleware's GORM tx used to. The read bodies live in
// vendor_account_sqlc_reader.go; the write bodies (Create/Update) live in
// vendor_account_sqlc_writer.go. There is no GORM anywhere in this repository.
type VendorAccountRepository struct {
	pilotPool *pgxpool.Pool
}

// NewVendorAccountRepository creates a new VendorAccountRepository bound to
// the sqlc pilot pgx pool. pool must be non-nil in production (see
// cmd/api/bootstrap/modules/financial.go); tests may pass a real
// testcontainer-backed pool (see internal/shared/integration_tests/sqlc_pilot
// and internal/modules/financial/integration_tests' sharedPilotPool).
func NewVendorAccountRepository(pool *pgxpool.Pool) domain.VendorAccountRepository {
	return &VendorAccountRepository{pilotPool: pool}
}

// Create persists a new vendor account.
func (r *VendorAccountRepository) Create(ctx context.Context, account *domain.VendorAccount) error {
	return r.createSQLC(ctx, account)
}

// Update saves changes to an existing vendor account, scoped by id AND tenant_id.
// If no row is matched, returns vendor_account_not_found_or_stale.
func (r *VendorAccountRepository) Update(ctx context.Context, account *domain.VendorAccount) error {
	return r.updateSQLC(ctx, account)
}

// GetByID retrieves a single vendor account by primary key within the given tenant.
func (r *VendorAccountRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	return r.getByIDSQLC(ctx, id, tenantID)
}

// GetByVendorID retrieves the vendor account for a specific vendor within the tenant.
// Returns vendor_account_not_found if no account exists yet for this vendor.
func (r *VendorAccountRepository) GetByVendorID(ctx context.Context, vendorID, tenantID sharedDomain.ID) (*domain.VendorAccount, error) {
	return r.getByVendorIDSQLC(ctx, vendorID, tenantID)
}

// List returns a paginated set of vendor accounts along with the total count,
// sorted by created_at DESC.
func (r *VendorAccountRepository) List(ctx context.Context, tenantID sharedDomain.ID, page, limit int) ([]*domain.VendorAccount, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	return r.listSQLC(ctx, tenantID, page, limit)
}

// AgingReport returns outstanding vendor payables bucketed by age as of asOf.
// Phase 11 — Reporting.
func (r *VendorAccountRepository) AgingReport(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time) (*domain.VendorAgingReport, error) {
	return r.agingReportSQLC(ctx, tenantID, asOf)
}
