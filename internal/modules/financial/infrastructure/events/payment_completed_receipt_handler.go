package events

import (
	"context"
	"encoding/json"
	"fmt"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// payment_completed_receipt_handler.go — mints the official numbered payment
// receipt when a payment settles (payment.completed), so a renter (or the
// agency) can download a proof-of-payment. Independent of its two siblings
// (PaymentCompletedLedgerHandler, PaymentCompletedInvoiceApplicationHandler):
// all three subscribe to the same "payment.completed" event (dispatched to
// every subscribed handler in registration order), and none depends on the
// others' outcome or ordering.
//
// Durable + idempotent like its siblings: delivery goes through the same
// inbox ProcessIdempotent (keyed on (event_id, handler_name), so this handler
// claims the event independently of the other two), and the underlying
// application (ReceiptIssuer.IssueForPayment) additionally dedups by the
// payment's own id (one receipt per payment, enforced by a unique index and
// an in-tx idempotency probe), so redelivery can never mint a duplicate
// receipt.

// PaymentReceiptIssuer is the narrow slice of ReceiptIssuer this handler
// needs. Implemented by *financialServices.ReceiptIssuer.IssueForPayment.
type PaymentReceiptIssuer interface {
	IssueForPayment(ctx context.Context, paymentID, tenantID domain.ID) error
}

// PaymentCompletedReceiptHandler issues the numbered receipt for a settled payment.
type PaymentCompletedReceiptHandler struct {
	issuer     PaymentReceiptIssuer
	logger     domain.Logger
	inboxStore inbox.Store
}

// NewPaymentCompletedReceiptHandler builds the handler.
func NewPaymentCompletedReceiptHandler(issuer PaymentReceiptIssuer, logger domain.Logger, inboxStore inbox.Store) *PaymentCompletedReceiptHandler {
	return &PaymentCompletedReceiptHandler{issuer: issuer, logger: logger, inboxStore: inboxStore}
}

// GetEventType is the event this handler subscribes to.
func (h *PaymentCompletedReceiptHandler) GetEventType() string { return "payment.completed" }

// GetHandlerName identifies the handler for inbox idempotency bookkeeping.
func (h *PaymentCompletedReceiptHandler) GetHandlerName() string {
	return "financial.PaymentCompletedReceiptHandler"
}

// Handle issues the receipt for the completed payment, idempotently.
func (h *PaymentCompletedReceiptHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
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
				h.logger.Info("Issuing receipt for completed payment",
					domain.Field{Key: "payment_id", Value: paymentID.String()},
					domain.Field{Key: "tenant_id", Value: tenantID.String()},
					domain.Field{Key: "event_id", Value: messageID},
				)
			}
			return h.issuer.IssueForPayment(ctx, paymentID, tenantID)
		},
	)
}

// RegisterPaymentCompletedReceiptHandler subscribes the handler to payment.completed.
func RegisterPaymentCompletedReceiptHandler(eventBus domain.EventBus, issuer PaymentReceiptIssuer, logger domain.Logger, inboxStore inbox.Store) error {
	handler := NewPaymentCompletedReceiptHandler(issuer, logger, inboxStore)
	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe payment completed receipt handler: %w", err)
	}
	if logger != nil {
		logger.Info("Payment completed receipt handler registered",
			domain.Field{Key: "event_type", Value: handler.GetEventType()})
	}
	return nil
}
