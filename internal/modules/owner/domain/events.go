package domain

import (
	"maagi/internal/shared/domain"
)

// Owner domain events
const (
	OwnerCreatedEventType          = "owner.created"
	OwnerStatusChangedEventType    = "owner.status_changed"
	OwnerVerifiedEventType         = "owner.verified"
	OwnerRejectedEventType         = "owner.rejected"
	OwnerContactUpdatedEventType   = "owner.contact_updated"
	OwnerIdentityVerifiedEventType = "owner.identity_verified"
	OwnerIdentityRejectedEventType = "owner.identity_rejected"
)

// OwnerCreatedEvent is fired when a new owner is created
type OwnerCreatedEvent struct {
	domain.BaseDomainEvent
	Owner *Owner `json:"owner"`
}

func NewOwnerCreatedEvent(ownerID, tenantID, userID domain.ID, owner *Owner) OwnerCreatedEvent {
	event := OwnerCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerCreatedEventType, ownerID, "owner", userID, tenantID),
		Owner:           owner,
	}
	event.Payload["owner_type"] = string(owner.OwnerType)
	event.Payload["email"] = owner.Email
	event.Payload["full_name"] = owner.GetFullName()
	return event
}

// OwnerStatusChangedEvent is fired when owner status changes
type OwnerStatusChangedEvent struct {
	domain.BaseDomainEvent
	NewStatus string `json:"new_status"`
}

func NewOwnerStatusChangedEvent(ownerID, tenantID, userID domain.ID, newStatus string) OwnerStatusChangedEvent {
	event := OwnerStatusChangedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerStatusChangedEventType, ownerID, "owner", userID, tenantID),
		NewStatus:       newStatus,
	}
	event.Payload["new_status"] = newStatus
	return event
}

// OwnerVerifiedEvent is fired when an owner is verified
type OwnerVerifiedEvent struct {
	domain.BaseDomainEvent
}

func NewOwnerVerifiedEvent(ownerID, tenantID, userID domain.ID) OwnerVerifiedEvent {
	event := OwnerVerifiedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerVerifiedEventType, ownerID, "owner", userID, tenantID),
	}
	event.Payload["verification_status"] = "verified"
	return event
}

// OwnerRejectedEvent is fired when an owner's profile verification is rejected
type OwnerRejectedEvent struct {
	domain.BaseDomainEvent
}

func NewOwnerRejectedEvent(ownerID, tenantID, userID domain.ID) OwnerRejectedEvent {
	event := OwnerRejectedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerRejectedEventType, ownerID, "owner", userID, tenantID),
	}
	event.Payload["verification_status"] = "rejected"
	return event
}

// OwnerIdentityVerifiedEvent is fired when an owner's government ID is verified
type OwnerIdentityVerifiedEvent struct {
	domain.BaseDomainEvent
}

func NewOwnerIdentityVerifiedEvent(ownerID, tenantID, userID domain.ID) OwnerIdentityVerifiedEvent {
	event := OwnerIdentityVerifiedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerIdentityVerifiedEventType, ownerID, "owner", userID, tenantID),
	}
	event.Payload["id_verification_status"] = "verified"
	return event
}

// OwnerIdentityRejectedEvent is fired when an owner's government ID is rejected
type OwnerIdentityRejectedEvent struct {
	domain.BaseDomainEvent
}

func NewOwnerIdentityRejectedEvent(ownerID, tenantID, userID domain.ID) OwnerIdentityRejectedEvent {
	event := OwnerIdentityRejectedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerIdentityRejectedEventType, ownerID, "owner", userID, tenantID),
	}
	event.Payload["id_verification_status"] = "rejected"
	return event
}

// OwnerContactUpdatedEvent is fired when owner contact info is updated
type OwnerContactUpdatedEvent struct {
	domain.BaseDomainEvent
	OldEmail string `json:"old_email"`
	NewEmail string `json:"new_email"`
}

func NewOwnerContactUpdatedEvent(ownerID, tenantID, userID domain.ID, oldEmail, newEmail string) OwnerContactUpdatedEvent {
	event := OwnerContactUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerContactUpdatedEventType, ownerID, "owner", userID, tenantID),
		OldEmail:        oldEmail,
		NewEmail:        newEmail,
	}
	event.Payload["old_email"] = oldEmail
	event.Payload["new_email"] = newEmail
	return event
}
