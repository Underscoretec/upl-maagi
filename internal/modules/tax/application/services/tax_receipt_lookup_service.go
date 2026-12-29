package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_receipt_lookup_service.go — property tax redesign P0.4d, section 8: a DGI receipt is read from the authority's
// website through the QR link printed on it, where the country pack has the receipt_lookup capability (and the
// platform and the agency have not switched it off).
//
// Recording a receipt from its file reads the QR code at once (local and fast); a link found is kept and, when the
// lookup is on, the receipt is stored "reading" and a background job fetches the official PDF, reads its text and
// fills the receipt in: header, payer, and one line per row matched to a payment without a receipt (by the notice's
// article number and the amount). Everything matched, and the taxpayer's NCC and the post agreeing, makes the
// receipt verified by the DGI; anything else leaves it received (or to_complete when no row matched) with what
// did not match listed in lookup_error. Nothing is guessed, and nothing but the link is ever sent to the DGI.

// MaxReceiptFileBytes bounds a receipt file read for its QR code.
const MaxReceiptFileBytes = 25 << 20

// ReceiptLookupService reads receipts from the DGI. It implements ReceiptReader (the queue side, used when a
// receipt is recorded) and ReceiptLinkReader (the QR code of the uploaded file).
type ReceiptLookupService struct {
	receipts   interfaces.TaxReceiptRepository
	profiles   StatementProfiles
	tx         persistence.TxManager
	events     EventSaver // nil: no event
	lookups    domain.ReceiptLookups
	country    TenantCountryResolver
	currencyOf func(countryCode string) (string, bool)
	fetcher    interfaces.ReceiptDocumentFetcher
	documents  interfaces.ReceiptDocuments
	files      interfaces.ReceiptFileStore
	settings   interfaces.ReceiptLookupSettings
	queue      interfaces.ReceiptLookupQueue
	notifier   interfaces.ReceiptNotifier // nil: no live update
	logger     *slog.Logger
	now        func() time.Time
}

// NewReceiptLookupService builds the service. events, notifier and logger may be nil.
func NewReceiptLookupService(
	receipts interfaces.TaxReceiptRepository, profiles StatementProfiles, tx persistence.TxManager, events EventSaver,
	lookups domain.ReceiptLookups, country TenantCountryResolver,
	fetcher interfaces.ReceiptDocumentFetcher, documents interfaces.ReceiptDocuments, files interfaces.ReceiptFileStore,
	settings interfaces.ReceiptLookupSettings, queue interfaces.ReceiptLookupQueue,
) *ReceiptLookupService {
	return &ReceiptLookupService{receipts: receipts, profiles: profiles, tx: tx, events: events, lookups: lookups, country: country,
		currencyOf: domain.CountryCurrency, fetcher: fetcher, documents: documents, files: files, settings: settings, queue: queue, now: time.Now}
}

// WithNotifier sets the live update sent when a lookup ends.
func (s *ReceiptLookupService) WithNotifier(n interfaces.ReceiptNotifier) *ReceiptLookupService {
	s.notifier = n
	return s
}

// WithLogger sets the logger. Links are logged masked.
func (s *ReceiptLookupService) WithLogger(l *slog.Logger) *ReceiptLookupService {
	s.logger = l
	return s
}

// WithCurrencies replaces where country currencies come from (tests).
func (s *ReceiptLookupService) WithCurrencies(fn func(countryCode string) (string, bool)) *ReceiptLookupService {
	s.currencyOf = fn
	return s
}

var (
	_ ReceiptReader     = (*ReceiptLookupService)(nil)
	_ ReceiptLinkReader = (*ReceiptLookupService)(nil)
)

// MaskReceiptLink hides the token of a QR link for logs: the token (id1) is what gives access to the receipt.
func MaskReceiptLink(link string) string {
	i := strings.Index(link, "/id1/")
	if i < 0 {
		return "(link)"
	}
	rest := link[i+len("/id1/"):]
	j := strings.Index(rest, "/")
	if j < 0 {
		return link[:i] + "/id1/***"
	}
	return link[:i] + "/id1/***" + rest[j:]
}

func (s *ReceiptLookupService) log(msg string, args ...any) {
	if s.logger != nil {
		s.logger.Info(msg, args...)
	}
}

// LinkFromFile reads the QR link of a stored receipt file for the country. A file that cannot be read, or holds no
// link of the country's authority, has no link: that is not an error (the agency types the receipt).
func (s *ReceiptLookupService) LinkFromFile(ctx context.Context, tenantID sharedDomain.ID, country string, fileID sharedDomain.ID) (domain.ReceiptLink, bool, error) {
	lookup, ok := s.lookups(country)
	if !ok || s.files == nil || s.documents == nil {
		return domain.ReceiptLink{}, false, nil
	}
	data, err := s.files.Read(ctx, tenantID, fileID)
	if err != nil || len(data) == 0 {
		return domain.ReceiptLink{}, false, nil
	}
	candidates, err := s.documents.QRCandidates(data)
	if err != nil {
		return domain.ReceiptLink{}, false, nil
	}
	for _, c := range candidates {
		if link, ok := lookup.ParseLink(c); ok {
			return link, true, nil
		}
	}
	return domain.ReceiptLink{}, false, nil
}

// Queue queues the background reading of a receipt when the lookup is on for the agency. It joins the caller's
// transaction, so the job exists only if the receipt does.
func (s *ReceiptLookupService) Queue(ctx context.Context, tenantID, receiptID sharedDomain.ID, link string) (bool, error) {
	if s.queue == nil || s.settings == nil || !s.settings.Enabled(ctx, tenantID) {
		return false, nil
	}
	country := s.country(ctx, tenantID)
	lookup, ok := s.lookups(country)
	if !ok {
		return false, nil
	}
	if _, ok := lookup.ParseLink(link); !ok {
		return false, nil
	}
	if err := s.queue.EnqueueLookup(ctx, tenantID, receiptID); err != nil {
		return false, err
	}
	return true, nil
}

// Process runs one attempt of the lookup of a receipt that is reading. attempt counts from 1. A failure that may
// pass (the DGI's site down, a timeout) is returned for the job to try again later, until maxAttempts; any other
// failure, and the last attempt, ends the lookup: the receipt is to_complete with lookup_error saying why.
func (s *ReceiptLookupService) Process(ctx context.Context, tenantID, receiptID sharedDomain.ID, attempt, maxAttempts int) error {
	r, err := s.receipts.Get(ctx, tenantID, receiptID)
	if err != nil {
		return err
	}
	if r == nil || r.Status != domain.ReceiptStatusReading {
		return nil // edited, completed or removed meanwhile
	}
	country := s.country(ctx, tenantID)
	lookup, ok := s.lookups(country)
	if !ok {
		return s.giveUp(ctx, tenantID, receiptID, interfaces.LookupErrInvalidLink, attempt)
	}
	link, ok := lookup.ParseLink(r.DgiLink)
	if !ok {
		return s.giveUp(ctx, tenantID, receiptID, interfaces.LookupErrInvalidLink, attempt)
	}
	s.log("receipt lookup", "receipt_id", receiptID.String(), "link", MaskReceiptLink(link.Canonical), "attempt", attempt)

	pdf, err := s.fetcher.Fetch(ctx, lookup.OfficialDocumentURL(link), lookup.AllowedHost())
	if err != nil {
		var fe *interfaces.ReceiptFetchError
		code, retry := interfaces.LookupErrUnreachable, true
		if errors.As(err, &fe) {
			code, retry = fe.Code, fe.Retry
		}
		if retry && attempt < maxAttempts {
			if rerr := s.recordAttempt(ctx, tenantID, receiptID, code, attempt); rerr != nil {
				return rerr
			}
			return err
		}
		return s.giveUp(ctx, tenantID, receiptID, code, attempt)
	}

	text, err := s.documents.PDFText(pdf)
	if err != nil || strings.TrimSpace(text) == "" {
		return s.giveUp(ctx, tenantID, receiptID, interfaces.LookupErrUnreadable, attempt)
	}
	parsed, err := lookup.ParseReceipt(text)
	if err != nil {
		return s.giveUp(ctx, tenantID, receiptID, interfaces.LookupErrUnreadable, attempt)
	}
	if !strings.EqualFold(parsed.Number, link.Number) {
		return s.giveUp(ctx, tenantID, receiptID, interfaces.LookupErrNumberMismatch, attempt)
	}
	currency, ok := s.currencyOf(strings.ToUpper(strings.TrimSpace(country)))
	if !ok {
		return s.giveUp(ctx, tenantID, receiptID, interfaces.LookupErrUnreadable, attempt)
	}

	name := "receipt-" + safeFileToken(parsed.Number) + ".pdf"
	fileID, err := s.files.StorePDF(ctx, tenantID, r.CreatedBy, receiptID, name, pdf)
	if err != nil {
		if attempt < maxAttempts {
			if rerr := s.recordAttempt(ctx, tenantID, receiptID, interfaces.LookupErrFileNotStored, attempt); rerr != nil {
				return rerr
			}
			return err
		}
		return s.giveUp(ctx, tenantID, receiptID, interfaces.LookupErrFileNotStored, attempt)
	}

	status, dossiers, err := s.settle(ctx, tenantID, receiptID, parsed, currency, fileID, attempt)
	if err != nil {
		var fe *domain.FiscalError
		if errors.As(err, &fe) && fe.Code == domain.ErrCodeReceiptDuplicate {
			return s.giveUp(ctx, tenantID, receiptID, interfaces.LookupErrDuplicateNumber, attempt)
		}
		return err
	}
	if status != "" {
		s.notify(ctx, tenantID, receiptID, status, dossiers)
	}
	return nil
}

func safeFileToken(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "dgi"
	}
	return b.String()
}

func (s *ReceiptLookupService) notify(ctx context.Context, tenantID, receiptID sharedDomain.ID, status string, dossiers []sharedDomain.ID) {
	if s.notifier != nil {
		s.notifier.ReceiptChanged(ctx, tenantID, receiptID, status, dossiers)
	}
}

// recordAttempt keeps the progress of a lookup that will be tried again.
func (s *ReceiptLookupService) recordAttempt(ctx context.Context, tenantID, receiptID sharedDomain.ID, code string, attempt int) error {
	return s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		r, err := s.receipts.GetForUpdate(ctx, tenantID, receiptID)
		if err != nil || r == nil || r.Status != domain.ReceiptStatusReading {
			return err
		}
		at := s.now().UTC()
		r.LookupAttempts, r.LookupError, r.LookupAt, r.UpdatedAt = attempt, code, &at, at
		return s.receipts.Save(ctx, r)
	})
}

// giveUp ends the lookup of a receipt that was reading: it waits for the agency to complete it, with the reason.
func (s *ReceiptLookupService) giveUp(ctx context.Context, tenantID, receiptID sharedDomain.ID, code string, attempt int) error {
	var status string
	var dossiers []sharedDomain.ID
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		r, err := s.receipts.GetForUpdate(ctx, tenantID, receiptID)
		if err != nil || r == nil || r.Status != domain.ReceiptStatusReading {
			return err
		}
		at := s.now().UTC()
		r.Status, r.LookupAttempts, r.LookupError, r.LookupAt, r.UpdatedAt = domain.ReceiptStatusToComplete, attempt, code, &at, at
		if err := s.receipts.Save(ctx, r); err != nil {
			return err
		}
		status = r.Status
		return nil
	})
	if err != nil {
		return err
	}
	s.log("receipt lookup ended without a reading", "receipt_id", receiptID.String(), "reason", code)
	if status != "" {
		s.notify(ctx, tenantID, receiptID, status, dossiers)
	}
	return nil
}

// settle fills the receipt in from what the DGI's document says, in one transaction. It returns the receipt's new
// status (empty when the receipt was no longer reading) and the tax files it touched.
func (s *ReceiptLookupService) settle(ctx context.Context, tenantID, receiptID sharedDomain.ID, parsed domain.ParsedReceipt, currency string, fileID sharedDomain.ID, attempt int) (string, []sharedDomain.ID, error) {
	var status string
	var dossiers []sharedDomain.ID
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		r, err := s.receipts.GetForUpdate(ctx, tenantID, receiptID)
		if err != nil {
			return err
		}
		if r == nil || r.Status != domain.ReceiptStatusReading {
			return nil
		}
		post := domain.NormalizeAccountingPost(parsed.PostCode)
		articles := make([]string, 0, len(parsed.Rows))
		seen := map[string]bool{}
		for _, row := range parsed.Rows {
			if !seen[row.ArticleNumber] {
				seen[row.ArticleNumber] = true
				articles = append(articles, row.ArticleNumber)
			}
		}
		cands, err := s.receipts.LockUnprovenByArticle(ctx, tenantID, articles)
		if err != nil {
			return err
		}
		m := matchReceiptRows(parsed.Rows, cands, post, currency)
		profileID, nccIssues, nccOK, err := s.checkTaxpayer(ctx, tenantID, parsed.PayerID, m.profiles)
		if err != nil {
			return err
		}
		issues := append(m.issues, nccIssues...)
		if m.unknownProfil {
			issues = append(issues, "taxpayer_unknown")
			nccOK = false
		}

		in := domain.ReceiptInput{
			TenantID: tenantID, Number: parsed.Number, Date: &parsed.Date, AccountingPost: post, TaxpayerProfileID: profileID,
			PayerName: parsed.PayerName, PaymentMode: parsed.PaymentMode, PaymentReference: parsed.Reference,
			Amount: toMinor(parsed.Amount, currency), Currency: currency, FileID: &fileID, DgiLink: r.DgiLink, Notes: r.Notes,
			Lines: m.lines, CreatedBy: r.CreatedBy,
		}
		photo := r.FileID
		if err := r.SetContent(in); err != nil {
			return err
		}
		if photo != nil && !photo.IsZero() && *photo != fileID {
			r.PhotoFileID = photo
		}
		at := s.now().UTC()
		r.LookupAttempts, r.LookupAt = attempt, &at
		r.LookupError = strings.Join(issues, ",")
		verified := len(issues) == 0 && nccOK && len(m.lines) > 0 && len(m.lines) == len(parsed.Rows)
		if verified {
			if err := r.Verify(sharedDomain.ID{}, domain.ReceiptVerifiedByDGI, at); err != nil {
				return err
			}
		}
		if err := s.receipts.Save(ctx, r); err != nil {
			return err
		}
		if err := s.receipts.SetPaymentsReceipt(ctx, tenantID, &r.ID, domain.ReceiptReceived, m.allocationIDs, m.paymentIDs); err != nil {
			return err
		}
		scopes, err := s.receipts.LineScopes(ctx, tenantID, r.ID)
		if err != nil {
			return err
		}
		if verified {
			if err := s.receipts.SetReceiptPaymentsStatus(ctx, tenantID, r.ID, domain.ReceiptVerified); err != nil {
				return err
			}
		}
		if s.events != nil && len(r.Lines) > 0 {
			if err := s.events.SaveEventCtx(ctx, domain.NewReceiptRecordedEvent(r, scopes, r.CreatedBy)); err != nil {
				return err
			}
			if verified {
				if err := s.events.SaveEventCtx(ctx, domain.NewReceiptVerifiedEvent(r, scopes, r.CreatedBy)); err != nil {
					return err
				}
			}
		}
		status = r.Status
		seenDossier := map[sharedDomain.ID]bool{}
		for _, sc := range scopes {
			if !sc.DossierID.IsZero() && !seenDossier[sc.DossierID] {
				seenDossier[sc.DossierID] = true
				dossiers = append(dossiers, sc.DossierID)
			}
		}
		return nil
	})
	return status, dossiers, err
}

// toMinor converts an amount in major units as printed to the currency's minor units, by its exponent.
func toMinor(amount int64, currency string) int64 {
	for i := 0; i < sharedDomain.GetCurrencyExponent(currency); i++ {
		amount *= 10
	}
	return amount
}

// rowMatches is what the rows of the official receipt matched.
type rowMatches struct {
	lines         []domain.ReceiptLineInput
	allocationIDs []sharedDomain.ID
	paymentIDs    []sharedDomain.ID
	profiles      []sharedDomain.ID // the taxpayer profiles of the matched payments; unknown counts as a nil entry
	unknownProfil bool
	issues        []string
}

// matchReceiptRows matches each row to a payment no receipt proves yet: same article number, same amount, same
// currency, and at the receipt's post (a payment whose post is not known fits any). A row that matches nothing is
// listed, with the reason when a payment of that article exists but differs.
func matchReceiptRows(rows []domain.ParsedReceiptRow, cands []interfaces.ProvablePayment, post, currency string) rowMatches {
	var out rowMatches
	used := make([]bool, len(cands))
	profiles := map[sharedDomain.ID]bool{}
	for _, row := range rows {
		minor := toMinor(row.Amount, currency)
		pick := -1
		var otherPost, otherAmount, otherCurrency bool
		for i := range cands {
			c := cands[i]
			if used[i] || c.ArticleNumber != row.ArticleNumber || !c.Counted || c.ReceiptID != nil {
				continue
			}
			switch {
			case c.Currency != "" && c.Currency != currency:
				otherCurrency = true
			case c.AccountingPost != "" && post != "" && c.AccountingPost != post:
				otherPost = true
			case c.Amount != minor:
				otherAmount = true
			default:
				pick = i
			}
			if pick >= 0 {
				break
			}
		}
		if pick < 0 {
			reason := "row_unmatched"
			switch {
			case otherPost:
				reason = "post_mismatch"
			case otherAmount:
				reason = "amount_mismatch"
			case otherCurrency:
				reason = "currency_mismatch"
			}
			out.issues = append(out.issues, reason+":"+row.ArticleNumber)
			continue
		}
		used[pick] = true
		c := cands[pick]
		out.lines = append(out.lines, domain.ReceiptLineInput{AllocationID: c.AllocationID, PaymentID: c.PaymentID, ArticleNumber: row.ArticleNumber, Amount: minor})
		if c.AllocationID != nil {
			out.allocationIDs = append(out.allocationIDs, *c.AllocationID)
		} else if c.PaymentID != nil {
			out.paymentIDs = append(out.paymentIDs, *c.PaymentID)
		}
		if c.TaxpayerProfileID == nil || c.TaxpayerProfileID.IsZero() {
			out.unknownProfil = true
		} else if !profiles[*c.TaxpayerProfileID] {
			profiles[*c.TaxpayerProfileID] = true
			out.profiles = append(out.profiles, *c.TaxpayerProfileID)
		}
	}
	return out
}

// checkTaxpayer compares the NCC printed on the receipt with the taxpayer profiles of the payments matched
// (spaces, dots, dashes and case ignored, as the account statements do). It returns the profile when they all agree,
// whether the NCC is confirmed, and what disagrees. Without a payment matched there is nothing to confirm it against.
func (s *ReceiptLookupService) checkTaxpayer(ctx context.Context, tenantID sharedDomain.ID, ncc string, profileIDs []sharedDomain.ID) (*sharedDomain.ID, []string, bool, error) {
	typed := normalizeAccountNumber(ncc)
	if typed == "" {
		return nil, []string{"ncc_missing"}, false, nil
	}
	if len(profileIDs) == 0 {
		return nil, nil, false, nil
	}
	if s.profiles == nil {
		return nil, []string{"ncc_unchecked"}, false, nil
	}
	var first *sharedDomain.ID
	confirmed := true
	var issues []string
	for i := range profileIDs {
		p, err := s.profiles.GetByID(ctx, tenantID, profileIDs[i])
		if err != nil || p == nil {
			confirmed = false
			issues = append(issues, "taxpayer_unknown")
			continue
		}
		held := ""
		if len(p.AccountNumberEncrypted) > 0 {
			c := *p
			if err := s.profiles.DecryptAccountNumber(&c); err != nil {
				return nil, nil, false, fmt.Errorf("decrypt the taxpayer profile's account number: %w", err)
			}
			held = normalizeAccountNumber(c.AccountNumber)
		}
		switch {
		case held == "":
			confirmed = false
			issues = append(issues, "ncc_unchecked")
		case held != typed:
			confirmed = false
			issues = append(issues, "ncc_mismatch")
		default:
			if first == nil {
				id := profileIDs[i]
				first = &id
			}
		}
	}
	if len(issues) > 1 {
		issues = dedupe(issues)
	}
	return first, issues, confirmed, nil
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := in[:0]
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
