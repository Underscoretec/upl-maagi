package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	documentsServices "maagi/internal/modules/documents/application/services"
	documentsDomain "maagi/internal/modules/documents/domain"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// renderInvoiceHTML builds the country-aware template data and renders the
// invoice as HTML for preview ONLY — no Document is persisted, no PDF generated,
// no event emitted. Decouples the invoice from PDF document generation: callers
// that need only a preview (proforma / UI) get HTML without side effects.
func (s *InvoiceService) renderInvoiceHTML(ctx context.Context, invoice *domain.Invoice) (string, error) {
	if s.documentService == nil {
		return "", fmt.Errorf("document service not available for invoice preview")
	}
	req := documentsServices.GenerateDocumentRequest{
		TenantID:     invoice.TenantID,
		DocumentType: documentsDomain.TypeRentNotice,
		TemplateID:   nil, // default rent-notice (Avis d'Échéance) template
		Title:        fmt.Sprintf("Avis d'Échéance %s", invoice.InvoiceNumber),
		Language:     invoice.Language,
		GeneratedBy:  invoice.CreatedBy,
	}
	// When the invoice is lease-linked, drive the preview through the same
	// RentalInvoiceAssembler that document generation uses — it fills the Avis
	// d'Échéance template's lease/property/owner + LOYER/CHARGES/PÉNALITÉS fields
	// (keyed off the lease + billing month). buildInvoiceTemplateData emits
	// generic keys the Avis template doesn't read, so it rendered all-zero. Fall
	// back to it only for client-only invoices with no lease link. The SAME
	// helper is used by the persisted PDF path (generateInvoicePDF) so preview and
	// generated document render identically.
	if ref, data, ok := s.leaseAvisData(invoice); ok {
		req.EntityRef = &ref
		req.Data = data
	} else {
		req.Data = s.buildInvoiceTemplateData(invoice, s.resolveInvoiceCountry(ctx, invoice.TenantID), sharedDomain.PartyTitlesShown(ctx, invoice.TenantID))
	}
	return s.documentService.PreviewDocumentHTML(ctx, req)
}

// leaseAvisData builds the assembler EntityRef ("rental_invoice:<leaseID>") and
// template options for a lease-linked invoice's avis (renter statement), so the
// HTML preview and the persisted PDF render IDENTICALLY through the
// RentalInvoiceAssembler. Returns ok=false for a client-only invoice (no
// lease/contract) — the caller falls back to the generic invoice template data.
//
// The assembler is keyed on lease + billing month; the current-period lines are
// driven from THIS invoice's actual items (opening balance / quarterly /
// prorated) rather than the lease's nominal monthly rent, so the avis matches
// the invoice. `invoiceNumber` is passed for the N° field; the assembler
// overrides it with the official statement number when one has been issued.
func (s *InvoiceService) leaseAvisData(invoice *domain.Invoice) (entityRef string, data map[string]interface{}, ok bool) {
	leaseID := invoice.LeaseID
	if leaseID == nil || leaseID.IsEmpty() {
		leaseID = invoice.ContractID
	}
	if leaseID == nil || leaseID.IsEmpty() {
		return "", nil, false
	}
	billingMonth := invoice.DueDate.Format("2006-01")
	if invoice.PeriodStart != nil {
		billingMonth = invoice.PeriodStart.Format("2006-01")
	}
	// Pass the invoice number as "invoiceReference", NOT "invoiceNumber": the
	// documents service merges this req.Data OVER the assembler's output, so
	// setting "invoiceNumber" here would shadow the assembler's resolved N° (the
	// official statement number) and the avis would always show the invoice
	// number. The assembler reads "invoiceReference" for its fallback and owns
	// the final "invoiceNumber".
	data = map[string]interface{}{
		"billingMonth":     billingMonth,
		"invoiceReference": invoice.InvoiceNumber,
		"language":         invoice.Language,
	}
	if len(invoice.Items) > 0 {
		var curRent, curCharges, curPenalties, curWithheld int64
		withholdingLabel := ""
		for _, it := range invoice.Items {
			switch it.Kind {
			case domain.LineKindRent, domain.LineKindPrepaidRent:
				curRent += it.TotalPrice.Amount
			case domain.LineKindPenalty:
				curPenalties += it.TotalPrice.Amount
			case domain.LineKindRentWithholding:
				// Renter withholding: a deduction shown under the rent, not mixed into the charges.
				curWithheld -= it.TotalPrice.Amount
				if withholdingLabel == "" {
					withholdingLabel = it.Description
				}
			default:
				curCharges += it.TotalPrice.Amount
			}
		}
		data["currentRent"] = curRent
		data["currentCharges"] = curCharges
		data["currentPenalties"] = curPenalties
		if curWithheld > 0 {
			data["currentWithholding"] = curWithheld
			data["withholdingLabel"] = withholdingLabel
		}
	}
	// Amount already settled on THIS invoice (cash allocations + applied credit).
	// The avis nets it off the current period so its "to pay now" matches the
	// invoice's outstanding instead of showing the gross charge.
	data["currentPaid"] = invoice.PaidAmount.Amount
	return fmt.Sprintf("rental_invoice:%s", leaseID.String()), data, true
}

// PreviewInvoiceHTML renders an HTML preview of a persisted invoice. Read-only:
// no Document, no PDF, no event.
func (s *InvoiceService) PreviewInvoiceHTML(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (string, error) {
	invoice, err := s.GetInvoice(ctx, invoiceID, tenantID)
	if err != nil {
		return "", err
	}
	return s.renderInvoiceHTML(ctx, invoice)
}

// PreviewInvoiceDraftHTML renders an HTML preview from a draft invoice request
// WITHOUT persisting anything — the proforma primitive. Uses the same
// assembleInvoice construction as CreateInvoice, so the preview matches what
// would be issued.
func (s *InvoiceService) PreviewInvoiceDraftHTML(ctx context.Context, request CreateInvoiceRequest, tenantID, createdBy sharedDomain.ID) (string, error) {
	invoice, err := s.assembleInvoice(request, tenantID, createdBy)
	if err != nil {
		return "", err
	}
	return s.renderInvoiceHTML(ctx, invoice)
}

// EnsureInvoicePDF renders the invoice's PDF via the Documents path if it does
// not already have one. This is the event-driven render entry point consumed by
// the financial invoice.created handler (which replaces the retired invoice
// module's PDF subscriber). Idempotent: skips when a PDF was already generated
// (e.g. by the async render inside CreateInvoice), so no duplicate documents.
func (s *InvoiceService) EnsureInvoicePDF(ctx context.Context, invoiceID, tenantID sharedDomain.ID) error {
	if s.documentService == nil {
		// No renderer wired — nothing to do (matches the CreateInvoice guard).
		return nil
	}

	// Event handlers run outside HTTP middleware, so the tenant is not in ctx and
	// the invoice read (GetByID derives its tenant from ctx and RLS-scopes via its
	// own RunInTenantTx) would find zero rows. Put the tenant in ctx so the read
	// is scoped; the PDF render then runs after the read, outside any DB tx.
	tctx := database.ContextWithTenant(ctx, tenantID.String())
	invoice, err := s.GetInvoice(tctx, invoiceID, tenantID)
	if err != nil {
		return fmt.Errorf("ensure invoice pdf: %w", err)
	}

	if s.invoiceHasPDF(invoice) {
		if s.logger != nil {
			s.logger.Debug("Invoice already has a PDF; skipping event-driven render",
				sharedDomain.Field{Key: "invoice_id", Value: invoiceID.String()})
		}
		return nil
	}

	// A user waiting: the render runs as the invoice's job (the same task an
	// event queues), at user priority. Inside a render job it runs here.
	if s.renderQueue != nil && !documentrender.InRenderJob(ctx) {
		return s.awaitInvoicePDFJob(tctx, invoice)
	}
	return s.generateInvoicePDF(tctx, invoice)
}

// invoicePDFPoll is how often a waiting request reads the invoice.
const invoicePDFPoll = 250 * time.Millisecond

// awaitInvoicePDFJob queues the invoice's PDF render and waits up to renderWait
// for the invoice to record its PDF. Returns documentrender.ErrRenderPending
// when it isn't there yet: the job goes on and the screen catches up.
func (s *InvoiceService) awaitInvoicePDFJob(ctx context.Context, invoice *domain.Invoice) error {
	err := s.renderQueue.EnqueueInteractive(ctx, documentrender.Request{
		Kind: documentrender.KindInvoiceNotice, TenantID: invoice.TenantID, EntityID: invoice.ID,
		Label: invoice.InvoiceNumber,
	})
	if err != nil {
		return fmt.Errorf("ensure invoice pdf: %w", err)
	}
	deadline := time.Now().Add(s.renderWait)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(invoicePDFPoll):
		}
		current, err := s.GetInvoice(ctx, invoice.ID, invoice.TenantID)
		if err == nil && s.invoiceHasPDF(current) {
			return nil
		}
	}
	return fmt.Errorf("invoice %s: %w", invoice.InvoiceNumber, documentrender.ErrRenderPending)
}

// RegenerateInvoicePDF renders the invoice's rent notice PDF again, even when
// one exists, so a notice issued before a template or settings change picks
// the change up. The notice keeps its number (the renderer reads the issued
// statement); the invoice then points at the new document, and the previous
// one stays in the agency's documents.
func (s *InvoiceService) RegenerateInvoicePDF(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (bool, error) {
	if s.documentService == nil {
		return false, fmt.Errorf("regenerate invoice pdf: document service not available")
	}
	tctx := database.ContextWithTenant(ctx, tenantID.String())
	invoice, err := s.GetInvoice(tctx, invoiceID, tenantID)
	if err != nil {
		return false, fmt.Errorf("regenerate invoice pdf: %w", err)
	}
	return s.renderInvoicePDF(tctx, invoice, true)
}

// invoiceHasPDF reports whether the invoice's metadata already records a
// generated PDF (pdf_path). Used as the EnsureInvoicePDF idempotency guard.
func (s *InvoiceService) invoiceHasPDF(invoice *domain.Invoice) bool {
	if invoice == nil || len(invoice.Metadata) == 0 {
		return false
	}
	var metadata map[string]interface{}
	if err := json.Unmarshal(invoice.Metadata, &metadata); err != nil {
		return false
	}
	path, ok := metadata["pdf_path"].(string)
	return ok && path != ""
}

// generateInvoicePDF generates a PDF document for an invoice using the Documents Module.
// Uses related_entity=lease:{contract_id} when ContractID is set so documents can be listed by lease; payment lookup uses document_id in invoice metadata.
func (s *InvoiceService) generateInvoicePDF(ctx context.Context, invoice *domain.Invoice) error {
	_, err := s.renderInvoicePDF(ctx, invoice, false)
	return err
}

// renderInvoicePDF renders the invoice's rent notice PDF; again=true renders
// the existing document again in place (same document and number), as a job
// the call waits a moment for. It reports true when that job is still
// rendering: the invoice then keeps pointing at the document, whose earlier
// PDF serves downloads until the new one is ready.
func (s *InvoiceService) renderInvoicePDF(ctx context.Context, invoice *domain.Invoice, again bool) (bool, error) {
	s.logger.Info("Generating invoice PDF via Documents Module",
		sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
		sharedDomain.Field{Key: "invoice_number", Value: invoice.InvoiceNumber})

	// Use lease:id so listing by lease works; fallback to invoice:id when no contract/lease
	relatedEntity := fmt.Sprintf("invoice:%s", invoice.ID.String())
	if invoice.ContractID != nil && !invoice.ContractID.IsEmpty() {
		relatedEntity = fmt.Sprintf("lease:%s", invoice.ContractID.String())
	}

	req := documentsServices.GenerateDocumentRequest{
		TenantID:      invoice.TenantID,
		DocumentType:  documentsDomain.TypeRentNotice,
		TemplateID:    nil, // default rent-notice (Avis d'Échéance) template
		Title:         fmt.Sprintf("Avis d'Échéance %s", invoice.InvoiceNumber),
		Description:   fmt.Sprintf("Avis d'échéance pour %s - %s", invoice.ClientName, invoice.Title),
		Language:      invoice.Language,
		RelatedEntity: relatedEntity,
		GeneratedBy:   invoice.CreatedBy,
		// Regenerate: the same document, rendered again, by a job a user
		// waits a moment for.
		ReplaceExisting: again,
		RenderInJob:     again,
	}
	// Drive the persisted avis through the SAME RentalInvoiceAssembler path as the
	// preview (EntityRef + lease/billing-month options). Without EntityRef the
	// documents service skips the assembler and the avis template renders all-zero
	// — the empty-document bug. Fall back to generic invoice data for client-only
	// invoices with no lease link.
	if ref, data, ok := s.leaseAvisData(invoice); ok {
		req.EntityRef = &ref
		req.Data = data
	} else {
		req.Data = s.buildInvoiceTemplateData(invoice, s.resolveInvoiceCountry(ctx, invoice.TenantID), sharedDomain.PartyTitlesShown(ctx, invoice.TenantID))
	}

	// The notice carries the agency's number: its renter statement's (issued
	// now if needed), else its invoice's. A regenerated notice keeps its number.
	if !again {
		number, err := s.rentNoticeNumber(ctx, invoice)
		if err != nil {
			return false, err
		}
		req.DocumentNumber = number
	}

	// Call Documents Module to generate PDF
	doc, err := s.documentService.GenerateDocument(ctx, req)
	if err != nil {
		return false, fmt.Errorf("failed to generate document: %w", err)
	}
	if doc.Rendering {
		s.logger.Info("Invoice PDF is being prepared",
			sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
			sharedDomain.Field{Key: "document_id", Value: doc.Document.ID.String()})
		return true, nil
	}

	// Update invoice metadata with PDF and document ID (for payment lookup when related_entity is lease:id)
	if err := s.updateInvoiceWithPDFInfo(ctx, invoice, doc.PDFPath, doc.Document.ID); err != nil {
		s.logger.Error("Failed to update invoice with PDF info",
			sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return false, fmt.Errorf("failed to update invoice: %w", err)
	}

	s.logger.Info("Invoice PDF generated successfully",
		sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
		sharedDomain.Field{Key: "pdf_path", Value: doc.PDFPath})

	return false, nil
}

// updateInvoiceWithPDFInfo updates invoice metadata with PDF path and document ID (for payment lookup when related_entity is lease:id)
func (s *InvoiceService) updateInvoiceWithPDFInfo(ctx context.Context, invoice *domain.Invoice, pdfPath string, documentID sharedDomain.ID) error {
	// Parse existing metadata
	var metadata map[string]interface{}
	if invoice.Metadata != nil && len(invoice.Metadata) > 0 {
		if err := json.Unmarshal(invoice.Metadata, &metadata); err != nil {
			metadata = make(map[string]interface{})
		}
	} else {
		metadata = make(map[string]interface{})
	}

	// Add PDF information
	metadata["pdf_path"] = pdfPath
	metadata["pdf_generated_at"] = time.Now().UTC().Format(time.RFC3339)
	metadata["pdf_generator"] = "documents_module"
	if !documentID.IsEmpty() {
		metadata["document_id"] = documentID.String()
	}

	// Marshal back to JSON
	jsonBytes, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	invoice.Metadata = sharedDomain.JSONRaw(jsonBytes)

	// Persist ONLY the metadata column. This render runs async off invoice.created:
	// it loaded `invoice` seconds ago and a settlement may have settled it (paid /
	// outstanding / status) in the meantime. A full aggregate Save(invoice) would
	// write this stale snapshot back and clobber that settlement — the #6
	// invoice-settlement lost-update bug (invoice left 'sent'/overdue after a
	// recorded payment, pdf_generated_at == the clobbering updated_at). A
	// column-targeted metadata-only write touches nothing the settlement owns.
	if mu, ok := s.invoiceRepo.(invoiceMetadataUpdater); ok {
		return mu.UpdateMetadata(ctx, invoice.ID, invoice.TenantID, invoice.UpdatedBy, invoice.Metadata)
	}
	// Fallback for repos without the targeted write (e.g. test mocks): full Save.
	return s.invoiceRepo.Update(ctx, invoice)
}

// invoiceMetadataUpdater is the narrow capability the metadata-only PDF-info
// write needs; satisfied by the concrete pgx InvoiceRepository. Kept as an
// optional type-assertion (rather than widening domain.InvoiceRepository) so the
// fix adds no method to the broad interface and its many mocks.
type invoiceMetadataUpdater interface {
	UpdateMetadata(ctx context.Context, invoiceID, tenantID, updatedBy sharedDomain.ID, metadata sharedDomain.JSONRaw) error
}

// buildInvoiceTemplateData builds the data structure for invoice template rendering
// titles is the agency's choice of naming the renter with their title.
func (s *InvoiceService) buildInvoiceTemplateData(invoice *domain.Invoice, country string, titles bool) map[string]interface{} {
	clientTitle := invoice.ClientSalutation
	if !titles {
		clientTitle = ""
	}
	// Build line items array
	items := make([]map[string]interface{}, len(invoice.Items))
	for i, item := range invoice.Items {
		items[i] = map[string]interface{}{
			"description": item.Description,
			"quantity":    item.Quantity,
			"unitPrice":   item.UnitPrice.Amount,
			"taxRate":     item.TaxRate,
			"amount":      item.TotalPrice.Amount,
		}
	}

	return map[string]interface{}{
		"data": map[string]interface{}{
			"invoiceNumber": invoice.InvoiceNumber,
			// Dates render in the tenant's country civil format (DD/MM/YYYY for
			// CI, MM/DD/YYYY for US, ISO fallback for unknown/empty) via the
			// shared helper — ports the customizations-aware rendering the
			// invoice module used to own. See internal/shared/domain/date_format.go.
			"invoiceDate": sharedDomain.FormatDateForCountry(country, invoice.IssueDate),
			"dueDate":     sharedDomain.FormatDateForCountry(country, invoice.DueDate),
			"currency":    invoice.Currency,
			"status":      string(invoice.Status),
			"subtotal":    invoice.SubtotalAmount.Amount,
			"taxAmount":   invoice.TaxAmount.Amount,
			"total":       invoice.TotalAmount.Amount,
			"paidAmount":  invoice.PaidAmount.Amount,
			"amountDue":   invoice.OutstandingAmount.Amount,
			"customer": map[string]interface{}{
				// The renter with their title ("Mme Awa Koné"; a company's name alone).
				"name":  sharedDomain.PartyDisplayName(invoice.ClientName, clientTitle, "", invoice.Language, false),
				"email": invoice.ClientEmail,
				"phone": invoice.ClientPhone,
			},
			"items":        items,
			"paymentTerms": invoice.PaymentTerms,
			"notes":        invoice.Notes,
			"terms":        invoice.Terms,
		},
		"metadata": map[string]interface{}{
			"generatedAt": time.Now().Format(time.RFC3339),
			"language":    invoice.Language,
			"source":      "financial_module",
		},
	}
}
