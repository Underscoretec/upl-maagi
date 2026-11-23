package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// Receipt is an official, numbered payment receipt issued when a payment
// reaches `completed` — the receipt-side twin of RenterStatement
// (renter_statement.go). Unlike the statement (a period's charge + carried
// arrears), the receipt is a simple proof-of-payment: one row per settled
// payment, its OWN gap-free number (numbering.DocumentTypeReceipt), and a
// snapshot of the amount/method actually paid, frozen at issue time so the
// document stays reproducible even if the underlying payment row later
// changes.
//
// ClientID/LeaseID/InvoiceID/PropertyID are all optional: a payment with no
// invoice/lease context (e.g. a payment recorded without a renter self-service
// invoice) still gets a receipt — it just carries less context, and (per
// EnsureReceiptDocument's lease/invoice requirement) the PDF cannot be
// rendered through the lease-receipt assembler for that case. DocumentID is
// nil until the PDF has been generated (generation is lazy, on first
// download request — see PaymentHandler.GetMyPaymentReceipt).
type Receipt struct {
	sharedDomain.BaseEntity

	ReceiptNumber string             `json:"receipt_number"`
	PaymentID     sharedDomain.ID    `json:"payment_id"`
	ClientID      *sharedDomain.ID   `json:"client_id,omitempty"`
	LeaseID       *sharedDomain.ID   `json:"lease_id,omitempty"`
	InvoiceID     *sharedDomain.ID   `json:"invoice_id,omitempty"`
	PropertyID    *sharedDomain.ID   `json:"property_id,omitempty"`
	Amount        sharedDomain.Money `json:"amount"`
	PaymentMethod string             `json:"payment_method"`
	Provider      string             `json:"provider"`
	IssuedAt      time.Time          `json:"issued_at"`
	// DocumentID is the id of the rendered PDF (documents.documents),
	// set once EnsureReceiptDocument has generated it. Nil = not yet rendered.
	DocumentID *sharedDomain.ID `json:"document_id,omitempty"`
}

// TableName pins the schema-qualified table.
func (Receipt) TableName() string { return "financial.receipts" }

// ReceiptRepository persists and reads issued payment receipts. The write path
// (the atomic idempotency-probe + number-reservation + persist, run inside one
// transaction) lives on ReceiptPgxWriter (see receipt_issuer.go), not on this
// interface — mirroring RenterStatementRepository's split between the
// standalone reads here and the ctx-only write-path methods on the concrete
// pgx repository.
type ReceiptRepository interface {
	FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*Receipt, error)
	// FindByPaymentID returns the receipt issued for a payment, or (nil, nil)
	// when none has been issued yet. Standalone read; the issuer's own
	// idempotency probe uses the ctx-only FindByPaymentIDCtx instead.
	FindByPaymentID(ctx context.Context, paymentID, tenantID sharedDomain.ID) (*Receipt, error)
	// ListForClient lists a renter's own issued receipts, newest first — backs
	// the renter-portal receipt history view.
	ListForClient(ctx context.Context, tenantID, clientID sharedDomain.ID, limit, offset int) ([]*Receipt, int64, error)
	// SetDocumentID records the id of the lazily-rendered PDF once generated
	// (EnsureReceiptDocument's cache write), so a later request reuses it
	// instead of rendering a second document for the same receipt.
	SetDocumentID(ctx context.Context, receiptID, tenantID, documentID sharedDomain.ID) error
}
