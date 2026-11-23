package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// payment_receipt_handler_test.go — own-scope enforcement + basic behaviour for
// the renter-safe /renters/me/payments/:id/receipt* endpoints. Ownership rules
// mirror GetMyPayment exactly (see payment_renter_handler_test.go): a payment
// with no linked invoice, or one linked to another renter's invoice, can never
// resolve as "mine".

// fakeReceiptRepo is an in-memory domain.ReceiptRepository test double, keyed
// by payment id (mirrors the real repo's one-receipt-per-payment uniqueness).
type fakeReceiptRepo struct {
	byPayment map[sharedDomain.ID]*domain.Receipt
}

func newFakeReceiptRepo() *fakeReceiptRepo {
	return &fakeReceiptRepo{byPayment: map[sharedDomain.ID]*domain.Receipt{}}
}

func (f *fakeReceiptRepo) put(r *domain.Receipt) { f.byPayment[r.PaymentID] = r }

func (f *fakeReceiptRepo) FindByID(_ context.Context, id, _ sharedDomain.ID) (*domain.Receipt, error) {
	for _, r := range f.byPayment {
		if r.ID == id {
			return r, nil
		}
	}
	return nil, nil
}

func (f *fakeReceiptRepo) FindByPaymentID(_ context.Context, paymentID, _ sharedDomain.ID) (*domain.Receipt, error) {
	return f.byPayment[paymentID], nil
}

func (f *fakeReceiptRepo) ListForClient(_ context.Context, _, clientID sharedDomain.ID, _, _ int) ([]*domain.Receipt, int64, error) {
	var out []*domain.Receipt
	for _, r := range f.byPayment {
		if r.ClientID != nil && *r.ClientID == clientID {
			out = append(out, r)
		}
	}
	return out, int64(len(out)), nil
}

func (f *fakeReceiptRepo) SetDocumentID(_ context.Context, receiptID, _, documentID sharedDomain.ID) error {
	for _, r := range f.byPayment {
		if r.ID == receiptID {
			r.DocumentID = &documentID
		}
	}
	return nil
}

// fakeReceiptPDFResolver is a test double for ReceiptPDFResolver: records
// GenerateReceiptDocument calls and serves a fixed PDF payload.
type fakeReceiptPDFResolver struct {
	generateCalls int
	lastSource    sharedDomain.ID
	genErr        error
	docID         sharedDomain.ID
	pdfBytes      []byte
}

func (f *fakeReceiptPDFResolver) GenerateReceiptDocument(_ context.Context, _, _, sourceID sharedDomain.ID) (sharedDomain.ID, error) {
	f.generateCalls++
	f.lastSource = sourceID
	if f.genErr != nil {
		return sharedDomain.ID{}, f.genErr
	}
	return f.docID, nil
}

func (f *fakeReceiptPDFResolver) GetDocumentPDFURL(context.Context, sharedDomain.ID, sharedDomain.ID, time.Duration) (string, error) {
	return "https://example.test/documents/" + f.docID.String(), nil
}

func (f *fakeReceiptPDFResolver) GetDocumentPDF(context.Context, sharedDomain.ID, sharedDomain.ID) ([]byte, error) {
	return f.pdfBytes, nil
}

// newRenterReceiptTestHandler builds a PaymentHandler wired for both the
// renter-safe payment self-service AND receipt endpoints.
func newRenterReceiptTestHandler(
	identity fakeRenterIdentityResolver,
	invoices map[sharedDomain.ID]*domain.Invoice,
	paymentRepo *MockPaymentRepository,
	receiptRepo domain.ReceiptRepository,
	pdf ReceiptPDFResolver,
) *PaymentHandler {
	h := newRenterPaymentTestHandler(identity, invoices, paymentRepo)
	h.SetReceiptSupport(receiptRepo, pdf)
	return h
}

func newRenterReceiptTestRouter(h *PaymentHandler, tenantID, userID sharedDomain.ID) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Next()
	})
	renterMe := r.Group("/api/v1/renters/me")
	renterMe.GET("/payments/:id/receipt", h.GetMyPaymentReceipt)
	renterMe.GET("/payments/:id/receipt/download", h.DownloadMyPaymentReceipt)
	return r
}

// ownReceiptFixture wires a completed, invoice-linked payment owned by the
// caller, plus its issued receipt, and returns everything needed to drive a
// request against it.
func ownReceiptFixture(t *testing.T) (h *PaymentHandler, tenantID, userID sharedDomain.ID, payment *domain.Payment, receipt *domain.Receipt, pdf *fakeReceiptPDFResolver) {
	t.Helper()
	tenantID = sharedDomain.NewID()
	userID = sharedDomain.NewID()
	callerRenterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()

	myInvoice := &domain.Invoice{ClientID: callerRenterID, Currency: "XOF"}
	myInvoice.ID = sharedDomain.NewID()
	myInvoice.TenantID = tenantID

	payment = CreateTestPayment(tenantID, sharedDomain.NewID(), sharedDomain.NewID())
	payment.InvoiceID = &myInvoice.ID
	payment.ContractID = &leaseID
	payment.Status = domain.PaymentStatusCompleted

	receipt = &domain.Receipt{
		ReceiptNumber: "REC-R-1-2026-0001",
		PaymentID:     payment.ID,
		ClientID:      &callerRenterID,
		LeaseID:       &leaseID,
		InvoiceID:     &myInvoice.ID,
		Amount:        payment.Amount,
		PaymentMethod: string(payment.PaymentMethod),
		Provider:      payment.Provider,
		IssuedAt:      time.Now().UTC(),
	}
	receipt.ID = sharedDomain.NewID()
	receipt.TenantID = tenantID

	receiptRepo := newFakeReceiptRepo()
	receiptRepo.put(receipt)
	pdf = &fakeReceiptPDFResolver{docID: sharedDomain.NewID(), pdfBytes: []byte("%PDF-1.4 fake receipt")}

	paymentRepo := &MockPaymentRepository{}
	paymentRepo.SetPayment(payment)

	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: callerRenterID}
	invoices := map[sharedDomain.ID]*domain.Invoice{myInvoice.ID: myInvoice}
	h = newRenterReceiptTestHandler(identity, invoices, paymentRepo, receiptRepo, pdf)
	return h, tenantID, userID, payment, receipt, pdf
}

func TestGetMyPaymentReceipt_RejectsPaymentBelongingToAnotherRenter(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	callerRenterID := sharedDomain.NewID()
	otherRenterID := sharedDomain.NewID()

	otherInvoice := &domain.Invoice{ClientID: otherRenterID, Currency: "XOF"}
	otherInvoice.ID = sharedDomain.NewID()
	otherInvoice.TenantID = tenantID

	payment := CreateTestPayment(tenantID, sharedDomain.NewID(), sharedDomain.NewID())
	payment.InvoiceID = &otherInvoice.ID
	payment.Status = domain.PaymentStatusCompleted

	paymentRepo := &MockPaymentRepository{}
	paymentRepo.SetPayment(payment)

	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: callerRenterID}
	invoices := map[sharedDomain.ID]*domain.Invoice{otherInvoice.ID: otherInvoice}
	receiptRepo := newFakeReceiptRepo()
	h := newRenterReceiptTestHandler(identity, invoices, paymentRepo, receiptRepo, &fakeReceiptPDFResolver{})
	router := newRenterReceiptTestRouter(h, tenantID, userID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renters/me/payments/"+payment.ID.String()+"/receipt", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for another renter's payment, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetMyPaymentReceipt_RejectsPaymentWithNoInvoiceAndNoRenter(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	callerRenterID := sharedDomain.NewID()

	// No invoice and no renter stamped on it: nothing ties it to the caller.
	payment := CreateTestPayment(tenantID, sharedDomain.NewID(), sharedDomain.NewID())
	payment.Status = domain.PaymentStatusCompleted

	paymentRepo := &MockPaymentRepository{}
	paymentRepo.SetPayment(payment)

	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: callerRenterID}
	receiptRepo := newFakeReceiptRepo()
	h := newRenterReceiptTestHandler(identity, map[sharedDomain.ID]*domain.Invoice{}, paymentRepo, receiptRepo, &fakeReceiptPDFResolver{})
	router := newRenterReceiptTestRouter(h, tenantID, userID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renters/me/payments/"+payment.ID.String()+"/receipt", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for a payment with no linked invoice, got %d: %s", w.Code, w.Body.String())
	}
}

// A lease-level payment (toward the account, in advance, or through a payment
// link) has no invoice: the caller owns it through the renter stamped on it, and
// its PDF renders from the payment itself.
func TestDownloadMyPaymentReceipt_LeaseLevelPayment_RendersFromThePayment(t *testing.T) {
	h, tenantID, userID, payment, receipt, pdf := ownReceiptFixture(t)
	renterID := *receipt.ClientID
	payment.InvoiceID = nil
	payment.Metadata = sharedDomain.JSONRaw(`{"renter_id":"` + renterID.String() + `"}`)
	receipt.InvoiceID = nil
	router := newRenterReceiptTestRouter(h, tenantID, userID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renters/me/payments/"+payment.ID.String()+"/receipt/download", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if pdf.lastSource != payment.ID {
		t.Errorf("a payment without invoice must render from the payment id, got %s", pdf.lastSource)
	}
	if receipt.DocumentID == nil || *receipt.DocumentID != pdf.docID {
		t.Errorf("expected the generated document id to be saved on the receipt")
	}

	// Someone else's renter id on the payment: not mine.
	payment.Metadata = sharedDomain.JSONRaw(`{"renter_id":"` + sharedDomain.NewID().String() + `"}`)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/api/v1/renters/me/payments/"+payment.ID.String()+"/receipt", nil))
	if w2.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for another renter's payment, got %d", w2.Code)
	}
}

func TestGetMyPaymentReceipt_RejectsWhenPaymentNotCompleted(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	callerRenterID := sharedDomain.NewID()

	myInvoice := &domain.Invoice{ClientID: callerRenterID, Currency: "XOF"}
	myInvoice.ID = sharedDomain.NewID()
	myInvoice.TenantID = tenantID

	payment := CreateTestPayment(tenantID, sharedDomain.NewID(), sharedDomain.NewID())
	payment.InvoiceID = &myInvoice.ID
	payment.Status = domain.PaymentStatusPending // not yet settled — no receipt should ever exist

	paymentRepo := &MockPaymentRepository{}
	paymentRepo.SetPayment(payment)

	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: callerRenterID}
	invoices := map[sharedDomain.ID]*domain.Invoice{myInvoice.ID: myInvoice}
	receiptRepo := newFakeReceiptRepo()
	h := newRenterReceiptTestHandler(identity, invoices, paymentRepo, receiptRepo, &fakeReceiptPDFResolver{})
	router := newRenterReceiptTestRouter(h, tenantID, userID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renters/me/payments/"+payment.ID.String()+"/receipt", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for a not-yet-completed payment, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetMyPaymentReceipt_Success_OwnPayment(t *testing.T) {
	h, tenantID, userID, payment, receipt, _ := ownReceiptFixture(t)
	router := newRenterReceiptTestRouter(h, tenantID, userID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renters/me/payments/"+payment.ID.String()+"/receipt", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for the caller's own payment, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), receipt.ReceiptNumber) {
		t.Errorf("expected response to include receipt number %q, got %s", receipt.ReceiptNumber, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "download_url") {
		t.Errorf("expected a download_url to be resolved (lease+invoice context present), got %s", w.Body.String())
	}
}

func TestDownloadMyPaymentReceipt_RejectsPaymentBelongingToAnotherRenter(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	callerRenterID := sharedDomain.NewID()
	otherRenterID := sharedDomain.NewID()

	otherInvoice := &domain.Invoice{ClientID: otherRenterID, Currency: "XOF"}
	otherInvoice.ID = sharedDomain.NewID()
	otherInvoice.TenantID = tenantID

	payment := CreateTestPayment(tenantID, sharedDomain.NewID(), sharedDomain.NewID())
	payment.InvoiceID = &otherInvoice.ID
	payment.Status = domain.PaymentStatusCompleted

	paymentRepo := &MockPaymentRepository{}
	paymentRepo.SetPayment(payment)

	identity := fakeRenterIdentityResolver{userID: userID, tenantID: tenantID, renterID: callerRenterID}
	invoices := map[sharedDomain.ID]*domain.Invoice{otherInvoice.ID: otherInvoice}
	receiptRepo := newFakeReceiptRepo()
	h := newRenterReceiptTestHandler(identity, invoices, paymentRepo, receiptRepo, &fakeReceiptPDFResolver{})
	router := newRenterReceiptTestRouter(h, tenantID, userID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renters/me/payments/"+payment.ID.String()+"/receipt/download", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for another renter's payment, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDownloadMyPaymentReceipt_Success_StreamsPDFAndCachesDocumentID(t *testing.T) {
	h, tenantID, userID, payment, receipt, pdf := ownReceiptFixture(t)
	router := newRenterReceiptTestRouter(h, tenantID, userID)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/renters/me/payments/"+payment.ID.String()+"/receipt/download", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if w.Body.String() != string(pdf.pdfBytes) {
		t.Errorf("expected the PDF bytes to be streamed verbatim, got %q", w.Body.String())
	}
	if got := w.Header().Get("Content-Type"); got != "application/pdf" {
		t.Errorf("expected Content-Type application/pdf, got %q", got)
	}
	if pdf.generateCalls != 1 {
		t.Errorf("expected exactly one PDF generation call, got %d", pdf.generateCalls)
	}
	if receipt.DocumentID == nil || *receipt.DocumentID != pdf.docID {
		t.Errorf("expected the generated document id to be cached on the receipt row")
	}

	// A SECOND request must reuse the cached document id — no second generation.
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/renters/me/payments/"+payment.ID.String()+"/receipt/download", nil)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 on second download, got %d: %s", w2.Code, w2.Body.String())
	}
	if pdf.generateCalls != 1 {
		t.Errorf("expected the second download to reuse the cached document (still 1 generation call), got %d", pdf.generateCalls)
	}
}
