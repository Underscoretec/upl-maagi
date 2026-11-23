package interfaces

import (
	"context"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

// Simple repository interfaces for the application layer
type PropertyRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*propertyDomain.Property, error)
	FindByIDWithUnits(ctx context.Context, id domain.ID) (*propertyDomain.Property, error)
	FindByOwner(ctx context.Context, ownerID domain.ID, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error)
	FindByOwnerWithOptions(ctx context.Context, ownerID domain.ID, tenantID domain.ID, limit, offset int, includeUnits bool) ([]*propertyDomain.Property, int64, error)
	FindByTenant(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*propertyDomain.Property, int64, error)
	FindByTenantWithStatusFilter(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus, hasActiveEngagementType *string, hasAvailableUnit *bool) ([]*propertyDomain.Property, int64, error)
	FindByTenantWithStatusFilterAndOptions(ctx context.Context, tenantID domain.ID, limit, offset int, statusFilter *propertyDomain.PropertyStatus, includeUnits bool, hasActiveEngagementType *string, hasAvailableUnit *bool) ([]*propertyDomain.Property, int64, error)
	Create(ctx context.Context, property *propertyDomain.Property) error
	Update(ctx context.Context, property *propertyDomain.Property) error
	Delete(ctx context.Context, id domain.ID) error
	SearchProperties(ctx context.Context, criteria propertyDomain.PropertySearchCriteria) ([]*propertyDomain.Property, int64, error)
	CountByOwner(ctx context.Context, ownerID domain.ID, tenantID domain.ID) (int64, error)

	// Property Code operations
	FindByPropertyCode(ctx context.Context, propertyCode string) (*propertyDomain.Property, error)
	PropertyCodeExists(ctx context.Context, propertyCode string) (bool, error)
}

type SalesListingRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*propertyDomain.SalesListing, error)
	FindByProperty(ctx context.Context, propertyID domain.ID) ([]*propertyDomain.SalesListing, error)
	FindActive(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*propertyDomain.SalesListing, int64, error)
	Create(ctx context.Context, listing *propertyDomain.SalesListing) error
	Update(ctx context.Context, listing *propertyDomain.SalesListing) error
	Delete(ctx context.Context, id domain.ID) error
	SearchListings(ctx context.Context, criteria propertyDomain.ListingSearchCriteria) ([]*propertyDomain.SalesListing, int64, error)
}

type RentalListingRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*propertyDomain.RentalListing, error)
	FindByProperty(ctx context.Context, propertyID domain.ID) ([]*propertyDomain.RentalListing, error)
	FindActive(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*propertyDomain.RentalListing, int64, error)
	Create(ctx context.Context, listing *propertyDomain.RentalListing) error
	Update(ctx context.Context, listing *propertyDomain.RentalListing) error
	Delete(ctx context.Context, id domain.ID) error
	SearchListings(ctx context.Context, criteria propertyDomain.ListingSearchCriteria) ([]*propertyDomain.RentalListing, int64, error)
}

type PropertyViewingRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*propertyDomain.PropertyViewing, error)
	FindByListing(ctx context.Context, listingID domain.ID) ([]*propertyDomain.PropertyViewing, error)
	FindByViewer(ctx context.Context, viewerID domain.ID, tenantID domain.ID) ([]*propertyDomain.PropertyViewing, error)
	Create(ctx context.Context, viewing *propertyDomain.PropertyViewing) error
	Update(ctx context.Context, viewing *propertyDomain.PropertyViewing) error
	Delete(ctx context.Context, id domain.ID) error
	FindConflicts(ctx context.Context, listingID domain.ID, startTime, endTime string) ([]*propertyDomain.PropertyViewing, error)
}

type MaintenanceRequestRepository interface {
	FindByID(ctx context.Context, id domain.ID) (*propertyDomain.MaintenanceRequest, error)
	FindByProperty(ctx context.Context, propertyID domain.ID) ([]*propertyDomain.MaintenanceRequest, error)
	FindByRequestor(ctx context.Context, requestorID domain.ID, tenantID domain.ID) ([]*propertyDomain.MaintenanceRequest, error)
	Create(ctx context.Context, request *propertyDomain.MaintenanceRequest) error
	Update(ctx context.Context, request *propertyDomain.MaintenanceRequest) error
	Delete(ctx context.Context, id domain.ID) error
	FindByStatus(ctx context.Context, status propertyDomain.MaintenanceStatus, tenantID domain.ID, limit, offset int) ([]*propertyDomain.MaintenanceRequest, int64, error)
}