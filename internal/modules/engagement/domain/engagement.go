package domain

import (
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// Engagement is the aggregate root representing the formal relationship between
// an agency, a property, and a specific service type (rental, sales, tax).
type Engagement struct {
	sharedDomain.AggregateRoot

	PropertyID     sharedDomain.ID  `json:"property_id"`
	OwnerID        sharedDomain.ID  `json:"owner_id"`
	EngagementType EngagementType   `json:"engagement_type"`
	Status         EngagementStatus `json:"status"`
	StartDate      *time.Time       `json:"start_date,omitempty"`
	EndDate        *time.Time       `json:"end_date,omitempty"`
	CommissionRate *float64         `json:"commission_rate,omitempty"`
	// CommissionType is the commission basis: "percent" (of rent, uses
	// CommissionRate) or "fixed" (a per-period amount in CommissionAmount).
	// Defaults to "percent" for back-compat with rows that predate this field.
	CommissionType   string               `json:"commission_type,omitempty"`
	CommissionAmount *float64             `json:"commission_amount,omitempty"` // fixed per-period amount (tenant currency)
	Metadata         sharedDomain.JSONMap `json:"metadata,omitempty"`
	Notes            string               `json:"notes,omitempty"`

	// Transient fields populated by JOINs (not persisted)
	PropertyTitle        string `json:"-"`
	PropertyNeighborhood string `json:"-"`
	PropertyDistrict     string `json:"-"`
	PropertyCity         string `json:"-"`
	OwnerName            string `json:"-"`
}

// TableName returns the GORM table name.
func (Engagement) TableName() string {
	return "engagement.engagements"
}

// NewEngagement creates a new engagement in draft status.
func NewEngagement(
	propertyID, ownerID sharedDomain.ID,
	engType EngagementType,
	tenantID, createdBy sharedDomain.ID,
) (*Engagement, error) {
	if propertyID.IsEmpty() {
		return nil, fmt.Errorf("property ID is required")
	}
	if ownerID.IsEmpty() {
		return nil, fmt.Errorf("owner ID is required")
	}
	if !engType.IsValid() {
		return nil, fmt.Errorf("invalid engagement type: %s", engType)
	}
	if tenantID.IsEmpty() {
		return nil, fmt.Errorf("tenant ID is required")
	}
	if createdBy.IsEmpty() {
		return nil, fmt.Errorf("created by user ID is required")
	}

	e := &Engagement{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		PropertyID:     propertyID,
		OwnerID:        ownerID,
		EngagementType: engType,
		Status:         EngagementStatusDraft,
	}

	e.AddEvent(NewEngagementCreatedEvent(e, createdBy))
	return e, nil
}

// Activate transitions the engagement from draft/paused to active.
func (e *Engagement) Activate(userID sharedDomain.ID) error {
	if !e.Status.CanTransitionTo(EngagementStatusActive) {
		return fmt.Errorf("cannot activate engagement with status %s", e.Status)
	}
	e.Status = EngagementStatusActive
	e.UpdatedBy = userID
	e.UpdatedAt = time.Now().UTC()
	e.IncrementVersion()

	e.AddEvent(NewEngagementActivatedEvent(e, userID))
	return nil
}

// Pause transitions the engagement from active to paused.
func (e *Engagement) Pause(userID sharedDomain.ID) error {
	if !e.Status.CanTransitionTo(EngagementStatusPaused) {
		return fmt.Errorf("cannot pause engagement with status %s", e.Status)
	}
	e.Status = EngagementStatusPaused
	e.UpdatedBy = userID
	e.UpdatedAt = time.Now().UTC()
	e.IncrementVersion()

	e.AddEvent(NewEngagementPausedEvent(e, userID))
	return nil
}

// Close transitions the engagement to closed (terminal state).
func (e *Engagement) Close(userID sharedDomain.ID) error {
	if !e.Status.CanTransitionTo(EngagementStatusClosed) {
		return fmt.Errorf("cannot close engagement with status %s", e.Status)
	}
	e.Status = EngagementStatusClosed
	e.UpdatedBy = userID
	e.UpdatedAt = time.Now().UTC()
	e.IncrementVersion()

	e.AddEvent(NewEngagementClosedEvent(e, userID))
	return nil
}

// IsActive returns true if the engagement is currently active.
func (e *Engagement) IsActive() bool {
	return e.Status == EngagementStatusActive
}
