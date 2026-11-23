package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
)

// ─── fakes ────────────────────────────────────────────────────────────────────

type memLinkRepo struct{ links []*domain.PaymentLink }

func (m *memLinkRepo) Create(_ context.Context, l *domain.PaymentLink) error {
	m.links = append(m.links, l)
	return nil
}
func (m *memLinkRepo) FindByTokenHash(_ context.Context, h string) (*domain.PaymentLink, error) {
	for _, l := range m.links {
		if l.TokenHash == h {
			return l, nil
		}
	}
	return nil, domain.ErrPaymentLinkNotFound
}
func (m *memLinkRepo) Update(context.Context, *domain.PaymentLink) error { return nil }
func (m *memLinkRepo) MarkOpened(_ context.Context, l *domain.PaymentLink, at time.Time) error {
	if l.OpenedAt == nil {
		l.OpenedAt = &at
	}
	return nil
}
func (m *memLinkRepo) ListForLease(context.Context, sharedDomain.ID, sharedDomain.ID, int) ([]*domain.PaymentLink, error) {
	return m.links, nil
}
func (m *memLinkRepo) Get(_ context.Context, _, id sharedDomain.ID) (*domain.PaymentLink, error) {
	for _, l := range m.links {
		if l.ID == id {
			return l, nil
		}
	}
	return nil, domain.ErrPaymentLinkNotFound
}

func (m *memLinkRepo) FindByPayment(_ context.Context, _, paymentID sharedDomain.ID) (*domain.PaymentLink, error) {
	for i := len(m.links) - 1; i >= 0; i-- {
		if l := m.links[i]; l.PaymentID != nil && *l.PaymentID == paymentID {
			return l, nil
		}
	}
	return nil, domain.ErrPaymentLinkNotFound
}

func (m *memLinkRepo) ExistsForStatement(_ context.Context, _, statementID sharedDomain.ID) (bool, error) {
	for _, l := range m.links {
		if l.StatementID != nil && *l.StatementID == statementID {
			return true, nil
		}
	}
	return false, nil
}

type staticContacts struct{ c *services.LeaseRenterContact }

func (s staticContacts) LeaseRenterContact(context.Context, sharedDomain.ID, sharedDomain.ID) (*services.LeaseRenterContact, error) {
	return s.c, nil
}

type memPrefs struct {
	p *domain.RenterPaymentPreference
}

func (m *memPrefs) Get(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.RenterPaymentPreference, error) {
	return m.p, nil
}
func (m *memPrefs) Upsert(_ context.Context, p *domain.RenterPaymentPreference) error {
	cp := *p
	if m.p != nil {
		if cp.Phone == "" {
			cp.Phone = m.p.Phone
		}
		if cp.PISPIAlias == "" {
			cp.PISPIAlias = m.p.PISPIAlias
		}
	}
	m.p = &cp
	return nil
}

type fixedLeaseInvoices struct{ open []*domain.Invoice }

func (f fixedLeaseInvoices) FindOpenByClientAndLease(context.Context, sharedDomain.ID, sharedDomain.ID, sharedDomain.ID) ([]*domain.Invoice, error) {
	return f.open, nil
}

// enabledCredRepo reports one enabled credential per listed provider.
type enabledCredRepo struct{ providers []domain.PaymentProvider }

func (e enabledCredRepo) GetEnabled(context.Context, sharedDomain.ID, domain.PaymentProvider, domain.ProviderEnvironment) (*domain.PaymentProviderCredential, error) {
	return nil, domain.ErrProviderNotConfigured
}
func (enabledCredRepo) Upsert(context.Context, *domain.PaymentProviderCredential) error { return nil }
func (e enabledCredRepo) List(_ context.Context, tenantID sharedDomain.ID) ([]*domain.PaymentProviderCredential, error) {
	out := []*domain.PaymentProviderCredential{}
	for _, p := range e.providers {
		c, _ := domain.NewPaymentProviderCredential(tenantID, sharedDomain.NewID(), p, domain.ProviderEnvironmentSandbox, "", "")
		c.Enabled = true
		out = append(out, c)
	}
	return out, nil
}
func (enabledCredRepo) Disable(context.Context, sharedDomain.ID, domain.PaymentProvider, domain.ProviderEnvironment, sharedDomain.ID) error {
	return nil
}

type linkFixture struct {
	h        *PaymentHandler
	r        *gin.Engine
	links    *memLinkRepo
	prefs    *memPrefs
	payments *MockPaymentRepository
	tenantID sharedDomain.ID
	token    string
	link     *domain.PaymentLink
}

func newLinkFixture(t *testing.T, ttl time.Duration) *linkFixture {
	t.Helper()
	log := logger.NewTestDomainLogger()
	payments := &MockPaymentRepository{}
	h := NewPaymentHandler(services.NewPaymentService(payments, nil, log, noopPropertyOwnerResolver{}, nil), nil, &MockTenantRepository{})
	h.SetInvoiceReader(&fakePaymentInvoiceReader{invoices: map[sharedDomain.ID]*domain.Invoice{}})
	h.SetPaymentProviderCredentialService(services.NewPaymentProviderCredentialService(
		enabledCredRepo{providers: []domain.PaymentProvider{domain.PaymentProviderPISPI, domain.PaymentProviderWave}}, log))

	tenantID, renterID := sharedDomain.NewID(), sharedDomain.NewID()
	inv := &domain.Invoice{
		InvoiceNumber: "INV-1", ClientID: renterID, ClientName: "Awa Koné", ClientEmail: "awa@example.com", Status: domain.InvoiceStatusSent,
		Currency: "XOF", OutstandingAmount: sharedDomain.Money{Amount: 150000, Currency: "XOF"}, Type: domain.InvoiceTypeRental,
	}
	inv.ID = sharedDomain.NewID()
	h.SetLeaseInvoiceReader(fixedLeaseInvoices{open: []*domain.Invoice{inv}})

	links := &memLinkRepo{}
	prefs := &memPrefs{p: &domain.RenterPaymentPreference{Provider: "pispi", PISPIAlias: "3fa85f64-5717-4562-b3fc-2c963f66afa6", Phone: "+2250707123456"}}
	svc := services.NewPaymentLinkService(links,
		staticContacts{c: &services.LeaseRenterContact{RenterID: renterID, FirstName: "Awa", LastName: "Koné", Email: "awa@example.com", PropertyLabel: "Résidence Plateau · A3"}},
		"https://app.test", nil)
	h.SetPaymentLinkSupport(svc, prefs)
	h.SetPublicFrontendURL("https://app.test")

	link, token, err := domain.NewPaymentLink(tenantID, sharedDomain.NewID(), renterID, sharedDomain.NewID(), "email", ttl, time.Now())
	if err != nil {
		t.Fatalf("link: %v", err)
	}
	_ = links.Create(context.Background(), link)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	g := r.Group("/api/v1/public/payment-links")
	g.GET("/:token", h.GetPublicPaymentLink)
	g.POST("/:token/payments", h.StartPublicLinkPayment)
	g.GET("/:token/payments/:payment_id", h.GetPublicLinkPayment)
	g.GET("/:token/payments/:payment_id/receipt", h.DownloadPublicLinkReceipt)
	return &linkFixture{h: h, r: r, links: links, prefs: prefs, payments: payments, tenantID: tenantID, token: token, link: link}
}

func (f *linkFixture) do(method, path, body string) (*httptest.ResponseRecorder, map[string]interface{}) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	f.r.ServeHTTP(w, req)
	var out map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

// ─── tests ────────────────────────────────────────────────────────────────────

func TestPublicPaymentLink_UnknownAndMalformedTokensAreNotFound(t *testing.T) {
	f := newLinkFixture(t, time.Hour)
	for _, tok := range []string{"nope", strings.Repeat("A", 43)} {
		w, body := f.do(http.MethodGet, "/api/v1/public/payment-links/"+tok, "")
		if w.Code != http.StatusNotFound || body["code"] != "payment_link_not_found" {
			t.Fatalf("%q: got %d %v", tok, w.Code, body)
		}
	}
}

func TestPublicPaymentLink_SummaryShowsBalanceAndOnlyMaskedSavedDetails(t *testing.T) {
	f := newLinkFixture(t, time.Hour)
	w, body := f.do(http.MethodGet, "/api/v1/public/payment-links/"+f.token, "")
	if w.Code != http.StatusOK {
		t.Fatalf("got %d: %v", w.Code, body)
	}
	data := body["data"].(map[string]interface{})
	if data["status"] != "active" || data["renter_first_name"] != "Awa" || data["property_label"] != "Résidence Plateau · A3" {
		t.Fatalf("summary = %v", data)
	}
	if data["balance"].(map[string]interface{})["balance"].(float64) != 150000 {
		t.Fatalf("balance = %v", data["balance"])
	}
	saved := data["saved"].(map[string]interface{})
	if saved["alias_masked"] != "••••afa6" || saved["phone_masked"] != "•••• 56" {
		t.Fatalf("saved = %v", saved)
	}
	raw := w.Body.String()
	if strings.Contains(raw, "3fa85f64") || strings.Contains(raw, "0707123456") || strings.Contains(raw, "Koné") || strings.Contains(raw, "awa@example.com") {
		t.Fatalf("the public summary leaked personal details: %s", raw)
	}
}

func TestPublicPaymentLink_PayWithSavedAliasAttachesThePayment(t *testing.T) {
	f := newLinkFixture(t, time.Hour)
	w, body := f.do(http.MethodPost, "/api/v1/public/payment-links/"+f.token+"/payments",
		`{"provider":"pispi","use_saved":true,"amount":50000}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("got %d: %v", w.Code, body)
	}
	if len(f.payments.created) != 1 {
		t.Fatalf("one payment must be created")
	}
	p := f.payments.created[0]
	if p.Amount.Amount != 50000 || p.Provider != "pispi" {
		t.Fatalf("payment = %+v", p)
	}
	if f.link.PaymentID == nil || *f.link.PaymentID != p.ID {
		t.Fatalf("the payment must be attached to the link")
	}

	// Only the link's own payment is readable.
	f.payments.payment = p
	w, _ = f.do(http.MethodGet, "/api/v1/public/payment-links/"+f.token+"/payments/"+p.ID.String(), "")
	if w.Code != http.StatusOK {
		t.Fatalf("own payment: %d", w.Code)
	}
	w, _ = f.do(http.MethodGet, "/api/v1/public/payment-links/"+f.token+"/payments/"+sharedDomain.NewID().String(), "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("another payment must be not found, got %d", w.Code)
	}
}

func TestPublicPaymentLink_ExpiredLinkCannotPay(t *testing.T) {
	f := newLinkFixture(t, time.Millisecond)
	time.Sleep(5 * time.Millisecond)
	w, body := f.do(http.MethodPost, "/api/v1/public/payment-links/"+f.token+"/payments", `{"provider":"pispi","use_saved":true}`)
	if w.Code != http.StatusGone || body["code"] != "payment_link_expired" {
		t.Fatalf("got %d %v", w.Code, body)
	}
	_, body = f.do(http.MethodGet, "/api/v1/public/payment-links/"+f.token, "")
	if body["data"].(map[string]interface{})["status"] != "expired" {
		t.Fatalf("summary status = %v", body["data"])
	}
}

func TestPublicPaymentLink_ProviderMustBeEnabled(t *testing.T) {
	f := newLinkFixture(t, time.Hour)
	w, _ := f.do(http.MethodPost, "/api/v1/public/payment-links/"+f.token+"/payments", `{"provider":"orange_money","phone":"+2250707123456"}`)
	if w.Code != http.StatusBadRequest || len(f.payments.created) != 0 {
		t.Fatalf("a gateway the agency did not enable must be refused, got %d", w.Code)
	}
}

func TestPublicPaymentLink_OpeningRecordsTheFirstOpen(t *testing.T) {
	f := newLinkFixture(t, time.Hour)
	if f.link.OpenedAt != nil {
		t.Fatalf("a new link is not opened")
	}
	f.do(http.MethodGet, "/api/v1/public/payment-links/"+f.token, "")
	if f.link.OpenedAt == nil {
		t.Fatalf("opening the page must record it")
	}
}

func TestPublicPaymentLink_PayAheadWhenNothingIsDue(t *testing.T) {
	f := newLinkFixture(t, time.Hour)
	f.h.SetLeaseInvoiceReader(fixedLeaseInvoices{open: nil}) // nothing due
	contact := &services.LeaseRenterContact{RenterID: f.link.RenterID, FirstName: "Awa", Phone: "+2250707123456", Currency: "XOF"}
	f.h.SetLeaseRenterContactReader(staticContacts{c: contact})

	// Without an amount: refused with a code the page can explain.
	w, body := f.do(http.MethodPost, "/api/v1/public/payment-links/"+f.token+"/payments", `{"provider":"pispi","use_saved":true}`)
	if w.Code != http.StatusBadRequest || body["code"] != "ADVANCE_AMOUNT_REQUIRED" {
		t.Fatalf("got %d %v", w.Code, body)
	}

	// With an amount: an advance payment toward the lease, no email needed.
	w, body = f.do(http.MethodPost, "/api/v1/public/payment-links/"+f.token+"/payments", `{"provider":"pispi","use_saved":true,"amount":25000}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("got %d %v", w.Code, body)
	}
	p := f.payments.created[0]
	if p.Amount.Amount != 25000 || p.Amount.Currency != "XOF" || p.ContractID == nil || *p.ContractID != f.link.LeaseID {
		t.Fatalf("advance payment = %+v", p)
	}
}

func TestPublicPaymentLink_PayAheadRefusedForAnotherRenter(t *testing.T) {
	f := newLinkFixture(t, time.Hour)
	f.h.SetLeaseInvoiceReader(fixedLeaseInvoices{open: nil})
	f.h.SetLeaseRenterContactReader(staticContacts{c: &services.LeaseRenterContact{RenterID: sharedDomain.NewID(), Currency: "XOF"}})
	w, _ := f.do(http.MethodPost, "/api/v1/public/payment-links/"+f.token+"/payments", `{"provider":"pispi","use_saved":true,"amount":25000}`)
	if w.Code != http.StatusNotFound || len(f.payments.created) != 0 {
		t.Fatalf("a lease that is not the renter's must be refused, got %d", w.Code)
	}
}

// Once the link's payment completed, its receipt is shown on the page and its
// PDF downloads through the link, for the link's own payment only, and only
// within the receipt window.
func TestPublicPaymentLink_ReceiptOfTheLinksPayment(t *testing.T) {
	f := newLinkFixture(t, time.Hour)
	leaseID := f.link.LeaseID
	p := CreateTestPayment(f.tenantID, sharedDomain.NewID(), sharedDomain.NewID())
	p.Status = domain.PaymentStatusCompleted
	p.ContractID = &leaseID
	done := time.Now().Add(-time.Hour)
	p.CompletedAt = &done
	f.payments.SetPayment(p)
	f.link.AttachPayment(p.ID, time.Now())

	receipt := &domain.Receipt{ReceiptNumber: "REC-AK-2026-0007", PaymentID: p.ID, LeaseID: &leaseID, Amount: p.Amount}
	receipt.ID = sharedDomain.NewID()
	repo := newFakeReceiptRepo()
	repo.put(receipt)
	pdf := &fakeReceiptPDFResolver{docID: sharedDomain.NewID(), pdfBytes: []byte("%PDF-1.4 receipt")}
	f.h.SetReceiptSupport(repo, pdf)

	w, body := f.do(http.MethodGet, "/api/v1/public/payment-links/"+f.token, "")
	if w.Code != http.StatusOK {
		t.Fatalf("summary: %d", w.Code)
	}
	data := body["data"].(map[string]interface{})
	if data["status"] != "used" || data["payment"].(map[string]interface{})["receipt_number"] != "REC-AK-2026-0007" {
		t.Fatalf("a paid link shows its receipt: %v", data)
	}

	w, _ = f.do(http.MethodGet, "/api/v1/public/payment-links/"+f.token+"/payments/"+p.ID.String()+"/receipt", "")
	if w.Code != http.StatusOK || w.Body.String() != "%PDF-1.4 receipt" || w.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("download: %d %q", w.Code, w.Body.String())
	}
	if pdf.lastSource != p.ID || receipt.DocumentID == nil {
		t.Fatalf("rendered from the payment and saved: source=%s doc=%v", pdf.lastSource, receipt.DocumentID)
	}

	w, _ = f.do(http.MethodGet, "/api/v1/public/payment-links/"+f.token+"/payments/"+sharedDomain.NewID().String()+"/receipt", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("another payment's receipt must be not found, got %d", w.Code)
	}

	old := time.Now().Add(-domain.PaymentLinkReceiptWindow - time.Hour)
	p.CompletedAt = &old
	w, body = f.do(http.MethodGet, "/api/v1/public/payment-links/"+f.token+"/payments/"+p.ID.String()+"/receipt", "")
	if w.Code != http.StatusNotFound || body["code"] != "receipt_not_available" {
		t.Fatalf("past the window the receipt is not served through the link, got %d %v", w.Code, body)
	}
}
