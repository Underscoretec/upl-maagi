package domain

import (
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// PartyEventType represents the type of party change event
type PartyEventType string

const (
	PartyEventAdded        PartyEventType = "party_added"
	PartyEventRemoved      PartyEventType = "party_removed"
	PartyEventRoleChanged  PartyEventType = "role_changed"
	PartyEventShareChanged PartyEventType = "share_changed"
	PartyEventSigned       PartyEventType = "signed"
)

// IsValid checks if the party event type is valid
func (t PartyEventType) IsValid() bool {
	switch t {
	case PartyEventAdded, PartyEventRemoved, PartyEventRoleChanged,
		PartyEventShareChanged, PartyEventSigned:
		return true
	default:
		return false
	}
}

// LeasePartyHistoryEvent represents a recorded change in lease party configuration
type LeasePartyHistoryEvent struct {
	ID           domain.ID  `json:"id"`
	TenantID     domain.ID  `json:"tenant_id"`
	LeaseID      domain.ID  `json:"lease_id"`
	LeasePartyID *domain.ID `json:"lease_party_id,omitempty"`
	RenterID     domain.ID  `json:"renter_id"`

	// Event details
	EventType     PartyEventType `json:"event_type"`
	PreviousRole  *string        `json:"previous_role,omitempty"`
	NewRole       *string        `json:"new_role,omitempty"`
	PreviousShare *int           `json:"previous_share,omitempty"`
	NewShare      *int           `json:"new_share,omitempty"`
	Reason        string         `json:"reason,omitempty"`

	// Audit
	PerformedBy domain.ID      `json:"performed_by"`
	PerformedAt time.Time      `json:"performed_at"`
	Metadata    domain.JSONMap `json:"metadata,omitempty"`
}

// TableName returns the GORM table name
func (LeasePartyHistoryEvent) TableName() string {
	return "rental.lease_party_events"
}

// NewPartyAddedEvent creates a new party added event
func NewPartyAddedEvent(
	tenantID, leaseID, leasePartyID, renterID, performedBy domain.ID,
	role string,
) *LeasePartyHistoryEvent {
	return &LeasePartyHistoryEvent{
		ID:           domain.NewID(),
		TenantID:     tenantID,
		LeaseID:      leaseID,
		LeasePartyID: &leasePartyID,
		RenterID:     renterID,
		EventType:    PartyEventAdded,
		NewRole:      &role,
		PerformedBy:  performedBy,
		PerformedAt:  time.Now(),
	}
}

// NewPartyRemovedEvent creates a new party removed event
func NewPartyRemovedEvent(
	tenantID, leaseID, leasePartyID, renterID, performedBy domain.ID,
	role, reason string,
) *LeasePartyHistoryEvent {
	return &LeasePartyHistoryEvent{
		ID:           domain.NewID(),
		TenantID:     tenantID,
		LeaseID:      leaseID,
		LeasePartyID: &leasePartyID,
		RenterID:     renterID,
		EventType:    PartyEventRemoved,
		PreviousRole: &role,
		Reason:       reason,
		PerformedBy:  performedBy,
		PerformedAt:  time.Now(),
	}
}

// NewPartyRoleChangedEvent creates a new role changed event
func NewPartyRoleChangedEvent(
	tenantID, leaseID, leasePartyID, renterID, performedBy domain.ID,
	previousRole, newRole string,
) *LeasePartyHistoryEvent {
	return &LeasePartyHistoryEvent{
		ID:           domain.NewID(),
		TenantID:     tenantID,
		LeaseID:      leaseID,
		LeasePartyID: &leasePartyID,
		RenterID:     renterID,
		EventType:    PartyEventRoleChanged,
		PreviousRole: &previousRole,
		NewRole:      &newRole,
		PerformedBy:  performedBy,
		PerformedAt:  time.Now(),
	}
}

// NewPartyShareChangedEvent creates a new share changed event
func NewPartyShareChangedEvent(
	tenantID, leaseID, leasePartyID, renterID, performedBy domain.ID,
	previousShare, newShare int,
) *LeasePartyHistoryEvent {
	return &LeasePartyHistoryEvent{
		ID:            domain.NewID(),
		TenantID:      tenantID,
		LeaseID:       leaseID,
		LeasePartyID:  &leasePartyID,
		RenterID:      renterID,
		EventType:     PartyEventShareChanged,
		PreviousShare: &previousShare,
		NewShare:      &newShare,
		PerformedBy:   performedBy,
		PerformedAt:   time.Now(),
	}
}

// NewPartySignedEvent creates a new party signed event
func NewPartySignedEvent(
	tenantID, leaseID, leasePartyID, renterID, performedBy domain.ID,
) *LeasePartyHistoryEvent {
	return &LeasePartyHistoryEvent{
		ID:           domain.NewID(),
		TenantID:     tenantID,
		LeaseID:      leaseID,
		LeasePartyID: &leasePartyID,
		RenterID:     renterID,
		EventType:    PartyEventSigned,
		PerformedBy:  performedBy,
		PerformedAt:  time.Now(),
	}
}

// Validate validates the party history event
func (e *LeasePartyHistoryEvent) Validate() error {
	if e.LeaseID.IsEmpty() {
		return fmt.Errorf("lease_id is required")
	}
	if e.RenterID.IsEmpty() {
		return fmt.Errorf("renter_id is required")
	}
	if !e.EventType.IsValid() {
		return fmt.Errorf("invalid event type: %s", e.EventType)
	}
	if e.PerformedBy.IsEmpty() {
		return fmt.Errorf("performed_by is required")
	}
	return nil
}
