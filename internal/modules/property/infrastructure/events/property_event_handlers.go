package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	ownerInterfaces "maagi/internal/modules/owner/application/interfaces"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// PropertyEventHandlers contains handlers for property-related domain events
type PropertyEventHandlers struct {
	logger domain.Logger
}

// NewPropertyEventHandlers creates new property event handlers
func NewPropertyEventHandlers(logger domain.Logger) *PropertyEventHandlers {
	return &PropertyEventHandlers{
		logger: logger,
	}
}

// PropertyRegisteredHandler handles PropertyRegistered events
type PropertyRegisteredHandler struct {
	logger            domain.Logger
	propertyOwnerRepo ownerInterfaces.PropertyOwnerRepository
	inboxStore        inbox.Store
}

// NewPropertyRegisteredHandler creates a new PropertyRegisteredHandler
func NewPropertyRegisteredHandler(logger domain.Logger, propertyOwnerRepo ownerInterfaces.PropertyOwnerRepository, inboxStore inbox.Store) *PropertyRegisteredHandler {
	return &PropertyRegisteredHandler{
		logger:            logger,
		propertyOwnerRepo: propertyOwnerRepo,
		inboxStore:        inboxStore,
	}
}

// Handle processes PropertyRegistered events
func (h *PropertyRegisteredHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	handlerName := "PropertyRegisteredHandler.Handle"

	// Marshal payload to JSON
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
			// Type assert to get the specific event
			propertyEvent, ok := event.(*propertyDomain.PropertyRegisteredEvent)
			if !ok {
				return fmt.Errorf("unexpected event type: %T", event)
			}

			// Log the event processing
			if h.logger != nil {
				h.logger.Info("Processing PropertyRegistered event",
					domain.Field{Key: "event_id", Value: event.GetEventID().String()},
					domain.Field{Key: "property_id", Value: propertyEvent.PropertyID.String()},
					domain.Field{Key: "owner_id", Value: propertyEvent.OwnerID.String()},
					domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
			}

			// Create initial property ownership record (100% ownership)
			if h.propertyOwnerRepo != nil {
				ownership := &ownerDomain.PropertyOwner{
					Entity: domain.Entity{
						ID:        domain.NewID(),
						TenantID:  event.GetTenantID(),
						CreatedAt: time.Now(),
						UpdatedAt: time.Now(),
						CreatedBy: propertyEvent.OwnerID, // Property owner creates the ownership
					},
					OwnerID:              propertyEvent.OwnerID,
					PropertyID:           propertyEvent.PropertyID,
					OwnershipType:        ownerDomain.OwnershipTypeFull, // Default to full ownership
					OwnershipPercentage:  100.0,                         // Default full ownership
					AcquisitionDate:      time.Now(),
					IsPrimary:            true,  // Mark as primary owner
					Active:               true,  // Mark as active
				}

				if err := h.propertyOwnerRepo.Create(ctx, ownership); err != nil {
					// Log error but don't fail the event - the property was already created
					if h.logger != nil {
						h.logger.Error("Failed to create property ownership record",
							domain.Field{Key: "property_id", Value: propertyEvent.PropertyID.String()},
							domain.Field{Key: "owner_id", Value: propertyEvent.OwnerID.String()},
							domain.Field{Key: "error", Value: err.Error()})
					}
					// Don't return error - this is a side effect and shouldn't fail the event
				} else {
					if h.logger != nil {
						h.logger.Info("Created property ownership record",
							domain.Field{Key: "property_id", Value: propertyEvent.PropertyID.String()},
							domain.Field{Key: "owner_id", Value: propertyEvent.OwnerID.String()},
							domain.Field{Key: "ownership_id", Value: ownership.ID.String()})
					}
				}
			}

			// Additional integrations can be added here:
			// - Send notifications to property owner
			// - Update search indexes
			// - Trigger workflow processes
			// - Update analytics/reporting systems
			// - Send welcome emails

			return nil
		},
	)
}

// GetEventType returns the event type this handler processes
func (h *PropertyRegisteredHandler) GetEventType() string {
	return "PropertyRegistered"
}

// PropertyStatusChangedHandler handles PropertyStatusChanged events
type PropertyStatusChangedHandler struct {
	logger domain.Logger
}

// NewPropertyStatusChangedHandler creates a new PropertyStatusChangedHandler
func NewPropertyStatusChangedHandler(logger domain.Logger) *PropertyStatusChangedHandler {
	return &PropertyStatusChangedHandler{
		logger: logger,
	}
}

// Handle processes PropertyStatusChanged events
func (h *PropertyStatusChangedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	if h.logger != nil {
		h.logger.Info("Processing PropertyStatusChanged event",
			domain.Field{Key: "event_id", Value: event.GetEventID().String()},
			domain.Field{Key: "aggregate_id", Value: event.GetAggregateID().String()},
			domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
	}

	// Here you could:
	// - Update property search visibility
	// - Notify interested parties about status changes
	// - Update availability calendars
	// - Trigger automated workflows based on status
	// - Update reporting dashboards

	return nil
}

// GetEventType returns the event type this handler processes
func (h *PropertyStatusChangedHandler) GetEventType() string {
	return "PropertyStatusChanged"
}

// PropertyOwnershipTransferredHandler handles PropertyOwnershipTransferred events
type PropertyOwnershipTransferredHandler struct {
	logger domain.Logger
}

// NewPropertyOwnershipTransferredHandler creates a new PropertyOwnershipTransferredHandler
func NewPropertyOwnershipTransferredHandler(logger domain.Logger) *PropertyOwnershipTransferredHandler {
	return &PropertyOwnershipTransferredHandler{
		logger: logger,
	}
}

// Handle processes PropertyOwnershipTransferred events
func (h *PropertyOwnershipTransferredHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	if h.logger != nil {
		h.logger.Info("Processing PropertyOwnershipTransferred event",
			domain.Field{Key: "event_id", Value: event.GetEventID().String()},
			domain.Field{Key: "aggregate_id", Value: event.GetAggregateID().String()},
			domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
	}

	// Here you could:
	// - Notify both old and new owners
	// - Update access permissions and roles
	// - Generate legal documents
	// - Update tax records
	// - Trigger compliance workflows
	// - Update analytics and reporting

	return nil
}

// GetEventType returns the event type this handler processes
func (h *PropertyOwnershipTransferredHandler) GetEventType() string {
	return "PropertyOwnershipTransferred"
}

// PropertyDocumentUploadedHandler handles PropertyDocumentUploaded events
type PropertyDocumentUploadedHandler struct {
	logger domain.Logger
}

// NewPropertyDocumentUploadedHandler creates a new PropertyDocumentUploadedHandler
func NewPropertyDocumentUploadedHandler(logger domain.Logger) *PropertyDocumentUploadedHandler {
	return &PropertyDocumentUploadedHandler{
		logger: logger,
	}
}

// Handle processes PropertyDocumentUploaded events
func (h *PropertyDocumentUploadedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	if h.logger != nil {
		h.logger.Info("Processing PropertyDocumentUploaded event",
			domain.Field{Key: "event_id", Value: event.GetEventID().String()},
			domain.Field{Key: "aggregate_id", Value: event.GetAggregateID().String()},
			domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
	}

	// Here you could:
	// - Process document for text extraction/indexing
	// - Run document validation/verification
	// - Send notifications to relevant parties
	// - Update property completeness scoring
	// - Trigger document approval workflows
	// - Update compliance status

	return nil
}

// GetEventType returns the event type this handler processes
func (h *PropertyDocumentUploadedHandler) GetEventType() string {
	return "PropertyDocumentUploaded"
}

// PropertyImageAddedHandler handles PropertyImageAdded events
type PropertyImageAddedHandler struct {
	logger domain.Logger
}

// NewPropertyImageAddedHandler creates a new PropertyImageAddedHandler
func NewPropertyImageAddedHandler(logger domain.Logger) *PropertyImageAddedHandler {
	return &PropertyImageAddedHandler{
		logger: logger,
	}
}

// Handle processes PropertyImageAdded events
func (h *PropertyImageAddedHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	if h.logger != nil {
		h.logger.Info("Processing PropertyImageAdded event",
			domain.Field{Key: "event_id", Value: event.GetEventID().String()},
			domain.Field{Key: "aggregate_id", Value: event.GetAggregateID().String()},
			domain.Field{Key: "tenant_id", Value: event.GetTenantID().String()})
	}

	// Here you could:
	// - Generate thumbnails and different image sizes
	// - Run image analysis (AI/ML for property features)
	// - Update property visual completeness scoring
	// - Optimize images for different platforms
	// - Extract metadata for search indexing
	// - Update property marketing materials

	return nil
}

// GetEventType returns the event type this handler processes
func (h *PropertyImageAddedHandler) GetEventType() string {
	return "PropertyImageAdded"
}

// RegisterPropertyEventHandlers registers all property event handlers with the event bus
func RegisterPropertyEventHandlers(eventBus domain.EventBus, logger domain.Logger, propertyOwnerRepo ownerInterfaces.PropertyOwnerRepository, inboxStore inbox.Store) error {
	handlers := []domain.EventHandler{
		NewPropertyRegisteredHandler(logger, propertyOwnerRepo, inboxStore),
		NewPropertyStatusChangedHandler(logger),
		NewPropertyOwnershipTransferredHandler(logger),
		NewPropertyDocumentUploadedHandler(logger),
		NewPropertyImageAddedHandler(logger),
	}

	for _, handler := range handlers {
		if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
			return fmt.Errorf("failed to subscribe handler %s: %w", handler.GetEventType(), err)
		}
	}

	if logger != nil {
		logger.Info("Property event handlers registered",
			domain.Field{Key: "handlers_count", Value: len(handlers)})
	}

	return nil
}