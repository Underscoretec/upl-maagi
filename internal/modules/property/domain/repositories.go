package domain

import (
	"context"

	"maagi/internal/shared/domain"
)

// PropertyRepository defines the interface for property data access
type PropertyRepository interface {
	// Basic CRUD operations
	Save(ctx context.Context, property *Property) error
	FindByID(ctx context.Context, id domain.ID) (*Property, error)
	Delete(ctx context.Context, id domain.ID) error
	
	// Query operations
	FindByOwner(ctx context.Context, ownerID domain.ID, tenantID domain.ID, limit, offset int) ([]*Property, int64, error)
	FindByTenant(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*Property, int64, error)
	FindByStatus(ctx context.Context, status PropertyStatus, tenantID domain.ID, limit, offset int) ([]*Property, int64, error)
	FindByType(ctx context.Context, propertyType PropertyType, tenantID domain.ID, limit, offset int) ([]*Property, int64, error)
	
	// Search operations
	SearchProperties(ctx context.Context, criteria PropertySearchCriteria) ([]*Property, int64, error)
	FindNearby(ctx context.Context, latitude, longitude float64, radiusKm int, tenantID domain.ID, limit, offset int) ([]*Property, int64, error)
	
	// Property with relationships
	FindByIDWithDetails(ctx context.Context, id domain.ID) (*Property, error)
	FindByIDWithImages(ctx context.Context, id domain.ID) (*Property, error)
	FindByIDWithDocuments(ctx context.Context, id domain.ID) (*Property, error)
	
	// Property Code operations
	FindByPropertyCode(ctx context.Context, propertyCode string) (*Property, error)
	PropertyCodeExists(ctx context.Context, propertyCode string) (bool, error)
	FindByTenantPrefix(ctx context.Context, tenantPrefix string, tenantID domain.ID, limit, offset int) ([]*Property, int64, error)
	GenerateUniquePropertyCode(ctx context.Context, tenantID, propertyID domain.ID) (string, error)
	ReservePropertyCode(ctx context.Context, propertyCode string, propertyID domain.ID) error
	
	// Statistics
	CountByOwner(ctx context.Context, ownerID domain.ID, tenantID domain.ID) (int64, error)
	CountByStatus(ctx context.Context, status PropertyStatus, tenantID domain.ID) (int64, error)
	GetPropertyValueStats(ctx context.Context, tenantID domain.ID) (PropertyValueStats, error)
	GetPropertyCodeStats(ctx context.Context, tenantID domain.ID) (PropertyCodeStats, error)
}

// SalesListingRepository defines the interface for sales listing data access
type SalesListingRepository interface {
	// Basic CRUD operations
	Save(ctx context.Context, listing *SalesListing) error
	FindByID(ctx context.Context, id domain.ID) (*SalesListing, error)
	Delete(ctx context.Context, id domain.ID) error
	
	// Query operations
	FindByProperty(ctx context.Context, propertyID domain.ID) ([]*SalesListing, error)
	FindByStatus(ctx context.Context, status ListingStatus, tenantID domain.ID, limit, offset int) ([]*SalesListing, int64, error)
	FindActive(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*SalesListing, int64, error)
	FindExpiring(ctx context.Context, days int, tenantID domain.ID) ([]*SalesListing, error)
	
	// Search operations
	SearchListings(ctx context.Context, criteria ListingSearchCriteria) ([]*SalesListing, int64, error)
	FindByPriceRange(ctx context.Context, minPrice, maxPrice domain.Money, tenantID domain.ID, limit, offset int) ([]*SalesListing, int64, error)
	
	// Listing with relationships
	FindByIDWithProperty(ctx context.Context, id domain.ID) (*SalesListing, error)
	FindByIDWithOffers(ctx context.Context, id domain.ID) (*SalesListing, error)
	
	// Statistics
	GetListingStats(ctx context.Context, tenantID domain.ID) (SalesListingStats, error)
	CountByAgent(ctx context.Context, agentID domain.ID, tenantID domain.ID) (int64, error)
}

// RentalListingRepository defines the interface for rental listing data access
type RentalListingRepository interface {
	// Basic CRUD operations
	Save(ctx context.Context, listing *RentalListing) error
	FindByID(ctx context.Context, id domain.ID) (*RentalListing, error)
	Delete(ctx context.Context, id domain.ID) error
	
	// Query operations
	FindByProperty(ctx context.Context, propertyID domain.ID) ([]*RentalListing, error)
	FindByStatus(ctx context.Context, status ListingStatus, tenantID domain.ID, limit, offset int) ([]*RentalListing, int64, error)
	FindActive(ctx context.Context, tenantID domain.ID, limit, offset int) ([]*RentalListing, int64, error)
	FindExpiring(ctx context.Context, days int, tenantID domain.ID) ([]*RentalListing, error)
	
	// Search operations
	SearchListings(ctx context.Context, criteria ListingSearchCriteria) ([]*RentalListing, int64, error)
	FindByRentRange(ctx context.Context, minRent, maxRent domain.Money, tenantID domain.ID, limit, offset int) ([]*RentalListing, int64, error)
	
	// Listing with relationships
	FindByIDWithProperty(ctx context.Context, id domain.ID) (*RentalListing, error)
	FindByIDWithApplications(ctx context.Context, id domain.ID) (*RentalListing, error)
	
	// Statistics
	GetListingStats(ctx context.Context, tenantID domain.ID) (RentalListingStats, error)
	CountByAgent(ctx context.Context, agentID domain.ID, tenantID domain.ID) (int64, error)
}

// PropertyViewingRepository defines the interface for property viewing data access
type PropertyViewingRepository interface {
	// Basic CRUD operations
	Save(ctx context.Context, viewing *PropertyViewing) error
	FindByID(ctx context.Context, id domain.ID) (*PropertyViewing, error)
	Delete(ctx context.Context, id domain.ID) error
	
	// Query operations
	FindByListing(ctx context.Context, listingID domain.ID) ([]*PropertyViewing, error)
	FindByViewer(ctx context.Context, viewerID domain.ID, tenantID domain.ID) ([]*PropertyViewing, error)
	FindByDate(ctx context.Context, date string, tenantID domain.ID) ([]*PropertyViewing, error)
	FindByStatus(ctx context.Context, status ViewingStatus, tenantID domain.ID, limit, offset int) ([]*PropertyViewing, int64, error)
	
	// Scheduling
	FindConflicts(ctx context.Context, listingID domain.ID, startTime, endTime string) ([]*PropertyViewing, error)
	FindUpcoming(ctx context.Context, tenantID domain.ID, days int) ([]*PropertyViewing, error)
	
	// Statistics
	CountByProperty(ctx context.Context, propertyID domain.ID) (int64, error)
	GetViewingStats(ctx context.Context, tenantID domain.ID) (ViewingStats, error)
}

// MaintenanceRequestRepository defines the interface for maintenance request data access
type MaintenanceRequestRepository interface {
	// Basic CRUD operations
	Save(ctx context.Context, request *MaintenanceRequest) error
	FindByID(ctx context.Context, id domain.ID) (*MaintenanceRequest, error)
	Delete(ctx context.Context, id domain.ID) error
	
	// Query operations
	FindByProperty(ctx context.Context, propertyID domain.ID) ([]*MaintenanceRequest, error)
	FindByRequestor(ctx context.Context, requestorID domain.ID, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindByStatus(ctx context.Context, status MaintenanceStatus, tenantID domain.ID, limit, offset int) ([]*MaintenanceRequest, int64, error)
	FindByPriority(ctx context.Context, priority MaintenancePriority, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindByCategory(ctx context.Context, category MaintenanceCategory, tenantID domain.ID) ([]*MaintenanceRequest, error)
	
	// Assignment and scheduling
	FindUnassigned(ctx context.Context, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindByAssignee(ctx context.Context, assigneeID domain.ID, tenantID domain.ID) ([]*MaintenanceRequest, error)
	FindOverdue(ctx context.Context, tenantID domain.ID) ([]*MaintenanceRequest, error)
	
	// Statistics
	CountByProperty(ctx context.Context, propertyID domain.ID) (int64, error)
	CountByStatus(ctx context.Context, status MaintenanceStatus, tenantID domain.ID) (int64, error)
	GetMaintenanceStats(ctx context.Context, tenantID domain.ID) (MaintenanceStats, error)
}

// Search Criteria structs
type PropertySearchCriteria struct {
	TenantID         domain.ID         `json:"tenant_id"`
	PropertyType     *PropertyType     `json:"property_type,omitempty"`
	Status           *PropertyStatus   `json:"status,omitempty"`
	MinPrice         *domain.Money     `json:"min_price,omitempty"`
	MaxPrice         *domain.Money     `json:"max_price,omitempty"`
	MinBedrooms      *int              `json:"min_bedrooms,omitempty"`
	MaxBedrooms      *int              `json:"max_bedrooms,omitempty"`
	MinBathrooms     *int              `json:"min_bathrooms,omitempty"`
	MaxBathrooms     *int              `json:"max_bathrooms,omitempty"`
	MinArea          *float64          `json:"min_area,omitempty"`
	MaxArea          *float64          `json:"max_area,omitempty"`
	City             *string           `json:"city,omitempty"`
	Neighborhood     *string           `json:"neighborhood,omitempty"`
	Features         []string          `json:"features,omitempty"`
	Keywords         *string           `json:"keywords,omitempty"`
	OwnerID          *domain.ID        `json:"owner_id,omitempty"`
	Limit            int               `json:"limit"`
	Offset           int               `json:"offset"`
	SortBy           string            `json:"sort_by"` // price, area, created_at, etc.
	SortOrder        string            `json:"sort_order"` // asc, desc

	// Set by GET /properties (not part of the POST /properties/search body).
	// HasActiveEngagementType keeps properties with an active engagement of this
	// type; HasAvailableUnit those with at least one available unit; IncludeUnits
	// loads each property's units.
	HasActiveEngagementType *string `json:"-"`
	HasAvailableUnit        *bool   `json:"-"`
	IncludeUnits            bool    `json:"-"`
}

type ListingSearchCriteria struct {
	TenantID      domain.ID       `json:"tenant_id"`
	PropertyType  *PropertyType   `json:"property_type,omitempty"`
	Status        *ListingStatus  `json:"status,omitempty"`
	MinPrice      *domain.Money   `json:"min_price,omitempty"`
	MaxPrice      *domain.Money   `json:"max_price,omitempty"`
	MinBedrooms   *int            `json:"min_bedrooms,omitempty"`
	MaxBedrooms   *int            `json:"max_bedrooms,omitempty"`
	MinBathrooms  *int            `json:"min_bathrooms,omitempty"`
	MaxBathrooms  *int            `json:"max_bathrooms,omitempty"`
	MinArea       *float64        `json:"min_area,omitempty"`
	MaxArea       *float64        `json:"max_area,omitempty"`
	City          *string         `json:"city,omitempty"`
	Neighborhood  *string         `json:"neighborhood,omitempty"`
	Features      []string        `json:"features,omitempty"`
	Keywords      *string         `json:"keywords,omitempty"`
	AgentID       *domain.ID      `json:"agent_id,omitempty"`
	Limit         int             `json:"limit"`
	Offset        int             `json:"offset"`
	SortBy        string          `json:"sort_by"`
	SortOrder     string          `json:"sort_order"`
}

// Statistics structs
type PropertyValueStats struct {
	TotalProperties   int64         `json:"total_properties"`
	AverageValue      domain.Money  `json:"average_value"`
	MinValue          domain.Money  `json:"min_value"`
	MaxValue          domain.Money  `json:"max_value"`
	TotalValue        domain.Money  `json:"total_value"`
	ByType           map[PropertyType]PropertyTypeStats `json:"by_type"`
	ByStatus         map[PropertyStatus]int64 `json:"by_status"`
}

type PropertyTypeStats struct {
	Count        int64        `json:"count"`
	AverageValue domain.Money `json:"average_value"`
	TotalValue   domain.Money `json:"total_value"`
}

type SalesListingStats struct {
	TotalListings     int64                    `json:"total_listings"`
	ActiveListings    int64                    `json:"active_listings"`
	AveragePrice      domain.Money             `json:"average_price"`
	TotalViews        int64                    `json:"total_views"`
	TotalInquiries    int64                    `json:"total_inquiries"`
	TotalOffers       int64                    `json:"total_offers"`
	ByStatus          map[ListingStatus]int64  `json:"by_status"`
	ByPropertyType    map[PropertyType]int64   `json:"by_property_type"`
}

type RentalListingStats struct {
	TotalListings     int64                    `json:"total_listings"`
	ActiveListings    int64                    `json:"active_listings"`
	AverageRent       domain.Money             `json:"average_rent"`
	TotalViews        int64                    `json:"total_views"`
	TotalInquiries    int64                    `json:"total_inquiries"`
	TotalApplications int64                    `json:"total_applications"`
	ByStatus          map[ListingStatus]int64  `json:"by_status"`
	ByPropertyType    map[PropertyType]int64   `json:"by_property_type"`
}

type ViewingStats struct {
	TotalViewings     int64                   `json:"total_viewings"`
	CompletedViewings int64                   `json:"completed_viewings"`
	CancelledViewings int64                   `json:"cancelled_viewings"`
	NoShowViewings    int64                   `json:"no_show_viewings"`
	AverageRating     float64                 `json:"average_rating"`
	ByStatus          map[ViewingStatus]int64 `json:"by_status"`
	ByType            map[ViewingType]int64   `json:"by_type"`
}

type MaintenanceStats struct {
	TotalRequests     int64                           `json:"total_requests"`
	PendingRequests   int64                           `json:"pending_requests"`
	CompletedRequests int64                           `json:"completed_requests"`
	AverageCost       domain.Money                    `json:"average_cost"`
	TotalCost         domain.Money                    `json:"total_cost"`
	ByStatus          map[MaintenanceStatus]int64     `json:"by_status"`
	ByPriority        map[MaintenancePriority]int64   `json:"by_priority"`
	ByCategory        map[MaintenanceCategory]int64   `json:"by_category"`
}

type PropertyCodeStats struct {
	TotalCodes          int64            `json:"total_codes"`
	CodesByVersion      map[int]int64    `json:"codes_by_version"`
	UniqueTenantPrefix  int64            `json:"unique_tenant_prefixes"`
	AverageCodeLength   float64          `json:"average_code_length"`
	CollisionRate       float64          `json:"collision_rate"`
	ValidationAttempts  int64            `json:"validation_attempts"`
	SuccessfulLookups   int64            `json:"successful_lookups"`
	FailedLookups       int64            `json:"failed_lookups"`
	FirstCodeGenerated  *string          `json:"first_code_generated,omitempty"`
	LastCodeGenerated   *string          `json:"last_code_generated,omitempty"`
}