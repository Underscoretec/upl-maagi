package services

import (
	"context"
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// PayoutNoticeService tells an owner their payout was paid (disbursement.paid),
// by email, SMS and WhatsApp: every channel the owner has an address for. The
// words come from the agency's payout_notice template (the platform's when the
// agency has not made its own), one variant per channel. Each message sent, or
// that failed, is recorded (financial.payout_notices).
//
// A channel that fails is recorded and not retried, so a redelivered event never
// sends the other channels twice: Notify only returns an error before anything
// is sent (the owner or the agency could not be read).
type PayoutNoticeService struct {
	contacts PayoutNoticeContacts
	agency   PayoutNoticeAgency
	renderer PayoutNoticeRenderer
	funding  DisbursementFundingReader // optional: the advance paid with the payout
	channels []PayoutNoticeChannel
	log      PayoutNoticeLog
	logger   sharedDomain.Logger
}

// PayoutNoticeContact is how to reach an owner.
type PayoutNoticeContact struct {
	OwnerID sharedDomain.ID
	// AddressedAs is the owner's name with their salutation, in the agency's
	// language ("Mme Christelle Flora Adjo"); a company's representative.
	AddressedAs string
	Email       string
	Phone       string
}

// PayoutNoticeContacts reads an owner's contact details.
type PayoutNoticeContacts interface {
	OwnerContact(ctx context.Context, tenantID, ownerID sharedDomain.ID, lang string) (PayoutNoticeContact, error)
}

// PayoutNoticeAgency reads the agency's name and language ("fr" or "en").
type PayoutNoticeAgency interface {
	AgencyNameAndLanguage(ctx context.Context, tenantID sharedDomain.ID) (name, lang string, err error)
}

// PayoutNoticeRenderer renders the agency's payout_notice template for a channel
// (the template variant: email, sms or whatsapp).
type PayoutNoticeRenderer interface {
	RenderPayoutNotice(ctx context.Context, tenantID sharedDomain.ID, variant, lang string, data map[string]interface{}) (string, error)
}

// PayoutNoticeChannel sends a rendered notice. Channel is email, sms or whatsapp.
type PayoutNoticeChannel interface {
	Channel() string
	SendPayoutNotice(ctx context.Context, tenantID sharedDomain.ID, to PayoutNoticeContact, subject, body string) error
}

// PayoutNoticeRecord is one notice sent (or failed) on one channel.
type PayoutNoticeRecord struct {
	TenantID       sharedDomain.ID
	OwnerID        sharedDomain.ID
	DisbursementID sharedDomain.ID
	Channel        string
	SentTo         string
	Text           string // the email's subject, or the text message
	Failed         bool
	Error          string
}

// PayoutNoticeLog records the notices sent.
type PayoutNoticeLog interface {
	RecordPayoutNotice(ctx context.Context, rec PayoutNoticeRecord) error
}

// PaidDisbursement is what disbursement.paid carries.
type PaidDisbursement struct {
	TenantID       sharedDomain.ID
	DisbursementID sharedDomain.ID
	ActorID        sharedDomain.ID
	PayeeType      string
	PayeeID        sharedDomain.ID
	Amount         int64
	Currency       string
	Method         string
	Reference      string
	PaidAt         time.Time
}

// NewPayoutNoticeService wires the service.
func NewPayoutNoticeService(contacts PayoutNoticeContacts, agency PayoutNoticeAgency, renderer PayoutNoticeRenderer,
	log PayoutNoticeLog, logger sharedDomain.Logger, channels ...PayoutNoticeChannel) *PayoutNoticeService {
	return &PayoutNoticeService{contacts: contacts, agency: agency, renderer: renderer, log: log, logger: logger, channels: channels}
}

// WithFundingReader adds the agency advance paid with a payout to the notice.
func (s *PayoutNoticeService) WithFundingReader(r DisbursementFundingReader) *PayoutNoticeService {
	s.funding = r
	return s
}

// Notify sends the payout notice to an owner on every channel they can be reached on.
func (s *PayoutNoticeService) Notify(ctx context.Context, p PaidDisbursement) error {
	if p.PayeeType != "owner" {
		return nil // only owners are told, for now
	}
	agencyName, lang, err := s.agency.AgencyNameAndLanguage(ctx, p.TenantID)
	if err != nil {
		return fmt.Errorf("payout notice: agency: %w", err)
	}
	contact, err := s.contacts.OwnerContact(ctx, p.TenantID, p.PayeeID, lang)
	if err != nil {
		return fmt.Errorf("payout notice: owner %s: %w", p.PayeeID, err)
	}
	data := s.data(ctx, p, contact, agencyName, lang)

	for _, ch := range s.channels {
		to := contact.Email
		if ch.Channel() != "email" {
			to = contact.Phone
		}
		if strings.TrimSpace(to) == "" {
			continue
		}
		rendered, err := s.renderer.RenderPayoutNotice(ctx, p.TenantID, ch.Channel(), lang, data)
		if err != nil {
			s.warn("payout notice not rendered", p, ch.Channel(), err)
			continue
		}
		subject, body := rendered, rendered
		if ch.Channel() == "email" {
			subject = emailTitle(rendered)
		} else {
			body = plainText(rendered)
		}
		sendErr := ch.SendPayoutNotice(ctx, p.TenantID, contact, subject, body)
		if sendErr != nil {
			s.warn("payout notice not sent", p, ch.Channel(), sendErr)
		}
		text := body
		if ch.Channel() == "email" {
			text = subject
		}
		if s.log != nil {
			rec := PayoutNoticeRecord{
				TenantID: p.TenantID, OwnerID: p.PayeeID, DisbursementID: p.DisbursementID,
				Channel: ch.Channel(), SentTo: to, Text: text, Failed: sendErr != nil,
			}
			if sendErr != nil {
				rec.Error = sendErr.Error()
			}
			if err := s.log.RecordPayoutNotice(ctx, rec); err != nil {
				s.warn("payout notice not recorded", p, ch.Channel(), err)
			}
		}
	}
	return nil
}

func (s *PayoutNoticeService) data(ctx context.Context, p PaidDisbursement, c PayoutNoticeContact, agencyName, lang string) map[string]interface{} {
	advance := ""
	if s.funding != nil {
		if f, err := s.funding.ForDisbursements(ctx, p.TenantID, []sharedDomain.ID{p.DisbursementID}); err == nil {
			if a := f[p.DisbursementID.String()].Advance; a > 0 {
				advance = formatNoticeMoney(a, p.Currency)
			}
		}
	}
	return map[string]interface{}{
		"agency": map[string]interface{}{"name": agencyName},
		"owner":  map[string]interface{}{"addressedAs": c.AddressedAs},
		"payout": map[string]interface{}{
			"amount":    formatNoticeMoney(p.Amount, p.Currency),
			"advance":   advance,
			"method":    payoutMethodLabel(p.Method, lang),
			"reference": p.Reference,
			"paidOn":    formatNoticeDate(p.PaidAt, lang),
		},
	}
}

func (s *PayoutNoticeService) warn(msg string, p PaidDisbursement, channel string, err error) {
	if s.logger == nil {
		return
	}
	s.logger.Warn(msg,
		sharedDomain.Field{Key: "disbursement_id", Value: p.DisbursementID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: p.TenantID.String()},
		sharedDomain.Field{Key: "channel", Value: channel},
		sharedDomain.Field{Key: "error", Value: err.Error()})
}

var titleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
var tagRe = regexp.MustCompile(`(?s)<[^>]*>`)

// emailTitle is the email's subject: the rendered template's <title>.
func emailTitle(rendered string) string {
	if m := titleRe.FindStringSubmatch(rendered); m != nil {
		return strings.TrimSpace(html.UnescapeString(m[1]))
	}
	return ""
}

// plainText turns a rendered SMS or WhatsApp template into plain text: the
// renderer escapes values for HTML, a text message must not.
func plainText(rendered string) string {
	text := html.UnescapeString(tagRe.ReplaceAllString(rendered, ""))
	return strings.Join(strings.Fields(text), " ")
}

// formatNoticeMoney prints minor units the way the agency's owners read amounts
// ("2 200 000 F CFA"). XOF and XAF have no minor unit.
func formatNoticeMoney(minor int64, currency string) string {
	whole, cents := minor, int64(0)
	switch strings.ToUpper(currency) {
	case "XOF", "XAF", "":
	default:
		whole, cents = minor/100, minor%100
	}
	digits := fmt.Sprintf("%d", abs64(whole))
	var b strings.Builder
	if whole < 0 {
		b.WriteString("-")
	}
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteRune(' ')
		}
		b.WriteRune(r)
	}
	if cents != 0 {
		fmt.Fprintf(&b, ",%02d", abs64(cents))
	}
	switch strings.ToUpper(currency) {
	case "XOF", "XAF", "":
		b.WriteString(" F CFA")
	default:
		b.WriteString(" " + strings.ToUpper(currency))
	}
	return b.String()
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

var noticeMonthsFR = []string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}

func formatNoticeDate(t time.Time, lang string) string {
	if t.IsZero() {
		t = time.Now().UTC()
	}
	if lang == "en" {
		return t.Format("2 January 2006")
	}
	return fmt.Sprintf("%d %s %d", t.Day(), noticeMonthsFR[t.Month()-1], t.Year())
}

func payoutMethodLabel(method, lang string) string {
	labels := map[string][2]string{
		"bank_transfer": {"bank transfer", "virement bancaire"},
		"mobile_money":  {"mobile money", "mobile money"},
		"cash":          {"cash", "espèces"},
		"check":         {"cheque", "chèque"},
		"wire_swift":    {"international transfer", "virement international"},
	}
	l, ok := labels[method]
	if !ok {
		l = [2]string{"payment", "paiement"}
	}
	if lang == "en" {
		return l[0]
	}
	return l[1]
}
