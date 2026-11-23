package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// RenterStatusEventHandler handles lease lifecycle events to update renter status
// This enables cross-aggregate coordination between Lease and Renter aggregates
type RenterStatusEventHandler struct {
	renterRepo rentalDomain.RenterProfileRepository
	leaseRepo  rentalDomain.LeaseRepository
	logger     sharedDomain.Logger
	inboxStore inbox.Store
}

// NewRenterStatusEventHandler creates a new renter status event handler
func NewRenterStatusEventHandler(
	renterRepo rentalDomain.RenterProfileRepository,
	leaseRepo rentalDomain.LeaseRepository,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) *RenterStatusEventHandler {
	return &RenterStatusEventHandler{
		renterRepo: renterRepo,
		leaseRepo:  leaseRepo,
		logger:     logger,
		inboxStore: inboxStore,
	}
}

// HandleLeaseActivated handles the rental.lease.activated event
// Updates the renter status to "active" when a lease is activated
func (h *RenterStatusEventHandler) HandleLeaseActivated(ctx context.Context, event sharedDomain.DomainEvent) error {
	eventID := event.GetEventID().String()
	handlerName := "RenterStatusEventHandler.HandleLeaseActivated"

	if h.logger != nil {
		h.logger.Info("RenterStatusEventHandler received lease.activated event",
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
func (h *RenterStatusEventHandler) processLeaseActivated(ctx context.Context, event sharedDomain.DomainEvent) error {
	tenantID := event.GetTenantID()
	activatedBy := event.GetUserID()

	// Extract renter IDs from the event
	renterIDs := h.extractRenterIDs(event)
	if len(renterIDs) == 0 {
		if h.logger != nil {
			h.logger.Debug("Lease activated without renter IDs, skipping renter status update",
				sharedDomain.Field{Key: "lease_id", Value: event.GetAggregateID().String()})
		}
		return nil
	}

	// Update each renter's status to active
	for _, renterID := range renterIDs {
		if err := h.updateRenterToActive(ctx, renterID, tenantID, activatedBy, event.GetAggregateID()); err != nil {
			if h.logger != nil {
				h.logger.Error("Failed to update renter status to active",
					sharedDomain.Field{Key: "renter_id", Value: renterID.String()},
					sharedDomain.Field{Key: "lease_id", Value: event.GetAggregateID().String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
			}
			// Continue with other renters even if one fails
			continue
		}

		if h.logger != nil {
			h.logger.Info("Renter status updated to active on lease activation",
				sharedDomain.Field{Key: "renter_id", Value: renterID.String()},
				sharedDomain.Field{Key: "lease_id", Value: event.GetAggregateID().String()})
		}
	}

	return nil
}

// updateRenterToActive updates a renter's status to active
func (h *RenterStatusEventHandler) updateRenterToActive(ctx context.Context, renterID, tenantID, updatedBy, leaseID sharedDomain.ID) error {
	// Get the renter
	renter, err := h.renterRepo.GetByIDWithTenant(ctx, renterID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to find renter: %w", err)
	}

	// Only update if not already active
	if renter.Status == rentalDomain.RenterStatusActive {
		return nil
	}

	// Update status to active
	reason := fmt.Sprintf("Lease activated: %s", leaseID.String())
	if err := renter.ChangeStatus(rentalDomain.RenterStatusActive, reason, updatedBy, nil); err != nil {
		return fmt.Errorf("failed to change renter status: %w", err)
	}

	// Save the updated renter
	if err := h.renterRepo.Update(ctx, renter); err != nil {
		return fmt.Errorf("failed to save renter: %w", err)
	}

	return nil
}

// HandleLeaseTerminated handles the rental.lease.terminated event
// Updates the renter status to "former" if no other active leases exist
func (h *RenterStatusEventHandler) HandleLeaseTerminated(ctx context.Context, event sharedDomain.DomainEvent) error {
	eventID := event.GetEventID().String()
	handlerName := "RenterStatusEventHandler.HandleLeaseTerminated"

	if h.logger != nil {
		h.logger.Info("RenterStatusEventHandler received lease.terminated event",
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
func (h *RenterStatusEventHandler) processLeaseTerminated(ctx context.Context, event sharedDomain.DomainEvent) error {
	tenantID := event.GetTenantID()
	terminatedBy := event.GetUserID()
	leaseID := event.GetAggregateID()

	// Extract renter IDs from the event
	renterIDs := h.extractRenterIDs(event)
	if len(renterIDs) == 0 {
		if h.logger != nil {
			h.logger.Debug("Lease terminated without renter IDs, skipping renter status update",
				sharedDomain.Field{Key: "lease_id", Value: leaseID.String()})
		}
		return nil
	}

	// Check each renter for other active leases and update status if needed
	for _, renterID := range renterIDs {
		if err := h.updateRenterOnTermination(ctx, renterID, tenantID, terminatedBy, leaseID); err != nil {
			if h.logger != nil {
				h.logger.Error("Failed to update renter status on lease termination",
					sharedDomain.Field{Key: "renter_id", Value: renterID.String()},
					sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
			}
			// Continue with other renters even if one fails
			continue
		}
	}

	return nil
}

// updateRenterOnTermination updates a renter's status based on their remaining active leases
func (h *RenterStatusEventHandler) updateRenterOnTermination(ctx context.Context, renterID, tenantID, terminatedBy, terminatedLeaseID sharedDomain.ID) error {
	// Get the renter
	renter, err := h.renterRepo.GetByIDWithTenant(ctx, renterID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to find renter: %w", err)
	}

	// Check if renter has other active leases
	hasOtherActiveLeases, err := h.hasOtherActiveLeases(ctx, renterID, tenantID, terminatedLeaseID)
	if err != nil {
		return fmt.Errorf("failed to check for other active leases: %w", err)
	}

	if hasOtherActiveLeases {
		if h.logger != nil {
			h.logger.Debug("Renter has other active leases, not updating status",
				sharedDomain.Field{Key: "renter_id", Value: renterID.String()},
				sharedDomain.Field{Key: "terminated_lease_id", Value: terminatedLeaseID.String()})
		}
		return nil
	}

	// Update status to former
	reason := fmt.Sprintf("Lease terminated: %s (no other active leases)", terminatedLeaseID.String())
	if err := renter.ChangeStatus(rentalDomain.RenterStatusFormer, reason, terminatedBy, nil); err != nil {
		return fmt.Errorf("failed to change renter status: %w", err)
	}

	// Save the updated renter
	if err := h.renterRepo.Update(ctx, renter); err != nil {
		return fmt.Errorf("failed to save renter: %w", err)
	}

	if h.logger != nil {
		h.logger.Info("Renter status updated to former on lease termination",
			sharedDomain.Field{Key: "renter_id", Value: renterID.String()},
			sharedDomain.Field{Key: "lease_id", Value: terminatedLeaseID.String()})
	}

	return nil
}

// hasOtherActiveLeases checks if a renter has active leases other than the specified one
func (h *RenterStatusEventHandler) hasOtherActiveLeases(ctx context.Context, renterID, tenantID, excludeLeaseID sharedDomain.ID) (bool, error) {
	// Use the search criteria to find active leases for this renter
	activeStatus := rentalDomain.LeaseStatusActive
	searchCriteria := rentalDomain.LeaseSearchCriteria{
		TenantID: tenantID,
		RenterID: &renterID,
		Status:   &activeStatus,
		Limit:    10, // We only need to know if there's at least one
	}

	leases, err := h.leaseRepo.Search(ctx, searchCriteria)
	if err != nil {
		return false, fmt.Errorf("failed to search for active leases: %w", err)
	}

	// Check if there are any active leases other than the excluded one
	for _, lease := range leases {
		if lease.ID != excludeLeaseID {
			return true, nil
		}
	}

	return false, nil
}

// extractRenterIDs extracts renter IDs from the event payload
func (h *RenterStatusEventHandler) extractRenterIDs(event sharedDomain.DomainEvent) []sharedDomain.ID {
	var renterIDs []sharedDomain.ID

	// Try typed LeaseActivatedEvent
	if leaseEvent, ok := event.GetPayload().(rentalDomain.LeaseActivatedEvent); ok {
		if len(leaseEvent.RenterIDs) > 0 {
			return leaseEvent.RenterIDs
		}
		return renterIDs
	}

	// Try typed LeaseTerminatedEvent
	if leaseEvent, ok := event.GetPayload().(rentalDomain.LeaseTerminatedEvent); ok {
		if len(leaseEvent.RenterIDs) > 0 {
			return leaseEvent.RenterIDs
		}
		return renterIDs
	}

	// Try pointer types
	if leaseEvent, ok := event.GetPayload().(*rentalDomain.LeaseActivatedEvent); ok {
		if len(leaseEvent.RenterIDs) > 0 {
			return leaseEvent.RenterIDs
		}
		return renterIDs
	}

	if leaseEvent, ok := event.GetPayload().(*rentalDomain.LeaseTerminatedEvent); ok {
		if len(leaseEvent.RenterIDs) > 0 {
			return leaseEvent.RenterIDs
		}
		return renterIDs
	}

	// Try generic map payload
	eventData, ok := event.GetPayload().(map[string]interface{})
	if !ok {
		return renterIDs
	}

	// Extract renter_ids array from the event data
	renterIDsInterface, ok := eventData["renter_ids"].([]interface{})
	if !ok {
		return renterIDs
	}

	for _, idInterface := range renterIDsInterface {
		idStr, ok := idInterface.(string)
		if !ok {
			continue
		}
		id, err := sharedDomain.ParseID(idStr)
		if err != nil {
			continue
		}
		renterIDs = append(renterIDs, id)
	}

	return renterIDs
}

// GetLeaseActivatedEventType returns the event type for lease activated
func (h *RenterStatusEventHandler) GetLeaseActivatedEventType() string {
	return "rental.lease.activated"
}

// GetLeaseTerminatedEventType returns the event type for lease terminated
func (h *RenterStatusEventHandler) GetLeaseTerminatedEventType() string {
	return "rental.lease.terminated"
}

// RegisterRenterStatusEventHandler registers the handler with the event bus
func RegisterRenterStatusEventHandler(
	eventBus sharedDomain.EventBus,
	renterRepo rentalDomain.RenterProfileRepository,
	leaseRepo rentalDomain.LeaseRepository,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
) error {
	handler := NewRenterStatusEventHandler(renterRepo, leaseRepo, logger, inboxStore)

	// Subscribe to lease activated event
	if err := eventBus.Subscribe(handler.GetLeaseActivatedEventType(), &RenterLeaseActivatedSubscriber{handler: handler}); err != nil {
		return fmt.Errorf("failed to subscribe to lease.activated: %w", err)
	}

	// Subscribe to lease terminated event
	if err := eventBus.Subscribe(handler.GetLeaseTerminatedEventType(), &RenterLeaseTerminatedSubscriber{handler: handler}); err != nil {
		return fmt.Errorf("failed to subscribe to lease.terminated: %w", err)
	}

	if logger != nil {
		logger.Info("RenterStatusEventHandler registered",
			sharedDomain.Field{Key: "events", Value: []string{
				handler.GetLeaseActivatedEventType(),
				handler.GetLeaseTerminatedEventType(),
			}})
	}

	return nil
}

// RenterLeaseActivatedSubscriber wraps the handler for lease activated events
type RenterLeaseActivatedSubscriber struct {
	handler *RenterStatusEventHandler
}

// Handle implements the event handler interface
func (s *RenterLeaseActivatedSubscriber) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	return s.handler.HandleLeaseActivated(ctx, event)
}

// GetEventType implements the EventHandler interface
func (s *RenterLeaseActivatedSubscriber) GetEventType() string {
	return s.handler.GetLeaseActivatedEventType()
}

// RenterLeaseTerminatedSubscriber wraps the handler for lease terminated events
type RenterLeaseTerminatedSubscriber struct {
	handler *RenterStatusEventHandler
}

// Handle implements the event handler interface
func (s *RenterLeaseTerminatedSubscriber) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	return s.handler.HandleLeaseTerminated(ctx, event)
}

// GetEventType implements the EventHandler interface
func (s *RenterLeaseTerminatedSubscriber) GetEventType() string {
	return s.handler.GetLeaseTerminatedEventType()
}
