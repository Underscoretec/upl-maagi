package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	rentalDomain "maagi/internal/modules/rental/domain"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// PortalInviteEventHandler handles lease activation events to send portal invites
// This enables automated renter onboarding when leases are activated
type PortalInviteEventHandler struct {
	renterRepo      rentalDomain.RenterProfileRepository
	emailService    notificationInterfaces.EmailService
	frontendBaseURL string
	logger          sharedDomain.Logger
	inboxStore      inbox.Store
}

// NewPortalInviteEventHandler creates a new portal invite event handler
func NewPortalInviteEventHandler(
	renterRepo rentalDomain.RenterProfileRepository,
	emailService notificationInterfaces.EmailService,
	frontendBaseURL string,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) *PortalInviteEventHandler {
	return &PortalInviteEventHandler{
		renterRepo:      renterRepo,
		emailService:    emailService,
		frontendBaseURL: frontendBaseURL,
		logger:          logger,
		inboxStore:      inboxStore,
	}
}

// HandleLeaseActivated handles the rental.lease.activated event
// Sends portal invites to renters if SendPortalInvite is true
func (h *PortalInviteEventHandler) HandleLeaseActivated(ctx context.Context, event sharedDomain.DomainEvent) error {
	eventID := event.GetEventID().String()
	handlerName := "PortalInviteEventHandler.HandleLeaseActivated"

	if h.logger != nil {
		h.logger.Info("PortalInviteEventHandler received lease.activated event",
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
				return h.processLeaseActivated(ctx, event)
			},
		)
	}

	return h.processLeaseActivated(ctx, event)
}

// processLeaseActivated processes the lease activated event
func (h *PortalInviteEventHandler) processLeaseActivated(ctx context.Context, event sharedDomain.DomainEvent) error {
	tenantID := event.GetTenantID()
	leaseID := event.GetAggregateID()

	// Check if portal invite should be sent
	sendPortalInvite, renterIDs := h.extractPortalInviteInfo(event)
	if !sendPortalInvite {
		if h.logger != nil {
			h.logger.Debug("Portal invite not enabled for this lease activation",
				sharedDomain.Field{Key: "lease_id", Value: leaseID.String()})
		}
		return nil
	}

	if len(renterIDs) == 0 {
		if h.logger != nil {
			h.logger.Debug("No renter IDs in lease activation event, skipping portal invites",
				sharedDomain.Field{Key: "lease_id", Value: leaseID.String()})
		}
		return nil
	}

	// Send portal invite to each renter
	successCount := 0
	failCount := 0
	for _, renterID := range renterIDs {
		if err := h.sendPortalInvite(ctx, renterID, tenantID, leaseID); err != nil {
			if h.logger != nil {
				h.logger.Error("Failed to send portal invite to renter",
					sharedDomain.Field{Key: "renter_id", Value: renterID.String()},
					sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
			}
			failCount++
			// Continue with other renters even if one fails
			continue
		}
		successCount++
	}

	if h.logger != nil {
		h.logger.Info("Portal invite processing completed",
			sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
			sharedDomain.Field{Key: "success_count", Value: successCount},
			sharedDomain.Field{Key: "fail_count", Value: failCount})
	}

	return nil
}

// sendPortalInvite sends a portal invite to a specific renter
func (h *PortalInviteEventHandler) sendPortalInvite(ctx context.Context, renterID, tenantID, leaseID sharedDomain.ID) error {
	// Get the renter profile
	renter, err := h.renterRepo.GetByIDWithTenant(ctx, renterID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to find renter: %w", err)
	}

	// Skip if renter already has a user ID (already activated)
	if renter.UserID != nil && !renter.UserID.IsEmpty() {
		if h.logger != nil {
			h.logger.Debug("Renter already has user account, skipping portal invite",
				sharedDomain.Field{Key: "renter_id", Value: renterID.String()},
				sharedDomain.Field{Key: "user_id", Value: renter.UserID.String()})
		}
		return nil
	}

	// Generate or use existing invitation token
	inviteToken := renter.InvitationToken
	if inviteToken == "" {
		// Generate a new invitation token
		inviteToken = sharedDomain.NewID().String()
		renter.InvitationToken = inviteToken
		renter.InvitationStatus = "pending"

		// Save the renter with the new token
		if err := h.renterRepo.Update(ctx, renter); err != nil {
			return fmt.Errorf("failed to save renter invitation token: %w", err)
		}
	}

	// Build the portal invite URL
	portalInviteURL := fmt.Sprintf("%s/portal/activate?token=%s", h.frontendBaseURL, inviteToken)

	// Prepare email data
	emailData := map[string]interface{}{
		"FirstName":       renter.FirstName,
		"LastName":        renter.LastName,
		"Email":           renter.Email,
		"ActivationLink":  portalInviteURL,
		"InvitationToken": inviteToken,
		"LeaseID":         leaseID.String(),
	}

	// Determine the language for localized templates
	// Note: Renter doesn't have a PreferredLanguage field, using default
	language := "en"

	// Send the email using the localized template
	subject := "Welcome to Your Renter Portal"
	if language == "fr" {
		subject = "Bienvenue sur votre portail locataire"
	}

	resp, err := h.emailService.SendLocalizedTemplatedEmail(
		ctx,
		"renter_portal_invite",
		language,
		subject,
		renter.Email,
		emailData,
	)
	if err != nil {
		return fmt.Errorf("failed to send portal invite email: %w", err)
	}

	if h.logger != nil {
		h.logger.Info("Portal invite email sent successfully",
			sharedDomain.Field{Key: "renter_id", Value: renterID.String()},
			sharedDomain.Field{Key: "email", Value: renter.Email},
			sharedDomain.Field{Key: "message_id", Value: resp.MessageID},
			sharedDomain.Field{Key: "language", Value: language})
	}

	return nil
}

// extractPortalInviteInfo extracts portal invite flag and renter IDs from the event
func (h *PortalInviteEventHandler) extractPortalInviteInfo(event sharedDomain.DomainEvent) (bool, []sharedDomain.ID) {
	var sendPortalInvite bool
	var renterIDs []sharedDomain.ID

	// Try typed LeaseActivatedEvent
	if leaseEvent, ok := event.GetPayload().(rentalDomain.LeaseActivatedEvent); ok {
		return leaseEvent.SendPortalInvite, leaseEvent.RenterIDs
	}

	// Try pointer type
	if leaseEvent, ok := event.GetPayload().(*rentalDomain.LeaseActivatedEvent); ok {
		return leaseEvent.SendPortalInvite, leaseEvent.RenterIDs
	}

	// Try generic map payload
	eventData, ok := event.GetPayload().(map[string]interface{})
	if !ok {
		return false, renterIDs
	}

	// Extract send_portal_invite flag
	if sendInvite, ok := eventData["send_portal_invite"].(bool); ok {
		sendPortalInvite = sendInvite
	}

	// Extract renter_ids array
	renterIDsInterface, ok := eventData["renter_ids"].([]interface{})
	if !ok {
		return sendPortalInvite, renterIDs
	}

	for _, idInterface := range renterIDsInterface {
		idStr, ok := idInterface.(string)
		if !ok {
			continue
		}
		id, err := sharedDomain.ParseID(idStr)
		if err != nil {
			continue
		}
		renterIDs = append(renterIDs, id)
	}

	return sendPortalInvite, renterIDs
}

// GetEventType returns the event type this handler processes
func (h *PortalInviteEventHandler) GetEventType() string {
	return "rental.lease.activated"
}

// RegisterPortalInviteEventHandler registers the handler with the event bus
func RegisterPortalInviteEventHandler(
	eventBus sharedDomain.EventBus,
	renterRepo rentalDomain.RenterProfileRepository,
	emailService notificationInterfaces.EmailService,
	frontendBaseURL string,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) error {
	handler := NewPortalInviteEventHandler(renterRepo, emailService, frontendBaseURL, logger, inboxStore)

	// Subscribe to lease activated event
	if err := eventBus.Subscribe(handler.GetEventType(), &PortalInviteSubscriber{handler: handler}); err != nil {
		return fmt.Errorf("failed to subscribe to lease.activated: %w", err)
	}

	if logger != nil {
		logger.Info("PortalInviteEventHandler registered",
			sharedDomain.Field{Key: "event_type", Value: handler.GetEventType()})
	}

	return nil
}

// PortalInviteSubscriber wraps the handler for lease activated events
type PortalInviteSubscriber struct {
	handler *PortalInviteEventHandler
}

// Handle implements the event handler interface
func (s *PortalInviteSubscriber) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	return s.handler.HandleLeaseActivated(ctx, event)
}

// GetEventType implements the EventHandler interface
func (s *PortalInviteSubscriber) GetEventType() string {
	return s.handler.GetEventType()
}
