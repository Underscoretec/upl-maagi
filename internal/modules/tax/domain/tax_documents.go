package domain

import (
	"strconv"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// tax_documents.go — the documents a taxpayer's tax calls for (property tax redesign P0.5b): the notice of each tax
// file, the account statement of each year, the receipt of each payment, and the certificates the owner asks for.
// Whether one is held is read from the records; what the agency did about one it does not hold (asked the owner or
// the tax office, or found it cannot be had) is a document item, keyed by the document.

// Document kinds.
const (
	DocumentNotice      = "notice"
	DocumentStatement   = "statement"
	DocumentReceipt     = "receipt"
	DocumentCertificate = "certificate"
)

// Document states. Held, missing and blocked are derived; requested, received and not_available are what the agency
// recorded.
const (
	DocumentHeld         = "held"
	DocumentMissing      = "missing"
	DocumentRequested    = "requested"
	DocumentReceived     = "received"
	DocumentNotAvailable = "not_available"
	// DocumentNotHeld: the owner answered they do not have it (with their note).
	DocumentNotHeld = "not_held"
)

// Who a document is asked from.
const (
	RequestedFromOwner     = "owner"
	RequestedFromTaxOffice = "tax_office"
)

// Error codes of tax documents and certificates.
const (
	ErrCodeDocumentUnknown = "tax.document.unknown"
	ErrCodeDocumentHeld    = "tax.document.held"
	// ErrCodeDocumentNotAnswered: send back needs a document the owner answered for.
	ErrCodeDocumentNotAnswered = "tax.document.not_answered"
	// ErrCodeDocumentFileNotFound: the document is not held for the owner, or has no file to open.
	ErrCodeDocumentFileNotFound     = "tax.document.file_not_found"
	ErrCodeDocumentReasonRequired   = "tax.document.reason_required"
	ErrCodeDocumentInvalidAction    = "tax.document.invalid_action"
	ErrCodeCertificateNotFound      = "tax.certificate.not_found"
	ErrCodeCertificateUnknownKind   = "tax.certificate.unknown_kind"
	ErrCodeCertificateInvalidYear   = "tax.certificate.invalid_year"
	ErrCodeCertificateFileRequired  = "tax.certificate.file_required"
	ErrCodeDocumentsTaxpayerUnknown = "tax.document.taxpayer_not_found"
)

// Document keys: what a document is, unique per taxpayer.
func NoticeDocumentKey(dossierID domain.ID) string { return DocumentNotice + ":" + dossierID.String() }
func StatementDocumentKey(year int) string         { return DocumentStatement + ":" + strconv.Itoa(year) }
func CertificateDocumentKey(kind string, year int) string {
	return DocumentCertificate + ":" + kind + ":" + strconv.Itoa(year)
}

// ReceiptDocumentKey is the key of a payment's receipt: a Payment Center payment by its disbursement, a payment by the
// owner by its group.
func ReceiptDocumentKey(paymentKind string, key domain.ID) string {
	return DocumentReceipt + ":" + paymentKind + ":" + key.String()
}

// DocumentKind returns the kind a key names, or "" for a key MAAGI does not know.
func DocumentKind(key string) string {
	kind, _, ok := strings.Cut(key, ":")
	if !ok {
		return ""
	}
	switch kind {
	case DocumentNotice, DocumentStatement, DocumentReceipt, DocumentCertificate:
		return kind
	}
	return ""
}

// DocumentItem is what the agency recorded about one document it does not hold.
type DocumentItem struct {
	ID                domain.ID
	TenantID          domain.ID
	TaxpayerProfileID domain.ID
	OwnerID           domain.ID
	Key               string
	Kind              string
	FiscalYear        int
	DossierID         *domain.ID
	AccountingPost    string
	Status            string
	RequestedFrom     string
	RequestID         *domain.ID
	Reason            string
	FileID            *domain.ID
	// OwnerNote is the owner's note when they answered (not held: why).
	OwnerNote  string
	ReceivedAt *time.Time
	By         domain.ID
	At         time.Time
}

// TaxCertificate is a certificate the tax authority issued to a taxpayer.
type TaxCertificate struct {
	ID                domain.ID
	TenantID          domain.ID
	TaxpayerProfileID domain.ID
	OwnerID           domain.ID
	// Kind is a certificate kind of the country pack; FiscalYear the year it attests.
	Kind          string
	FiscalYear    int
	IssuedOn      *time.Time
	IssuingOffice string
	ValidUntil    *time.Time
	FileID        *domain.ID
	Notes         string
	CreatedBy     domain.ID
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// CertificateKind is a certificate a country's authority issues, from the country pack.
type CertificateKind struct {
	Code string
	// Name per language; Issuer names who issues it.
	Name   map[string]string
	Issuer map[string]string
	// AttestsPreviousYear: issued in year N, it attests year N-1. ValidToEndOfIssueYear: valid until 31 December of the
	// year it is issued.
	AttestsPreviousYear   bool
	ValidToEndOfIssueYear bool
	// BlockedByUnpaidTax: unpaid tax of the taxpayer generally blocks it.
	BlockedByUnpaidTax bool
	// Requirements per language: what the request needs (the checklist of the request task).
	Requirements map[string][]string
	// DaysToIssue is the usual time to issue it.
	DaysToIssue int
}

// ValidUntilFor is the end of validity of a certificate of this kind issued on a date (nil when the kind sets none).
func (k CertificateKind) ValidUntilFor(issued *time.Time) *time.Time {
	if issued == nil || !k.ValidToEndOfIssueYear {
		return nil
	}
	end := time.Date(issued.Year(), 12, 31, 0, 0, 0, 0, time.UTC)
	return &end
}

// Error codes of the owner's tax report (P0.5c).
const (
	ErrCodeReportUnavailable = "tax.report.unavailable"
	ErrCodeReportNoTaxFile   = "tax.report.no_tax_file"
	ErrCodeReportAlreadySent = "tax.report.already_sent"
	ErrCodeReportNotFound    = "tax.report.not_found"
	ErrCodeReportNotReady    = "tax.report.not_ready"
	// ErrCodeDocumentPackEmpty: no document of the chosen years and kinds.
	ErrCodeDocumentPackEmpty = "tax.document_pack.empty"
	// ErrCodeDocumentPackTooLarge: more files than one download holds; choose fewer years.
	ErrCodeDocumentPackTooLarge = "tax.document_pack.too_large"
)
