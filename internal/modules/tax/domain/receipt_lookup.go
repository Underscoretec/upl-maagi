package domain

import "time"

// receipt_lookup.go — property tax redesign P0.4d, reading a receipt from the authority's website through its QR
// code (design section 8). What a country's receipt looks like, which link its QR holds and where the official
// document is, is country behaviour: it lives in the country pack (ReceiptLookup), never in code that names a
// country. A country without the capability has no lookup.

// Error codes of the receipt lookup.
const (
	// ErrCodeReceiptLinkNumberMismatch: the receipt number typed is not the one in the QR link.
	ErrCodeReceiptLinkNumberMismatch = "tax.receipt.link_number_mismatch"
	// ErrCodeReceiptUnreadable: the official document does not have the layout the country pack knows, or its
	// rows do not add up. Nothing is guessed.
	ErrCodeReceiptUnreadable = "tax.receipt.unreadable"
)

// ReceiptLink is a receipt's QR link as the country pack understands it.
type ReceiptLink struct {
	// Number is the receipt number the link names.
	Number string
	// Canonical is the link in its canonical form (what is stored and fetched).
	Canonical string
}

// ParsedReceiptRow is a row of the official receipt: a tax paid for a period against a declaration or notice.
type ParsedReceiptRow struct {
	Tax           string
	Period        string
	ArticleNumber string
	Designation   string
	// Amount is in major units as printed.
	Amount int64
}

// ParsedReceipt is what the text of an official receipt says. Amounts are in major units as printed (the
// currency has no decimals where the authority prints none).
type ParsedReceipt struct {
	Number           string
	Date             time.Time
	AccountingPeriod string
	PostCode         string
	PostName         string
	PayerID          string
	PayerName        string
	PaymentMode      string
	Reference        string
	Amount           int64
	OperationDate    *time.Time
	Rows             []ParsedReceiptRow
}

// ReceiptLookup is the country pack's capability to read a receipt from its QR link (capability receipt_lookup).
type ReceiptLookup interface {
	// ParseLink accepts the link of the authority's QR code and nothing else.
	ParseLink(raw string) (ReceiptLink, bool)
	// OfficialDocumentURL is where the official PDF of the receipt is.
	OfficialDocumentURL(link ReceiptLink) string
	// AllowedHost is the only host the lookup may talk to, redirects included.
	AllowedHost() string
	// ParseReceipt reads the text layer of the official PDF. A layout it does not recognise, or rows that do
	// not add up to the amount, are refused (ErrCodeReceiptUnreadable); nothing is guessed.
	ParseReceipt(text string) (ParsedReceipt, error)
}

// ReceiptLookups finds the lookup of a country (ISO code), or false when the country has none.
type ReceiptLookups func(countryCode string) (ReceiptLookup, bool)
