package services

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// withholding_proof_requests.go — the official request for missing renter withholding proof (property tax
// redesign §6.2 part 6, P1.1 WH-d). When the owner's instalment date passes without both documents, the
// renter gets one request — by email, and by WhatsApp or else SMS — with no reminders; the agency can also
// send it by hand. Every message is logged.

// WithholdingRequestContact is who the request goes to.
type WithholdingRequestContact struct {
	AddressedAs string
	Email       string
	Phone       string
	Language    string // fr | en
}

// WithholdingRequestContacts resolves a lease's renter.
type WithholdingRequestContacts interface {
	RenterContact(ctx context.Context, tenantID, leaseID sharedDomain.ID) (*WithholdingRequestContact, error)
}

// WithholdingRequestAgency gives the agency's name.
type WithholdingRequestAgency interface {
	AgencyName(ctx context.Context, tenantID sharedDomain.ID) (string, error)
}

// WithholdingRequestRenderer renders the agency's withholding_proof_request template of a variant
// (email, sms, whatsapp) in a language.
type WithholdingRequestRenderer interface {
	RenderWithholdingRequest(ctx context.Context, tenantID sharedDomain.ID, variant, lang string, data map[string]interface{}) (string, error)
}

// WithholdingRequestChannel sends one message.
type WithholdingRequestChannel interface {
	Channel() string // email | whatsapp | sms
	SendWithholdingRequest(ctx context.Context, tenantID sharedDomain.ID, to WithholdingRequestContact, subject, body string) error
}

type withholdingRequests struct {
	contacts WithholdingRequestContacts
	agency   WithholdingRequestAgency
	renderer WithholdingRequestRenderer
	channels []WithholdingRequestChannel
}

// WithRequests wires the official request. Channels are tried as email, then WhatsApp, then SMS; of the
// phone channels only the first that delivers is used. Unset, requests cannot be sent.
func (s *WithholdingProofService) WithRequests(contacts WithholdingRequestContacts, agency WithholdingRequestAgency, renderer WithholdingRequestRenderer, channels ...WithholdingRequestChannel) *WithholdingProofService {
	order := map[string]int{"email": 0, "whatsapp": 1, "sms": 2}
	sorted := append([]WithholdingRequestChannel(nil), channels...)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && order[sorted[j].Channel()] < order[sorted[j-1].Channel()]; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	s.requests = &withholdingRequests{contacts: contacts, agency: agency, renderer: renderer, channels: sorted}
	return s
}

var titleTag = regexp.MustCompile(`(?is)<title>(.*?)</title>`)
var htmlTag = regexp.MustCompile(`(?s)<[^>]*>`)

func requestPlainText(s string) string {
	s = htmlTag.ReplaceAllString(s, "")
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	blank := false
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" {
			if !blank && len(out) > 0 {
				out = append(out, "")
			}
			blank = true
			continue
		}
		blank = false
		out = append(out, l)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// SendRequest sends the official request for a proof request now (manual when by is set) and records it.
func (s *WithholdingProofService) SendRequest(ctx context.Context, tenantID, proofID sharedDomain.ID, by *sharedDomain.ID) (*WithholdingProofResponse, error) {
	if s.requests == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeWithholdingProofRequestNotSent, "official requests are not available")
	}
	rules := s.ruleSetFor(ctx, tenantID)
	p, err := s.repo.Get(ctx, tenantID, proofID)
	if err != nil {
		return nil, err
	}
	if p.Locked() || p.Status == domain.WithholdingProofReceived {
		return nil, domain.NewFiscalError(domain.ErrCodeWithholdingProofNothingToRequest, "every document is in")
	}
	contact, err := s.requests.contacts.RenterContact(ctx, tenantID, p.LeaseID)
	if err != nil {
		return nil, err
	}
	if contact == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeWithholdingProofRequestNotSent, "the lease has no renter")
	}
	lang := "fr"
	if strings.HasPrefix(strings.ToLower(contact.Language), "en") {
		lang = "en"
	}
	agencyName, _ := s.requests.agency.AgencyName(ctx, tenantID)
	rows, err := s.reader.ListWithheldRent(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	resp := s.toResponse(p, rules, rows, true)
	data := s.requestData(p, &resp, rules, lang, agencyName, contact)

	sent, phoneSent := 0, false
	for _, ch := range s.requests.channels {
		name := ch.Channel()
		to := contact.Email
		if name != "email" {
			if phoneSent {
				continue
			}
			to = contact.Phone
		}
		if strings.TrimSpace(to) == "" {
			continue
		}
		body, err := s.requests.renderer.RenderWithholdingRequest(ctx, tenantID, name, lang, data)
		rec := &domain.WithholdingProofRequest{TenantID: tenantID, ProofID: p.ID, Channel: name, SentTo: to, Manual: by != nil, SentBy: by}
		if err == nil {
			subject := ""
			if m := titleTag.FindStringSubmatch(body); len(m) == 2 {
				subject = strings.TrimSpace(m[1])
			}
			text := body
			if name != "email" {
				text = requestPlainText(body)
			}
			rec.Text = text
			err = ch.SendWithholdingRequest(ctx, tenantID, *contact, subject, text)
		}
		if err != nil {
			rec.Failed, rec.Error = true, err.Error()
		} else {
			sent++
			if name != "email" {
				phoneSent = true
			}
		}
		if rerr := s.repo.RecordRequest(ctx, rec); rerr != nil {
			return nil, rerr
		}
	}
	if sent == 0 {
		return nil, domain.NewFiscalError(domain.ErrCodeWithholdingProofRequestNotSent, "the request could not be delivered")
	}
	now := s.now().UTC()
	if p.RequestedAt == nil {
		p.RequestedAt = &now
	}
	p.RefreshStatus(requiredFor(rules, p))
	if err := s.repo.UpdateStatus(ctx, p); err != nil {
		return nil, err
	}
	return s.Get(ctx, tenantID, proofID)
}

// requestData is what the request templates fill in.
func (s *WithholdingProofService) requestData(p *domain.WithholdingProof, resp *WithholdingProofResponse, rules func(int) *domain.RuleSet,
	lang, agencyName string, contact *WithholdingRequestContact) map[string]interface{} {
	var rule *domain.RentWithholdingRule
	for _, y := range []int{p.PeriodFrom.Year(), p.DueDate.Year()} {
		if rs := rules(y); rs != nil && rs.RentWithholding != nil {
			rule = rs.RentWithholding
			break
		}
	}
	have := map[string]bool{}
	for _, d := range p.Documents {
		have[d.ProofCode] = true
	}
	var missing []string
	declarationForm := ""
	if rule != nil {
		declarationForm = rule.DeclarationForm
		for _, pr := range rule.Proofs {
			if !have[pr.Code] {
				label := pr.Labels[lang]
				if label == "" {
					label = pr.Labels["en"]
				}
				missing = append(missing, label)
			}
		}
	}
	months := make([]map[string]interface{}, 0, len(resp.Invoices))
	for _, inv := range resp.Invoices {
		months = append(months, map[string]interface{}{"period": monthLabel(inv.PeriodStart, lang), "amount": requestMoney(inv.Amount, p.Currency)})
	}
	return map[string]interface{}{
		"agency":   map[string]interface{}{"name": agencyName},
		"renter":   map[string]interface{}{"addressedAs": contact.AddressedAs},
		"owner":    map[string]interface{}{"name": resp.OwnerName},
		"property": map[string]interface{}{"name": resp.PropertyName},
		"request": map[string]interface{}{
			"dueDate":         p.DueDate.Format("02/01/2006"),
			"amount":          requestMoney(p.Amount, p.Currency),
			"months":          months,
			"missing":         missing,
			"declarationForm": declarationForm,
		},
		"language": lang,
	}
}

var monthsFR = []string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}

func monthLabel(isoDay, lang string) string {
	t, err := time.Parse("2006-01-02", isoDay)
	if err != nil {
		return isoDay
	}
	if lang == "fr" {
		return monthsFR[t.Month()-1] + " " + t.Format("2006")
	}
	return t.Format("January 2006")
}

// SendDueRequests sends the official request for every proof request of the tenant whose due date has
// passed with documents missing and that was not requested yet. It returns how many went out and how many
// could not be delivered.
func (s *WithholdingProofService) SendDueRequests(ctx context.Context, tenantID sharedDomain.ID, today time.Time) (sent, failed int, err error) {
	if s.requests == nil {
		return 0, 0, nil
	}
	rules := s.ruleSetFor(ctx, tenantID)
	if _, _, err := s.sync(ctx, tenantID, rules); err != nil {
		return 0, 0, err
	}
	before := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
	for offset := 0; ; offset += 500 {
		proofs, _, err := s.repo.List(ctx, tenantID, interfaces.WithholdingProofFilter{DueBefore: &before, Limit: 500, Offset: offset})
		if err != nil {
			return sent, failed, err
		}
		for _, p := range proofs {
			if !p.NeedsRequest(today) {
				continue
			}
			if _, err := s.SendRequest(ctx, tenantID, p.ID, nil); err != nil {
				failed++
				continue
			}
			sent++
		}
		if len(proofs) < 500 {
			return sent, failed, nil
		}
	}
}

// RequestHistory returns the messages of a proof request's official requests.
func (s *WithholdingProofService) RequestHistory(ctx context.Context, tenantID, proofID sharedDomain.ID) ([]domain.WithholdingProofRequest, error) {
	return s.repo.ListRequests(ctx, tenantID, proofID)
}

// requestMoney writes an amount for a message: thousands grouped with spaces, the currency's own number of
// decimals (none for the CFA franc), "F CFA" for the CFA francs, else the currency code.
func requestMoney(minor int64, currency string) string {
	exp := sharedDomain.GetCurrencyExponent(currency)
	div := int64(1)
	for i := 0; i < exp; i++ {
		div *= 10
	}
	neg := minor < 0
	if neg {
		minor = -minor
	}
	whole, frac := minor/div, minor%div
	digits := strconv.FormatInt(whole, 10)
	var b strings.Builder
	if neg {
		b.WriteString("-")
	}
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteRune(' ')
		}
		b.WriteRune(r)
	}
	if exp > 0 && frac != 0 {
		b.WriteString("," + fmt.Sprintf("%0*d", exp, frac))
	}
	switch strings.ToUpper(currency) {
	case "XOF", "XAF":
		b.WriteString(" F CFA")
	default:
		b.WriteString(" " + strings.ToUpper(currency))
	}
	return b.String()
}
