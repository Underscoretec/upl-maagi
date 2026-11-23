package events

import (
	"context"
	"encoding/json"
	"fmt"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// payment_completed_ledger_handler.go — the durable settle-then-post consumer
// (mobile-money Phase 0, P0-3). When a payment settles, ProcessWebhook flips the
// status and enqueues a payment.completed event in ONE tx; this handler posts the
// rent-collection ledger entry. It replaces the old fire-and-forget goroutine:
// delivery is durable (outbox) and idempotent (inbox ProcessIdempotent + the
// ledger's (tenant, source_type, source_id) uniqueness guard inside the poster).

// PaymentLedgerPoster is the narrow slice of PaymentService this handler needs.
// Implemented by *financialServices.PaymentService.PostCompletedPaymentToLedger.
type PaymentLedgerPoster interface {
	PostCompletedPaymentToLedger(ctx context.Context, paymentID, tenantID domain.ID) error
}

// PaymentCompletedLedgerHandler posts the ledger for a settled payment.
type PaymentCompletedLedgerHandler struct {
	poster     PaymentLedgerPoster
	logger     domain.Logger
	inboxStore inbox.Store
}

// NewPaymentCompletedLedgerHandler builds the handler.
func NewPaymentCompletedLedgerHandler(poster PaymentLedgerPoster, logger domain.Logger, inboxStore inbox.Store) *PaymentCompletedLedgerHandler {
	return &PaymentCompletedLedgerHandler{poster: poster, logger: logger, inboxStore: inboxStore}
}

// GetEventType is the event this handler subscribes to.
func (h *PaymentCompletedLedgerHandler) GetEventType() string { return "payment.completed" }

// GetHandlerName identifies the handler for inbox idempotency bookkeeping.
func (h *PaymentCompletedLedgerHandler) GetHandlerName() string {
	return "financial.PaymentCompletedLedgerHandler"
}

// Handle posts the ledger entry for the completed payment, idempotently.
func (h *PaymentCompletedLedgerHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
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
				h.logger.Info("Posting ledger for completed payment",
					domain.Field{Key: "payment_id", Value: paymentID.String()},
					domain.Field{Key: "tenant_id", Value: tenantID.String()},
					domain.Field{Key: "event_id", Value: messageID},
				)
			}
			return h.poster.PostCompletedPaymentToLedger(ctx, paymentID, tenantID)
		},
	)
}

// RegisterPaymentCompletedLedgerHandler subscribes the handler to payment.completed.
func RegisterPaymentCompletedLedgerHandler(eventBus domain.EventBus, poster PaymentLedgerPoster, logger domain.Logger, inboxStore inbox.Store) error {
	handler := NewPaymentCompletedLedgerHandler(poster, logger, inboxStore)
	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe payment completed ledger handler: %w", err)
	}
	if logger != nil {
		logger.Info("Payment completed ledger handler registered",
			domain.Field{Key: "event_type", Value: handler.GetEventType()})
	}
	return nil
}
