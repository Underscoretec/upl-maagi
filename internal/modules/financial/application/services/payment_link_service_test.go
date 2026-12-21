package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeLinkRepo struct {
	links []*domain.PaymentLink
}

func (f *fakeLinkRepo) Create(_ context.Context, l *domain.PaymentLink) error {
	for _, x := range f.links {
		if x.LeaseID == l.LeaseID && x.Status == domain.PaymentLinkActive {
			x.Status = domain.PaymentLinkRevoked
		}
	}
	f.links = append(f.links, l)
	return nil
}
func (f *fakeLinkRepo) FindByTokenHash(_ context.Context, h string) (*domain.PaymentLink, error) {
	for _, x := range f.links {
		if x.TokenHash == h {
			return x, nil
		}
	}
	return nil, domain.ErrPaymentLinkNotFound
}
func (f *fakeLinkRepo) Update(context.Context, *domain.PaymentLink) error { return nil }
func (f *fakeLinkRepo) MarkOpened(_ context.Context, l *domain.PaymentLink, at time.Time) error {
	if l.OpenedAt == nil {
		l.OpenedAt = &at
	}
	return nil
}
func (f *fakeLinkRepo) ListForLease(_ context.Context, _, lease sharedDomain.ID, _ int) ([]*domain.PaymentLink, error) {
	var out []*domain.PaymentLink
	for i := len(f.links) - 1; i >= 0; i-- {
		if f.links[i].LeaseID == lease {
			out = append(out, f.links[i])
		}
	}
	return out, nil
}
func (f *fakeLinkRepo) Get(_ context.Context, _, id sharedDomain.ID) (*domain.PaymentLink, error) {
	for _, l := range f.links {
		if l.ID == id {
			return l, nil
		}
	}
	return nil, domain.ErrPaymentLinkNotFound
}

func (f *fakeLinkRepo) FindByPayment(_ context.Context, _, paymentID sharedDomain.ID) (*domain.PaymentLink, error) {
	for i := len(f.links) - 1; i >= 0; i-- {
		if l := f.links[i]; l.PaymentID != nil && *l.PaymentID == paymentID {
			return l, nil
		}
	}
	return nil, domain.ErrPaymentLinkNotFound
}

func (f *fakeLinkRepo) ExistsForStatement(_ context.Context, _, statementID sharedDomain.ID) (bool, error) {
	for _, l := range f.links {
		if l.StatementID != nil && *l.StatementID == statementID {
			return true, nil
		}
	}
	return false, nil
}

type fakeContacts struct{ c *services.LeaseRenterContact }

func (f fakeContacts) LeaseRenterContact(context.Context, sharedDomain.ID, sharedDomain.ID) (*services.LeaseRenterContact, error) {
	return f.c, nil
}

type recordingNotifier struct{ sent []services.PaymentLinkMessage }

func (*recordingNotifier) Channel() string { return "email" }
func (r *recordingNotifier) Send(_ context.Context, m services.PaymentLinkMessage) error {
	r.sent = append(r.sent, m)
	return nil
}

func newLinkService(contact *services.LeaseRenterContact) (*services.PaymentLinkService, *fakeLinkRepo, *recordingNotifier) {
	repo := &fakeLinkRepo{}
	n := &recordingNotifier{}
	svc := services.NewPaymentLinkService(repo, fakeContacts{c: contact}, "https://app.maagi.test/",
		func(context.Context, sharedDomain.ID) string { return "KCRA Homes" })
	svc.RegisterNotifier(n)
	return svc, repo, n
}

func TestPaymentLinkService_IssueEmailsAndRevokesPrevious(t *testing.T) {
	contact := &services.LeaseRenterContact{RenterID: sharedDomain.NewID(), FirstName: "Awa", Email: "awa.kone@example.com", Language: "fr"}
	svc, repo, n := newLinkService(contact)
	tenant, user, lease := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	first, err := svc.IssueForLease(context.Background(), tenant, user, lease, "email")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if !strings.HasPrefix(first.URL, "https://app.maagi.test/pay/") || first.SentTo != "a•••@example.com" {
		t.Fatalf("issued = %+v", first)
	}
	if len(n.sent) != 1 || n.sent[0].URL != first.URL || n.sent[0].AgencyName != "KCRA Homes" {
		t.Fatalf("email not sent with the link: %+v", n.sent)
	}
	// Only the hash is stored.
	token := strings.TrimPrefix(first.URL, "https://app.maagi.test/pay/")
	if repo.links[0].TokenHash != domain.HashPaymentLinkToken(token) {
		t.Fatalf("stored hash does not match the token")
	}

	second, err := svc.IssueForLease(context.Background(), tenant, user, lease, "none")
	if err != nil || second.SentTo != "" {
		t.Fatalf("issue without sending: %+v, %v", second, err)
	}
	if repo.links[0].Status != domain.PaymentLinkRevoked || repo.links[1].Status != domain.PaymentLinkActive {
		t.Fatalf("a new link must revoke the previous one")
	}

	// The token resolves; garbage does not reach the repository.
	got, err := svc.Resolve(context.Background(), strings.TrimPrefix(second.URL, "https://app.maagi.test/pay/"))
	if err != nil || got.ID != repo.links[1].ID {
		t.Fatalf("resolve: %+v, %v", got, err)
	}
	if _, err := svc.Resolve(context.Background(), "../../etc"); err != domain.ErrPaymentLinkNotFound {
		t.Fatalf("a malformed token must be not-found, got %v", err)
	}
}

func TestPaymentLinkService_RefusesUnavailableChannelsAndMissingRecipients(t *testing.T) {
	ctx := context.Background()
	tenant, user, lease := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	svc, _, _ := newLinkService(&services.LeaseRenterContact{RenterID: sharedDomain.NewID(), Email: "x@example.com"})
	if _, err := svc.IssueForLease(ctx, tenant, user, lease, "whatsapp"); err != services.ErrPaymentLinkChannelUnavailable {
		t.Errorf("an unwired channel must be refused, got %v", err)
	}

	noEmail, _, _ := newLinkService(&services.LeaseRenterContact{RenterID: sharedDomain.NewID()})
	if _, err := noEmail.IssueForLease(ctx, tenant, user, lease, "email"); err != services.ErrPaymentLinkNoRecipient {
		t.Errorf("a renter without email must be refused, got %v", err)
	}

	noLease, _, _ := newLinkService(nil)
	if _, err := noLease.IssueForLease(ctx, tenant, user, lease, "none"); err != services.ErrPaymentLinkLeaseNotFound {
		t.Errorf("an unknown lease must be refused, got %v", err)
	}
}

func TestPaymentLinkService_MarkUsedClosesTheLink(t *testing.T) {
	svc, repo, _ := newLinkService(&services.LeaseRenterContact{RenterID: sharedDomain.NewID(), Email: "x@example.com"})
	if _, err := svc.IssueForLease(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), "none"); err != nil {
		t.Fatalf("issue: %v", err)
	}
	link := repo.links[0]
	if err := svc.MarkUsed(context.Background(), link); err != nil || link.Usable(time.Now()) {
		t.Fatalf("a used link must not be usable: %+v %v", link, err)
	}
}

func TestMasking(t *testing.T) {
	if got := services.MaskEmail("jean.dupont@example.com"); got != "j•••@example.com" {
		t.Errorf("MaskEmail = %q", got)
	}
	if got := services.MaskPhone("+225 07 07 12 34 56"); got != "•••• 56" {
		t.Errorf("MaskPhone = %q", got)
	}
	if got := services.MaskAlias("3fa85f64-5717-4562-b3fc-2c963f66afa6"); got != "••••afa6" {
		t.Errorf("MaskAlias = %q", got)
	}
	if services.MaskEmail("not-an-email") != "" || services.MaskPhone("12") != "" || services.MaskAlias("abc") != "" {
		t.Errorf("unusable values must mask to empty")
	}
}

type failingNotifier struct{}

func (failingNotifier) Channel() string { return "sms" }
func (failingNotifier) Send(context.Context, services.PaymentLinkMessage) error {
	return context.DeadlineExceeded
}

func TestPaymentLinkService_FailedDeliveryRevokesTheLink(t *testing.T) {
	repo := &fakeLinkRepo{}
	svc := services.NewPaymentLinkService(repo,
		fakeContacts{c: &services.LeaseRenterContact{RenterID: sharedDomain.NewID(), Phone: "+2250707123456"}}, "https://app.test", nil)
	svc.RegisterNotifier(failingNotifier{})

	_, err := svc.IssueForLease(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), "sms")
	if err == nil || !strings.Contains(err.Error(), "could not be delivered") {
		t.Fatalf("want a delivery error, got %v", err)
	}
	if len(repo.links) != 1 || repo.links[0].Status != domain.PaymentLinkRevoked {
		t.Fatalf("an undelivered link must not stay live: %+v", repo.links)
	}
}

func TestPaymentLinkService_ListRevokeAndOpened(t *testing.T) {
	contact := &services.LeaseRenterContact{RenterID: sharedDomain.NewID(), Email: "awa@example.com"}
	svc, repo, _ := newLinkService(contact)
	ctx := context.Background()
	tenant, lease := sharedDomain.NewID(), sharedDomain.NewID()

	if _, err := svc.IssueForLease(ctx, tenant, sharedDomain.NewID(), lease, "email"); err != nil {
		t.Fatalf("issue: %v", err)
	}
	second, err := svc.IssueForLease(ctx, tenant, sharedDomain.NewID(), lease, "none")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}

	svc.MarkOpened(ctx, repo.links[1])
	first := *repo.links[1].OpenedAt
	svc.MarkOpened(ctx, repo.links[1])
	if !repo.links[1].OpenedAt.Equal(first) {
		t.Fatalf("only the first open is recorded")
	}

	views, err := svc.ListForLease(ctx, tenant, lease)
	if err != nil || len(views) != 2 {
		t.Fatalf("list: %+v, %v", views, err)
	}
	if views[0].ID != second.ID || views[0].State != "active" || views[0].OpenedAt == nil {
		t.Fatalf("newest first, opened: %+v", views[0])
	}
	if views[1].State != "revoked" || views[1].SentTo != "a•••@example.com" {
		t.Fatalf("older link replaced, recipient masked: %+v", views[1])
	}

	if err := svc.Revoke(ctx, tenant, second.ID); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if err := svc.Revoke(ctx, tenant, second.ID); err != nil {
		t.Fatalf("revoking twice must be harmless: %v", err)
	}
	if repo.links[1].Status != domain.PaymentLinkRevoked {
		t.Fatalf("link not revoked")
	}
	if err := svc.Revoke(ctx, tenant, sharedDomain.NewID()); err != domain.ErrPaymentLinkNotFound {
		t.Fatalf("unknown link: want not found, got %v", err)
	}
}

type channelNotifier struct {
	channel string
	fail    bool
	sent    []services.PaymentLinkMessage
}

func (c *channelNotifier) Channel() string { return c.channel }
func (c *channelNotifier) Send(_ context.Context, m services.PaymentLinkMessage) error {
	if c.fail {
		return context.DeadlineExceeded
	}
	c.sent = append(c.sent, m)
	return nil
}

type fixedPolicy struct{ p services.PaymentLinkPolicy }

func (f fixedPolicy) PaymentLinkPolicy(context.Context, sharedDomain.ID) services.PaymentLinkPolicy {
	return f.p
}

func TestPaymentLinkService_ManualLinksUseTheAgencyValidity(t *testing.T) {
	svc, repo, _ := newLinkService(&services.LeaseRenterContact{RenterID: sharedDomain.NewID(), Email: "x@example.com"})
	p := services.DefaultPaymentLinkPolicy()
	p.ManualValidity = 7 * 24 * time.Hour
	svc.SetPolicyReader(fixedPolicy{p: p})
	before := time.Now()
	if _, err := svc.IssueForLease(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), "none"); err != nil {
		t.Fatalf("issue: %v", err)
	}
	if got := repo.links[0].ExpiresAt.Sub(before); got < 7*24*time.Hour-time.Minute || got > 7*24*time.Hour+time.Minute {
		t.Fatalf("validity = %v, want 7 days", got)
	}

	p.ManualValidity = time.Hour // below the floor
	svc.SetPolicyReader(fixedPolicy{p: p})
	if got := svc.Policy(context.Background(), sharedDomain.NewID()).ManualValidity; got != domain.MinPaymentLinkTTL {
		t.Fatalf("validity is bounded, got %v", got)
	}
}

func TestPaymentLinkService_RentNoticeLink(t *testing.T) {
	ctx := context.Background()
	tenant, lease := sharedDomain.NewID(), sharedDomain.NewID()
	contact := &services.LeaseRenterContact{RenterID: sharedDomain.NewID(), FirstName: "Awa", Email: "awa@example.com", Phone: "+2250707123456"}
	now := time.Date(2026, 11, 25, 8, 0, 0, 0, time.UTC)
	notice := services.RentNoticeLinkInfo{
		StatementID: sharedDomain.NewID(), StatementNumber: "AVIS-AK-2026-0012", AmountDue: 150000, Currency: "XOF",
		DueDate: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), GraceDays: 5,
	}

	newSvc := func(policy services.PaymentLinkPolicy, notifiers ...*channelNotifier) (*services.PaymentLinkService, *fakeLinkRepo) {
		repo := &fakeLinkRepo{}
		svc := services.NewPaymentLinkService(repo, fakeContacts{c: contact}, "https://app.test", nil)
		for _, n := range notifiers {
			svc.RegisterNotifier(n)
		}
		svc.SetPolicyReader(fixedPolicy{p: policy})
		svc.SetClock(func() time.Time { return now })
		return svc, repo
	}

	// Sent on the preferred channel, valid until the end of the grace period
	// (due Dec 1 + 5 days → through Dec 6, expires Dec 7 00:00 UTC).
	wa := &channelNotifier{channel: "whatsapp"}
	svc, repo := newSvc(services.DefaultPaymentLinkPolicy(), wa, &channelNotifier{channel: "email"})
	issued, err := svc.IssueForRentNotice(ctx, tenant, lease, notice)
	if err != nil || issued.Channel != "whatsapp" {
		t.Fatalf("issued = %+v, %v", issued, err)
	}
	if want := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC); !repo.links[0].ExpiresAt.Equal(want) {
		t.Fatalf("expires %v, want %v", repo.links[0].ExpiresAt, want)
	}
	if repo.links[0].StatementID == nil || *repo.links[0].StatementID != notice.StatementID {
		t.Fatalf("the link must record its notice")
	}
	if len(wa.sent) != 1 || wa.sent[0].Notice == nil || wa.sent[0].Notice.StatementNumber != "AVIS-AK-2026-0012" {
		t.Fatalf("the message must announce the notice: %+v", wa.sent)
	}

	// One link per notice: a replay sends nothing.
	if _, err := svc.IssueForRentNotice(ctx, tenant, lease, notice); !services.IsRentNoticeLinkSkipped(err) {
		t.Fatalf("a second link for the same notice must be skipped, got %v", err)
	}

	// The preferred channel fails: the next one is used, the failed link is withdrawn.
	email := &channelNotifier{channel: "email"}
	svc, repo = newSvc(services.DefaultPaymentLinkPolicy(), &channelNotifier{channel: "whatsapp", fail: true}, email)
	issued, err = svc.IssueForRentNotice(ctx, tenant, lease, notice)
	if err != nil || issued.Channel != "email" || len(email.sent) != 1 {
		t.Fatalf("fallback: %+v, %v", issued, err)
	}
	if repo.links[0].Status != domain.PaymentLinkRevoked || repo.links[1].Status != domain.PaymentLinkActive {
		t.Fatalf("the undelivered link must be withdrawn")
	}

	// Turned off by the agency, nothing due, or grace period over: no link.
	off := services.DefaultPaymentLinkPolicy()
	off.AutoSendWithNotice = false
	svc, repo = newSvc(off, &channelNotifier{channel: "whatsapp"})
	if _, err := svc.IssueForRentNotice(ctx, tenant, lease, notice); !services.IsRentNoticeLinkSkipped(err) || len(repo.links) != 0 {
		t.Fatalf("turned off: %v", err)
	}
	svc, repo = newSvc(services.DefaultPaymentLinkPolicy(), &channelNotifier{channel: "whatsapp"})
	paid := notice
	paid.AmountDue = 0
	if _, err := svc.IssueForRentNotice(ctx, tenant, lease, paid); !services.IsRentNoticeLinkSkipped(err) {
		t.Fatalf("nothing due: %v", err)
	}
	late := notice
	late.DueDate = time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	if _, err := svc.IssueForRentNotice(ctx, tenant, lease, late); !services.IsRentNoticeLinkSkipped(err) || len(repo.links) != 0 {
		t.Fatalf("grace over: %v", err)
	}
}

type receiptChannel struct {
	channelNotifier
	receipts []services.PaymentReceiptMessage
	failRcpt bool
}

func (r *receiptChannel) SendReceipt(_ context.Context, m services.PaymentReceiptMessage) error {
	if r.failRcpt {
		return context.DeadlineExceeded
	}
	r.receipts = append(r.receipts, m)
	return nil
}

func TestPaymentLinkService_SendReceiptOnTheLinksChannel(t *testing.T) {
	ctx := context.Background()
	tenant, lease := sharedDomain.NewID(), sharedDomain.NewID()
	contact := &services.LeaseRenterContact{RenterID: sharedDomain.NewID(), FirstName: "Awa", Email: "awa@example.com", Phone: "+2250707123456"}
	repo := &fakeLinkRepo{}
	svc := services.NewPaymentLinkService(repo, fakeContacts{c: contact}, "https://app.test", nil)
	sms := &receiptChannel{channelNotifier: channelNotifier{channel: "sms"}}
	email := &receiptChannel{channelNotifier: channelNotifier{channel: "email"}}
	svc.RegisterNotifier(sms)
	svc.RegisterNotifier(email)

	if _, err := svc.IssueForLease(ctx, tenant, sharedDomain.NewID(), lease, "sms"); err != nil {
		t.Fatalf("issue: %v", err)
	}
	paymentID := sharedDomain.NewID()
	repo.links[0].PaymentID = &paymentID
	info := services.PaymentReceiptInfo{PaymentID: paymentID, ReceiptNumber: "REC-AK-2026-0007", Amount: 150000, Currency: "XOF", PaidAt: time.Now()}

	pdfCalls := 0
	load := func(context.Context) ([]byte, error) { pdfCalls++; return []byte("%PDF"), nil }
	ch, err := svc.SendReceipt(ctx, tenant, info, load)
	if err != nil || ch != "sms" || len(sms.receipts) != 1 || sms.receipts[0].ReceiptNumber != "REC-AK-2026-0007" {
		t.Fatalf("sent on the link's channel: %q %v %+v", ch, err, sms.receipts)
	}
	if pdfCalls != 0 {
		t.Fatalf("the PDF is only loaded for email")
	}

	// The link's channel fails: email is next, with the PDF.
	sms.failRcpt = true
	ch, err = svc.SendReceipt(ctx, tenant, info, load)
	if err != nil || ch != "email" || len(email.receipts) != 1 || string(email.receipts[0].PDF) != "%PDF" {
		t.Fatalf("fallback to email with the PDF: %q %v", ch, err)
	}

	// A payment not made through a link: nothing sent.
	other := info
	other.PaymentID = sharedDomain.NewID()
	if _, err := svc.SendReceipt(ctx, tenant, other, load); !errors.Is(err, services.ErrReceiptNotDelivered) {
		t.Fatalf("not a link payment: %v", err)
	}
}

func TestLeaseRenterContactAddressedAs(t *testing.T) {
	person := services.LeaseRenterContact{FirstName: "Awa", LastName: "Koné", Salutation: "mrs"}
	if got := person.AddressedAs("fr", true); got != "Mme Awa Koné" {
		t.Fatalf("person = %q", got)
	}
	company := services.LeaseRenterContact{CompanyName: "INFOPIP", ContactPerson: "Jean Kouassi", Salutation: "mr"}
	if got := company.AddressedAs("en", true); got != "Mr Jean Kouassi" {
		t.Fatalf("company contact = %q", got)
	}
	company.ContactPerson = ""
	if got := company.AddressedAs("fr", true); got != "INFOPIP" {
		t.Fatalf("company = %q", got)
	}
}
