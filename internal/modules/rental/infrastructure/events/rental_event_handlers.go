package events

import (
	"context"
	"encoding/json"
	"fmt"

	"maagi/internal/modules/rental/application/interfaces"
	"maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
)

// RentalEventHandlers handles incoming events from other modules
type RentalEventHandlers struct {
	integrationService *services.RentalIntegrationService
	logger             domain.Logger
}

// NewRentalEventHandlers creates a new rental event handlers
func NewRentalEventHandlers(
	integrationService *services.RentalIntegrationService,
	logger domain.Logger,
) *RentalEventHandlers {
	return &RentalEventHandlers{
		integrationService: integrationService,
		logger:             logger,
	}
}

// HandlePropertyEvent handles property-related events
func (h *RentalEventHandlers) HandlePropertyEvent(ctx context.Context, event domain.DomainEvent) error {
	h.logger.Info("Handling property event",
		domain.Field{Key: "event_type", Value: event.GetEventType()},
		domain.Field{Key: "event_id", Value: event.GetEventID()},
	)

	switch event.GetEventType() {
	case "property.status_changed":
		return h.handlePropertyStatusChanged(ctx, event)
	case "property.ownership_transferred":
		return h.handlePropertyOwnershipTransferred(ctx, event)
	default:
		h.logger.Debug("Unhandled property event type",
			domain.Field{Key: "event_type", Value: event.GetEventType()},
		)
	}

	return nil
}

// HandlePaymentEvent handles payment-related events
func (h *RentalEventHandlers) HandlePaymentEvent(ctx context.Context, event domain.DomainEvent) error {
	h.logger.Info("Handling payment event",
		domain.Field{Key: "event_type", Value: event.GetEventType()},
		domain.Field{Key: "event_id", Value: event.GetEventID()},
	)

	switch event.GetEventType() {
	case "payment.completed":
		return h.handlePaymentCompleted(ctx, event)
	case "payment.failed":
		return h.handlePaymentFailed(ctx, event)
	case "payment.refunded":
		return h.handlePaymentRefunded(ctx, event)
	default:
		h.logger.Debug("Unhandled payment event type",
			domain.Field{Key: "event_type", Value: event.GetEventType()},
		)
	}

	return nil
}

// HandleInvoiceEvent handles invoice-related events
func (h *RentalEventHandlers) HandleInvoiceEvent(ctx context.Context, event domain.DomainEvent) error {
	h.logger.Info("Handling invoice event",
		domain.Field{Key: "event_type", Value: event.GetEventType()},
		domain.Field{Key: "event_id", Value: event.GetEventID()},
	)

	switch event.GetEventType() {
	case "invoice.created":
		return h.handleInvoiceCreated(ctx, event)
	case "invoice.paid":
		return h.handleInvoicePaid(ctx, event)
	case "invoice.overdue":
		return h.handleInvoiceOverdue(ctx, event)
	default:
		h.logger.Debug("Unhandled invoice event type",
			domain.Field{Key: "event_type", Value: event.GetEventType()},
		)
	}

	return nil
}

// Property event handlers

func (h *RentalEventHandlers) handlePropertyStatusChanged(ctx context.Context, event domain.DomainEvent) error {
	var statusChangedEvent interfaces.PropertyStatusChangedEvent
	
	// Convert payload to JSON bytes first
	payloadBytes, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}
	
	if err := json.Unmarshal(payloadBytes, &statusChangedEvent); err != nil {
		return fmt.Errorf("failed to unmarshal property status changed event: %w", err)
	}

	return h.integrationService.HandlePropertyStatusChange(ctx, statusChangedEvent)
}

func (h *RentalEventHandlers) handlePropertyOwnershipTransferred(ctx context.Context, event domain.DomainEvent) error {
	var ownershipEvent interfaces.PropertyOwnershipTransferredEvent
	
	// Convert payload to JSON bytes first
	payloadBytes, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}
	
	if err := json.Unmarshal(payloadBytes, &ownershipEvent); err != nil {
		return fmt.Errorf("failed to unmarshal property ownership transferred event: %w", err)
	}

	return h.integrationService.HandlePropertyOwnershipTransfer(ctx, ownershipEvent)
}

// Payment event handlers

func (h *RentalEventHandlers) handlePaymentCompleted(ctx context.Context, event domain.DomainEvent) error {
	var paymentEvent interfaces.PaymentCompletedEvent
	
	// Convert payload to JSON bytes first
	payloadBytes, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}
	
	if err := json.Unmarshal(payloadBytes, &paymentEvent); err != nil {
		return fmt.Errorf("failed to unmarshal payment completed event: %w", err)
	}

	return h.integrationService.HandlePaymentCompleted(ctx, paymentEvent)
}

func (h *RentalEventHandlers) handlePaymentFailed(ctx context.Context, event domain.DomainEvent) error {
	var paymentEvent interfaces.PaymentFailedEvent
	
	// Convert payload to JSON bytes first
	payloadBytes, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}
	
	if err := json.Unmarshal(payloadBytes, &paymentEvent); err != nil {
		return fmt.Errorf("failed to unmarshal payment failed event: %w", err)
	}

	return h.integrationService.HandlePaymentFailed(ctx, paymentEvent)
}

func (h *RentalEventHandlers) handlePaymentRefunded(ctx context.Context, event domain.DomainEvent) error {
	var paymentEvent interfaces.PaymentRefundedEvent
	
	// Convert payload to JSON bytes first
	payloadBytes, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}
	
	if err := json.Unmarshal(payloadBytes, &paymentEvent); err != nil {
		return fmt.Errorf("failed to unmarshal payment refunded event: %w", err)
	}

	return h.integrationService.HandlePaymentRefunded(ctx, paymentEvent)
}

// Invoice event handlers

func (h *RentalEventHandlers) handleInvoiceCreated(ctx context.Context, event domain.DomainEvent) error {
	h.logger.Info("Invoice created for rental",
		domain.Field{Key: "event_id", Value: event.GetEventID()},
	)
	// Could implement logic to track invoice creation
	return nil
}

func (h *RentalEventHandlers) handleInvoicePaid(ctx context.Context, event domain.DomainEvent) error {
	h.logger.Info("Invoice paid for rental",
		domain.Field{Key: "event_id", Value: event.GetEventID()},
	)
	// Could implement logic to handle invoice payment confirmation
	return nil
}

func (h *RentalEventHandlers) handleInvoiceOverdue(ctx context.Context, event domain.DomainEvent) error {
	h.logger.Info("Invoice overdue for rental",
		domain.Field{Key: "event_id", Value: event.GetEventID()},
	)
	// Could implement logic to handle overdue invoices (late fees, notifications, etc.)
	return nil
}

// Event handler wrappers that implement the EventHandler interface

type PropertyEventHandler struct {
	handlers *RentalEventHandlers
	eventType string
}

func (p *PropertyEventHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	return p.handlers.HandlePropertyEvent(ctx, event)
}

func (p *PropertyEventHandler) GetEventType() string {
	return p.eventType
}

type PaymentEventHandler struct {
	handlers *RentalEventHandlers
	eventType string
}

func (pe *PaymentEventHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	return pe.handlers.HandlePaymentEvent(ctx, event)
}

func (pe *PaymentEventHandler) GetEventType() string {
	return pe.eventType
}

// RegisterEventHandlers registers all rental event handlers with the event bus
func (h *RentalEventHandlers) RegisterEventHandlers(eventBus domain.EventBus) error {
	// Register property event handlers
	if err := eventBus.Subscribe("property.status_changed", &PropertyEventHandler{
		handlers: h,
		eventType: "property.status_changed",
	}); err != nil {
		return fmt.Errorf("failed to subscribe to property.status_changed: %w", err)
	}

	if err := eventBus.Subscribe("property.ownership_transferred", &PropertyEventHandler{
		handlers: h,
		eventType: "property.ownership_transferred",
	}); err != nil {
		return fmt.Errorf("failed to subscribe to property.ownership_transferred: %w", err)
	}

	// Register payment event handlers
	if err := eventBus.Subscribe("payment.completed", &PaymentEventHandler{
		handlers: h,
		eventType: "payment.completed",
	}); err != nil {
		return fmt.Errorf("failed to subscribe to payment.completed: %w", err)
	}

	if err := eventBus.Subscribe("payment.failed", &PaymentEventHandler{
		handlers: h,
		eventType: "payment.failed",
	}); err != nil {
		return fmt.Errorf("failed to subscribe to payment.failed: %w", err)
	}

	if err := eventBus.Subscribe("payment.refunded", &PaymentEventHandler{
		handlers: h,
		eventType: "payment.refunded",
	}); err != nil {
		return fmt.Errorf("failed to subscribe to payment.refunded: %w", err)
	}

	// Note: Invoice event handlers would be added here when needed
	// For now, we'll comment them out since HandleInvoiceEvent doesn't exist yet
	
	// if err := eventBus.Subscribe("invoice.created", &InvoiceEventHandler{
	// 	handlers: h,
	// 	eventType: "invoice.created",
	// }); err != nil {
	// 	return fmt.Errorf("failed to subscribe to invoice.created: %w", err)
	// }

	h.logger.Info("Rental event handlers registered successfully")
	return nil
}

// TODO: RentalEventPublisher would be implemented here when domain.NewDomainEvent is available
// For now, event publishing is handled directly in the integration service