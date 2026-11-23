package domain

import (
	"context"

	"maagi/internal/shared/domain"
)

// UnitRepository defines the interface for unit persistence operations
type UnitRepository interface {
	// Save creates or updates a unit
	Save(ctx context.Context, unit *Unit) error

	// FindByID retrieves a unit by its ID
	FindByID(ctx context.Context, id domain.ID) (*Unit, error)

	// FindByPropertyID retrieves all units for a property
	FindByPropertyID(ctx context.Context, propertyID domain.ID) ([]Unit, error)

	// FindByPropertyAndNumber retrieves a specific unit by property ID and unit number
	FindByPropertyAndNumber(ctx context.Context, propertyID domain.ID, unitNumber string) (*Unit, error)

	// FindAvailableByPropertyID retrieves all available units for a property
	FindAvailableByPropertyID(ctx context.Context, propertyID domain.ID) ([]Unit, error)

	// FindByStatus retrieves units by status for a property
	FindByStatus(ctx context.Context, propertyID domain.ID, status UnitStatus) ([]Unit, error)

	// FindByOwnerID retrieves all units owned by a specific owner (for condo model)
	FindByOwnerID(ctx context.Context, ownerID domain.ID) ([]Unit, error)

	// UpdateStatus updates the status of a unit
	UpdateStatus(ctx context.Context, unitID domain.ID, status UnitStatus, updatedBy domain.ID) error

	// Delete removes a unit
	Delete(ctx context.Context, id domain.ID) error

	// CountByPropertyID returns the number of units for a property
	CountByPropertyID(ctx context.Context, propertyID domain.ID) (int64, error)

	// CountAvailableByPropertyID returns the number of available units for a property
	CountAvailableByPropertyID(ctx context.Context, propertyID domain.ID) (int64, error)

	// CountByPropertyIDAndStatus returns the number of units with a specific status for a property
	CountByPropertyIDAndStatus(ctx context.Context, propertyID domain.ID, status UnitStatus) (int64, error)

	// ExistsByPropertyAndNumber checks if a unit with the given number exists for a property
	ExistsByPropertyAndNumber(ctx context.Context, propertyID domain.ID, unitNumber string) (bool, error)

	// Tenant-scoped counting methods for KPI dashboard

	// CountByTenantID returns the total number of units for a tenant across all properties
	CountByTenantID(ctx context.Context, tenantID domain.ID) (int64, error)

	// CountByTenantIDAndStatus returns the number of units with a specific status for a tenant
	CountByTenantIDAndStatus(ctx context.Context, tenantID domain.ID, status UnitStatus) (int64, error)

	// CountManagedByTenantID returns units only on managed properties (excludes terminated/inactive/sold)
	CountManagedByTenantID(ctx context.Context, tenantID domain.ID) (int64, error)

	// CountManagedByTenantIDAndStatus returns units with a specific status only on managed properties
	CountManagedByTenantIDAndStatus(ctx context.Context, tenantID domain.ID, status UnitStatus) (int64, error)

	// ListManagedByTenantIDAndStatusPaged returns a page of units (each enriched
	// with its property label) with a given status across a tenant's managed
	// properties, plus the total matching count (the portfolio drill-down).
	ListManagedByTenantIDAndStatusPaged(ctx context.Context, tenantID domain.ID, status UnitStatus, limit, offset int) ([]UnitWithProperty, int64, error)
}
