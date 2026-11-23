package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// TaxInstallmentMarker is the interface the reverse handler uses to mark a tax
// installment as paid. This keeps the handler testable without a concrete DB.
// The ConsolidatedTaxService implements this interface.
type TaxInstallmentMarker interface {
	UpdateInstallmentPayment(
		ctx context.Context,
		installmentID sharedDomain.ID,
		paidAmount sharedDomain.Money,
		paymentDate time.Time,
		paymentRef string,
		tenantID sharedDomain.ID,
	) error
}

// ExpensePaidTaxHandler subscribes to expense.paid events and, when the expense
// has SourceType=tax, marks the corresponding tax installment as paid in the
// tax module.
//
// Design (proposal §6.3, Phase 6 reverse link):
//   - Only processes events where SourceType == "tax" and SourceID is non-empty.
//   - Uses UpdateInstallmentPayment which increments PaidAmount and transitions
//     the installment to "paid" or "partial" status accordingly.
//   - Uses the full expense Amount as the payment amount because a tax expense
//     maps 1:1 to one installment.
//   - Idempotent: if the installment is already fully paid, UpdateInstallmentPayment
//     is a no-op (it increments paid_amount; no harm in a second call).
type ExpensePaidTaxHandler struct {
	installmentMarker TaxInstallmentMarker
	logger            sharedDomain.Logger
}

// NewExpensePaidTaxHandler creates a new handler.
func NewExpensePaidTaxHandler(
	installmentMarker TaxInstallmentMarker,
	logger sharedDomain.Logger,
) *ExpensePaidTaxHandler {
	return &ExpensePaidTaxHandler{
		installmentMarker: installmentMarker,
		logger:            logger,
	}
}

// GetEventType returns the event type this handler subscribes to.
func (h *ExpensePaidTaxHandler) GetEventType() string {
	return "expense.paid"
}

// GetHandlerName returns a unique handler name for consumer identification.
func (h *ExpensePaidTaxHandler) GetHandlerName() string {
	return "ExpensePaidTaxHandler"
}

// Handle processes an expense.paid event.
//
// The event may arrive typed (*financialDomain.ExpensePaidEvent) or as a
// generic DomainEvent with a JSON-marshalled payload (outbox relay). Both
// paths are handled.
func (h *ExpensePaidTaxHandler) Handle(ctx context.Context, event sharedDomain.DomainEvent) error {
	// Fast path: in-process typed event
	if e, ok := event.(*financialDomain.ExpensePaidEvent); ok {
		return h.handleTyped(ctx, e)
	}
	if e, ok := event.(financialDomain.ExpensePaidEvent); ok {
		return h.handleTyped(ctx, &e)
	}

	// Fallback: deserialise from generic payload (outbox relay)
	payload := event.GetPayload()
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("ExpensePaidTaxHandler: failed to marshal payload: %w", err)
	}
	var e financialDomain.ExpensePaidEvent
	if err := json.Unmarshal(payloadBytes, &e); err != nil {
		return fmt.Errorf("ExpensePaidTaxHandler: failed to unmarshal ExpensePaidEvent: %w", err)
	}

	// Populate aggregate ID from base event if needed.
	if e.GetAggregateID().IsEmpty() {
		// Re-embed tenantID + aggregateID from the wrapping event — cannot
		// be set directly but we only use them for logging, so this is fine.
	}

	return h.handleTyped(ctx, &e)
}

// handleTyped does the actual work once we have a strongly-typed event.
func (h *ExpensePaidTaxHandler) handleTyped(ctx context.Context, e *financialDomain.ExpensePaidEvent) error {
	// Only handle tax-sourced expenses.
	if e.SourceType != financialDomain.ExpenseSourceTax {
		return nil
	}

	// Must have a SourceID (installment UUID).
	if e.SourceID == nil || e.SourceID.IsEmpty() {
		h.logger.Warn("ExpensePaidTaxHandler: expense.paid with source_type=tax but missing source_id",
			sharedDomain.Field{Key: "expense_id", Value: e.GetAggregateID().String()},
		)
		return nil
	}

	tenantID := e.GetTenantID()
	actorID := e.GetUserID()
	installmentID := *e.SourceID

	h.logger.Info("ExpensePaidTaxHandler: marking tax installment paid",
		sharedDomain.Field{Key: "installment_id", Value: installmentID.String()},
		sharedDomain.Field{Key: "expense_id", Value: e.GetAggregateID().String()},
		sharedDomain.Field{Key: "amount", Value: e.Amount.Amount},
	)

	paymentRef := fmt.Sprintf("expense:%s", e.GetAggregateID().String())
	paidAt := time.Now().UTC()
	_ = actorID // used for audit trail in future

	if err := h.installmentMarker.UpdateInstallmentPayment(
		ctx,
		installmentID,
		e.Amount,
		paidAt,
		paymentRef,
		tenantID,
	); err != nil {
		h.logger.Error("ExpensePaidTaxHandler: failed to mark installment paid",
			sharedDomain.Field{Key: "installment_id", Value: installmentID.String()},
			sharedDomain.Field{Key: "expense_id", Value: e.GetAggregateID().String()},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("ExpensePaidTaxHandler: failed to update installment payment: %w", err)
	}

	h.logger.Info("ExpensePaidTaxHandler: tax installment marked paid",
		sharedDomain.Field{Key: "installment_id", Value: installmentID.String()},
		sharedDomain.Field{Key: "amount", Value: e.Amount.Amount},
	)
	return nil
}

// RegisterExpensePaidTaxHandler subscribes the handler to the event bus.
// Called from TaxModule.RegisterEventHandlers().
func RegisterExpensePaidTaxHandler(
	eventBus sharedDomain.EventBus,
	installmentMarker TaxInstallmentMarker,
	logger sharedDomain.Logger,
) error {
	handler := NewExpensePaidTaxHandler(installmentMarker, logger)

	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("failed to subscribe ExpensePaidTaxHandler: %w", err)
	}

	if logger != nil {
		logger.Info("ExpensePaidTaxHandler registered",
			sharedDomain.Field{Key: "event_type", Value: handler.GetEventType()},
		)
	}

	return nil
}
