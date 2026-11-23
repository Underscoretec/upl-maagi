package events

import (
	"context"
	"encoding/json"
	"fmt"

	"maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// MessageNotificationHandler handles MessageSent events and triggers notifications
type MessageNotificationHandler struct {
	conversationRepo domain.ConversationRepository
	notificationAdapter NotificationAdapter
	realtimeAdapter     RealtimeAdapter
	logger             sharedDomain.Logger
	inboxStore         inbox.Store
}

// NewMessageNotificationHandler creates a new message notification handler
func NewMessageNotificationHandler(
	conversationRepo domain.ConversationRepository,
	notificationAdapter NotificationAdapter,
	realtimeAdapter RealtimeAdapter,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) *MessageNotificationHandler {
	return &MessageNotificationHandler{
		conversationRepo:    conversationRepo,
		notificationAdapter: notificationAdapter,
		realtimeAdapter:     realtimeAdapter,
		logger:             logger,
		inboxStore:         inboxStore,
	}
}

// GetEventType returns the event type this handler processes
func (h *MessageNotificationHandler) GetEventType() string {
	return "messaging.message.sent"
}

// Handle processes MessageSent events
func (h *MessageNotificationHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "MessageNotificationHandler.Handle"

	if h.logger != nil {
		h.logger.Info("MessageNotificationHandler received event",
			sharedDomain.Field{Key: "event_id", Value: messageID},
			sharedDomain.Field{Key: "event_type", Value: event.GetEventType()})
	}

	// Marshal payload for inbox storage
	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	// Use inbox pattern for idempotency if available
	if h.inboxStore != nil {
		return h.inboxStore.ProcessIdempotent(
			ctx,
			event.GetTenantID().String(),
			messageID,
			handlerName,
			event.GetEventType(),
			payload,
			func(ctx context.Context) error {
				return h.processMessageSent(ctx, event)
			},
		)
	}

	return h.processMessageSent(ctx, event)
}

// processMessageSent handles the message sent event logic
func (h *MessageNotificationHandler) processMessageSent(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Type assert to MessageSentEvent
	msgEvent, ok := event.(*domain.MessageSentEvent)
	if !ok {
		// Try to handle as generic event
		return h.handleGenericMessageEvent(ctx, event)
	}

	// Get sender ID (handle pointer)
	var senderID sharedDomain.ID
	if msgEvent.SenderID != nil {
		senderID = *msgEvent.SenderID
	}

	return h.sendNotifications(ctx, msgEvent.ConversationID, event.GetAggregateID(), senderID, event.GetTenantID(), msgEvent.ContentPreview)
}

// handleGenericMessageEvent handles the event when it comes as a generic payload
func (h *MessageNotificationHandler) handleGenericMessageEvent(ctx context.Context, event sharedDomain.DomainEvent) error {
	payloadGetter, ok := event.(interface{ GetPayload() interface{} })
	if !ok {
		return fmt.Errorf("event does not implement GetPayload")
	}

	payload := payloadGetter.GetPayload()
	payloadMap, ok := payload.(map[string]interface{})
	if !ok {
		// Try JSON round-trip
		payloadBytes, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("failed to marshal payload: %w", err)
		}
		if err := json.Unmarshal(payloadBytes, &payloadMap); err != nil {
			return fmt.Errorf("failed to unmarshal payload: %w", err)
		}
	}

	// Extract fields
	conversationIDStr, _ := payloadMap["conversation_id"].(string)
	messageIDStr, _ := payloadMap["message_id"].(string)
	senderIDStr, _ := payloadMap["sender_id"].(string)
	tenantIDStr, _ := payloadMap["tenant_id"].(string)
	preview, _ := payloadMap["preview"].(string)

	conversationID, err := sharedDomain.ParseID(conversationIDStr)
	if err != nil {
		return fmt.Errorf("invalid conversation_id: %w", err)
	}

	messageID, err := sharedDomain.ParseID(messageIDStr)
	if err != nil {
		return fmt.Errorf("invalid message_id: %w", err)
	}

	senderID, err := sharedDomain.ParseID(senderIDStr)
	if err != nil {
		return fmt.Errorf("invalid sender_id: %w", err)
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		return fmt.Errorf("invalid tenant_id: %w", err)
	}

	return h.sendNotifications(ctx, conversationID, messageID, senderID, tenantID, preview)
}

// sendNotifications sends notifications to conversation participants
func (h *MessageNotificationHandler) sendNotifications(ctx context.Context, conversationID, messageID, senderID, tenantID sharedDomain.ID, preview string) error {
	// Get conversation participants
	participants, err := h.conversationRepo.GetParticipants(ctx, conversationID)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("failed to get conversation participants",
				sharedDomain.Field{Key: "conversation_id", Value: conversationID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to get participants: %w", err)
	}

	// Filter out sender and get recipient IDs
	var recipientIDs []sharedDomain.ID
	for _, p := range participants {
		if p.UserID != senderID && !p.IsMuted {
			recipientIDs = append(recipientIDs, p.UserID)
		}
	}

	if len(recipientIDs) == 0 {
		if h.logger != nil {
			h.logger.Debug("no recipients to notify for message",
				sharedDomain.Field{Key: "conversation_id", Value: conversationID.String()})
		}
		return nil
	}

	// Send push notifications
	if h.notificationAdapter != nil {
		notifReq := MessageNotificationRequest{
			ConversationID: conversationID,
			MessageID:      messageID,
			SenderID:       senderID,
			TenantID:       tenantID,
			RecipientIDs:   recipientIDs,
			MessagePreview: preview,
			Channel:        domain.DeliveryChannelInApp,
		}

		if err := h.notificationAdapter.SendMessageNotification(ctx, notifReq); err != nil {
			if h.logger != nil {
				h.logger.Warn("failed to send message notification",
					sharedDomain.Field{Key: "error", Value: err.Error()})
			}
			// Don't fail the handler, notifications are best-effort
		}
	}

	// Send real-time updates to all participants
	if h.realtimeAdapter != nil {
		realtimeEvent := RealtimeEvent{
			Type:  RealtimeEventTypeMessage,
			Topic: RealtimeTopicConversations,
			Payload: map[string]interface{}{
				"conversation_id": conversationID.String(),
				"message_id":      messageID.String(),
				"sender_id":       senderID.String(),
				"preview":         preview,
			},
		}

		if err := h.realtimeAdapter.BroadcastToConversation(ctx, tenantID, conversationID, realtimeEvent); err != nil {
			if h.logger != nil {
				h.logger.Warn("failed to broadcast realtime message",
					sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}
	}

	if h.logger != nil {
		h.logger.Info("message notifications sent",
			sharedDomain.Field{Key: "conversation_id", Value: conversationID.String()},
			sharedDomain.Field{Key: "recipient_count", Value: len(recipientIDs)})
	}

	return nil
}

// RegisterMessageNotificationHandler registers the handler with the event bus
func RegisterMessageNotificationHandler(
	eventBus sharedDomain.EventBus,
	conversationRepo domain.ConversationRepository,
	notificationAdapter NotificationAdapter,
	realtimeAdapter RealtimeAdapter,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) error {
	handler := NewMessageNotificationHandler(conversationRepo, notificationAdapter, realtimeAdapter, logger, inboxStore)

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe message notification handler: %w", err)
	}

	if logger != nil {
		logger.Info("Message notification handler registered",
			sharedDomain.Field{Key: "event_type", Value: handler.GetEventType()})
	}

	return nil
}
