package events

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	ownerInterfaces "maagi/internal/modules/owner/application/interfaces"
	ownerServices "maagi/internal/modules/owner/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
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
	case "rental.payment.received":
		return h.handlePaymentReceivedEvent(ctx, event)
	case "rental.payment.overdue":
		return h.handlePaymentOverdueEvent(ctx, event)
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

// handlePaymentReceivedEvent extracts a PaymentReceivedEvent from the generic
// DomainEvent, applies inbox idempotency, resolves lease details, and delegates
// financial processing to FinancialIntegrationService.
func (h *RentalEventHandler) handlePaymentReceivedEvent(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Extract the typed event from the payload.
	paymentEvent, err := extractPaymentReceivedEvent(event)
	if err != nil {
		return fmt.Errorf("rental_event_handler: failed to extract PaymentReceivedEvent: %w", err)
	}
	return h.HandlePaymentReceived(ctx, *paymentEvent)
}

// HandlePaymentReceived processes a rent payment received event.
//   - Checks idempotency via InboxStore so NATS redeliveries are no-ops.
//   - Resolves the lease to get PropertyID and RenterID.
//   - Delegates to FinancialIntegrationService.OnRentPaymentReceived which
//     handles owner lookup, draft statement creation, and commission calculation.
func (h *RentalEventHandler) HandlePaymentReceived(ctx context.Context, event rentalDomain.PaymentReceivedEvent) error {
	eventID := event.GetEventID().String()
	tenantID := event.TenantID
	handlerName := "RentalEventHandler.HandlePaymentReceived"
	eventType := event.GetEventType()

	h.logInfo("RentalEventHandler received rental.payment.received",
		sharedDomain.Field{Key: "event_id", Value: eventID},
		sharedDomain.Field{Key: "payment_id", Value: event.PaymentID.String()},
		sharedDomain.Field{Key: "lease_id", Value: event.LeaseID.String()},
		sharedDomain.Field{Key: "amount", Value: event.AmountPaid.Amount},
	)

	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("rental_event_handler: failed to marshal PaymentReceivedEvent payload: %w", err)
	}

	process := func(ctx context.Context) error {
		return h.processPaymentReceived(ctx, event)
	}

	if h.inboxStore != nil {
		return h.inboxStore.ProcessIdempotent(
			ctx,
			tenantID.String(),
			eventID,
			handlerName,
			eventType,
			payload,
			process,
		)
	}

	return process(ctx)
}

// processPaymentReceived performs the actual work for a payment received event.
// It wraps all DB queries in RunInBackgroundRLSContext because event handlers
// run outside HTTP request context and RLS-protected tables (e.g. rental.leases)
// require tenant context to be readable.
func (h *RentalEventHandler) processPaymentReceived(ctx context.Context, event rentalDomain.PaymentReceivedEvent) error {
	if h.rentalQuery == nil {
		return fmt.Errorf("rental_event_handler: rentalQuery service is not configured — cannot process payment event")
	}

	work := func(workCtx context.Context) error {
		// Resolve lease to obtain PropertyID and RenterID via the port.
		lease, err := h.rentalQuery.GetLeaseByID(workCtx, event.LeaseID, event.TenantID)
		if err != nil {
			return fmt.Errorf("rental_event_handler: failed to get lease %s: %w", event.LeaseID.String(), err)
		}

		if err := h.integrationService.OnRentPaymentReceived(
			workCtx,
			event.PaymentID,
			event.LeaseID,
			lease.PropertyID,
			lease.RenterID,
			event.AmountPaid,
			event.PaymentMethod,
			event.TransactionID,
			event.PaidAt,
			event.TenantID,
		); err != nil {
			return fmt.Errorf("rental_event_handler: OnRentPaymentReceived failed for lease %s: %w",
				event.LeaseID.String(), err)
		}

		h.logInfo("Successfully processed rental.payment.received",
			sharedDomain.Field{Key: "payment_id", Value: event.PaymentID.String()},
			sharedDomain.Field{Key: "lease_id", Value: event.LeaseID.String()},
			sharedDomain.Field{Key: "property_id", Value: lease.PropertyID.String()},
		)

		return nil
	}

	// In production, wrap in a tenant-scoped pgx tx (RLS GUC + SET ROLE) for
	// background event processing. When the pool is nil (unit tests), execute directly.
	if h.pilotPool != nil {
		return database.RunInTenantTx(ctx, h.pilotPool, event.TenantID.String(), database.RoleAppUser, func(txCtx context.Context, _ pgx.Tx) error {
			return work(txCtx)
		})
	}
	return work(ctx)
}

// HandlePaymentOverdue processes a payment overdue event. Out of scope for the
// current integration milestone — logs only.
func (h *RentalEventHandler) HandlePaymentOverdue(ctx context.Context, event rentalDomain.PaymentOverdueEvent) error {
	h.logInfo("RentalEventHandler received rental.payment.overdue (stub — out of scope)",
		sharedDomain.Field{Key: "payment_id", Value: event.PaymentID.String()},
		sharedDomain.Field{Key: "lease_id", Value: event.LeaseID.String()},
		sharedDomain.Field{Key: "days_overdue", Value: event.DaysOverdue},
	)
	return nil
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

// handlePaymentOverdueEvent routes the generic DomainEvent to HandlePaymentOverdue.
func (h *RentalEventHandler) handlePaymentOverdueEvent(ctx context.Context, event sharedDomain.DomainEvent) error {
	overdueEvent, err := extractPaymentOverdueEvent(event)
	if err != nil {
		return fmt.Errorf("rental_event_handler: failed to extract PaymentOverdueEvent: %w", err)
	}
	return h.HandlePaymentOverdue(ctx, *overdueEvent)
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

// extractPaymentReceivedEvent converts a generic DomainEvent to a typed
// PaymentReceivedEvent. It first tries a type assertion on the payload, then
// falls back to JSON round-trip for events arriving over the wire.
func extractPaymentReceivedEvent(event sharedDomain.DomainEvent) (*rentalDomain.PaymentReceivedEvent, error) {
	// Fast path: payload is already the typed event.
	if typed, ok := event.GetPayload().(rentalDomain.PaymentReceivedEvent); ok {
		return &typed, nil
	}
	if typed, ok := event.GetPayload().(*rentalDomain.PaymentReceivedEvent); ok {
		return typed, nil
	}

	// Slow path: re-encode payload as JSON and unmarshal into the concrete type.
	raw, err := json.Marshal(event.GetPayload())
	if err != nil {
		return nil, fmt.Errorf("failed to marshal event payload: %w", err)
	}
	var typed rentalDomain.PaymentReceivedEvent
	if err := json.Unmarshal(raw, &typed); err != nil {
		return nil, fmt.Errorf("failed to unmarshal as PaymentReceivedEvent: %w", err)
	}
	return &typed, nil
}

// extractPaymentOverdueEvent converts a generic DomainEvent to a typed
// PaymentOverdueEvent using the same two-step strategy.
func extractPaymentOverdueEvent(event sharedDomain.DomainEvent) (*rentalDomain.PaymentOverdueEvent, error) {
	if typed, ok := event.GetPayload().(rentalDomain.PaymentOverdueEvent); ok {
		return &typed, nil
	}
	if typed, ok := event.GetPayload().(*rentalDomain.PaymentOverdueEvent); ok {
		return typed, nil
	}

	raw, err := json.Marshal(event.GetPayload())
	if err != nil {
		return nil, fmt.Errorf("failed to marshal event payload: %w", err)
	}
	var typed rentalDomain.PaymentOverdueEvent
	if err := json.Unmarshal(raw, &typed); err != nil {
		return nil, fmt.Errorf("failed to unmarshal as PaymentOverdueEvent: %w", err)
	}
	return &typed, nil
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
