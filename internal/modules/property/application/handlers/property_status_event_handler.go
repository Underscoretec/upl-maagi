package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	propertyDomain "maagi/internal/modules/property/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// PropertyStatusEventHandler handles unit status change events to recalculate property status
// This enables automatic property status updates based on unit occupancy:
// - All units available → PropertyStatusAvailable
// - Some units occupied → PropertyStatusPartiallyRented
// - All units occupied → PropertyStatusFullyRented
type PropertyStatusEventHandler struct {
	propertyRepo propertyDomain.PropertyRepository
	unitRepo     propertyDomain.UnitRepository
	logger       sharedDomain.Logger
	inboxStore   inbox.Store
}

// NewPropertyStatusEventHandler creates a new property status event handler
func NewPropertyStatusEventHandler(
	propertyRepo propertyDomain.PropertyRepository,
	unitRepo propertyDomain.UnitRepository,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) *PropertyStatusEventHandler {
	return &PropertyStatusEventHandler{
		propertyRepo: propertyRepo,
		unitRepo:     unitRepo,
		logger:       logger,
		inboxStore:   inboxStore,
	}
}

// HandleUnitStatusChanged handles the property.unit.status_changed event
// Recalculates property status based on unit occupancy
func (h *PropertyStatusEventHandler) HandleUnitStatusChanged(ctx context.Context, event sharedDomain.DomainEvent) error {
	eventID := event.GetEventID().String()
	handlerName := "PropertyStatusEventHandler.HandleUnitStatusChanged"

	if h.logger != nil {
		h.logger.Info("PropertyStatusEventHandler received unit.status_changed event",
			sharedDomain.Field{Key: "event_id", Value: eventID},
			sharedDomain.Field{Key: "event_type", Value: event.GetEventType()})
	}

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
				return h.processUnitStatusChanged(ctx, event)
			},
		)
	}

	return h.processUnitStatusChanged(ctx, event)
}

// processUnitStatusChanged processes the unit status changed event
func (h *PropertyStatusEventHandler) processUnitStatusChanged(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Try to extract property ID from various event payload formats
	propertyID, err := h.extractPropertyID(event)
	if err != nil {
		if h.logger != nil {
			h.logger.Warn("Could not extract property_id from event, skipping property status recalculation",
				sharedDomain.Field{Key: "event_id", Value: event.GetEventID().String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return nil // Non-fatal - skip if we can't determine the property
	}

	return h.recalculatePropertyStatus(ctx, propertyID, event.GetTenantID())
}

// HandleUnitOccupied handles the property.unit.occupied event
func (h *PropertyStatusEventHandler) HandleUnitOccupied(ctx context.Context, event sharedDomain.DomainEvent) error {
	eventID := event.GetEventID().String()
	handlerName := "PropertyStatusEventHandler.HandleUnitOccupied"

	if h.logger != nil {
		h.logger.Info("PropertyStatusEventHandler received unit.occupied event",
			sharedDomain.Field{Key: "event_id", Value: eventID},
			sharedDomain.Field{Key: "event_type", Value: event.GetEventType()})
	}

	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	if h.inboxStore != nil {
		return h.inboxStore.ProcessIdempotent(
			ctx,
			event.GetTenantID().String(),
			eventID,
			handlerName,
			event.GetEventType(),
			payload,
			func(ctx context.Context) error {
				return h.processUnitOccupied(ctx, event)
			},
		)
	}

	return h.processUnitOccupied(ctx, event)
}

// processUnitOccupied processes the unit occupied event
func (h *PropertyStatusEventHandler) processUnitOccupied(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Extract from typed event if possible
	occupiedEvent, ok := event.GetPayload().(propertyDomain.UnitOccupiedEvent)
	if !ok {
		occupiedEventPtr, ok := event.GetPayload().(*propertyDomain.UnitOccupiedEvent)
		if ok {
			occupiedEvent = *occupiedEventPtr
		} else {
			// Try generic extraction
			propertyID, err := h.extractPropertyID(event)
			if err != nil {
				return nil
			}
			return h.recalculatePropertyStatus(ctx, propertyID, event.GetTenantID())
		}
	}

	return h.recalculatePropertyStatus(ctx, occupiedEvent.PropertyID, event.GetTenantID())
}

// HandleUnitVacated handles the property.unit.vacated event
func (h *PropertyStatusEventHandler) HandleUnitVacated(ctx context.Context, event sharedDomain.DomainEvent) error {
	eventID := event.GetEventID().String()
	handlerName := "PropertyStatusEventHandler.HandleUnitVacated"

	if h.logger != nil {
		h.logger.Info("PropertyStatusEventHandler received unit.vacated event",
			sharedDomain.Field{Key: "event_id", Value: eventID},
			sharedDomain.Field{Key: "event_type", Value: event.GetEventType()})
	}

	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	if h.inboxStore != nil {
		return h.inboxStore.ProcessIdempotent(
			ctx,
			event.GetTenantID().String(),
			eventID,
			handlerName,
			event.GetEventType(),
			payload,
			func(ctx context.Context) error {
				return h.processUnitVacated(ctx, event)
			},
		)
	}

	return h.processUnitVacated(ctx, event)
}

// processUnitVacated processes the unit vacated event
func (h *PropertyStatusEventHandler) processUnitVacated(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Extract from typed event if possible
	vacatedEvent, ok := event.GetPayload().(propertyDomain.UnitVacatedEvent)
	if !ok {
		vacatedEventPtr, ok := event.GetPayload().(*propertyDomain.UnitVacatedEvent)
		if ok {
			vacatedEvent = *vacatedEventPtr
		} else {
			// Try generic extraction
			propertyID, err := h.extractPropertyID(event)
			if err != nil {
				return nil
			}
			return h.recalculatePropertyStatus(ctx, propertyID, event.GetTenantID())
		}
	}

	return h.recalculatePropertyStatus(ctx, vacatedEvent.PropertyID, event.GetTenantID())
}

// recalculatePropertyStatus recalculates and updates property status based on unit statuses
func (h *PropertyStatusEventHandler) recalculatePropertyStatus(ctx context.Context, propertyID, tenantID sharedDomain.ID) error {
	// Get the property
	property, err := h.propertyRepo.FindByID(ctx, propertyID)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to find property for status recalculation",
				sharedDomain.Field{Key: "property_id", Value: propertyID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to find property: %w", err)
	}

	// Get all units for this property
	units, err := h.unitRepo.FindByPropertyID(ctx, propertyID)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to find units for property status recalculation",
				sharedDomain.Field{Key: "property_id", Value: propertyID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to find units: %w", err)
	}

	// Recalculate status
	oldStatus := property.PropertyStatus
	changed, err := property.RecalculateStatusFromUnits(units)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to recalculate property status",
				sharedDomain.Field{Key: "property_id", Value: propertyID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to recalculate status: %w", err)
	}

	if !changed {
		if h.logger != nil {
			h.logger.Debug("Property status unchanged after recalculation",
				sharedDomain.Field{Key: "property_id", Value: propertyID.String()},
				sharedDomain.Field{Key: "status", Value: string(property.PropertyStatus)})
		}
		return nil
	}

	// Save the updated property
	if err := h.propertyRepo.Save(ctx, property); err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to save property status update",
				sharedDomain.Field{Key: "property_id", Value: propertyID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to save property: %w", err)
	}

	if h.logger != nil {
		h.logger.Info("Property status recalculated and updated",
			sharedDomain.Field{Key: "property_id", Value: propertyID.String()},
			sharedDomain.Field{Key: "old_status", Value: string(oldStatus)},
			sharedDomain.Field{Key: "new_status", Value: string(property.PropertyStatus)},
			sharedDomain.Field{Key: "unit_count", Value: len(units)})
	}

	return nil
}

// extractPropertyID extracts the property ID from various event payload formats
func (h *PropertyStatusEventHandler) extractPropertyID(event sharedDomain.DomainEvent) (sharedDomain.ID, error) {
	payload := event.GetPayload()

	// Try typed events first
	switch e := payload.(type) {
	case propertyDomain.UnitStatusChangedEvent:
		return e.PropertyID, nil
	case *propertyDomain.UnitStatusChangedEvent:
		return e.PropertyID, nil
	case propertyDomain.UnitOccupiedEvent:
		return e.PropertyID, nil
	case *propertyDomain.UnitOccupiedEvent:
		return e.PropertyID, nil
	case propertyDomain.UnitVacatedEvent:
		return e.PropertyID, nil
	case *propertyDomain.UnitVacatedEvent:
		return e.PropertyID, nil
	case propertyDomain.UnitCreatedEvent:
		return e.PropertyID, nil
	case *propertyDomain.UnitCreatedEvent:
		return e.PropertyID, nil
	}

	// Try generic map extraction
	if eventData, ok := payload.(map[string]interface{}); ok {
		if propertyIDStr, ok := eventData["property_id"].(string); ok {
			return sharedDomain.ParseID(propertyIDStr)
		}
	}

	return sharedDomain.ID{}, fmt.Errorf("could not extract property_id from event payload")
}

// GetUnitStatusChangedEventType returns the event type for unit status changed
func (h *PropertyStatusEventHandler) GetUnitStatusChangedEventType() string {
	return "property.unit.status_changed"
}

// GetUnitOccupiedEventType returns the event type for unit occupied
func (h *PropertyStatusEventHandler) GetUnitOccupiedEventType() string {
	return "property.unit.occupied"
}

// GetUnitVacatedEventType returns the event type for unit vacated
func (h *PropertyStatusEventHandler) GetUnitVacatedEventType() string {
	return "property.unit.vacated"
}

// RegisterPropertyStatusEventHandler registers the handler with the event bus
func RegisterPropertyStatusEventHandler(
	eventBus sharedDomain.EventBus,
	propertyRepo propertyDomain.PropertyRepository,
	unitRepo propertyDomain.UnitRepository,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) error {
	handler := NewPropertyStatusEventHandler(propertyRepo, unitRepo, logger, inboxStore)

	// Subscribe to unit status changed event
	if err := eventBus.Subscribe(handler.GetUnitStatusChangedEventType(), &UnitStatusChangedSubscriber{handler: handler}); err != nil {
		return fmt.Errorf("failed to subscribe to unit.status_changed: %w", err)
	}

	// Subscribe to unit occupied event
	if err := eventBus.Subscribe(handler.GetUnitOccupiedEventType(), &UnitOccupiedSubscriber{handler: handler}); err != nil {
		return fmt.Errorf("failed to subscribe to unit.occupied: %w", err)
	}

	// Subscribe to unit vacated event
	if err := eventBus.Subscribe(handler.GetUnitVacatedEventType(), &UnitVacatedSubscriber{handler: handler}); err != nil {
		return fmt.Errorf("failed to subscribe to unit.vacated: %w", err)
	}

	if logger != nil {
		logger.Info("PropertyStatusEventHandler registered",
			sharedDomain.Field{Key: "events", Value: []string{
				handler.GetUnitStatusChangedEventType(),
				handler.GetUnitOccupiedEventType(),
				handler.GetUnitVacatedEventType(),
			}})
	}

	return nil
}

// UnitStatusChangedSubscriber wraps the handler for unit status changed events
type UnitStatusChangedSubscriber struct {
	handler *PropertyStatusEventHandler
}

// Handle implements the event handler interface
func (s *UnitStatusChangedSubscriber) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	return s.handler.HandleUnitStatusChanged(ctx, event)
}

// GetEventType implements the EventHandler interface
func (s *UnitStatusChangedSubscriber) GetEventType() string {
	return s.handler.GetUnitStatusChangedEventType()
}

// UnitOccupiedSubscriber wraps the handler for unit occupied events
type UnitOccupiedSubscriber struct {
	handler *PropertyStatusEventHandler
}

// Handle implements the event handler interface
func (s *UnitOccupiedSubscriber) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	return s.handler.HandleUnitOccupied(ctx, event)
}

// GetEventType implements the EventHandler interface
func (s *UnitOccupiedSubscriber) GetEventType() string {
	return s.handler.GetUnitOccupiedEventType()
}

// UnitVacatedSubscriber wraps the handler for unit vacated events
type UnitVacatedSubscriber struct {
	handler *PropertyStatusEventHandler
}

// Handle implements the event handler interface
func (s *UnitVacatedSubscriber) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	return s.handler.HandleUnitVacated(ctx, event)
}

// GetEventType implements the EventHandler interface
func (s *UnitVacatedSubscriber) GetEventType() string {
	return s.handler.GetUnitVacatedEventType()
}
