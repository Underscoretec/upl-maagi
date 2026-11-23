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

// EngagementClosedHandler handles `engagement.closed` events.
// When a sales engagement is closed:
//   - All non-terminal listings (active, paused, draft) are withdrawn.
//   - All future viewings (scheduled and confirmed) are cancelled.
//   - All pending and countered offers are rejected.
//   - Accepted offers are contractual obligations and must not be altered.
type EngagementClosedHandler struct {
	listingService *salesServices.SalesListingService
	viewingService *salesServices.SalesViewingService
	offerService   *salesServices.SalesOfferService
	logger         sharedDomain.Logger
	inboxStore     inbox.Store
}

// NewEngagementClosedHandler creates a new EngagementClosedHandler.
func NewEngagementClosedHandler(
	listingService *salesServices.SalesListingService,
	viewingService *salesServices.SalesViewingService,
	offerService *salesServices.SalesOfferService,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) *EngagementClosedHandler {
	return &EngagementClosedHandler{
		listingService: listingService,
		viewingService: viewingService,
		offerService:   offerService,
		logger:         logger,
		inboxStore:     inboxStore,
	}
}

// Handle processes the engagement.closed event.
func (h *EngagementClosedHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "EngagementClosedHandler.Handle"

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
			var closedEvent engagementDomain.EngagementClosedEvent
			if err := json.Unmarshal(payload, &closedEvent); err != nil {
				return fmt.Errorf("failed to unmarshal engagement closed event: %w", err)
			}

			// Only handle sales engagements.
			if closedEvent.EngagementType != "sales" {
				h.logger.Info("Skipping non-sales engagement closure",
					sharedDomain.Field{Key: "engagement_type", Value: closedEvent.EngagementType},
					sharedDomain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
				)
				return nil
			}

			h.logger.Info("Processing sales engagement closure",
				sharedDomain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
				sharedDomain.Field{Key: "property_id", Value: closedEvent.PropertyID.String()},
				sharedDomain.Field{Key: "closed_by", Value: closedEvent.ClosedBy.String()},
			)

			tenantID := closedEvent.TenantID
			userID := closedEvent.ClosedBy

			if err := h.withdrawNonTerminalListings(ctx, tenantID, userID, closedEvent.EngagementID); err != nil {
				return err
			}

			if err := h.cancelFutureViewings(ctx, tenantID, userID, closedEvent.EngagementID); err != nil {
				return err
			}

			if err := h.rejectOpenOffers(ctx, tenantID, userID, closedEvent.EngagementID); err != nil {
				return err
			}

			h.logger.Info("Sales engagement closure processing complete",
				sharedDomain.Field{Key: "engagement_id", Value: closedEvent.EngagementID.String()},
			)

			return nil
		},
	)
}

// GetEventType returns the event type this handler subscribes to.
func (h *EngagementClosedHandler) GetEventType() string {
	return "engagement.closed"
}

// withdrawNonTerminalListings withdraws all listings that have not yet reached a terminal state
// (active, paused, draft). Sold, expired, and already-withdrawn listings are skipped.
func (h *EngagementClosedHandler) withdrawNonTerminalListings(
	ctx context.Context,
	tenantID, userID, engagementID sharedDomain.ID,
) error {
	listings, err := h.listingService.ListByEngagement(ctx, tenantID, engagementID)
	if err != nil {
		return fmt.Errorf("failed to list listings for engagement %s: %w", engagementID.String(), err)
	}

	h.logger.Info("Withdrawing non-terminal listings for engagement",
		sharedDomain.Field{Key: "engagement_id", Value: engagementID.String()},
		sharedDomain.Field{Key: "total_listings", Value: len(listings)},
	)

	var succeeded, skipped, failed int

	for _, listing := range listings {
		status := salesDomain.ListingStatus(listing.Status)
		switch status {
		case salesDomain.ListingStatusSold,
			salesDomain.ListingStatusExpired,
			salesDomain.ListingStatusWithdrawn:
			h.logger.Info("Skipping listing already in terminal status",
				sharedDomain.Field{Key: "listing_id", Value: listing.ID.String()},
				sharedDomain.Field{Key: "status", Value: listing.Status},
			)
			skipped++
			continue
		}

		// Active, paused, and draft listings are withdrawn.
		if _, err := h.listingService.WithdrawListing(ctx, tenantID, listing.ID, userID); err != nil {
			h.logger.Error("Failed to withdraw listing",
				sharedDomain.Field{Key: "listing_id", Value: listing.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			failed++
			continue
		}

		h.logger.Info("Listing withdrawn",
			sharedDomain.Field{Key: "listing_id", Value: listing.ID.String()},
		)
		succeeded++
	}

	h.logger.Info("Listing withdrawal summary",
		sharedDomain.Field{Key: "engagement_id", Value: engagementID.String()},
		sharedDomain.Field{Key: "succeeded", Value: succeeded},
		sharedDomain.Field{Key: "skipped", Value: skipped},
		sharedDomain.Field{Key: "failed", Value: failed},
	)

	return nil
}

// cancelFutureViewings cancels all viewings that are still scheduled or confirmed.
// Completed, cancelled, and no-show viewings are skipped.
func (h *EngagementClosedHandler) cancelFutureViewings(
	ctx context.Context,
	tenantID, userID, engagementID sharedDomain.ID,
) error {
	viewings, err := h.viewingService.ListByEngagement(ctx, tenantID, engagementID)
	if err != nil {
		return fmt.Errorf("failed to list viewings for engagement %s: %w", engagementID.String(), err)
	}

	h.logger.Info("Cancelling future viewings for engagement",
		sharedDomain.Field{Key: "engagement_id", Value: engagementID.String()},
		sharedDomain.Field{Key: "total_viewings", Value: len(viewings)},
	)

	var succeeded, skipped, failed int

	for _, viewing := range viewings {
		status := salesDomain.ViewingStatus(viewing.Status)
		switch status {
		case salesDomain.ViewingStatusCompleted,
			salesDomain.ViewingStatusCancelled,
			salesDomain.ViewingStatusNoShow:
			h.logger.Info("Skipping viewing already in terminal status",
				sharedDomain.Field{Key: "viewing_id", Value: viewing.ID.String()},
				sharedDomain.Field{Key: "status", Value: viewing.Status},
			)
			skipped++
			continue
		}

		// Scheduled and confirmed viewings are cancelled.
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

// rejectOpenOffers rejects all offers in a pending or countered state.
// Accepted offers are contractual obligations and must not be altered.
// Rejected, withdrawn, and expired offers are skipped.
func (h *EngagementClosedHandler) rejectOpenOffers(
	ctx context.Context,
	tenantID, userID, engagementID sharedDomain.ID,
) error {
	offers, err := h.offerService.ListByEngagement(ctx, tenantID, engagementID)
	if err != nil {
		return fmt.Errorf("failed to list offers for engagement %s: %w", engagementID.String(), err)
	}

	h.logger.Info("Rejecting open offers for engagement",
		sharedDomain.Field{Key: "engagement_id", Value: engagementID.String()},
		sharedDomain.Field{Key: "total_offers", Value: len(offers)},
	)

	var succeeded, skipped, failed int

	for _, offer := range offers {
		status := salesDomain.OfferStatus(offer.Status)
		switch status {
		case salesDomain.OfferStatusAccepted:
			// Accepted offers are binding contractual obligations — do not reject.
			h.logger.Info("Skipping accepted offer (contractual obligation)",
				sharedDomain.Field{Key: "offer_id", Value: offer.ID.String()},
			)
			skipped++
			continue
		case salesDomain.OfferStatusRejected,
			salesDomain.OfferStatusWithdrawn,
			salesDomain.OfferStatusExpired:
			h.logger.Info("Skipping offer already in terminal status",
				sharedDomain.Field{Key: "offer_id", Value: offer.ID.String()},
				sharedDomain.Field{Key: "status", Value: offer.Status},
			)
			skipped++
			continue
		}

		// Pending and countered offers are rejected.
		if _, err := h.offerService.RejectOffer(ctx, tenantID, offer.ID, userID); err != nil {
			h.logger.Error("Failed to reject offer",
				sharedDomain.Field{Key: "offer_id", Value: offer.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			failed++
			continue
		}

		h.logger.Info("Offer rejected",
			sharedDomain.Field{Key: "offer_id", Value: offer.ID.String()},
		)
		succeeded++
	}

	h.logger.Info("Offer rejection summary",
		sharedDomain.Field{Key: "engagement_id", Value: engagementID.String()},
		sharedDomain.Field{Key: "succeeded", Value: succeeded},
		sharedDomain.Field{Key: "skipped", Value: skipped},
		sharedDomain.Field{Key: "failed", Value: failed},
	)

	return nil
}
