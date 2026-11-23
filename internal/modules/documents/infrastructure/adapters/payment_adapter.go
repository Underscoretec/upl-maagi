package adapters

import (
	"context"
	"fmt"
	"strings"

	docInterfaces "maagi/internal/modules/documents/application/interfaces"
	documentsDomain "maagi/internal/modules/documents/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// PaymentIntegratorAdapter provides a small adapter so the Documents module
// can initiate payments via the Financial PaymentService. It is registered in
// the ServiceRegistry under the key "documents.paymentIntegrator".
type PaymentIntegratorAdapter struct {
	paymentService     *financialServices.PaymentService
	documentRepo       documentsDomain.DocumentRepository
	baseInvoiceService *financialServices.InvoiceService // optional - may be nil
}

// NewPaymentIntegratorAdapter accepts the Financial payment service, the
// documents repository (to fetch document metadata) and an optional base
// invoice service which can be used to derive totals when a document is
// related to an invoice.
func NewPaymentIntegratorAdapter(paymentSvc *financialServices.PaymentService, docRepo documentsDomain.DocumentRepository, baseInvoiceSvc *financialServices.InvoiceService) *PaymentIntegratorAdapter {
	return &PaymentIntegratorAdapter{
		paymentService:     paymentSvc,
		documentRepo:       docRepo,
		baseInvoiceService: baseInvoiceSvc,
	}
}

// InitiatePaymentForDocument initiates a payment for a specific document
// (e.g., invoice or lease statement). It returns a provider-specific string
// that can be used in the UI (redirect URL, payment reference, etc.).
func (a *PaymentIntegratorAdapter) InitiatePaymentForDocument(ctx context.Context, tenantID, userID, documentID sharedDomain.ID, amount int64, currency string, provider string, paymentMethod string, returnURL string, payerEmail string, payerPhone string) (docInterfaces.PaymentIntegrationResult, error) {
	// If amount is not provided, try to derive it from the document and
	// related invoice (if present).
	if amount == 0 {
		// Attempt to fetch the document
		if a.documentRepo != nil {
			doc, err := a.documentRepo.FindByID(ctx, documentID, tenantID)
			if err == nil && doc != nil && a.baseInvoiceService != nil {
				// Resolve invoice for amount: either related_entity=invoice:id or related_entity=lease:id (invoice stored in metadata)
				if strings.HasPrefix(strings.ToLower(doc.RelatedEntity), "invoice:") {
					parts := strings.SplitN(doc.RelatedEntity, ":", 2)
					if len(parts) == 2 && parts[1] != "" {
						invID, parseErr := sharedDomain.ParseID(parts[1])
						if parseErr == nil {
							invoice, gErr := a.baseInvoiceService.GetInvoice(ctx, invID, tenantID)
							if gErr == nil && invoice != nil {
								amount = invoice.TotalAmount.Amount
								if currency == "" {
									currency = invoice.TotalAmount.Currency
								}
							}
						}
					}
				} else if strings.HasPrefix(strings.ToLower(doc.RelatedEntity), "lease:") {
					invoice, gErr := a.baseInvoiceService.GetInvoiceByDocumentID(ctx, documentID, tenantID)
					if gErr == nil && invoice != nil {
						amount = invoice.TotalAmount.Amount
						if currency == "" {
							currency = invoice.TotalAmount.Currency
						}
					}
				}
			}
		}
	}

	// Build the initiate payment request using domain types
	req := financialServices.InitiatePaymentRequest{
		Amount:        sharedDomain.Money{Amount: amount, Currency: currency},
		Description:   "Payment for document: " + documentID.String(),
		PaymentMethod: financialDomain.PaymentMethod(paymentMethod),
		Provider:      provider,
		PaymentType:   financialDomain.PaymentType("document"),
		Payer:         financialDomain.PayerInfo{Email: payerEmail, Phone: payerPhone},
		ReturnURL:     returnURL,
	}

	// Link the invoice/document id via metadata
	if req.Metadata == nil {
		req.Metadata = map[string]interface{}{}
	}
	req.Metadata["document_id"] = documentID.String()

	// Ensure we have an amount and currency
	if req.Amount.Amount == 0 || req.Amount.Currency == "" {
		return docInterfaces.PaymentIntegrationResult{}, fmt.Errorf("missing amount or currency for payment initiation")
	}

	resp, err := a.paymentService.InitiatePayment(ctx, req, tenantID, userID)
	if err != nil {
		return docInterfaces.PaymentIntegrationResult{}, err
	}

	result := docInterfaces.PaymentIntegrationResult{}
	if resp != nil {
		// Prefer gateway redirect if available
		if resp.RedirectURL != "" {
			result.RedirectURL = resp.RedirectURL
		}
		if resp.Payment != nil {
			if resp.Payment.ExternalReference != "" {
				result.ExternalReference = resp.Payment.ExternalReference
			}
			result.PaymentID = resp.Payment.ID.String()
		}
		// Surface provider-specific payment data (client_secret, etc.) when present
		if resp.PaymentData != nil {
			result.PaymentData = resp.PaymentData
		}
	}

	return result, nil
}
