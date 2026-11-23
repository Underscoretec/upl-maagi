// Package ocr provides a shared, provider-agnostic OCR service for MAAGI.
// Phase 10 deliverable — see docs/proposals/agency/expenses/holistic-expense-handling-proposal.md §9bis.
package ocr

import "time"

// DocumentType is a closed enum of document types the OCR service recognises.
// Callers must declare which type they are submitting so the service can apply
// the correct extraction profile and return a typed result.
type DocumentType string

const (
	DocumentTypeReceipt             DocumentType = "receipt"
	DocumentTypeCheck               DocumentType = "check"
	DocumentTypeMaintenanceEstimate DocumentType = "maintenance_estimate"
	DocumentTypeMaintenanceInvoice  DocumentType = "maintenance_invoice"
	DocumentTypeSignedForm          DocumentType = "signed_form"
	DocumentTypeIDDocument          DocumentType = "id_document"
	DocumentTypeBankStatement       DocumentType = "bank_statement"
)

// JobStatus represents the lifecycle state of an OCR job.
type JobStatus string

const (
	JobStatusPending    JobStatus = "pending"
	JobStatusProcessing JobStatus = "processing"
	JobStatusCompleted  JobStatus = "completed"
	JobStatusFailed     JobStatus = "failed"
)

// BoundingBox carries pixel coordinates of an extracted field on the page.
// X, Y are the top-left corner; Width and Height are in pixels.
type BoundingBox struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// ExtractedField wraps a single extracted value with its confidence score and
// optional bounding box so the UI can overlay highlights on the source image.
type ExtractedField struct {
	Value       interface{}  `json:"value"`
	Confidence  float64      `json:"confidence"`
	BoundingBox *BoundingBox `json:"bounding_box,omitempty"`
}

// ReceiptLineItem represents a single line on a vendor receipt.
type ReceiptLineItem struct {
	Description string  `json:"description"`
	Amount      int64   `json:"amount"`   // minor currency units
	Quantity    float64 `json:"quantity"` // 0 when not present
}

// ReceiptResult is the typed structured result for DocumentTypeReceipt.
// All Money amounts are stored in minor units (e.g. XOF centimes).
type ReceiptResult struct {
	VendorName    string             `json:"vendor_name"`
	VendorTaxID   string             `json:"vendor_tax_id"`
	InvoiceNumber string             `json:"invoice_number"`
	Date          time.Time          `json:"date"`
	TotalAmount   int64              `json:"total_amount"` // minor units
	TaxAmount     int64              `json:"tax_amount"`   // minor units
	Currency      string             `json:"currency"`
	LineItems     []ReceiptLineItem  `json:"line_items"`
	Confidence    map[string]float64 `json:"confidence"`
}

// CheckResult is the typed structured result for DocumentTypeCheck.
// TODO(phase10 follow-up): populate when the cheque extractor is wired into the
// payment recording flow (§9bis.8).
type CheckResult struct {
	BankName      string    `json:"bank_name"`
	AccountNumber string    `json:"account_number"` // masked outside preview: ****1234
	RoutingCode   string    `json:"routing_code"`
	PayerName     string    `json:"payer_name"`
	PayeeName     string    `json:"payee_name"`
	AmountNumeric int64     `json:"amount_numeric"` // minor units
	AmountWords   string    `json:"amount_words"`
	ChequeNumber  string    `json:"cheque_number"`
	Date          time.Time `json:"date"`
	Memo          string    `json:"memo"`
}

// MaintenanceEstimateResult is the typed structured result for DocumentTypeMaintenanceEstimate.
// TODO(phase10 follow-up): populate when the maintenance estimate extractor is wired.
type MaintenanceEstimateResult struct {
	VendorName      string    `json:"vendor_name"`
	ScopeDescription string   `json:"scope_description"`
	LaborCost       int64     `json:"labor_cost"`    // minor units
	MaterialsCost   int64     `json:"materials_cost"` // minor units
	TotalEstimate   int64     `json:"total_estimate"` // minor units
	ValidityPeriod  string    `json:"validity_period"`
	Date            time.Time `json:"date"`
}

// MaintenanceInvoiceResult is the typed structured result for DocumentTypeMaintenanceInvoice.
// TODO(phase10 follow-up): populate when the maintenance invoice extractor is wired.
type MaintenanceInvoiceResult struct {
	VendorName         string             `json:"vendor_name"`
	InvoiceNumber      string             `json:"invoice_number"`
	Date               time.Time          `json:"date"`
	TotalAmount        int64              `json:"total_amount"` // minor units
	LineItems          []ReceiptLineItem  `json:"line_items"`
	WorkOrderReference string             `json:"work_order_reference"`
}

// SignedFormResult is the typed structured result for DocumentTypeSignedForm.
// TODO(phase10 follow-up): populate when signed-form extraction is wired.
type SignedFormResult struct {
	DocumentTitle string    `json:"document_title"`
	SignerName    string    `json:"signer_name"`
	SignerRole    string    `json:"signer_role"`
	SignedDate    time.Time `json:"signed_date"`
	WitnessName   string    `json:"witness_name"`
}

// IDDocumentResult is the typed structured result for DocumentTypeIDDocument.
// ID document extraction is gated behind a per-tenant feature flag because of
// GDPR-equivalent regulatory exposure.
// TODO(phase10 follow-up): populate when the ID document extractor is wired.
type IDDocumentResult struct {
	DocumentKind   string    `json:"document_kind"` // "passport", "national_id", etc.
	FullName       string    `json:"full_name"`
	DateOfBirth    time.Time `json:"date_of_birth"`
	IssueDate      time.Time `json:"issue_date"`
	ExpiryDate     time.Time `json:"expiry_date"`
	DocumentNumber string    `json:"document_number"`
}

// BankStatementResult is the typed structured result for DocumentTypeBankStatement.
// TODO(phase10 follow-up): populate when the bank statement extractor is wired
// for the reconciliation feature.
type BankStatementResult struct {
	AccountNumber  string `json:"account_number"`
	Period         string `json:"period"`
	OpeningBalance int64  `json:"opening_balance"` // minor units
	ClosingBalance int64  `json:"closing_balance"` // minor units
}
