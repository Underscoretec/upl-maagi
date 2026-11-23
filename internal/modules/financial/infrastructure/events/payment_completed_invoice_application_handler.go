package events

import (
	"context"
	"encoding/json"
	"fmt"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// payment_completed_invoice_application_handler.go — applies a settled renter
// self-service mobile-money payment to the specific invoice it targeted
// (invoice_id set at initiation by PaymentHandler.InitiateMyPayment). Without
// this handler a completed payment only posts the ledger
// (PaymentCompletedLedgerHandler) — the invoice itself is left `sent` with an
// unchanged outstanding balance, so the renter's payment never shows as
// applied. This handler is independent of the ledger handler: both subscribe
// to the same "payment.completed" event (dispatched to all subscribed
// handlers in registration order — see e.g. invoice.created's statement +
// PDF handlers), and neither depends on the other's outcome or ordering.
//
// Durable + idempotent like its ledger sibling: delivery goes through the
// same inbox ProcessIdempotent (keyed on (event_id, handler_name), so this
// handler and the ledger handler each claim the SAME event independently),
// and the underlying application (PaymentService.ApplyCompletedPaymentToInvoice
// -> PaymentCorrelationService.CorrelatePayment) additionally dedups by the
// payment's own reference, so redelivery can never double-apply the payment.

// PaymentInvoiceApplier is the narrow slice of PaymentService this handler
// needs. Implemented by
// *financialServices.PaymentService.ApplyCompletedPaymentToInvoice.
type PaymentInvoiceApplier interface {
	ApplyCompletedPaymentToInvoice(ctx context.Context, paymentID, tenantID domain.ID) error
}

// PaymentCompletedInvoiceApplicationHandler applies a settled payment to the
// invoice it targeted.
type PaymentCompletedInvoiceApplicationHandler struct {
	applier    PaymentInvoiceApplier
	logger     domain.Logger
	inboxStore inbox.Store
}

// NewPaymentCompletedInvoiceApplicationHandler builds the handler.
func NewPaymentCompletedInvoiceApplicationHandler(applier PaymentInvoiceApplier, logger domain.Logger, inboxStore inbox.Store) *PaymentCompletedInvoiceApplicationHandler {
	return &PaymentCompletedInvoiceApplicationHandler{applier: applier, logger: logger, inboxStore: inboxStore}
}

// GetEventType is the event this handler subscribes to.
func (h *PaymentCompletedInvoiceApplicationHandler) GetEventType() string { return "payment.completed" }

// GetHandlerName identifies the handler for inbox idempotency bookkeeping.
func (h *PaymentCompletedInvoiceApplicationHandler) GetHandlerName() string {
	return "financial.PaymentCompletedInvoiceApplicationHandler"
}

// Handle applies the completed payment to its invoice, idempotently.
func (h *PaymentCompletedInvoiceApplicationHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	messageID := event.GetEventID().String()
	tenantID := event.GetTenantID()
	paymentID := event.GetAggregateID()

	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		tenantID.String(),
		messageID,
		h.GetHandlerName(),
		event.GetEventType(),
		payload,
		func(ctx context.Context) error {
			if h.logger != nil {
				h.logger.Info("Applying completed payment to its invoice",
					domain.Field{Key: "payment_id", Value: paymentID.String()},
					domain.Field{Key: "tenant_id", Value: tenantID.String()},
					domain.Field{Key: "event_id", Value: messageID},
				)
			}
			return h.applier.ApplyCompletedPaymentToInvoice(ctx, paymentID, tenantID)
		},
	)
}

// RegisterPaymentCompletedInvoiceApplicationHandler subscribes the handler to payment.completed.
func RegisterPaymentCompletedInvoiceApplicationHandler(eventBus domain.EventBus, applier PaymentInvoiceApplier, logger domain.Logger, inboxStore inbox.Store) error {
	handler := NewPaymentCompletedInvoiceApplicationHandler(applier, logger, inboxStore)
	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe payment completed invoice application handler: %w", err)
	}
	if logger != nil {
		logger.Info("Payment completed invoice application handler registered",
			domain.Field{Key: "event_type", Value: handler.GetEventType()})
	}
	return nil
}
