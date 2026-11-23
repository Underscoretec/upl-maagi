package events

import (
	"context"
	"encoding/json"
	"fmt"

	"maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// RealtimeMessageHandler handles messaging events for real-time updates
// This handler processes MessageRead, ConversationArchived, and other real-time events
type RealtimeMessageHandler struct {
	conversationRepo domain.ConversationRepository
	realtimeAdapter  RealtimeAdapter
	logger          sharedDomain.Logger
	inboxStore      inbox.Store
}

// NewRealtimeMessageHandler creates a new realtime message handler
func NewRealtimeMessageHandler(
	conversationRepo domain.ConversationRepository,
	realtimeAdapter RealtimeAdapter,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) *RealtimeMessageHandler {
	return &RealtimeMessageHandler{
		conversationRepo: conversationRepo,
		realtimeAdapter:  realtimeAdapter,
		logger:          logger,
		inboxStore:      inboxStore,
	}
}

// GetEventTypes returns all event types this handler processes
func (h *RealtimeMessageHandler) GetEventTypes() []string {
	return []string{
		"messaging.message.read",
		"messaging.conversation.archived",
		"messaging.conversation.started",
	}
}

// GetEventType returns the primary event type (for single subscription)
func (h *RealtimeMessageHandler) GetEventType() string {
	return "messaging.message.read"
}

// Handle processes messaging real-time events
func (h *RealtimeMessageHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	eventType := event.GetEventType()
	eventID := event.GetEventID().String()

	if h.logger != nil {
		h.logger.Info("RealtimeMessageHandler received event",
			sharedDomain.Field{Key: "event_id", Value: eventID},
			sharedDomain.Field{Key: "event_type", Value: eventType})
	}

	// Route to specific handler based on event type
	switch eventType {
	case "messaging.message.read":
		return h.handleMessageRead(ctx, event)
	case "messaging.conversation.archived":
		return h.handleConversationArchived(ctx, event)
	case "messaging.conversation.started":
		return h.handleConversationStarted(ctx, event)
	default:
		if h.logger != nil {
			h.logger.Debug("unknown event type for realtime handler",
				sharedDomain.Field{Key: "event_type", Value: eventType})
		}
		return nil
	}
}

// handleMessageRead broadcasts read receipts to conversation participants
func (h *RealtimeMessageHandler) handleMessageRead(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Type assert to MessageReadEvent
	readEvent, ok := event.(*domain.MessageReadEvent)
	if !ok {
		return h.handleGenericMessageReadEvent(ctx, event)
	}

	return h.broadcastReadReceipt(ctx, readEvent.ConversationID, event.GetTenantID(), readEvent.ReaderID, readEvent.MessageCount)
}

// handleGenericMessageReadEvent handles the event when it comes as a generic payload
func (h *RealtimeMessageHandler) handleGenericMessageReadEvent(ctx context.Context, event sharedDomain.DomainEvent) error {
	payloadGetter, ok := event.(interface{ GetPayload() interface{} })
	if !ok {
		return fmt.Errorf("event does not implement GetPayload")
	}

	payload := payloadGetter.GetPayload()
	payloadMap, ok := payload.(map[string]interface{})
	if !ok {
		payloadBytes, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("failed to marshal payload: %w", err)
		}
		if err := json.Unmarshal(payloadBytes, &payloadMap); err != nil {
			return fmt.Errorf("failed to unmarshal payload: %w", err)
		}
	}

	conversationIDStr, _ := payloadMap["conversation_id"].(string)
	tenantIDStr, _ := payloadMap["tenant_id"].(string)
	userIDStr, _ := payloadMap["user_id"].(string)
	messageCount, _ := payloadMap["message_count"].(float64)

	conversationID, err := sharedDomain.ParseID(conversationIDStr)
	if err != nil {
		return fmt.Errorf("invalid conversation_id: %w", err)
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		return fmt.Errorf("invalid tenant_id: %w", err)
	}

	userID, err := sharedDomain.ParseID(userIDStr)
	if err != nil {
		return fmt.Errorf("invalid user_id: %w", err)
	}

	return h.broadcastReadReceipt(ctx, conversationID, tenantID, userID, int(messageCount))
}

// broadcastReadReceipt sends read receipt to conversation participants
func (h *RealtimeMessageHandler) broadcastReadReceipt(ctx context.Context, conversationID, tenantID, userID sharedDomain.ID, messageCount int) error {
	if h.realtimeAdapter == nil {
		return nil
	}

	realtimeEvent := RealtimeEvent{
		Type:  RealtimeEventTypeMessageRead,
		Topic: RealtimeTopicConversations,
		Payload: map[string]interface{}{
			"conversation_id": conversationID.String(),
			"user_id":         userID.String(),
			"message_count":   messageCount,
		},
	}

	if err := h.realtimeAdapter.BroadcastToConversation(ctx, tenantID, conversationID, realtimeEvent); err != nil {
		if h.logger != nil {
			h.logger.Warn("failed to broadcast read receipt",
				sharedDomain.Field{Key: "conversation_id", Value: conversationID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return err
	}

	if h.logger != nil {
		h.logger.Debug("read receipt broadcast",
			sharedDomain.Field{Key: "conversation_id", Value: conversationID.String()},
			sharedDomain.Field{Key: "user_id", Value: userID.String()})
	}

	return nil
}

// handleConversationArchived broadcasts conversation archived status
func (h *RealtimeMessageHandler) handleConversationArchived(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Type assert to ConversationArchivedEvent
	_, ok := event.(*domain.ConversationArchivedEvent)
	if !ok {
		return h.handleGenericConversationArchivedEvent(ctx, event)
	}

	return h.broadcastConversationUpdate(ctx, event.GetAggregateID(), event.GetTenantID(), "archived")
}

// handleGenericConversationArchivedEvent handles the event when it comes as a generic payload
func (h *RealtimeMessageHandler) handleGenericConversationArchivedEvent(ctx context.Context, event sharedDomain.DomainEvent) error {
	payloadGetter, ok := event.(interface{ GetPayload() interface{} })
	if !ok {
		return fmt.Errorf("event does not implement GetPayload")
	}

	payload := payloadGetter.GetPayload()
	payloadMap, ok := payload.(map[string]interface{})
	if !ok {
		payloadBytes, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("failed to marshal payload: %w", err)
		}
		if err := json.Unmarshal(payloadBytes, &payloadMap); err != nil {
			return fmt.Errorf("failed to unmarshal payload: %w", err)
		}
	}

	conversationIDStr, _ := payloadMap["conversation_id"].(string)
	tenantIDStr, _ := payloadMap["tenant_id"].(string)

	conversationID, err := sharedDomain.ParseID(conversationIDStr)
	if err != nil {
		return fmt.Errorf("invalid conversation_id: %w", err)
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		return fmt.Errorf("invalid tenant_id: %w", err)
	}

	return h.broadcastConversationUpdate(ctx, conversationID, tenantID, "archived")
}

// handleConversationStarted broadcasts new conversation notification
func (h *RealtimeMessageHandler) handleConversationStarted(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Type assert to ConversationStartedEvent
	startEvent, ok := event.(*domain.ConversationStartedEvent)
	if !ok {
		return h.handleGenericConversationStartedEvent(ctx, event)
	}

	return h.broadcastNewConversation(ctx, event.GetAggregateID(), event.GetTenantID(), startEvent.Subject, startEvent.ConversationType)
}

// handleGenericConversationStartedEvent handles the event when it comes as a generic payload
func (h *RealtimeMessageHandler) handleGenericConversationStartedEvent(ctx context.Context, event sharedDomain.DomainEvent) error {
	payloadGetter, ok := event.(interface{ GetPayload() interface{} })
	if !ok {
		return fmt.Errorf("event does not implement GetPayload")
	}

	payload := payloadGetter.GetPayload()
	payloadMap, ok := payload.(map[string]interface{})
	if !ok {
		payloadBytes, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("failed to marshal payload: %w", err)
		}
		if err := json.Unmarshal(payloadBytes, &payloadMap); err != nil {
			return fmt.Errorf("failed to unmarshal payload: %w", err)
		}
	}

	conversationIDStr, _ := payloadMap["conversation_id"].(string)
	tenantIDStr, _ := payloadMap["tenant_id"].(string)
	subject, _ := payloadMap["subject"].(string)
	convType, _ := payloadMap["type"].(string)

	conversationID, err := sharedDomain.ParseID(conversationIDStr)
	if err != nil {
		return fmt.Errorf("invalid conversation_id: %w", err)
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		return fmt.Errorf("invalid tenant_id: %w", err)
	}

	return h.broadcastNewConversation(ctx, conversationID, tenantID, subject, domain.ConversationType(convType))
}

// broadcastConversationUpdate sends conversation status update to participants
func (h *RealtimeMessageHandler) broadcastConversationUpdate(ctx context.Context, conversationID, tenantID sharedDomain.ID, status string) error {
	if h.realtimeAdapter == nil {
		return nil
	}

	realtimeEvent := RealtimeEvent{
		Type:  RealtimeEventTypeConversationUpdated,
		Topic: RealtimeTopicConversations,
		Payload: map[string]interface{}{
			"conversation_id": conversationID.String(),
			"status":          status,
		},
	}

	if err := h.realtimeAdapter.BroadcastToConversation(ctx, tenantID, conversationID, realtimeEvent); err != nil {
		if h.logger != nil {
			h.logger.Warn("failed to broadcast conversation update",
				sharedDomain.Field{Key: "conversation_id", Value: conversationID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return err
	}

	return nil
}

// broadcastNewConversation notifies participants of a new conversation
func (h *RealtimeMessageHandler) broadcastNewConversation(ctx context.Context, conversationID, tenantID sharedDomain.ID, subject string, convType domain.ConversationType) error {
	if h.realtimeAdapter == nil {
		return nil
	}

	// Get participants to notify them individually
	participants, err := h.conversationRepo.GetParticipants(ctx, conversationID)
	if err != nil {
		if h.logger != nil {
			h.logger.Warn("failed to get participants for new conversation broadcast",
				sharedDomain.Field{Key: "conversation_id", Value: conversationID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return err
	}

	realtimeEvent := RealtimeEvent{
		Type:  RealtimeEventTypeConversationUpdated,
		Topic: RealtimeTopicConversations,
		Payload: map[string]interface{}{
			"conversation_id": conversationID.String(),
			"subject":         subject,
			"type":            string(convType),
			"status":          "new",
		},
	}

	for _, p := range participants {
		if err := h.realtimeAdapter.BroadcastToUser(ctx, tenantID, p.UserID, realtimeEvent); err != nil {
			if h.logger != nil {
				h.logger.Warn("failed to broadcast new conversation to user",
					sharedDomain.Field{Key: "user_id", Value: p.UserID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}
	}

	return nil
}

// RegisterRealtimeMessageHandler registers all realtime handlers with the event bus
func RegisterRealtimeMessageHandler(
	eventBus sharedDomain.EventBus,
	conversationRepo domain.ConversationRepository,
	realtimeAdapter RealtimeAdapter,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) error {
	handler := NewRealtimeMessageHandler(conversationRepo, realtimeAdapter, logger, inboxStore)

	// Subscribe to all event types
	for _, eventType := range handler.GetEventTypes() {
		if err := eventBus.Subscribe(eventType, handler); err != nil {
			return fmt.Errorf("failed to subscribe realtime handler for %s: %w", eventType, err)
		}

		if logger != nil {
			logger.Info("Realtime message handler registered",
				sharedDomain.Field{Key: "event_type", Value: eventType})
		}
	}

	return nil
}
