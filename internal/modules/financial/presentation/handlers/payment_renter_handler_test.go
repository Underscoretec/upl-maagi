package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
)

// payment_renter_handler_test.go — own-scope enforcement for the renter-safe
// /payments/me* endpoints (task #427): a renter must never be able to
// initiate a payment against another renter's invoice, nor poll the status of
// another renter's payment.

// fakeRenterIdentityResolver is a test double for RenterIdentityResolver: maps
// exactly one (userID, tenantID) pair to a fixed renter profile id.
type fakeRenterIdentityResolver struct {
	userID, tenantID, renterID sharedDomain.ID
}

func (f fakeRenterIdentityResolver) ResolveRenterProfileID(_ context.Context, userID, tenantID sharedDomain.ID) (sharedDomain.ID, error) {
	if userID != f.userID || tenantID != f.tenantID {
		return sharedDomain.ID{}, errors.New("no renter profile linked to user")
	}
	return f.renterID, nil
}

// fakePaymentInvoiceReader is a test double for PaymentInvoiceReader: an
// in-memory, tenant-scoped invoice lookup.
type fakePaymentInvoiceReader struct {
	invoices map[sharedDomain.ID]*domain.Invoice
}

func (f *fakePaymentInvoiceReader) GetInvoice(_ context.Context, invoiceID, tenantID sharedDomain.ID) (*domain.Invoice, error) {
	inv, ok := f.invoices[invoiceID]
	if !ok || inv.TenantID != tenantID {
		return nil, errors.New("invoice not found")
	}
	return inv, nil
}

// noopCredentialRepo is a minimal PaymentProviderCredentialRepository stub
// (empty catalog) so PaymentHandler's nil-dependency guard doesn't 503 before
// the ownership checks under test ever run.
type noopCredentialRepo struct{}

func (noopCredentialRepo) GetEnabled(context.Context, sharedDomain.ID, domain.PaymentProvider, domain.ProviderEnvironment) (*domain.PaymentProviderCredential, error) {
	return nil, domain.ErrProviderNotConfigured
}
func (noopCredentialRepo) Upsert(context.Context, *domain.PaymentProviderCredential) error {
	return nil
}
func (noopCredentialRepo) List(context.Context, sharedDomain.ID) ([]*domain.PaymentProviderCredential, error) {
	return nil, nil
}
func (noopCredentialRepo) Disable(context.Context, sharedDomain.ID, domain.PaymentProvider, domain.ProviderEnvironment, sharedDomain.ID) error {
	return nil
}

// newRenterPaymentTestHandler builds a minimal PaymentHandler wired only for
// the renter-safe /payments/me* endpoints — the heavier shared TestSetup in
// test_helpers.go doesn't exercise these.
func newRenterPaymentTestHandler(identity fakeRenterIdentityResolver, invoices map[sharedDomain.ID]*domain.Invoice, paymentRepo *MockPaymentRepository) *PaymentHandler {
	domainLogger := logger.NewTestDomainLogger()
	paymentService := services.NewPaymentService(paymentRepo, nil, domainLogger, noopPropertyOwnerResolver{}, nil)

	h := NewPaymentHandler(paymentService, nil, &MockTenantRepository{regulatoryProfile: "west_africa"})
	h.SetRenterIdentityResolver(identity)
	h.SetInvoiceReader(&fakePaymentInvoiceReader{invoices: invoices})
	h.SetPaymentProviderCredentialService(services.NewPaymentProviderCredentialService(noopCredentialRepo{}, domainLogger))
	return h
}

func newRenterPaymentTestRouter(h *PaymentHandler, tenantID, userID sharedDomain.ID) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Next()
	})
	renterMe := r.Group("/api/v1/renters/me")
	renterMe.POST("/payments", h.InitiateMyPayment)
	renterMe.GET("/payments/:id", h.GetMyPayment)
	return r
}

func TestInitiateMyPayment_RejectsInvoiceBelongingToAnotherRenter(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	callerRenterID := sharedDomain.NewID()
	otherRenterID := sharedDomain.NewID()

	otherInvoice := &domain.Invoice{
		InvoiceNumber:     "INV-OTHER-001",
		ClientID:          otherRenterID, // NOT the caller
		ClientName:        "Other Renter",
		ClientEmail:       "other@example.com",
		Status:            domain.InvoiceStatusSent,
		Currency:          "XOF",
		OutstandingAmount: sharedDomain.Money{Amount: 50000, Currency: "XOF"},
		Type:              domain.InvoiceTypeRental,
	}
	otherInvoice.ID = sharedDomain.NewID()
	otherInvoice.TenantID = tenantID

	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: callerRenterID}
	invoices := map[sharedDomain.ID]*domain.Invoice{otherInvoice.ID: otherInvoice}
	h := newRenterPaymentTestHandler(identity, invoices, &MockPaymentRepository{})
	router := newRenterPaymentTestRouter(h, tenantID, userID)

	body := `{"provider":"wave","phone":"+221700000000","invoice_id":"` + otherInvoice.ID.String() + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/renters/me/payments", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for another renter's invoice, got %d: %s", w.Code, w.Body.String())
	}
}

func TestInitiateMyPayment_RejectsUnknownInvoice(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	callerRenterID := sharedDomain.NewID()

	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: callerRenterID}
	h := newRenterPaymentTestHandler(identity, map[sharedDomain.ID]*domain.Invoice{}, &MockPaymentRepository{})
	router := newRenterPaymentTestRouter(h, tenantID, userID)

	body := `{"provider":"wave","phone":"+221700000000","invoice_id":"` + sharedDomain.NewID().String() + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/renters/me/payments", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown invoice, got %d: %s", w.Code, w.Body.String())
	}
}

func TestInitiateMyPayment_Success_DerivesAmountFromInvoice(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	callerRenterID := sharedDomain.NewID()

	invoice := &domain.Invoice{
		InvoiceNumber:     "INV-MINE-001",
		ClientID:          callerRenterID, // canonical: invoice billing party is the renter-profile id
		ClientName:        "Jane Renter",
		ClientEmail:       "jane@example.com",
		Status:            domain.InvoiceStatusSent,
		Currency:          "XOF",
		OutstandingAmount: sharedDomain.Money{Amount: 75000, Currency: "XOF"},
		Type:              domain.InvoiceTypeRental,
	}
	invoice.ID = sharedDomain.NewID()
	invoice.TenantID = tenantID

	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: callerRenterID}
	invoices := map[sharedDomain.ID]*domain.Invoice{invoice.ID: invoice}
	paymentRepo := &MockPaymentRepository{}
	h := newRenterPaymentTestHandler(identity, invoices, paymentRepo)
	// Enabled-gateways check requires wave to be enabled for the tenant; swap in
	// a credential service that reports wave as enabled+supported.
	h.SetPaymentProviderCredentialService(services.NewPaymentProviderCredentialService(&enabledWaveRepo{tenantID: tenantID}, logger.NewTestDomainLogger()))
	router := newRenterPaymentTestRouter(h, tenantID, userID)

	body := `{"provider":"wave","phone":"+221700000000","invoice_id":"` + invoice.ID.String() + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/renters/me/payments", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var parsed struct {
		Data struct {
			Amount   int64  `json:"amount"`
			Currency string `json:"currency"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if parsed.Data.Amount != 75000 || parsed.Data.Currency != "XOF" {
		t.Fatalf("expected server-derived amount 75000 XOF (from invoice outstanding balance), got %+v", parsed.Data)
	}
}

// TestInitiateMyPayment_SetsContractAndPropertyIDFromInvoice pins the fix for
// the ledger-skip bug: postCompletedPaymentToLedger only posts when the
// payment carries ContractID (resolves the renter account via GetByLeaseID)
// and PropertyID (resolves the owner account) — InitiateMyPayment must derive
// both from the invoice being paid, never leave them nil.
func TestInitiateMyPayment_SetsContractAndPropertyIDFromInvoice(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	callerRenterID := sharedDomain.NewID()
	contractID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	invoice := &domain.Invoice{
		InvoiceNumber:     "INV-MINE-002",
		ClientID:          callerRenterID,
		ClientName:        "Jane Renter",
		ClientEmail:       "jane@example.com",
		Status:            domain.InvoiceStatusSent,
		Currency:          "XOF",
		OutstandingAmount: sharedDomain.Money{Amount: 75000, Currency: "XOF"},
		Type:              domain.InvoiceTypeRental,
		ContractID:        &contractID,
		PropertyID:        &propertyID,
	}
	invoice.ID = sharedDomain.NewID()
	invoice.TenantID = tenantID

	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: callerRenterID}
	invoices := map[sharedDomain.ID]*domain.Invoice{invoice.ID: invoice}
	paymentRepo := &MockPaymentRepository{}
	h := newRenterPaymentTestHandler(identity, invoices, paymentRepo)
	h.SetPaymentProviderCredentialService(services.NewPaymentProviderCredentialService(&enabledWaveRepo{tenantID: tenantID}, logger.NewTestDomainLogger()))
	router := newRenterPaymentTestRouter(h, tenantID, userID)

	body := `{"provider":"wave","phone":"+221700000000","invoice_id":"` + invoice.ID.String() + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/renters/me/payments", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	created := paymentRepo.LastCreated()
	if created == nil {
		t.Fatal("expected InitiatePayment to persist a payment via Create")
	}
	if created.ContractID == nil || *created.ContractID != contractID {
		t.Errorf("expected payment.ContractID %v (from invoice.ContractID), got %v", contractID, created.ContractID)
	}
	if created.PropertyID == nil || *created.PropertyID != propertyID {
		t.Errorf("expected payment.PropertyID %v (from invoice.PropertyID), got %v", propertyID, created.PropertyID)
	}
}

// TestInitiateMyPayment_FallsBackToLeaseIDWhenContractIDUnset covers
// invoice-first invoices, which key the lease under LeaseID rather than
// ContractID.
func TestInitiateMyPayment_FallsBackToLeaseIDWhenContractIDUnset(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	callerRenterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	invoice := &domain.Invoice{
		InvoiceNumber:     "INV-MINE-003",
		ClientID:          callerRenterID,
		ClientName:        "Jane Renter",
		ClientEmail:       "jane@example.com",
		Status:            domain.InvoiceStatusSent,
		Currency:          "XOF",
		OutstandingAmount: sharedDomain.Money{Amount: 75000, Currency: "XOF"},
		Type:              domain.InvoiceTypeRental,
		ContractID:        nil,
		LeaseID:           &leaseID,
		PropertyID:        &propertyID,
	}
	invoice.ID = sharedDomain.NewID()
	invoice.TenantID = tenantID

	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: callerRenterID}
	invoices := map[sharedDomain.ID]*domain.Invoice{invoice.ID: invoice}
	paymentRepo := &MockPaymentRepository{}
	h := newRenterPaymentTestHandler(identity, invoices, paymentRepo)
	h.SetPaymentProviderCredentialService(services.NewPaymentProviderCredentialService(&enabledWaveRepo{tenantID: tenantID}, logger.NewTestDomainLogger()))
	router := newRenterPaymentTestRouter(h, tenantID, userID)

	body := `{"provider":"wave","phone":"+221700000000","invoice_id":"` + invoice.ID.String() + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/renters/me/payments", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	created := paymentRepo.LastCreated()
	if created == nil {
		t.Fatal("expected InitiatePayment to persist a payment via Create")
	}
	if created.ContractID == nil || *created.ContractID != leaseID {
		t.Errorf("expected payment.ContractID to fall back to invoice.LeaseID %v, got %v", leaseID, created.ContractID)
	}
}

// enabledWaveRepo reports wave as the tenant's sole enabled, supported gateway.
type enabledWaveRepo struct {
	tenantID sharedDomain.ID
}

func (r *enabledWaveRepo) GetEnabled(context.Context, sharedDomain.ID, domain.PaymentProvider, domain.ProviderEnvironment) (*domain.PaymentProviderCredential, error) {
	return nil, domain.ErrProviderNotConfigured
}
func (r *enabledWaveRepo) Upsert(context.Context, *domain.PaymentProviderCredential) error {
	return nil
}
func (r *enabledWaveRepo) List(_ context.Context, tenantID sharedDomain.ID) ([]*domain.PaymentProviderCredential, error) {
	if tenantID != r.tenantID {
		return nil, nil
	}
	return []*domain.PaymentProviderCredential{
		{Provider: domain.PaymentProviderWave, Environment: domain.ProviderEnvironmentSandbox, Enabled: true},
	}, nil
}
func (r *enabledWaveRepo) Disable(context.Context, sharedDomain.ID, domain.PaymentProvider, domain.ProviderEnvironment, sharedDomain.ID) error {
	return nil
}

func TestGetMyPayment_RejectsPaymentBelongingToAnotherRenter(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	callerRenterID := sharedDomain.NewID()
	otherRenterID := sharedDomain.NewID()

	otherInvoice := &domain.Invoice{
		ClientID: otherRenterID,
		Currency: "XOF",
	}
	otherInvoice.ID = sharedDomain.NewID()
	otherInvoice.TenantID = tenantID

	payment := CreateTestPayment(tenantID, sharedDomain.NewID(), sharedDomain.NewID())
	payment.InvoiceID = &otherInvoice.ID

	paymentRepo := &MockPaymentRepository{}
	paymentRepo.SetPayment(payment)

	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: callerRenterID}
	invoices := map[sharedDomain.ID]*domain.Invoice{otherInvoice.ID: otherInvoice}
	h := newRenterPaymentTestHandler(identity, invoices, paymentRepo)
	router := newRenterPaymentTestRouter(h, tenantID, userID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renters/me/payments/"+payment.ID.String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for another renter's payment, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetMyPayment_RejectsPaymentWithNoLinkedInvoice(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	callerRenterID := sharedDomain.NewID()

	// A payment with no InvoiceID was never a renter self-service payment —
	// it can never resolve as "mine", regardless of tenant match.
	payment := CreateTestPayment(tenantID, sharedDomain.NewID(), sharedDomain.NewID())

	paymentRepo := &MockPaymentRepository{}
	paymentRepo.SetPayment(payment)

	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: callerRenterID}
	h := newRenterPaymentTestHandler(identity, map[sharedDomain.ID]*domain.Invoice{}, paymentRepo)
	router := newRenterPaymentTestRouter(h, tenantID, userID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renters/me/payments/"+payment.ID.String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for a payment with no linked invoice, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetMyPayment_Success_OwnPayment(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	callerRenterID := sharedDomain.NewID()

	myInvoice := &domain.Invoice{ClientID: callerRenterID, Currency: "XOF"} // canonical: keyed by renter-profile id
	myInvoice.ID = sharedDomain.NewID()
	myInvoice.TenantID = tenantID

	payment := CreateTestPayment(tenantID, sharedDomain.NewID(), sharedDomain.NewID())
	payment.InvoiceID = &myInvoice.ID

	paymentRepo := &MockPaymentRepository{}
	paymentRepo.SetPayment(payment)

	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: callerRenterID}
	invoices := map[sharedDomain.ID]*domain.Invoice{myInvoice.ID: myInvoice}
	h := newRenterPaymentTestHandler(identity, invoices, paymentRepo)
	router := newRenterPaymentTestRouter(h, tenantID, userID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renters/me/payments/"+payment.ID.String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for the caller's own payment, got %d: %s", w.Code, w.Body.String())
	}
}

func TestNormalizePISPIAlias(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"3FA85F64-5717-4562-B3FC-2C963F66AFA6", "3fa85f64-5717-4562-b3fc-2c963f66afa6", true},
		{"  3fa85f64-5717-4562-b3fc-2c963f66afa6 ", "3fa85f64-5717-4562-b3fc-2c963f66afa6", true},
		{"+225 07 07 12 34 56", "+2250707123456", true},
		{"CI1010010100123456789012345", "", false}, // an account number is refused
		{"", "", false},
		{"not-an-alias", "", false},
	}
	for _, tc := range cases {
		got, ok := normalizePISPIAlias(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("normalizePISPIAlias(%q) = %q, %v; want %q, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestInitiateMyPayment_PISPIRequiresAValidAlias(t *testing.T) {
	tenantID, userID := sharedDomain.NewID(), sharedDomain.NewID()
	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: sharedDomain.NewID()}
	h := newRenterPaymentTestHandler(identity, map[sharedDomain.ID]*domain.Invoice{}, &MockPaymentRepository{})
	router := newRenterPaymentTestRouter(h, tenantID, userID)

	body := `{"provider":"pispi","payer_alias":"CI1010010100123456789012345","invoice_id":"` + sharedDomain.NewID().String() + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/renters/me/payments", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "PISPI_ALIAS_INVALID") {
		t.Fatalf("expected 400 PISPI_ALIAS_INVALID, got %d: %s", w.Code, w.Body.String())
	}
}

func TestInitiateMyPayment_MobileMoneyStillRequiresPhone(t *testing.T) {
	tenantID, userID := sharedDomain.NewID(), sharedDomain.NewID()
	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: sharedDomain.NewID()}
	h := newRenterPaymentTestHandler(identity, map[sharedDomain.ID]*domain.Invoice{}, &MockPaymentRepository{})
	router := newRenterPaymentTestRouter(h, tenantID, userID)

	body := `{"provider":"wave","invoice_id":"` + sharedDomain.NewID().String() + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/renters/me/payments", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 without phone, got %d: %s", w.Code, w.Body.String())
	}
}
