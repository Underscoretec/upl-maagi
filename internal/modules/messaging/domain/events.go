package domain

import (
	"maagi/internal/shared/domain"
)

// Event type constants
const (
	// Conversation events
	ConversationStartedEventType  = "messaging.conversation.started"
	ConversationArchivedEventType = "messaging.conversation.archived"

	// Message events
	MessageSentEventType    = "messaging.message.sent"
	MessageReadEventType    = "messaging.message.read"
	MessageDeletedEventType = "messaging.message.deleted"

	// Announcement events
	AnnouncementCreatedEventType      = "messaging.announcement.created"
	AnnouncementPublishedEventType    = "messaging.announcement.published"
	AnnouncementAcknowledgedEventType = "messaging.announcement.acknowledged"

	// Template events
	TemplateCreatedEventType = "messaging.template.created"
	TemplateUpdatedEventType = "messaging.template.updated"
)

// ============================================================================
// Conversation Events
// ============================================================================

// ConversationStartedEvent is fired when a new conversation is started
type ConversationStartedEvent struct {
	domain.BaseDomainEvent
	ConversationType ConversationType `json:"conversation_type"`
	Subject          string           `json:"subject"`
}

// NewConversationStartedEvent creates a new ConversationStartedEvent
func NewConversationStartedEvent(conversationID, tenantID, userID domain.ID, conversationType ConversationType, subject string) ConversationStartedEvent {
	event := ConversationStartedEvent{
		BaseDomainEvent:  domain.NewBaseDomainEvent(ConversationStartedEventType, conversationID, "conversation", userID, tenantID),
		ConversationType: conversationType,
		Subject:          subject,
	}
	event.Payload["conversation_type"] = string(conversationType)
	event.Payload["subject"] = subject
	return event
}

// ConversationArchivedEvent is fired when a conversation is archived
type ConversationArchivedEvent struct {
	domain.BaseDomainEvent
}

// NewConversationArchivedEvent creates a new ConversationArchivedEvent
func NewConversationArchivedEvent(conversationID, tenantID, userID domain.ID) ConversationArchivedEvent {
	event := ConversationArchivedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(ConversationArchivedEventType, conversationID, "conversation", userID, tenantID),
	}
	return event
}

// ============================================================================
// Message Events
// ============================================================================

// MessageSentEvent is fired when a message is sent
type MessageSentEvent struct {
	domain.BaseDomainEvent
	ConversationID domain.ID  `json:"conversation_id"`
	SenderID       *domain.ID `json:"sender_id,omitempty"`
	SenderType     SenderType `json:"sender_type"`
	ContentPreview string     `json:"content_preview"`
	HasAttachments bool       `json:"has_attachments"`
}

// NewMessageSentEvent creates a new MessageSentEvent
func NewMessageSentEvent(messageID, conversationID, tenantID domain.ID, senderID *domain.ID, senderType SenderType, contentPreview string, hasAttachments bool) MessageSentEvent {
	userID := domain.ID{}
	if senderID != nil {
		userID = *senderID
	}

	event := MessageSentEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(MessageSentEventType, messageID, "message", userID, tenantID),
		ConversationID:  conversationID,
		SenderID:        senderID,
		SenderType:      senderType,
		ContentPreview:  contentPreview,
		HasAttachments:  hasAttachments,
	}
	event.Payload["conversation_id"] = conversationID.String()
	event.Payload["sender_type"] = string(senderType)
	event.Payload["has_attachments"] = hasAttachments
	if senderID != nil {
		event.Payload["sender_id"] = senderID.String()
	}
	return event
}

// MessageReadEvent is fired when messages are marked as read
type MessageReadEvent struct {
	domain.BaseDomainEvent
	ConversationID domain.ID `json:"conversation_id"`
	ReaderID       domain.ID `json:"reader_id"`
	MessageCount   int       `json:"message_count"`
}

// NewMessageReadEvent creates a new MessageReadEvent
func NewMessageReadEvent(conversationID, tenantID, readerID domain.ID, messageCount int) MessageReadEvent {
	event := MessageReadEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(MessageReadEventType, conversationID, "conversation", readerID, tenantID),
		ConversationID:  conversationID,
		ReaderID:        readerID,
		MessageCount:    messageCount,
	}
	event.Payload["conversation_id"] = conversationID.String()
	event.Payload["reader_id"] = readerID.String()
	event.Payload["message_count"] = messageCount
	return event
}

// MessageDeletedEvent is fired when a message is deleted
type MessageDeletedEvent struct {
	domain.BaseDomainEvent
	ConversationID domain.ID  `json:"conversation_id"`
	SenderID       *domain.ID `json:"sender_id,omitempty"`
}

// NewMessageDeletedEvent creates a new MessageDeletedEvent
func NewMessageDeletedEvent(messageID, conversationID domain.ID, senderID *domain.ID) MessageDeletedEvent {
	userID := domain.ID{}
	tenantID := domain.ID{} // Will be set by the service layer
	if senderID != nil {
		userID = *senderID
	}

	event := MessageDeletedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(MessageDeletedEventType, messageID, "message", userID, tenantID),
		ConversationID:  conversationID,
		SenderID:        senderID,
	}
	event.Payload["conversation_id"] = conversationID.String()
	if senderID != nil {
		event.Payload["sender_id"] = senderID.String()
	}
	return event
}

// ============================================================================
// Announcement Events
// ============================================================================

// AnnouncementCreatedEvent is fired when an announcement is created
type AnnouncementCreatedEvent struct {
	domain.BaseDomainEvent
	Title    string               `json:"title"`
	Priority AnnouncementPriority `json:"priority"`
}

// NewAnnouncementCreatedEvent creates a new AnnouncementCreatedEvent
func NewAnnouncementCreatedEvent(announcementID, tenantID, userID domain.ID, title string, priority AnnouncementPriority) AnnouncementCreatedEvent {
	event := AnnouncementCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(AnnouncementCreatedEventType, announcementID, "announcement", userID, tenantID),
		Title:           title,
		Priority:        priority,
	}
	event.Payload["title"] = title
	event.Payload["priority"] = string(priority)
	return event
}

// AnnouncementPublishedEvent is fired when an announcement is published
type AnnouncementPublishedEvent struct {
	domain.BaseDomainEvent
	TargetAudience   TargetAudience   `json:"target_audience"`
	DeliveryChannels DeliveryChannels `json:"delivery_channels"`
}

// NewAnnouncementPublishedEvent creates a new AnnouncementPublishedEvent
func NewAnnouncementPublishedEvent(announcementID, tenantID, userID domain.ID, targetAudience TargetAudience, deliveryChannels DeliveryChannels) AnnouncementPublishedEvent {
	event := AnnouncementPublishedEvent{
		BaseDomainEvent:  domain.NewBaseDomainEvent(AnnouncementPublishedEventType, announcementID, "announcement", userID, tenantID),
		TargetAudience:   targetAudience,
		DeliveryChannels: deliveryChannels,
	}
	event.Payload["target_audience_type"] = string(targetAudience.Type)
	channels := make([]string, len(deliveryChannels))
	for i, ch := range deliveryChannels {
		channels[i] = string(ch)
	}
	event.Payload["delivery_channels"] = channels
	return event
}

// AnnouncementAcknowledgedEvent is fired when a user acknowledges an announcement
type AnnouncementAcknowledgedEvent struct {
	domain.BaseDomainEvent
	Channel DeliveryChannel `json:"channel"`
}

// NewAnnouncementAcknowledgedEvent creates a new AnnouncementAcknowledgedEvent
func NewAnnouncementAcknowledgedEvent(announcementID, userID domain.ID, channel DeliveryChannel) AnnouncementAcknowledgedEvent {
	event := AnnouncementAcknowledgedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(AnnouncementAcknowledgedEventType, announcementID, "announcement", userID, domain.ID{}),
		Channel:         channel,
	}
	event.Payload["channel"] = string(channel)
	event.Payload["user_id"] = userID.String()
	return event
}

// ============================================================================
// Template Events
// ============================================================================

// TemplateCreatedEvent is fired when a template is created
type TemplateCreatedEvent struct {
	domain.BaseDomainEvent
	Name     string           `json:"name"`
	Category TemplateCategory `json:"category"`
}

// NewTemplateCreatedEvent creates a new TemplateCreatedEvent
func NewTemplateCreatedEvent(templateID, tenantID, userID domain.ID, name string, category TemplateCategory) TemplateCreatedEvent {
	event := TemplateCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(TemplateCreatedEventType, templateID, "template", userID, tenantID),
		Name:            name,
		Category:        category,
	}
	event.Payload["name"] = name
	event.Payload["category"] = string(category)
	return event
}

// TemplateUpdatedEvent is fired when a template is updated
type TemplateUpdatedEvent struct {
	domain.BaseDomainEvent
}

// NewTemplateUpdatedEvent creates a new TemplateUpdatedEvent
func NewTemplateUpdatedEvent(templateID, tenantID, userID domain.ID) TemplateUpdatedEvent {
	event := TemplateUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(TemplateUpdatedEventType, templateID, "template", userID, tenantID),
	}
	return event
}
