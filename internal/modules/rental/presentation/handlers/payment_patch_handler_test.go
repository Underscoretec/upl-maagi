package handlers

// Wave 3 — PatchPayment dispatcher handler tests.
//
// Each test uses a real PaymentService backed by in-memory stub repositories so
// that the service's domain logic (Clear / Reverse / ProcessPayment etc.) runs
// end-to-end through the handler without a database. The authz check is bypassed
// (authzService == nil → permissive) unless a test specifically wires a stub.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Minimal in-memory stub for RentPaymentRepository
// ---------------------------------------------------------------------------

type patchTestPaymentRepo struct {
	payments map[string]*rentalDomain.RentPayment
}

func newPatchTestPaymentRepo() *patchTestPaymentRepo {
	return &patchTestPaymentRepo{payments: make(map[string]*rentalDomain.RentPayment)}
}

func (r *patchTestPaymentRepo) Create(_ context.Context, p *rentalDomain.RentPayment) error {
	r.payments[p.ID.String()] = p
	return nil
}
func (r *patchTestPaymentRepo) GetByID(_ context.Context, id domain.ID) (*rentalDomain.RentPayment, error) {
	if p, ok := r.payments[id.String()]; ok {
		return p, nil
	}
	return nil, fmt.Errorf("not found")
}
func (r *patchTestPaymentRepo) Update(_ context.Context, p *rentalDomain.RentPayment) error {
	r.payments[p.ID.String()] = p
	return nil
}
func (r *patchTestPaymentRepo) Delete(_ context.Context, id domain.ID) error {
	delete(r.payments, id.String())
	return nil
}
func (r *patchTestPaymentRepo) GetByIDWithTenant(_ context.Context, id, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return r.GetByID(context.Background(), id)
}
func (r *patchTestPaymentRepo) FindByLease(_ context.Context, _, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (r *patchTestPaymentRepo) FindByLeaseAndStatus(_ context.Context, _ domain.ID, _ rentalDomain.PaymentStatus, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (r *patchTestPaymentRepo) FindByLeaseAndDueDate(_ context.Context, _ domain.ID, _ time.Time, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (r *patchTestPaymentRepo) FindOpeningBalanceByLease(_ context.Context, _, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (r *patchTestPaymentRepo) FindFirstPaymentByLease(_ context.Context, _, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (r *patchTestPaymentRepo) FindRecurringByIndex(_ context.Context, _ domain.ID, _ int, _ string, _ []rentalDomain.PaymentStatus, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (r *patchTestPaymentRepo) FindOldestUnpaidRecurring(_ context.Context, _ domain.ID, _ string, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (r *patchTestPaymentRepo) FindApplicationByReceiptID(_ context.Context, _ domain.ID, _ string, _ domain.ID) ([]rentalDomain.ApplicationLocation, error) {
	return nil, nil
}
func (r *patchTestPaymentRepo) FindOverduePayments(_ context.Context, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (r *patchTestPaymentRepo) FindPendingPayments(_ context.Context, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (r *patchTestPaymentRepo) FindPaymentsDueInRange(_ context.Context, _, _ time.Time, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (r *patchTestPaymentRepo) GetTotalCollected(_ context.Context, _ domain.ID, _, _ time.Time) (domain.Money, error) {
	return domain.Money{}, nil
}
func (r *patchTestPaymentRepo) GetTotalOutstanding(_ context.Context, _ domain.ID, _, _ time.Time) (domain.Money, error) {
	return domain.Money{}, nil
}
func (r *patchTestPaymentRepo) GetCollectionRate(_ context.Context, _ domain.ID, _, _ time.Time) (float64, error) {
	return 0, nil
}
func (r *patchTestPaymentRepo) CreateMultiple(_ context.Context, payments []*rentalDomain.RentPayment) error {
	for _, p := range payments {
		r.payments[p.ID.String()] = p
	}
	return nil
}
func (r *patchTestPaymentRepo) UpdateMultiple(_ context.Context, payments []*rentalDomain.RentPayment) error {
	for _, p := range payments {
		r.payments[p.ID.String()] = p
	}
	return nil
}
func (r *patchTestPaymentRepo) List(_ context.Context, _ domain.ID, _, _ int) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (r *patchTestPaymentRepo) Count(_ context.Context, _ domain.ID) (int64, error) {
	return int64(len(r.payments)), nil
}
func (r *patchTestPaymentRepo) Search(_ context.Context, criteria rentalDomain.PaymentSearchCriteria) ([]*rentalDomain.RentPayment, error) {
	if criteria.ClearanceStatus == nil {
		return nil, nil
	}
	var result []*rentalDomain.RentPayment
	for _, p := range r.payments {
		if p.ClearanceStatus == *criteria.ClearanceStatus {
			result = append(result, p)
		}
	}
	return result, nil
}
func (r *patchTestPaymentRepo) SearchCount(_ context.Context, criteria rentalDomain.PaymentSearchCriteria) (int64, error) {
	if criteria.ClearanceStatus == nil {
		return int64(len(r.payments)), nil
	}
	var count int64
	for _, p := range r.payments {
		if p.ClearanceStatus == *criteria.ClearanceStatus {
			count++
		}
	}
	return count, nil
}
func (r *patchTestPaymentRepo) GetLeasePaymentSummary(_ context.Context, _, _ domain.ID, _, _ time.Time) (*rentalDomain.LeasePaymentSummary, error) {
	return nil, nil
}
func (r *patchTestPaymentRepo) UpdatePendingAmounts(_ context.Context, _, _ domain.ID, _ domain.Money) error {
	return nil
}
func (r *patchTestPaymentRepo) FindByImportJobID(_ context.Context, _ string, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (r *patchTestPaymentRepo) FindByLedgerStatus(_ context.Context, _ string, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// Minimal in-memory stub for LeaseRepository (required by NewPaymentService)
// ---------------------------------------------------------------------------

type patchTestLeaseRepo struct{}

func (r *patchTestLeaseRepo) Create(_ context.Context, _ *rentalDomain.Lease) error { return nil }
func (r *patchTestLeaseRepo) GetByID(_ context.Context, _ domain.ID) (*rentalDomain.Lease, error) {
	return nil, fmt.Errorf("not found")
}
func (r *patchTestLeaseRepo) Update(_ context.Context, _ *rentalDomain.Lease) error { return nil }
func (r *patchTestLeaseRepo) Delete(_ context.Context, _ domain.ID) error           { return nil }
func (r *patchTestLeaseRepo) GetByIDWithTenant(_ context.Context, _, _ domain.ID) (*rentalDomain.Lease, error) {
	return nil, fmt.Errorf("not found")
}
func (r *patchTestLeaseRepo) FindByLeaseNumber(_ context.Context, _ string, _ domain.ID) (*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) FindByProperty(_ context.Context, _, _ domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) FindByUnit(_ context.Context, _, _ domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) FindByTenant(_ context.Context, _, _ domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) FindByLandlord(_ context.Context, _, _ domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) FindByStatus(_ context.Context, _ rentalDomain.LeaseStatus, _ domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) FindActiveLeases(_ context.Context, _ domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) FindExpiringLeases(_ context.Context, _ int, _ domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) FindRenewableLeases(_ context.Context, _ domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) FindByDateRange(_ context.Context, _, _ time.Time, _ domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) FindStartingInDateRange(_ context.Context, _, _ time.Time, _ domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) FindEndingInDateRange(_ context.Context, _, _ time.Time, _ domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) List(_ context.Context, _ domain.ID, _, _ int) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) ListWithFilters(_ context.Context, _ domain.ID, _ *rentalDomain.LeaseListFilters, _, _ int) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) Count(_ context.Context, _ domain.ID) (int64, error) { return 0, nil }
func (r *patchTestLeaseRepo) CountWithFilters(_ context.Context, _ domain.ID, _ *rentalDomain.LeaseListFilters) (int64, error) {
	return 0, nil
}
func (r *patchTestLeaseRepo) CountByStatus(_ context.Context, _ rentalDomain.LeaseStatus, _ domain.ID) (int64, error) {
	return 0, nil
}
func (r *patchTestLeaseRepo) Search(_ context.Context, _ rentalDomain.LeaseSearchCriteria) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) AddLeaseParty(_ context.Context, _ *rentalDomain.LeaseParty) error {
	return nil
}
func (r *patchTestLeaseRepo) GetLeaseParties(_ context.Context, _, _ domain.ID) ([]*rentalDomain.LeaseParty, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) GetLeaseParty(_ context.Context, _, _ domain.ID) (*rentalDomain.LeaseParty, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) UpdateLeaseParty(_ context.Context, _ *rentalDomain.LeaseParty) error {
	return nil
}
func (r *patchTestLeaseRepo) RemoveLeaseParty(_ context.Context, _, _ domain.ID) error { return nil }
func (r *patchTestLeaseRepo) FindActiveByRenterID(_ context.Context, _, _ domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (r *patchTestLeaseRepo) GetLeaseStats(_ context.Context, _ domain.ID) (*rentalDomain.LeaseStats, error) {
	return &rentalDomain.LeaseStats{}, nil
}

// ---------------------------------------------------------------------------
// Test setup helper
// ---------------------------------------------------------------------------

// setupPatchPaymentTest creates a PaymentHandler backed by in-memory repos and
// returns the router, payment repo stub, tenantID, and userID.
func setupPatchPaymentTest(t *testing.T) (*gin.Engine, *patchTestPaymentRepo, domain.ID, domain.ID) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	paymentRepo := newPatchTestPaymentRepo()
	leaseRepo := &patchTestLeaseRepo{}

	svc := rentalServices.NewPaymentService(paymentRepo, leaseRepo)
	handler := NewPaymentHandler(svc)

	tenantID := domain.NewID()
	userID := domain.NewID()

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Next()
	})
	router.PATCH("/api/v1/rental/payments/:id", handler.PatchPayment)
	router.GET("/api/v1/rental/payments", handler.ListPayments)

	return router, paymentRepo, tenantID, userID
}

// makePendingPayment inserts a payment in pending_clearance state into the stub repo.
func makePendingPayment(t *testing.T, repo *patchTestPaymentRepo, tenantID domain.ID) *rentalDomain.RentPayment {
	t.Helper()
	leaseID := domain.NewID()
	creatorID := domain.NewID()
	amountDue := domain.Money{Amount: 100000, Currency: "XOF"}
	p, err := rentalDomain.NewRentPayment(leaseID, amountDue, time.Now().Add(30*24*time.Hour), tenantID, creatorID)
	require.NoError(t, err)

	// Simulate async record (ProcessPayment async path)
	err = p.MarkPendingClearance()
	require.NoError(t, err)

	require.NoError(t, repo.Create(context.Background(), p))
	return p
}

// makeClearedPayment inserts a payment in cleared state.
func makeClearedPayment(t *testing.T, repo *patchTestPaymentRepo, tenantID domain.ID) *rentalDomain.RentPayment {
	t.Helper()
	leaseID := domain.NewID()
	creatorID := domain.NewID()
	amountDue := domain.Money{Amount: 50000, Currency: "XOF"}
	p, err := rentalDomain.NewRentPayment(leaseID, amountDue, time.Now().Add(30*24*time.Hour), tenantID, creatorID)
	require.NoError(t, err)
	// Domain default is cleared — no further mutation needed
	require.NoError(t, repo.Create(context.Background(), p))
	return p
}

// patchJSON performs a PATCH request with the given body map.
func patchJSON(t *testing.T, router *gin.Engine, url string, body map[string]interface{}) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPatch, url, bytes.NewBuffer(b))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestPatchPayment_ClearAction_200(t *testing.T) {
	router, repo, tenantID, _ := setupPatchPaymentTest(t)
	payment := makePendingPayment(t, repo, tenantID)

	w := patchJSON(t, router, "/api/v1/rental/payments/"+payment.ID.String(), map[string]interface{}{
		"action":              "clear",
		"clearance_reference": "BANK-REF-001",
		"notes":               "Confirmed by bank statement",
	})

	assert.Equal(t, http.StatusOK, w.Code, "response body: %s", w.Body.String())

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))

	// Verify domain state changed
	updated, err := repo.GetByIDWithTenant(context.Background(), payment.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, rentalDomain.ClearanceStatusCleared, updated.ClearanceStatus)
	assert.Equal(t, "BANK-REF-001", updated.ClearanceReference)
}

func TestPatchPayment_ReverseAction_200(t *testing.T) {
	router, repo, tenantID, _ := setupPatchPaymentTest(t)
	payment := makePendingPayment(t, repo, tenantID)

	w := patchJSON(t, router, "/api/v1/rental/payments/"+payment.ID.String(), map[string]interface{}{
		"action": "reverse",
		"reason": "cheque bounced",
	})

	assert.Equal(t, http.StatusOK, w.Code, "response body: %s", w.Body.String())

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))

	updated, err := repo.GetByIDWithTenant(context.Background(), payment.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, rentalDomain.ClearanceStatusReversed, updated.ClearanceStatus)
}

func TestPatchPayment_ProcessAction_200_DelegatesToProcessPayment(t *testing.T) {
	router, repo, tenantID, _ := setupPatchPaymentTest(t)

	// Create a plain (unpaid) payment — default cleared status, no amount paid yet
	leaseID := domain.NewID()
	creatorID := domain.NewID()
	amountDue := domain.Money{Amount: 75000, Currency: "XOF"}
	payment, err := rentalDomain.NewRentPayment(leaseID, amountDue, time.Now().Add(30*24*time.Hour), tenantID, creatorID)
	require.NoError(t, err)
	// Reset to pending (unpaid)
	payment.Status = rentalDomain.PaymentStatusPending
	payment.AmountPaid = domain.Money{Amount: 0, Currency: "XOF"}
	require.NoError(t, repo.Create(context.Background(), payment))

	w := patchJSON(t, router, "/api/v1/rental/payments/"+payment.ID.String(), map[string]interface{}{
		"action":         "process",
		"amount":         int64(75000),
		"currency":       "XOF",
		"payment_method": "cash",
		"reference":      "RECEIPT-99",
	})

	assert.Equal(t, http.StatusOK, w.Code, "response body: %s", w.Body.String())

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))
}

// TestPatchPayment_ProcessAction_AcceptsValidOverpaymentPolicy — Phase 3
// edge guard: a valid overpayment_policy value passes the body validation
// and reaches the dispatch path (response 200, same as without the field).
// Uses a fresh payment per subtest so each one starts from PENDING.
func TestPatchPayment_ProcessAction_AcceptsValidOverpaymentPolicy(t *testing.T) {
	router, repo, tenantID, _ := setupPatchPaymentTest(t)

	for _, policy := range []string{"apply-to-next", "hold-as-credit"} {
		t.Run(policy, func(t *testing.T) {
			leaseID := domain.NewID()
			creatorID := domain.NewID()
			amountDue := domain.Money{Amount: 75000, Currency: "XOF"}
			payment, err := rentalDomain.NewRentPayment(leaseID, amountDue, time.Now().Add(30*24*time.Hour), tenantID, creatorID)
			require.NoError(t, err)
			payment.Status = rentalDomain.PaymentStatusPending
			payment.AmountPaid = domain.Money{Amount: 0, Currency: "XOF"}
			require.NoError(t, repo.Create(context.Background(), payment))

			w := patchJSON(t, router, "/api/v1/rental/payments/"+payment.ID.String(), map[string]interface{}{
				"action":             "process",
				"amount":             int64(75000),
				"currency":           "XOF",
				"payment_method":     "cash",
				"reference":          "RECEIPT-OP-" + policy,
				"overpayment_policy": policy,
			})
			assert.Equal(t, http.StatusOK, w.Code, "response body: %s", w.Body.String())
		})
	}
}

// TestPatchPayment_ProcessAction_RejectsInvalidOverpaymentPolicy — Phase 3
// edge guard: an unknown policy value is rejected at the HTTP edge with
// the documented error code before any service is touched.
func TestPatchPayment_ProcessAction_RejectsInvalidOverpaymentPolicy(t *testing.T) {
	router, repo, tenantID, _ := setupPatchPaymentTest(t)

	leaseID := domain.NewID()
	creatorID := domain.NewID()
	amountDue := domain.Money{Amount: 75000, Currency: "XOF"}
	payment, err := rentalDomain.NewRentPayment(leaseID, amountDue, time.Now().Add(30*24*time.Hour), tenantID, creatorID)
	require.NoError(t, err)
	payment.Status = rentalDomain.PaymentStatusPending
	require.NoError(t, repo.Create(context.Background(), payment))

	w := patchJSON(t, router, "/api/v1/rental/payments/"+payment.ID.String(), map[string]interface{}{
		"action":             "process",
		"amount":             int64(75000),
		"currency":           "XOF",
		"payment_method":     "cash",
		"reference":          "RECEIPT-BAD",
		"overpayment_policy": "refund-the-renter",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code, "response body: %s", w.Body.String())
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "INVALID_OVERPAYMENT_POLICY", resp["code"], "expected INVALID_OVERPAYMENT_POLICY error code, got %v", resp["code"])
}

func TestPatchPayment_RefundAction_200(t *testing.T) {
	router, repo, tenantID, _ := setupPatchPaymentTest(t)
	payment := makeClearedPayment(t, repo, tenantID)
	// Set a non-zero AmountPaid so Refund has something to work with
	payment.AmountPaid = domain.Money{Amount: 50000, Currency: "XOF"}
	payment.Status = rentalDomain.PaymentStatusPaid
	require.NoError(t, repo.Update(context.Background(), payment))

	w := patchJSON(t, router, "/api/v1/rental/payments/"+payment.ID.String(), map[string]interface{}{
		"action":        "refund",
		"refund_amount": int64(25000),
		"currency":      "XOF",
		"reason":        "partial refund",
	})

	assert.Equal(t, http.StatusOK, w.Code, "response body: %s", w.Body.String())

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))
}

func TestPatchPayment_ApplyLateFeeAction_200(t *testing.T) {
	router, repo, tenantID, _ := setupPatchPaymentTest(t)
	leaseID := domain.NewID()
	creatorID := domain.NewID()
	amountDue := domain.Money{Amount: 60000, Currency: "XOF"}
	payment, err := rentalDomain.NewRentPayment(leaseID, amountDue, time.Now().Add(-10*24*time.Hour), tenantID, creatorID)
	require.NoError(t, err)
	payment.Status = rentalDomain.PaymentStatusOverdue
	require.NoError(t, repo.Create(context.Background(), payment))

	w := patchJSON(t, router, "/api/v1/rental/payments/"+payment.ID.String(), map[string]interface{}{
		"action":          "apply_late_fee",
		"late_fee_amount": int64(3000),
		"currency":        "XOF",
	})

	assert.Equal(t, http.StatusOK, w.Code, "response body: %s", w.Body.String())

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))
}

func TestPatchPayment_UnknownAction_400_UNKNOWN_ACTION(t *testing.T) {
	router, _, _, _ := setupPatchPaymentTest(t)
	// Use a random payment ID — action is rejected before lookup
	fakeID := domain.NewID()

	w := patchJSON(t, router, "/api/v1/rental/payments/"+fakeID.String(), map[string]interface{}{
		"action": "fly_to_the_moon",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "UNKNOWN_ACTION", resp["code"])
}

func TestPatchPayment_MissingAction_400_NOT_IMPLEMENTED(t *testing.T) {
	router, _, _, _ := setupPatchPaymentTest(t)
	fakeID := domain.NewID()

	w := patchJSON(t, router, "/api/v1/rental/payments/"+fakeID.String(), map[string]interface{}{
		// action intentionally omitted
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "NOT_IMPLEMENTED", resp["code"])
}

func TestPatchPayment_MixesActionAndEditFields_400_BODY_MIXES_TRANSITION_AND_EDIT(t *testing.T) {
	router, _, _, _ := setupPatchPaymentTest(t)
	fakeID := domain.NewID()

	// action == "clear" but also includes "reason" (a reverse-only field) and
	// "amount" (a process-only field) — that's a mixed body
	w := patchJSON(t, router, "/api/v1/rental/payments/"+fakeID.String(), map[string]interface{}{
		"action":              "clear",
		"clearance_reference": "BANK-001",
		"reason":              "this doesn't belong in clear",
		"amount":              int64(5000),
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "BODY_MIXES_TRANSITION_AND_EDIT", resp["code"])
}

func TestPatchPayment_StatementAlreadySuperseded_409(t *testing.T) {
	router, repo, tenantID, _ := setupPatchPaymentTest(t)
	// Insert a payment that is already reversed — Reverse will return
	// ErrPaymentAlreadyReversed (409).
	leaseID := domain.NewID()
	creatorID := domain.NewID()
	amountDue := domain.Money{Amount: 40000, Currency: "XOF"}
	payment, err := rentalDomain.NewRentPayment(leaseID, amountDue, time.Now().Add(30*24*time.Hour), tenantID, creatorID)
	require.NoError(t, err)

	// Mark as pending then reverse it so it's in reversed state
	require.NoError(t, payment.MarkPendingClearance())
	_, err = payment.Reverse(time.Now(), "first reversal", creatorID)
	require.NoError(t, err)
	require.NoError(t, repo.Create(context.Background(), payment))

	// Now try to reverse again — should get 409
	w := patchJSON(t, router, "/api/v1/rental/payments/"+payment.ID.String(), map[string]interface{}{
		"action": "reverse",
		"reason": "second reversal attempt",
	})

	assert.Equal(t, http.StatusConflict, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "PAYMENT_ALREADY_REVERSED", resp["code"])
}

func TestPatchPayment_FilterByClearanceStatus_PassesThrough(t *testing.T) {
	router, repo, tenantID, _ := setupPatchPaymentTest(t)

	// Seed one pending and one cleared payment
	pending := makePendingPayment(t, repo, tenantID)
	_ = pending
	cleared := makeClearedPayment(t, repo, tenantID)
	_ = cleared

	// Query with clearance_status=pending
	req, err := http.NewRequest(http.MethodGet, "/api/v1/rental/payments?clearance_status=pending", nil)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code, "response body: %s", w.Body.String())

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	// Response structure: { "success": true, "data": { "items": [...], "total": N, ... } }
	data, ok := resp["data"]
	require.True(t, ok, "response should have data field")
	dataMap, ok := data.(map[string]interface{})
	require.True(t, ok, "data should be an object")
	items, ok := dataMap["items"]
	require.True(t, ok, "data should have items field")
	itemList, ok := items.([]interface{})
	assert.True(t, ok, "items should be a list")
	assert.Len(t, itemList, 1, "should return exactly 1 pending payment")

	// Query with invalid clearance_status
	req2, err := http.NewRequest(http.MethodGet, "/api/v1/rental/payments?clearance_status=bogus", nil)
	require.NoError(t, err)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusBadRequest, w2.Code)
}
