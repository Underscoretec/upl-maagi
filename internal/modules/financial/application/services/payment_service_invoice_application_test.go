package services_test

import (
	"context"
	"errors"
	"testing"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// payment_service_invoice_application_test.go — coverage for
// PaymentService.ApplyCompletedPaymentToInvoice, the application-layer method
// backing PaymentCompletedInvoiceApplicationHandler (the payment.completed
// consumer that applies a settled renter self-service payment to the invoice
// it targeted). CorrelatePayment's own receipt-based idempotency is unit
// tested directly in payment_correlation_service_test.go
// (TestCorrelatePayment_Idempotent_SameReceiptRef); the fake correlator below
// simulates that same dedup-by-ReceiptRef behaviour so the wiring test here
// confirms this method feeds it a stable key.

// fakeInvoiceCorrelator records every CorrelatePayment call and mirrors the
// real PaymentCorrelationService's receipt-based idempotency: a second call
// with a ReceiptRef already seen is a no-op (not re-applied), matching
// proposal 18's dedup guard.
type fakeInvoiceCorrelator struct {
	calls       []services.CorrelatePaymentInput
	appliedRefs map[string]bool
	applyCount  int
	err         error
}

func (f *fakeInvoiceCorrelator) CorrelatePayment(_ context.Context, in services.CorrelatePaymentInput) (services.CorrelatePaymentResult, error) {
	f.calls = append(f.calls, in)
	if f.err != nil {
		return services.CorrelatePaymentResult{}, f.err
	}
	if f.appliedRefs == nil {
		f.appliedRefs = make(map[string]bool)
	}
	if in.ReceiptRef != "" && f.appliedRefs[in.ReceiptRef] {
		return services.CorrelatePaymentResult{}, nil // idempotent no-op
	}
	f.appliedRefs[in.ReceiptRef] = true
	f.applyCount++
	// Account-level (pay-toward-account) inputs have no InvoiceID — don't deref.
	if in.InvoiceID != nil {
		return services.CorrelatePaymentResult{TouchedInvoiceIDs: []sharedDomain.ID{*in.InvoiceID}}, nil
	}
	return services.CorrelatePaymentResult{}, nil
}

// fakeInvoiceLookupForApplication is a tenant-scoped, in-memory
// InvoiceLookupForPaymentApplication.
type fakeInvoiceLookupForApplication struct {
	invoices map[sharedDomain.ID]*domain.Invoice
}

func (f *fakeInvoiceLookupForApplication) FindByID(_ context.Context, _, invoiceID sharedDomain.ID) (*domain.Invoice, error) {
	inv, ok := f.invoices[invoiceID]
	if !ok {
		return nil, nil
	}
	return inv, nil
}

// completedInvoicePayment builds a settled renter self-service payment
// (InvoiceID set, status completed) ready to hand to
// ApplyCompletedPaymentToInvoice.
func completedInvoicePayment(tenantID, invoiceID sharedDomain.ID, amount sharedDomain.Money) *domain.Payment {
	payment := domain.NewPayment(
		amount, "Payment for invoice", sharedDomain.NewID(), sharedDomain.NewID(),
		tenantID, domain.PaymentMethod("wave"), "wave", domain.PaymentTypeRent,
	)
	payment.InvoiceID = &invoiceID
	_ = payment.UpdateStatus(domain.PaymentStatusCompleted, nil, "settled", "")
	return payment
}

func TestApplyCompletedPaymentToInvoice_NotWired_NoOp(t *testing.T) {
	paymentRepo := &MockPaymentRepository{}
	service := services.NewPaymentService(paymentRepo, &MockEventBus{}, &MockLogger{}, nil, nil)
	// SetInvoiceApplication deliberately NOT called.

	tenantID := sharedDomain.NewID()
	payment := completedInvoicePayment(tenantID, sharedDomain.NewID(), sharedDomain.Money{Amount: 75000, Currency: "XOF"})
	require_NoErrorCreate(t, paymentRepo, payment)

	if err := service.ApplyCompletedPaymentToInvoice(context.Background(), payment.ID, tenantID); err != nil {
		t.Fatalf("expected no-op (nil error) when not wired, got %v", err)
	}
}

func TestApplyCompletedPaymentToInvoice_NoInvoiceID_NoOp(t *testing.T) {
	paymentRepo := &MockPaymentRepository{}
	service := services.NewPaymentService(paymentRepo, &MockEventBus{}, &MockLogger{}, nil, nil)
	correlator := &fakeInvoiceCorrelator{}
	service.SetInvoiceApplication(correlator, &fakeInvoiceLookupForApplication{})

	tenantID := sharedDomain.NewID()
	// A payment with no InvoiceID was never a renter self-service payment.
	payment := domain.NewPayment(
		sharedDomain.Money{Amount: 75000, Currency: "XOF"}, "Some payment",
		sharedDomain.NewID(), sharedDomain.NewID(), tenantID,
		domain.PaymentMethod("wave"), "wave", domain.PaymentTypeRent,
	)
	_ = payment.UpdateStatus(domain.PaymentStatusCompleted, nil, "settled", "")
	require_NoErrorCreate(t, paymentRepo, payment)

	if err := service.ApplyCompletedPaymentToInvoice(context.Background(), payment.ID, tenantID); err != nil {
		t.Fatalf("expected no-op for payment with no invoice_id, got %v", err)
	}
	if len(correlator.calls) != 0 {
		t.Fatalf("expected CorrelatePayment NOT to be called, got %d calls", len(correlator.calls))
	}
}

func TestApplyCompletedPaymentToInvoice_NotCompleted_NoOp(t *testing.T) {
	paymentRepo := &MockPaymentRepository{}
	service := services.NewPaymentService(paymentRepo, &MockEventBus{}, &MockLogger{}, nil, nil)
	correlator := &fakeInvoiceCorrelator{}
	service.SetInvoiceApplication(correlator, &fakeInvoiceLookupForApplication{})

	tenantID := sharedDomain.NewID()
	invoiceID := sharedDomain.NewID()
	payment := domain.NewPayment(
		sharedDomain.Money{Amount: 75000, Currency: "XOF"}, "Payment for invoice",
		sharedDomain.NewID(), sharedDomain.NewID(), tenantID,
		domain.PaymentMethod("wave"), "wave", domain.PaymentTypeRent,
	)
	payment.InvoiceID = &invoiceID // still pending — never settled
	require_NoErrorCreate(t, paymentRepo, payment)

	if err := service.ApplyCompletedPaymentToInvoice(context.Background(), payment.ID, tenantID); err != nil {
		t.Fatalf("expected no-op for a non-completed payment, got %v", err)
	}
	if len(correlator.calls) != 0 {
		t.Fatalf("expected CorrelatePayment NOT to be called for a pending payment, got %d calls", len(correlator.calls))
	}
}

func TestApplyCompletedPaymentToInvoice_Success_CorrelatesToTheSpecificInvoice(t *testing.T) {
	paymentRepo := &MockPaymentRepository{}
	service := services.NewPaymentService(paymentRepo, &MockEventBus{}, &MockLogger{}, nil, nil)
	correlator := &fakeInvoiceCorrelator{}

	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID() // the invoice's billing party (ClientID)
	invoice := &domain.Invoice{ClientID: renterID, Currency: "XOF"}
	invoice.ID = sharedDomain.NewID()
	invoice.TenantID = tenantID

	lookup := &fakeInvoiceLookupForApplication{invoices: map[sharedDomain.ID]*domain.Invoice{invoice.ID: invoice}}
	service.SetInvoiceApplication(correlator, lookup)

	amount := sharedDomain.Money{Amount: 75000, Currency: "XOF"}
	payment := completedInvoicePayment(tenantID, invoice.ID, amount)
	require_NoErrorCreate(t, paymentRepo, payment)

	if err := service.ApplyCompletedPaymentToInvoice(context.Background(), payment.ID, tenantID); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(correlator.calls) != 1 {
		t.Fatalf("expected exactly 1 CorrelatePayment call, got %d", len(correlator.calls))
	}
	call := correlator.calls[0]
	if call.PaymentID != payment.ID {
		t.Errorf("expected PaymentID %v, got %v", payment.ID, call.PaymentID)
	}
	if call.TenantID != tenantID {
		t.Errorf("expected TenantID %v, got %v", tenantID, call.TenantID)
	}
	if call.ClientID != renterID {
		t.Errorf("expected ClientID (invoice billing party) %v, got %v", renterID, call.ClientID)
	}
	if call.InvoiceID == nil || *call.InvoiceID != invoice.ID {
		t.Errorf("expected InvoiceID %v (direct by-reference allocation), got %v", invoice.ID, call.InvoiceID)
	}
	if call.Amount.Amount != amount.Amount || call.Amount.Currency != amount.Currency {
		t.Errorf("expected amount %+v, got %+v", amount, call.Amount)
	}
	if call.ReceiptRef != payment.PaymentReference {
		t.Errorf("expected ReceiptRef to be the payment's own reference %q, got %q", payment.PaymentReference, call.ReceiptRef)
	}
}

// TestApplyCompletedPaymentToInvoice_AccountLevel_CorrelatesFIFOWithinLease pins
// the pay-toward-account path: a completed payment with NO InvoiceID but a
// ContractID (lease) + renter_id metadata correlates FIFO within that lease
// (LeaseID set, InvoiceID nil, ClientID from metadata).
func TestApplyCompletedPaymentToInvoice_AccountLevel_CorrelatesFIFOWithinLease(t *testing.T) {
	paymentRepo := &MockPaymentRepository{}
	service := services.NewPaymentService(paymentRepo, &MockEventBus{}, &MockLogger{}, nil, nil)
	correlator := &fakeInvoiceCorrelator{}
	service.SetInvoiceApplication(correlator, &fakeInvoiceLookupForApplication{})

	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()

	amount := sharedDomain.Money{Amount: 400000, Currency: "XOF"}
	payment := domain.NewPayment(amount, "Payment toward lease account", sharedDomain.NewID(), sharedDomain.NewID(),
		tenantID, domain.PaymentMethod("wave"), "wave", domain.PaymentTypeRent)
	payment.ContractID = &leaseID
	payment.Metadata = sharedDomain.JSONRaw(`{"initiated_via":"renter_self_service_account","renter_id":"` + renterID.String() + `"}`)
	_ = payment.UpdateStatus(domain.PaymentStatusCompleted, nil, "settled", "")
	require_NoErrorCreate(t, paymentRepo, payment)

	if err := service.ApplyCompletedPaymentToInvoice(context.Background(), payment.ID, tenantID); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(correlator.calls) != 1 {
		t.Fatalf("expected exactly 1 CorrelatePayment call, got %d", len(correlator.calls))
	}
	call := correlator.calls[0]
	if call.InvoiceID != nil {
		t.Errorf("account-level must not set InvoiceID (FIFO, not by-reference), got %v", call.InvoiceID)
	}
	if call.LeaseID == nil || *call.LeaseID != leaseID {
		t.Errorf("expected LeaseID %v (FIFO within the lease), got %v", leaseID, call.LeaseID)
	}
	if call.ClientID != renterID {
		t.Errorf("expected ClientID from metadata %v, got %v", renterID, call.ClientID)
	}
	if !call.EmitSettlementEvents {
		t.Error("account-level settlement must emit invoice.paid")
	}
}

func TestApplyCompletedPaymentToInvoice_InvoiceGone_NoOp(t *testing.T) {
	paymentRepo := &MockPaymentRepository{}
	service := services.NewPaymentService(paymentRepo, &MockEventBus{}, &MockLogger{}, nil, nil)
	correlator := &fakeInvoiceCorrelator{}
	// Empty lookup: the invoice no longer exists.
	service.SetInvoiceApplication(correlator, &fakeInvoiceLookupForApplication{})

	tenantID := sharedDomain.NewID()
	invoiceID := sharedDomain.NewID()
	payment := completedInvoicePayment(tenantID, invoiceID, sharedDomain.Money{Amount: 75000, Currency: "XOF"})
	require_NoErrorCreate(t, paymentRepo, payment)

	if err := service.ApplyCompletedPaymentToInvoice(context.Background(), payment.ID, tenantID); err != nil {
		t.Fatalf("expected no-op when the invoice no longer exists, got %v", err)
	}
	if len(correlator.calls) != 0 {
		t.Fatalf("expected CorrelatePayment NOT to be called when the invoice lookup misses, got %d calls", len(correlator.calls))
	}
}

// TestApplyCompletedPaymentToInvoice_RedeliveryDoesNotDoubleApply exercises the
// same scenario as an at-least-once payment.completed redelivery (or the
// handler racing itself): ApplyCompletedPaymentToInvoice is called twice for
// the SAME payment. CorrelatePayment is invoked both times (the inbox layer
// is what normally prevents a second call — see
// PaymentCompletedInvoiceApplicationHandler), but because both calls carry the
// SAME ReceiptRef (the payment's own PaymentReference), the correlator's
// receipt-based dedup — proven directly in
// TestCorrelatePayment_Idempotent_SameReceiptRef — makes the second call a
// no-op: the invoice is never double-settled.
func TestApplyCompletedPaymentToInvoice_RedeliveryDoesNotDoubleApply(t *testing.T) {
	paymentRepo := &MockPaymentRepository{}
	service := services.NewPaymentService(paymentRepo, &MockEventBus{}, &MockLogger{}, nil, nil)
	correlator := &fakeInvoiceCorrelator{}

	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	invoice := &domain.Invoice{ClientID: renterID, Currency: "XOF"}
	invoice.ID = sharedDomain.NewID()
	invoice.TenantID = tenantID
	lookup := &fakeInvoiceLookupForApplication{invoices: map[sharedDomain.ID]*domain.Invoice{invoice.ID: invoice}}
	service.SetInvoiceApplication(correlator, lookup)

	payment := completedInvoicePayment(tenantID, invoice.ID, sharedDomain.Money{Amount: 75000, Currency: "XOF"})
	require_NoErrorCreate(t, paymentRepo, payment)

	if err := service.ApplyCompletedPaymentToInvoice(context.Background(), payment.ID, tenantID); err != nil {
		t.Fatalf("first call: expected no error, got %v", err)
	}
	if err := service.ApplyCompletedPaymentToInvoice(context.Background(), payment.ID, tenantID); err != nil {
		t.Fatalf("second (redelivered) call: expected no error, got %v", err)
	}

	if len(correlator.calls) != 2 {
		t.Fatalf("expected CorrelatePayment to be invoked twice (once per delivery), got %d", len(correlator.calls))
	}
	if correlator.calls[0].ReceiptRef != correlator.calls[1].ReceiptRef {
		t.Fatalf("expected both deliveries to carry the SAME ReceiptRef (the payment's own reference) so the correlator can dedup, got %q then %q",
			correlator.calls[0].ReceiptRef, correlator.calls[1].ReceiptRef)
	}
	if correlator.applyCount != 1 {
		t.Fatalf("expected the invoice to be settled exactly once despite 2 deliveries, got applyCount=%d", correlator.applyCount)
	}
}

func TestApplyCompletedPaymentToInvoice_CorrelatorError_Propagates(t *testing.T) {
	paymentRepo := &MockPaymentRepository{}
	service := services.NewPaymentService(paymentRepo, &MockEventBus{}, &MockLogger{}, nil, nil)
	correlator := &fakeInvoiceCorrelator{err: errors.New("boom")}

	tenantID := sharedDomain.NewID()
	invoice := &domain.Invoice{ClientID: sharedDomain.NewID(), Currency: "XOF"}
	invoice.ID = sharedDomain.NewID()
	invoice.TenantID = tenantID
	lookup := &fakeInvoiceLookupForApplication{invoices: map[sharedDomain.ID]*domain.Invoice{invoice.ID: invoice}}
	service.SetInvoiceApplication(correlator, lookup)

	payment := completedInvoicePayment(tenantID, invoice.ID, sharedDomain.Money{Amount: 75000, Currency: "XOF"})
	require_NoErrorCreate(t, paymentRepo, payment)

	if err := service.ApplyCompletedPaymentToInvoice(context.Background(), payment.ID, tenantID); err == nil {
		t.Fatal("expected the correlator's error to propagate so the event system retries")
	}
}

// require_NoErrorCreate persists a payment into the mock repository and fails
// the test immediately on error. Named with an underscore to avoid colliding
// with any `require` package import in this file.
func require_NoErrorCreate(t *testing.T, repo *MockPaymentRepository, payment *domain.Payment) {
	t.Helper()
	if err := repo.Create(context.Background(), payment); err != nil {
		t.Fatalf("failed to seed payment into mock repo: %v", err)
	}
}
