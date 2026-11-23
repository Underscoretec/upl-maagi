package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// mockVendorService is a hand-written mock of services.VendorServiceInterface.
type mockVendorService struct {
	vendor    *domain.Vendor
	vendors   []*domain.Vendor
	total     int64
	account   *domain.VendorAccount
	expenses  []*domain.Expense
	expTotal  int64
	err       error
}

func (m *mockVendorService) Create(_ context.Context, _ services.CreateVendorRequest, _, _ sharedDomain.ID) (*domain.Vendor, error) {
	return m.vendor, m.err
}
func (m *mockVendorService) Update(_ context.Context, _ sharedDomain.ID, _ services.UpdateVendorRequest, _, _ sharedDomain.ID) (*domain.Vendor, error) {
	return m.vendor, m.err
}
func (m *mockVendorService) GetByID(_ context.Context, _, _ sharedDomain.ID) (*domain.Vendor, error) {
	return m.vendor, m.err
}
func (m *mockVendorService) List(_ context.Context, _ sharedDomain.ID, _ domain.VendorFilter, _, _ int) ([]*domain.Vendor, int64, error) {
	return m.vendors, m.total, m.err
}
func (m *mockVendorService) GetAccount(_ context.Context, _, _ sharedDomain.ID) (*domain.VendorAccount, error) {
	return m.account, m.err
}
func (m *mockVendorService) GetExpenses(_ context.Context, _, _ sharedDomain.ID, _, _ int) ([]*domain.Expense, int64, error) {
	return m.expenses, m.expTotal, m.err
}
func (m *mockVendorService) GetPayablesAgingReport(_ context.Context, _ sharedDomain.ID, _ time.Time) (*domain.VendorAgingReport, error) {
	return nil, m.err
}

func testVendor(tenantID, createdBy sharedDomain.ID) *domain.Vendor {
	v, _ := domain.NewVendor(tenantID, createdBy, domain.VendorKindUtility, "Test Vendor")
	return v
}

func testVendorAccount(tenantID, vendorID, createdBy sharedDomain.ID) *domain.VendorAccount {
	a, _ := domain.NewVendorAccount(tenantID, vendorID, "XOF", createdBy)
	return a
}

func setupVendorRouter(svc services.VendorServiceInterface, tenantID, userID sharedDomain.ID, withAuth bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewVendorHandler(svc)

	api := r.Group("/api/v1")
	if withAuth {
		api.Use(func(c *gin.Context) {
			c.Set("tenant_id", tenantID)
			c.Set("user_id", userID)
			c.Next()
		})
	}

	vendors := api.Group("/vendors")
	vendors.POST("", h.CreateVendor)
	vendors.GET("", h.ListVendors)
	vendors.GET("/:id", h.GetVendor)
	vendors.PATCH("/:id", h.UpdateVendor)
	vendors.GET("/:id/account", h.GetVendorAccount)
	vendors.GET("/:id/expenses", h.GetVendorExpenses)
	return r
}

func vendorTestIDs(t *testing.T) (tenantID, userID, vendorID sharedDomain.ID) {
	t.Helper()
	tenantID, _ = sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440011")
	userID, _ = sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440012")
	vendorID, _ = sharedDomain.ParseID("550e8400-e29b-41d4-a716-446655440013")
	return
}

// ── CreateVendor ───────────────────────────────────────────────────────────────

func TestVendorHandler_CreateVendor_HappyPath(t *testing.T) {
	tenantID, userID, _ := vendorTestIDs(t)
	v := testVendor(tenantID, userID)
	svc := &mockVendorService{vendor: v}
	router := setupVendorRouter(svc, tenantID, userID, true)

	body := map[string]interface{}{
		"vendor_kind":  "utility",
		"display_name": "Électricité Nationale",
	}
	w := doRequest(t, router, http.MethodPost, "/api/v1/vendors", body)
	assert.Equal(t, http.StatusCreated, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))
}

func TestVendorHandler_CreateVendor_ContractorRejected(t *testing.T) {
	tenantID, userID, _ := vendorTestIDs(t)
	// The binding tag oneof= excludes "contractor", so we get a 400 from validation
	router := setupVendorRouter(&mockVendorService{}, tenantID, userID, true)

	body := map[string]interface{}{
		"vendor_kind":  "contractor",
		"display_name": "Bob le Bricoleur",
	}
	w := doRequest(t, router, http.MethodPost, "/api/v1/vendors", body)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestVendorHandler_CreateVendor_BindError_MissingDisplayName(t *testing.T) {
	tenantID, userID, _ := vendorTestIDs(t)
	router := setupVendorRouter(&mockVendorService{}, tenantID, userID, true)

	body := map[string]interface{}{"vendor_kind": "utility"} // missing display_name
	w := doRequest(t, router, http.MethodPost, "/api/v1/vendors", body)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestVendorHandler_CreateVendor_MissingTenantID(t *testing.T) {
	router := setupVendorRouter(&mockVendorService{}, sharedDomain.NewID(), sharedDomain.NewID(), false)

	body := map[string]interface{}{
		"vendor_kind":  "utility",
		"display_name": "Test",
	}
	w := doRequest(t, router, http.MethodPost, "/api/v1/vendors", body)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestVendorHandler_CreateVendor_DomainError(t *testing.T) {
	tenantID, userID, _ := vendorTestIDs(t)
	svc := &mockVendorService{err: sharedDomain.NewDomainError("contractor_must_use_contractor_endpoint", "use /maintenance/contractors")}
	router := setupVendorRouter(svc, tenantID, userID, true)

	body := map[string]interface{}{
		"vendor_kind":  "utility",
		"display_name": "Test",
	}
	w := doRequest(t, router, http.MethodPost, "/api/v1/vendors", body)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "contractor_must_use_contractor_endpoint", resp["code"])
}

// ── GetVendor ──────────────────────────────────────────────────────────────────

func TestVendorHandler_GetVendor_HappyPath(t *testing.T) {
	tenantID, userID, vendorID := vendorTestIDs(t)
	v := testVendor(tenantID, userID)
	v.ID = vendorID
	svc := &mockVendorService{vendor: v}
	router := setupVendorRouter(svc, tenantID, userID, true)

	w := doRequest(t, router, http.MethodGet, "/api/v1/vendors/"+vendorID.String(), nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestVendorHandler_GetVendor_NotFound(t *testing.T) {
	tenantID, userID, vendorID := vendorTestIDs(t)
	svc := &mockVendorService{err: sharedDomain.NewDomainError("vendor_not_found", "not found")}
	router := setupVendorRouter(svc, tenantID, userID, true)

	w := doRequest(t, router, http.MethodGet, "/api/v1/vendors/"+vendorID.String(), nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestVendorHandler_GetVendor_MissingTenantID(t *testing.T) {
	_, _, vendorID := vendorTestIDs(t)
	router := setupVendorRouter(&mockVendorService{}, sharedDomain.NewID(), sharedDomain.NewID(), false)

	w := doRequest(t, router, http.MethodGet, "/api/v1/vendors/"+vendorID.String(), nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// ── ListVendors ────────────────────────────────────────────────────────────────

func TestVendorHandler_ListVendors_HappyPath(t *testing.T) {
	tenantID, userID, _ := vendorTestIDs(t)
	v := testVendor(tenantID, userID)
	svc := &mockVendorService{vendors: []*domain.Vendor{v}, total: 1}
	router := setupVendorRouter(svc, tenantID, userID, true)

	w := doRequest(t, router, http.MethodGet, "/api/v1/vendors", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	_ = presentation.PaginatedData{} // ensure import is used
	data := resp["data"].(map[string]interface{})
	assert.NotNil(t, data["items"])
}

func TestVendorHandler_ListVendors_MissingTenantID(t *testing.T) {
	router := setupVendorRouter(&mockVendorService{}, sharedDomain.NewID(), sharedDomain.NewID(), false)
	w := doRequest(t, router, http.MethodGet, "/api/v1/vendors", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// ── UpdateVendor ───────────────────────────────────────────────────────────────

func TestVendorHandler_UpdateVendor_HappyPath(t *testing.T) {
	tenantID, userID, vendorID := vendorTestIDs(t)
	v := testVendor(tenantID, userID)
	svc := &mockVendorService{vendor: v}
	router := setupVendorRouter(svc, tenantID, userID, true)

	name := "New Name"
	body := map[string]interface{}{"display_name": name}
	w := doRequest(t, router, http.MethodPatch, "/api/v1/vendors/"+vendorID.String(), body)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestVendorHandler_UpdateVendor_NotFound(t *testing.T) {
	tenantID, userID, vendorID := vendorTestIDs(t)
	svc := &mockVendorService{err: sharedDomain.NewDomainError("vendor_not_found", "not found")}
	router := setupVendorRouter(svc, tenantID, userID, true)

	body := map[string]interface{}{"display_name": "X"}
	w := doRequest(t, router, http.MethodPatch, "/api/v1/vendors/"+vendorID.String(), body)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ── GetVendorAccount ───────────────────────────────────────────────────────────

func TestVendorHandler_GetVendorAccount_HappyPath(t *testing.T) {
	tenantID, userID, vendorID := vendorTestIDs(t)
	acct := testVendorAccount(tenantID, vendorID, userID)
	svc := &mockVendorService{account: acct}
	router := setupVendorRouter(svc, tenantID, userID, true)

	w := doRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/vendors/%s/account", vendorID), nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestVendorHandler_GetVendorAccount_NotFound(t *testing.T) {
	tenantID, userID, vendorID := vendorTestIDs(t)
	svc := &mockVendorService{err: sharedDomain.NewDomainError("vendor_not_found", "not found")}
	router := setupVendorRouter(svc, tenantID, userID, true)

	w := doRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/vendors/%s/account", vendorID), nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ── GetVendorExpenses ──────────────────────────────────────────────────────────

func TestVendorHandler_GetVendorExpenses_HappyPath(t *testing.T) {
	tenantID, userID, vendorID := vendorTestIDs(t)
	e := testExpense(tenantID, userID)
	svc := &mockVendorService{expenses: []*domain.Expense{e}, expTotal: 1}
	router := setupVendorRouter(svc, tenantID, userID, true)

	w := doRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/vendors/%s/expenses", vendorID), nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestVendorHandler_GetVendorExpenses_MissingTenantID(t *testing.T) {
	_, _, vendorID := vendorTestIDs(t)
	router := setupVendorRouter(&mockVendorService{}, sharedDomain.NewID(), sharedDomain.NewID(), false)

	w := doRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/vendors/%s/expenses", vendorID), nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
