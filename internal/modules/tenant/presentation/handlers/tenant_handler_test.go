package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestRegisterTenant_SelfSignupDisabled(t *testing.T) {
	flags := config.DefaultFeatureFlags()
	// Default is false — self-signup disabled

	handler := NewTenantHandler(nil, nil, flags)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body, _ := json.Marshal(map[string]string{
		"name":        "Test Agency",
		"admin_email": "test@example.com",
	})
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/tenants/register", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.RegisterTenant(c)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "Self-signup is currently disabled")
}

func TestRegisterTenant_SelfSignupEnabled(t *testing.T) {
	flags := config.DefaultFeatureFlags()
	flags.Update(map[string]interface{}{
		"self_signup_enabled": true,
	})

	// Pass nil services — the handler will proceed to CreateTenant and fail on bind/service,
	// but the feature flag check should pass (not return 403).
	handler := NewTenantHandler(nil, nil, flags)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body, _ := json.Marshal(map[string]string{
		"name":        "Test Agency",
		"admin_email": "test@example.com",
	})
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/tenants/register", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	// This will panic or 500 because tenantService is nil, but it should NOT be 403.
	// We catch the panic from nil service call.
	func() {
		defer func() {
			if r := recover(); r != nil {
				// Expected: nil pointer dereference on tenantService.CreateTenant
				// The important thing is we got past the feature flag check.
			}
		}()
		handler.RegisterTenant(c)
	}()

	// If we got a 403, the feature flag didn't work
	assert.NotEqual(t, http.StatusForbidden, w.Code,
		"with self_signup_enabled=true, should not get 403")
}

func TestRegisterTenant_NilFeatureFlags_UsesDefault(t *testing.T) {
	// Passing nil should use default flags (self-signup disabled)
	handler := NewTenantHandler(nil, nil, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body, _ := json.Marshal(map[string]string{"name": "Test"})
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/tenants/register", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.RegisterTenant(c)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// --- GetCurrentTenant tenant_id type handling tests ---

func TestGetCurrentTenant_DomainIDType(t *testing.T) {
	handler := NewTenantHandler(nil, nil, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/tenants/current", nil)

	// Auth middleware stores tenant_id as domain.ID
	tenantID, _ := domain.ParseID("550e8400-e29b-41d4-a716-446655440001")
	c.Set("tenant_id", tenantID)

	// Will fail on nil tenantService, but should NOT return 500 "Invalid tenant ID format"
	func() {
		defer func() { recover() }()
		handler.GetCurrentTenant(c)
	}()

	// The key assertion: we should NOT get the type assertion error
	assert.NotEqual(t, http.StatusInternalServerError, w.Code,
		"domain.ID tenant_id should not cause 'Invalid tenant ID format in context'")
	assert.NotContains(t, w.Body.String(), "Invalid tenant ID format in context")
}

func TestGetCurrentTenant_StringType(t *testing.T) {
	handler := NewTenantHandler(nil, nil, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/tenants/current", nil)

	// Shared middleware stores tenant_id as string
	c.Set("tenant_id", "550e8400-e29b-41d4-a716-446655440001")

	func() {
		defer func() { recover() }()
		handler.GetCurrentTenant(c)
	}()

	assert.NotEqual(t, http.StatusInternalServerError, w.Code,
		"string tenant_id should not cause 'Invalid tenant ID format in context'")
	assert.NotContains(t, w.Body.String(), "Invalid tenant ID format in context")
}

func TestGetCurrentTenant_InvalidStringType(t *testing.T) {
	handler := NewTenantHandler(nil, nil, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/tenants/current", nil)

	c.Set("tenant_id", "not-a-uuid")

	handler.GetCurrentTenant(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid tenant ID format")
}

func TestGetCurrentTenant_MissingTenantID(t *testing.T) {
	handler := NewTenantHandler(nil, nil, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/tenants/current", nil)

	// Don't set tenant_id at all
	handler.GetCurrentTenant(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Tenant ID not found in context")
}

func TestGetCurrentTenant_UnsupportedType(t *testing.T) {
	handler := NewTenantHandler(nil, nil, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/tenants/current", nil)

	// Set an unsupported type (int)
	c.Set("tenant_id", 12345)

	handler.GetCurrentTenant(c)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid tenant ID format in context")
}

func TestRegisterTenant_FlagToggleAtRuntime(t *testing.T) {
	flags := config.DefaultFeatureFlags()
	handler := NewTenantHandler(nil, nil, flags)

	// First request: disabled
	w1 := httptest.NewRecorder()
	c1, _ := gin.CreateTestContext(w1)
	body, _ := json.Marshal(map[string]string{"name": "Test"})
	c1.Request = httptest.NewRequest(http.MethodPost, "/api/v1/tenants/register", bytes.NewReader(body))
	c1.Request.Header.Set("Content-Type", "application/json")
	handler.RegisterTenant(c1)
	assert.Equal(t, http.StatusForbidden, w1.Code, "should be forbidden when flag is off")

	// Toggle flag on at runtime
	flags.Update(map[string]interface{}{
		"self_signup_enabled": true,
	})

	// Second request: enabled (should pass through to CreateTenant)
	w2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(w2)
	c2.Request = httptest.NewRequest(http.MethodPost, "/api/v1/tenants/register", bytes.NewReader(body))
	c2.Request.Header.Set("Content-Type", "application/json")

	func() {
		defer func() { recover() }()
		handler.RegisterTenant(c2)
	}()
	assert.NotEqual(t, http.StatusForbidden, w2.Code, "should not be forbidden after flag enabled")
}
