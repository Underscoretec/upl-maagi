package assemblers

import (
	"context"
	"fmt"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// InvoiceAssembler assembles template data from an invoice entity
type InvoiceAssembler struct {
	invoiceService *financialServices.InvoiceService
	logger         sharedDomain.Logger
}

// NewInvoiceAssembler creates a new invoice data assembler
func NewInvoiceAssembler(
	invoiceService *financialServices.InvoiceService,
	logger sharedDomain.Logger,
) *InvoiceAssembler {
	return &InvoiceAssembler{
		invoiceService: invoiceService,
		logger:         logger,
	}
}

// SupportedEntityType returns "invoice"
func (a *InvoiceAssembler) SupportedEntityType() string {
	return "invoice"
}

// SupportedDocumentTypes returns the document types this assembler supports
func (a *InvoiceAssembler) SupportedDocumentTypes() []domain.DocumentType {
	return []domain.DocumentType{domain.TypeInvoice}
}

// AssembleData fetches invoice data and transforms it into template variables
func (a *InvoiceAssembler) AssembleData(
	ctx context.Context,
	ref services.EntityRef,
	tenantID sharedDomain.ID,
	options map[string]interface{},
) (map[string]interface{}, error) {
	a.logger.Info("Assembling invoice data",
		sharedDomain.Field{Key: "invoice_id", Value: ref.EntityID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
	)

	// Fetch invoice from Financial module
	invoice, err := a.invoiceService.GetInvoice(ctx, ref.EntityID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch invoice: %w", err)
	}

	// Build template data map matching Handlebars variables
	data := map[string]interface{}{
		// Invoice header
		"invoiceNumber": invoice.InvoiceNumber,
		"invoiceDate":   invoice.IssueDate.Format("2006-01-02"),
		"dueDate":       invoice.DueDate.Format("2006-01-02"),
		"status":        string(invoice.Status),

		// Amounts - format Money values for display
		"subtotalAmount": formatMoneyAmount(invoice.SubtotalAmount),
		"taxAmount":      formatMoneyAmount(invoice.TaxAmount),
		"totalAmount":    formatMoneyAmount(invoice.TotalAmount),
		"paidAmount":     formatMoneyAmount(invoice.PaidAmount),
		"amountDue":      formatMoneyAmount(invoice.OutstandingAmount),
		"currency":       invoice.Currency,

		// Descriptions
		"title":       invoice.Title,
		"description": invoice.Description,
		"notes":       invoice.Notes,
		"terms":       invoice.Terms,

		// Client information
		"customer": map[string]interface{}{
			// The renter with their title ("Mme Awa Koné"; a company's name alone).
			"name":  sharedDomain.PartyDisplayName(invoice.ClientName, sharedDomain.TitleIfShown(ctx, tenantID, invoice.ClientSalutation), "", invoiceLanguage(invoice.Language, options), false),
			"email": invoice.ClientEmail,
			"phone": invoice.ClientPhone,
		},

		// Payment information
		"paymentTerms": invoice.PaymentTerms,
	}

	// Add optional dates if available
	if invoice.SentDate != nil {
		data["sentDate"] = invoice.SentDate.Format("2006-01-02")
	}
	if invoice.PaidDate != nil {
		data["paidDate"] = invoice.PaidDate.Format("2006-01-02")
	}

	// Add line items if available
	if invoice.Items != nil && len(invoice.Items) > 0 {
		items := make([]map[string]interface{}, 0, len(invoice.Items))
		for _, item := range invoice.Items {
			itemData := map[string]interface{}{
				"description":     item.Description,
				"quantity":        item.Quantity,
				"unitPriceAmount": formatMoneyAmount(item.UnitPrice),
				"totalAmount":     formatMoneyAmount(item.TotalPrice),
				"taxRate":         item.TaxRate,
			}
			if item.Category != "" {
				itemData["category"] = item.Category
			}
			if item.ProductCode != "" {
				itemData["productCode"] = item.ProductCode
			}
			items = append(items, itemData)
		}
		data["items"] = items
	}

	a.logger.Info("Invoice data assembled successfully",
		sharedDomain.Field{Key: "invoice_id", Value: ref.EntityID.String()},
		sharedDomain.Field{Key: "invoice_number", Value: invoice.InvoiceNumber},
	)

	return data, nil
}

// formatMoneyAmount formats a Money value for template display
// For zero-decimal currencies (like XOF), displays as integer (e.g., "1500")
// For standard currencies, displays with decimal places (e.g., "15.00")
func formatMoneyAmount(money sharedDomain.Money) string {
	exponent := sharedDomain.GetCurrencyExponent(money.Currency)
	if exponent == 0 {
		// Zero-decimal currency - display as integer
		return fmt.Sprintf("%d", money.Amount)
	}
	// Standard currency - convert to decimal
	divisor := 1.0
	for i := 0; i < exponent; i++ {
		divisor *= 10
	}
	return fmt.Sprintf("%.2f", float64(money.Amount)/divisor)
}

// invoiceLanguage is the document's language: the invoice's own, else the
// requested one, else French.
func invoiceLanguage(invoiceLang string, options map[string]interface{}) string {
	if invoiceLang != "" {
		return invoiceLang
	}
	if l, ok := options["language"].(string); ok && l != "" {
		return l
	}
	return "fr"
}
