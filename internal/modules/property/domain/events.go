package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// PropertyRegisteredEvent is emitted when a property is registered
type PropertyRegisteredEvent struct {
	domain.BaseDomainEvent
	PropertyID   domain.ID    `json:"property_id"`
	Title        string       `json:"title"`
	PropertyType PropertyType `json:"property_type"`
	OwnerID      domain.ID    `json:"owner_id"`
}

// NewPropertyRegisteredEvent creates a new PropertyRegisteredEvent
func NewPropertyRegisteredEvent(propertyID, tenantID domain.ID, title string, propertyType PropertyType, ownerID domain.ID) domain.DomainEvent {
	return &PropertyRegisteredEvent{
		BaseDomainEvent: domain.BaseDomainEvent{
			EventID:     domain.NewID(),
			EventType:   "PropertyRegistered",
			AggregateID: propertyID,
			TenantID:    tenantID,
			OccurredAt:  time.Now().UTC(),
		},
		PropertyID:   propertyID,
		Title:        title,
		PropertyType: propertyType,
		OwnerID:      ownerID,
	}
}

// PropertyDetailsUpdatedEvent is emitted when property details are updated
type PropertyDetailsUpdatedEvent struct {
	domain.BaseDomainEvent
	PropertyID    domain.ID `json:"property_id"`
	OldTitle      string    `json:"old_title"`
	NewTitle      string    `json:"new_title"`
	NewDescription string   `json:"new_description"`
}

// NewPropertyDetailsUpdatedEvent creates a new PropertyDetailsUpdatedEvent
func NewPropertyDetailsUpdatedEvent(propertyID, tenantID domain.ID, oldTitle, newTitle, newDescription string) domain.DomainEvent {
	return &PropertyDetailsUpdatedEvent{
		BaseDomainEvent: domain.BaseDomainEvent{
			EventID:     domain.NewID(),
			EventType:   "PropertyDetailsUpdated",
			AggregateID: propertyID,
			TenantID:    tenantID,
			OccurredAt:  time.Now().UTC(),
		},
		PropertyID:     propertyID,
		OldTitle:       oldTitle,
		NewTitle:       newTitle,
		NewDescription: newDescription,
	}
}

// PropertyStatusChangedEvent is emitted when property status changes
type PropertyStatusChangedEvent struct {
	domain.BaseDomainEvent
	PropertyID domain.ID       `json:"property_id"`
	OldStatus  PropertyStatus  `json:"old_status"`
	NewStatus  PropertyStatus  `json:"new_status"`
	Reason     string          `json:"reason"`
}

// NewPropertyStatusChangedEvent creates a new PropertyStatusChangedEvent
func NewPropertyStatusChangedEvent(propertyID, tenantID domain.ID, oldStatus, newStatus PropertyStatus, reason string) domain.DomainEvent {
	return &PropertyStatusChangedEvent{
		BaseDomainEvent: domain.BaseDomainEvent{
			EventID:     domain.NewID(),
			EventType:   "PropertyStatusChanged",
			AggregateID: propertyID,
			TenantID:    tenantID,
			OccurredAt:  time.Now().UTC(),
		},
		PropertyID: propertyID,
		OldStatus:  oldStatus,
		NewStatus:  newStatus,
		Reason:     reason,
	}
}

// PropertyCharacteristicsUpdatedEvent is emitted when property characteristics are updated
type PropertyCharacteristicsUpdatedEvent struct {
	domain.BaseDomainEvent
	PropertyID      domain.ID            `json:"property_id"`
	Characteristics PropertyCharacteristics `json:"characteristics"`
}

// NewPropertyCharacteristicsUpdatedEvent creates a new PropertyCharacteristicsUpdatedEvent
func NewPropertyCharacteristicsUpdatedEvent(propertyID, tenantID domain.ID, characteristics PropertyCharacteristics) domain.DomainEvent {
	return &PropertyCharacteristicsUpdatedEvent{
		BaseDomainEvent: domain.BaseDomainEvent{
			EventID:     domain.NewID(),
			EventType:   "PropertyCharacteristicsUpdated",
			AggregateID: propertyID,
			TenantID:    tenantID,
			OccurredAt:  time.Now().UTC(),
		},
		PropertyID:      propertyID,
		Characteristics: characteristics,
	}
}

// PropertyDocumentUploadedEvent is emitted when a document is uploaded to a property
type PropertyDocumentUploadedEvent struct {
	domain.BaseDomainEvent
	PropertyID   domain.ID    `json:"property_id"`
	DocumentID   domain.ID    `json:"document_id"`
	DocumentType DocumentType `json:"document_type"`
	Title        string       `json:"title"`
}

// NewPropertyDocumentUploadedEvent creates a new PropertyDocumentUploadedEvent
func NewPropertyDocumentUploadedEvent(propertyID, tenantID, documentID domain.ID, documentType DocumentType, title string) domain.DomainEvent {
	return &PropertyDocumentUploadedEvent{
		BaseDomainEvent: domain.BaseDomainEvent{
			EventID:     domain.NewID(),
			EventType:   "PropertyDocumentUploaded",
			AggregateID: propertyID,
			TenantID:    tenantID,
			OccurredAt:  time.Now().UTC(),
		},
		PropertyID:   propertyID,
		DocumentID:   documentID,
		DocumentType: documentType,
		Title:        title,
	}
}

// PropertyImageAddedEvent is emitted when an image is added to a property
type PropertyImageAddedEvent struct {
	domain.BaseDomainEvent
	PropertyID domain.ID `json:"property_id"`
	ImageID    domain.ID `json:"image_id"`
	ImageType  ImageType `json:"image_type"`
	Title      string    `json:"title"`
}

// NewPropertyImageAddedEvent creates a new PropertyImageAddedEvent
func NewPropertyImageAddedEvent(propertyID, tenantID, imageID domain.ID, imageType ImageType, title string) domain.DomainEvent {
	return &PropertyImageAddedEvent{
		BaseDomainEvent: domain.BaseDomainEvent{
			EventID:     domain.NewID(),
			EventType:   "PropertyImageAdded",
			AggregateID: propertyID,
			TenantID:    tenantID,
			OccurredAt:  time.Now().UTC(),
		},
		PropertyID: propertyID,
		ImageID:    imageID,
		ImageType:  imageType,
		Title:      title,
	}
}

// PropertyOwnershipTransferredEvent is emitted when property ownership is transferred
type PropertyOwnershipTransferredEvent struct {
	domain.BaseDomainEvent
	PropertyID     domain.ID `json:"property_id"`
	OldOwnerID     domain.ID `json:"old_owner_id"`
	NewOwnerID     domain.ID `json:"new_owner_id"`
	TransferredBy  domain.ID `json:"transferred_by"`
	Reason         string    `json:"reason"`
}

// NewPropertyOwnershipTransferredEvent creates a new PropertyOwnershipTransferredEvent
func NewPropertyOwnershipTransferredEvent(propertyID, tenantID, oldOwnerID, newOwnerID, transferredBy domain.ID, reason string) domain.DomainEvent {
	return &PropertyOwnershipTransferredEvent{
		BaseDomainEvent: domain.BaseDomainEvent{
			EventID:     domain.NewID(),
			EventType:   "PropertyOwnershipTransferred",
			AggregateID: propertyID,
			TenantID:    tenantID,
			OccurredAt:  time.Now().UTC(),
		},
		PropertyID:    propertyID,
		OldOwnerID:    oldOwnerID,
		NewOwnerID:    newOwnerID,
		TransferredBy: transferredBy,
		Reason:        reason,
	}
}