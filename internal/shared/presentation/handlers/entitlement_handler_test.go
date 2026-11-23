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

	"maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
)

// fakeEntitlementStore implements services.EntitlementStore for the handler test.
type fakeEntitlementStore struct {
	used   int64
	limits map[string]*int64 // quota_key -> cap (nil = unlimited, absent = unlimited)
}

func (f *fakeEntitlementStore) ModuleEnabled(context.Context, domain.ID, string) (bool, error) {
	return true, nil
}
func (f *fakeEntitlementStore) QuotaLimit(_ context.Context, _ domain.ID, key string) (*int64, error) {
	return f.limits[key], nil
}
func (f *fakeEntitlementStore) ReserveStorage(context.Context, domain.ID, int64) (bool, error) {
	return true, nil
}
func (f *fakeEntitlementStore) ReleaseStorage(context.Context, domain.ID, int64) error { return nil }
func (f *fakeEntitlementStore) StorageUsed(context.Context, domain.ID) (int64, error) {
	return f.used, nil
}
func (f *fakeEntitlementStore) ReconcileStorage(context.Context, domain.ID) error { return nil }

func ptrI64(v int64) *int64 { return &v }

func TestEntitlementHandler_GetUsage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeEntitlementStore{
		used: 2 << 30, // 2 GiB used
		limits: map[string]*int64{
			"storage_bytes": ptrI64(8 << 30), // 8 GiB cap
			"users":         ptrI64(10),
			"properties":    nil, // unlimited
		},
	}
	handler := NewEntitlementHandler(services.NewEntitlementService(store))

	r := gin.New()
	tid := domain.NewID()
	r.Use(func(c *gin.Context) { c.Set("tenant_id", tid); c.Next() })
	r.GET("/api/v1/entitlements/usage", handler.GetUsage)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/entitlements/usage", nil))
	require.Equal(t, http.StatusOK, w.Code)

	var body struct {
		Data struct {
			Storage struct {
				UsedBytes   int64   `json:"used_bytes"`
				LimitBytes  *int64  `json:"limit_bytes"`
				Unlimited   bool    `json:"unlimited"`
				PercentUsed float64 `json:"percent_used"`
			} `json:"storage"`
			Quotas map[string]struct {
				Limit     *int64 `json:"limit"`
				Unlimited bool   `json:"unlimited"`
			} `json:"quotas"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))

	assert.Equal(t, int64(2<<30), body.Data.Storage.UsedBytes)
	require.NotNil(t, body.Data.Storage.LimitBytes)
	assert.Equal(t, int64(8<<30), *body.Data.Storage.LimitBytes)
	assert.False(t, body.Data.Storage.Unlimited)
	assert.InDelta(t, 25.0, body.Data.Storage.PercentUsed, 0.01)

	assert.Equal(t, int64(10), *body.Data.Quotas["users"].Limit)
	assert.True(t, body.Data.Quotas["properties"].Unlimited, "nil cap reports unlimited")
	assert.Nil(t, body.Data.Quotas["properties"].Limit)
}

func TestEntitlementHandler_GetUsage_UnlimitedStorage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeEntitlementStore{used: 100 << 30, limits: map[string]*int64{}} // no storage cap
	handler := NewEntitlementHandler(services.NewEntitlementService(store))

	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("tenant_id", domain.NewID()); c.Next() })
	r.GET("/u", handler.GetUsage)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/u", nil))
	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"unlimited":true`)
	assert.Contains(t, w.Body.String(), `"percent_used":0`)
}

func TestEntitlementHandler_GetUsage_NoTenant(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewEntitlementHandler(services.NewEntitlementService(&fakeEntitlementStore{}))

	r := gin.New()
	r.GET("/u", handler.GetUsage) // no tenant_id middleware

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/u", nil))
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "entitlement.tenant_context_missing")
}
