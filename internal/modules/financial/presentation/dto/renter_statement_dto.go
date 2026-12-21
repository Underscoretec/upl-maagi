package dto

import (
	"time"

	"maagi/internal/modules/financial/domain"
)

// RenterStatementResponse represents an issued renter statement (avis
// d'échéance) in the agency Statements UI's list/detail views. current_charge,
// arrears_total, and total_due are minor units (int64) — convert using
// Currency's ISO-4217 exponent, same convention as InvoiceResponse. client_name,
// lease_number, and property_name are resolved best-effort (nil-safe): they are
// empty strings when the underlying lease/renter lookup is unavailable, never a
// request failure.
// PDFStatusRendering: a new PDF of the notice is being prepared.
const PDFStatusRendering = "rendering"

type RenterStatementResponse struct {
	ID               string     `json:"id"`
	StatementNumber  string     `json:"statement_number"`
	LeaseID          string     `json:"lease_id"`
	ClientID         string     `json:"client_id"`
	ClientName       string     `json:"client_name,omitempty"`
	ClientSalutation string     `json:"client_salutation,omitempty"`
	LeaseNumber      string     `json:"lease_number,omitempty"`
	PropertyName     string     `json:"property_name,omitempty"`
	PeriodStart      *time.Time `json:"period_start,omitempty"`
	PeriodEnd        *time.Time `json:"period_end,omitempty"`
	CurrentCharge    int64      `json:"current_charge"`
	ArrearsTotal     int64      `json:"arrears_total"`
	TotalDue         int64      `json:"total_due"`
	Currency         string     `json:"currency"`
	InvoiceID        *string    `json:"invoice_id,omitempty"`
	DocumentID       *string    `json:"document_id,omitempty"`
	HasPDF           bool       `json:"has_pdf"`
	// PDFStatus is "rendering" while a new PDF of the notice is being
	// prepared (the earlier one still downloads); empty otherwise.
	PDFStatus string `json:"pdf_status,omitempty"`
	// CanSend is true when the renter has a real, deliverable email on file, so
	// the agency Statements UI can enable the "Send" action. Renters imported
	// with placeholder addresses (@no-email.com, @imported.local) get the
	// in-portal PDF but can_send=false. RecipientEmail is the resolved address,
	// present only when CanSend is true (agency-facing display of where it goes).
	CanSend        bool   `json:"can_send"`
	RecipientEmail string `json:"recipient_email,omitempty"`
}

// RenterStatementListResponse is the paginated envelope for GET /renter-statements,
// mirroring InvoiceListResponse's shape.
type RenterStatementListResponse struct {
	Statements []RenterStatementResponse `json:"statements"`
	TotalCount int64                     `json:"total_count"`
	Page       int                       `json:"page"`
	PageSize   int                       `json:"page_size"`
	TotalPages int                       `json:"total_pages"`
}

// StatementEnrichment carries the best-effort display fields resolved for a
// statement row (client/lease/property names) plus the period's invoice (if
// any), so ToRenterStatementResponse can stay a pure mapping function. All
// fields are optional — a nil pointer/empty string means "not resolved".
type StatementEnrichment struct {
	ClientName   string
	LeaseNumber  string
	PropertyName string
	Invoice      *domain.Invoice // the period's billing_role=recurring invoice, if resolved
}

// ToRenterStatementResponse converts a domain renter statement plus its
// best-effort enrichment into the response DTO. document_id/has_pdf are
// derived from the resolved invoice's metadata (pdf_path/document_id),
// matching InvoiceService.invoiceHasPDF's idempotency check.
func ToRenterStatementResponse(statement *domain.RenterStatement, enrichment StatementEnrichment) RenterStatementResponse {
	resp := RenterStatementResponse{
		ID:              statement.ID.String(),
		StatementNumber: statement.StatementNumber,
		LeaseID:         statement.LeaseID.String(),
		ClientID:        statement.ClientID.String(),
		ClientName:      enrichment.ClientName,
		LeaseNumber:     enrichment.LeaseNumber,
		PropertyName:    enrichment.PropertyName,
		PeriodStart:     statement.PeriodStart,
		PeriodEnd:       statement.PeriodEnd,
		CurrentCharge:   statement.CurrentCharge.Amount,
		ArrearsTotal:    statement.ArrearsTotal.Amount,
		TotalDue:        statement.TotalDue.Amount,
		Currency:        statement.TotalDue.Currency,
	}
	if resp.Currency == "" {
		resp.Currency = statement.CurrentCharge.Currency
	}

	if enrichment.Invoice != nil {
		invoiceID := enrichment.Invoice.ID.String()
		resp.InvoiceID = &invoiceID
		if resp.ClientName == "" {
			resp.ClientName = enrichment.Invoice.ClientName
		}
		documentID, hasPDF := ParseInvoicePDFInfo(enrichment.Invoice)
		resp.DocumentID = documentID
		resp.HasPDF = hasPDF
	}

	return resp
}

// ParseInvoicePDFInfo extracts the document_id and PDF-generated flag from an
// invoice's metadata, mirroring InvoiceService.invoiceHasPDF's pdf_path check
// (the generator writes both pdf_path and document_id together — see
// InvoiceService.updateInvoiceWithPDFInfo). Exported so callers that need the
// raw document ID (e.g. the renter-statements download endpoint) don't have to
// re-derive it from a full response DTO.
func ParseInvoicePDFInfo(invoice *domain.Invoice) (documentID *string, hasPDF bool) {
	if invoice == nil || len(invoice.Metadata) == 0 {
		return nil, false
	}
	metadata := convertJSONToMap(invoice.Metadata)
	path, _ := metadata["pdf_path"].(string)
	if path == "" {
		return nil, false
	}
	if id, ok := metadata["document_id"].(string); ok && id != "" {
		return &id, true
	}
	return nil, true
}
