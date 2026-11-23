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
	DraftsCount     int64                                         `json:"drafts_count"`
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

// EngagementListFilters contains optional filters for engagement listing.
type EngagementListFilters struct {
	EngagementType *EngagementType  `json:"engagement_type,omitempty"`
	Status         *EngagementStatus `json:"status,omitempty"`
	PropertyID     *sharedDomain.ID  `json:"property_id,omitempty"`
	OwnerID        *sharedDomain.ID  `json:"owner_id,omitempty"`
}
