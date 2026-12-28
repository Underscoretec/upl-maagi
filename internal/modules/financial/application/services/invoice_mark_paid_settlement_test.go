package services

import (
	"context"
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type recordingSettler struct {
	got   []RecordInvoicePaymentInput
	apply func(RecordInvoicePaymentInput)
}

func (r *recordingSettler) RecordInvoicePayment(_ context.Context, in RecordInvoicePaymentInput) (RecordInvoicePaymentResult, error) {
	r.got = append(r.got, in)
	if r.apply != nil {
		r.apply(in)
	}
	return RecordInvoicePaymentResult{PaymentID: sharedDomain.NewID()}, nil
}

// With a settler wired, mark-paid records a payment for the outstanding balance
// instead of flipping the status on its own.
func TestMarkInvoicePaid_RecordsPaymentWhenSettlerWired(t *testing.T) {
	service, invoiceRepo, _, _, _, _ := setupInvoiceService()
	ctx := context.Background()
	tenantID, userID, clientID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	invoice, err := seedInvoice(ctx, service, invoiceRepo, CreateInvoiceRequest{
		ClientID: clientID, ClientName: "Renter", Title: "Rent",
		Items: []CreateInvoiceItemRequest{{Description: "Rent", Quantity: 1, UnitPrice: sharedDomain.Money{Amount: 190000, Currency: "XOF"}}},
	}, tenantID, userID)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	settler := &recordingSettler{apply: func(in RecordInvoicePaymentInput) {
		inv := invoiceRepo.invoices[*in.InvoiceID]
		inv.PaidAmount = in.Amount
		inv.OutstandingAmount.Amount = 0
		inv.Status = domain.InvoiceStatusPaid
	}}
	service.SetInvoiceSettler(settler)

	got, err := service.MarkInvoicePaid(ctx, invoice.ID, "mobile_money", "OM-1", time.Now(), "", nil, tenantID, userID)
	if err != nil {
		t.Fatalf("MarkInvoicePaid: %v", err)
	}
	if len(settler.got) != 1 {
		t.Fatalf("want 1 recorded payment, got %d", len(settler.got))
	}
	in := settler.got[0]
	if in.Amount.Amount != 190000 || in.Method != "mobile_money" || in.ReceiptRef != "OM-1" || in.ClientID != clientID {
		t.Errorf("unexpected payment input: %+v", in)
	}
	if in.InvoiceID == nil || *in.InvoiceID != invoice.ID {
		t.Errorf("payment must target the invoice, got %v", in.InvoiceID)
	}
	if got.Status != domain.InvoiceStatusPaid {
		t.Errorf("status = %v, want paid", got.Status)
	}
}
