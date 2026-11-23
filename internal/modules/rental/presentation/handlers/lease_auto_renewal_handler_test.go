package handlers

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

// autoRenewalTestLeaseRepo implements rentalDomain.LeaseRepository for testing
type autoRenewalTestLeaseRepo struct {
	leases map[string]*rentalDomain.Lease
}

func newAutoRenewalTestLeaseRepo() *autoRenewalTestLeaseRepo {
	return &autoRenewalTestLeaseRepo{
		leases: make(map[string]*rentalDomain.Lease),
	}
}

func (m *autoRenewalTestLeaseRepo) Create(_ context.Context, lease *rentalDomain.Lease) error {
	m.leases[lease.ID.String()] = lease
	return nil
}

func (m *autoRenewalTestLeaseRepo) GetByID(_ context.Context, id domain.ID) (*rentalDomain.Lease, error) {
	if lease, exists := m.leases[id.String()]; exists {
		return lease, nil
	}
	return nil, fmt.Errorf("lease not found")
}

func (m *autoRenewalTestLeaseRepo) GetByIDWithTenant(_ context.Context, id, tenantID domain.ID) (*rentalDomain.Lease, error) {
	if lease, exists := m.leases[id.String()]; exists {
		if lease.TenantID == tenantID {
			return lease, nil
		}
	}
	return nil, fmt.Errorf("lease not found")
}

func (m *autoRenewalTestLeaseRepo) Update(_ context.Context, lease *rentalDomain.Lease) error {
	if _, exists := m.leases[lease.ID.String()]; exists {
		m.leases[lease.ID.String()] = lease
		return nil
	}
	return fmt.Errorf("lease not found")
}

func (m *autoRenewalTestLeaseRepo) Delete(_ context.Context, id domain.ID) error {
	delete(m.leases, id.String())
	return nil
}

func (m *autoRenewalTestLeaseRepo) FindByLeaseNumber(_ context.Context, leaseNumber string, tenantID domain.ID) (*rentalDomain.Lease, error) {
	for _, lease := range m.leases {
		if lease.LeaseNumber == leaseNumber && lease.TenantID == tenantID {
			return lease, nil
		}
	}
	return nil, fmt.Errorf("lease not found")
}

func (m *autoRenewalTestLeaseRepo) FindByProperty(_ context.Context, propertyID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *autoRenewalTestLeaseRepo) FindByUnit(_ context.Context, unitID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *autoRenewalTestLeaseRepo) FindByTenant(_ context.Context, tenantUserID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *autoRenewalTestLeaseRepo) FindByLandlord(_ context.Context, landlordID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *autoRenewalTestLeaseRepo) FindByStatus(_ context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *autoRenewalTestLeaseRepo) FindActiveLeases(_ context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *autoRenewalTestLeaseRepo) FindExpiringLeases(_ context.Context, withinDays int, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *autoRenewalTestLeaseRepo) FindRenewableLeases(_ context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *autoRenewalTestLeaseRepo) FindByDateRange(_ context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *autoRenewalTestLeaseRepo) FindStartingInDateRange(_ context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *autoRenewalTestLeaseRepo) FindEndingInDateRange(_ context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *autoRenewalTestLeaseRepo) List(_ context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *autoRenewalTestLeaseRepo) ListWithFilters(_ context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters, offset, limit int) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *autoRenewalTestLeaseRepo) Count(_ context.Context, tenantID domain.ID) (int64, error) {
	return 0, nil
}

func (m *autoRenewalTestLeaseRepo) CountWithFilters(_ context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters) (int64, error) {
	return 0, nil
}

func (m *autoRenewalTestLeaseRepo) CountByStatus(_ context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) (int64, error) {
	return 0, nil
}

func (m *autoRenewalTestLeaseRepo) Search(_ context.Context, criteria rentalDomain.LeaseSearchCriteria) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *autoRenewalTestLeaseRepo) UpdateLeaseParty(_ context.Context, party *rentalDomain.LeaseParty) error {
	return nil
}

func (m *autoRenewalTestLeaseRepo) FindActiveByRenterID(_ context.Context, renterID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *autoRenewalTestLeaseRepo) GetLeaseStats(_ context.Context, tenantID domain.ID) (*rentalDomain.LeaseStats, error) {
	return &rentalDomain.LeaseStats{}, nil
}

// setupAutoRenewalHandlerTest creates a gin router with the auto-renewal handler and mock repos
func setupAutoRenewalHandlerTest() (*gin.Engine, *autoRenewalTestLeaseRepo, domain.ID, domain.ID) {
	gin.SetMode(gin.TestMode)

	leaseRepo := newAutoRenewalTestLeaseRepo()

	config := rentalServices.AutoRenewalConfig{
		DefaultRenewalDurationMonths: 12,
		MaxConsecutiveAutoRenewals:   5,
		RequireAgencyConfirmation:    false,
	}

	service := rentalServices.NewLeaseAutoRenewalService(
		leaseRepo,
		nil, // amendmentRepo not needed for opt-out tests
		nil, // leaseService not needed for opt-out tests
		nil, // amendmentService not needed for opt-out tests
		nil, // eventPublisher not needed for tests
		config,
	)
	handler := NewLeaseAutoRenewalHandler(service)

	router := gin.New()

	tenantID := domain.NewID()
	userID := domain.NewID()

	authMiddleware := func(c *gin.Context) {
		c.Set("tenant_id", tenantID.String())
		c.Set("user_id", userID.String())
		c.Next()
	}

	leases := router.Group("/api/v1/rental/leases")
	leases.Use(authMiddleware)
	{
		leases.POST("/:id/opt-out-renewal", handler.OptOutRenewal)
	}

	return router, leaseRepo, tenantID, userID
}

// createAutoRenewableTestLease creates an active lease with auto-renewal enabled
func createAutoRenewableTestLease(repo *autoRenewalTestLeaseRepo, tenantID, userID domain.ID) *rentalDomain.Lease {
	lease := &rentalDomain.Lease{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, userID),
		LeaseNumber:   "LSE-AUTO-001",
		PropertyID:    domain.NewID(),
		StartDate:     time.Now(),
		EndDate:       time.Now().AddDate(1, 0, 0),
		MonthlyRent: domain.Money{
			Amount:   1200.00,
			Currency: "USD",
		},
		Status: rentalDomain.LeaseStatusActive,
		LeaseTerms: rentalDomain.LeaseTerms{
			AutoRenewal:             true,
			RenewalNoticePeriodDays: 30,
			AutoRenewalMode:         "new_lease",
		},
		CreatedBy: userID,
		UpdatedBy: userID,
	}
	repo.Create(context.Background(), lease)
	return lease
}

// TestOptOutRenewal_Success tests successful opt-out of auto-renewal
func TestOptOutRenewal_Success(t *testing.T) {
	router, leaseRepo, tenantID, userID := setupAutoRenewalHandlerTest()

	// Create an active lease with auto-renewal enabled
	lease := createAutoRenewableTestLease(leaseRepo, tenantID, userID)

	reqBody := map[string]interface{}{
		"reason": "Tenant plans to move out at lease end",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/opt-out-renewal", lease.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Auto-renewal disabled", response["message"])

	// Verify auto-renewal was disabled
	updatedLease, _ := leaseRepo.GetByID(context.Background(), lease.ID)
	assert.False(t, updatedLease.LeaseTerms.AutoRenewal)
}

// TestOptOutRenewal_MissingReason tests opt-out without required reason
func TestOptOutRenewal_MissingReason(t *testing.T) {
	router, leaseRepo, tenantID, userID := setupAutoRenewalHandlerTest()

	lease := createAutoRenewableTestLease(leaseRepo, tenantID, userID)

	// Empty body - missing reason
	reqBody := map[string]interface{}{}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/opt-out-renewal", lease.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "reason is required")
}

// TestOptOutRenewal_InvalidLeaseID tests opt-out with malformed lease ID
func TestOptOutRenewal_InvalidLeaseID(t *testing.T) {
	router, _, _, _ := setupAutoRenewalHandlerTest()

	reqBody := map[string]interface{}{
		"reason": "Moving out",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/rental/leases/invalid-uuid/opt-out-renewal", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "Invalid lease ID")
}

// TestOptOutRenewal_LeaseNotFound tests opt-out with non-existent lease
func TestOptOutRenewal_LeaseNotFound(t *testing.T) {
	router, _, _, _ := setupAutoRenewalHandlerTest()

	nonExistentLeaseID := domain.NewID()

	reqBody := map[string]interface{}{
		"reason": "Moving out",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/opt-out-renewal", nonExistentLeaseID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "not found")
}

// TestOptOutRenewal_AutoRenewalNotEnabled tests opt-out when auto-renewal is already disabled
func TestOptOutRenewal_AutoRenewalNotEnabled(t *testing.T) {
	router, leaseRepo, tenantID, userID := setupAutoRenewalHandlerTest()

	// Create a lease without auto-renewal enabled
	lease := &rentalDomain.Lease{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, userID),
		LeaseNumber:   "LSE-MANUAL-001",
		PropertyID:    domain.NewID(),
		StartDate:     time.Now(),
		EndDate:       time.Now().AddDate(1, 0, 0),
		MonthlyRent: domain.Money{
			Amount:   1200.00,
			Currency: "USD",
		},
		Status: rentalDomain.LeaseStatusActive,
		LeaseTerms: rentalDomain.LeaseTerms{
			AutoRenewal: false, // Auto-renewal NOT enabled
		},
		CreatedBy: userID,
		UpdatedBy: userID,
	}
	leaseRepo.Create(context.Background(), lease)

	reqBody := map[string]interface{}{
		"reason": "Moving out",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/opt-out-renewal", lease.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "not enabled")
}

// TestOptOutRenewal_MissingTenantID tests opt-out without tenant_id in context
func TestOptOutRenewal_MissingTenantID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	leaseRepo := newAutoRenewalTestLeaseRepo()

	config := rentalServices.AutoRenewalConfig{
		DefaultRenewalDurationMonths: 12,
		MaxConsecutiveAutoRenewals:   5,
		RequireAgencyConfirmation:    false,
	}

	service := rentalServices.NewLeaseAutoRenewalService(
		leaseRepo,
		nil,
		nil,
		nil,
		nil,
		config,
	)
	handler := NewLeaseAutoRenewalHandler(service)

	router := gin.New()

	tenantID := domain.NewID()
	userID := domain.NewID()

	// Middleware that ONLY sets user_id, not tenant_id
	authMiddleware := func(c *gin.Context) {
		c.Set("user_id", userID.String())
		// Intentionally NOT setting tenant_id
		c.Next()
	}

	leases := router.Group("/api/v1/rental/leases")
	leases.Use(authMiddleware)
	{
		leases.POST("/:id/opt-out-renewal", handler.OptOutRenewal)
	}

	// Create a lease
	lease := createAutoRenewableTestLease(leaseRepo, tenantID, userID)

	reqBody := map[string]interface{}{
		"reason": "Moving out",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/opt-out-renewal", lease.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "Organization not found")
}

// TestOptOutRenewal_ResponseStructure validates the response structure
func TestOptOutRenewal_ResponseStructure(t *testing.T) {
	router, leaseRepo, tenantID, userID := setupAutoRenewalHandlerTest()

	lease := createAutoRenewableTestLease(leaseRepo, tenantID, userID)

	reqBody := map[string]interface{}{
		"reason": "Tenant plans to relocate",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/opt-out-renewal", lease.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// Verify standard response wrapper structure
	assert.NotNil(t, response["message"])
	assert.Equal(t, "Auto-renewal disabled", response["message"])
	// Data field should be nil for this endpoint
	assert.Nil(t, response["data"])
}

// TestOptOutRenewal_InactiveLeaseStatus tests opt-out on a non-active lease
func TestOptOutRenewal_InactiveLeaseStatus(t *testing.T) {
	router, leaseRepo, tenantID, userID := setupAutoRenewalHandlerTest()

	// Create a lease with auto-renewal but in expired status
	lease := &rentalDomain.Lease{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, userID),
		LeaseNumber:   "LSE-EXPIRED-001",
		PropertyID:    domain.NewID(),
		StartDate:     time.Now().AddDate(-2, 0, 0),
		EndDate:       time.Now().AddDate(-1, 0, 0),
		MonthlyRent: domain.Money{
			Amount:   1200.00,
			Currency: "USD",
		},
		Status: rentalDomain.LeaseStatusExpired, // Expired status
		LeaseTerms: rentalDomain.LeaseTerms{
			AutoRenewal: true,
		},
		CreatedBy: userID,
		UpdatedBy: userID,
	}
	leaseRepo.Create(context.Background(), lease)

	reqBody := map[string]interface{}{
		"reason": "Trying to opt out of expired lease",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/opt-out-renewal", lease.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "active")
}

// TestOptOutRenewal_EmptyReason tests opt-out with empty reason string
func TestOptOutRenewal_EmptyReason(t *testing.T) {
	router, leaseRepo, tenantID, userID := setupAutoRenewalHandlerTest()

	lease := createAutoRenewableTestLease(leaseRepo, tenantID, userID)

	// Reason field present but empty
	reqBody := map[string]interface{}{
		"reason": "",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/opt-out-renewal", lease.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "reason is required")
}

// TestOptOutRenewal_MalformedJSON tests opt-out with malformed JSON body
func TestOptOutRenewal_MalformedJSON(t *testing.T) {
	router, leaseRepo, tenantID, userID := setupAutoRenewalHandlerTest()

	lease := createAutoRenewableTestLease(leaseRepo, tenantID, userID)

	// Malformed JSON
	body := bytes.NewBufferString(`{"reason": "Moving out"`)

	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/opt-out-renewal", lease.ID), body)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "Invalid request body")
}
