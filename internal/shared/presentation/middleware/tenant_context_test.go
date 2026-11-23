package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// TestTenantContextMiddleware_DomainIDType verifies that when the auth module
// middleware stores tenant_id as domain.ID, the tenant context middleware
// correctly extracts it for RLS.
func TestTenantContextMiddleware_DomainIDType(t *testing.T) {
	tenantUUID := "550e8400-e29b-41d4-a716-446655440001"
	tenantID, err := domain.ParseID(tenantUUID)
	assert.NoError(t, err)

	var capturedTenantID string

	r := gin.New()
	r.Use(func(c *gin.Context) {
		// Simulate auth module middleware setting domain.ID
		c.Set("tenant_id", tenantID)
		c.Next()
	})
	r.Use(TenantContextMiddleware())
	r.GET("/test", func(c *gin.Context) {
		capturedTenantID = database.TenantFromContext(c.Request.Context())
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, tenantUUID, capturedTenantID,
		"domain.ID tenant should be extracted correctly")
}

// TestTenantContextMiddleware_StringType verifies that when the shared
// middleware stores tenant_id as string, it still works.
func TestTenantContextMiddleware_StringType(t *testing.T) {
	tenantUUID := "550e8400-e29b-41d4-a716-446655440001"

	var capturedTenantID string

	r := gin.New()
	r.Use(func(c *gin.Context) {
		// Simulate shared middleware setting string
		c.Set("tenant_id", tenantUUID)
		c.Next()
	})
	r.Use(TenantContextMiddleware())
	r.GET("/test", func(c *gin.Context) {
		capturedTenantID = database.TenantFromContext(c.Request.Context())
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, tenantUUID, capturedTenantID,
		"string tenant should be extracted correctly")
}

// TestTenantContextMiddleware_MissingTenantID verifies graceful handling
// when no tenant_id is set in context.
func TestTenantContextMiddleware_MissingTenantID(t *testing.T) {
	var capturedTenantID string

	r := gin.New()
	r.Use(TenantContextMiddleware())
	r.GET("/test", func(c *gin.Context) {
		capturedTenantID = database.TenantFromContext(c.Request.Context())
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, capturedTenantID, "missing tenant should result in empty context")
}
