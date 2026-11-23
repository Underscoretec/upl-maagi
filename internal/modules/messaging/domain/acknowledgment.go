package domain

import (
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// Acknowledgment represents a user's acknowledgment of an announcement
type Acknowledgment struct {
	ID             domain.ID       `json:"id"`
	AnnouncementID domain.ID       `json:"announcement_id"`
	UserID         domain.ID       `json:"user_id"`
	AcknowledgedAt time.Time       `json:"acknowledged_at"`
	Channel        DeliveryChannel `json:"channel"`
	Metadata       domain.JSONMap  `json:"metadata,omitempty"`

	// Domain events (in-memory only)
	events []domain.DomainEvent
}

// TableName returns the database table name
func (Acknowledgment) TableName() string {
	return "messaging.announcement_acknowledgments"
}

// NewAcknowledgment creates a new acknowledgment
func NewAcknowledgment(announcementID, userID domain.ID, channel DeliveryChannel) (*Acknowledgment, error) {
	if announcementID.IsEmpty() {
		return nil, errors.New("announcement ID is required")
	}
	if userID.IsEmpty() {
		return nil, errors.New("user ID is required")
	}
	if !channel.IsValid() {
		return nil, errors.New("invalid delivery channel")
	}

	ack := &Acknowledgment{
		ID:             domain.NewID(),
		AnnouncementID: announcementID,
		UserID:         userID,
		AcknowledgedAt: time.Now().UTC(),
		Channel:        channel,
		Metadata:       make(domain.JSONMap),
		events:         make([]domain.DomainEvent, 0),
	}

	ack.AddEvent(NewAnnouncementAcknowledgedEvent(announcementID, userID, channel))
	return ack, nil
}

// Validate validates the acknowledgment entity
func (a *Acknowledgment) Validate() error {
	if a.AnnouncementID.IsEmpty() {
		return errors.New("announcement ID is required")
	}
	if a.UserID.IsEmpty() {
		return errors.New("user ID is required")
	}
	if !a.Channel.IsValid() {
		return errors.New("invalid delivery channel")
	}
	return nil
}

// SetMetadata sets a metadata value
func (a *Acknowledgment) SetMetadata(key string, value interface{}) {
	if a.Metadata == nil {
		a.Metadata = make(domain.JSONMap)
	}
	a.Metadata[key] = value
}

// GetMetadata gets a metadata value
func (a *Acknowledgment) GetMetadata(key string) (interface{}, bool) {
	if a.Metadata == nil {
		return nil, false
	}
	val, ok := a.Metadata[key]
	return val, ok
}

// AddEvent adds a domain event
func (a *Acknowledgment) AddEvent(event domain.DomainEvent) {
	a.events = append(a.events, event)
}

// GetEvents returns all domain events
func (a *Acknowledgment) GetEvents() []domain.DomainEvent {
	return a.events
}

// ClearEvents clears all domain events
func (a *Acknowledgment) ClearEvents() {
	a.events = make([]domain.DomainEvent, 0)
}
