package domain

import (
	"errors"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// OwnerMessage represents communication between property owners and agency managers
// IMPORTANT: NO direct owner-to-tenant communication - all messages are owner ↔ agency only
type OwnerMessage struct {
	domain.Entity

	// Owner Reference (all messages belong to an owner)
	OwnerID domain.ID `json:"owner_id"`

	// Sender and Recipient (both are users)
	SenderType    MessageParticipantType `json:"sender_type"`
	SenderID      domain.ID              `json:"sender_id"`
	RecipientType MessageParticipantType `json:"recipient_type"`
	RecipientID   domain.ID              `json:"recipient_id"`

	// Message Content
	Topic       string `json:"topic"`
	MessageText string `json:"message_text"`

	// Delivery Information
	DeliveryMethod DeliveryMethod `json:"delivery_method"`
	DeliveryStatus DeliveryStatus `json:"delivery_status"`

	// Attachments (stored as JSON array)
	Attachments domain.JSONRaw `json:"attachments"`

	// Context References (internal IDs only - NO tenant contact info)
	RelatedPropertyID *domain.ID `json:"related_property_id"`
	RelatedTenantID   *domain.ID `json:"related_tenant_id"` // Internal reference only

	// Message Threading
	ParentMessageID *domain.ID `json:"parent_message_id"`

	// Timestamps
	ReadAt      *time.Time `json:"read_at"`
	DeliveredAt *time.Time `json:"delivered_at"`
}

// MessageParticipantType represents who is sending/receiving the message
type MessageParticipantType string

const (
	ParticipantTypeOwner  MessageParticipantType = "owner"
	ParticipantTypeAgency MessageParticipantType = "agency"
)

// DeliveryMethod represents how the message was delivered
type DeliveryMethod string

const (
	DeliveryMethodEmail    DeliveryMethod = "email"
	DeliveryMethodWhatsApp DeliveryMethod = "whatsapp"
	DeliveryMethodSMS      DeliveryMethod = "sms"
	DeliveryMethodInternal DeliveryMethod = "internal" // In-app only
)

// DeliveryStatus represents the delivery status of a message
type DeliveryStatus string

const (
	DeliveryStatusSent      DeliveryStatus = "sent"
	DeliveryStatusDelivered DeliveryStatus = "delivered"
	DeliveryStatusRead      DeliveryStatus = "read"
	DeliveryStatusFailed    DeliveryStatus = "failed"
)

// NewOwnerMessage creates a new owner-agency message
func NewOwnerMessage(
	ownerID, tenantID, senderID, recipientID domain.ID,
	senderType, recipientType MessageParticipantType,
	topic, messageText string,
	deliveryMethod DeliveryMethod,
) *OwnerMessage {
	now := time.Now().UTC()

	return &OwnerMessage{
		Entity:         domain.NewEntity(domain.NewID(), tenantID, senderID),
		OwnerID:        ownerID,
		SenderType:     senderType,
		SenderID:       senderID,
		RecipientType:  recipientType,
		RecipientID:    recipientID,
		Topic:          topic,
		MessageText:    messageText,
		DeliveryMethod: deliveryMethod,
		DeliveryStatus: DeliveryStatusSent,
		Attachments:    domain.JSONRaw("[]"),
		DeliveredAt:    &now,
	}
}

// Validate validates the owner message entity
func (m *OwnerMessage) Validate() error {
	if m.OwnerID.IsEmpty() {
		return errors.New("owner ID is required")
	}
	if m.SenderID.IsEmpty() {
		return errors.New("sender ID is required")
	}
	if m.RecipientID.IsEmpty() {
		return errors.New("recipient ID is required")
	}
	if !m.SenderType.IsValid() {
		return fmt.Errorf("invalid sender type: %s", m.SenderType)
	}
	if !m.RecipientType.IsValid() {
		return fmt.Errorf("invalid recipient type: %s", m.RecipientType)
	}
	if m.MessageText == "" {
		return errors.New("message text is required")
	}

	// Privacy validation: ensure no tenant direct communication
	if m.SenderType == ParticipantTypeOwner && m.RecipientType == ParticipantTypeOwner {
		return errors.New("owner-to-owner communication not allowed")
	}

	return nil
}

// MarkAsRead marks the message as read
func (m *OwnerMessage) MarkAsRead() {
	now := time.Now().UTC()
	m.ReadAt = &now
	m.DeliveryStatus = DeliveryStatusRead
	m.UpdatedAt = now
}

// MarkAsDelivered marks the message as delivered
func (m *OwnerMessage) MarkAsDelivered() {
	now := time.Now().UTC()
	m.DeliveredAt = &now
	m.DeliveryStatus = DeliveryStatusDelivered
	m.UpdatedAt = now
}

// MarkAsFailed marks the message delivery as failed
func (m *OwnerMessage) MarkAsFailed() {
	m.DeliveryStatus = DeliveryStatusFailed
	m.UpdatedAt = time.Now().UTC()
}

// IsRead returns true if the message has been read
func (m *OwnerMessage) IsRead() bool {
	return m.ReadAt != nil
}

// IsDelivered returns true if the message has been delivered
func (m *OwnerMessage) IsDelivered() bool {
	return m.DeliveredAt != nil
}

// IsThreaded returns true if this message is part of a thread
func (m *OwnerMessage) IsThreaded() bool {
	return m.ParentMessageID != nil && !m.ParentMessageID.IsEmpty()
}

// HasPropertyContext returns true if the message references a property
func (m *OwnerMessage) HasPropertyContext() bool {
	return m.RelatedPropertyID != nil && !m.RelatedPropertyID.IsEmpty()
}

// HasTenantContext returns true if the message references a tenant (internal ID only)
func (m *OwnerMessage) HasTenantContext() bool {
	return m.RelatedTenantID != nil && !m.RelatedTenantID.IsEmpty()
}

// IsValid validates the message participant type enum
func (t MessageParticipantType) IsValid() bool {
	switch t {
	case ParticipantTypeOwner, ParticipantTypeAgency:
		return true
	}
	return false
}

// IsValid validates the delivery method enum
func (m DeliveryMethod) IsValid() bool {
	switch m {
	case DeliveryMethodEmail, DeliveryMethodWhatsApp, DeliveryMethodSMS, DeliveryMethodInternal:
		return true
	}
	return false
}

// TableName returns the database table name
func (OwnerMessage) TableName() string {
	return "owner.owner_messages"
}
