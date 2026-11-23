package events

import (
	"testing"
)

// payment_completed_invoice_application_handler_test.go — pins the event
// contract for PaymentCompletedInvoiceApplicationHandler. The Handle() method
// itself delegates to inbox.ProcessIdempotent (a concrete *gorm.DB-backed
// store, exercised in integration tests, not here) and to
// PaymentService.ApplyCompletedPaymentToInvoice, whose behaviour is unit
// tested directly in
// internal/modules/financial/application/services/payment_service_invoice_application_test.go.

func TestPaymentCompletedInvoiceApplicationHandler_EventTypeAndHandlerName(t *testing.T) {
	h := NewPaymentCompletedInvoiceApplicationHandler(nil, nil, nil)

	if got := h.GetEventType(); got != "payment.completed" {
		t.Errorf("expected event type %q, got %q", "payment.completed", got)
	}
	// Must be unique across handlers subscribed to the same event type
	// (PaymentCompletedLedgerHandler also subscribes to payment.completed) —
	// the inbox dedups on (message_id, handler_name), so a collision here
	// would let one handler silently swallow the other's claim.
	if got, want := h.GetHandlerName(), "financial.PaymentCompletedInvoiceApplicationHandler"; got != want {
		t.Errorf("expected handler name %q, got %q", want, got)
	}
	if got := (&PaymentCompletedLedgerHandler{}).GetHandlerName(); got == h.GetHandlerName() {
		t.Fatalf("invoice-application handler name must differ from the ledger handler's, both got %q", got)
	}
}
