package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	authEmail "maagi/internal/modules/auth/infrastructure/email"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// PasswordResetRequestedEventPayload represents the event payload structure
type PasswordResetRequestedEventPayload struct {
	UserID    string `json:"user_id"`
	TenantID  string `json:"tenant_id"`
	Email     string `json:"email"`
	ResetURL  string `json:"reset_url"`
	ExpiresAt string `json:"expires_at"`
	Language  string `json:"language"`
	FirstName string `json:"first_name"`
}

// PasswordResetCompletedEventPayload represents the completion event payload
type PasswordResetCompletedEventPayload struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	Email    string `json:"email"`
}

// PasswordResetRequestedHandler handles the user.password_reset_requested event
// Implements the EventHandler interface for proper event bus subscription
type PasswordResetRequestedHandler struct {
	emailService *authEmail.PasswordResetEmailService
	logger       sharedDomain.Logger
	inboxStore   inbox.Store
}

// NewPasswordResetRequestedHandler creates a new password reset requested handler
func NewPasswordResetRequestedHandler(
	emailService *authEmail.PasswordResetEmailService,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) *PasswordResetRequestedHandler {
	return &PasswordResetRequestedHandler{
		emailService: emailService,
		logger:       logger,
		inboxStore:   inboxStore,
	}
}

// Handle implements the EventHandler interface
func (h *PasswordResetRequestedHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	eventID := event.GetEventID().String()
	handlerName := "PasswordResetRequestedHandler.Handle"

	h.logger.Info("PasswordResetRequestedHandler received event",
		sharedDomain.Field{Key: "event_id", Value: eventID},
		sharedDomain.Field{Key: "event_type", Value: event.GetEventType()})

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
				return h.processPasswordResetRequested(ctx, event)
			},
		)
	}

	return h.processPasswordResetRequested(ctx, event)
}

// GetEventType implements the EventHandler interface
func (h *PasswordResetRequestedHandler) GetEventType() string {
	return "user.password_reset_requested"
}

// processPasswordResetRequested processes the password reset requested event
func (h *PasswordResetRequestedHandler) processPasswordResetRequested(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Extract payload
	payloadMap, ok := event.GetPayload().(map[string]interface{})
	if !ok {
		h.logger.Error("Invalid payload type for password reset event",
			sharedDomain.Field{Key: "event_id", Value: event.GetEventID().String()})
		return fmt.Errorf("invalid payload type: expected map[string]interface{}")
	}

	// Parse the payload
	email, _ := payloadMap["email"].(string)
	resetURL, _ := payloadMap["reset_url"].(string)
	expiresAtStr, _ := payloadMap["expires_at"].(string)
	language, _ := payloadMap["language"].(string)
	firstName, _ := payloadMap["first_name"].(string)

	if email == "" {
		h.logger.Error("Missing email in password reset event",
			sharedDomain.Field{Key: "event_id", Value: event.GetEventID().String()})
		return fmt.Errorf("missing email in event payload")
	}

	if resetURL == "" {
		h.logger.Error("Missing reset URL in password reset event",
			sharedDomain.Field{Key: "event_id", Value: event.GetEventID().String()})
		return fmt.Errorf("missing reset_url in event payload")
	}

	// Parse expiration time
	var expiresAt time.Time
	if expiresAtStr != "" {
		parsedTime, err := time.Parse(time.RFC3339, expiresAtStr)
		if err != nil {
			h.logger.Warn("Failed to parse expires_at, using default",
				sharedDomain.Field{Key: "expires_at", Value: expiresAtStr},
				sharedDomain.Field{Key: "error", Value: err.Error()})
			// Use current time + 1 hour as fallback
			expiresAt = time.Now().UTC().Add(time.Hour)
		} else {
			expiresAt = parsedTime
		}
	} else {
		expiresAt = time.Now().UTC().Add(time.Hour)
	}

	// Default language to English if not specified
	if language == "" {
		language = "en"
	}

	h.logger.Info("Sending password reset email",
		sharedDomain.Field{Key: "email", Value: email},
		sharedDomain.Field{Key: "language", Value: language},
		sharedDomain.Field{Key: "event_id", Value: event.GetEventID().String()})

	// Send the password reset email
	err := h.emailService.SendPasswordResetEmail(
		ctx,
		email,
		resetURL,
		expiresAt,
		firstName,
		language,
	)
	if err != nil {
		h.logger.Error("Failed to send password reset email",
			sharedDomain.Field{Key: "email", Value: email},
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "event_id", Value: event.GetEventID().String()})
		return fmt.Errorf("failed to send password reset email: %w", err)
	}

	h.logger.Info("Password reset email sent successfully",
		sharedDomain.Field{Key: "email", Value: email},
		sharedDomain.Field{Key: "event_id", Value: event.GetEventID().String()})

	return nil
}

// PasswordResetCompletedHandler handles the user.password_reset_completed event
// Implements the EventHandler interface for proper event bus subscription
type PasswordResetCompletedHandler struct {
	emailService *authEmail.PasswordResetEmailService
	logger       sharedDomain.Logger
	inboxStore   inbox.Store
}

// NewPasswordResetCompletedHandler creates a new password reset completed handler
func NewPasswordResetCompletedHandler(
	emailService *authEmail.PasswordResetEmailService,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) *PasswordResetCompletedHandler {
	return &PasswordResetCompletedHandler{
		emailService: emailService,
		logger:       logger,
		inboxStore:   inboxStore,
	}
}

// Handle implements the EventHandler interface
func (h *PasswordResetCompletedHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	eventID := event.GetEventID().String()
	handlerName := "PasswordResetCompletedHandler.Handle"

	h.logger.Info("PasswordResetCompletedHandler received event",
		sharedDomain.Field{Key: "event_id", Value: eventID},
		sharedDomain.Field{Key: "event_type", Value: event.GetEventType()})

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
				return h.processPasswordResetCompleted(ctx, event)
			},
		)
	}

	return h.processPasswordResetCompleted(ctx, event)
}

// GetEventType implements the EventHandler interface
func (h *PasswordResetCompletedHandler) GetEventType() string {
	return "user.password_reset_completed"
}

// processPasswordResetCompleted processes the password reset completed event
func (h *PasswordResetCompletedHandler) processPasswordResetCompleted(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Extract payload
	payloadMap, ok := event.GetPayload().(map[string]interface{})
	if !ok {
		h.logger.Error("Invalid payload type for password reset completed event",
			sharedDomain.Field{Key: "event_id", Value: event.GetEventID().String()})
		return fmt.Errorf("invalid payload type: expected map[string]interface{}")
	}

	// Parse the payload
	email, _ := payloadMap["email"].(string)
	firstName, _ := payloadMap["first_name"].(string)
	language, _ := payloadMap["language"].(string)

	if email == "" {
		h.logger.Error("Missing email in password reset completed event",
			sharedDomain.Field{Key: "event_id", Value: event.GetEventID().String()})
		return fmt.Errorf("missing email in event payload")
	}

	// Default language to English if not specified
	if language == "" {
		language = "en"
	}

	h.logger.Info("Sending password reset confirmation email",
		sharedDomain.Field{Key: "email", Value: email},
		sharedDomain.Field{Key: "language", Value: language},
		sharedDomain.Field{Key: "event_id", Value: event.GetEventID().String()})

	// Send the confirmation email
	err := h.emailService.SendPasswordResetConfirmationEmail(
		ctx,
		email,
		firstName,
		language,
	)
	if err != nil {
		h.logger.Error("Failed to send password reset confirmation email",
			sharedDomain.Field{Key: "email", Value: email},
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "event_id", Value: event.GetEventID().String()})
		return fmt.Errorf("failed to send password reset confirmation email: %w", err)
	}

	h.logger.Info("Password reset confirmation email sent successfully",
		sharedDomain.Field{Key: "email", Value: email},
		sharedDomain.Field{Key: "event_id", Value: event.GetEventID().String()})

	return nil
}
