package interfaces

import (
	"context"
	"fmt"

	"maagi/internal/shared/domain"
)

// tax_receipt_lookup.go — ports of the DGI receipt lookup (property tax redesign P0.4d, section 8): reading a
// receipt from the authority's website through its QR link.

// ReceiptFetchError is a failed fetch of the official document. Code is a short stable word the agency's screen
// words in its own language; Retry says whether trying again later may succeed.
type ReceiptFetchError struct {
	Code  string
	Retry bool
	Err   error
}

func (e *ReceiptFetchError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("receipt fetch %s: %v", e.Code, e.Err)
	}
	return "receipt fetch " + e.Code
}

func (e *ReceiptFetchError) Unwrap() error { return e.Err }

// Codes of lookup failures stored on the receipt (lookup_error). The first group are fetch failures.
const (
	LookupErrUnreachable      = "unreachable"
	LookupErrNotFound         = "not_found"
	LookupErrRateLimited      = "rate_limited"
	LookupErrServer           = "server_error"
	LookupErrRefused          = "refused"
	LookupErrRedirectRefused  = "redirect_refused"
	LookupErrNotPDF           = "not_pdf"
	LookupErrTooLarge         = "too_large"
	LookupErrUnreadable       = "unreadable"
	LookupErrNumberMismatch   = "number_mismatch"
	LookupErrInvalidLink      = "invalid_link"
	LookupErrDuplicateNumber  = "duplicate_number"
	LookupErrFileNotStored    = "file_not_stored"
	LookupErrGaveUpAfterTries = "gave_up"
)

// ReceiptDocumentFetcher gets the official PDF of a receipt. Only the link is sent; the host is the only one it
// may talk to, redirects included.
type ReceiptDocumentFetcher interface {
	Fetch(ctx context.Context, url, allowedHost string) ([]byte, error)
}

// ReceiptDocuments reads what a receipt file holds.
type ReceiptDocuments interface {
	// QRCandidates returns the texts the file may carry its QR link in (the code of a photo or scan, the links of a
	// PDF's text layer). A file with no code gives none; an error means the file cannot be read at all.
	QRCandidates(data []byte) ([]string, error)
	// PDFText returns the text layer of a PDF with its layout.
	PDFText(data []byte) (string, error)
}

// ReceiptFileStore reads and stores the files of receipts (files module).
type ReceiptFileStore interface {
	// Read returns a stored file's bytes.
	Read(ctx context.Context, tenantID, fileID domain.ID) ([]byte, error)
	// StorePDF stores the official PDF of a receipt and returns its file id.
	StorePDF(ctx context.Context, tenantID, userID, receiptID domain.ID, name string, pdf []byte) (domain.ID, error)
}

// ReceiptLookupSettings says whether the lookup is on for an agency: the country has the capability, the platform
// has not switched it off for the country, and the agency has not switched it off.
type ReceiptLookupSettings interface {
	Enabled(ctx context.Context, tenantID domain.ID) bool
}

// ReceiptLookupQueue queues the background lookup of a receipt, in the caller's transaction when there is one.
type ReceiptLookupQueue interface {
	EnqueueLookup(ctx context.Context, tenantID, receiptID domain.ID) error
}

// ReceiptNotifier tells the agency's open screens a receipt (and its tax files) changed.
type ReceiptNotifier interface {
	ReceiptChanged(ctx context.Context, tenantID, receiptID domain.ID, status string, dossierIDs []domain.ID)
}
