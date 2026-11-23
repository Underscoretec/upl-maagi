package domain

import (
	"encoding/json"
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// SenderType represents the type of message sender
type SenderType string

const (
	SenderTypeUser   SenderType = "user"
	SenderTypeSystem SenderType = "system"
)

// IsValid checks if the sender type is valid
func (st SenderType) IsValid() bool {
	switch st {
	case SenderTypeUser, SenderTypeSystem:
		return true
	}
	return false
}

// ContentType represents the type of message content
type ContentType string

const (
	ContentTypeText     ContentType = "text"
	ContentTypeHTML     ContentType = "html"
	ContentTypeTemplate ContentType = "template"
)

// IsValid checks if the content type is valid
func (ct ContentType) IsValid() bool {
	switch ct {
	case ContentTypeText, ContentTypeHTML, ContentTypeTemplate:
		return true
	}
	return false
}

// Attachment represents a file attachment on a message
type Attachment struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	URL         string `json:"url"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
}

// Attachments is a slice of Attachment that supports GORM serialization
type Attachments []Attachment

// Scan implements sql.Scanner for GORM
func (a *Attachments) Scan(value interface{}) error {
	if value == nil {
		*a = make([]Attachment, 0)
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, a)
	case string:
		return json.Unmarshal([]byte(v), a)
	default:
		return errors.New("unsupported type for Attachments")
	}
}

// Value implements driver.Valuer for GORM
func (a Attachments) Value() (interface{}, error) {
	if a == nil {
		return "[]", nil
	}
	return json.Marshal(a)
}

// Message represents a message within a conversation
type Message struct {
	ID             domain.ID      `json:"id"`
	ConversationID domain.ID      `json:"conversation_id"`
	SenderID       *domain.ID     `json:"sender_id,omitempty"`
	SenderType     SenderType     `json:"sender_type"`
	Content        string         `json:"content"`
	ContentType    ContentType    `json:"content_type"`
	Attachments    Attachments    `json:"attachments"`
	Metadata       domain.JSONMap `json:"metadata,omitempty"`
	IsDeleted      bool           `json:"is_deleted"`
	DeletedAt      *time.Time     `json:"deleted_at,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`

	// Domain events (in-memory only)
	events []domain.DomainEvent
}

// TableName returns the database table name
func (Message) TableName() string {
	return "messaging.messages"
}

// NewMessage creates a new user message
func NewMessage(conversationID, senderID domain.ID, content string, contentType ContentType) (*Message, error) {
	if conversationID.IsEmpty() {
		return nil, errors.New("conversation ID is required")
	}
	if senderID.IsEmpty() {
		return nil, errors.New("sender ID is required")
	}
	if content == "" {
		return nil, errors.New("message content is required")
	}
	if !contentType.IsValid() {
		return nil, errors.New("invalid content type")
	}

	now := time.Now().UTC()
	msg := &Message{
		ID:             domain.NewID(),
		ConversationID: conversationID,
		SenderID:       &senderID,
		SenderType:     SenderTypeUser,
		Content:        content,
		ContentType:    contentType,
		Attachments:    make([]Attachment, 0),
		Metadata:       make(domain.JSONMap),
		IsDeleted:      false,
		CreatedAt:      now,
		UpdatedAt:      now,
		events:         make([]domain.DomainEvent, 0),
	}

	return msg, nil
}

// NewSystemMessage creates a new system message
func NewSystemMessage(conversationID domain.ID, content string) (*Message, error) {
	if conversationID.IsEmpty() {
		return nil, errors.New("conversation ID is required")
	}
	if content == "" {
		return nil, errors.New("message content is required")
	}

	now := time.Now().UTC()
	return &Message{
		ID:             domain.NewID(),
		ConversationID: conversationID,
		SenderID:       nil,
		SenderType:     SenderTypeSystem,
		Content:        content,
		ContentType:    ContentTypeText,
		Attachments:    make([]Attachment, 0),
		Metadata:       make(domain.JSONMap),
		IsDeleted:      false,
		CreatedAt:      now,
		UpdatedAt:      now,
		events:         make([]domain.DomainEvent, 0),
	}, nil
}

// Validate validates the message entity
func (m *Message) Validate() error {
	if m.ConversationID.IsEmpty() {
		return errors.New("conversation ID is required")
	}
	if m.SenderType == SenderTypeUser && (m.SenderID == nil || m.SenderID.IsEmpty()) {
		return errors.New("sender ID is required for user messages")
	}
	if m.Content == "" {
		return errors.New("message content is required")
	}
	if !m.SenderType.IsValid() {
		return errors.New("invalid sender type")
	}
	if !m.ContentType.IsValid() {
		return errors.New("invalid content type")
	}
	return nil
}

// AddAttachment adds an attachment to the message
func (m *Message) AddAttachment(attachment Attachment) error {
	if attachment.ID == "" {
		return errors.New("attachment ID is required")
	}
	if attachment.Filename == "" {
		return errors.New("attachment filename is required")
	}
	if attachment.URL == "" {
		return errors.New("attachment URL is required")
	}

	m.Attachments = append(m.Attachments, attachment)
	m.UpdatedAt = time.Now().UTC()
	return nil
}

// RemoveAttachment removes an attachment by ID
func (m *Message) RemoveAttachment(attachmentID string) bool {
	for i, att := range m.Attachments {
		if att.ID == attachmentID {
			m.Attachments = append(m.Attachments[:i], m.Attachments[i+1:]...)
			m.UpdatedAt = time.Now().UTC()
			return true
		}
	}
	return false
}

// HasAttachments returns true if the message has attachments
func (m *Message) HasAttachments() bool {
	return len(m.Attachments) > 0
}

// Delete soft-deletes the message
func (m *Message) Delete() {
	if !m.IsDeleted {
		m.IsDeleted = true
		now := time.Now().UTC()
		m.DeletedAt = &now
		m.UpdatedAt = now

		m.AddEvent(NewMessageDeletedEvent(m.ID, m.ConversationID, m.SenderID))
	}
}

// Restore restores a deleted message
func (m *Message) Restore() {
	if m.IsDeleted {
		m.IsDeleted = false
		m.DeletedAt = nil
		m.UpdatedAt = time.Now().UTC()
	}
}

// IsSystemMessage returns true if this is a system-generated message
func (m *Message) IsSystemMessage() bool {
	return m.SenderType == SenderTypeSystem
}

// IsUserMessage returns true if this is a user-sent message
func (m *Message) IsUserMessage() bool {
	return m.SenderType == SenderTypeUser
}

// SetMetadata sets a metadata value
func (m *Message) SetMetadata(key string, value interface{}) {
	if m.Metadata == nil {
		m.Metadata = make(domain.JSONMap)
	}
	m.Metadata[key] = value
	m.UpdatedAt = time.Now().UTC()
}

// GetMetadata gets a metadata value
func (m *Message) GetMetadata(key string) (interface{}, bool) {
	if m.Metadata == nil {
		return nil, false
	}
	val, ok := m.Metadata[key]
	return val, ok
}

// AddEvent adds a domain event
func (m *Message) AddEvent(event domain.DomainEvent) {
	m.events = append(m.events, event)
}

// GetEvents returns all domain events
func (m *Message) GetEvents() []domain.DomainEvent {
	return m.events
}

// ClearEvents clears all domain events
func (m *Message) ClearEvents() {
	m.events = make([]domain.DomainEvent, 0)
}

// Pagination represents pagination parameters
type Pagination struct {
	Page  int
	Limit int
}

// NewPagination creates a new Pagination with defaults
func NewPagination() Pagination {
	return Pagination{
		Page:  1,
		Limit: 50,
	}
}

// Offset calculates the offset for database queries
func (p Pagination) Offset() int {
	if p.Page < 1 {
		p.Page = 1
	}
	return (p.Page - 1) * p.Limit
}
