package services

import (
	"context"
	"encoding/json"
	"fmt"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// receipt_document.go — the receipt's PDF, rendered with the existing lease
// receipt template and saved as a platform document (its id cached on the
// receipt row). Online payments (renter portal, payment link) get it at
// issuance; other payments (agency-recorded, imported) get it the first time
// someone opens the receipt, so a bulk import does not render thousands of PDFs.

// ReceiptDocumentRenderer renders a NEW receipt PDF and returns the saved
// document's id. sourceID is the payment's invoice id, or the payment id for a
// lease-level payment with no invoice. Implemented by a bootstrap adapter over
// the documents module.
type ReceiptDocumentRenderer interface {
	GenerateReceiptDocument(ctx context.Context, tenantID, leaseID, sourceID sharedDomain.ID) (sharedDomain.ID, error)
}

// ReceiptDocumentIDWriter caches the rendered document's id on the receipt.
type ReceiptDocumentIDWriter interface {
	SetDocumentID(ctx context.Context, receiptID, tenantID, documentID sharedDomain.ID) error
}

// EnsureReceiptDocument returns the receipt's document, rendering and saving it
// the first time. Fails for a receipt with no lease (the template needs one).
func EnsureReceiptDocument(ctx context.Context, renderer ReceiptDocumentRenderer, writer ReceiptDocumentIDWriter, tenantID sharedDomain.ID, receipt *domain.Receipt) (sharedDomain.ID, error) {
	if receipt.DocumentID != nil && !receipt.DocumentID.IsEmpty() {
		return *receipt.DocumentID, nil
	}
	if renderer == nil {
		return sharedDomain.ID{}, fmt.Errorf("receipt PDF generation is not available")
	}
	if receipt.LeaseID == nil || receipt.LeaseID.IsEmpty() {
		return sharedDomain.ID{}, fmt.Errorf("this receipt has no lease context; no document can be rendered")
	}
	source := receipt.PaymentID
	if receipt.InvoiceID != nil && !receipt.InvoiceID.IsEmpty() {
		source = *receipt.InvoiceID
	}
	docID, err := renderer.GenerateReceiptDocument(ctx, tenantID, *receipt.LeaseID, source)
	if err != nil {
		return sharedDomain.ID{}, err
	}
	// Best-effort cache: the PDF exists either way; a failure to save the id
	// only means the next request renders it again.
	if writer != nil {
		if werr := writer.SetDocumentID(ctx, receipt.ID, tenantID, docID); werr == nil {
			receipt.DocumentID = &docID
		}
	}
	return docID, nil
}

// Online payment channels, as stamped on the payment's metadata by the renter
// initiate path.
const (
	PaymentChannelRenterPortal = "renter_portal"
	PaymentChannelPaymentLink  = "payment_link"
)

// paymentChannel is the channel the payment was started from ("" when the
// agency recorded it or it was imported).
func paymentChannel(p *domain.Payment) string {
	if p == nil || len(p.Metadata) == 0 {
		return ""
	}
	var m map[string]interface{}
	if err := json.Unmarshal(p.Metadata, &m); err != nil {
		return ""
	}
	s, _ := m["channel"].(string)
	return s
}

// IsOnlineRenterPayment reports whether the renter paid it themselves, from the
// portal or a payment link.
func IsOnlineRenterPayment(p *domain.Payment) bool {
	switch paymentChannel(p) {
	case PaymentChannelRenterPortal, PaymentChannelPaymentLink:
		return true
	}
	return false
}
