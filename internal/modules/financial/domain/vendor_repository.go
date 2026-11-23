package domain

import (
	"context"

	sharedDomain "maagi/internal/shared/domain"
)

// VendorFilter provides query filtering parameters for listing vendors.
type VendorFilter struct {
	Kind   *VendorKind
	Status *VendorStatus
	Search string // free-text match on display_name, legal_name, email
}

// VendorRepository defines the data-access contract for the Vendor aggregate.
// Every method takes an explicit tenantID — do not rely on RLS-from-context alone.
type VendorRepository interface {
	// Create persists a new vendor.
	Create(ctx context.Context, vendor *Vendor) error

	// Update saves changes to an existing vendor.
	Update(ctx context.Context, vendor *Vendor) error

	// GetByID retrieves a single vendor by primary key within the given tenant.
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*Vendor, error)

	// List returns a filtered, paginated page of vendors together with the total count.
	List(ctx context.Context, tenantID sharedDomain.ID, filter VendorFilter, page, limit int) ([]*Vendor, int64, error)

	// GetByKind returns all vendors of a given kind within the tenant.
	GetByKind(ctx context.Context, kind VendorKind, tenantID sharedDomain.ID) ([]*Vendor, error)
}
