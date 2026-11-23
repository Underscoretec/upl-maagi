package events

import (
	"context"
	"encoding/json"
	"fmt"

	engagementDomain "maagi/internal/modules/engagement/domain"
	salesDomain "maagi/internal/modules/sales/domain"
	salesServices "maagi/internal/modules/sales/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// EngagementPausedHandler handles `engagement.paused` events.
// When a sales engagement is paused:
//   - All active/published listings are paused (draft, sold, expired, withdrawn, and already-paused listings are skipped).
//   - All scheduled (not yet confirmed) viewings are cancelled.
//   - Offers are intentionally left untouched — in-progress negotiations may continue per business rules.
type EngagementPausedHandler struct {
	listingService *salesServices.SalesListingService
	viewingService *salesServices.SalesViewingService
	logger         sharedDomain.Logger
	inboxStore     inbox.Store
}

// NewEngagementPausedHandler creates a new EngagementPausedHandler.
func NewEngagementPausedHandler(
	listingService *salesServices.SalesListingService,
	viewingService *salesServices.SalesViewingService,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) *EngagementPausedHandler {
	return &EngagementPausedHandler{
		listingService: listingService,
		viewingService: viewingService,
		logger:         logger,
		inboxStore:     inboxStore,
	}
}

// Handle processes the engagement.paused event.
func (h *EngagementPausedHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "EngagementPausedHandler.Handle"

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
			var pausedEvent engagementDomain.EngagementPausedEvent
			if err := json.Unmarshal(payload, &pausedEvent); err != nil {
				return fmt.Errorf("failed to unmarshal engagement paused event: %w", err)
			}

			// Only handle sales engagements.
			if pausedEvent.EngagementType != "sales" {
				h.logger.Info("Skipping non-sales engagement pause",
					sharedDomain.Field{Key: "engagement_type", Value: pausedEvent.EngagementType},
					sharedDomain.Field{Key: "engagement_id", Value: pausedEvent.EngagementID.String()},
				)
				return nil
			}

			h.logger.Info("Processing sales engagement pause",
				sharedDomain.Field{Key: "engagement_id", Value: pausedEvent.EngagementID.String()},
				sharedDomain.Field{Key: "property_id", Value: pausedEvent.PropertyID.String()},
				sharedDomain.Field{Key: "paused_by", Value: pausedEvent.PausedBy.String()},
			)

			tenantID := pausedEvent.TenantID
			userID := pausedEvent.PausedBy

			if err := h.pauseActiveListings(ctx, tenantID, userID, pausedEvent.EngagementID); err != nil {
				return err
			}

			if err := h.cancelScheduledViewings(ctx, tenantID, userID, pausedEvent.EngagementID); err != nil {
				return err
			}

			h.logger.Info("Sales engagement pause processing complete",
				sharedDomain.Field{Key: "engagement_id", Value: pausedEvent.EngagementID.String()},
			)

			return nil
		},
	)
}

// GetEventType returns the event type this handler subscribes to.
func (h *EngagementPausedHandler) GetEventType() string {
	return "engagement.paused"
}

// pauseActiveListings pauses all listings in an active/published state for the engagement.
// Listings that are draft, sold, expired, withdrawn, or already paused are skipped.
func (h *EngagementPausedHandler) pauseActiveListings(
	ctx context.Context,
	tenantID, userID, engagementID sharedDomain.ID,
) error {
	listings, err := h.listingService.ListByEngagement(ctx, tenantID, engagementID)
	if err != nil {
		return fmt.Errorf("failed to list listings for engagement %s: %w", engagementID.String(), err)
	}

	h.logger.Info("Pausing active listings for engagement",
		sharedDomain.Field{Key: "engagement_id", Value: engagementID.String()},
		sharedDomain.Field{Key: "total_listings", Value: len(listings)},
	)

	var succeeded, skipped, failed int

	for _, listing := range listings {
		status := salesDomain.ListingStatus(listing.Status)
		switch status {
		case salesDomain.ListingStatusDraft,
			salesDomain.ListingStatusPaused,
			salesDomain.ListingStatusSold,
			salesDomain.ListingStatusExpired,
			salesDomain.ListingStatusWithdrawn:
			h.logger.Info("Skipping listing in non-pausable status",
				sharedDomain.Field{Key: "listing_id", Value: listing.ID.String()},
				sharedDomain.Field{Key: "status", Value: listing.Status},
			)
			skipped++
			continue
		}

		// Active (and any other non-terminal) listings are paused.
		if _, err := h.listingService.PauseListing(ctx, tenantID, listing.ID, userID); err != nil {
			h.logger.Error("Failed to pause listing",
				sharedDomain.Field{Key: "listing_id", Value: listing.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			failed++
			continue
		}

		h.logger.Info("Listing paused",
			sharedDomain.Field{Key: "listing_id", Value: listing.ID.String()},
		)
		succeeded++
	}

	h.logger.Info("Listing pause summary",
		sharedDomain.Field{Key: "engagement_id", Value: engagementID.String()},
		sharedDomain.Field{Key: "succeeded", Value: succeeded},
		sharedDomain.Field{Key: "skipped", Value: skipped},
		sharedDomain.Field{Key: "failed", Value: failed},
	)

	return nil
}

// cancelScheduledViewings cancels all viewings that are in the scheduled (not yet confirmed) state.
func (h *EngagementPausedHandler) cancelScheduledViewings(
	ctx context.Context,
	tenantID, userID, engagementID sharedDomain.ID,
) error {
	viewings, err := h.viewingService.ListByEngagement(ctx, tenantID, engagementID)
	if err != nil {
		return fmt.Errorf("failed to list viewings for engagement %s: %w", engagementID.String(), err)
	}

	h.logger.Info("Cancelling scheduled viewings for engagement",
		sharedDomain.Field{Key: "engagement_id", Value: engagementID.String()},
		sharedDomain.Field{Key: "total_viewings", Value: len(viewings)},
	)

	var succeeded, skipped, failed int

	for _, viewing := range viewings {
		// Only cancel viewings that have been scheduled but not yet confirmed.
		if salesDomain.ViewingStatus(viewing.Status) != salesDomain.ViewingStatusScheduled {
			h.logger.Info("Skipping viewing in non-scheduled status",
				sharedDomain.Field{Key: "viewing_id", Value: viewing.ID.String()},
				sharedDomain.Field{Key: "status", Value: viewing.Status},
			)
			skipped++
			continue
		}

		if _, err := h.viewingService.CancelViewing(ctx, tenantID, viewing.ID, userID); err != nil {
			h.logger.Error("Failed to cancel viewing",
				sharedDomain.Field{Key: "viewing_id", Value: viewing.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			failed++
			continue
		}

		h.logger.Info("Viewing cancelled",
			sharedDomain.Field{Key: "viewing_id", Value: viewing.ID.String()},
		)
		succeeded++
	}

	h.logger.Info("Viewing cancellation summary",
		sharedDomain.Field{Key: "engagement_id", Value: engagementID.String()},
		sharedDomain.Field{Key: "succeeded", Value: succeeded},
		sharedDomain.Field{Key: "skipped", Value: skipped},
		sharedDomain.Field{Key: "failed", Value: failed},
	)

	return nil
}
