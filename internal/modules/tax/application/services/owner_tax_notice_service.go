package services

import (
	"context"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// owner_tax_notice_service.go — the messages the owner gets about their property tax (property tax redesign P0.4d,
// R7, PC7), in the pattern of the payout notice:
//
//   - tax_payment_notice, when the agency pays from the owner's reserve (tax.payment.recorded, source payment_center):
//     the properties, instalments and amounts paid, and what remains to pay;
//   - tax_receipt_notice, when a DGI receipt is verified (tax.receipt.verified): the receipt, with its PDF attached to
//     the email, and a link to the Tax Center by SMS and WhatsApp (no media message: the WhatsApp port has none).
//
// Each message goes out on every channel the owner can be reached on (email, SMS, WhatsApp), from the agency's own
// template of that document type and variant (the platform's when the agency has none). A payment by the owner sends
// nothing. A message is sent ONCE per owner, subject and channel: the right to send is a row of tax.owner_tax_notices
// inserted before the send, so neither a redelivered event nor the event of another tax file of the same payment sends
// it again. A channel that fails is recorded and not retried, like the payout notice.

// OwnerTaxNoticeContact is how to reach an owner.
type OwnerTaxNoticeContact struct {
	OwnerID sharedDomain.ID
	// AddressedAs is the owner's name with their salutation, in the agency's language; a company's representative.
	AddressedAs string
	Email       string
	Phone       string
}

// OwnerTaxNoticeContacts reads an owner's contact details.
type OwnerTaxNoticeContacts interface {
	OwnerContact(ctx context.Context, tenantID, ownerID sharedDomain.ID, lang string) (OwnerTaxNoticeContact, error)
}

// OwnerTaxNoticeAgency reads the agency's name and language ("fr" or "en").
type OwnerTaxNoticeAgency interface {
	AgencyNameAndLanguage(ctx context.Context, tenantID sharedDomain.ID) (name, lang string, err error)
}

// OwnerTaxNoticeRenderer renders the agency's template of a document type (tax_payment_notice, tax_receipt_notice)
// for a variant (email, sms, whatsapp) in a language.
type OwnerTaxNoticeRenderer interface {
	RenderOwnerTaxNotice(ctx context.Context, tenantID sharedDomain.ID, docType, variant, lang string, data map[string]interface{}) (string, error)
}

// OwnerTaxAttachment is a file attached to an email.
type OwnerTaxAttachment struct {
	Filename    string
	ContentType string
	Content     []byte
}

// OwnerTaxNoticeMessage is a rendered message: the email's subject and body (HTML), or a text message in Body.
type OwnerTaxNoticeMessage struct {
	// Kind is tax_payment_notice or tax_receipt_notice (a WhatsApp template is named after it).
	Kind        string
	Subject     string
	Body        string
	Attachments []OwnerTaxAttachment
}

// OwnerTaxNoticeChannel sends a rendered message. Channel is email, sms or whatsapp; only email takes attachments.
type OwnerTaxNoticeChannel interface {
	Channel() string
	SendOwnerTaxNotice(ctx context.Context, tenantID sharedDomain.ID, to OwnerTaxNoticeContact, msg OwnerTaxNoticeMessage) error
}

// OwnerTaxReceiptFiles reads a stored receipt file, to attach it to the email.
type OwnerTaxReceiptFiles interface {
	ReadFile(ctx context.Context, fileID sharedDomain.ID) (OwnerTaxAttachment, error)
}

// ownerTaxNoticeReceipts reads a receipt (TaxReceiptRepository).
type ownerTaxNoticeReceipts interface {
	Get(ctx context.Context, tenantID, id sharedDomain.ID) (*domain.Receipt, error)
}

// TaxPaymentSent is what a sent Payment Center payment says for one owner: tax.payment.recorded.
type TaxPaymentSent struct {
	TenantID       sharedDomain.ID
	DisbursementID sharedDomain.ID
	OwnerID        sharedDomain.ID
	// Source is payment_center for a payment from the reserve; owner_direct (a payment by the owner) sends nothing.
	Source string
}

// TaxReceiptVerified is what tax.receipt.verified says.
type TaxReceiptVerified struct {
	TenantID  sharedDomain.ID
	ReceiptID sharedDomain.ID
	// OwnerIDs are the owners the receipt covers.
	OwnerIDs []sharedDomain.ID
}

// OwnerTaxNoticeService sends the owner's tax messages.
type OwnerTaxNoticeService struct {
	repo           interfaces.OwnerTaxNoticeRepository
	contacts       OwnerTaxNoticeContacts
	agency         OwnerTaxNoticeAgency
	renderer       OwnerTaxNoticeRenderer
	channels       []OwnerTaxNoticeChannel
	dossiers       ownerTaxDossiers                      // optional: what remains to pay
	receipts       ownerTaxNoticeReceipts                // the receipt a receipt notice is about
	files          OwnerTaxReceiptFiles                  // optional: without it the email carries no attachment
	documents      interfaces.TaxDocumentRepository      // optional: requests for documents (P0.5b2)
	authorizations interfaces.TaxAuthorizationRepository // optional: approval requests (P0.5b2)
	reportPDFs     OwnerTaxReportPDFs                    // optional: the report's PDF on its email (P0.5c)
	portal         string                                // the owner portal's Tax Center, linked from every message
	country        TenantCountryResolver                 // optional: the tax authority's short name comes from the agency's country pack
	logger         sharedDomain.Logger
	now            func() time.Time
}

// NewOwnerTaxNoticeService wires the service. dossiers, files and logger may be nil; portalURL is the owner portal's
// Tax Center (empty: no link).
func NewOwnerTaxNoticeService(repo interfaces.OwnerTaxNoticeRepository, contacts OwnerTaxNoticeContacts, agency OwnerTaxNoticeAgency,
	renderer OwnerTaxNoticeRenderer, receipts ownerTaxNoticeReceipts, portalURL string, logger sharedDomain.Logger, channels ...OwnerTaxNoticeChannel) *OwnerTaxNoticeService {
	return &OwnerTaxNoticeService{repo: repo, contacts: contacts, agency: agency, renderer: renderer, receipts: receipts,
		portal: portalURL, logger: logger, channels: channels, now: time.Now}
}

// WithDossiers adds the tax files, to tell the owner what remains to pay.
func (s *OwnerTaxNoticeService) WithDossiers(d ownerTaxDossiers) *OwnerTaxNoticeService {
	s.dossiers = d
	return s
}

// WithCountry adds the agency's country, so the messages name the country's tax authority (from its pack, never from code).
func (s *OwnerTaxNoticeService) WithCountry(c TenantCountryResolver) *OwnerTaxNoticeService {
	s.country = c
	return s
}

// authorityName is the short name of the country's tax authority in the language ("DGI"), empty when the pack names none.
func (s *OwnerTaxNoticeService) authorityName(ctx context.Context, tenantID sharedDomain.ID, lang string) string {
	if s.country == nil {
		return ""
	}
	auth, ok := domain.GetCountryTaxAuthority(s.country(ctx, tenantID))
	if !ok {
		return ""
	}
	if name := strings.TrimSpace(auth.ShortName[lang]); name != "" {
		return name
	}
	return strings.TrimSpace(auth.ShortName["en"])
}

// WithReceiptFiles adds the files module, to attach the receipt to the email.
func (s *OwnerTaxNoticeService) WithReceiptFiles(f OwnerTaxReceiptFiles) *OwnerTaxNoticeService {
	s.files = f
	return s
}

// NotifyPayment tells an owner the agency paid their tax from the reserve. Only Payment Center payments are told: a
// payment by the owner sends nothing. One message per owner and disbursement, whatever the number of tax files the
// payment covered (one event per file): the message lists every instalment sent for the owner in that payment.
func (s *OwnerTaxNoticeService) NotifyPayment(ctx context.Context, p TaxPaymentSent) error {
	if p.Source != "payment_center" || p.DisbursementID.IsEmpty() || p.OwnerID.IsEmpty() {
		return nil
	}
	allocations, err := s.repo.DisbursementAllocations(ctx, p.TenantID, p.DisbursementID, p.OwnerID)
	if err != nil {
		return fmt.Errorf("tax payment notice: allocations: %w", err)
	}
	if len(allocations) == 0 {
		return nil
	}
	agencyName, lang, contact, err := s.audience(ctx, p.TenantID, p.OwnerID)
	if err != nil {
		return err
	}
	data := s.paymentData(ctx, p.TenantID, agencyName, lang, contact, allocations)
	return s.deliver(ctx, p.TenantID, interfaces.OwnerTaxNoticePayment, p.OwnerID, p.DisbursementID, lang, contact, data, nil)
}

// NotifyReceipt tells each owner a verified receipt covers that the receipt is in. Owners are told once per receipt;
// a receipt reopened and verified again is not told again.
func (s *OwnerTaxNoticeService) NotifyReceipt(ctx context.Context, v TaxReceiptVerified) error {
	if v.ReceiptID.IsEmpty() || len(v.OwnerIDs) == 0 {
		return nil
	}
	receipt, err := s.receipts.Get(ctx, v.TenantID, v.ReceiptID)
	if err != nil {
		return fmt.Errorf("tax receipt notice: receipt: %w", err)
	}
	if receipt == nil || receipt.Status != domain.ReceiptStatusVerified {
		return nil // removed or reopened since the event
	}
	var attachment *OwnerTaxAttachment
	for _, ownerID := range v.OwnerIDs {
		lines, err := s.repo.ReceiptLines(ctx, v.TenantID, v.ReceiptID, ownerID)
		if err != nil {
			return fmt.Errorf("tax receipt notice: lines: %w", err)
		}
		if len(lines) == 0 {
			continue
		}
		agencyName, lang, contact, err := s.audience(ctx, v.TenantID, ownerID)
		if err != nil {
			return err
		}
		if attachment == nil && receipt.FileID != nil && s.files != nil {
			if f, ferr := s.files.ReadFile(ctx, *receipt.FileID); ferr != nil {
				s.warn("tax receipt notice: receipt file not read, the email goes without it", v.TenantID, v.ReceiptID, "", ferr)
			} else {
				attachment = &f
			}
		}
		var attachments []OwnerTaxAttachment
		if attachment != nil {
			attachments = []OwnerTaxAttachment{*attachment}
		}
		data := s.receiptData(ctx, agencyName, lang, contact, receipt, lines, attachment != nil)
		if err := s.deliver(ctx, v.TenantID, interfaces.OwnerTaxNoticeReceipt, ownerID, v.ReceiptID, lang, contact, data, attachments); err != nil {
			return err
		}
	}
	return nil
}

// audience reads the agency's name and language and the owner's contact details.
func (s *OwnerTaxNoticeService) audience(ctx context.Context, tenantID, ownerID sharedDomain.ID) (agencyName, lang string, contact OwnerTaxNoticeContact, err error) {
	agencyName, lang, err = s.agency.AgencyNameAndLanguage(ctx, tenantID)
	if err != nil {
		return "", "", contact, fmt.Errorf("tax notice: agency: %w", err)
	}
	contact, err = s.contacts.OwnerContact(ctx, tenantID, ownerID, lang)
	if err != nil {
		return "", "", contact, fmt.Errorf("tax notice: owner %s: %w", ownerID, err)
	}
	return agencyName, lang, contact, nil
}

// deliver sends one message on every channel the owner can be reached on, once per channel.
func (s *OwnerTaxNoticeService) deliver(ctx context.Context, tenantID sharedDomain.ID, kind string, ownerID, subjectID sharedDomain.ID, lang string,
	contact OwnerTaxNoticeContact, data map[string]interface{}, attachments []OwnerTaxAttachment) error {
	for _, ch := range s.channels {
		name := ch.Channel()
		to := contact.Email
		if name != "email" {
			to = contact.Phone
		}
		if strings.TrimSpace(to) == "" {
			continue
		}
		rendered, err := s.renderer.RenderOwnerTaxNotice(ctx, tenantID, kind, name, lang, data)
		if err != nil {
			s.warn("tax notice not rendered", tenantID, subjectID, name, err)
			continue
		}
		msg := OwnerTaxNoticeMessage{Kind: kind, Subject: rendered, Body: rendered}
		text := ""
		if name == "email" {
			msg.Subject = noticeEmailTitle(rendered)
			msg.Attachments = attachments
			text = msg.Subject
		} else {
			msg.Body = noticePlainText(rendered)
			text = msg.Body
		}
		rec := interfaces.OwnerTaxNoticeRecord{TenantID: tenantID, Kind: kind, OwnerID: ownerID, SubjectID: subjectID, Channel: name, SentTo: to}
		claimed, err := s.repo.Claim(ctx, rec)
		if err != nil {
			s.warn("tax notice not recorded", tenantID, subjectID, name, err)
			continue
		}
		if !claimed {
			continue // sent (or being sent) already
		}
		sendErr := ch.SendOwnerTaxNotice(ctx, tenantID, contact, msg)
		if sendErr != nil {
			s.warn("tax notice not sent", tenantID, subjectID, name, sendErr)
		}
		rec.Text, rec.Failed = text, sendErr != nil
		if sendErr != nil {
			rec.Error = sendErr.Error()
		}
		if err := s.repo.Finish(ctx, rec); err != nil {
			s.warn("tax notice not finished", tenantID, subjectID, name, err)
		}
	}
	return nil
}

// paymentData is what the tax_payment_notice templates fill in.
func (s *OwnerTaxNoticeService) paymentData(ctx context.Context, tenantID sharedDomain.ID, agencyName, lang string, c OwnerTaxNoticeContact,
	allocations []interfaces.OwnerTaxNoticeAllocation) map[string]interface{} {
	currency := allocations[0].Currency
	var total, fromReserve, advance int64
	paidAt := allocations[0].PaidAt
	lines := make([]map[string]interface{}, 0, len(allocations))
	type fileKey = sharedDomain.ID
	var files []map[string]interface{}
	seen := map[fileKey]bool{}
	var remainingTotal int64
	remainingKnown := s.dossiers != nil
	for _, a := range allocations {
		total += a.Amount
		fromReserve += a.FromReserve
		advance += a.Advance
		if a.PaidAt.After(paidAt) {
			paidAt = a.PaidAt
		}
		lines = append(lines, map[string]interface{}{
			"property": a.PropertyLabel, "year": strconv.Itoa(a.FiscalYear), "instalment": instalmentLabel(a.InstalmentNumber, a.InstalmentCount),
			"amount": noticeMoney(a.Amount, a.Currency),
		})
		if seen[a.DossierID] {
			continue
		}
		seen[a.DossierID] = true
		if s.dossiers == nil {
			continue
		}
		d, err := s.dossiers.GetDossier(ctx, tenantID, a.DossierID)
		if err != nil || d == nil {
			remainingKnown = false
			continue
		}
		remaining := d.Totals.Outstanding.Amount
		remainingTotal += remaining
		files = append(files, map[string]interface{}{
			"property": a.PropertyLabel, "year": strconv.Itoa(a.FiscalYear), "remaining": noticeMoney(remaining, a.Currency), "hasRemaining": remaining > 0,
		})
	}
	if paidAt.IsZero() {
		paidAt = s.now()
	}
	advanceText := ""
	if advance > 0 {
		advanceText = noticeMoney(advance, currency)
	}
	if !remainingKnown {
		files = []map[string]interface{}{}
	}
	return map[string]interface{}{
		"agency":    map[string]interface{}{"name": agencyName},
		"authority": map[string]interface{}{"name": s.authorityName(ctx, tenantID, lang)},
		"owner":     map[string]interface{}{"addressedAs": c.AddressedAs},
		"payment": map[string]interface{}{
			"paidOn":         noticeDate(paidAt, lang),
			"total":          noticeMoney(total, currency),
			"fromReserve":    noticeMoney(fromReserve, currency),
			"advance":        advanceText,
			"lines":          lines,
			"files":          files,
			"remaining":      noticeMoney(remainingTotal, currency),
			"remainingKnown": remainingKnown,
			"hasRemaining":   remainingKnown && remainingTotal > 0,
		},
		"links": map[string]interface{}{"taxCenter": s.portal},
	}
}

// receiptData is what the tax_receipt_notice templates fill in: the receipt and the owner's own lines of it.
func (s *OwnerTaxNoticeService) receiptData(ctx context.Context, agencyName, lang string, c OwnerTaxNoticeContact, r *domain.Receipt,
	lines []interfaces.OwnerTaxNoticeReceiptLine, attached bool) map[string]interface{} {
	var total int64
	out := make([]map[string]interface{}, 0, len(lines))
	for _, l := range lines {
		total += l.Amount
		out = append(out, map[string]interface{}{
			"property": l.PropertyLabel, "year": strconv.Itoa(l.FiscalYear), "instalment": instalmentLabel(l.InstalmentNumber, l.InstalmentCount),
			"article": l.ArticleNumber, "amount": noticeMoney(l.Amount, r.Currency),
		})
	}
	date := ""
	if r.Date != nil {
		date = noticeDate(*r.Date, lang)
	}
	return map[string]interface{}{
		"agency":    map[string]interface{}{"name": agencyName},
		"authority": map[string]interface{}{"name": s.authorityName(ctx, r.TenantID, lang)},
		"owner":     map[string]interface{}{"addressedAs": c.AddressedAs},
		"receipt": map[string]interface{}{
			"number": r.Number, "date": date, "hasDate": date != "", "amount": noticeMoney(total, r.Currency), "lines": out, "attached": attached,
		},
		"links": map[string]interface{}{"taxCenter": s.portal},
	}
}

func (s *OwnerTaxNoticeService) warn(msg string, tenantID, subjectID sharedDomain.ID, channel string, err error) {
	if s.logger == nil {
		return
	}
	s.logger.Warn(msg,
		sharedDomain.Field{Key: "subject_id", Value: subjectID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
		sharedDomain.Field{Key: "channel", Value: channel},
		sharedDomain.Field{Key: "error", Value: err.Error()})
}

// instalmentLabel is "2/4", or empty when the payment names no instalment.
func instalmentLabel(number, count int) string {
	if number <= 0 || count <= 0 {
		return ""
	}
	return fmt.Sprintf("%d/%d", number, count)
}

var noticeTitleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
var noticeTagRe = regexp.MustCompile(`(?s)<[^>]*>`)

// noticeEmailTitle is the email's subject: the rendered template's <title>.
func noticeEmailTitle(rendered string) string {
	if m := noticeTitleRe.FindStringSubmatch(rendered); m != nil {
		return strings.TrimSpace(html.UnescapeString(m[1]))
	}
	return ""
}

// noticePlainText turns a rendered SMS or WhatsApp template into plain text: the renderer escapes values for HTML, a
// text message must not.
func noticePlainText(rendered string) string {
	text := html.UnescapeString(noticeTagRe.ReplaceAllString(rendered, ""))
	return strings.Join(strings.Fields(text), " ")
}

// noticeMoney prints minor units the way the agency's owners read amounts ("2 200 000 F CFA"), with the currency's
// own number of decimals (XOF and XAF have none).
func noticeMoney(minor int64, currency string) string {
	cur := strings.ToUpper(currency)
	digits := sharedDomain.Money{Amount: minor, Currency: cur}.FormatAmount()
	whole, frac := digits, ""
	if i := strings.IndexByte(digits, '.'); i >= 0 {
		whole, frac = digits[:i], ","+digits[i+1:]
	}
	neg := strings.HasPrefix(whole, "-")
	whole = strings.TrimPrefix(whole, "-")
	var b strings.Builder
	if neg {
		b.WriteString("-")
	}
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteRune(' ')
		}
		b.WriteRune(r)
	}
	b.WriteString(frac)
	switch cur {
	case "XOF", "XAF", "":
		b.WriteString(" F CFA")
	default:
		b.WriteString(" " + cur)
	}
	return b.String()
}

var noticeMonthsFR = []string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}

// noticeDate prints a day in the agency's language, in UTC.
func noticeDate(t time.Time, lang string) string {
	t = t.UTC()
	if lang == "en" {
		return t.Format("2 January 2006")
	}
	return fmt.Sprintf("%d %s %d", t.Day(), noticeMonthsFR[t.Month()-1], t.Year())
}
