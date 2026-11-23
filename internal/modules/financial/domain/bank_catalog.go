package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// BankCatalogEntry is a global (non-tenant-scoped) read-only reference record
// describing a bank.  It lives in the financial.bank_catalog table which has no
// tenant_id column and no Row-Level Security policy — it is intentionally
// accessible to all authenticated users for lookup purposes.
type BankCatalogEntry struct {
	ID        sharedDomain.ID `json:"id"`
	Country   string          `json:"country"`
	ShortName string          `json:"short_name"`
	FullName  string          `json:"full_name"`
	SwiftCode *string         `json:"swift_code,omitempty"`
	Active    bool            `json:"active"`
	CreatedAt time.Time       `json:"created_at"`
}

// TableName returns the fully-qualified GORM table name.
func (BankCatalogEntry) TableName() string { return "financial.bank_catalog" }

// BankCatalogRepository defines the persistence interface for BankCatalogEntry.
// Implementations MUST NOT use database.GetDB(ctx, db) (which redirects to the
// RLS-scoped per-request transaction) because this table has no RLS policy.
// Use r.db.WithContext(ctx) directly instead.
type BankCatalogRepository interface {
	// ListByCountry returns all active banks for the given ISO-3166-1 alpha-2 country code,
	// ordered alphabetically by short_name.
	ListByCountry(ctx context.Context, country string) ([]*BankCatalogEntry, error)

	// Search returns active banks whose short_name or full_name contain the query string
	// (case-insensitive), scoped to the given country.  Pass an empty country to search
	// across all countries.
	Search(ctx context.Context, query string, country string) ([]*BankCatalogEntry, error)

	// Create persists a new BankCatalogEntry.  Used only by system administrators.
	Create(ctx context.Context, entry *BankCatalogEntry) error
}
