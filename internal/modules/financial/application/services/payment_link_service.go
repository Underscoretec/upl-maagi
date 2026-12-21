package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// payment_link_service.go — issuing and resolving links that let a renter pay a
// lease balance without signing in. See
// docs/proposals/architecture/mobile-money/mobile-money-out-of-band-payment-links.md.

// LeaseRenterContact is what a link needs about a lease's renter.
type LeaseRenterContact struct {
	LeaseID       sharedDomain.ID
	RenterID      sharedDomain.ID // renter profile id
	FirstName     string
	LastName      string
	Salutation    string // the renter's title code; a company's is its contact person's
	CompanyName   string // set for a company renter
	ContactPerson string // a company renter's contact person
	Email         string
	Phone         string
	Language      string // "fr" | "en"
	PropertyLabel string // property title and unit, for the message and the page
	PropertyID    *sharedDomain.ID
	Currency      string // the lease's currency (e.g. XOF)
}

// AddressedAs is who a message to the renter greets: "Mme Awa Koné", a
// company's contact person ("M. Jean Kouassi"), else the company's name.
// titles is the agency's choice: false greets without a title.
func (c LeaseRenterContact) AddressedAs(lang string, titles bool) string {
	salutation := c.Salutation
	if !titles {
		salutation = ""
	}
	if c.CompanyName != "" {
		if c.ContactPerson != "" {
			return sharedDomain.PartyDisplayName(c.ContactPerson, salutation, "", lang, false)
		}
		return c.CompanyName
	}
	return sharedDomain.PartyDisplayName(strings.TrimSpace(c.FirstName+" "+c.LastName), salutation, "", lang, false)
}

// LeaseRenterContactReader resolves a lease's renter (RLS-scoped).
type LeaseRenterContactReader interface {
	LeaseRenterContact(ctx context.Context, tenantID, leaseID sharedDomain.ID) (*LeaseRenterContact, error)
}

// PaymentLinkMessage is one link to deliver.
type PaymentLinkMessage struct {
	TenantID   sharedDomain.ID
	AgencyName string
	Contact    LeaseRenterContact
	URL        string
	ExpiresAt  time.Time
	// Notice is set when the link goes out with a rent notice; the message
	// then announces the notice (number, period, amount, due date).
	Notice *RentNoticeLinkInfo
}

// RentNoticeLinkInfo is the rent notice a link is sent with.
type RentNoticeLinkInfo struct {
	StatementID     sharedDomain.ID
	StatementNumber string
	PeriodStart     *time.Time
	AmountDue       int64 // minor units
	Currency        string
	DueDate         time.Time
	GraceDays       int
}

// PaymentLinkPolicy is the agency's payment link setup.
type PaymentLinkPolicy struct {
	// AutoSendWithNotice sends a link with every rent notice (default on).
	AutoSendWithNotice bool
	// Channel is the preferred delivery channel: whatsapp (default), sms or
	// email. When the renter cannot be reached on it, the others are tried.
	Channel string
	// ManualValidity is how long a link sent by hand stays valid (default 72h).
	ManualValidity time.Duration
}

// DefaultPaymentLinkPolicy is the policy of an agency that changed nothing.
func DefaultPaymentLinkPolicy() PaymentLinkPolicy {
	return PaymentLinkPolicy{AutoSendWithNotice: true, Channel: "whatsapp", ManualValidity: domain.DefaultPaymentLinkTTL}
}

// PaymentLinkPolicyReader resolves an agency's policy (config knobs
// payments.links.*).
type PaymentLinkPolicyReader interface {
	PaymentLinkPolicy(ctx context.Context, tenantID sharedDomain.ID) PaymentLinkPolicy
}

// PaymentLinkNotifier delivers a link over one channel (email today; SMS and
// WhatsApp plug in behind the same port).
type PaymentLinkNotifier interface {
	Channel() string
	Send(ctx context.Context, msg PaymentLinkMessage) error
}

// PaymentLinkService issues and resolves payment links.
type PaymentLinkService struct {
	links       domain.PaymentLinkRepository
	contacts    LeaseRenterContactReader
	notifiers   map[string]PaymentLinkNotifier
	frontendURL string
	agencyName  func(ctx context.Context, tenantID sharedDomain.ID) string
	policy      PaymentLinkPolicyReader
	now         func() time.Time
}

// SetPolicyReader wires the agency's payment link settings (nil-safe: the
// defaults apply).
func (s *PaymentLinkService) SetPolicyReader(r PaymentLinkPolicyReader) { s.policy = r }

// Policy is the agency's effective payment link setup, bounded to valid values.
func (s *PaymentLinkService) Policy(ctx context.Context, tenantID sharedDomain.ID) PaymentLinkPolicy {
	p := DefaultPaymentLinkPolicy()
	if s.policy != nil {
		p = s.policy.PaymentLinkPolicy(ctx, tenantID)
	}
	switch p.Channel {
	case "whatsapp", "sms", "email":
	default:
		p.Channel = "whatsapp"
	}
	if p.ManualValidity <= 0 {
		p.ManualValidity = domain.DefaultPaymentLinkTTL
	}
	if p.ManualValidity < domain.MinPaymentLinkTTL {
		p.ManualValidity = domain.MinPaymentLinkTTL
	}
	if p.ManualValidity > domain.MaxPaymentLinkTTL {
		p.ManualValidity = domain.MaxPaymentLinkTTL
	}
	return p
}

// NewPaymentLinkService builds the service. frontendURL is the public app base
// (links are <frontendURL>/pay/<token>); agencyName resolves the tenant's name
// for messages (nil-safe).
func NewPaymentLinkService(links domain.PaymentLinkRepository, contacts LeaseRenterContactReader, frontendURL string,
	agencyName func(ctx context.Context, tenantID sharedDomain.ID) string) *PaymentLinkService {
	return &PaymentLinkService{
		links: links, contacts: contacts, notifiers: map[string]PaymentLinkNotifier{},
		frontendURL: strings.TrimRight(frontendURL, "/"), agencyName: agencyName, now: time.Now,
	}
}

// RegisterNotifier adds a delivery channel.
func (s *PaymentLinkService) RegisterNotifier(n PaymentLinkNotifier) {
	s.notifiers[n.Channel()] = n
}

// IssuedPaymentLink is the result of issuing a link. URL is shown once.
type IssuedPaymentLink struct {
	ID        sharedDomain.ID `json:"id"`
	URL       string          `json:"url"`
	ExpiresAt time.Time       `json:"expires_at"`
	Channel   string          `json:"channel"`
	SentTo    string          `json:"sent_to,omitempty"` // masked recipient
}

// Payment-link error codes (the client localizes them).
var (
	ErrPaymentLinkChannelUnavailable = sharedDomain.NewDomainError("payment_link_channel_unavailable", "this delivery channel is not available")
	ErrPaymentLinkNoRecipient        = sharedDomain.NewDomainError("payment_link_no_recipient", "the renter has no contact for this channel")
	ErrPaymentLinkLeaseNotFound      = sharedDomain.NewDomainError("payment_link_lease_not_found", "lease or renter not found")
	ErrPaymentLinkDeliveryFailed     = sharedDomain.NewDomainError("payment_link_delivery_failed", "the link could not be delivered")
)

// PaymentLinkView is the agency's view of a link (never the token).
type PaymentLinkView struct {
	ID        sharedDomain.ID  `json:"id"`
	State     string           `json:"state"` // active | used | revoked | expired
	Channel   string           `json:"channel"`
	SentTo    string           `json:"sent_to,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
	ExpiresAt time.Time        `json:"expires_at"`
	OpenedAt  *time.Time       `json:"opened_at,omitempty"`
	UsedAt    *time.Time       `json:"used_at,omitempty"`
	PaymentID *sharedDomain.ID `json:"payment_id,omitempty"`
	// WithRentNotice is true when the link went out with a rent notice.
	WithRentNotice bool `json:"with_rent_notice"`
}

// ListForLease returns the lease's recent links for the agency.
func (s *PaymentLinkService) ListForLease(ctx context.Context, tenantID, leaseID sharedDomain.ID) ([]PaymentLinkView, error) {
	links, err := s.links.ListForLease(ctx, tenantID, leaseID, 10)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := make([]PaymentLinkView, 0, len(links))
	for _, l := range links {
		out = append(out, PaymentLinkView{
			ID: l.ID, State: l.State(now), Channel: l.Channel, SentTo: l.SentTo, CreatedAt: l.CreatedAt,
			ExpiresAt: l.ExpiresAt, OpenedAt: l.OpenedAt, UsedAt: l.UsedAt, PaymentID: l.PaymentID,
			WithRentNotice: l.StatementID != nil,
		})
	}
	return out, nil
}

// Revoke withdraws an active link (idempotent for links already closed).
func (s *PaymentLinkService) Revoke(ctx context.Context, tenantID, linkID sharedDomain.ID) error {
	link, err := s.links.Get(ctx, tenantID, linkID)
	if err != nil {
		return err
	}
	if link.Revoke(s.now()) {
		return s.links.Update(ctx, link)
	}
	return nil
}

// MarkOpened records the first time the public page was opened.
func (s *PaymentLinkService) MarkOpened(ctx context.Context, link *domain.PaymentLink) {
	if link.OpenedAt == nil {
		_ = s.links.MarkOpened(ctx, link, s.now())
	}
}

// IssueForLease issues a link for the lease's renter (revoking the previous one)
// and, unless channel is "none", sends it. The raw URL is returned once. The
// link is valid for the agency's manual validity (72 hours by default).
func (s *PaymentLinkService) IssueForLease(ctx context.Context, tenantID, userID, leaseID sharedDomain.ID, channel string) (*IssuedPaymentLink, error) {
	if channel == "" {
		channel = "none"
	}
	var notifier PaymentLinkNotifier
	if channel != "none" {
		notifier = s.notifiers[channel]
		if notifier == nil {
			return nil, ErrPaymentLinkChannelUnavailable
		}
	}
	contact, err := s.leaseContact(ctx, tenantID, leaseID)
	if err != nil {
		return nil, err
	}
	if channel != "none" && !reachable(channel, *contact) {
		return nil, ErrPaymentLinkNoRecipient
	}
	expiresAt := s.now().Add(s.Policy(ctx, tenantID).ManualValidity)
	return s.issueAndSend(ctx, tenantID, userID, leaseID, *contact, channel, notifier, expiresAt, nil)
}

// ErrRentNoticeLinkSkipped reports why no link went out with a rent notice;
// the caller logs it, it is not a failure.
type ErrRentNoticeLinkSkipped struct{ Reason string }

func (e ErrRentNoticeLinkSkipped) Error() string {
	return "no payment link sent with the rent notice: " + e.Reason
}

// IssueForRentNotice sends the renter a payment link with a newly issued rent
// notice, when the agency has this on (default). The link expires at the end
// of the notice's grace period (at most 31 days); a notice whose grace period
// is over, or that already sent a link, gets none. The agency's preferred
// channel is tried first, then the others the renter can be reached on.
func (s *PaymentLinkService) IssueForRentNotice(ctx context.Context, tenantID, leaseID sharedDomain.ID, notice RentNoticeLinkInfo) (*IssuedPaymentLink, error) {
	policy := s.Policy(ctx, tenantID)
	if !policy.AutoSendWithNotice {
		return nil, ErrRentNoticeLinkSkipped{Reason: "turned off by the agency"}
	}
	if notice.AmountDue <= 0 {
		return nil, ErrRentNoticeLinkSkipped{Reason: "nothing due"}
	}
	expiresAt, ok := domain.RentNoticeLinkExpiry(notice.DueDate, notice.GraceDays, s.now())
	if !ok {
		return nil, ErrRentNoticeLinkSkipped{Reason: "grace period already over"}
	}
	if exists, err := s.links.ExistsForStatement(ctx, tenantID, notice.StatementID); err != nil {
		return nil, err
	} else if exists {
		return nil, ErrRentNoticeLinkSkipped{Reason: "already sent"}
	}
	contact, err := s.leaseContact(ctx, tenantID, leaseID)
	if err != nil {
		return nil, err
	}

	systemUser, _ := sharedDomain.ParseID(sharedDomain.SystemUserID)
	var lastErr error = ErrPaymentLinkNoRecipient
	for _, ch := range channelOrder(policy.Channel) {
		notifier := s.notifiers[ch]
		if notifier == nil || !reachable(ch, *contact) {
			continue
		}
		n := notice
		issued, err := s.issueAndSend(ctx, tenantID, systemUser, leaseID, *contact, ch, notifier, expiresAt, &n)
		if err == nil {
			return issued, nil
		}
		lastErr = err // undelivered: the link was withdrawn; try the next channel
	}
	return nil, lastErr
}

// channelOrder is the preferred channel first, then the others.
func channelOrder(preferred string) []string {
	out := []string{preferred}
	for _, ch := range []string{"whatsapp", "sms", "email"} {
		if ch != preferred {
			out = append(out, ch)
		}
	}
	return out
}

// reachable reports whether the renter has a contact for the channel.
func reachable(channel string, c LeaseRenterContact) bool {
	switch channel {
	case "email":
		return strings.TrimSpace(c.Email) != ""
	case "sms", "whatsapp":
		return strings.TrimSpace(c.Phone) != ""
	}
	return false
}

func (s *PaymentLinkService) leaseContact(ctx context.Context, tenantID, leaseID sharedDomain.ID) (*LeaseRenterContact, error) {
	contact, err := s.contacts.LeaseRenterContact(ctx, tenantID, leaseID)
	if err != nil {
		return nil, err
	}
	if contact == nil || contact.RenterID.IsEmpty() {
		return nil, ErrPaymentLinkLeaseNotFound
	}
	return contact, nil
}

// issueAndSend saves a new link (revoking the lease's previous one) and sends
// it unless notifier is nil. Save first, so the link exists when the renter
// opens it; if delivery fails the link is revoked so no undelivered link stays
// live.
func (s *PaymentLinkService) issueAndSend(ctx context.Context, tenantID, userID, leaseID sharedDomain.ID, contact LeaseRenterContact,
	channel string, notifier PaymentLinkNotifier, expiresAt time.Time, notice *RentNoticeLinkInfo) (*IssuedPaymentLink, error) {
	now := s.now()
	link, token, err := domain.NewPaymentLink(tenantID, leaseID, contact.RenterID, userID, channel, expiresAt.Sub(now), now)
	if err != nil {
		return nil, err
	}
	link.ExpiresAt = expiresAt.UTC()
	if notice != nil {
		id := notice.StatementID
		link.StatementID = &id
	}
	if notifier != nil {
		link.SentTo = maskContact(channel, contact)
	}
	if err := s.links.Create(ctx, link); err != nil {
		return nil, err
	}
	issued := &IssuedPaymentLink{ID: link.ID, URL: s.frontendURL + "/pay/" + token, ExpiresAt: link.ExpiresAt, Channel: channel, SentTo: link.SentTo}
	if notifier == nil {
		return issued, nil
	}
	name := ""
	if s.agencyName != nil {
		name = s.agencyName(ctx, tenantID)
	}
	msg := PaymentLinkMessage{TenantID: tenantID, AgencyName: name, Contact: contact, URL: issued.URL, ExpiresAt: link.ExpiresAt, Notice: notice}
	if err := notifier.Send(ctx, msg); err != nil {
		if link.Revoke(s.now()) {
			_ = s.links.Update(ctx, link)
		}
		if errors.Is(err, ErrPaymentLinkNoRecipient) {
			return nil, ErrPaymentLinkNoRecipient
		}
		return nil, fmt.Errorf("%w: %v", ErrPaymentLinkDeliveryFailed, err)
	}
	return issued, nil
}

// Resolve finds the link behind a public token. Malformed tokens are refused
// before any database access.
func (s *PaymentLinkService) Resolve(ctx context.Context, token string) (*domain.PaymentLink, error) {
	if !domain.ValidPaymentLinkToken(token) {
		return nil, domain.ErrPaymentLinkNotFound
	}
	link, err := s.links.FindByTokenHash(ctx, domain.HashPaymentLinkToken(token))
	if errors.Is(err, domain.ErrPaymentLinkNotFound) {
		return nil, domain.ErrPaymentLinkNotFound
	}
	return link, err
}

// Contact returns the lease's renter for a resolved link.
func (s *PaymentLinkService) Contact(ctx context.Context, link *domain.PaymentLink) (*LeaseRenterContact, error) {
	return s.contacts.LeaseRenterContact(ctx, link.TenantID, link.LeaseID)
}

// AttachPayment records the payment started through the link.
func (s *PaymentLinkService) AttachPayment(ctx context.Context, link *domain.PaymentLink, paymentID sharedDomain.ID) error {
	link.AttachPayment(paymentID, s.now())
	return s.links.Update(ctx, link)
}

// MarkUsed closes the link once its payment completed.
func (s *PaymentLinkService) MarkUsed(ctx context.Context, link *domain.PaymentLink) error {
	if link.Status != domain.PaymentLinkActive {
		return nil
	}
	link.MarkUsed(s.now())
	return s.links.Update(ctx, link)
}

// SetClock overrides the clock (tests).
func (s *PaymentLinkService) SetClock(now func() time.Time) { s.now = now }

// Now is the service clock (tests override it).
func (s *PaymentLinkService) Now() time.Time { return s.now() }

// maskContact shows enough of the recipient for the agency to recognise it.
func maskContact(channel string, c LeaseRenterContact) string {
	switch channel {
	case "email":
		return MaskEmail(c.Email)
	default:
		return MaskPhone(c.Phone)
	}
}

// MaskEmail turns "jean.dupont@example.com" into "j•••@example.com".
func MaskEmail(email string) string {
	at := strings.LastIndex(email, "@")
	if at <= 0 {
		return ""
	}
	return email[:1] + "•••" + email[at:]
}

// MaskPhone keeps the last two digits: "+225 •••• 56".
func MaskPhone(phone string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)
	if len(digits) < 4 {
		return ""
	}
	return "•••• " + digits[len(digits)-2:]
}

// MaskAlias keeps the last four characters of a PI-SPI alias.
func MaskAlias(alias string) string {
	if len(alias) < 6 {
		return ""
	}
	return "••••" + alias[len(alias)-4:]
}
