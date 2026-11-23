package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---------- stub tenant repository ----------

// stubTenantRepo implements tenantDomain.TenantRepository for handler tests.
// Only FindByID is exercised by ListPaymentMethods; all other methods are no-ops.
type stubTenantRepo struct {
	tenant *tenantDomain.Tenant
	err    error
}

func (s *stubTenantRepo) FindByID(_ context.Context, _ sharedDomain.ID) (*tenantDomain.Tenant, error) {
	return s.tenant, s.err
}

// ---- interface stubs (unused by the handler under test) ----

func (s *stubTenantRepo) Create(_ context.Context, _ *tenantDomain.Tenant) error { return nil }
func (s *stubTenantRepo) Update(_ context.Context, _ *tenantDomain.Tenant) error { return nil }
func (s *stubTenantRepo) FindByDomain(_ context.Context, _ string) (*tenantDomain.Tenant, error) {
	return nil, nil
}
func (s *stubTenantRepo) Delete(_ context.Context, _ sharedDomain.ID) error { return nil }
func (s *stubTenantRepo) FindAll(_ context.Context, _, _ int) ([]*tenantDomain.Tenant, int64, error) {
	return nil, 0, nil
}
func (s *stubTenantRepo) FindByStatus(_ context.Context, _ tenantDomain.TenantStatus, _, _ int) ([]*tenantDomain.Tenant, int64, error) {
	return nil, 0, nil
}
func (s *stubTenantRepo) FindActive(_ context.Context) ([]*tenantDomain.Tenant, error) {
	return nil, nil
}
func (s *stubTenantRepo) FindByOnboardingStage(_ context.Context, _ tenantDomain.OnboardingStage) ([]*tenantDomain.Tenant, error) {
	return nil, nil
}
func (s *stubTenantRepo) SearchTenants(_ context.Context, _ string, _, _ int) ([]*tenantDomain.Tenant, int64, error) {
	return nil, 0, nil
}
func (s *stubTenantRepo) ExistsByDomain(_ context.Context, _ string) (bool, error) {
	return false, nil
}
func (s *stubTenantRepo) ExistsByDomainExcludingID(_ context.Context, _ string, _ sharedDomain.ID) (bool, error) {
	return false, nil
}
func (s *stubTenantRepo) CountByStatus(_ context.Context, _ tenantDomain.TenantStatus) (int64, error) {
	return 0, nil
}
func (s *stubTenantRepo) CountTotal(_ context.Context) (int64, error) { return 0, nil }
func (s *stubTenantRepo) GetOwnerStatementAttributionMode(_ context.Context, _ sharedDomain.ID) (string, error) {
	return "clearance", nil
}
func (s *stubTenantRepo) UpdateOwnerStatementAttributionMode(_ context.Context, _ sharedDomain.ID, _ string) error {
	return nil
}
func (s *stubTenantRepo) GetCountry(_ context.Context, _ sharedDomain.ID) (string, error) {
	return "", nil
}

func (s *stubTenantRepo) GetPrimaryLanguage(_ context.Context, _ sharedDomain.ID) (string, error) {
	return "", nil
}

func (s *stubTenantRepo) GetTenantCurrency(_ context.Context, _ sharedDomain.ID) (string, error) {
	return "XOF", nil
}

func (s *stubTenantRepo) GetRegulatoryProfile(_ context.Context, _ sharedDomain.ID) (string, error) {
	// Mirror FindByID so the stub is consistent whether the handler reads the profile via
	// the resolver getter (CFG.3b-4) or the struct — the real repo resolves both the same.
	if s.err != nil {
		return "", s.err
	}
	if s.tenant == nil {
		return "", nil
	}
	return s.tenant.Settings.RegulatoryProfile, nil
}

func (s *stubTenantRepo) GetRenterPaymentPolicy(_ context.Context, _ sharedDomain.ID) (bool, bool, error) {
	return true, true, nil
}
func (s *stubTenantRepo) GetLeaseDefaults(_ context.Context, _ sharedDomain.ID) (tenantDomain.LeaseDefaults, error) {
	return tenantDomain.LeaseDefaults{}, nil
}
func (s *stubTenantRepo) UpdateLeaseDefaults(_ context.Context, _ sharedDomain.ID, _ tenantDomain.LeaseDefaults) error {
	return nil
}

// ---------- helper: build a real catalog from the embedded YAML ----------

func newTestCatalog(t *testing.T) *financialServices.PaymentMethodCatalog {
	t.Helper()
	catalog, err := financialServices.NewPaymentMethodCatalog()
	require.NoError(t, err, "failed to load embedded payment method catalog")
	return catalog
}

// ---------- helper: build tenant with a given regulatory profile ----------

func newTenantWithProfile(profile string) *tenantDomain.Tenant {
	t := &tenantDomain.Tenant{}
	t.Settings = tenantDomain.TenantSettings{
		RegulatoryProfile: profile,
	}
	return t
}

// ---------- helper: build a gin router with ListPaymentMethods wired ----------

// buildListMethodsRouter creates an isolated gin router for ListPaymentMethods.
// tenantID and userID are injected into the context as sharedDomain.ID values,
// which matches the production middleware behaviour.
func buildListMethodsRouter(
	catalog *financialServices.PaymentMethodCatalog,
	tenantRepo tenantDomain.TenantRepository,
	tenantID sharedDomain.ID,
	injectTenantID bool,
	injectUserID bool,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	userID := sharedDomain.NewID()

	r.Use(func(c *gin.Context) {
		if injectTenantID {
			c.Set("tenant_id", tenantID)
		}
		if injectUserID {
			c.Set("user_id", userID)
		}
		c.Next()
	})

	h := NewPaymentHandler(nil, catalog, tenantRepo)
	r.GET("/api/v1/payments/methods", h.ListPaymentMethods)
	return r
}

// ---------- tests ----------

// TestListPaymentMethods_ReturnsFilteredCatalogForTenant asserts that a west_africa
// tenant receives all 9 catalog entries (the full set of universal + regional).
func TestListPaymentMethods_ReturnsFilteredCatalogForTenant(t *testing.T) {
	catalog := newTestCatalog(t)
	tenantID := sharedDomain.NewID()
	tenant := newTenantWithProfile("west_africa")
	repo := &stubTenantRepo{tenant: tenant}

	router := buildListMethodsRouter(catalog, repo, tenantID, true, true)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/payments/methods", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))

	assert.True(t, body["success"].(bool))
	assert.Equal(t, "Payment methods retrieved successfully", body["message"])

	data := body["data"].(map[string]interface{})
	items := data["items"].([]interface{})
	// west_africa gets universal + west_africa-specific methods (incl. pispi) = 11 total
	assert.Len(t, items, 11, "west_africa tenant should see all 11 catalog entries")

	// Verify moov_money is present (regional west_africa method)
	codes := make([]string, 0, len(items))
	for _, raw := range items {
		item := raw.(map[string]interface{})
		codes = append(codes, item["code"].(string))
		// Each item must carry all required snake_case fields
		assert.Contains(t, item, "code")
		assert.Contains(t, item, "label_en")
		assert.Contains(t, item, "label_fr")
		assert.Contains(t, item, "sort_order")
		assert.Contains(t, item, "requires_fields")
	}
	assert.Contains(t, codes, "moov_money")
	assert.Contains(t, codes, "bank_deposit")
}

// TestListPaymentMethods_FiltersOutRegionalMethods_NonMatchingTenant asserts that a
// european_union tenant only receives the universal subset of catalog entries.
func TestListPaymentMethods_FiltersOutRegionalMethods_NonMatchingTenant(t *testing.T) {
	catalog := newTestCatalog(t)
	tenantID := sharedDomain.NewID()
	tenant := newTenantWithProfile("european_union")
	repo := &stubTenantRepo{tenant: tenant}

	router := buildListMethodsRouter(catalog, repo, tenantID, true, true)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/payments/methods", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.True(t, body["success"].(bool))

	data := body["data"].(map[string]interface{})
	items := data["items"].([]interface{})

	codes := make([]string, 0, len(items))
	for _, raw := range items {
		item := raw.(map[string]interface{})
		codes = append(codes, item["code"].(string))
	}

	// Regional west_africa methods must NOT appear for a european_union tenant
	assert.NotContains(t, codes, "moov_money", "moov_money must not appear for european_union tenant")
	assert.NotContains(t, codes, "orange_money", "orange_money must not appear for european_union tenant")
	assert.NotContains(t, codes, "wave", "wave must not appear for european_union tenant")
	assert.NotContains(t, codes, "mtn_momo", "mtn_momo must not appear for european_union tenant")

	// Universal methods must still appear
	assert.Contains(t, codes, "bank_deposit")
	assert.Contains(t, codes, "bank_transfer")
}

// TestListPaymentMethods_NoTenantProfile_ReturnsUniversalOnly asserts that a
// tenant with an empty regulatory profile receives only the universal methods.
func TestListPaymentMethods_NoTenantProfile_ReturnsUniversalOnly(t *testing.T) {
	catalog := newTestCatalog(t)
	tenantID := sharedDomain.NewID()
	tenant := newTenantWithProfile("") // empty profile
	repo := &stubTenantRepo{tenant: tenant}

	router := buildListMethodsRouter(catalog, repo, tenantID, true, true)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/payments/methods", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.True(t, body["success"].(bool))

	data := body["data"].(map[string]interface{})
	items := data["items"].([]interface{})

	codes := make([]string, 0, len(items))
	for _, raw := range items {
		item := raw.(map[string]interface{})
		codes = append(codes, item["code"].(string))
	}

	// No regional methods
	assert.NotContains(t, codes, "moov_money")
	assert.NotContains(t, codes, "orange_money")
	// Universal methods present
	assert.Contains(t, codes, "bank_deposit")
	assert.Contains(t, codes, "cash")
}

// TestListPaymentMethods_TenantNotFound_Returns500 asserts that a failure to
// resolve the tenant record returns HTTP 500 rather than panicking or leaking
// internal data.
func TestListPaymentMethods_TenantNotFound_Returns500(t *testing.T) {
	catalog := newTestCatalog(t)
	tenantID := sharedDomain.NewID()
	repo := &stubTenantRepo{tenant: nil, err: sharedDomain.NewDomainError("tenant_not_found", "tenant not found")}

	router := buildListMethodsRouter(catalog, repo, tenantID, true, true)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/payments/methods", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Contains(t, body["message"], "Failed to retrieve tenant information")
}

// TestListPaymentMethods_NoTenantInContext_Returns401 asserts that when the JWT
// middleware has not injected a tenant_id, the handler returns HTTP 401.
func TestListPaymentMethods_NoTenantInContext_Returns401(t *testing.T) {
	catalog := newTestCatalog(t)
	repo := &stubTenantRepo{tenant: newTenantWithProfile("west_africa")}

	// injectTenantID=false simulates a missing / unauthenticated request
	router := buildListMethodsRouter(catalog, repo, sharedDomain.NewID(), false, true)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/payments/methods", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
