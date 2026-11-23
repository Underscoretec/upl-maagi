package domain

import (
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// ConversationType represents the type of conversation
type ConversationType string

const (
	ConversationTypeDirect  ConversationType = "direct"
	ConversationTypeGroup   ConversationType = "group"
	ConversationTypeSupport ConversationType = "support"
)

// IsValid checks if the conversation type is valid
func (ct ConversationType) IsValid() bool {
	switch ct {
	case ConversationTypeDirect, ConversationTypeGroup, ConversationTypeSupport:
		return true
	}
	return false
}

// ConversationStatus represents the status of a conversation
type ConversationStatus string

const (
	ConversationStatusActive   ConversationStatus = "active"
	ConversationStatusArchived ConversationStatus = "archived"
	ConversationStatusClosed   ConversationStatus = "closed"
)

// IsValid checks if the conversation status is valid
func (cs ConversationStatus) IsValid() bool {
	switch cs {
	case ConversationStatusActive, ConversationStatusArchived, ConversationStatusClosed:
		return true
	}
	return false
}

// Conversation represents a conversation between users (aggregate root)
type Conversation struct {
	// Core fields from AggregateRoot pattern
	ID        domain.ID  `json:"id"`
	TenantID  domain.ID  `json:"tenant_id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	CreatedBy domain.ID  `json:"created_by"`
	UpdatedBy domain.ID  `json:"updated_by"`
	Version   int        `json:"version"`

	// Conversation metadata
	Subject string             `json:"subject"`
	Type    ConversationType   `json:"type"`
	Status  ConversationStatus `json:"status"`

	// Optional context linking
	PropertyID  *domain.ID `json:"property_id,omitempty"`
	ContextType *string    `json:"context_type,omitempty"`
	ContextID   *domain.ID `json:"context_id,omitempty"`

	// Tracking
	LastMessageAt *time.Time `json:"last_message_at,omitempty"`
	MessageCount  int        `json:"message_count"`

	// Metadata
	Metadata domain.JSONMap `json:"metadata,omitempty"`

	// Related entities (loaded separately)
	Participants []Participant `json:"participants,omitempty"`
	Messages     []Message     `json:"messages,omitempty"`

	// Domain events (in-memory only)
	events []domain.DomainEvent
}

// TableName returns the database table name
func (Conversation) TableName() string {
	return "messaging.conversations"
}

// NewConversation creates a new conversation
func NewConversation(tenantID, createdBy domain.ID, subject string, conversationType ConversationType) (*Conversation, error) {
	if tenantID.IsEmpty() {
		return nil, errors.New("tenant ID is required")
	}
	if createdBy.IsEmpty() {
		return nil, errors.New("created by user ID is required")
	}
	if !conversationType.IsValid() {
		return nil, errors.New("invalid conversation type")
	}

	now := time.Now().UTC()
	conv := &Conversation{
		ID:           domain.NewID(),
		TenantID:     tenantID,
		CreatedAt:    now,
		UpdatedAt:    now,
		CreatedBy:    createdBy,
		UpdatedBy:    createdBy,
		Version:      1,
		Subject:      subject,
		Type:         conversationType,
		Status:       ConversationStatusActive,
		MessageCount: 0,
		Metadata:     make(domain.JSONMap),
		Participants: make([]Participant, 0),
		Messages:     make([]Message, 0),
		events:       make([]domain.DomainEvent, 0),
	}

	// Add domain event
	conv.AddEvent(NewConversationStartedEvent(conv.ID, tenantID, createdBy, conversationType, subject))

	return conv, nil
}

// Validate validates the conversation entity
func (c *Conversation) Validate() error {
	if c.TenantID.IsEmpty() {
		return errors.New("tenant ID is required")
	}
	if c.CreatedBy.IsEmpty() {
		return errors.New("created by user ID is required")
	}
	if !c.Type.IsValid() {
		return errors.New("invalid conversation type")
	}
	if !c.Status.IsValid() {
		return errors.New("invalid conversation status")
	}
	return nil
}

// SetContext sets the context for this conversation (e.g., maintenance request, lease)
func (c *Conversation) SetContext(contextType string, contextID domain.ID) {
	c.ContextType = &contextType
	c.ContextID = &contextID
	c.UpdatedAt = time.Now().UTC()
}

// SetPropertyContext links this conversation to a property
func (c *Conversation) SetPropertyContext(propertyID domain.ID) {
	c.PropertyID = &propertyID
	c.UpdatedAt = time.Now().UTC()
}

// Archive archives the conversation
func (c *Conversation) Archive(userID domain.ID) error {
	if c.Status == ConversationStatusClosed {
		return errors.New("cannot archive a closed conversation")
	}
	if c.Status == ConversationStatusArchived {
		return nil // Already archived
	}

	c.Status = ConversationStatusArchived
	c.UpdatedBy = userID
	c.UpdatedAt = time.Now().UTC()
	c.IncrementVersion()

	c.AddEvent(NewConversationArchivedEvent(c.ID, c.TenantID, userID))
	return nil
}

// Unarchive unarchives the conversation
func (c *Conversation) Unarchive(userID domain.ID) error {
	if c.Status != ConversationStatusArchived {
		return errors.New("conversation is not archived")
	}

	c.Status = ConversationStatusActive
	c.UpdatedBy = userID
	c.UpdatedAt = time.Now().UTC()
	c.IncrementVersion()
	return nil
}

// Close closes the conversation
func (c *Conversation) Close(userID domain.ID) error {
	if c.Status == ConversationStatusClosed {
		return nil // Already closed
	}

	c.Status = ConversationStatusClosed
	c.UpdatedBy = userID
	c.UpdatedAt = time.Now().UTC()
	c.IncrementVersion()
	return nil
}

// Reopen reopens a closed conversation
func (c *Conversation) Reopen(userID domain.ID) error {
	if c.Status != ConversationStatusClosed {
		return errors.New("conversation is not closed")
	}

	c.Status = ConversationStatusActive
	c.UpdatedBy = userID
	c.UpdatedAt = time.Now().UTC()
	c.IncrementVersion()
	return nil
}

// UpdateMessageStats updates the message count and last message timestamp
func (c *Conversation) UpdateMessageStats(messageTime time.Time) {
	c.MessageCount++
	c.LastMessageAt = &messageTime
	c.UpdatedAt = time.Now().UTC()
}

// IsActive returns true if the conversation is active
func (c *Conversation) IsActive() bool {
	return c.Status == ConversationStatusActive
}

// IsArchived returns true if the conversation is archived
func (c *Conversation) IsArchived() bool {
	return c.Status == ConversationStatusArchived
}

// IsClosed returns true if the conversation is closed
func (c *Conversation) IsClosed() bool {
	return c.Status == ConversationStatusClosed
}

// HasParticipant checks if a user is a participant in the conversation
func (c *Conversation) HasParticipant(userID domain.ID) bool {
	for _, p := range c.Participants {
		if p.UserID == userID && p.LeftAt == nil {
			return true
		}
	}
	return false
}

// GetActiveParticipants returns all active participants
func (c *Conversation) GetActiveParticipants() []Participant {
	active := make([]Participant, 0)
	for _, p := range c.Participants {
		if p.LeftAt == nil {
			active = append(active, p)
		}
	}
	return active
}

// IncrementVersion increments the version for optimistic locking
func (c *Conversation) IncrementVersion() {
	c.Version++
}

// AddEvent adds a domain event
func (c *Conversation) AddEvent(event domain.DomainEvent) {
	c.events = append(c.events, event)
}

// GetEvents returns all domain events
func (c *Conversation) GetEvents() []domain.DomainEvent {
	return c.events
}

// ClearEvents clears all domain events
func (c *Conversation) ClearEvents() {
	c.events = make([]domain.DomainEvent, 0)
}

// ConversationFilters represents filters for querying conversations
type ConversationFilters struct {
	Status                  *ConversationStatus
	Type                    *ConversationType
	PropertyID              *domain.ID
	ContextType             *string
	ContextID               *domain.ID
	Search                  *string
	Page                    int
	Limit                   int
	IncludeUnclaimedSupport bool // When true, also includes support conversations without staff participants
}

// NewConversationFilters creates a new ConversationFilters with defaults
func NewConversationFilters() ConversationFilters {
	return ConversationFilters{
		Page:  1,
		Limit: 20,
	}
}
