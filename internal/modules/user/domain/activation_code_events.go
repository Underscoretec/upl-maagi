package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// Activation Code Domain Events

// ActivationCodeCreatedEvent is emitted when an activation code is created
type ActivationCodeCreatedEvent struct {
	domain.BaseDomainEvent
	UserEmail string    `json:"user_email"`
	ExpiresAt time.Time `json:"expires_at"`
}

func NewActivationCodeCreatedEvent(activationCodeID, tenantID domain.ID, userEmail string, expiresAt time.Time) *ActivationCodeCreatedEvent {
	return &ActivationCodeCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("activation_code.created", activationCodeID, "activation_code", domain.ID{}, tenantID),
		UserEmail:       userEmail,
		ExpiresAt:       expiresAt,
	}
}

// ActivationCodeUsedEvent is emitted when an activation code is successfully used
type ActivationCodeUsedEvent struct {
	domain.BaseDomainEvent
	UserEmail string `json:"user_email"`
}

func NewActivationCodeUsedEvent(activationCodeID, tenantID domain.ID, userEmail string) *ActivationCodeUsedEvent {
	return &ActivationCodeUsedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("activation_code.used", activationCodeID, "activation_code", domain.ID{}, tenantID),
		UserEmail:       userEmail,
	}
}

// ActivationCodeExpiredEvent is emitted when an activation code expires
type ActivationCodeExpiredEvent struct {
	domain.BaseDomainEvent
	UserEmail string `json:"user_email"`
}

func NewActivationCodeExpiredEvent(activationCodeID, tenantID domain.ID, userEmail string) *ActivationCodeExpiredEvent {
	return &ActivationCodeExpiredEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("activation_code.expired", activationCodeID, "activation_code", domain.ID{}, tenantID),
		UserEmail:       userEmail,
	}
}

// ActivationCodeRevokedEvent is emitted when an activation code is revoked
type ActivationCodeRevokedEvent struct {
	domain.BaseDomainEvent
	UserEmail string `json:"user_email"`
	Reason    string `json:"reason"`
}

func NewActivationCodeRevokedEvent(activationCodeID, tenantID domain.ID, userEmail, reason string) *ActivationCodeRevokedEvent {
	return &ActivationCodeRevokedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("activation_code.revoked", activationCodeID, "activation_code", domain.ID{}, tenantID),
		UserEmail:       userEmail,
		Reason:          reason,
	}
}

// ActivationCodeAttemptFailedEvent is emitted when an activation code validation fails
type ActivationCodeAttemptFailedEvent struct {
	domain.BaseDomainEvent
	UserEmail    string `json:"user_email"`
	AttemptCount int    `json:"attempt_count"`
}

func NewActivationCodeAttemptFailedEvent(activationCodeID, tenantID domain.ID, userEmail string, attemptCount int) *ActivationCodeAttemptFailedEvent {
	return &ActivationCodeAttemptFailedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("activation_code.attempt_failed", activationCodeID, "activation_code", domain.ID{}, tenantID),
		UserEmail:       userEmail,
		AttemptCount:    attemptCount,
	}
}

// ActivationCodeSuspendedEvent is emitted when an activation code is suspended due to too many failed attempts
type ActivationCodeSuspendedEvent struct {
	domain.BaseDomainEvent
	UserEmail string `json:"user_email"`
	Reason    string `json:"reason"`
}

func NewActivationCodeSuspendedEvent(activationCodeID, tenantID domain.ID, userEmail, reason string) *ActivationCodeSuspendedEvent {
	return &ActivationCodeSuspendedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent("activation_code.suspended", activationCodeID, "activation_code", domain.ID{}, tenantID),
		UserEmail:       userEmail,
		Reason:          reason,
	}
}