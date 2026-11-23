package events

import (
	"context"
	"encoding/json"
	"fmt"

	"maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// AnnouncementDeliveryHandler handles AnnouncementPublished events and triggers delivery
type AnnouncementDeliveryHandler struct {
	announcementRepo    domain.AnnouncementRepository
	notificationAdapter NotificationAdapter
	realtimeAdapter     RealtimeAdapter
	logger             sharedDomain.Logger
	inboxStore         inbox.Store
}

// NewAnnouncementDeliveryHandler creates a new announcement delivery handler
func NewAnnouncementDeliveryHandler(
	announcementRepo domain.AnnouncementRepository,
	notificationAdapter NotificationAdapter,
	realtimeAdapter RealtimeAdapter,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) *AnnouncementDeliveryHandler {
	return &AnnouncementDeliveryHandler{
		announcementRepo:    announcementRepo,
		notificationAdapter: notificationAdapter,
		realtimeAdapter:     realtimeAdapter,
		logger:             logger,
		inboxStore:         inboxStore,
	}
}

// GetEventType returns the event type this handler processes
func (h *AnnouncementDeliveryHandler) GetEventType() string {
	return "messaging.announcement.published"
}

// Handle processes AnnouncementPublished events
func (h *AnnouncementDeliveryHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	eventID := event.GetEventID().String()
	handlerName := "AnnouncementDeliveryHandler.Handle"

	if h.logger != nil {
		h.logger.Info("AnnouncementDeliveryHandler received event",
			sharedDomain.Field{Key: "event_id", Value: eventID},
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
			eventID,
			handlerName,
			event.GetEventType(),
			payload,
			func(ctx context.Context) error {
				return h.processAnnouncementPublished(ctx, event)
			},
		)
	}

	return h.processAnnouncementPublished(ctx, event)
}

// processAnnouncementPublished handles the announcement published event logic
func (h *AnnouncementDeliveryHandler) processAnnouncementPublished(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Type assert to AnnouncementPublishedEvent
	_, ok := event.(*domain.AnnouncementPublishedEvent)
	if !ok {
		// Try to handle as generic event
		return h.handleGenericAnnouncementEvent(ctx, event)
	}

	// Get announcement details from repository (event doesn't contain title/priority)
	announcementID := event.GetAggregateID()
	tenantID := event.GetTenantID()

	ann, err := h.announcementRepo.GetByID(ctx, announcementID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get announcement: %w", err)
	}

	return h.deliverAnnouncement(ctx, announcementID, tenantID, ann.Title, ann.Priority)
}

// handleGenericAnnouncementEvent handles the event when it comes as a generic payload
func (h *AnnouncementDeliveryHandler) handleGenericAnnouncementEvent(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Use the event's standard methods to get IDs
	announcementID := event.GetAggregateID()
	tenantID := event.GetTenantID()

	// Validate IDs
	if announcementID.IsEmpty() {
		return fmt.Errorf("announcement_id is empty in event")
	}
	if tenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is empty in event")
	}

	// Get announcement from repository to get full details
	ann, err := h.announcementRepo.GetByID(ctx, announcementID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get announcement: %w", err)
	}

	return h.deliverAnnouncement(ctx, announcementID, tenantID, ann.Title, ann.Priority)
}

// deliverAnnouncement delivers the announcement to target audience
func (h *AnnouncementDeliveryHandler) deliverAnnouncement(ctx context.Context, announcementID, tenantID sharedDomain.ID, title string, priority domain.AnnouncementPriority) error {
	// Get the full announcement for delivery channels and target audience
	ann, err := h.announcementRepo.GetByID(ctx, announcementID, tenantID)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("failed to get announcement for delivery",
				sharedDomain.Field{Key: "announcement_id", Value: announcementID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to get announcement: %w", err)
	}

	// Send notifications through each configured channel
	if h.notificationAdapter != nil && len(ann.DeliveryChannels) > 0 {
		notifReq := AnnouncementNotificationRequest{
			AnnouncementID:     announcementID,
			TenantID:           tenantID,
			Title:              title,
			Priority:           priority,
			Channels:           ann.DeliveryChannels,
			RequiresAck:        ann.RequiresAcknowledgment,
			TargetAudienceType: string(ann.TargetAudience.Type),
		}

		// Extract recipient IDs from target audience if specified (for custom/specific users)
		if len(ann.TargetAudience.UserIDs) > 0 {
			notifReq.RecipientIDs = parseUserIDs(ann.TargetAudience.UserIDs)
		}

		// Extract property IDs from target audience if specified (for specific_properties)
		if len(ann.TargetAudience.PropertyIDs) > 0 {
			notifReq.PropertyIDs = ann.TargetAudience.PropertyIDs
		}

		if err := h.notificationAdapter.SendAnnouncementNotification(ctx, notifReq); err != nil {
			if h.logger != nil {
				h.logger.Warn("failed to send announcement notification",
					sharedDomain.Field{Key: "announcement_id", Value: announcementID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
			}
			// Don't fail the handler, notifications are best-effort
		}
	}

	// Broadcast real-time update
	if h.realtimeAdapter != nil {
		realtimeEvent := RealtimeEvent{
			Type:  RealtimeEventTypeAnnouncementPublished,
			Topic: RealtimeTopicAnnouncements,
			Payload: map[string]interface{}{
				"announcement_id": announcementID.String(),
				"title":           title,
				"priority":        string(priority),
				"requires_ack":    ann.RequiresAcknowledgment,
			},
		}

		// If targeted, broadcast only to specific users; otherwise broadcast to tenant
		if len(ann.TargetAudience.UserIDs) > 0 {
			for _, userIDStr := range ann.TargetAudience.UserIDs {
				userID, err := sharedDomain.ParseID(userIDStr)
				if err != nil {
					if h.logger != nil {
						h.logger.Warn("invalid user ID in target audience",
							sharedDomain.Field{Key: "user_id", Value: userIDStr},
							sharedDomain.Field{Key: "error", Value: err.Error()})
					}
					continue
				}
				if err := h.realtimeAdapter.BroadcastToUser(ctx, tenantID, userID, realtimeEvent); err != nil {
					if h.logger != nil {
						h.logger.Warn("failed to broadcast announcement to user",
							sharedDomain.Field{Key: "user_id", Value: userIDStr},
							sharedDomain.Field{Key: "error", Value: err.Error()})
					}
				}
			}
		} else {
			// Broadcast to entire tenant
			if err := h.realtimeAdapter.BroadcastToTenant(ctx, tenantID, realtimeEvent); err != nil {
				if h.logger != nil {
					h.logger.Warn("failed to broadcast announcement to tenant",
						sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
						sharedDomain.Field{Key: "error", Value: err.Error()})
				}
			}
		}
	}

	if h.logger != nil {
		h.logger.Info("announcement delivered",
			sharedDomain.Field{Key: "announcement_id", Value: announcementID.String()},
			sharedDomain.Field{Key: "channels", Value: len(ann.DeliveryChannels)})
	}

	return nil
}

// parseUserIDs converts string user IDs to domain.ID
func parseUserIDs(userIDStrings []string) []sharedDomain.ID {
	var ids []sharedDomain.ID
	for _, idStr := range userIDStrings {
		id, err := sharedDomain.ParseID(idStr)
		if err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

// RegisterAnnouncementDeliveryHandler registers the handler with the event bus
func RegisterAnnouncementDeliveryHandler(
	eventBus sharedDomain.EventBus,
	announcementRepo domain.AnnouncementRepository,
	notificationAdapter NotificationAdapter,
	realtimeAdapter RealtimeAdapter,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) error {
	handler := NewAnnouncementDeliveryHandler(announcementRepo, notificationAdapter, realtimeAdapter, logger, inboxStore)

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe announcement delivery handler: %w", err)
	}

	if logger != nil {
		logger.Info("Announcement delivery handler registered",
			sharedDomain.Field{Key: "event_type", Value: handler.GetEventType()})
	}

	return nil
}
