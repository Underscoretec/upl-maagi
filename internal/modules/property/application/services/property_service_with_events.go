package services

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
	propertyDomain "maagi/internal/modules/property/domain"
)

// PropertyServiceWithEvents extends PropertyService with event publishing capabilities
type PropertyServiceWithEvents struct {
	*PropertyService
	eventPublisher EventPublisher
}

// EventPublisher interface for publishing events
type EventPublisher interface {
	PublishEvent(ctx context.Context, event domain.DomainEvent) error
}

// NewPropertyServiceWithEvents creates a new PropertyService with event publishing
func NewPropertyServiceWithEvents(
	propertyService *PropertyService,
	eventPublisher EventPublisher,
) *PropertyServiceWithEvents {
	return &PropertyServiceWithEvents{
		PropertyService: propertyService,
		eventPublisher:  eventPublisher,
	}
}

// CreateProperty creates a new property and publishes domain events
func (s *PropertyServiceWithEvents) CreateProperty(
	ctx context.Context,
	req CreatePropertyRequest,
	userID, tenantID domain.ID,
) (*PropertyResponse, error) {
	// Call the base service to create the property
	response, err := s.PropertyService.CreateProperty(ctx, req, userID, tenantID)
	if err != nil {
		return nil, err
	}

	// Create and publish PropertyRegistered event
	event := propertyDomain.NewPropertyRegisteredEvent(
		response.Property.ID,
		tenantID,
		response.Property.Title,
		response.Property.PropertyType,
		response.Property.OwnerID,
	)

	if err := s.eventPublisher.PublishEvent(ctx, event); err != nil {
		// Log the error but don't fail the operation
		// In production, you might want to store events for retry
		fmt.Printf("Failed to publish PropertyRegistered event: %v\n", err)
	}

	return response, nil
}

// UpdateProperty updates a property and publishes domain events
func (s *PropertyServiceWithEvents) UpdateProperty(
	ctx context.Context,
	propertyID domain.ID,
	req UpdatePropertyRequest,
	userID, tenantID domain.ID,
) (*PropertyResponse, error) {
	// Get the current property to compare changes
	currentProperty, err := s.PropertyService.GetProperty(ctx, propertyID, userID, tenantID)
	if err != nil {
		return nil, err
	}

	// Update the property
	response, err := s.PropertyService.UpdateProperty(ctx, propertyID, req, userID, tenantID)
	if err != nil {
		return nil, err
	}

	// Check what changed and publish appropriate events
	if req.Title != nil && *req.Title != currentProperty.Property.Title {
		event := propertyDomain.NewPropertyDetailsUpdatedEvent(
			propertyID,
			tenantID,
			currentProperty.Property.Title,
			*req.Title,
			response.Property.Description,
		)
		if err := s.eventPublisher.PublishEvent(ctx, event); err != nil {
			fmt.Printf("Failed to publish PropertyDetailsUpdated event: %v\n", err)
		}
	}

	return response, nil
}

// ChangePropertyStatus changes property status and publishes domain events
func (s *PropertyServiceWithEvents) ChangePropertyStatus(
	ctx context.Context,
	propertyID domain.ID,
	newStatus propertyDomain.PropertyStatus,
	reason string,
	userID, tenantID domain.ID,
) (*PropertyResponse, error) {
	// Get current property to get old status
	currentProperty, err := s.PropertyService.GetProperty(ctx, propertyID, userID, tenantID)
	if err != nil {
		return nil, err
	}

	oldStatus := currentProperty.Property.PropertyStatus

	// Change the status
	response, err := s.PropertyService.ChangePropertyStatus(ctx, propertyID, newStatus, reason, userID, tenantID)
	if err != nil {
		return nil, err
	}

	// Publish PropertyStatusChanged event
	event := propertyDomain.NewPropertyStatusChangedEvent(
		propertyID,
		tenantID,
		oldStatus,
		newStatus,
		reason,
	)

	if err := s.eventPublisher.PublishEvent(ctx, event); err != nil {
		fmt.Printf("Failed to publish PropertyStatusChanged event: %v\n", err)
	}

	return response, nil
}

// TransferOwnership transfers property ownership and publishes domain events
func (s *PropertyServiceWithEvents) TransferOwnership(
	ctx context.Context,
	propertyID domain.ID,
	newOwnerID domain.ID,
	reason string,
	userID, tenantID domain.ID,
) (*PropertyResponse, error) {
	// Get current property to get old owner
	currentProperty, err := s.PropertyService.GetProperty(ctx, propertyID, userID, tenantID)
	if err != nil {
		return nil, err
	}

	oldOwnerID := currentProperty.Property.OwnerID

	// Transfer ownership
	response, err := s.PropertyService.TransferOwnership(ctx, propertyID, newOwnerID, reason, userID, tenantID)
	if err != nil {
		return nil, err
	}

	// Publish PropertyOwnershipTransferred event
	event := propertyDomain.NewPropertyOwnershipTransferredEvent(
		propertyID,
		tenantID,
		oldOwnerID,
		newOwnerID,
		userID,
		reason,
	)

	if err := s.eventPublisher.PublishEvent(ctx, event); err != nil {
		fmt.Printf("Failed to publish PropertyOwnershipTransferred event: %v\n", err)
	}

	return response, nil
}

// AddDocument adds a document to a property and publishes domain events
func (s *PropertyServiceWithEvents) AddDocument(
	ctx context.Context,
	propertyID domain.ID,
	req AddDocumentRequest,
	userID, tenantID domain.ID,
) (*PropertyResponse, error) {
	// Add the document
	response, err := s.PropertyService.AddDocument(ctx, propertyID, req, userID, tenantID)
	if err != nil {
		return nil, err
	}

	// Find the newly added document (it should be the last one)
	if len(response.Property.Documents) > 0 {
		newDoc := response.Property.Documents[len(response.Property.Documents)-1]
		
		// Publish PropertyDocumentUploaded event
		event := propertyDomain.NewPropertyDocumentUploadedEvent(
			propertyID,
			tenantID,
			newDoc.ID,
			newDoc.DocumentType,
			newDoc.Title,
		)

		if err := s.eventPublisher.PublishEvent(ctx, event); err != nil {
			fmt.Printf("Failed to publish PropertyDocumentUploaded event: %v\n", err)
		}
	}

	return response, nil
}

// AddImage adds an image to a property and publishes domain events
func (s *PropertyServiceWithEvents) AddImage(
	ctx context.Context,
	propertyID domain.ID,
	req AddImageRequest,
	userID, tenantID domain.ID,
) (*PropertyResponse, error) {
	// Add the image
	response, err := s.PropertyService.AddImage(ctx, propertyID, req, userID, tenantID)
	if err != nil {
		return nil, err
	}

	// Find the newly added image (it should be the last one)
	if len(response.Property.Images) > 0 {
		newImage := response.Property.Images[len(response.Property.Images)-1]
		
		// Publish PropertyImageAdded event
		event := propertyDomain.NewPropertyImageAddedEvent(
			propertyID,
			tenantID,
			newImage.ID,
			newImage.ImageType,
			newImage.Title,
		)

		if err := s.eventPublisher.PublishEvent(ctx, event); err != nil {
			fmt.Printf("Failed to publish PropertyImageAdded event: %v\n", err)
		}
	}

	return response, nil
}