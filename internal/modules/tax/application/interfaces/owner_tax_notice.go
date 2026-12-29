package interfaces

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// owner_tax_notice.go — persistence port of the messages the owner gets about their property tax (property tax
// redesign P0.4d, R7): the log that makes each message go out once, and the reads that fill it.

// Kinds of message to the owner (also their document types).
const (
	// OwnerTaxNoticePayment tells the owner the agency paid their tax from the reserve (subject: the disbursement).
	OwnerTaxNoticePayment = "tax_payment_notice"
	// OwnerTaxNoticeReceipt tells the owner a DGI receipt was verified (subject: the receipt).
	OwnerTaxNoticeReceipt = "tax_receipt_notice"
	// OwnerTaxDocumentRequest asks the owner for tax documents (subject: the request; P0.5b2).
	OwnerTaxDocumentRequest = "tax_document_request"
	// OwnerTaxDocumentReminder reminds the owner of a request left unanswered (subject: the request).
	OwnerTaxDocumentReminder = "tax_document_reminder"
	// OwnerTaxAuthorizationRequest asks the owner to approve a proposed tax authorization (subject: the authorization).
	OwnerTaxAuthorizationRequest = "tax_authorization_request"
	// OwnerTaxReportNotice carries the owner's tax report (subject: the report).
	OwnerTaxReportNotice = "tax_report_notice"
)

// OwnerTaxNoticeRecord is one message to one owner on one channel.
type OwnerTaxNoticeRecord struct {
	TenantID domain.ID
	Kind     string
	OwnerID  domain.ID
	// SubjectID is the disbursement of a payment notice, the receipt of a receipt notice.
	SubjectID domain.ID
	Channel   string // email | sms | whatsapp
	SentTo    string
	// Text is the email's subject, or the text message; set when the record is finished.
	Text   string
	Failed bool
	Error  string
}

// OwnerTaxNoticeAllocation is an instalment a payment paid for the owner.
type OwnerTaxNoticeAllocation struct {
	ID               domain.ID
	DossierID        domain.ID
	Amount           int64
	FromReserve      int64
	Advance          int64
	Currency         string
	PaidAt           time.Time
	InstalmentNumber int
	InstalmentCount  int
	FiscalYear       int
	PropertyLabel    string
}

// OwnerTaxNoticeReceiptLine is a line of a receipt that proves a payment of the owner.
type OwnerTaxNoticeReceiptLine struct {
	DossierID        domain.ID
	Amount           int64
	ArticleNumber    string
	InstalmentNumber int
	InstalmentCount  int
	FiscalYear       int
	PropertyLabel    string
}

// OwnerTaxNoticeRepository logs the messages and reads what they say.
type OwnerTaxNoticeRepository interface {
	// Claim takes the right to send one message: true when this call took it, false when it was taken before (an event
	// redelivered, or the event of another tax file of the same payment).
	Claim(ctx context.Context, rec OwnerTaxNoticeRecord) (bool, error)
	// Finish records how the message went (sent, or failed with the error) and its text.
	Finish(ctx context.Context, rec OwnerTaxNoticeRecord) error
	// DisbursementAllocations returns what a Payment Center payment paid for the owner, once sent.
	DisbursementAllocations(ctx context.Context, tenantID, disbursementID, ownerID domain.ID) ([]OwnerTaxNoticeAllocation, error)
	// ReceiptLines returns the lines of a receipt that prove payments of the owner.
	ReceiptLines(ctx context.Context, tenantID, receiptID, ownerID domain.ID) ([]OwnerTaxNoticeReceiptLine, error)
}
