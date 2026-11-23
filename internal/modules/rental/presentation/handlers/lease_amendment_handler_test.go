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

// amendmentTestLeaseAmendmentRepo implements rentalDomain.LeaseAmendmentRepository for testing
type amendmentTestLeaseAmendmentRepo struct {
	amendments map[string]*rentalDomain.LeaseAmendment
}

func newAmendmentTestLeaseAmendmentRepo() *amendmentTestLeaseAmendmentRepo {
	return &amendmentTestLeaseAmendmentRepo{
		amendments: make(map[string]*rentalDomain.LeaseAmendment),
	}
}

func (m *amendmentTestLeaseAmendmentRepo) Create(_ context.Context, amendment *rentalDomain.LeaseAmendment) error {
	m.amendments[amendment.ID.String()] = amendment
	return nil
}

func (m *amendmentTestLeaseAmendmentRepo) GetByID(_ context.Context, id domain.ID) (*rentalDomain.LeaseAmendment, error) {
	if amd, exists := m.amendments[id.String()]; exists {
		return amd, nil
	}
	return nil, fmt.Errorf("amendment not found")
}

func (m *amendmentTestLeaseAmendmentRepo) GetByIDWithTenant(_ context.Context, id, tenantID domain.ID) (*rentalDomain.LeaseAmendment, error) {
	if amd, exists := m.amendments[id.String()]; exists {
		if amd.TenantID == tenantID {
			return amd, nil
		}
	}
	return nil, fmt.Errorf("amendment not found")
}

func (m *amendmentTestLeaseAmendmentRepo) Update(_ context.Context, amendment *rentalDomain.LeaseAmendment) error {
	if _, exists := m.amendments[amendment.ID.String()]; exists {
		m.amendments[amendment.ID.String()] = amendment
		return nil
	}
	return fmt.Errorf("amendment not found")
}

func (m *amendmentTestLeaseAmendmentRepo) FindByLeaseID(_ context.Context, leaseID, tenantID domain.ID) ([]*rentalDomain.LeaseAmendment, error) {
	result := []*rentalDomain.LeaseAmendment{}
	for _, amd := range m.amendments {
		if amd.LeaseID == leaseID && amd.TenantID == tenantID {
			result = append(result, amd)
		}
	}
	return result, nil
}

func (m *amendmentTestLeaseAmendmentRepo) FindByStatus(_ context.Context, status rentalDomain.AmendmentStatus, tenantID domain.ID) ([]*rentalDomain.LeaseAmendment, error) {
	result := []*rentalDomain.LeaseAmendment{}
	for _, amd := range m.amendments {
		if amd.Status == status && amd.TenantID == tenantID {
			result = append(result, amd)
		}
	}
	return result, nil
}

func (m *amendmentTestLeaseAmendmentRepo) CountByLeaseID(_ context.Context, leaseID, tenantID domain.ID) (int64, error) {
	count := int64(0)
	for _, amd := range m.amendments {
		if amd.LeaseID == leaseID && amd.TenantID == tenantID {
			count++
		}
	}
	return count, nil
}

// amendmentTestLeaseRepo implements rentalDomain.LeaseRepository for testing
type amendmentTestLeaseRepo struct {
	leases map[string]*rentalDomain.Lease
}

func newAmendmentTestLeaseRepo() *amendmentTestLeaseRepo {
	return &amendmentTestLeaseRepo{
		leases: make(map[string]*rentalDomain.Lease),
	}
}

func (m *amendmentTestLeaseRepo) Create(_ context.Context, lease *rentalDomain.Lease) error {
	m.leases[lease.ID.String()] = lease
	return nil
}

func (m *amendmentTestLeaseRepo) GetByID(_ context.Context, id domain.ID) (*rentalDomain.Lease, error) {
	if lease, exists := m.leases[id.String()]; exists {
		return lease, nil
	}
	return nil, fmt.Errorf("lease not found")
}

func (m *amendmentTestLeaseRepo) GetByIDWithTenant(_ context.Context, id, tenantID domain.ID) (*rentalDomain.Lease, error) {
	if lease, exists := m.leases[id.String()]; exists {
		if lease.TenantID == tenantID {
			return lease, nil
		}
	}
	return nil, fmt.Errorf("lease not found")
}

func (m *amendmentTestLeaseRepo) Update(_ context.Context, lease *rentalDomain.Lease) error {
	if _, exists := m.leases[lease.ID.String()]; exists {
		m.leases[lease.ID.String()] = lease
		return nil
	}
	return fmt.Errorf("lease not found")
}

func (m *amendmentTestLeaseRepo) Delete(_ context.Context, id domain.ID) error {
	delete(m.leases, id.String())
	return nil
}

func (m *amendmentTestLeaseRepo) FindByLeaseNumber(_ context.Context, leaseNumber string, tenantID domain.ID) (*rentalDomain.Lease, error) {
	for _, lease := range m.leases {
		if lease.LeaseNumber == leaseNumber && lease.TenantID == tenantID {
			return lease, nil
		}
	}
	return nil, fmt.Errorf("lease not found")
}

func (m *amendmentTestLeaseRepo) FindByProperty(_ context.Context, propertyID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *amendmentTestLeaseRepo) FindByUnit(_ context.Context, unitID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *amendmentTestLeaseRepo) FindByTenant(_ context.Context, tenantUserID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *amendmentTestLeaseRepo) FindByLandlord(_ context.Context, landlordID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *amendmentTestLeaseRepo) FindByStatus(_ context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *amendmentTestLeaseRepo) FindActiveLeases(_ context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *amendmentTestLeaseRepo) FindExpiringLeases(_ context.Context, withinDays int, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *amendmentTestLeaseRepo) FindRenewableLeases(_ context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *amendmentTestLeaseRepo) FindByDateRange(_ context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *amendmentTestLeaseRepo) FindStartingInDateRange(_ context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *amendmentTestLeaseRepo) FindEndingInDateRange(_ context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *amendmentTestLeaseRepo) List(_ context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *amendmentTestLeaseRepo) ListWithFilters(_ context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters, offset, limit int) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *amendmentTestLeaseRepo) Count(_ context.Context, tenantID domain.ID) (int64, error) {
	return 0, nil
}

func (m *amendmentTestLeaseRepo) CountWithFilters(_ context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters) (int64, error) {
	return 0, nil
}

func (m *amendmentTestLeaseRepo) CountByStatus(_ context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) (int64, error) {
	return 0, nil
}

func (m *amendmentTestLeaseRepo) Search(_ context.Context, criteria rentalDomain.LeaseSearchCriteria) ([]*rentalDomain.Lease, error) {
	return []*rentalDomain.Lease{}, nil
}

func (m *amendmentTestLeaseRepo) UpdateLeaseParty(_ context.Context, party *rentalDomain.LeaseParty) error {
	return nil
}

func (m *amendmentTestLeaseRepo) FindActiveByRenterID(_ context.Context, renterID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *amendmentTestLeaseRepo) GetLeaseStats(_ context.Context, tenantID domain.ID) (*rentalDomain.LeaseStats, error) {
	return &rentalDomain.LeaseStats{}, nil
}

// setupAmendmentHandlerTest creates a gin router with the amendment handler and mock repos
func setupAmendmentHandlerTest() (*gin.Engine, *amendmentTestLeaseAmendmentRepo, *amendmentTestLeaseRepo, domain.ID, domain.ID) {
	gin.SetMode(gin.TestMode)

	amendmentRepo := newAmendmentTestLeaseAmendmentRepo()
	leaseRepo := newAmendmentTestLeaseRepo()

	service := rentalServices.NewLeaseAmendmentService(amendmentRepo, leaseRepo, nil)
	handler := NewLeaseAmendmentHandler(service)

	router := gin.New()

	tenantID := domain.NewID()
	userID := domain.NewID()

	authMiddleware := func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Next()
	}

	leases := router.Group("/api/v1/rental/leases")
	leases.Use(authMiddleware)
	{
		leases.POST("/:id/amendments", handler.CreateAmendment)
		leases.GET("/:id/amendments", handler.ListAmendments)
		leases.GET("/:id/amendments/:amendment_id", handler.GetAmendment)
		leases.PATCH("/:id/amendments/:amendment_id", handler.UpdateAmendment)
		leases.POST("/:id/amendments/:amendment_id/approve", handler.ApproveAmendment)
		leases.POST("/:id/amendments/:amendment_id/reject", handler.RejectAmendment)
	}

	return router, amendmentRepo, leaseRepo, tenantID, userID
}

// createTestLease creates an active test lease in the mock repo
func createTestLease(repo *amendmentTestLeaseRepo, tenantID, userID domain.ID) *rentalDomain.Lease {
	lease := &rentalDomain.Lease{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, userID),
		LeaseNumber:   "LSE-001",
		PropertyID:    domain.NewID(),
		StartDate:     time.Now(),
		EndDate:       time.Now().AddDate(1, 0, 0),
		MonthlyRent: domain.Money{
			Amount:   1000.00,
			Currency: "USD",
		},
		Status:    rentalDomain.LeaseStatusActive, // CRITICAL: Must be active for amendments
		CreatedBy: userID,
		UpdatedBy: userID,
	}
	repo.Create(context.Background(), lease)
	return lease
}

// TestCreateAmendment_Success tests successful creation of a lease amendment
func TestCreateAmendment_Success(t *testing.T) {
	router, amendmentRepo, leaseRepo, tenantID, userID := setupAmendmentHandlerTest()

	// Create an active test lease
	lease := createTestLease(leaseRepo, tenantID, userID)

	reqBody := map[string]interface{}{
		"amendment_type": "rent_change",
		"effective_date": "2025-06-01",
		"description":    "Annual rent increase",
		"new_rent": map[string]interface{}{
			"amount":   1100.00,
			"currency": "USD",
		},
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/amendments", lease.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Amendment created", response["message"])
	assert.NotNil(t, response["data"])

	// Verify amendment was created in repo
	assert.Equal(t, 1, len(amendmentRepo.amendments))
}

// TestCreateAmendment_InvalidBody tests creation with invalid request body
func TestCreateAmendment_InvalidBody(t *testing.T) {
	router, _, leaseRepo, tenantID, userID := setupAmendmentHandlerTest()

	lease := createTestLease(leaseRepo, tenantID, userID)

	// Missing required fields
	reqBody := map[string]interface{}{
		"amendment_type": "rent_change",
		// Missing effective_date and description
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/amendments", lease.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "Invalid request body")
}

// TestCreateAmendment_LeaseNotFound tests creation with non-existent lease
func TestCreateAmendment_LeaseNotFound(t *testing.T) {
	router, _, _, _, _ := setupAmendmentHandlerTest()

	nonExistentLeaseID := domain.NewID()

	reqBody := map[string]interface{}{
		"amendment_type": "rent_change",
		"effective_date": "2025-06-01",
		"description":    "Annual rent increase",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/amendments", nonExistentLeaseID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "not found")
}

// TestListAmendments_Success tests successful listing of amendments
func TestListAmendments_Success(t *testing.T) {
	router, amendmentRepo, leaseRepo, tenantID, userID := setupAmendmentHandlerTest()

	lease := createTestLease(leaseRepo, tenantID, userID)

	// Create test amendments directly in repo
	amendment1, _ := rentalDomain.NewLeaseAmendment(
		lease.ID, tenantID, userID,
		rentalDomain.AmendmentTypeRentChange,
		time.Now().AddDate(0, 1, 0),
		"First amendment",
	)
	amendmentRepo.Create(context.Background(), amendment1)

	amendment2, _ := rentalDomain.NewLeaseAmendment(
		lease.ID, tenantID, userID,
		rentalDomain.AmendmentTypeTermExtension,
		time.Now().AddDate(0, 2, 0),
		"Second amendment",
	)
	amendmentRepo.Create(context.Background(), amendment2)

	req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/rental/leases/%s/amendments", lease.ID), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Amendments retrieved", response["message"])

	data := response["data"].([]interface{})
	assert.Equal(t, 2, len(data))
}

// TestListAmendments_EmptyList tests listing with no amendments
func TestListAmendments_EmptyList(t *testing.T) {
	router, _, leaseRepo, tenantID, userID := setupAmendmentHandlerTest()

	lease := createTestLease(leaseRepo, tenantID, userID)

	req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/rental/leases/%s/amendments", lease.ID), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Amendments retrieved", response["message"])

	data := response["data"].([]interface{})
	assert.Equal(t, 0, len(data))
}

// TestGetAmendment_Success tests successful retrieval of a single amendment
func TestGetAmendment_Success(t *testing.T) {
	router, amendmentRepo, leaseRepo, tenantID, userID := setupAmendmentHandlerTest()

	lease := createTestLease(leaseRepo, tenantID, userID)

	amendment, _ := rentalDomain.NewLeaseAmendment(
		lease.ID, tenantID, userID,
		rentalDomain.AmendmentTypeRentChange,
		time.Now().AddDate(0, 1, 0),
		"Test amendment",
	)
	amendmentRepo.Create(context.Background(), amendment)

	req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/rental/leases/%s/amendments/%s", lease.ID, amendment.ID), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Amendment retrieved", response["message"])
	assert.NotNil(t, response["data"])
}

// TestGetAmendment_NotFound tests retrieval of non-existent amendment
func TestGetAmendment_NotFound(t *testing.T) {
	router, _, leaseRepo, tenantID, userID := setupAmendmentHandlerTest()

	lease := createTestLease(leaseRepo, tenantID, userID)
	nonExistentAmendmentID := domain.NewID()

	req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/rental/leases/%s/amendments/%s", lease.ID, nonExistentAmendmentID), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "not found")
}

// TestApproveAmendment_Success tests successful approval of an amendment
func TestApproveAmendment_Success(t *testing.T) {
	router, amendmentRepo, leaseRepo, tenantID, userID := setupAmendmentHandlerTest()

	lease := createTestLease(leaseRepo, tenantID, userID)

	amendment, _ := rentalDomain.NewLeaseAmendment(
		lease.ID, tenantID, userID,
		rentalDomain.AmendmentTypeRentChange,
		time.Now().AddDate(0, 1, 0),
		"Test amendment",
	)
	newRent := domain.Money{Amount: 1100.00, Currency: "USD"}
	amendment.SetRentChange(lease.MonthlyRent, newRent)
	amendmentRepo.Create(context.Background(), amendment)

	reqBody := map[string]interface{}{
		"signed_contract_url": "https://example.com/contract.pdf",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/amendments/%s/approve", lease.ID, amendment.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Amendment approved and applied", response["message"])

	// Verify amendment status was updated
	updatedAmendment, _ := amendmentRepo.GetByID(context.Background(), amendment.ID)
	assert.Equal(t, rentalDomain.AmendmentStatusApproved, updatedAmendment.Status)
	assert.NotNil(t, updatedAmendment.ApprovedBy)
	assert.NotNil(t, updatedAmendment.ApprovedAt)

	// Verify lease was updated with new rent
	updatedLease, _ := leaseRepo.GetByID(context.Background(), lease.ID)
	assert.Equal(t, newRent.Amount, updatedLease.MonthlyRent.Amount)
}

// TestRejectAmendment_Success tests successful rejection of an amendment
func TestRejectAmendment_Success(t *testing.T) {
	router, amendmentRepo, leaseRepo, tenantID, userID := setupAmendmentHandlerTest()

	lease := createTestLease(leaseRepo, tenantID, userID)

	amendment, _ := rentalDomain.NewLeaseAmendment(
		lease.ID, tenantID, userID,
		rentalDomain.AmendmentTypeRentChange,
		time.Now().AddDate(0, 1, 0),
		"Test amendment",
	)
	amendmentRepo.Create(context.Background(), amendment)

	reqBody := map[string]interface{}{
		"reason": "Terms not acceptable",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/amendments/%s/reject", lease.ID, amendment.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "Amendment rejected", response["message"])

	// Verify amendment was rejected
	updatedAmendment, _ := amendmentRepo.GetByID(context.Background(), amendment.ID)
	assert.Equal(t, rentalDomain.AmendmentStatusRejected, updatedAmendment.Status)
	assert.Equal(t, "Terms not acceptable", updatedAmendment.RejectionReason)
	assert.NotNil(t, updatedAmendment.RejectedBy)
	assert.NotNil(t, updatedAmendment.RejectedAt)
}

// TestRejectAmendment_MissingReason tests rejection without required reason
func TestRejectAmendment_MissingReason(t *testing.T) {
	router, amendmentRepo, leaseRepo, tenantID, userID := setupAmendmentHandlerTest()

	lease := createTestLease(leaseRepo, tenantID, userID)

	amendment, _ := rentalDomain.NewLeaseAmendment(
		lease.ID, tenantID, userID,
		rentalDomain.AmendmentTypeRentChange,
		time.Now().AddDate(0, 1, 0),
		"Test amendment",
	)
	amendmentRepo.Create(context.Background(), amendment)

	// Empty body - missing reason
	reqBody := map[string]interface{}{}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/amendments/%s/reject", lease.ID, amendment.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "reason is required")
}

// TestCreateAmendment_InvalidLeaseID tests creation with malformed lease ID
func TestCreateAmendment_InvalidLeaseID(t *testing.T) {
	router, _, _, _, _ := setupAmendmentHandlerTest()

	reqBody := map[string]interface{}{
		"amendment_type": "rent_change",
		"effective_date": "2025-06-01",
		"description":    "Test amendment",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/v1/rental/leases/invalid-uuid/amendments", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "Invalid lease ID")
}

// TestGetAmendment_InvalidAmendmentID tests retrieval with malformed amendment ID
func TestGetAmendment_InvalidAmendmentID(t *testing.T) {
	router, _, leaseRepo, tenantID, userID := setupAmendmentHandlerTest()

	lease := createTestLease(leaseRepo, tenantID, userID)

	req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/rental/leases/%s/amendments/invalid-uuid", lease.ID), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "Invalid amendment ID")
}

// TestCreateAmendment_InvalidDateFormat tests creation with invalid date format
func TestCreateAmendment_InvalidDateFormat(t *testing.T) {
	router, _, leaseRepo, tenantID, userID := setupAmendmentHandlerTest()

	lease := createTestLease(leaseRepo, tenantID, userID)

	reqBody := map[string]interface{}{
		"amendment_type": "rent_change",
		"effective_date": "2025/06/01", // Wrong format
		"description":    "Test amendment",
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/rental/leases/%s/amendments", lease.ID), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"].(string), "Invalid effective_date format")
}

// TestListAmendments_ResponseStructure validates the response structure
func TestListAmendments_ResponseStructure(t *testing.T) {
	router, _, leaseRepo, tenantID, userID := setupAmendmentHandlerTest()

	lease := createTestLease(leaseRepo, tenantID, userID)

	req, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/rental/leases/%s/amendments", lease.ID), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// Verify standard response wrapper structure
	assert.NotNil(t, response["message"])
	assert.NotNil(t, response["data"])
	assert.Equal(t, "Amendments retrieved", response["message"])
}
