package services

import (
	"context"
	"sort"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_receipt_service.go — property tax redesign P0.4d, the DGI receipt (quittance) as its own record. A receipt is
// recorded with the payments it proves (Payment Center allocations that were sent, and payments by the owner),
// or from its file alone (to_complete). A payment is proven by one receipt only; the lines need not add up to the
// receipt's amount (the gap is shown). Verifying needs the file. Every write runs in one tenant transaction and
// the events go through the outbox in it.
//
// Permissions: reads are tax:view and every write, unverify included, tax:manage (the tax route group's method
// gate): there is no finer "manager" permission in the tax area.

// ReceiptReader reads a receipt from the DGI through its QR link, in the background (the lookup task). Nil: no
// lookup, a receipt recorded from its file alone stays to_complete.
type ReceiptReader interface {
	// Queue asks for the receipt to be read. It returns true when the lookup was queued: the receipt is then
	// stored as reading, and the reader settles it later.
	Queue(ctx context.Context, tenantID, receiptID sharedDomain.ID, link string) (bool, error)
}

// ReceiptLinkReader reads the QR link out of a stored receipt file, for the country (nil: no QR reading).
type ReceiptLinkReader interface {
	// LinkFromFile returns the authority's link the file's QR code holds, or false when it has none. A file that
	// cannot be read has no link; it is not an error.
	LinkFromFile(ctx context.Context, tenantID sharedDomain.ID, country string, fileID sharedDomain.ID) (domain.ReceiptLink, bool, error)
}

// TaxReceiptService records, edits and verifies DGI receipts.
type TaxReceiptService struct {
	receipts   interfaces.TaxReceiptRepository
	profiles   StatementProfiles // nil: the taxpayer profile is not checked
	currencyOf func(countryCode string) (string, bool)
	tx         persistence.TxManager
	events     EventSaver // nil: no event
	reader     ReceiptReader
	links      ReceiptLinkReader
	now        func() time.Time
}

// NewTaxReceiptService builds the service. profiles, events may be nil.
func NewTaxReceiptService(receipts interfaces.TaxReceiptRepository, profiles StatementProfiles, tx persistence.TxManager, events EventSaver) *TaxReceiptService {
	return &TaxReceiptService{receipts: receipts, profiles: profiles, currencyOf: domain.CountryCurrency, tx: tx, events: events, now: time.Now}
}

// WithReader sets the DGI lookup of receipts recorded with a QR link.
func (s *TaxReceiptService) WithReader(r ReceiptReader) *TaxReceiptService {
	s.reader = r
	return s
}

// WithLinkReader sets the reading of the QR code of an uploaded receipt file.
func (s *TaxReceiptService) WithLinkReader(r ReceiptLinkReader) *TaxReceiptService {
	s.links = r
	return s
}

// WithCurrencies replaces where country currencies come from (tests).
func (s *TaxReceiptService) WithCurrencies(fn func(countryCode string) (string, bool)) *TaxReceiptService {
	s.currencyOf = fn
	return s
}

var _ interfaces.OwnerPaymentReceipts = (*TaxReceiptService)(nil)

// ReceiptPaymentRequest names a payment a receipt proves: a Payment Center allocation (allocation_id), or a
// payment outside the Payment Center (payment_id: a payment row, or the id of a payment by the owner, which takes
// all its rows).
type ReceiptPaymentRequest struct {
	AllocationID *sharedDomain.ID `json:"allocation_id"`
	PaymentID    *sharedDomain.ID `json:"payment_id"`
	// Amount is what the receipt shows for the payment, in minor units; the payment's own amount when 0.
	Amount int64 `json:"amount" validate:"gte=0"`
	// ArticleNumber is the notice's number as printed on the receipt; the tax file's notice when empty.
	ArticleNumber string `json:"article_number" validate:"omitempty,max=40"`
}

// CreateReceiptRequest records a receipt.
type CreateReceiptRequest struct {
	// Number is the receipt's number as printed; required with payments.
	Number string `json:"number" validate:"omitempty,max=100"`
	// ReceiptDate is the date printed (YYYY-MM-DD).
	ReceiptDate    string `json:"receipt_date" validate:"omitempty,max=40"`
	AccountingPost string `json:"accounting_post" validate:"omitempty,max=64"`
	// Amount is the receipt's amount as printed, in minor units.
	Amount            int64            `json:"amount" validate:"gte=0"`
	Currency          string           `json:"currency" validate:"omitempty,len=3"`
	TaxpayerProfileID *sharedDomain.ID `json:"taxpayer_profile_id"`
	PayerName         string           `json:"payer_name" validate:"omitempty,max=255"`
	PaymentMode       string           `json:"payment_mode" validate:"omitempty,max=100"`
	PaymentReference  string           `json:"payment_reference" validate:"omitempty,max=255"`
	// FileID is the uploaded receipt (files module). Without payments, the receipt is recorded from its file alone.
	FileID *sharedDomain.ID `json:"file_id"`
	// DgiLink is the QR link of a Côte d'Ivoire receipt, read from the DGI when the lookup is available.
	DgiLink  string                  `json:"dgi_link" validate:"omitempty,max=2000"`
	Notes    string                  `json:"notes" validate:"omitempty,max=1000"`
	Payments []ReceiptPaymentRequest `json:"payments" validate:"max=200,dive"`
}

// UpdateReceiptRequest edits a receipt that is not verified (the fields given replace what is stored; payments
// replace all the lines), or, with an action, attaches its file, verifies it or reopens it.
type UpdateReceiptRequest struct {
	Action            string                   `json:"action" validate:"omitempty,oneof=attach_file verify unverify"`
	Number            *string                  `json:"number" validate:"omitempty,max=100"`
	ReceiptDate       *string                  `json:"receipt_date" validate:"omitempty,max=40"`
	AccountingPost    *string                  `json:"accounting_post" validate:"omitempty,max=64"`
	Amount            *int64                   `json:"amount" validate:"omitempty,gte=0"`
	TaxpayerProfileID *sharedDomain.ID         `json:"taxpayer_profile_id"`
	PayerName         *string                  `json:"payer_name" validate:"omitempty,max=255"`
	PaymentMode       *string                  `json:"payment_mode" validate:"omitempty,max=100"`
	PaymentReference  *string                  `json:"payment_reference" validate:"omitempty,max=255"`
	FileID            *sharedDomain.ID         `json:"file_id"`
	Notes             *string                  `json:"notes" validate:"omitempty,max=1000"`
	Payments          *[]ReceiptPaymentRequest `json:"payments" validate:"omitempty,max=200,dive"`
}

// ReceiptLineResponse is a payment a receipt proves.
type ReceiptLineResponse struct {
	AllocationID  *sharedDomain.ID `json:"allocation_id,omitempty"`
	PaymentID     *sharedDomain.ID `json:"payment_id,omitempty"`
	DossierID     sharedDomain.ID  `json:"dossier_id"`
	OwnerID       sharedDomain.ID  `json:"owner_id"`
	ArticleNumber string           `json:"article_number"`
	Amount        int64            `json:"amount"`
}

// ReceiptResponse is a receipt. The list leaves lines empty and carries line_count.
type ReceiptResponse struct {
	ID                sharedDomain.ID  `json:"id"`
	Number            string           `json:"number"`
	ReceiptDate       *string          `json:"receipt_date"`
	AccountingPost    string           `json:"accounting_post"`
	TaxpayerProfileID *sharedDomain.ID `json:"taxpayer_profile_id,omitempty"`
	PayerName         string           `json:"payer_name"`
	PaymentMode       string           `json:"payment_mode"`
	PaymentReference  string           `json:"payment_reference"`
	Amount            int64            `json:"amount"`
	Currency          string           `json:"currency"`
	FileID            *sharedDomain.ID `json:"file_id,omitempty"`
	PhotoFileID       *sharedDomain.ID `json:"photo_file_id,omitempty"`
	// FileMissing: the receipt's file is not attached; the receipt cannot be verified until it is.
	FileMissing    bool             `json:"file_missing"`
	Status         string           `json:"status"`
	VerifiedBy     *sharedDomain.ID `json:"verified_by,omitempty"`
	VerifiedAt     *time.Time       `json:"verified_at,omitempty"`
	VerifiedSource string           `json:"verified_source,omitempty"`
	DgiLink        string           `json:"dgi_link,omitempty"`
	LookupError    string           `json:"lookup_error,omitempty"`
	// LookupIssues are what the DGI lookup could not settle, one code each (lookup_error split): a failure such as
	// unreachable or unreadable, or what did not match, such as row_unmatched:<article number>, amount_mismatch:<article
	// number>, post_mismatch:<article number>, ncc_mismatch. Codes only: the screen words them.
	LookupIssues []string `json:"lookup_issues"`
	Notes        string   `json:"notes"`
	LineCount    int64    `json:"line_count"`
	// LinesTotal is what the lines add up to; Gap the receipt's amount less that (what the receipt paid that MAAGI
	// does not know), kept for follow-up.
	LinesTotal int64                 `json:"lines_total"`
	Gap        int64                 `json:"gap"`
	Lines      []ReceiptLineResponse `json:"lines"`
	CreatedAt  time.Time             `json:"created_at"`
	UpdatedAt  time.Time             `json:"updated_at"`
}

func lookupIssues(lookupError string) []string {
	out := []string{}
	for _, i := range strings.Split(lookupError, ",") {
		if i = strings.TrimSpace(i); i != "" {
			out = append(out, i)
		}
	}
	return out
}

func receiptResponse(r *domain.Receipt, lineCount, linesTotal int64, scopes []domain.ReceiptLineScope) ReceiptResponse {
	out := ReceiptResponse{
		ID: r.ID, Number: r.Number, AccountingPost: r.AccountingPost, TaxpayerProfileID: r.TaxpayerProfileID, PayerName: r.PayerName,
		PaymentMode: r.PaymentMode, PaymentReference: r.PaymentReference, Amount: r.Amount, Currency: r.Currency, FileID: r.FileID,
		PhotoFileID: r.PhotoFileID, FileMissing: r.FileMissing(), Status: r.Status, VerifiedBy: r.VerifiedBy, VerifiedAt: r.VerifiedAt,
		VerifiedSource: r.VerifiedSource, DgiLink: r.DgiLink, LookupError: r.LookupError, LookupIssues: lookupIssues(r.LookupError), Notes: r.Notes, LineCount: lineCount,
		LinesTotal: linesTotal, Gap: r.Amount - linesTotal, Lines: []ReceiptLineResponse{}, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
	if r.Date != nil {
		d := r.Date.Format("2006-01-02")
		out.ReceiptDate = &d
	}
	for _, sc := range scopes {
		out.Lines = append(out.Lines, ReceiptLineResponse{AllocationID: sc.AllocationID, PaymentID: sc.PaymentID, DossierID: sc.DossierID,
			OwnerID: sc.OwnerID, ArticleNumber: sc.ArticleNumber, Amount: sc.Amount})
	}
	return out
}

func parseReceiptDate(s string) (*time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	for _, layout := range []string{"2006-01-02", time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
			return &d, nil
		}
	}
	return nil, domain.NewFiscalError(domain.ErrCodeReceiptDateRequired, "the receipt's date is not a date")
}

// resolvedLines are the payments a receipt names, found and checked.
type resolvedLines struct {
	inputs        []domain.ReceiptLineInput
	scopes        []domain.ReceiptLineScope
	allocationIDs []sharedDomain.ID
	paymentIDs    []sharedDomain.ID
	currency      string
}

// resolvePayments finds the payments named, locks them and checks them against the receipt: each exists, counts as
// paid (an allocation that was sent, a payment by the owner that is not cancelled), is at the receipt's post
// (a payment whose post is not known fits any), is in the receipt's currency and is proven by no other receipt.
func (s *TaxReceiptService) resolvePayments(ctx context.Context, tenantID sharedDomain.ID, receiptID *sharedDomain.ID, post, currency string, reqs []ReceiptPaymentRequest) (*resolvedLines, error) {
	out := &resolvedLines{inputs: []domain.ReceiptLineInput{}, scopes: []domain.ReceiptLineScope{}, currency: currency}
	if len(reqs) == 0 {
		return out, nil
	}
	for _, rq := range reqs {
		hasAlloc, hasPayment := rq.AllocationID != nil && !rq.AllocationID.IsZero(), rq.PaymentID != nil && !rq.PaymentID.IsZero()
		if hasAlloc == hasPayment || rq.Amount < 0 {
			return nil, domain.NewFiscalError(domain.ErrCodeReceiptInvalidLine, "a line names one payment")
		}
		if hasAlloc {
			out.allocationIDs = append(out.allocationIDs, *rq.AllocationID)
		} else {
			out.paymentIDs = append(out.paymentIDs, *rq.PaymentID)
		}
	}
	found, err := s.receipts.LockPayments(ctx, tenantID, out.allocationIDs, out.paymentIDs)
	if err != nil {
		return nil, err
	}
	byAlloc := map[sharedDomain.ID]interfaces.ProvablePayment{}
	byPayment := map[sharedDomain.ID]interfaces.ProvablePayment{}
	byGroup := map[sharedDomain.ID][]interfaces.ProvablePayment{}
	for _, p := range found {
		if p.AllocationID != nil {
			byAlloc[*p.AllocationID] = p
			continue
		}
		byPayment[*p.PaymentID] = p
		if p.GroupID != nil {
			byGroup[*p.GroupID] = append(byGroup[*p.GroupID], p)
		}
	}
	out.allocationIDs, out.paymentIDs = nil, nil
	taken := map[sharedDomain.ID]bool{}
	add := func(p interfaces.ProvablePayment, amount int64, article string) error {
		switch {
		case !p.Counted || (p.AllocationID == nil && p.Source != domain.PaymentSourceOwnerDirect):
			return domain.NewFiscalError(domain.ErrCodeReceiptPaymentNotFound, "a payment cannot be proven by a receipt yet")
		case post != "" && p.AccountingPost != "" && p.AccountingPost != post:
			return domain.NewFiscalError(domain.ErrCodeReceiptOtherPost, "a payment is at another accounting post")
		case p.ReceiptID != nil && (receiptID == nil || *p.ReceiptID != *receiptID):
			return domain.NewFiscalError(domain.ErrCodeReceiptPaymentAlreadyProven, "a payment is already proven by another receipt")
		case p.Currency != "" && out.currency != "" && p.Currency != out.currency:
			return domain.NewFiscalError(domain.ErrCodePaymentCurrencyMismatch, "a payment is in another currency than the receipt")
		}
		if out.currency == "" {
			out.currency = p.Currency
		}
		if amount <= 0 {
			amount = p.Amount
		}
		if article == "" {
			article = p.ArticleNumber
		}
		in := domain.ReceiptLineInput{AllocationID: p.AllocationID, PaymentID: p.PaymentID, ArticleNumber: article, Amount: amount}
		key := sharedDomain.ID{}
		if p.AllocationID != nil {
			key = *p.AllocationID
			out.allocationIDs = append(out.allocationIDs, key)
		} else {
			key = *p.PaymentID
			out.paymentIDs = append(out.paymentIDs, key)
		}
		if taken[key] {
			return domain.NewFiscalError(domain.ErrCodeReceiptPaymentAlreadyProven, "a payment is named twice")
		}
		taken[key] = true
		out.inputs = append(out.inputs, in)
		out.scopes = append(out.scopes, domain.ReceiptLineScope{AllocationID: p.AllocationID, PaymentID: p.PaymentID, ArticleNumber: article,
			Amount: amount, DossierID: p.DossierID, OwnerID: p.OwnerID})
		return nil
	}
	for _, rq := range reqs {
		if rq.AllocationID != nil && !rq.AllocationID.IsZero() {
			p, ok := byAlloc[*rq.AllocationID]
			if !ok {
				return nil, domain.NewFiscalError(domain.ErrCodeReceiptPaymentNotFound, "a payment was not found")
			}
			if err := add(p, rq.Amount, rq.ArticleNumber); err != nil {
				return nil, err
			}
			continue
		}
		if p, ok := byPayment[*rq.PaymentID]; ok {
			if err := add(p, rq.Amount, rq.ArticleNumber); err != nil {
				return nil, err
			}
			continue
		}
		rows := byGroup[*rq.PaymentID]
		if len(rows) == 0 {
			return nil, domain.NewFiscalError(domain.ErrCodeReceiptPaymentNotFound, "a payment was not found")
		}
		for _, p := range rows {
			if !p.Counted {
				continue // a cancelled row of the payment proves nothing
			}
			if err := add(p, 0, ""); err != nil {
				return nil, err
			}
		}
	}
	if len(out.inputs) == 0 {
		return nil, domain.NewFiscalError(domain.ErrCodeReceiptPaymentNotFound, "a payment was not found")
	}
	return out, nil
}

// profileCurrency checks the taxpayer profile and returns the currency of its country.
func (s *TaxReceiptService) profileCurrency(ctx context.Context, tenantID sharedDomain.ID, profileID *sharedDomain.ID) (string, error) {
	if profileID == nil || profileID.IsZero() || s.profiles == nil {
		return "", nil
	}
	p, err := s.profiles.GetByID(ctx, tenantID, *profileID)
	if err != nil || p == nil {
		return "", domain.NewFiscalError(domain.ErrCodeReceiptTaxpayerNotFound, "the taxpayer profile was not found")
	}
	if c, ok := s.currencyOf(p.JurisdictionCode); ok {
		return c, nil
	}
	return "", nil
}

// Create records a receipt in one transaction: it checks the payments it names, sets their receipt (received),
// and raises tax.receipt.recorded. country is the tenant's ISO country, the currency's last resort.
func (s *TaxReceiptService) Create(ctx context.Context, tenantID sharedDomain.ID, country string, req CreateReceiptRequest, userID sharedDomain.ID) (*ReceiptResponse, error) {
	date, err := parseReceiptDate(req.ReceiptDate)
	if err != nil {
		return nil, err
	}
	if req, err = s.withQRLink(ctx, tenantID, country, req); err != nil {
		return nil, err
	}
	var out *ReceiptResponse
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		profileCur, err := s.profileCurrency(ctx, tenantID, req.TaxpayerProfileID)
		if err != nil {
			return err
		}
		post := domain.NormalizeAccountingPost(req.AccountingPost)
		currency := strings.ToUpper(strings.TrimSpace(req.Currency))
		lines, err := s.resolvePayments(ctx, tenantID, nil, post, currency, req.Payments)
		if err != nil {
			return err
		}
		currency = lines.currency
		if currency == "" {
			currency = profileCur
		}
		if currency == "" {
			c, ok := s.currencyOf(strings.ToUpper(strings.TrimSpace(country)))
			if !ok {
				return domain.NewFiscalError(domain.ErrCodeCountryCurrencyUnknown, "the country pack has no currency")
			}
			currency = c
		}
		r, err := domain.NewReceipt(domain.ReceiptInput{
			TenantID: tenantID, Number: req.Number, Date: date, AccountingPost: post, TaxpayerProfileID: req.TaxpayerProfileID, PayerName: req.PayerName,
			PaymentMode: req.PaymentMode, PaymentReference: req.PaymentReference, Amount: req.Amount, Currency: currency, FileID: req.FileID,
			DgiLink: req.DgiLink, Notes: req.Notes, Lines: lines.inputs, CreatedBy: userID,
		})
		if err != nil {
			return err
		}
		if s.reader != nil && r.DgiLink != "" && r.Status == domain.ReceiptStatusToComplete {
			r.Status = domain.ReceiptStatusReading
		}
		if err := s.receipts.Insert(ctx, r); err != nil {
			return err
		}
		if err := s.receipts.SetPaymentsReceipt(ctx, tenantID, &r.ID, domain.ReceiptReceived, lines.allocationIDs, lines.paymentIDs); err != nil {
			return err
		}
		if r.Status == domain.ReceiptStatusReading {
			queued, err := s.reader.Queue(ctx, tenantID, r.ID, r.DgiLink)
			if err != nil {
				return err
			}
			if !queued {
				r.Status = domain.ReceiptStatusToComplete
				if err := s.receipts.Save(ctx, r); err != nil {
					return err
				}
			}
		}
		if r.Status == domain.ReceiptStatusReceived && s.events != nil {
			if err := s.events.SaveEventCtx(ctx, domain.NewReceiptRecordedEvent(r, lines.scopes, userID)); err != nil {
				return err
			}
		}
		res := receiptResponse(r, int64(len(r.Lines)), r.LinesTotal(), lines.scopes)
		out = &res
		return nil
	})
	return out, err
}

// withQRLink reads the QR code of the receipt's file (local and fast): a link of the country's authority is kept
// and its receipt number fills the number, which must be the number typed when there is one.
func (s *TaxReceiptService) withQRLink(ctx context.Context, tenantID sharedDomain.ID, country string, req CreateReceiptRequest) (CreateReceiptRequest, error) {
	if s.links == nil || req.FileID == nil || req.FileID.IsZero() || strings.TrimSpace(req.DgiLink) != "" {
		return req, nil
	}
	link, ok, err := s.links.LinkFromFile(ctx, tenantID, country, *req.FileID)
	if err != nil || !ok {
		return req, err
	}
	number := strings.TrimSpace(req.Number)
	if number != "" && !strings.EqualFold(number, link.Number) {
		return req, domain.NewFiscalError(domain.ErrCodeReceiptLinkNumberMismatch, "the receipt number typed is not the one of its QR code")
	}
	req.DgiLink = link.Canonical
	req.Number = link.Number
	return req, nil
}

// Get returns a receipt with its lines.
func (s *TaxReceiptService) Get(ctx context.Context, tenantID, id sharedDomain.ID) (*ReceiptResponse, error) {
	r, err := s.receipts.Get(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeReceiptNotFound, "receipt not found")
	}
	scopes, err := s.receipts.LineScopes(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	res := receiptResponse(r, int64(len(r.Lines)), r.LinesTotal(), scopes)
	return &res, nil
}

// ReceiptListQuery filters the receipts.
type ReceiptListQuery struct {
	AccountingPost    string
	Status            string
	FileMissing       *bool
	TaxpayerProfileID *sharedDomain.ID
	DateFrom, DateTo  *time.Time
	Search            string
	Offset            int
	Limit             int
}

// List returns one page of receipts, newest first, without their lines.
func (s *TaxReceiptService) List(ctx context.Context, tenantID sharedDomain.ID, q ReceiptListQuery) ([]ReceiptResponse, int64, error) {
	items, total, err := s.receipts.List(ctx, tenantID, interfaces.ReceiptFilter{AccountingPost: q.AccountingPost, Status: q.Status, FileMissing: q.FileMissing,
		TaxpayerProfileID: q.TaxpayerProfileID, DateFrom: q.DateFrom, DateTo: q.DateTo, Search: strings.TrimSpace(q.Search), Offset: q.Offset, Limit: q.Limit})
	if err != nil {
		return nil, 0, err
	}
	out := make([]ReceiptResponse, 0, len(items))
	for i := range items {
		it := items[i]
		out = append(out, receiptResponse(&it.Receipt, it.LineCount, it.LinesTotal, nil))
	}
	return out, total, nil
}

// ReceiptCandidateQuery filters the payments a receipt may be given.
type ReceiptCandidateQuery struct {
	AccountingPost   string
	DateFrom, DateTo *time.Time
	DossierID        *sharedDomain.ID
}

// ReceiptCandidateResponse is a payment no receipt proves yet. kind is allocation (id is the allocation's) or payment
// (id is the payment row's); amount is in minor units of currency.
type ReceiptCandidateResponse struct {
	Kind             string          `json:"kind"`
	ID               sharedDomain.ID `json:"id"`
	DossierID        sharedDomain.ID `json:"dossier_id"`
	OwnerID          sharedDomain.ID `json:"owner_id"`
	OwnerName        string          `json:"owner_name"`
	OwnerSalutation  string          `json:"owner_salutation"`
	AssetLabel       string          `json:"asset_label"`
	FiscalYear       int             `json:"fiscal_year"`
	InstalmentNumber int             `json:"instalment_number"`
	AccountingPost   string          `json:"accounting_post"`
	ArticleNumber    string          `json:"article_number"`
	Amount           int64           `json:"amount"`
	Currency         string          `json:"currency"`
	PaidOn           string          `json:"paid_on"`
}

// Candidates lists the payments no receipt proves yet, newest first: what the receipt screen offers to tick.
func (s *TaxReceiptService) Candidates(ctx context.Context, tenantID sharedDomain.ID, q ReceiptCandidateQuery) ([]ReceiptCandidateResponse, error) {
	items, err := s.receipts.Candidates(ctx, tenantID, interfaces.ReceiptCandidateFilter{AccountingPost: q.AccountingPost, DateFrom: q.DateFrom, DateTo: q.DateTo, DossierID: q.DossierID})
	if err != nil {
		return nil, err
	}
	out := make([]ReceiptCandidateResponse, 0, len(items))
	for _, c := range items {
		paidOn := ""
		if !c.PaidOn.IsZero() {
			paidOn = c.PaidOn.Format("2006-01-02")
		}
		out = append(out, ReceiptCandidateResponse{Kind: c.Kind, ID: c.ID, DossierID: c.DossierID, OwnerID: c.OwnerID, OwnerName: c.OwnerName,
			OwnerSalutation: c.OwnerSalutation, AssetLabel: c.AssetLabel, FiscalYear: c.FiscalYear, InstalmentNumber: c.InstalmentNumber,
			AccountingPost: c.AccountingPost, ArticleNumber: c.ArticleNumber, Amount: c.Amount, Currency: c.Currency, PaidOn: paidOn})
	}
	return out, nil
}

func (s *TaxReceiptService) lock(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.Receipt, error) {
	r, err := s.receipts.GetForUpdate(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeReceiptNotFound, "receipt not found")
	}
	return r, nil
}

func lineIDs(r *domain.Receipt) (allocations, payments []sharedDomain.ID) {
	for _, l := range r.Lines {
		if l.AllocationID != nil {
			allocations = append(allocations, *l.AllocationID)
		}
		if l.PaymentID != nil {
			payments = append(payments, *l.PaymentID)
		}
	}
	return allocations, payments
}

// Update edits a receipt that is not verified, or applies an action.
func (s *TaxReceiptService) Update(ctx context.Context, tenantID, id sharedDomain.ID, req UpdateReceiptRequest, userID sharedDomain.ID) (*ReceiptResponse, error) {
	switch req.Action {
	case "attach_file":
		return s.attachFile(ctx, tenantID, id, req.FileID)
	case "verify":
		return s.verify(ctx, tenantID, id, userID)
	case "unverify":
		return s.unverify(ctx, tenantID, id)
	}
	var date *time.Time
	if req.ReceiptDate != nil {
		d, err := parseReceiptDate(*req.ReceiptDate)
		if err != nil {
			return nil, err
		}
		date = d
	}
	var out *ReceiptResponse
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		r, err := s.lock(ctx, tenantID, id)
		if err != nil {
			return err
		}
		if r.Status == domain.ReceiptStatusVerified {
			return domain.NewFiscalError(domain.ErrCodeReceiptVerified, "a verified receipt cannot be changed")
		}
		wasReceived := r.Status == domain.ReceiptStatusReceived
		in := domain.ReceiptInput{TenantID: tenantID, Number: r.Number, Date: r.Date, AccountingPost: r.AccountingPost, TaxpayerProfileID: r.TaxpayerProfileID,
			PayerName: r.PayerName, PaymentMode: r.PaymentMode, PaymentReference: r.PaymentReference, Amount: r.Amount, Currency: r.Currency,
			FileID: r.FileID, DgiLink: r.DgiLink, Notes: r.Notes, CreatedBy: r.CreatedBy}
		if req.Number != nil {
			in.Number = *req.Number
		}
		if req.ReceiptDate != nil {
			in.Date = date
		}
		if req.AccountingPost != nil {
			in.AccountingPost = *req.AccountingPost
		}
		if req.Amount != nil {
			in.Amount = *req.Amount
		}
		if req.TaxpayerProfileID != nil {
			if _, err := s.profileCurrency(ctx, tenantID, req.TaxpayerProfileID); err != nil {
				return err
			}
			in.TaxpayerProfileID = req.TaxpayerProfileID
		}
		if req.PayerName != nil {
			in.PayerName = *req.PayerName
		}
		if req.PaymentMode != nil {
			in.PaymentMode = *req.PaymentMode
		}
		if req.PaymentReference != nil {
			in.PaymentReference = *req.PaymentReference
		}
		if req.FileID != nil {
			in.FileID = req.FileID
		}
		if req.Notes != nil {
			in.Notes = *req.Notes
		}
		oldAllocations, oldPayments := lineIDs(r)
		var scopes []domain.ReceiptLineScope
		var newAllocations, newPayments []sharedDomain.ID
		if req.Payments != nil {
			lines, err := s.resolvePayments(ctx, tenantID, &r.ID, domain.NormalizeAccountingPost(in.AccountingPost), r.Currency, *req.Payments)
			if err != nil {
				return err
			}
			in.Lines, scopes, newAllocations, newPayments = lines.inputs, lines.scopes, lines.allocationIDs, lines.paymentIDs
		} else {
			for _, l := range r.Lines {
				in.Lines = append(in.Lines, domain.ReceiptLineInput{AllocationID: l.AllocationID, PaymentID: l.PaymentID, ArticleNumber: l.ArticleNumber, Amount: l.Amount})
			}
			newAllocations, newPayments = oldAllocations, oldPayments
		}
		if err := r.SetContent(in); err != nil {
			return err
		}
		if err := s.receipts.Save(ctx, r); err != nil {
			return err
		}
		if req.Payments != nil {
			if err := s.receipts.SetPaymentsReceipt(ctx, tenantID, nil, domain.ReceiptMissing, oldAllocations, oldPayments); err != nil {
				return err
			}
		}
		if err := s.receipts.SetPaymentsReceipt(ctx, tenantID, &r.ID, domain.ReceiptReceived, newAllocations, newPayments); err != nil {
			return err
		}
		if req.Payments == nil {
			scopes, err = s.receipts.LineScopes(ctx, tenantID, r.ID)
			if err != nil {
				return err
			}
		}
		if !wasReceived && r.Status == domain.ReceiptStatusReceived && s.events != nil {
			if err := s.events.SaveEventCtx(ctx, domain.NewReceiptRecordedEvent(r, scopes, userID)); err != nil {
				return err
			}
		}
		res := receiptResponse(r, int64(len(r.Lines)), r.LinesTotal(), scopes)
		out = &res
		return nil
	})
	return out, err
}

func (s *TaxReceiptService) attachFile(ctx context.Context, tenantID, id sharedDomain.ID, fileID *sharedDomain.ID) (*ReceiptResponse, error) {
	if fileID == nil || fileID.IsZero() {
		return nil, domain.NewFiscalError(domain.ErrCodeReceiptFileRequired, "the receipt file is required")
	}
	var out *ReceiptResponse
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		r, err := s.lock(ctx, tenantID, id)
		if err != nil {
			return err
		}
		if err := r.AttachFile(*fileID, s.now()); err != nil {
			return err
		}
		if err := s.receipts.Save(ctx, r); err != nil {
			return err
		}
		scopes, err := s.receipts.LineScopes(ctx, tenantID, id)
		if err != nil {
			return err
		}
		res := receiptResponse(r, int64(len(r.Lines)), r.LinesTotal(), scopes)
		out = &res
		return nil
	})
	return out, err
}

// verify verifies the receipt against its file: its payments show "receipt verified" and tax.receipt.verified is
// raised. Verifying a receipt already verified changes nothing and raises nothing.
func (s *TaxReceiptService) verify(ctx context.Context, tenantID, id, userID sharedDomain.ID) (*ReceiptResponse, error) {
	var out *ReceiptResponse
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		r, err := s.lock(ctx, tenantID, id)
		if err != nil {
			return err
		}
		scopes, err := s.receipts.LineScopes(ctx, tenantID, id)
		if err != nil {
			return err
		}
		if r.Status != domain.ReceiptStatusVerified {
			if err := r.Verify(userID, domain.ReceiptVerifiedByAgent, s.now()); err != nil {
				return err
			}
			if err := s.receipts.Save(ctx, r); err != nil {
				return err
			}
			if err := s.receipts.SetReceiptPaymentsStatus(ctx, tenantID, id, domain.ReceiptVerified); err != nil {
				return err
			}
			if s.events != nil {
				if err := s.events.SaveEventCtx(ctx, domain.NewReceiptVerifiedEvent(r, scopes, userID)); err != nil {
					return err
				}
			}
		}
		res := receiptResponse(r, int64(len(r.Lines)), r.LinesTotal(), scopes)
		out = &res
		return nil
	})
	return out, err
}

// unverify reopens a verified receipt: it and its payments are received again.
func (s *TaxReceiptService) unverify(ctx context.Context, tenantID, id sharedDomain.ID) (*ReceiptResponse, error) {
	var out *ReceiptResponse
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		r, err := s.lock(ctx, tenantID, id)
		if err != nil {
			return err
		}
		if r.Status == domain.ReceiptStatusVerified {
			r.Unverify(s.now())
			if err := s.receipts.Save(ctx, r); err != nil {
				return err
			}
			if err := s.receipts.SetReceiptPaymentsStatus(ctx, tenantID, id, domain.ReceiptReceived); err != nil {
				return err
			}
		}
		scopes, err := s.receipts.LineScopes(ctx, tenantID, id)
		if err != nil {
			return err
		}
		res := receiptResponse(r, int64(len(r.Lines)), r.LinesTotal(), scopes)
		out = &res
		return nil
	})
	return out, err
}

// Delete removes a receipt that is not verified: its payments go back to receipt missing.
func (s *TaxReceiptService) Delete(ctx context.Context, tenantID, id sharedDomain.ID) error {
	return s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		r, err := s.lock(ctx, tenantID, id)
		if err != nil {
			return err
		}
		if r.Status == domain.ReceiptStatusVerified {
			return domain.NewFiscalError(domain.ErrCodeReceiptVerified, "a verified receipt cannot be removed")
		}
		allocations, payments := lineIDs(r)
		if err := s.receipts.SetPaymentsReceipt(ctx, tenantID, nil, domain.ReceiptMissing, allocations, payments); err != nil {
			return err
		}
		return s.receipts.Delete(ctx, tenantID, id)
	})
}

// RecordForOwnerPayment gives a payment by the owner typed with a receipt number its receipt at once (received, no
// file; the file can follow). A receipt of the same number at the same post that is not verified takes the rows as
// lines; one that is verified is left as it is. It joins the caller's transaction.
func (s *TaxReceiptService) RecordForOwnerPayment(ctx context.Context, in interfaces.OwnerPaymentReceiptInput) error {
	number := strings.TrimSpace(in.Number)
	if number == "" || len(in.Rows) == 0 {
		return nil
	}
	post := domain.NormalizeAccountingPost(in.AccountingPost)
	return s.tx.WithinTenantTx(ctx, in.TenantID.String(), func(ctx context.Context) error {
		rows := make([]ReceiptPaymentRequest, 0, len(in.Rows))
		for _, r := range in.Rows {
			id := r.PaymentID
			rows = append(rows, ReceiptPaymentRequest{PaymentID: &id, Amount: r.Amount, ArticleNumber: r.ArticleNumber})
		}
		existing, err := s.receipts.GetByNumberForUpdate(ctx, in.TenantID, post, number)
		if err != nil {
			return err
		}
		if existing != nil && existing.Status == domain.ReceiptStatusVerified {
			return nil
		}
		var receiptID *sharedDomain.ID
		if existing != nil {
			receiptID = &existing.ID
		}
		lines, err := s.resolvePayments(ctx, in.TenantID, receiptID, post, in.Currency, rows)
		if err != nil {
			return err
		}
		date := time.Date(in.Date.Year(), in.Date.Month(), in.Date.Day(), 0, 0, 0, 0, time.UTC)
		if existing != nil {
			ri := domain.ReceiptInput{TenantID: in.TenantID, Number: existing.Number, Date: existing.Date, AccountingPost: existing.AccountingPost,
				TaxpayerProfileID: existing.TaxpayerProfileID, PayerName: existing.PayerName, PaymentMode: existing.PaymentMode,
				PaymentReference: existing.PaymentReference, Amount: existing.Amount, Currency: existing.Currency, FileID: existing.FileID,
				DgiLink: existing.DgiLink, Notes: existing.Notes, CreatedBy: existing.CreatedBy}
			for _, l := range existing.Lines {
				ri.Lines = append(ri.Lines, domain.ReceiptLineInput{AllocationID: l.AllocationID, PaymentID: l.PaymentID, ArticleNumber: l.ArticleNumber, Amount: l.Amount})
			}
			ri.Lines = append(ri.Lines, lines.inputs...)
			var total int64
			for _, l := range ri.Lines {
				total += l.Amount
			}
			if total > ri.Amount {
				ri.Amount = total
			}
			if err := existing.SetContent(ri); err != nil {
				return err
			}
			if err := s.receipts.Save(ctx, existing); err != nil {
				return err
			}
			return s.receipts.SetPaymentsReceipt(ctx, in.TenantID, &existing.ID, domain.ReceiptReceived, lines.allocationIDs, lines.paymentIDs)
		}
		profile := in.TaxpayerProfileID
		r, err := domain.NewReceipt(domain.ReceiptInput{TenantID: in.TenantID, Number: number, Date: &date, AccountingPost: post, TaxpayerProfileID: &profile,
			Amount: in.Amount, Currency: lines.currency, Lines: lines.inputs, CreatedBy: in.By})
		if err != nil {
			return err
		}
		if err := s.receipts.Insert(ctx, r); err != nil {
			return err
		}
		if err := s.receipts.SetPaymentsReceipt(ctx, in.TenantID, &r.ID, domain.ReceiptReceived, lines.allocationIDs, lines.paymentIDs); err != nil {
			return err
		}
		if s.events == nil {
			return nil
		}
		return s.events.SaveEventCtx(ctx, domain.NewReceiptRecordedEvent(r, lines.scopes, in.By))
	})
}

// RemovePayments takes cancelled payments off their receipts: the receipt is kept, and removed when it is left
// with no payment, no file and is not verified (with a file it waits as to_complete). It joins the caller's transaction.
func (s *TaxReceiptService) RemovePayments(ctx context.Context, tenantID sharedDomain.ID, paymentIDs []sharedDomain.ID) error {
	if len(paymentIDs) == 0 {
		return nil
	}
	return s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		receiptIDs, err := s.receipts.RemovePaymentLines(ctx, tenantID, paymentIDs)
		if err != nil {
			return err
		}
		if err := s.receipts.SetPaymentsReceipt(ctx, tenantID, nil, domain.ReceiptMissing, nil, paymentIDs); err != nil {
			return err
		}
		sort.Slice(receiptIDs, func(i, j int) bool { return receiptIDs[i].String() < receiptIDs[j].String() })
		for _, rid := range receiptIDs {
			r, err := s.receipts.GetForUpdate(ctx, tenantID, rid)
			if err != nil {
				return err
			}
			if r == nil || len(r.Lines) > 0 || r.Status == domain.ReceiptStatusVerified {
				continue
			}
			if r.FileMissing() {
				if err := s.receipts.Delete(ctx, tenantID, rid); err != nil {
					return err
				}
				continue
			}
			// The file is kept: the receipt waits to be completed with its payments.
			r.Status, r.UpdatedAt = domain.ReceiptStatusToComplete, s.now().UTC()
			if err := s.receipts.Save(ctx, r); err != nil {
				return err
			}
		}
		return nil
	})
}
