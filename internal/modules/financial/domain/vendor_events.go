package domain

import (
	sharedDomain "maagi/internal/shared/domain"
)

// VendorCreatedEvent is emitted when a new Vendor is created.
type VendorCreatedEvent struct {
	sharedDomain.BaseDomainEvent
	VendorKind  VendorKind `json:"vendor_kind"`
	DisplayName string     `json:"display_name"`
}

// NewVendorCreatedEvent constructs a VendorCreatedEvent from a vendor aggregate.
func NewVendorCreatedEvent(vendor *Vendor, actorID sharedDomain.ID) VendorCreatedEvent {
	event := VendorCreatedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"vendor.created",
			vendor.ID,
			"Vendor",
			actorID,
			vendor.TenantID,
		),
		VendorKind:  vendor.VendorKind,
		DisplayName: vendor.DisplayName,
	}

	event.Payload["vendor_kind"] = string(vendor.VendorKind)
	event.Payload["display_name"] = vendor.DisplayName

	return event
}

// VendorUpdatedEvent is emitted when a Vendor's identity is updated.
type VendorUpdatedEvent struct {
	sharedDomain.BaseDomainEvent
	DisplayName string `json:"display_name"`
}

// NewVendorUpdatedEvent constructs a VendorUpdatedEvent from a vendor aggregate.
func NewVendorUpdatedEvent(vendor *Vendor, actorID sharedDomain.ID) VendorUpdatedEvent {
	event := VendorUpdatedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"vendor.updated",
			vendor.ID,
			"Vendor",
			actorID,
			vendor.TenantID,
		),
		DisplayName: vendor.DisplayName,
	}

	event.Payload["display_name"] = vendor.DisplayName
	event.Payload["legal_name"] = vendor.LegalName
	event.Payload["email"] = vendor.Email

	return event
}

// VendorStatusChangedEvent is emitted when a Vendor's status changes.
type VendorStatusChangedEvent struct {
	sharedDomain.BaseDomainEvent
	FromStatus string `json:"from_status"`
	ToStatus   string `json:"to_status"`
	Reason     string `json:"reason"`
}

// NewVendorStatusChangedEvent constructs a VendorStatusChangedEvent.
func NewVendorStatusChangedEvent(vendor *Vendor, actorID sharedDomain.ID, fromStatus, toStatus, reason string) VendorStatusChangedEvent {
	event := VendorStatusChangedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"vendor.status_changed",
			vendor.ID,
			"Vendor",
			actorID,
			vendor.TenantID,
		),
		FromStatus: fromStatus,
		ToStatus:   toStatus,
		Reason:     reason,
	}

	event.Payload["from_status"] = fromStatus
	event.Payload["to_status"] = toStatus
	event.Payload["reason"] = reason

	return event
}
