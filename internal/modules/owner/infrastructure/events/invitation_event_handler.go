package events

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	ownerDomain "maagi/internal/modules/owner/domain"
	userDomain "maagi/internal/modules/user/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// InvitationEventHandler handles team invitation events for owner linking
// When an owner portal invitation is accepted, this handler links the owner
// to the newly created user account.
type InvitationEventHandler struct {
	ownerRepo  ownerDomain.OwnerRepository
	logger     sharedDomain.Logger
	pilotPool  *pgxpool.Pool
	inboxStore inbox.Store
}

// NewInvitationEventHandler creates a new invitation event handler
func NewInvitationEventHandler(
	ownerRepo ownerDomain.OwnerRepository,
	logger sharedDomain.Logger,
	pilotPool *pgxpool.Pool,
	inboxStore inbox.Store,
) *InvitationEventHandler {
	return &InvitationEventHandler{
		ownerRepo:  ownerRepo,
		logger:     logger,
		pilotPool:  pilotPool,
		inboxStore: inboxStore,
	}
}

// GetEventType returns the event type this handler processes (implements EventHandler interface)
func (h *InvitationEventHandler) GetEventType() string {
	return "user.invitation.accepted"
}

// Handle processes a team invitation accepted event
// It checks if the invitation was for an owner (has owner_id in metadata)
// and if so, links the owner to the user account.
func (h *InvitationEventHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Type assert to TeamInvitationAcceptedEvent
	acceptedEvent, ok := event.(*userDomain.TeamInvitationAcceptedEvent)
	if !ok {
		// Try to handle as generic event with payload
		return h.handleGenericEvent(ctx, event)
	}

	return h.processInvitationAccepted(ctx, acceptedEvent)
}

// handleGenericEvent handles the event when it comes as a generic event with JSON payload
func (h *InvitationEventHandler) handleGenericEvent(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Get the payload as interface{}
	payloadGetter, ok := event.(interface{ GetPayload() interface{} })
	if !ok {
		h.logger.Debug("event does not implement GetPayload, skipping")
		return nil
	}

	payload := payloadGetter.GetPayload()

	// Try to extract metadata from the payload
	payloadMap, ok := payload.(map[string]interface{})
	if !ok {
		h.logger.Debug("payload is not a map, skipping")
		return nil
	}

	metadata, ok := payloadMap["metadata"].(map[string]interface{})
	if !ok || metadata == nil {
		// No metadata, this is not an owner invitation
		h.logger.Debug("no metadata in payload, skipping")
		return nil
	}

	// Check if this is an owner invitation
	ownerIDStr, ok := metadata["owner_id"].(string)
	if !ok || ownerIDStr == "" {
		// Not an owner invitation, skip
		h.logger.Debug("no owner_id in metadata, skipping")
		return nil
	}

	// Extract other required fields
	userIDStr, ok := payloadMap["user_id"].(string)
	if !ok || userIDStr == "" {
		return fmt.Errorf("user_id not found in invitation accepted event")
	}

	tenantIDStr, ok := payloadMap["tenant_id"].(string)
	if !ok || tenantIDStr == "" {
		return fmt.Errorf("tenant_id not found in invitation accepted event")
	}

	// Parse IDs
	ownerID, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		return fmt.Errorf("invalid owner_id: %w", err)
	}

	userID, err := sharedDomain.ParseID(userIDStr)
	if err != nil {
		return fmt.Errorf("invalid user_id: %w", err)
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		return fmt.Errorf("invalid tenant_id: %w", err)
	}

	return h.linkOwnerToUser(ctx, ownerID, userID, tenantID)
}

// processInvitationAccepted processes a typed TeamInvitationAcceptedEvent
func (h *InvitationEventHandler) processInvitationAccepted(ctx context.Context, event *userDomain.TeamInvitationAcceptedEvent) error {
	// Path 1: Explicit owner_id in metadata (from CreateOwnerInvitation flow)
	if event.Metadata != nil {
		ownerIDStr, ok := event.Metadata["owner_id"].(string)
		if ok && ownerIDStr != "" {
			ownerID, err := sharedDomain.ParseID(ownerIDStr)
			if err != nil {
				return fmt.Errorf("invalid owner_id in metadata: %w", err)
			}
			return h.linkOwnerToUser(ctx, ownerID, event.UserID, event.TenantID)
		}
	}

	// Path 2: Fallback — if this is a property_owner role, try to find and link
	// an orphaned owner record by email + tenant_id. This handles cases where
	// the invitation was sent/resent without owner_id in metadata.
	if event.Role == "property_owner" && event.Email != "" {
		h.logger.Info("no owner_id in metadata for property_owner invitation, attempting email-based lookup",
			sharedDomain.Field{Key: "email", Value: event.Email},
			sharedDomain.Field{Key: "tenant_id", Value: event.TenantID.String()},
		)
		return h.linkOwnerByEmail(ctx, event.Email, event.UserID, event.TenantID)
	}

	h.logger.Debug("no owner_id in metadata and not a property_owner role, skipping owner linking")
	return nil
}

// linkOwnerByEmail finds an owner by email + tenant and links it to the user
func (h *InvitationEventHandler) linkOwnerByEmail(ctx context.Context, email string, userID, tenantID sharedDomain.ID) error {
	return database.RunInTenantTx(ctx, h.pilotPool, tenantID.String(), database.RoleAppUser, func(txCtx context.Context, _ pgx.Tx) error {
		owner, err := h.ownerRepo.GetByEmail(txCtx, tenantID, email)
		if err != nil || owner == nil {
			h.logger.Debug("no owner found by email for linking",
				sharedDomain.Field{Key: "email", Value: email},
				sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			)
			return nil // Not an error — the user may not be an owner in this tenant
		}

		if owner.HasLinkedUser() {
			h.logger.Debug("owner already has linked user",
				sharedDomain.Field{Key: "owner_id", Value: owner.ID.String()},
				sharedDomain.Field{Key: "existing_user_id", Value: owner.UserID.String()},
			)
			return nil
		}

		owner.LinkToUser(userID)
		if err := h.ownerRepo.Update(txCtx, owner); err != nil {
			return fmt.Errorf("failed to update owner with user link: %w", err)
		}

		h.logger.Info("successfully linked owner to user via email fallback",
			sharedDomain.Field{Key: "owner_id", Value: owner.ID.String()},
			sharedDomain.Field{Key: "user_id", Value: userID.String()},
		)
		return nil
	})
}

// linkOwnerToUser links an owner record to a user account
func (h *InvitationEventHandler) linkOwnerToUser(ctx context.Context, ownerID, userID, tenantID sharedDomain.ID) error {
	h.logger.Info("linking owner to user account",
		sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
		sharedDomain.Field{Key: "user_id", Value: userID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
	)

	// Use a tenant-scoped pgx tx for atomicity (Get + Update enlist together).
	return database.RunInTenantTx(ctx, h.pilotPool, tenantID.String(), database.RoleAppUser, func(txCtx context.Context, _ pgx.Tx) error {
		// Get the owner record (note: tenantID comes first in interface)
		owner, err := h.ownerRepo.GetByID(txCtx, tenantID, ownerID)
		if err != nil {
			h.logger.Error("failed to get owner for linking",
				sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			return fmt.Errorf("failed to get owner: %w", err)
		}

		if owner == nil {
			h.logger.Warn("owner not found for linking",
				sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
			)
			return fmt.Errorf("owner not found: %s", ownerID.String())
		}

		// Check if already linked
		if owner.HasLinkedUser() {
			h.logger.Warn("owner already has linked user",
				sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
				sharedDomain.Field{Key: "existing_user_id", Value: owner.UserID.String()},
			)
			return nil // Not an error, just skip
		}

		// Link the owner to the user
		owner.LinkToUser(userID)

		// Save the updated owner
		if err := h.ownerRepo.Update(txCtx, owner); err != nil {
			h.logger.Error("failed to update owner with user link",
				sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			return fmt.Errorf("failed to update owner: %w", err)
		}

		h.logger.Info("successfully linked owner to user",
			sharedDomain.Field{Key: "owner_id", Value: ownerID.String()},
			sharedDomain.Field{Key: "user_id", Value: userID.String()},
		)

		return nil
	})
}

// HandleJSON handles the event when received as JSON bytes (for NATS/messaging)
func (h *InvitationEventHandler) HandleJSON(ctx context.Context, eventType string, payload []byte) error {
	if eventType != "user.invitation.accepted" {
		return nil
	}

	// Parse the JSON payload
	var eventData struct {
		InvitationID string                 `json:"invitation_id"`
		Email        string                 `json:"email"`
		Role         string                 `json:"role"`
		UserID       string                 `json:"user_id"`
		TenantID     string                 `json:"tenant_id"`
		AcceptedAt   string                 `json:"accepted_at"`
		Metadata     map[string]interface{} `json:"metadata"`
	}

	if err := json.Unmarshal(payload, &eventData); err != nil {
		return fmt.Errorf("failed to unmarshal invitation accepted event: %w", err)
	}

	// Check for owner_id in metadata
	if eventData.Metadata == nil {
		h.logger.Debug("no metadata in invitation event, skipping owner linking")
		return nil
	}

	ownerIDStr, ok := eventData.Metadata["owner_id"].(string)
	if !ok || ownerIDStr == "" {
		h.logger.Debug("no owner_id in metadata, skipping owner linking")
		return nil
	}

	// Parse IDs
	ownerID, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		return fmt.Errorf("invalid owner_id: %w", err)
	}

	userID, err := sharedDomain.ParseID(eventData.UserID)
	if err != nil {
		return fmt.Errorf("invalid user_id: %w", err)
	}

	tenantID, err := sharedDomain.ParseID(eventData.TenantID)
	if err != nil {
		return fmt.Errorf("invalid tenant_id: %w", err)
	}

	return h.linkOwnerToUser(ctx, ownerID, userID, tenantID)
}
