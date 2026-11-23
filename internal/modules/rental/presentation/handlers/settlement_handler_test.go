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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// mockLeaseRepository implements rentalDomain.LeaseRepository for tests
type mockLeaseRepository struct {
	leases map[string]*rentalDomain.Lease
}

func (m *mockLeaseRepository) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.Lease, error) {
	if lease, ok := m.leases[id.String()]; ok {
		return lease, nil
	}
	return nil, domain.ErrNotFound
}

// Implement remaining interface methods as no-ops for compilation
func (m *mockLeaseRepository) Create(ctx context.Context, lease *rentalDomain.Lease) error {
	return nil
}
func (m *mockLeaseRepository) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.Lease, error) {
	return m.GetByIDWithTenant(ctx, id, domain.ID{})
}
func (m *mockLeaseRepository) Update(ctx context.Context, lease *rentalDomain.Lease) error {
	return nil
}
func (m *mockLeaseRepository) Delete(ctx context.Context, id domain.ID) error { return nil }
func (m *mockLeaseRepository) FindByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) FindByUnit(ctx context.Context, unitID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) FindByTenant(ctx context.Context, tenantUserID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) FindByLandlord(ctx context.Context, landlordID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) FindByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) FindActiveLeases(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) FindExpiringLeases(ctx context.Context, withinDays int, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) FindRenewableLeases(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) FindByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) FindStartingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) FindEndingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) ListWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters, offset, limit int) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	return 0, nil
}
func (m *mockLeaseRepository) CountWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters) (int64, error) {
	return 0, nil
}
func (m *mockLeaseRepository) CountByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) (int64, error) {
	return 0, nil
}
func (m *mockLeaseRepository) Search(ctx context.Context, criteria rentalDomain.LeaseSearchCriteria) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) UpdateLeaseParty(ctx context.Context, party *rentalDomain.LeaseParty) error {
	return nil
}
func (m *mockLeaseRepository) FindByLeaseNumber(ctx context.Context, leaseNumber string, tenantID domain.ID) (*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) FindActiveByRenterID(ctx context.Context, renterID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) GetLeaseStats(ctx context.Context, tenantID domain.ID) (*rentalDomain.LeaseStats, error) {
	return &rentalDomain.LeaseStats{}, nil
}

// mockRentPaymentRepository implements rentalDomain.RentPaymentRepository for tests
type mockRentPaymentRepository struct {
	payments []*rentalDomain.RentPayment
}

func (m *mockRentPaymentRepository) FindByLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return m.payments, nil
}

// Implement remaining interface methods as no-ops
func (m *mockRentPaymentRepository) Create(ctx context.Context, payment *rentalDomain.RentPayment) error {
	return nil
}
func (m *mockRentPaymentRepository) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) Update(ctx context.Context, payment *rentalDomain.RentPayment) error {
	return nil
}
func (m *mockRentPaymentRepository) Delete(ctx context.Context, id domain.ID) error { return nil }
func (m *mockRentPaymentRepository) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) FindByLeaseAndStatus(ctx context.Context, leaseID domain.ID, status rentalDomain.PaymentStatus, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) FindOverduePayments(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) FindPendingPayments(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) FindPaymentsDueInRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) GetTotalCollected(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (domain.Money, error) {
	return domain.Money{}, nil
}
func (m *mockRentPaymentRepository) GetTotalOutstanding(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (domain.Money, error) {
	return domain.Money{}, nil
}
func (m *mockRentPaymentRepository) GetCollectionRate(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (float64, error) {
	return 0, nil
}
func (m *mockRentPaymentRepository) CreateMultiple(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	return nil
}
func (m *mockRentPaymentRepository) UpdateMultiple(ctx context.Context, payments []*rentalDomain.RentPayment) error {
	return nil
}
func (m *mockRentPaymentRepository) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	return 0, nil
}
func (m *mockRentPaymentRepository) Search(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) SearchCount(ctx context.Context, criteria rentalDomain.PaymentSearchCriteria) (int64, error) {
	return 0, nil
}
func (m *mockRentPaymentRepository) FindByLeaseAndDueDate(ctx context.Context, leaseID domain.ID, dueDate time.Time, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) FindOpeningBalanceByLease(ctx context.Context, leaseID domain.ID, tenantID domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}

func (m *mockRentPaymentRepository) FindFirstPaymentByLease(_ context.Context, _, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) FindRecurringByIndex(_ context.Context, _ domain.ID, _ int, _ string, _ []rentalDomain.PaymentStatus, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) FindOldestUnpaidRecurring(_ context.Context, _ domain.ID, _ string, _ domain.ID) (*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) FindApplicationByReceiptID(_ context.Context, _ domain.ID, _ string, _ domain.ID) ([]rentalDomain.ApplicationLocation, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) GetLeasePaymentSummary(ctx context.Context, leaseID, tenantID domain.ID, from, to time.Time) (*rentalDomain.LeasePaymentSummary, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) UpdatePendingAmounts(ctx context.Context, leaseID, tenantID domain.ID, newAmount domain.Money) error {
	return nil
}
func (m *mockRentPaymentRepository) FindByImportJobID(ctx context.Context, importJobID string, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}
func (m *mockRentPaymentRepository) FindByLedgerStatus(ctx context.Context, ledgerStatus string, tenantID domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

// setupSettlementTest creates a gin test router with the settlement handler
func setupSettlementTest(leaseRepo *mockLeaseRepository, paymentRepo *mockRentPaymentRepository) (*gin.Engine, *SettlementHandler) {
	gin.SetMode(gin.TestMode)

	service := rentalServices.NewSettlementService(leaseRepo, paymentRepo, nil)
	handler := NewSettlementHandler(service)

	router := gin.New()

	// Add auth context middleware for tests
	authMiddleware := func(c *gin.Context) {
		c.Set("tenant_id", domain.NewID())
		c.Set("user_id", domain.NewID())
		c.Next()
	}

	leases := router.Group("/api/v1/rental/leases")
	leases.Use(authMiddleware)
	{
		leases.POST("/:id/settlement/calculate", handler.CalculateSettlement)
		leases.GET("/:id/settlement", handler.GetSettlement)
		leases.POST("/:id/settlement/deductions", handler.AddDeduction)
		leases.POST("/:id/settlement/finalize", handler.FinalizeSettlement)
	}

	return router, handler
}

// createTerminatedLease creates a test lease in terminated status
func createTerminatedLease() *rentalDomain.Lease {
	renterID := domain.NewID()
	termDate := time.Now().AddDate(0, 1, 0)
	reason := "mutual_agreement"

	lease := &rentalDomain.Lease{
		AggregateRoot:     domain.NewAggregateRoot(domain.ID{}, domain.NewID(), domain.NewID()),
		PropertyID:        domain.NewID(),
		RenterID:          &renterID,
		MonthlyRent:       domain.NewMoneyFromMinorUnits(300000, "XOF"),
		SecurityDeposit:   domain.NewMoneyFromMinorUnits(500000, "XOF"),
		StartDate:         time.Now().AddDate(-1, 0, 0),
		EndDate:           time.Now().AddDate(0, 6, 0),
		Status:            rentalDomain.LeaseStatusTerminated,
		TerminationDate:   &termDate,
		TerminationReason: &reason,
		CreatedBy:         domain.NewID(),
		UpdatedBy:         domain.NewID(),
	}
	return lease
}

func TestSettlementHandler_CalculateSettlement_Success(t *testing.T) {
	lease := createTerminatedLease()
	leaseRepo := &mockLeaseRepository{leases: map[string]*rentalDomain.Lease{
		lease.GetID().String(): lease,
	}}
	paymentRepo := &mockRentPaymentRepository{payments: []*rentalDomain.RentPayment{}}

	router, _ := setupSettlementTest(leaseRepo, paymentRepo)

	req, _ := http.NewRequest("POST", "/api/v1/rental/leases/"+lease.GetID().String()+"/settlement/calculate", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Settlement calculated", response["message"])
}

func TestSettlementHandler_CalculateSettlement_LeaseNotFound(t *testing.T) {
	leaseRepo := &mockLeaseRepository{leases: map[string]*rentalDomain.Lease{}}
	paymentRepo := &mockRentPaymentRepository{payments: []*rentalDomain.RentPayment{}}

	router, _ := setupSettlementTest(leaseRepo, paymentRepo)

	req, _ := http.NewRequest("POST", "/api/v1/rental/leases/"+domain.NewID().String()+"/settlement/calculate", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestSettlementHandler_CalculateSettlement_LeaseNotTerminated(t *testing.T) {
	lease := createTerminatedLease()
	lease.Status = rentalDomain.LeaseStatusActive // Not terminated
	leaseRepo := &mockLeaseRepository{leases: map[string]*rentalDomain.Lease{
		lease.GetID().String(): lease,
	}}
	paymentRepo := &mockRentPaymentRepository{payments: []*rentalDomain.RentPayment{}}

	router, _ := setupSettlementTest(leaseRepo, paymentRepo)

	req, _ := http.NewRequest("POST", "/api/v1/rental/leases/"+lease.GetID().String()+"/settlement/calculate", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSettlementHandler_CalculateSettlement_WithExitDate(t *testing.T) {
	lease := createTerminatedLease()
	leaseRepo := &mockLeaseRepository{leases: map[string]*rentalDomain.Lease{
		lease.GetID().String(): lease,
	}}
	paymentRepo := &mockRentPaymentRepository{payments: []*rentalDomain.RentPayment{}}

	router, _ := setupSettlementTest(leaseRepo, paymentRepo)

	body := `{"exit_inventory_date": "2026-03-15"}`
	req, _ := http.NewRequest("POST", "/api/v1/rental/leases/"+lease.GetID().String()+"/settlement/calculate",
		bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSettlementHandler_CalculateSettlement_InvalidExitDate(t *testing.T) {
	lease := createTerminatedLease()
	leaseRepo := &mockLeaseRepository{leases: map[string]*rentalDomain.Lease{
		lease.GetID().String(): lease,
	}}
	paymentRepo := &mockRentPaymentRepository{payments: []*rentalDomain.RentPayment{}}

	router, _ := setupSettlementTest(leaseRepo, paymentRepo)

	body := `{"exit_inventory_date": "not-a-date"}`
	req, _ := http.NewRequest("POST", "/api/v1/rental/leases/"+lease.GetID().String()+"/settlement/calculate",
		bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSettlementHandler_CalculateSettlement_InvalidLeaseID(t *testing.T) {
	leaseRepo := &mockLeaseRepository{leases: map[string]*rentalDomain.Lease{}}
	paymentRepo := &mockRentPaymentRepository{payments: []*rentalDomain.RentPayment{}}

	router, _ := setupSettlementTest(leaseRepo, paymentRepo)

	req, _ := http.NewRequest("POST", "/api/v1/rental/leases/invalid-id/settlement/calculate", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSettlementHandler_GetSettlement_Success(t *testing.T) {
	lease := createTerminatedLease()
	leaseRepo := &mockLeaseRepository{leases: map[string]*rentalDomain.Lease{
		lease.GetID().String(): lease,
	}}
	paymentRepo := &mockRentPaymentRepository{payments: []*rentalDomain.RentPayment{}}

	router, _ := setupSettlementTest(leaseRepo, paymentRepo)

	req, _ := http.NewRequest("GET", "/api/v1/rental/leases/"+lease.GetID().String()+"/settlement", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Settlement retrieved", response["message"])
}

func TestSettlementHandler_FinalizeSettlement_Success(t *testing.T) {
	lease := createTerminatedLease()
	leaseRepo := &mockLeaseRepository{leases: map[string]*rentalDomain.Lease{
		lease.GetID().String(): lease,
	}}
	paymentRepo := &mockRentPaymentRepository{payments: []*rentalDomain.RentPayment{}}

	router, _ := setupSettlementTest(leaseRepo, paymentRepo)

	req, _ := http.NewRequest("POST", "/api/v1/rental/leases/"+lease.GetID().String()+"/settlement/finalize", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Settlement finalized", response["message"])
}

func TestSettlementHandler_AddDeduction_Success(t *testing.T) {
	lease := createTerminatedLease()
	leaseRepo := &mockLeaseRepository{leases: map[string]*rentalDomain.Lease{
		lease.GetID().String(): lease,
	}}
	paymentRepo := &mockRentPaymentRepository{payments: []*rentalDomain.RentPayment{}}

	router, _ := setupSettlementTest(leaseRepo, paymentRepo)

	body := `{"type": "repair_cost", "description": "Wall repair", "amount": 50000, "currency": "XOF"}`
	req, _ := http.NewRequest("POST", "/api/v1/rental/leases/"+lease.GetID().String()+"/settlement/deductions",
		bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Deduction added", response["message"])
}

func TestSettlementHandler_AddDeduction_MissingFields(t *testing.T) {
	lease := createTerminatedLease()
	leaseRepo := &mockLeaseRepository{leases: map[string]*rentalDomain.Lease{
		lease.GetID().String(): lease,
	}}
	paymentRepo := &mockRentPaymentRepository{payments: []*rentalDomain.RentPayment{}}

	router, _ := setupSettlementTest(leaseRepo, paymentRepo)

	body := `{"type": "repair_cost"}`
	req, _ := http.NewRequest("POST", "/api/v1/rental/leases/"+lease.GetID().String()+"/settlement/deductions",
		bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSettlementHandler_CalculateSettlement_WithOutstandingPayments(t *testing.T) {
	lease := createTerminatedLease()
	leaseRepo := &mockLeaseRepository{leases: map[string]*rentalDomain.Lease{
		lease.GetID().String(): lease,
	}}

	// Create unpaid payment
	unpaidPayment, _ := rentalDomain.NewRentPayment(
		lease.GetID(),
		domain.NewMoneyFromMinorUnits(300000, "XOF"),
		time.Now().AddDate(0, -1, 0),
		domain.NewID(),
		domain.NewID(),
	)

	paymentRepo := &mockRentPaymentRepository{payments: []*rentalDomain.RentPayment{unpaidPayment}}

	router, _ := setupSettlementTest(leaseRepo, paymentRepo)

	req, _ := http.NewRequest("POST", "/api/v1/rental/leases/"+lease.GetID().String()+"/settlement/calculate", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// Should have deductions for unpaid rent
	data := response["data"].(map[string]interface{})
	deductions := data["deductions"].([]interface{})
	assert.NotEmpty(t, deductions, "Should have deductions for unpaid rent")
}

func TestSettlementHandler_NoAuthContext(t *testing.T) {
	leaseRepo := &mockLeaseRepository{leases: map[string]*rentalDomain.Lease{}}
	paymentRepo := &mockRentPaymentRepository{payments: []*rentalDomain.RentPayment{}}

	gin.SetMode(gin.TestMode)
	service := rentalServices.NewSettlementService(leaseRepo, paymentRepo, nil)
	handler := NewSettlementHandler(service)

	router := gin.New()
	// No auth middleware - no tenant_id/user_id set
	router.POST("/api/v1/rental/leases/:id/settlement/calculate", handler.CalculateSettlement)

	req, _ := http.NewRequest("POST", "/api/v1/rental/leases/"+domain.NewID().String()+"/settlement/calculate", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
