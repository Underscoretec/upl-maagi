package handlers

import (
	"context"
	"encoding/json"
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

// summaryCapturingPaymentRepo is an invoice summary reader that captures its
// arguments and answers from a preset summary.
type summaryCapturingPaymentRepo struct {
	capturedLeaseID  domain.ID
	capturedTenantID domain.ID
	capturedFrom     time.Time
	capturedTo       time.Time
	returnSummary    *rentalDomain.LeasePaymentSummary
	returnErr        error
}

func (m *summaryCapturingPaymentRepo) SummaryForLease(
	_ context.Context,
	leaseID, tenantID domain.ID,
	from, to, _ time.Time,
) (rentalServices.LeaseInvoiceSummaryFigures, error) {
	m.capturedLeaseID = leaseID
	m.capturedTenantID = tenantID
	m.capturedFrom = from
	m.capturedTo = to
	if m.returnErr != nil || m.returnSummary == nil {
		return rentalServices.LeaseInvoiceSummaryFigures{}, m.returnErr
	}
	r := m.returnSummary
	return rentalServices.LeaseInvoiceSummaryFigures{
		Billed:          int64(r.TotalDue),
		Collected:       int64(r.TotalPaid),
		BilledToDate:    int64(r.TotalDue),
		CollectedToDate: int64(r.TotalPaid),
		ArrearsDue:      int64(r.TotalArrears),
		ScheduledAhead:  int64(r.TotalOutstanding - r.TotalArrears),
		Expected:        r.PaymentsExpected,
		Received:        r.PaymentsReceived,
		Overdue:         r.PaymentsOverdue,
	}, nil
}

// summaryCapturingLeaseRepo extends mockLeaseRepository so that
// GetByIDWithTenant returns a controllable lease (needed when "from" is empty
// and the service falls back to lease.StartDate).
type summaryCapturingLeaseRepo struct {
	mockLeaseRepository
	returnLease *rentalDomain.Lease
	returnErr   error
}

func (m *summaryCapturingLeaseRepo) GetByIDWithTenant(_ context.Context, _, _ domain.ID) (*rentalDomain.Lease, error) {
	if m.returnErr != nil {
		return nil, m.returnErr
	}
	if m.returnLease != nil {
		return m.returnLease, nil
	}
	return &rentalDomain.Lease{MonthlyRent: domain.Money{Currency: "XOF"}}, nil
}

// setupPaymentSummaryTest wires a gin router for the GetPaymentSummary endpoint.
// It returns the router, the payment repo, and the lease repo so tests can
// inspect captured state.
func setupPaymentSummaryTest(
	leaseRepo *summaryCapturingLeaseRepo,
	paymentRepo *summaryCapturingPaymentRepo,
	tenantID domain.ID,
) *gin.Engine {
	gin.SetMode(gin.TestMode)

	svc := rentalServices.NewLeaseService(leaseRepo, nil, nil, nil, nil).WithInvoiceSummaryReader(paymentRepo)
	handler := NewLeaseHandler(svc)

	router := gin.New()
	authMiddleware := func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", domain.NewID())
		c.Next()
	}

	leases := router.Group("/api/v1/rental/leases")
	leases.Use(authMiddleware)
	{
		leases.GET("/:id/payment-summary", handler.GetPaymentSummary)
	}

	return router
}

// defaultSummary builds a minimal non-nil summary to return from the mock.
func defaultSummary(leaseID domain.ID) *rentalDomain.LeasePaymentSummary {
	return &rentalDomain.LeasePaymentSummary{
		Period:           rentalDomain.PaymentSummaryPeriod{From: "2025-01-01", To: "2025-12-31"},
		TotalDue:         4320000,
		TotalPaid:        3600000,
		TotalArrears:     720000,
		TotalPenalties:   15000,
		TotalOutstanding: 735000,
		CollectionRate:   83.3,
		PaymentsExpected: 12,
		PaymentsReceived: 10,
		PaymentsOverdue:  2,
		Currency:         "XOF",
		Breakdown: &rentalDomain.PaymentBreakdown{
			BaseRent:         350000,
			RecurringCharges: 10000,
			TotalMonthly:     360000,
			Charges:          []rentalDomain.ChargeItem{{Name: "Maintenance", Amount: 10000}},
		},
	}
}

// TestGetPaymentSummary_ExplicitDateRange verifies that from/to query params
// are forwarded correctly to the service and that the response wraps the summary.
func TestGetPaymentSummary_ExplicitDateRange(t *testing.T) {
	tenantID := domain.NewID()
	leaseID := domain.NewID()

	paymentRepo := &summaryCapturingPaymentRepo{
		returnSummary: defaultSummary(leaseID),
	}
	leaseRepo := &summaryCapturingLeaseRepo{}

	router := setupPaymentSummaryTest(leaseRepo, paymentRepo, tenantID)

	req, _ := http.NewRequest("GET",
		"/api/v1/rental/leases/"+leaseID.String()+"/payment-summary?from=2025-01-01&to=2025-12-31",
		nil,
	)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))
	assert.Equal(t, "Payment summary retrieved successfully", resp["message"])

	// Verify the captured date boundaries
	assert.Equal(t, leaseID, paymentRepo.capturedLeaseID)
	assert.Equal(t, tenantID, paymentRepo.capturedTenantID)
	assert.Equal(t, "2025-01-01", paymentRepo.capturedFrom.Format("2006-01-02"))
	assert.Equal(t, "2025-12-31", paymentRepo.capturedTo.Format("2006-01-02"))

	// Verify core fields in the response data
	data, ok := resp["data"].(map[string]interface{})
	require.True(t, ok, "data field should be a map")
	assert.InDelta(t, 4320000.0, data["total_due"], 0.001)
	assert.InDelta(t, 3600000.0, data["total_paid"], 0.001)
	assert.Equal(t, "XOF", data["currency"])
}

// TestGetPaymentSummary_DefaultDateRange verifies that omitting both from and to
// causes the service to look up the lease start_date and use today as to.
func TestGetPaymentSummary_DefaultDateRange(t *testing.T) {
	tenantID := domain.NewID()
	leaseID := domain.NewID()

	leaseStartDate := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)

	returnedLease := &rentalDomain.Lease{}
	returnedLease.ID = leaseID
	returnedLease.StartDate = leaseStartDate

	paymentRepo := &summaryCapturingPaymentRepo{
		returnSummary: &rentalDomain.LeasePaymentSummary{
			Period:   rentalDomain.PaymentSummaryPeriod{From: "2024-03-01", To: time.Now().UTC().Format("2006-01-02")},
			Currency: "XOF",
		},
	}
	leaseRepo := &summaryCapturingLeaseRepo{returnLease: returnedLease}

	router := setupPaymentSummaryTest(leaseRepo, paymentRepo, tenantID)

	req, _ := http.NewRequest("GET",
		"/api/v1/rental/leases/"+leaseID.String()+"/payment-summary",
		nil,
	)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// The from boundary should equal the lease start date.
	assert.Equal(t, "2024-03-01", paymentRepo.capturedFrom.Format("2006-01-02"))
	// The to boundary should be today.
	assert.Equal(t, time.Now().UTC().Format("2006-01-02"), paymentRepo.capturedTo.Format("2006-01-02"))
}

// TestGetPaymentSummary_EmptyResult verifies that a zero-payment summary still
// returns HTTP 200 with a valid envelope (no payments in range is not an error).
func TestGetPaymentSummary_EmptyResult(t *testing.T) {
	tenantID := domain.NewID()
	leaseID := domain.NewID()

	paymentRepo := &summaryCapturingPaymentRepo{
		returnSummary: &rentalDomain.LeasePaymentSummary{
			Period:           rentalDomain.PaymentSummaryPeriod{From: "2025-06-01", To: "2025-06-30"},
			TotalDue:         0,
			TotalPaid:        0,
			TotalArrears:     0,
			TotalPenalties:   0,
			TotalOutstanding: 0,
			CollectionRate:   0,
			PaymentsExpected: 0,
			PaymentsReceived: 0,
			PaymentsOverdue:  0,
			Currency:         "XOF",
		},
	}
	leaseRepo := &summaryCapturingLeaseRepo{}

	router := setupPaymentSummaryTest(leaseRepo, paymentRepo, tenantID)

	req, _ := http.NewRequest("GET",
		"/api/v1/rental/leases/"+leaseID.String()+"/payment-summary?from=2025-06-01&to=2025-06-30",
		nil,
	)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))

	data := resp["data"].(map[string]interface{})
	assert.InDelta(t, 0.0, data["total_due"], 0.001)
	assert.InDelta(t, 0.0, data["collection_rate"], 0.001)
}

// TestGetPaymentSummary_CollectionRateComputation verifies the collection rate
// is correctly reflected in the response payload.
func TestGetPaymentSummary_CollectionRateComputation(t *testing.T) {
	tenantID := domain.NewID()
	leaseID := domain.NewID()

	// 10 / 12 payments received → 83.3 %
	paymentRepo := &summaryCapturingPaymentRepo{
		returnSummary: defaultSummary(leaseID),
	}
	leaseRepo := &summaryCapturingLeaseRepo{}

	router := setupPaymentSummaryTest(leaseRepo, paymentRepo, tenantID)

	req, _ := http.NewRequest("GET",
		"/api/v1/rental/leases/"+leaseID.String()+"/payment-summary?from=2025-01-01&to=2025-12-31",
		nil,
	)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data := resp["data"].(map[string]interface{})
	assert.InDelta(t, 83.33, data["collection_rate"], 0.01)
}

// TestGetPaymentSummary_InvalidLeaseID verifies that a non-UUID lease ID
// produces HTTP 400.
func TestGetPaymentSummary_InvalidLeaseID(t *testing.T) {
	tenantID := domain.NewID()
	paymentRepo := &summaryCapturingPaymentRepo{}
	leaseRepo := &summaryCapturingLeaseRepo{}

	router := setupPaymentSummaryTest(leaseRepo, paymentRepo, tenantID)

	req, _ := http.NewRequest("GET",
		"/api/v1/rental/leases/not-a-uuid/payment-summary",
		nil,
	)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestGetPaymentSummary_InvalidFromDate verifies that a malformed from date
// results in HTTP 500 (the service wraps the error).
func TestGetPaymentSummary_InvalidFromDate(t *testing.T) {
	tenantID := domain.NewID()
	leaseID := domain.NewID()
	paymentRepo := &summaryCapturingPaymentRepo{}
	leaseRepo := &summaryCapturingLeaseRepo{}

	router := setupPaymentSummaryTest(leaseRepo, paymentRepo, tenantID)

	req, _ := http.NewRequest("GET",
		"/api/v1/rental/leases/"+leaseID.String()+"/payment-summary?from=not-a-date",
		nil,
	)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// The service returns a parsing error which the handler maps to 500.
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
