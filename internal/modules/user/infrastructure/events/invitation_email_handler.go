package events

import (
	"context"
	"encoding/json"
	"fmt"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// InvitationEmailService defines the interface for sending invitation emails
type InvitationEmailService interface {
	SendInvitationEmail(ctx context.Context, email, invitationURL, inviterName, agencyName, roleName, locale string) error
}

// TenantLanguageLookup provides tenant locale lookup without importing the tenant module directly
type TenantLanguageLookup interface {
	GetPrimaryLanguage(ctx context.Context, tenantID domain.ID) (string, error)
	GetTenantName(ctx context.Context, tenantID domain.ID) (string, error)
}

// InvitationEmailHandler handles TeamInvitationCreated events and sends invitation emails
// Uses inbox pattern for idempotent event processing
type InvitationEmailHandler struct {
	emailService InvitationEmailService
	tenantLookup TenantLanguageLookup // Optional: for tenant-level language fallback
	logger       domain.Logger
	inboxStore   inbox.Store
}

// NewInvitationEmailHandler creates a new invitation email handler
func NewInvitationEmailHandler(emailService InvitationEmailService, logger domain.Logger, inboxStore inbox.Store) *InvitationEmailHandler {
	return &InvitationEmailHandler{
		emailService: emailService,
		logger:       logger,
		inboxStore:   inboxStore,
	}
}

// SetTenantLanguageLookup sets the optional tenant language lookup for locale fallback
func (h *InvitationEmailHandler) SetTenantLanguageLookup(lookup TenantLanguageLookup) {
	h.tenantLookup = lookup
}

// Handle processes TeamInvitationCreated events using inbox pattern for idempotency
func (h *InvitationEmailHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "InvitationEmailHandler.Handle"

	// DEBUG: Log the incoming event ID for troubleshooting duplicate emails
	h.logger.Info("InvitationEmailHandler received event",
		domain.Field{Key: "event_id", Value: messageID},
		domain.Field{Key: "event_type", Value: event.GetEventType()},
		domain.Field{Key: "aggregate_id", Value: event.GetAggregateID().String()})

	// Marshal payload to JSON for inbox storage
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
			h.logger.Info("Processing team invitation created event for email sending",
				domain.Field{Key: "event_id", Value: event.GetEventID().String()},
				domain.Field{Key: "event_type", Value: event.GetEventType()})

			// Extract invitation details from payload
			payloadMap, ok := event.GetPayload().(map[string]interface{})
			if !ok {
				// Try JSON unmarshal approach
				payloadBytes, err := json.Marshal(event.GetPayload())
				if err != nil {
					return fmt.Errorf("failed to marshal payload: %w", err)
				}
				if err := json.Unmarshal(payloadBytes, &payloadMap); err != nil {
					return fmt.Errorf("failed to unmarshal payload: %w", err)
				}
			}

			email, _ := payloadMap["email"].(string)
			invitationURL, _ := payloadMap["invitation_url"].(string)
			inviterName, _ := payloadMap["inviter_name"].(string)
			tenantName, _ := payloadMap["tenant_name"].(string)
			roleName, _ := payloadMap["role"].(string)
			locale, _ := payloadMap["locale"].(string)
			tenantIDStr, _ := payloadMap["tenant_id"].(string)

			if email == "" || invitationURL == "" {
				h.logger.Error("Missing required fields in invitation event",
					domain.Field{Key: "email", Value: email},
					domain.Field{Key: "invitation_url", Value: invitationURL})
				return fmt.Errorf("missing required fields: email=%s, invitation_url=%s", email, invitationURL)
			}

			// Default values
			if inviterName == "" {
				inviterName = "MAAGI Team"
			}
			if roleName == "" {
				roleName = "Team Member"
			}

			// Resolve tenant name and locale from tenant lookup if available
			if h.tenantLookup != nil && tenantIDStr != "" {
				if tenantID, err := domain.ParseID(tenantIDStr); err == nil {
					// Resolve tenant name if not provided or still a placeholder
					if tenantName == "" || tenantName == "Your Organization" {
						if name, err := h.tenantLookup.GetTenantName(ctx, tenantID); err == nil && name != "" {
							tenantName = name
						}
					}
					// If no explicit locale, fall back to tenant's primary language
					if locale == "" {
						if tenantLang, err := h.tenantLookup.GetPrimaryLanguage(ctx, tenantID); err == nil && tenantLang != "" {
							locale = tenantLang
							h.logger.Info("Using tenant primary language for invitation email",
								domain.Field{Key: "email", Value: email},
								domain.Field{Key: "locale", Value: locale},
								domain.Field{Key: "tenant_id", Value: tenantIDStr})
						}
					}
				}
			}
			if tenantName == "" {
				tenantName = "Your Organization"
			}

			// Send the invitation email
			if err := h.emailService.SendInvitationEmail(ctx, email, invitationURL, inviterName, tenantName, roleName, locale); err != nil {
				h.logger.Error("Failed to send invitation email",
					domain.Field{Key: "email", Value: email},
					domain.Field{Key: "error", Value: err.Error()})
				return fmt.Errorf("failed to send invitation email: %w", err)
			}

			h.logger.Info("Invitation email sent successfully",
				domain.Field{Key: "email", Value: email},
				domain.Field{Key: "inviter_name", Value: inviterName})

			return nil
		},
	)
}

// GetEventType returns the event type this handler processes
func (h *InvitationEmailHandler) GetEventType() string {
	return "user.invitation.created"
}

// RegisterInvitationEmailHandler registers the invitation email handler with the event bus
// Optional tenantLookup provides tenant-level locale fallback for invitation emails
func RegisterInvitationEmailHandler(eventBus domain.EventBus, emailService InvitationEmailService, logger domain.Logger, inboxStore inbox.Store, tenantLookup ...TenantLanguageLookup) error {
	handler := NewInvitationEmailHandler(emailService, logger, inboxStore)
	if len(tenantLookup) > 0 && tenantLookup[0] != nil {
		handler.SetTenantLanguageLookup(tenantLookup[0])
	}

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe invitation email handler: %w", err)
	}

	if logger != nil {
		logger.Info("Invitation email handler registered",
			domain.Field{Key: "event_type", Value: handler.GetEventType()})
	}

	return nil
}
