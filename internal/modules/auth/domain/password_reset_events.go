package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// Password Reset Events

// PasswordResetRequestedEvent is emitted when a user requests a password reset
// This event triggers the async email sending flow
type PasswordResetRequestedEvent struct {
	domain.BaseDomainEvent
	UserID    domain.ID `json:"user_id"`
	TenantID  domain.ID `json:"tenant_id"`
	Email     string    `json:"email"`
	ResetURL  string    `json:"reset_url"`
	ExpiresAt time.Time `json:"expires_at"`
	Language  string    `json:"language"` // User's preferred language (en, fr)
	FirstName string    `json:"first_name,omitempty"`
}

// NewPasswordResetRequestedEvent creates a new password reset requested event
func NewPasswordResetRequestedEvent(
	userID, tenantID domain.ID,
	email, resetURL string,
	expiresAt time.Time,
	language, firstName string,
) *PasswordResetRequestedEvent {
	return &PasswordResetRequestedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"user.password_reset_requested",
			userID,
			"user",
			userID,
			tenantID,
		),
		UserID:    userID,
		TenantID:  tenantID,
		Email:     email,
		ResetURL:  resetURL,
		ExpiresAt: expiresAt,
		Language:  language,
		FirstName: firstName,
	}
}

// GetEventType returns the event type for subscription routing
func (e *PasswordResetRequestedEvent) GetEventType() string {
	return "user.password_reset_requested"
}

// GetPayload returns the event payload for serialization
func (e *PasswordResetRequestedEvent) GetPayload() interface{} {
	return map[string]interface{}{
		"user_id":    e.UserID.String(),
		"tenant_id":  e.TenantID.String(),
		"email":      e.Email,
		"reset_url":  e.ResetURL,
		"expires_at": e.ExpiresAt.Format(time.RFC3339),
		"language":   e.Language,
		"first_name": e.FirstName,
	}
}

// PasswordResetCompletedEvent is emitted when a password reset is successfully completed
type PasswordResetCompletedEvent struct {
	domain.BaseDomainEvent
	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`
	Email    string    `json:"email"`
}

// NewPasswordResetCompletedEvent creates a new password reset completed event
func NewPasswordResetCompletedEvent(userID, tenantID domain.ID, email string) *PasswordResetCompletedEvent {
	return &PasswordResetCompletedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"user.password_reset_completed",
			userID,
			"user",
			userID,
			tenantID,
		),
		UserID:   userID,
		TenantID: tenantID,
		Email:    email,
	}
}

// GetEventType returns the event type for subscription routing
func (e *PasswordResetCompletedEvent) GetEventType() string {
	return "user.password_reset_completed"
}

// GetPayload returns the event payload for serialization
func (e *PasswordResetCompletedEvent) GetPayload() interface{} {
	return map[string]interface{}{
		"user_id":   e.UserID.String(),
		"tenant_id": e.TenantID.String(),
		"email":     e.Email,
	}
}

// PasswordResetFailedEvent is emitted when a password reset attempt fails
// (e.g., invalid token, expired token, max attempts exceeded)
type PasswordResetFailedEvent struct {
	domain.BaseDomainEvent
	UserID   domain.ID `json:"user_id,omitempty"`
	TenantID domain.ID `json:"tenant_id,omitempty"`
	Email    string    `json:"email,omitempty"`
	Reason   string    `json:"reason"`
}

// NewPasswordResetFailedEvent creates a new password reset failed event
func NewPasswordResetFailedEvent(userID, tenantID domain.ID, email, reason string) *PasswordResetFailedEvent {
	return &PasswordResetFailedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"user.password_reset_failed",
			userID,
			"user",
			userID,
			tenantID,
		),
		UserID:   userID,
		TenantID: tenantID,
		Email:    email,
		Reason:   reason,
	}
}

// GetEventType returns the event type for subscription routing
func (e *PasswordResetFailedEvent) GetEventType() string {
	return "user.password_reset_failed"
}

// GetPayload returns the event payload for serialization
func (e *PasswordResetFailedEvent) GetPayload() interface{} {
	return map[string]interface{}{
		"user_id":   e.UserID.String(),
		"tenant_id": e.TenantID.String(),
		"email":     e.Email,
		"reason":    e.Reason,
	}
}
