package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
)

// BankCatalogRepository implements domain.BankCatalogRepository entirely on
// sqlc/pgx — Phase B (GORM-exit), following the disbursement pilot template.
//
// IMPORTANT: This table has no RLS policy (global catalog with no tenant_id).
// Every method runs through database.RunInSystemTx (SET LOCAL ROLE only, no
// tenant GUC) — NOT RunInTenantTx. The read bodies live in
// bank_catalog_sqlc_reader.go; the write body (Create) lives in
// bank_catalog_sqlc_writer.go. There is no GORM anywhere in this repository.
type BankCatalogRepository struct {
	pilotPool *pgxpool.Pool
}

// NewBankCatalogRepository creates a new BankCatalogRepository bound to the
// sqlc pilot pgx pool. pool must be non-nil in production (see
// cmd/api/bootstrap/modules/financial.go); tests may pass a real
// testcontainer-backed pool.
func NewBankCatalogRepository(pool *pgxpool.Pool) domain.BankCatalogRepository {
	return &BankCatalogRepository{pilotPool: pool}
}

// ListByCountry returns all active banks for the given ISO 3166-1 alpha-2 country
// code, ordered alphabetically by short_name.
func (r *BankCatalogRepository) ListByCountry(ctx context.Context, country string) ([]*domain.BankCatalogEntry, error) {
	return r.listByCountrySQLC(ctx, country)
}

// Search returns active banks whose short_name or full_name contain the query
// string (case-insensitive).  When country is non-empty the result is also
// filtered to that country.
func (r *BankCatalogRepository) Search(ctx context.Context, query string, country string) ([]*domain.BankCatalogEntry, error) {
	return r.searchSQLC(ctx, query, country)
}

// Create persists a new BankCatalogEntry.  Intended for system-admin use only.
func (r *BankCatalogRepository) Create(ctx context.Context, entry *domain.BankCatalogEntry) error {
	return r.createSQLC(ctx, entry)
}
