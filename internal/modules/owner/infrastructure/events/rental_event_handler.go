package events

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	ownerInterfaces "maagi/internal/modules/owner/application/interfaces"
	ownerServices "maagi/internal/modules/owner/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// RentalEventHandler handles rental-module events that affect owner financial
// statements. It implements sharedDomain.EventHandler so it can be registered
// directly with the EventBus via EventSubscriberRegistry.
type RentalEventHandler struct {
	integrationService *ownerServices.FinancialIntegrationService
	rentalQuery        ownerInterfaces.RentalQueryServiceInterface
	logger             sharedDomain.Logger
	inboxStore         inbox.Store
	pilotPool          *pgxpool.Pool
}

// NewRentalEventHandler creates a new RentalEventHandler.
func NewRentalEventHandler(
	integrationService *ownerServices.FinancialIntegrationService,
	rentalQuery ownerInterfaces.RentalQueryServiceInterface,
	logger sharedDomain.Logger,
	inboxStore inbox.Store,
	pilotPool *pgxpool.Pool,
) *RentalEventHandler {
	return &RentalEventHandler{
		integrationService: integrationService,
		rentalQuery:        rentalQuery,
		logger:             logger,
		inboxStore:         inboxStore,
		pilotPool:          pilotPool,
	}
}

// Handle implements sharedDomain.EventHandler. It routes the generic DomainEvent
// to the appropriate typed handler based on the event type.
func (h *RentalEventHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	switch event.GetEventType() {
	case "rental.lease.activated":
		return h.handleLeaseActivatedEvent(ctx, event)
	case "rental.lease.terminated":
		return h.handleLeaseTerminatedEvent(ctx, event)
	default:
		h.logWarn("RentalEventHandler received unknown event type",
			sharedDomain.Field{Key: "event_type", Value: event.GetEventType()})
		return nil
	}
}

// GetEventType implements sharedDomain.EventHandler. The EventSubscriberRegistry
// registers this handler independently for each specific event type, so this
// method is used as a human-readable label rather than a subscription key.
func (h *RentalEventHandler) GetEventType() string {
	return "rental.*"
}

// HandleLeaseActivated processes a lease activation event. Out of scope for the
// current integration milestone — logs only.
func (h *RentalEventHandler) HandleLeaseActivated(ctx context.Context, event rentalDomain.LeaseActivatedEvent) error {
	h.logInfo("RentalEventHandler received rental.lease.activated (stub — out of scope)",
		sharedDomain.Field{Key: "lease_id", Value: event.LeaseID.String()},
		sharedDomain.Field{Key: "property_id", Value: event.PropertyID.String()},
	)
	return nil
}

// HandleLeaseTerminated processes a lease termination event. Out of scope for
// the current integration milestone — logs only.
func (h *RentalEventHandler) HandleLeaseTerminated(ctx context.Context, event rentalDomain.LeaseTerminatedEvent) error {
	h.logInfo("RentalEventHandler received rental.lease.terminated (stub — out of scope)",
		sharedDomain.Field{Key: "lease_id", Value: event.LeaseID.String()},
		sharedDomain.Field{Key: "property_id", Value: event.PropertyID.String()},
		sharedDomain.Field{Key: "reason", Value: event.TerminationReason},
	)
	return nil
}

// handleLeaseActivatedEvent routes the generic DomainEvent to HandleLeaseActivated.
func (h *RentalEventHandler) handleLeaseActivatedEvent(ctx context.Context, event sharedDomain.DomainEvent) error {
	activatedEvent, err := extractLeaseActivatedEvent(event)
	if err != nil {
		return fmt.Errorf("rental_event_handler: failed to extract LeaseActivatedEvent: %w", err)
	}
	return h.HandleLeaseActivated(ctx, *activatedEvent)
}

// handleLeaseTerminatedEvent routes the generic DomainEvent to HandleLeaseTerminated.
func (h *RentalEventHandler) handleLeaseTerminatedEvent(ctx context.Context, event sharedDomain.DomainEvent) error {
	terminatedEvent, err := extractLeaseTerminatedEvent(event)
	if err != nil {
		return fmt.Errorf("rental_event_handler: failed to extract LeaseTerminatedEvent: %w", err)
	}
	return h.HandleLeaseTerminated(ctx, *terminatedEvent)
}

// extractLeaseActivatedEvent converts a generic DomainEvent to a typed
// LeaseActivatedEvent using the same two-step strategy.
func extractLeaseActivatedEvent(event sharedDomain.DomainEvent) (*rentalDomain.LeaseActivatedEvent, error) {
	if typed, ok := event.GetPayload().(rentalDomain.LeaseActivatedEvent); ok {
		return &typed, nil
	}
	if typed, ok := event.GetPayload().(*rentalDomain.LeaseActivatedEvent); ok {
		return typed, nil
	}

	raw, err := json.Marshal(event.GetPayload())
	if err != nil {
		return nil, fmt.Errorf("failed to marshal event payload: %w", err)
	}
	var typed rentalDomain.LeaseActivatedEvent
	if err := json.Unmarshal(raw, &typed); err != nil {
		return nil, fmt.Errorf("failed to unmarshal as LeaseActivatedEvent: %w", err)
	}
	return &typed, nil
}

// extractLeaseTerminatedEvent converts a generic DomainEvent to a typed
// LeaseTerminatedEvent using the same two-step strategy.
func extractLeaseTerminatedEvent(event sharedDomain.DomainEvent) (*rentalDomain.LeaseTerminatedEvent, error) {
	if typed, ok := event.GetPayload().(rentalDomain.LeaseTerminatedEvent); ok {
		return &typed, nil
	}
	if typed, ok := event.GetPayload().(*rentalDomain.LeaseTerminatedEvent); ok {
		return typed, nil
	}

	raw, err := json.Marshal(event.GetPayload())
	if err != nil {
		return nil, fmt.Errorf("failed to marshal event payload: %w", err)
	}
	var typed rentalDomain.LeaseTerminatedEvent
	if err := json.Unmarshal(raw, &typed); err != nil {
		return nil, fmt.Errorf("failed to unmarshal as LeaseTerminatedEvent: %w", err)
	}
	return &typed, nil
}

// logInfo logs at INFO level, guarding against a nil logger.
func (h *RentalEventHandler) logInfo(msg string, fields ...sharedDomain.Field) {
	if h.logger != nil {
		h.logger.Info(msg, fields...)
	}
}

// logWarn logs at WARN level, guarding against a nil logger.
func (h *RentalEventHandler) logWarn(msg string, fields ...sharedDomain.Field) {
	if h.logger != nil {
		h.logger.Warn(msg, fields...)
	}
}
