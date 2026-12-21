package domain

import (
	"context"

	sharedDomain "maagi/internal/shared/domain"
)

// EngagementStatistics holds aggregated engagement counts computed via SQL.
type EngagementStatistics struct {
	Total           int64                                         `json:"total"`
	ByStatus        map[EngagementStatus]int64                    `json:"by_status"`
	ByType          map[EngagementType]int64                      `json:"by_type"`
	ByTypeAndStatus map[EngagementType]map[EngagementStatus]int64 `json:"by_type_and_status"`
	ExpiringSoon    int64                                         `json:"expiring_soon"`
	// PropertiesWithoutActiveRental counts properties with engagements but no
	// active rental engagement.
	PropertiesWithoutActiveRental int64 `json:"properties_without_active_rental"`
	DraftsCount                   int64 `json:"drafts_count"`
}

// EngagementRepository defines the interface for engagement data operations.
type EngagementRepository interface {
	Create(ctx context.Context, engagement *Engagement) error
	Update(ctx context.Context, engagement *Engagement) error
	FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*Engagement, error)
	FindByPropertyID(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*Engagement, error)
	FindByPropertyAndType(ctx context.Context, propertyID sharedDomain.ID, engType EngagementType, tenantID sharedDomain.ID) (*Engagement, error)
	FindActiveByPropertyAndType(ctx context.Context, propertyID sharedDomain.ID, engType EngagementType, tenantID sharedDomain.ID) (*Engagement, error)
	FindByOwnerID(ctx context.Context, ownerID, tenantID sharedDomain.ID) ([]*Engagement, error)
	List(ctx context.Context, tenantID sharedDomain.ID, filters *EngagementListFilters, offset, limit int) ([]*Engagement, int64, error)
	GetStatistics(ctx context.Context, tenantID sharedDomain.ID) (*EngagementStatistics, error)
	LookupPropertyOwner(ctx context.Context, propertyID, tenantID sharedDomain.ID) (sharedDomain.ID, error)
}

// DueEngagement is a scheduled engagement whose start date has come.
type DueEngagement struct {
	ID       sharedDomain.ID
	TenantID sharedDomain.ID
}

// EngagementListFilters contains optional filters for engagement listing.
type EngagementListFilters struct {
	EngagementType *EngagementType   `json:"engagement_type,omitempty"`
	Status         *EngagementStatus `json:"status,omitempty"`
	PropertyID     *sharedDomain.ID  `json:"property_id,omitempty"`
	OwnerID        *sharedDomain.ID  `json:"owner_id,omitempty"`
	// Search matches the property title, the owner's name or the engagement reference.
	Search string `json:"q,omitempty"`
	// ExpiringSoon keeps active engagements ending within ExpiringSoonDays.
	ExpiringSoon bool `json:"expiring,omitempty"`
	// WithoutActiveRental keeps properties with no active rental engagement
	// (by-property view only).
	WithoutActiveRental bool `json:"without_active_rental,omitempty"`
}

// PropertyListTotals counts the by-property view's matches: the properties and,
// within them, the engagements matching the filters.
type PropertyListTotals struct {
	Properties  int64
	Engagements int64
}

// ExpiringSoonDays is the window of the "expiring soon" figure and filter.
const ExpiringSoonDays = 30

// PropertyEngagements is a property with all its engagements, for the
// by-property view. LeaseOverrides counts the property's current leases that
// have their own commission rate (a lease rate wins over the engagement's).
type PropertyEngagements struct {
	PropertyID           sharedDomain.ID
	PropertyTitle        string
	PropertyNeighborhood string
	PropertyDistrict     string
	PropertyCity         string
	OwnerID              sharedDomain.ID
	OwnerName            string
	OwnerSalutation      string
	LeaseOverrides       int
	Engagements          []*Engagement
}
