package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// UnitStatusEventHandler handles lease lifecycle events to update unit status
// This enables cross-aggregate coordination between Lease and Unit aggregates
type UnitStatusEventHandler struct {
	unitRepo   propertyDomain.UnitRepository
	logger     sharedDomain.Logger
	inboxStore inbox.Store
}

// NewUnitStatusEventHandler creates a new unit status event handler
func NewUnitStatusEventHandler(
	unitRepo propertyDomain.UnitRepository,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) *UnitStatusEventHandler {
	return &UnitStatusEventHandler{
		unitRepo:   unitRepo,
		logger:     logger,
		inboxStore: inboxStore,
	}
}

// HandleLeaseActivated handles the rental.lease.activated event
// Updates the associated unit status to "rented" when a lease is activated
func (h *UnitStatusEventHandler) HandleLeaseActivated(ctx context.Context, event sharedDomain.DomainEvent) error {
	eventID := event.GetEventID().String()
	handlerName := "UnitStatusEventHandler.HandleLeaseActivated"

	if h.logger != nil {
		h.logger.Info("UnitStatusEventHandler received lease.activated event",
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
				return h.processLeaseActivated(ctx, event)
			},
		)
	}

	return h.processLeaseActivated(ctx, event)
}

// processLeaseActivated processes the lease activated event
func (h *UnitStatusEventHandler) processLeaseActivated(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Extract the event payload
	leaseEvent, ok := event.GetPayload().(rentalDomain.LeaseActivatedEvent)
	if !ok {
		// Try pointer type
		leaseEventPtr, ok := event.GetPayload().(*rentalDomain.LeaseActivatedEvent)
		if !ok {
			return h.handleGenericLeaseActivatedEvent(ctx, event)
		}
		leaseEvent = *leaseEventPtr
	}

	// Check if this lease has a unit associated
	if leaseEvent.UnitID == nil {
		if h.logger != nil {
			h.logger.Debug("Lease activated without unit, skipping unit status update",
				sharedDomain.Field{Key: "lease_id", Value: leaseEvent.LeaseID.String()})
		}
		return nil
	}

	// Get the unit
	unit, err := h.unitRepo.FindByID(ctx, *leaseEvent.UnitID)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to find unit for lease activation",
				sharedDomain.Field{Key: "unit_id", Value: leaseEvent.UnitID.String()},
				sharedDomain.Field{Key: "lease_id", Value: leaseEvent.LeaseID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to find unit: %w", err)
	}

	// Update unit status to rented using the guard method
	if err := unit.MarkOccupied(leaseEvent.LeaseID, leaseEvent.ActivatedBy); err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to mark unit as occupied",
				sharedDomain.Field{Key: "unit_id", Value: unit.ID.String()},
				sharedDomain.Field{Key: "lease_id", Value: leaseEvent.LeaseID.String()},
				sharedDomain.Field{Key: "current_status", Value: string(unit.Status)},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to mark unit as occupied: %w", err)
	}

	// Save the updated unit
	if err := h.unitRepo.Save(ctx, unit); err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to save unit status update",
				sharedDomain.Field{Key: "unit_id", Value: unit.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to save unit: %w", err)
	}

	if h.logger != nil {
		h.logger.Info("Unit status updated to rented on lease activation",
			sharedDomain.Field{Key: "unit_id", Value: unit.ID.String()},
			sharedDomain.Field{Key: "lease_id", Value: leaseEvent.LeaseID.String()},
			sharedDomain.Field{Key: "property_id", Value: leaseEvent.PropertyID.String()})
	}

	return nil
}

// handleGenericLeaseActivatedEvent handles the event when it comes as a generic payload
func (h *UnitStatusEventHandler) handleGenericLeaseActivatedEvent(ctx context.Context, event sharedDomain.DomainEvent) error {
	payload := event.GetPayload()
	eventData, ok := payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid event payload format for lease.activated")
	}

	// Extract unit_id from the event data
	unitIDStr, ok := eventData["unit_id"].(string)
	if !ok || unitIDStr == "" {
		if h.logger != nil {
			h.logger.Debug("Lease activated without unit_id in payload, skipping unit status update",
				sharedDomain.Field{Key: "lease_id", Value: event.GetAggregateID().String()})
		}
		return nil
	}

	unitID, err := sharedDomain.ParseID(unitIDStr)
	if err != nil {
		return fmt.Errorf("invalid unit_id in event: %w", err)
	}

	leaseID := event.GetAggregateID()
	activatedBy := event.GetUserID()

	// Get the unit
	unit, err := h.unitRepo.FindByID(ctx, unitID)
	if err != nil {
		return fmt.Errorf("failed to find unit: %w", err)
	}

	// Update unit status to rented
	if err := unit.MarkOccupied(leaseID, activatedBy); err != nil {
		return fmt.Errorf("failed to mark unit as occupied: %w", err)
	}

	// Save the updated unit
	if err := h.unitRepo.Save(ctx, unit); err != nil {
		return fmt.Errorf("failed to save unit: %w", err)
	}

	if h.logger != nil {
		h.logger.Info("Unit status updated to rented (generic handler)",
			sharedDomain.Field{Key: "unit_id", Value: unit.ID.String()},
			sharedDomain.Field{Key: "lease_id", Value: leaseID.String()})
	}

	return nil
}

// HandleLeaseTerminated handles the rental.lease.terminated event
// Updates the associated unit status to "available" when a lease is terminated
func (h *UnitStatusEventHandler) HandleLeaseTerminated(ctx context.Context, event sharedDomain.DomainEvent) error {
	eventID := event.GetEventID().String()
	handlerName := "UnitStatusEventHandler.HandleLeaseTerminated"

	if h.logger != nil {
		h.logger.Info("UnitStatusEventHandler received lease.terminated event",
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
				return h.processLeaseTerminated(ctx, event)
			},
		)
	}

	return h.processLeaseTerminated(ctx, event)
}

// processLeaseTerminated processes the lease terminated event
func (h *UnitStatusEventHandler) processLeaseTerminated(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Extract the event payload
	leaseEvent, ok := event.GetPayload().(rentalDomain.LeaseTerminatedEvent)
	if !ok {
		// Try pointer type
		leaseEventPtr, ok := event.GetPayload().(*rentalDomain.LeaseTerminatedEvent)
		if !ok {
			return h.handleGenericLeaseTerminatedEvent(ctx, event)
		}
		leaseEvent = *leaseEventPtr
	}

	// Check if this lease has a unit associated
	if leaseEvent.UnitID == nil {
		if h.logger != nil {
			h.logger.Debug("Lease terminated without unit, skipping unit status update",
				sharedDomain.Field{Key: "lease_id", Value: leaseEvent.LeaseID.String()})
		}
		return nil
	}

	// Get the unit
	unit, err := h.unitRepo.FindByID(ctx, *leaseEvent.UnitID)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to find unit for lease termination",
				sharedDomain.Field{Key: "unit_id", Value: leaseEvent.UnitID.String()},
				sharedDomain.Field{Key: "lease_id", Value: leaseEvent.LeaseID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to find unit: %w", err)
	}

	// Update unit status to available using the guard method
	if err := unit.Vacate(leaseEvent.LeaseID, leaseEvent.TerminatedBy); err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to vacate unit",
				sharedDomain.Field{Key: "unit_id", Value: unit.ID.String()},
				sharedDomain.Field{Key: "lease_id", Value: leaseEvent.LeaseID.String()},
				sharedDomain.Field{Key: "current_status", Value: string(unit.Status)},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to vacate unit: %w", err)
	}

	// Save the updated unit
	if err := h.unitRepo.Save(ctx, unit); err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to save unit status update",
				sharedDomain.Field{Key: "unit_id", Value: unit.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return fmt.Errorf("failed to save unit: %w", err)
	}

	if h.logger != nil {
		h.logger.Info("Unit status updated to available on lease termination",
			sharedDomain.Field{Key: "unit_id", Value: unit.ID.String()},
			sharedDomain.Field{Key: "lease_id", Value: leaseEvent.LeaseID.String()},
			sharedDomain.Field{Key: "property_id", Value: leaseEvent.PropertyID.String()})
	}

	return nil
}

// handleGenericLeaseTerminatedEvent handles the event when it comes as a generic payload
func (h *UnitStatusEventHandler) handleGenericLeaseTerminatedEvent(ctx context.Context, event sharedDomain.DomainEvent) error {
	payload := event.GetPayload()
	eventData, ok := payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid event payload format for lease.terminated")
	}

	// Extract unit_id from the event data
	unitIDStr, ok := eventData["unit_id"].(string)
	if !ok || unitIDStr == "" {
		if h.logger != nil {
			h.logger.Debug("Lease terminated without unit_id in payload, skipping unit status update",
				sharedDomain.Field{Key: "lease_id", Value: event.GetAggregateID().String()})
		}
		return nil
	}

	unitID, err := sharedDomain.ParseID(unitIDStr)
	if err != nil {
		return fmt.Errorf("invalid unit_id in event: %w", err)
	}

	leaseID := event.GetAggregateID()
	terminatedBy := event.GetUserID()

	// Get the unit
	unit, err := h.unitRepo.FindByID(ctx, unitID)
	if err != nil {
		return fmt.Errorf("failed to find unit: %w", err)
	}

	// Update unit status to available
	if err := unit.Vacate(leaseID, terminatedBy); err != nil {
		return fmt.Errorf("failed to vacate unit: %w", err)
	}

	// Save the updated unit
	if err := h.unitRepo.Save(ctx, unit); err != nil {
		return fmt.Errorf("failed to save unit: %w", err)
	}

	if h.logger != nil {
		h.logger.Info("Unit status updated to available (generic handler)",
			sharedDomain.Field{Key: "unit_id", Value: unit.ID.String()},
			sharedDomain.Field{Key: "lease_id", Value: leaseID.String()})
	}

	return nil
}

// GetLeaseActivatedEventType returns the event type for lease activated
func (h *UnitStatusEventHandler) GetLeaseActivatedEventType() string {
	return "rental.lease.activated"
}

// GetLeaseTerminatedEventType returns the event type for lease terminated
func (h *UnitStatusEventHandler) GetLeaseTerminatedEventType() string {
	return "rental.lease.terminated"
}

// RegisterUnitStatusEventHandler registers the handler with the event bus
func RegisterUnitStatusEventHandler(
	eventBus sharedDomain.EventBus,
	unitRepo propertyDomain.UnitRepository,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) error {
	handler := NewUnitStatusEventHandler(unitRepo, logger, inboxStore)

	// Subscribe to lease activated event
	if err := eventBus.Subscribe(handler.GetLeaseActivatedEventType(), &LeaseActivatedSubscriber{handler: handler}); err != nil {
		return fmt.Errorf("failed to subscribe to lease.activated: %w", err)
	}

	// Subscribe to lease terminated event
	if err := eventBus.Subscribe(handler.GetLeaseTerminatedEventType(), &LeaseTerminatedSubscriber{handler: handler}); err != nil {
		return fmt.Errorf("failed to subscribe to lease.terminated: %w", err)
	}

	if logger != nil {
		logger.Info("UnitStatusEventHandler registered",
			sharedDomain.Field{Key: "events", Value: []string{
				handler.GetLeaseActivatedEventType(),
				handler.GetLeaseTerminatedEventType(),
			}})
	}

	return nil
}

// LeaseActivatedSubscriber wraps the handler for lease activated events
type LeaseActivatedSubscriber struct {
	handler *UnitStatusEventHandler
}

// Handle implements the event handler interface
func (s *LeaseActivatedSubscriber) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	return s.handler.HandleLeaseActivated(ctx, event)
}

// GetEventType implements the EventHandler interface
func (s *LeaseActivatedSubscriber) GetEventType() string {
	return s.handler.GetLeaseActivatedEventType()
}

// LeaseTerminatedSubscriber wraps the handler for lease terminated events
type LeaseTerminatedSubscriber struct {
	handler *UnitStatusEventHandler
}

// Handle implements the event handler interface
func (s *LeaseTerminatedSubscriber) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	return s.handler.HandleLeaseTerminated(ctx, event)
}

// GetEventType implements the EventHandler interface
func (s *LeaseTerminatedSubscriber) GetEventType() string {
	return s.handler.GetLeaseTerminatedEventType()
}
