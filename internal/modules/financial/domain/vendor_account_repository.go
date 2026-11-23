package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// VendorAccountRepository defines the data-access contract for the VendorAccount aggregate.
// Every method takes an explicit tenantID — do not rely on RLS-from-context alone.
type VendorAccountRepository interface {
	// Create persists a new vendor account.
	Create(ctx context.Context, account *VendorAccount) error

	// Update saves changes to an existing vendor account.
	Update(ctx context.Context, account *VendorAccount) error

	// GetByID retrieves a single vendor account by primary key within the given tenant.
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*VendorAccount, error)

	// GetByVendorID retrieves the vendor account for a specific vendor within the tenant.
	// Returns a NotFoundError if no account exists yet for this vendor.
	GetByVendorID(ctx context.Context, vendorID, tenantID sharedDomain.ID) (*VendorAccount, error)

	// List returns a paginated page of vendor accounts together with the total count.
	List(ctx context.Context, tenantID sharedDomain.ID, page, limit int) ([]*VendorAccount, int64, error)

	// AgingReport returns outstanding payables bucketed by age as of asOf.
	// Phase 11 — Reporting.
	AgingReport(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time) (*VendorAgingReport, error)
}

// VendorAgingReport groups outstanding vendor payables into standard aging buckets.
type VendorAgingReport struct {
	Current    sharedDomain.Money   `json:"current"`     // <= 30 days
	Days31to60 sharedDomain.Money   `json:"days_31_60"`
	Days61to90 sharedDomain.Money   `json:"days_61_90"`
	Days90Plus sharedDomain.Money   `json:"days_90_plus"`
	Total      sharedDomain.Money   `json:"total"`
	ByVendor   []VendorAgingEntry   `json:"by_vendor"`
}

// VendorAgingEntry represents a single vendor's outstanding balance and oldest entry age.
type VendorAgingEntry struct {
	VendorID       sharedDomain.ID    `json:"vendor_id"`
	VendorName     string             `json:"vendor_name"`
	Balance        sharedDomain.Money `json:"balance"`
	OldestEntryAge int                `json:"oldest_entry_age_days"`
}
