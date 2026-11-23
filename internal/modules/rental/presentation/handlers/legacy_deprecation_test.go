package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Minimal mock repositories for legacy deprecation handler tests.
// The handlers call the concrete *services.PaymentService, which in turn
// calls paymentRepo.GetByIDWithTenant and paymentRepo.Update. We wire just
// those two methods; everything else returns zero-value / nil (the service
// never reaches them in these test paths).
// ---------------------------------------------------------------------------

type legacyMockPaymentRepo struct {
	mock.Mock
}

func (m *legacyMockPaymentRepo) Create(ctx context.Context, p *rentalDomain.RentPayment) error {
	return nil
}
func (m *legacyMockPaymentRepo) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RentPayment), args.Error(1)
}
func (m *legacyMockPaymentRepo) Update(ctx context.Context, p *rentalDomain.RentPayment) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}
func (m *legacyMockPaymentRepo) Delete(ctx context.Context, id domain.ID) error { return nil }
func (m *legacyMockPaymentRepo) FindByLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) FindByLeaseAndStatus(ctx context.Context, leaseID domain.ID, status rentalDomain.PaymentStatus, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) FindOverduePayments(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) FindPendingPayments(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) FindPaymentsDueInRange(ctx context.Context, start, end time.Time, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) GetTotalCollected(ctx context.Context, tenantID domain.ID, start, end time.Time) (domain.Money, error) {
	return domain.Money{}, nil
}
func (m *legacyMockPaymentRepo) GetTotalOutstanding(ctx context.Context, tenantID domain.ID, start, end time.Time) (domain.Money, error) {
	return domain.Money{}, nil
}
func (m *legacyMockPaymentRepo) GetCollectionRate(ctx context.Context, tenantID domain.ID, start, end time.Time) (float64, error) {
	return 0, nil
}
func (m *legacyMockPaymentRepo) CreateMultiple(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	return nil
}
func (m *legacyMockPaymentRepo) UpdateMultiple(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	return nil
}
func (m *legacyMockPaymentRepo) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	return 0, nil
}
func (m *legacyMockPaymentRepo) Search(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) SearchCount(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) (int64, error) {
	return 0, nil
}
func (m *legacyMockPaymentRepo) FindByLeaseAndDueDate(ctx context.Context, leaseID domain.ID, dueDate time.Time, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) FindOpeningBalanceByLease(ctx context.Context, leaseID domain.ID, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *legacyMockPaymentRepo) FindFirstPaymentByLease(_ context.Context, _, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) FindRecurringByIndex(_ context.Context, _ domain.ID, _ int, _ string, _ []rentalDomain.PaymentStatus, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) FindOldestUnpaidRecurring(_ context.Context, _ domain.ID, _ string, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) FindApplicationByReceiptID(_ context.Context, _ domain.ID, _ string, _ domain.ID) ([]rentalDomain.ApplicationLocation, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) GetLeasePaymentSummary(ctx context.Context, leaseID, tenantID domain.ID, from, to time.Time) (*rentalDomain.LeasePaymentSummary, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) UpdatePendingAmounts(ctx context.Context, leaseID, tenantID domain.ID, newAmount domain.Money) error {
	return nil
}
func (m *legacyMockPaymentRepo) FindByImportJobID(ctx context.Context, importJobID string, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *legacyMockPaymentRepo) FindByLedgerStatus(ctx context.Context, ledgerStatus string, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

// legacyMockLeaseRepo is a no-op lease repo; the legacy handlers don't exercise lease lookups.
type legacyMockLeaseRepo struct{}

func (m *legacyMockLeaseRepo) Create(ctx context.Context, l *rentalDomain.Lease) error { return nil }
func (m *legacyMockLeaseRepo) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) Update(ctx context.Context, l *rentalDomain.Lease) error { return nil }
func (m *legacyMockLeaseRepo) Delete(ctx context.Context, id domain.ID) error          { return nil }
func (m *legacyMockLeaseRepo) FindByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) FindByUnit(ctx context.Context, unitID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) FindByTenant(ctx context.Context, tenantUserID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) FindByLandlord(ctx context.Context, landlordID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) FindByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) FindActiveLeases(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) FindExpiringLeases(ctx context.Context, withinDays int, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) FindRenewableLeases(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) FindByDateRange(ctx context.Context, start, end time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) FindStartingInDateRange(ctx context.Context, start, end time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) FindEndingInDateRange(ctx context.Context, start, end time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) ListWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters, offset, limit int) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	return 0, nil
}
func (m *legacyMockLeaseRepo) CountWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters) (int64, error) {
	return 0, nil
}
func (m *legacyMockLeaseRepo) CountByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) (int64, error) {
	return 0, nil
}
func (m *legacyMockLeaseRepo) Search(ctx context.Context, criteria rentalDomain.LeaseSearchCriteria) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) UpdateLeaseParty(ctx context.Context, party *rentalDomain.LeaseParty) error {
	return nil
}
func (m *legacyMockLeaseRepo) FindByLeaseNumber(ctx context.Context, leaseNumber string, tenantID domain.ID) (*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) FindActiveByRenterID(ctx context.Context, renterID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *legacyMockLeaseRepo) GetLeaseStats(ctx context.Context, tenantID domain.ID) (*rentalDomain.LeaseStats, error) {
	return &rentalDomain.LeaseStats{}, nil
}

// ---------------------------------------------------------------------------
// Test router helpers
// ---------------------------------------------------------------------------

func setupLegacyPaymentRouter(paymentRepo *legacyMockPaymentRepo) (*gin.Engine, *PaymentHandler) {
	gin.SetMode(gin.TestMode)

	svc := rentalServices.NewPaymentService(paymentRepo, &legacyMockLeaseRepo{})
	handler := NewPaymentHandler(svc)

	router := gin.New()

	// Inject auth context the same way settlement tests do.
	authMiddleware := func(c *gin.Context) {
		c.Set("tenant_id", domain.NewID())
		c.Set("user_id", domain.NewID())
		c.Next()
	}

	payments := router.Group("/api/v1/rental/payments")
	payments.Use(authMiddleware)
	{
		payments.POST("/:id/process", handler.ProcessPayment)
		payments.POST("/:id/late-fee", handler.ApplyLateFee)
		payments.POST("/:id/refund", handler.RefundPayment)
	}

	return router, handler
}

// newPendingPayment builds a RentPayment in Pending status scoped to a known tenant.
func newPendingPayment(tenantID domain.ID) *rentalDomain.RentPayment {
	p, _ := rentalDomain.NewRentPayment(
		domain.NewID(),
		domain.Money{Amount: 100000, Currency: "XOF"},
		time.Now().AddDate(0, 0, -1), // due yesterday
		tenantID,
		domain.NewID(),
	)
	return p
}

// newPaidPayment builds a RentPayment in Paid status (required by RefundPayment).
func newPaidPayment(tenantID domain.ID) *rentalDomain.RentPayment {
	p := newPendingPayment(tenantID)
	_ = p.RecordPayment(
		domain.Money{Amount: 100000, Currency: "XOF"},
		"cash",
		"TXN-TEST-001",
		domain.NewID(),
	)
	return p
}

// assertDeprecationHeaders checks the three RFC 8594 headers required by spec.
func assertDeprecationHeaders(t *testing.T, w *httptest.ResponseRecorder, paymentID string) {
	t.Helper()
	assert.Equal(t, "@1748736000", w.Header().Get("Deprecation"), "Deprecation header must be @1748736000")
	assert.Equal(t, "Fri, 31 Jul 2026 00:00:00 GMT", w.Header().Get("Sunset"), "Sunset header must match spec")
	link := w.Header().Get("Link")
	assert.Contains(t, link, `rel="successor-version"`, "Link header must contain rel=\"successor-version\"")
	assert.Contains(t, link, paymentID, "Link header must contain the payment ID")
}

// ---------------------------------------------------------------------------
// Tests: ProcessPayment
// ---------------------------------------------------------------------------

func TestLegacyProcessPayment_200_WithDeprecationHeaders(t *testing.T) {
	tenantID := domain.NewID()
	payment := newPendingPayment(tenantID)
	paymentID := payment.GetID()

	repo := &legacyMockPaymentRepo{}
	repo.On("GetByIDWithTenant", mock.Anything, paymentID, mock.AnythingOfType("domain.ID")).
		Return(payment, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).
		Return(nil)

	router, _ := setupLegacyPaymentRouter(repo)

	body, _ := json.Marshal(map[string]interface{}{
		"amount_paid":    map[string]interface{}{"amount": int64(100000), "currency": "XOF"},
		"payment_method": "cash",
		"transaction_id": "TXN-DEPR-PROCESS",
	})

	req, _ := http.NewRequest("POST", "/api/v1/rental/payments/"+paymentID.String()+"/process",
		bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code, "expected 200 from legacy ProcessPayment; body: %s", w.Body.String())
	assertDeprecationHeaders(t, w, paymentID.String())

	repo.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// Tests: RefundPayment
// ---------------------------------------------------------------------------

func TestLegacyRefundPayment_200_WithDeprecationHeaders(t *testing.T) {
	tenantID := domain.NewID()
	payment := newPaidPayment(tenantID)
	paymentID := payment.GetID()

	repo := &legacyMockPaymentRepo{}
	repo.On("GetByIDWithTenant", mock.Anything, paymentID, mock.AnythingOfType("domain.ID")).
		Return(payment, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).
		Return(nil)

	router, _ := setupLegacyPaymentRouter(repo)

	body, _ := json.Marshal(map[string]interface{}{
		"refund_amount": map[string]interface{}{"amount": int64(50000), "currency": "XOF"},
		"reason":        "customer request",
	})

	req, _ := http.NewRequest("POST", "/api/v1/rental/payments/"+paymentID.String()+"/refund",
		bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code, "expected 200 from legacy RefundPayment; body: %s", w.Body.String())
	assertDeprecationHeaders(t, w, paymentID.String())

	repo.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// Tests: ApplyLateFee
// ---------------------------------------------------------------------------

func TestLegacyApplyLateFee_200_WithDeprecationHeaders(t *testing.T) {
	tenantID := domain.NewID()
	payment := newPendingPayment(tenantID)
	paymentID := payment.GetID()

	repo := &legacyMockPaymentRepo{}
	repo.On("GetByIDWithTenant", mock.Anything, paymentID, mock.AnythingOfType("domain.ID")).
		Return(payment, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).
		Return(nil)

	router, _ := setupLegacyPaymentRouter(repo)

	body, _ := json.Marshal(map[string]interface{}{
		"late_fee_amount": map[string]interface{}{"amount": int64(5000), "currency": "XOF"},
	})

	req, _ := http.NewRequest("POST", "/api/v1/rental/payments/"+paymentID.String()+"/late-fee",
		bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code, "expected 200 from legacy ApplyLateFee; body: %s", w.Body.String())
	assertDeprecationHeaders(t, w, paymentID.String())

	repo.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// Tests: metric counter increments
// ---------------------------------------------------------------------------

func TestLegacyActionVerbCounter_Increments(t *testing.T) {
	// Read baseline counts before executing handlers so this test is
	// additive-safe regardless of whether other tests ran first.
	processBase := counterValue("process")
	lateFeeBase := counterValue("apply_late_fee")
	refundBase := counterValue("refund")

	// --- process ---
	tenantID := domain.NewID()
	pProcess := newPendingPayment(tenantID)
	repoProcess := &legacyMockPaymentRepo{}
	repoProcess.On("GetByIDWithTenant", mock.Anything, pProcess.GetID(), mock.AnythingOfType("domain.ID")).Return(pProcess, nil)
	repoProcess.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)
	routerProcess, _ := setupLegacyPaymentRouter(repoProcess)
	body, _ := json.Marshal(map[string]interface{}{
		"amount_paid":    map[string]interface{}{"amount": int64(100000), "currency": "XOF"},
		"payment_method": "cash",
		"transaction_id": "TXN-CTR-PROCESS",
	})
	req, _ := http.NewRequest("POST", "/api/v1/rental/payments/"+pProcess.GetID().String()+"/process", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	routerProcess.ServeHTTP(httptest.NewRecorder(), req)

	// --- late-fee ---
	pLateFee := newPendingPayment(tenantID)
	repoLateFee := &legacyMockPaymentRepo{}
	repoLateFee.On("GetByIDWithTenant", mock.Anything, pLateFee.GetID(), mock.AnythingOfType("domain.ID")).Return(pLateFee, nil)
	repoLateFee.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)
	routerLateFee, _ := setupLegacyPaymentRouter(repoLateFee)
	body2, _ := json.Marshal(map[string]interface{}{
		"late_fee_amount": map[string]interface{}{"amount": int64(5000), "currency": "XOF"},
	})
	req2, _ := http.NewRequest("POST", "/api/v1/rental/payments/"+pLateFee.GetID().String()+"/late-fee", bytes.NewBuffer(body2))
	req2.Header.Set("Content-Type", "application/json")
	routerLateFee.ServeHTTP(httptest.NewRecorder(), req2)

	// --- refund ---
	pRefund := newPaidPayment(tenantID)
	repoRefund := &legacyMockPaymentRepo{}
	repoRefund.On("GetByIDWithTenant", mock.Anything, pRefund.GetID(), mock.AnythingOfType("domain.ID")).Return(pRefund, nil)
	repoRefund.On("Update", mock.Anything, mock.AnythingOfType("*domain.RentPayment")).Return(nil)
	routerRefund, _ := setupLegacyPaymentRouter(repoRefund)
	body3, _ := json.Marshal(map[string]interface{}{
		"refund_amount": map[string]interface{}{"amount": int64(50000), "currency": "XOF"},
		"reason":        "test",
	})
	req3, _ := http.NewRequest("POST", "/api/v1/rental/payments/"+pRefund.GetID().String()+"/refund", bytes.NewBuffer(body3))
	req3.Header.Set("Content-Type", "application/json")
	routerRefund.ServeHTTP(httptest.NewRecorder(), req3)

	// Assert each counter moved up by at least 1 from its baseline
	assert.Greater(t, counterValue("process"), processBase,
		"rental_legacy_action_verb_calls_total{action=process} must have incremented")
	assert.Greater(t, counterValue("apply_late_fee"), lateFeeBase,
		"rental_legacy_action_verb_calls_total{action=apply_late_fee} must have incremented")
	assert.Greater(t, counterValue("refund"), refundBase,
		"rental_legacy_action_verb_calls_total{action=refund} must have incremented")
}

// counterValue reads the current float64 value of a prometheus.Counter.
// It uses the dto.Metric Write path which is part of the public API.
func counterValue(action string) float64 {
	c, err := LegacyActionVerbCounter.GetMetricWithLabelValues(action)
	if err != nil {
		return 0
	}
	var m dto.Metric
	if err := c.Write(&m); err != nil {
		return 0
	}
	if m.Counter == nil {
		return 0
	}
	return m.Counter.GetValue()
}
