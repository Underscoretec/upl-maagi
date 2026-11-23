package events

import (
	"context"

	"maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// NotificationAdapter defines the interface for sending notifications
// This adapter abstracts the notification delivery system
type NotificationAdapter interface {
	// SendMessageNotification sends a notification about a new message
	SendMessageNotification(ctx context.Context, req MessageNotificationRequest) error
	// SendAnnouncementNotification sends a notification about a new announcement
	SendAnnouncementNotification(ctx context.Context, req AnnouncementNotificationRequest) error
	// SendBulkNotifications sends multiple notifications in batch
	SendBulkNotifications(ctx context.Context, requests []NotificationRequest) (*BulkNotificationResult, error)
}

// RealtimeAdapter defines the interface for real-time message delivery
// This adapter abstracts the WebSocket/SSE real-time system
type RealtimeAdapter interface {
	// BroadcastToUser sends a real-time message to a specific user
	BroadcastToUser(ctx context.Context, tenantID, userID sharedDomain.ID, event RealtimeEvent) error
	// BroadcastToTenant sends a real-time message to all users in a tenant
	BroadcastToTenant(ctx context.Context, tenantID sharedDomain.ID, event RealtimeEvent) error
	// BroadcastToConversation sends a real-time message to all participants of a conversation
	BroadcastToConversation(ctx context.Context, tenantID sharedDomain.ID, conversationID sharedDomain.ID, event RealtimeEvent) error
}

// NotificationRequest is a generic notification request
type NotificationRequest struct {
	Type        string
	Channel     string
	RecipientID sharedDomain.ID
	TenantID    sharedDomain.ID
	Title       string
	Message     string
	Data        map[string]interface{}
}

// MessageNotificationRequest contains the data for a message notification
type MessageNotificationRequest struct {
	ConversationID sharedDomain.ID
	MessageID      sharedDomain.ID
	SenderID       sharedDomain.ID
	TenantID       sharedDomain.ID
	RecipientIDs   []sharedDomain.ID
	SenderName     string
	MessagePreview string
	Channel        domain.DeliveryChannel
}

// AnnouncementNotificationRequest contains the data for an announcement notification
type AnnouncementNotificationRequest struct {
	AnnouncementID     sharedDomain.ID
	TenantID           sharedDomain.ID
	Title              string
	Priority           domain.AnnouncementPriority
	Channels           []domain.DeliveryChannel
	RecipientIDs       []sharedDomain.ID
	PropertyIDs        []string // Property IDs for specific_properties target audience
	RequiresAck        bool
	TargetAudienceType string // all, all_renters, all_owners, specific_properties, custom
}

// BulkNotificationResult contains the result of bulk notification sending
type BulkNotificationResult struct {
	TotalSent   int
	TotalFailed int
	Errors      []error
}

// RealtimeEvent represents a real-time event to be broadcast
type RealtimeEvent struct {
	Type    string                 `json:"type"`
	Topic   string                 `json:"topic"`
	Payload map[string]interface{} `json:"payload"`
}

// Real-time event types
const (
	RealtimeEventTypeMessage               = "message"
	RealtimeEventTypeMessageRead           = "message_read"
	RealtimeEventTypeConversationUpdated   = "conversation_updated"
	RealtimeEventTypeAnnouncement          = "announcement"
	RealtimeEventTypeAnnouncementPublished = "announcement_published"
	RealtimeEventTypeTypingIndicator       = "typing"
)

// Real-time topics
const (
	RealtimeTopicConversations  = "conversations"
	RealtimeTopicAnnouncements  = "announcements"
	RealtimeTopicNotifications  = "notifications"
)

// NoOpNotificationAdapter is a no-op implementation for testing
type NoOpNotificationAdapter struct{}

func (n *NoOpNotificationAdapter) SendMessageNotification(ctx context.Context, req MessageNotificationRequest) error {
	return nil
}

func (n *NoOpNotificationAdapter) SendAnnouncementNotification(ctx context.Context, req AnnouncementNotificationRequest) error {
	return nil
}

func (n *NoOpNotificationAdapter) SendBulkNotifications(ctx context.Context, requests []NotificationRequest) (*BulkNotificationResult, error) {
	return &BulkNotificationResult{TotalSent: len(requests)}, nil
}

// NoOpRealtimeAdapter is a no-op implementation for testing
type NoOpRealtimeAdapter struct{}

func (n *NoOpRealtimeAdapter) BroadcastToUser(ctx context.Context, tenantID, userID sharedDomain.ID, event RealtimeEvent) error {
	return nil
}

func (n *NoOpRealtimeAdapter) BroadcastToTenant(ctx context.Context, tenantID sharedDomain.ID, event RealtimeEvent) error {
	return nil
}

func (n *NoOpRealtimeAdapter) BroadcastToConversation(ctx context.Context, tenantID sharedDomain.ID, conversationID sharedDomain.ID, event RealtimeEvent) error {
	return nil
}
