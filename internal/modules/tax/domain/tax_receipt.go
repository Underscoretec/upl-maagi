package domain

import (
	"strings"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// tax_receipt.go — property tax redesign P0.4d. A DGI receipt (quittance) is its own record: it records one payment
// at one accounting post and proves the payments it names (one line per Payment Center allocation or payment
// outside the Payment Center). One receipt may cover several notices and several owners. The lines need not add up
// to the receipt's amount: a receipt can pay something MAAGI does not know, such as a penalty, so the gap is
// allowed, shown and kept for follow-up. Amounts are minor units of the receipt's currency.

// Receipt statuses.
const (
	// ReceiptStatusReading: the DGI lookup is under way (set by the lookup job, never by the agent).
	ReceiptStatusReading = "reading"
	// ReceiptStatusToComplete: only the file is in, or the receipt is not typed fully yet.
	ReceiptStatusToComplete = "to_complete"
	// ReceiptStatusReceived: typed, with the payments it proves; not verified against its file yet.
	ReceiptStatusReceived = "received"
	// ReceiptStatusVerified: checked against its file (or the DGI).
	ReceiptStatusVerified = "verified"
)

// Who verified a receipt.
const (
	ReceiptVerifiedByAgent = "agent"
	ReceiptVerifiedByDGI   = "dgi"
)

// Error codes of receipts.
const (
	ErrCodeReceiptNotFound = "tax.receipt.not_found"
	// ErrCodeReceiptDuplicate: the number is already recorded at the accounting post.
	ErrCodeReceiptDuplicate = "tax.receipt.duplicate"
	// ErrCodeReceiptPaymentAlreadyProven: a payment is named by another receipt (or twice by this one).
	ErrCodeReceiptPaymentAlreadyProven = "tax.receipt.payment_already_proven"
	// ErrCodeReceiptPaymentNotFound: a payment the receipt names does not exist, or cannot be proven yet.
	ErrCodeReceiptPaymentNotFound = "tax.receipt.payment_not_found"
	// ErrCodeReceiptOtherPost: a payment at another accounting post than the receipt's.
	ErrCodeReceiptOtherPost = "tax.receipt.other_post"
	// ErrCodeReceiptVerified: a verified receipt cannot be changed.
	ErrCodeReceiptVerified = "tax.receipt.verified"
	// ErrCodeReceiptFileRequired: verifying (or attaching a file) needs the receipt's file.
	ErrCodeReceiptFileRequired = "tax.receipt.file_required"
	// ErrCodeReceiptPaymentsRequired: a receipt proves at least one payment, unless it is recorded from its file alone.
	ErrCodeReceiptPaymentsRequired = "tax.receipt.payments_required"
	ErrCodeReceiptNumberRequired   = "tax.receipt.number_required"
	ErrCodeReceiptDateRequired     = "tax.receipt.date_required"
	// ErrCodeReceiptInvalidLine: a line names no payment, or both, or a payment of no amount.
	ErrCodeReceiptInvalidLine = "tax.receipt.invalid_line"
	// ErrCodeReceiptTaxpayerNotFound: the taxpayer profile the receipt names does not exist.
	ErrCodeReceiptTaxpayerNotFound = "tax.receipt.taxpayer_not_found"
)

// ReceiptLine is a payment a receipt proves.
type ReceiptLine struct {
	ID        sharedDomain.ID
	TenantID  sharedDomain.ID
	ReceiptID sharedDomain.ID
	// AllocationID is a Payment Center allocation; PaymentID a payment outside the Payment Center (tax.tax_payments).
	// Exactly one is set.
	AllocationID  *sharedDomain.ID
	PaymentID     *sharedDomain.ID
	ArticleNumber string
	Amount        int64
	Position      int
}

// Receipt is a DGI receipt.
type Receipt struct {
	ID       sharedDomain.ID
	TenantID sharedDomain.ID
	// Number is the receipt's number as printed; empty while the receipt waits to be completed.
	Number         string
	Date           *time.Time
	AccountingPost string
	// TaxpayerProfileID is the taxpayer account the receipt names, when known.
	TaxpayerProfileID *sharedDomain.ID
	PayerName         string
	PaymentMode       string
	PaymentReference  string
	Amount            int64
	Currency          string
	// FileID is the receipt's file (the official PDF, or the scan). PhotoFileID keeps the photo when the official
	// PDF replaces it.
	FileID      *sharedDomain.ID
	PhotoFileID *sharedDomain.ID
	Status      string
	VerifiedBy  *sharedDomain.ID
	VerifiedAt  *time.Time
	// VerifiedSource is agent or dgi once verified.
	VerifiedSource string
	// DgiLink is the QR link of a Côte d'Ivoire receipt, for the DGI lookup.
	DgiLink        string
	LookupAttempts int
	LookupError    string
	LookupAt       *time.Time
	Notes          string
	Lines          []*ReceiptLine
	CreatedBy      sharedDomain.ID
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// ReceiptLineInput is a payment a receipt names.
type ReceiptLineInput struct {
	AllocationID  *sharedDomain.ID
	PaymentID     *sharedDomain.ID
	ArticleNumber string
	Amount        int64
}

// ReceiptInput is a receipt as typed.
type ReceiptInput struct {
	TenantID          sharedDomain.ID
	Number            string
	Date              *time.Time
	AccountingPost    string
	TaxpayerProfileID *sharedDomain.ID
	PayerName         string
	PaymentMode       string
	PaymentReference  string
	Amount            int64
	Currency          string
	FileID            *sharedDomain.ID
	DgiLink           string
	Notes             string
	Lines             []ReceiptLineInput
	CreatedBy         sharedDomain.ID
}

// NewReceipt creates a receipt: received when it is typed with the payments it proves, to_complete when it comes
// from its file alone.
func NewReceipt(in ReceiptInput) (*Receipt, error) {
	now := time.Now().UTC()
	r := &Receipt{ID: sharedDomain.NewID(), TenantID: in.TenantID, CreatedBy: in.CreatedBy, CreatedAt: now, UpdatedAt: now}
	if err := r.SetContent(in); err != nil {
		return nil, err
	}
	return r, nil
}

// SetContent replaces the receipt's fields and lines. A verified receipt cannot be changed. The status follows the
// content: received with its number, date and payments, to_complete otherwise (a receipt with no payment needs its
// file).
func (r *Receipt) SetContent(in ReceiptInput) error {
	if r.Status == ReceiptStatusVerified {
		return NewFiscalError(ErrCodeReceiptVerified, "a verified receipt cannot be changed")
	}
	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if currency == "" {
		return NewFiscalError(ErrCodeFeeCurrencyMismatch, "currency is required")
	}
	if in.Amount < 0 {
		return NewFiscalError(ErrCodeInvalidAmount, "amounts cannot be negative")
	}
	lines := make([]*ReceiptLine, 0, len(in.Lines))
	seen := map[sharedDomain.ID]bool{}
	for i, l := range in.Lines {
		hasAlloc, hasPayment := l.AllocationID != nil && !l.AllocationID.IsZero(), l.PaymentID != nil && !l.PaymentID.IsZero()
		if hasAlloc == hasPayment || l.Amount <= 0 {
			return NewFiscalError(ErrCodeReceiptInvalidLine, "a line names one payment and its amount")
		}
		key := sharedDomain.ID{}
		if hasAlloc {
			key = *l.AllocationID
		} else {
			key = *l.PaymentID
		}
		if seen[key] {
			return NewFiscalError(ErrCodeReceiptPaymentAlreadyProven, "a payment is named twice")
		}
		seen[key] = true
		line := &ReceiptLine{ID: sharedDomain.NewID(), TenantID: r.TenantID, ReceiptID: r.ID, ArticleNumber: strings.TrimSpace(l.ArticleNumber),
			Amount: l.Amount, Position: i + 1}
		if hasAlloc {
			id := *l.AllocationID
			line.AllocationID = &id
		} else {
			id := *l.PaymentID
			line.PaymentID = &id
		}
		lines = append(lines, line)
	}
	number := strings.TrimSpace(in.Number)
	status := ReceiptStatusReceived
	switch {
	case len(lines) == 0:
		if in.FileID == nil || in.FileID.IsZero() {
			return NewFiscalError(ErrCodeReceiptPaymentsRequired, "a receipt names the payments it proves, or comes with its file")
		}
		status = ReceiptStatusToComplete
	case number == "":
		return NewFiscalError(ErrCodeReceiptNumberRequired, "the receipt's number is required")
	case in.Date == nil || in.Date.IsZero():
		return NewFiscalError(ErrCodeReceiptDateRequired, "the receipt's date is required")
	case in.Amount <= 0:
		return NewFiscalError(ErrCodeInvalidAmount, "the receipt's amount must be positive")
	}
	r.Number = number
	r.Date = nil
	if in.Date != nil && !in.Date.IsZero() {
		d := time.Date(in.Date.Year(), in.Date.Month(), in.Date.Day(), 0, 0, 0, 0, time.UTC)
		r.Date = &d
	}
	r.AccountingPost = NormalizeAccountingPost(in.AccountingPost)
	r.TaxpayerProfileID = in.TaxpayerProfileID
	r.PayerName = strings.TrimSpace(in.PayerName)
	r.PaymentMode = strings.TrimSpace(in.PaymentMode)
	r.PaymentReference = strings.TrimSpace(in.PaymentReference)
	r.Amount = in.Amount
	r.Currency = currency
	r.FileID = in.FileID
	if link := strings.TrimSpace(in.DgiLink); link != "" || r.DgiLink == "" {
		r.DgiLink = link
	}
	r.Notes = strings.TrimSpace(in.Notes)
	r.Lines = lines
	r.Status = status
	r.UpdatedAt = time.Now().UTC()
	return nil
}

// FileMissing says the receipt's file is not attached.
func (r *Receipt) FileMissing() bool { return r.FileID == nil || r.FileID.IsZero() }

// LinesTotal is what the lines add up to.
func (r *Receipt) LinesTotal() int64 {
	var total int64
	for _, l := range r.Lines {
		total += l.Amount
	}
	return total
}

// Gap is the receipt's amount less what its lines add up to: what the receipt paid that MAAGI does not know (a
// penalty, a payment not recorded), shown and kept for follow-up. Negative when the lines exceed the receipt.
func (r *Receipt) Gap() int64 { return r.Amount - r.LinesTotal() }

// Verify marks the receipt verified against its file. It needs the file and at least one payment, and a receipt
// already verified is refused.
func (r *Receipt) Verify(by sharedDomain.ID, source string, at time.Time) error {
	if r.Status == ReceiptStatusVerified {
		return NewFiscalError(ErrCodeReceiptVerified, "the receipt is already verified")
	}
	if r.FileMissing() {
		return NewFiscalError(ErrCodeReceiptFileRequired, "the receipt's file is required to verify it")
	}
	if len(r.Lines) == 0 {
		return NewFiscalError(ErrCodeReceiptPaymentsRequired, "the receipt proves no payment")
	}
	at = at.UTC()
	if source != ReceiptVerifiedByDGI {
		source = ReceiptVerifiedByAgent
	}
	r.Status, r.VerifiedSource, r.VerifiedAt, r.UpdatedAt = ReceiptStatusVerified, source, &at, at
	if !by.IsZero() {
		r.VerifiedBy = &by
	}
	return nil
}

// Unverify reopens a verified receipt: it is received again. Anything else is left as it is.
func (r *Receipt) Unverify(at time.Time) {
	if r.Status != ReceiptStatusVerified {
		return
	}
	r.Status, r.VerifiedBy, r.VerifiedAt, r.VerifiedSource, r.UpdatedAt = ReceiptStatusReceived, nil, nil, "", at.UTC()
}

// AttachFile attaches or replaces the receipt's file. A verified receipt keeps the file it was verified against.
func (r *Receipt) AttachFile(fileID sharedDomain.ID, at time.Time) error {
	if r.Status == ReceiptStatusVerified {
		return NewFiscalError(ErrCodeReceiptVerified, "a verified receipt cannot be changed")
	}
	if fileID.IsZero() {
		return NewFiscalError(ErrCodeReceiptFileRequired, "the receipt file is required")
	}
	r.FileID = &fileID
	r.UpdatedAt = at.UTC()
	return nil
}

// ReceiptLineScope is a receipt line with the tax file and the owner of the payment it proves.
type ReceiptLineScope struct {
	AllocationID  *sharedDomain.ID
	PaymentID     *sharedDomain.ID
	ArticleNumber string
	Amount        int64
	DossierID     sharedDomain.ID
	OwnerID       sharedDomain.ID
}

// Event types of receipts (bound to the tax-events stream).
const (
	EventTypeReceiptRecorded = "tax.receipt.recorded"
	EventTypeReceiptVerified = "tax.receipt.verified"
)

// ReceiptRecordedEvent says a receipt was recorded.
type ReceiptRecordedEvent struct{ sharedDomain.BaseDomainEvent }

// ReceiptVerifiedEvent says a receipt was verified.
type ReceiptVerifiedEvent struct{ sharedDomain.BaseDomainEvent }

func receiptPayload(e *sharedDomain.BaseDomainEvent, r *Receipt, scopes []ReceiptLineScope) {
	lines := make([]map[string]any, 0, len(scopes))
	dossiers, owners := []string{}, []string{}
	seenDossier, seenOwner := map[sharedDomain.ID]bool{}, map[sharedDomain.ID]bool{}
	for _, s := range scopes {
		line := map[string]any{"article_number": s.ArticleNumber, "amount": s.Amount, "dossier_id": s.DossierID.String(), "owner_id": s.OwnerID.String()}
		if s.AllocationID != nil {
			line["allocation_id"] = s.AllocationID.String()
		}
		if s.PaymentID != nil {
			line["payment_id"] = s.PaymentID.String()
		}
		lines = append(lines, line)
		if !s.DossierID.IsZero() && !seenDossier[s.DossierID] {
			seenDossier[s.DossierID] = true
			dossiers = append(dossiers, s.DossierID.String())
		}
		if !s.OwnerID.IsZero() && !seenOwner[s.OwnerID] {
			seenOwner[s.OwnerID] = true
			owners = append(owners, s.OwnerID.String())
		}
	}
	e.Payload["tenant_id"] = r.TenantID.String()
	e.Payload["receipt_id"] = r.ID.String()
	e.Payload["number"] = r.Number
	e.Payload["accounting_post"] = r.AccountingPost
	e.Payload["status"] = r.Status
	e.Payload["amount"] = r.Amount
	e.Payload["currency"] = r.Currency
	e.Payload["verified_source"] = r.VerifiedSource
	e.Payload["lines"] = lines
	e.Payload["dossier_ids"] = dossiers
	e.Payload["owner_ids"] = owners
}

// NewReceiptRecordedEvent builds tax.receipt.recorded.
func NewReceiptRecordedEvent(r *Receipt, scopes []ReceiptLineScope, by sharedDomain.ID) ReceiptRecordedEvent {
	e := ReceiptRecordedEvent{BaseDomainEvent: sharedDomain.NewBaseDomainEvent(EventTypeReceiptRecorded, r.ID, "TaxReceipt", by, r.TenantID)}
	receiptPayload(&e.BaseDomainEvent, r, scopes)
	return e
}

// NewReceiptVerifiedEvent builds tax.receipt.verified.
func NewReceiptVerifiedEvent(r *Receipt, scopes []ReceiptLineScope, by sharedDomain.ID) ReceiptVerifiedEvent {
	e := ReceiptVerifiedEvent{BaseDomainEvent: sharedDomain.NewBaseDomainEvent(EventTypeReceiptVerified, r.ID, "TaxReceipt", by, r.TenantID)}
	receiptPayload(&e.BaseDomainEvent, r, scopes)
	return e
}
