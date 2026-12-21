package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// CollectionAccountPayment is one payment an agency collection account
// received, with what is needed to match it to a bank or operator statement
// line: date, amount, the payer and the reference they quoted (the notice or
// invoice number).
type CollectionAccountPayment struct {
	ID              sharedDomain.ID    `json:"id"`
	PaymentNumber   string             `json:"payment_number"`
	PaymentDate     time.Time          `json:"payment_date"`
	Amount          sharedDomain.Money `json:"amount"`
	Method          string             `json:"method"`
	Status          string             `json:"status"`
	ReceiptRef      string             `json:"receipt_ref,omitempty"`
	InvoiceID       *sharedDomain.ID   `json:"invoice_id,omitempty"`
	InvoiceNumber   string             `json:"invoice_number,omitempty"`
	PayerName       string             `json:"payer_name,omitempty"`
	PayerSalutation string             `json:"payer_salutation,omitempty"`
}

// CollectionAccountPaymentReader lists what a collection account received
// between two dates (inclusive), newest first; cancelled and failed payments
// are left out.
type CollectionAccountPaymentReader interface {
	ListByCollectionAccount(ctx context.Context, tenantID, accountID sharedDomain.ID, from, to time.Time) ([]CollectionAccountPayment, error)
}
