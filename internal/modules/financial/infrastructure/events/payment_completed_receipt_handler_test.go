package events

import (
	"testing"
)

// payment_completed_receipt_handler_test.go — pins the event contract for
// PaymentCompletedReceiptHandler, mirroring
// payment_completed_invoice_application_handler_test.go. Handle() itself
// delegates to inbox.ProcessIdempotent (a concrete *gorm.DB-backed store,
// exercised in integration tests, not here) and to ReceiptIssuer.IssueForPayment,
// whose guard behaviour is unit tested directly in
// internal/modules/financial/application/services/receipt_issuer_test.go.

func TestPaymentCompletedReceiptHandler_EventTypeAndHandlerName(t *testing.T) {
	h := NewPaymentCompletedReceiptHandler(nil, nil, nil)

	if got := h.GetEventType(); got != "payment.completed" {
		t.Errorf("expected event type %q, got %q", "payment.completed", got)
	}
	// Must be unique across ALL THREE handlers subscribed to payment.completed —
	// the inbox dedups on (message_id, handler_name), so a collision would let
	// one handler silently swallow another's claim.
	if got, want := h.GetHandlerName(), "financial.PaymentCompletedReceiptHandler"; got != want {
		t.Errorf("expected handler name %q, got %q", want, got)
	}
	if got := (&PaymentCompletedLedgerHandler{}).GetHandlerName(); got == h.GetHandlerName() {
		t.Fatalf("receipt handler name must differ from the ledger handler's, both got %q", got)
	}
	if got := (&PaymentCompletedInvoiceApplicationHandler{}).GetHandlerName(); got == h.GetHandlerName() {
		t.Fatalf("receipt handler name must differ from the invoice-application handler's, both got %q", got)
	}
}
