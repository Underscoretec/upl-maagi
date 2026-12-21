package modules

import (
	"context"
	"fmt"
	"time"

	documentsServices "maagi/internal/modules/documents/application/services"
	documentDomain "maagi/internal/modules/documents/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// receiptPDFGeneratorAdapter bridges PaymentHandler's ReceiptPDFResolver port
// (financial/presentation/handlers/payment_receipt_handler.go) to
// DocumentGenerationService, generating a payment receipt PDF through the SAME
// lease-receipt assembler + templated PDF path the legacy rent_payments receipt
// flow uses (documents/infrastructure/adapters/receipt_generator_adapter.go) —
// but returns the generated document's id (that adapter discards it) so the
// caller can cache it on the financial.receipts row
// (PaymentHandler.ensureReceiptDocument -> ReceiptRepository.SetDocumentID).
//
// Passing the INVOICE id as the "paymentID" data field deliberately reuses the
// LeaseReceiptAssembler's IF-11 G9 fallback: it first tries to load paymentID as
// a rental.rent_payments row, fails (it's actually an invoice id), then falls
// back to InvoiceReceiptReader.SyntheticPaymentByInvoiceID — the exact
// mechanism already wired for invoice-mode leases (see documents.go's
// invoiceReceiptReaderAdapter wiring).
type receiptPDFGeneratorAdapter struct {
	genService *documentsServices.DocumentGenerationService
	// The receipt is rendered in the renter's language, else the agency's
	// primary language, else English. Both are set once the route phase has
	// them (see financial_routes.go); either may be nil.
	renterContacts financialServices.LeaseRenterContactReader
	tenantLanguage documentsServices.TenantLanguageResolver
}

// receiptLanguage picks the language the receipt is rendered in.
func (a *receiptPDFGeneratorAdapter) receiptLanguage(ctx context.Context, tenantID, leaseID sharedDomain.ID) string {
	if a.renterContacts != nil {
		if c, err := a.renterContacts.LeaseRenterContact(ctx, tenantID, leaseID); err == nil && c != nil && (c.Language == "fr" || c.Language == "en") {
			return c.Language
		}
	}
	if a.tenantLanguage != nil {
		if l := a.tenantLanguage.GetPrimaryLanguage(ctx, tenantID); l == "fr" || l == "en" {
			return l
		}
	}
	return "en"
}

// GenerateReceiptDocument renders a NEW receipt PDF for a lease-linked
// completed payment (sourceID = its invoice id, or the payment id when it has no
// invoice; see invoiceReceiptReaderAdapter.SyntheticPaymentByInvoiceID) and returns the generated document's id. Each
// call generates a fresh document row — DocumentGenerationService's
// related-entity idempotency guard deliberately excludes TypeReceipt (every
// payment needs its own receipt), so the caller is responsible for calling
// this at most once per receipt and caching the result.
func (a *receiptPDFGeneratorAdapter) GenerateReceiptDocument(ctx context.Context, tenantID, leaseID, sourceID sharedDomain.ID) (sharedDomain.ID, error) {
	if a.genService == nil {
		return sharedDomain.ID{}, fmt.Errorf("document generation service unavailable")
	}
	leaseRef := fmt.Sprintf("lease:%s", leaseID.String())
	systemUser, _ := sharedDomain.ParseID(sharedDomain.SystemUserID)
	resp, err := a.genService.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
		TenantID:      tenantID,
		DocumentType:  documentDomain.TypeReceipt,
		EntityRef:     &leaseRef,
		RelatedEntity: leaseRef,
		GeneratedBy:   systemUser,
		Language:      a.receiptLanguage(ctx, tenantID, leaseID),
		Data:          map[string]interface{}{"paymentID": sourceID.String()},
		// From a request (a first download) the PDF renders as a job the call
		// waits a moment for; inside the receipt render job it renders there.
		// The document id is returned either way and cached on the receipt.
		RenderInJob: true,
	})
	if err != nil {
		return sharedDomain.ID{}, err
	}
	if resp == nil || resp.Document == nil {
		return sharedDomain.ID{}, fmt.Errorf("document generation returned no document")
	}
	return resp.Document.ID, nil
}

// GetDocumentPDFURL passes through to DocumentGenerationService — the same
// time-limited presigned-URL primitive RenterStatementHandler's
// StatementDocumentURLResolver uses.
func (a *receiptPDFGeneratorAdapter) GetDocumentPDFURL(ctx context.Context, documentID, tenantID sharedDomain.ID, expiresIn time.Duration) (string, error) {
	return a.genService.GetDocumentPDFURL(ctx, documentID, tenantID, expiresIn)
}

// GetDocumentPDF passes through to DocumentGenerationService for inline
// (same-origin) serving.
func (a *receiptPDFGeneratorAdapter) GetDocumentPDF(ctx context.Context, documentID, tenantID sharedDomain.ID) ([]byte, error) {
	return a.genService.GetDocumentPDF(ctx, documentID, tenantID)
}
