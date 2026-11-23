package domain

import (
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// EngagementCreatedEvent is published when a new engagement is created.
type EngagementCreatedEvent struct {
	EngagementID   sharedDomain.ID `json:"engagement_id"`
	PropertyID     sharedDomain.ID `json:"property_id"`
	OwnerID        sharedDomain.ID `json:"owner_id"`
	TenantID       sharedDomain.ID `json:"tenant_id"`
	EngagementType string          `json:"engagement_type"`
	CreatedBy      sharedDomain.ID `json:"created_by"`
	CreatedAt      time.Time       `json:"created_at"`
}

func NewEngagementCreatedEvent(e *Engagement, userID sharedDomain.ID) EngagementCreatedEvent {
	return EngagementCreatedEvent{
		EngagementID:   e.ID,
		PropertyID:     e.PropertyID,
		OwnerID:        e.OwnerID,
		TenantID:       e.TenantID,
		EngagementType: e.EngagementType.String(),
		CreatedBy:      userID,
		CreatedAt:      time.Now().UTC(),
	}
}

func (e EngagementCreatedEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e EngagementCreatedEvent) GetEventType() string             { return "engagement.created" }
func (e EngagementCreatedEvent) GetAggregateID() sharedDomain.ID  { return e.EngagementID }
func (e EngagementCreatedEvent) GetAggregateType() string         { return "engagement" }
func (e EngagementCreatedEvent) GetOccurredAt() time.Time         { return e.CreatedAt }
func (e EngagementCreatedEvent) GetUserID() sharedDomain.ID       { return e.CreatedBy }
func (e EngagementCreatedEvent) GetTenantID() sharedDomain.ID     { return e.TenantID }
func (e EngagementCreatedEvent) GetPayload() interface{}          { return e }

// EngagementActivatedEvent is published when an engagement is activated.
type EngagementActivatedEvent struct {
	EngagementID   sharedDomain.ID `json:"engagement_id"`
	PropertyID     sharedDomain.ID `json:"property_id"`
	OwnerID        sharedDomain.ID `json:"owner_id"`
	TenantID       sharedDomain.ID `json:"tenant_id"`
	EngagementType string          `json:"engagement_type"`
	ActivatedBy    sharedDomain.ID `json:"activated_by"`
	ActivatedAt    time.Time       `json:"activated_at"`
}

func NewEngagementActivatedEvent(e *Engagement, userID sharedDomain.ID) EngagementActivatedEvent {
	return EngagementActivatedEvent{
		EngagementID:   e.ID,
		PropertyID:     e.PropertyID,
		OwnerID:        e.OwnerID,
		TenantID:       e.TenantID,
		EngagementType: e.EngagementType.String(),
		ActivatedBy:    userID,
		ActivatedAt:    time.Now().UTC(),
	}
}

func (e EngagementActivatedEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e EngagementActivatedEvent) GetEventType() string             { return "engagement.activated" }
func (e EngagementActivatedEvent) GetAggregateID() sharedDomain.ID  { return e.EngagementID }
func (e EngagementActivatedEvent) GetAggregateType() string         { return "engagement" }
func (e EngagementActivatedEvent) GetOccurredAt() time.Time         { return e.ActivatedAt }
func (e EngagementActivatedEvent) GetUserID() sharedDomain.ID       { return e.ActivatedBy }
func (e EngagementActivatedEvent) GetTenantID() sharedDomain.ID     { return e.TenantID }
func (e EngagementActivatedEvent) GetPayload() interface{}          { return e }

// EngagementPausedEvent is published when an engagement is paused.
type EngagementPausedEvent struct {
	EngagementID   sharedDomain.ID `json:"engagement_id"`
	PropertyID     sharedDomain.ID `json:"property_id"`
	TenantID       sharedDomain.ID `json:"tenant_id"`
	EngagementType string          `json:"engagement_type"`
	PausedBy       sharedDomain.ID `json:"paused_by"`
	PausedAt       time.Time       `json:"paused_at"`
}

func NewEngagementPausedEvent(e *Engagement, userID sharedDomain.ID) EngagementPausedEvent {
	return EngagementPausedEvent{
		EngagementID:   e.ID,
		PropertyID:     e.PropertyID,
		TenantID:       e.TenantID,
		EngagementType: e.EngagementType.String(),
		PausedBy:       userID,
		PausedAt:       time.Now().UTC(),
	}
}

func (e EngagementPausedEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e EngagementPausedEvent) GetEventType() string             { return "engagement.paused" }
func (e EngagementPausedEvent) GetAggregateID() sharedDomain.ID  { return e.EngagementID }
func (e EngagementPausedEvent) GetAggregateType() string         { return "engagement" }
func (e EngagementPausedEvent) GetOccurredAt() time.Time         { return e.PausedAt }
func (e EngagementPausedEvent) GetUserID() sharedDomain.ID       { return e.PausedBy }
func (e EngagementPausedEvent) GetTenantID() sharedDomain.ID     { return e.TenantID }
func (e EngagementPausedEvent) GetPayload() interface{}          { return e }

// EngagementClosedEvent is published when an engagement is closed.
type EngagementClosedEvent struct {
	EngagementID   sharedDomain.ID `json:"engagement_id"`
	PropertyID     sharedDomain.ID `json:"property_id"`
	OwnerID        sharedDomain.ID `json:"owner_id"`
	TenantID       sharedDomain.ID `json:"tenant_id"`
	EngagementType string          `json:"engagement_type"`
	ClosedBy       sharedDomain.ID `json:"closed_by"`
	ClosedAt       time.Time       `json:"closed_at"`
}

func NewEngagementClosedEvent(e *Engagement, userID sharedDomain.ID) EngagementClosedEvent {
	return EngagementClosedEvent{
		EngagementID:   e.ID,
		PropertyID:     e.PropertyID,
		OwnerID:        e.OwnerID,
		TenantID:       e.TenantID,
		EngagementType: e.EngagementType.String(),
		ClosedBy:       userID,
		ClosedAt:       time.Now().UTC(),
	}
}

func (e EngagementClosedEvent) GetEventID() sharedDomain.ID     { return sharedDomain.NewID() }
func (e EngagementClosedEvent) GetEventType() string             { return "engagement.closed" }
func (e EngagementClosedEvent) GetAggregateID() sharedDomain.ID  { return e.EngagementID }
func (e EngagementClosedEvent) GetAggregateType() string         { return "engagement" }
func (e EngagementClosedEvent) GetOccurredAt() time.Time         { return e.ClosedAt }
func (e EngagementClosedEvent) GetUserID() sharedDomain.ID       { return e.ClosedBy }
func (e EngagementClosedEvent) GetTenantID() sharedDomain.ID     { return e.TenantID }
func (e EngagementClosedEvent) GetPayload() interface{}          { return e }
