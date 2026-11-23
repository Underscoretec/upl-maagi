package events

import (
	"context"
	"encoding/json"
	"fmt"

	engagementDomain "maagi/internal/modules/engagement/domain"
	salesServices "maagi/internal/modules/sales/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// EngagementActivatedHandler handles `engagement.activated` events.
// When a sales engagement is activated, it auto-creates a draft listing.
type EngagementActivatedHandler struct {
	listingService *salesServices.SalesListingService
	logger         sharedDomain.Logger
	inboxStore     inbox.Store
}

// NewEngagementActivatedHandler creates a new EngagementActivatedHandler.
func NewEngagementActivatedHandler(
	listingService *salesServices.SalesListingService,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) *EngagementActivatedHandler {
	return &EngagementActivatedHandler{
		listingService: listingService,
		logger:         logger,
		inboxStore:     inboxStore,
	}
}

// Handle processes the engagement.activated event.
func (h *EngagementActivatedHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "EngagementActivatedHandler.Handle"

	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.GetTenantID().String(),
		messageID,
		handlerName,
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			// Extract event data
			var activatedEvent engagementDomain.EngagementActivatedEvent
			if err := json.Unmarshal(payload, &activatedEvent); err != nil {
				return fmt.Errorf("failed to unmarshal engagement activated event: %w", err)
			}

			// Only handle sales engagements
			if activatedEvent.EngagementType != "sales" {
				h.logger.Info("Skipping non-sales engagement activation",
					sharedDomain.Field{Key: "engagement_type", Value: activatedEvent.EngagementType},
					sharedDomain.Field{Key: "engagement_id", Value: activatedEvent.EngagementID.String()},
				)
				return nil
			}

			h.logger.Info("Processing sales engagement activation — auto-creating draft listing",
				sharedDomain.Field{Key: "engagement_id", Value: activatedEvent.EngagementID.String()},
				sharedDomain.Field{Key: "property_id", Value: activatedEvent.PropertyID.String()},
			)

			tenantID := activatedEvent.TenantID
			userID := activatedEvent.ActivatedBy

			// Check if a listing already exists for this engagement
			existing, err := h.listingService.ListByEngagement(ctx, tenantID, activatedEvent.EngagementID)
			if err != nil {
				h.logger.Error("Failed to check existing listings",
					sharedDomain.Field{Key: "error", Value: err.Error()},
				)
				return fmt.Errorf("failed to check existing listings: %w", err)
			}

			if len(existing) > 0 {
				h.logger.Info("Listing already exists for engagement, skipping auto-creation",
					sharedDomain.Field{Key: "engagement_id", Value: activatedEvent.EngagementID.String()},
					sharedDomain.Field{Key: "listing_count", Value: len(existing)},
				)
				return nil
			}

			// Auto-create a draft listing
			req := salesServices.CreateListingRequest{
				PropertyID:   activatedEvent.PropertyID,
				EngagementID: activatedEvent.EngagementID,
				ListingType:  "sale",
				Title:        "Draft listing",
			}

			listing, err := h.listingService.CreateListing(ctx, tenantID, userID, req)
			if err != nil {
				h.logger.Error("Failed to auto-create draft listing",
					sharedDomain.Field{Key: "error", Value: err.Error()},
				)
				return fmt.Errorf("failed to auto-create draft listing: %w", err)
			}

			h.logger.Info("Draft listing auto-created for sales engagement",
				sharedDomain.Field{Key: "listing_id", Value: listing.ID.String()},
				sharedDomain.Field{Key: "engagement_id", Value: activatedEvent.EngagementID.String()},
			)

			return nil
		},
	)
}

// GetEventType returns the event type this handler subscribes to.
func (h *EngagementActivatedHandler) GetEventType() string {
	return "engagement.activated"
}
