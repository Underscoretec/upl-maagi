package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// VendorRepository implements domain.VendorRepository entirely on sqlc/pgx —
// Phase B (GORM-exit), following the disbursement pilot template. All reads
// (GetByID, GetByKind, List) run through the generated querier bound to
// database.RunInTenantTx (SET LOCAL ROLE + app.current_tenant_id), so RLS
// enforces tenant isolation the same way TenantContextMiddleware's GORM tx
// used to. The read bodies live in vendor_sqlc_reader.go; the write bodies
// (Create/Update) live in vendor_sqlc_writer.go. There is no GORM anywhere in
// this repository.
//
// A vendor's bank details are its primary payout bank account in
// financial.party_accounts (holder_type vendor), written in the same
// transaction as the vendor and read back with it.
type VendorRepository struct {
	pilotPool *pgxpool.Pool
	accounts  domain.PartyAccountRepository
}

// NewVendorRepository creates a new VendorRepository bound to the sqlc pilot
// pgx pool. pool must be non-nil in production (see
// cmd/api/bootstrap/modules/financial.go and .../maintenance.go — the latter
// wires the same repository into the maintenance module's ContractorService
// for vendor identity sync); tests may pass a real testcontainer-backed pool.
// accounts stores the vendors' bank details; production passes the encrypting
// party account repository.
func NewVendorRepository(pool *pgxpool.Pool, accounts domain.PartyAccountRepository) domain.VendorRepository {
	return &VendorRepository{pilotPool: pool, accounts: accounts}
}

// Create persists a new vendor.
func (r *VendorRepository) Create(ctx context.Context, vendor *domain.Vendor) error {
	return r.createSQLC(ctx, vendor)
}

// Update saves changes to an existing vendor, scoped by id AND tenant_id.
// If no row is matched, returns vendor_not_found_or_stale.
func (r *VendorRepository) Update(ctx context.Context, vendor *domain.Vendor) error {
	return r.updateSQLC(ctx, vendor)
}

// GetByID retrieves a single vendor by primary key within the given tenant.
func (r *VendorRepository) GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Vendor, error) {
	return r.getByIDSQLC(ctx, id, tenantID)
}

// List returns a filtered, paginated set of vendors along with the total count.
// Results are sorted by display_name ASC.
func (r *VendorRepository) List(ctx context.Context, tenantID sharedDomain.ID, filter domain.VendorFilter, page, limit int) ([]*domain.Vendor, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	return r.listSQLC(ctx, tenantID, filter, page, limit)
}

// GetByKind returns all vendors of a given kind within the tenant (no pagination — used for autocomplete/seeds).
func (r *VendorRepository) GetByKind(ctx context.Context, kind domain.VendorKind, tenantID sharedDomain.ID) ([]*domain.Vendor, error) {
	return r.getByKindSQLC(ctx, kind, tenantID)
}
