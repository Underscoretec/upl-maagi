package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
	"maagi/internal/shared/scheduling"
)

// mockTenantSettingsRepo is a testify mock for TenantSettingsRepository.
type mockTenantSettingsRepo struct {
	mock.Mock
	// appliedItems captures the knob writes passed to the last ApplyConfigKnobs
	// call so config-write tests can assert what the handler forwarded.
	appliedItems []tenantDomain.ConfigKnobWrite
}

func (m *mockTenantSettingsRepo) GetOwnerStatementAttributionMode(ctx context.Context, tenantID domain.ID) (string, error) {
	args := m.Called(ctx, tenantID)
	return args.String(0), args.Error(1)
}

func (m *mockTenantSettingsRepo) UpdateOwnerStatementAttributionMode(ctx context.Context, tenantID domain.ID, mode string) error {
	args := m.Called(ctx, tenantID, mode)
	return args.Error(0)
}

func (m *mockTenantSettingsRepo) GetLeaseDefaults(ctx context.Context, tenantID domain.ID) (tenantDomain.LeaseDefaults, error) {
	args := m.Called(ctx, tenantID)
	if v, ok := args.Get(0).(tenantDomain.LeaseDefaults); ok {
		return v, args.Error(1)
	}
	return tenantDomain.LeaseDefaults{}, args.Error(1)
}

func (m *mockTenantSettingsRepo) UpdateLeaseDefaults(ctx context.Context, tenantID domain.ID, defaults tenantDomain.LeaseDefaults) error {
	args := m.Called(ctx, tenantID, defaults)
	return args.Error(0)
}

func (m *mockTenantSettingsRepo) UpdateTemporalEnabled(ctx context.Context, tenantID domain.ID, enabled bool) error {
	args := m.Called(ctx, tenantID, enabled)
	return args.Error(0)
}

func (m *mockTenantSettingsRepo) UpdateDisbursementClearanceGateEnabled(ctx context.Context, tenantID domain.ID, enabled bool) error {
	args := m.Called(ctx, tenantID, enabled)
	return args.Error(0)
}

func (m *mockTenantSettingsRepo) UpdateRenterPaymentPolicy(ctx context.Context, tenantID domain.ID, policy tenantDomain.RenterPaymentPolicy) error {
	args := m.Called(ctx, tenantID, policy)
	return args.Error(0)
}

func (m *mockTenantSettingsRepo) UpdateControlCenterClose(ctx context.Context, tenantID domain.ID, config tenantDomain.ControlCenterCloseConfig) error {
	args := m.Called(ctx, tenantID, config)
	return args.Error(0)
}

func (m *mockTenantSettingsRepo) FindByID(ctx context.Context, id domain.ID) (*tenantDomain.Tenant, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*tenantDomain.Tenant), args.Error(1)
}

func (m *mockTenantSettingsRepo) UpdatePaymentMethodCatalog(ctx context.Context, tenantID domain.ID, catalog []customizations.PaymentMethodDef) error {
	args := m.Called(ctx, tenantID, catalog)
	return args.Error(0)
}

func (m *mockTenantSettingsRepo) GetRenterGenerationSchedule(ctx context.Context, tenantID domain.ID) (scheduling.GenerationSchedule, error) {
	args := m.Called(ctx, tenantID)
	if v, ok := args.Get(0).(scheduling.GenerationSchedule); ok {
		return v, args.Error(1)
	}
	return scheduling.GenerationSchedule{}, args.Error(1)
}

func (m *mockTenantSettingsRepo) GetOwnerGenerationSchedule(ctx context.Context, tenantID domain.ID) (scheduling.GenerationSchedule, error) {
	args := m.Called(ctx, tenantID)
	if v, ok := args.Get(0).(scheduling.GenerationSchedule); ok {
		return v, args.Error(1)
	}
	return scheduling.GenerationSchedule{}, args.Error(1)
}

func (m *mockTenantSettingsRepo) UpdateRenterGenerationSchedule(ctx context.Context, tenantID domain.ID, sched *scheduling.GenerationSchedule) error {
	args := m.Called(ctx, tenantID, sched)
	return args.Error(0)
}

func (m *mockTenantSettingsRepo) UpdateOwnerGenerationSchedule(ctx context.Context, tenantID domain.ID, sched *scheduling.GenerationSchedule) error {
	args := m.Called(ctx, tenantID, sched)
	return args.Error(0)
}

// setupSettingsTestContext injects tenant_id into a Gin context, mirroring JWT middleware.
func setupSettingsTestContext(c *gin.Context, tenantID domain.ID) {
	c.Set("tenant_id", tenantID)
}

func TestTenantSettingsHandler_UpdateAccountingSettings(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success — clearance", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		tenantID := domain.NewID()

		repo.On("UpdateOwnerStatementAttributionMode", mock.Anything, tenantID, "clearance").Return(nil)

		body, _ := json.Marshal(map[string]string{"attribution_mode": "clearance"})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPatch, "/api/v1/tenants/current/accounting-settings", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		setupSettingsTestContext(c, tenantID)

		h.UpdateAccountingSettings(c)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp map[string]interface{}
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		// success response: { "success": true, "message": "...", "data": {...} }
		assert.True(t, resp["success"].(bool))
		data, ok := resp["data"].(map[string]interface{})
		assert.True(t, ok, "data field must be a map")
		accounting, ok := data["accounting"].(map[string]interface{})
		assert.True(t, ok, "data.accounting field must be a map")
		assert.Equal(t, "clearance", accounting["attribution_mode"])
		repo.AssertExpectations(t)
	})

	t.Run("success — deposit", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		tenantID := domain.NewID()

		repo.On("UpdateOwnerStatementAttributionMode", mock.Anything, tenantID, "deposit").Return(nil)

		body, _ := json.Marshal(map[string]string{"attribution_mode": "deposit"})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPatch, "/api/v1/tenants/current/accounting-settings", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		setupSettingsTestContext(c, tenantID)

		h.UpdateAccountingSettings(c)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp map[string]interface{}
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.True(t, resp["success"].(bool))
		data, ok := resp["data"].(map[string]interface{})
		assert.True(t, ok, "data field must be a map")
		accounting, ok := data["accounting"].(map[string]interface{})
		assert.True(t, ok, "data.accounting field must be a map")
		assert.Equal(t, "deposit", accounting["attribution_mode"])
		repo.AssertExpectations(t)
	})

	t.Run("validation — invalid mode rejected with 400 and error code", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		tenantID := domain.NewID()

		body, _ := json.Marshal(map[string]string{"attribution_mode": "bogus"})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPatch, "/api/v1/tenants/current/accounting-settings", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		setupSettingsTestContext(c, tenantID)

		h.UpdateAccountingSettings(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var resp map[string]interface{}
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		// error response body: { "error": "...", "code": "...", "message": "..." }
		assert.Equal(t, "TENANT_INVALID_ATTRIBUTION_MODE", resp["code"])
		repo.AssertNotCalled(t, "UpdateOwnerStatementAttributionMode")
	})

	t.Run("validation — empty mode rejected with 400", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		tenantID := domain.NewID()

		body, _ := json.Marshal(map[string]string{"attribution_mode": ""})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPatch, "/api/v1/tenants/current/accounting-settings", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		setupSettingsTestContext(c, tenantID)

		h.UpdateAccountingSettings(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		repo.AssertNotCalled(t, "UpdateOwnerStatementAttributionMode")
	})

	t.Run("security — missing tenant_id returns 401", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())

		body, _ := json.Marshal(map[string]string{"attribution_mode": "clearance"})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPatch, "/api/v1/tenants/current/accounting-settings", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		// no tenant_id set

		h.UpdateAccountingSettings(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("repo error returns 500", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		tenantID := domain.NewID()

		repo.On("UpdateOwnerStatementAttributionMode", mock.Anything, tenantID, "deposit").
			Return(errors.New("db down"))

		body, _ := json.Marshal(map[string]string{"attribution_mode": "deposit"})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPatch, "/api/v1/tenants/current/accounting-settings", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		setupSettingsTestContext(c, tenantID)

		h.UpdateAccountingSettings(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		repo.AssertExpectations(t)
	})
}

// ----------------------------------------------------------------------
// Feature flags (Temporal.io pilot kill switch) — platform admin only,
// target tenant taken from :id URL param.
// ----------------------------------------------------------------------

// newFeatureFlagsRequest builds a Gin test context wired with the target
// tenant as a URL :id param (matches the route mounted under systemAdminRoutes).
func newFeatureFlagsRequest(t *testing.T, targetTenantID domain.ID, body []byte) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPatch, "/api/v1/tenants/"+targetTenantID.String()+"/feature-flags", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: targetTenantID.String()}}
	return c, w
}

func TestTenantSettingsHandler_UpdateFeatureFlags(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success — enable temporal_enabled", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		targetTenantID := domain.NewID()

		repo.On("UpdateTemporalEnabled", mock.Anything, targetTenantID, true).Return(nil)

		body, _ := json.Marshal(map[string]interface{}{"temporal_enabled": true})
		c, w := newFeatureFlagsRequest(t, targetTenantID, body)

		h.UpdateFeatureFlags(c)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp map[string]interface{}
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.True(t, resp["success"].(bool))
		data := resp["data"].(map[string]interface{})
		assert.Equal(t, true, data["temporal_enabled"])
		repo.AssertExpectations(t)
	})

	t.Run("success — disable temporal_enabled", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		targetTenantID := domain.NewID()

		repo.On("UpdateTemporalEnabled", mock.Anything, targetTenantID, false).Return(nil)

		body, _ := json.Marshal(map[string]interface{}{"temporal_enabled": false})
		c, w := newFeatureFlagsRequest(t, targetTenantID, body)

		h.UpdateFeatureFlags(c)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp map[string]interface{}
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		data := resp["data"].(map[string]interface{})
		assert.Equal(t, false, data["temporal_enabled"])
		repo.AssertExpectations(t)
	})

	t.Run("validation — invalid UUID in path returns 400", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())

		body, _ := json.Marshal(map[string]interface{}{"temporal_enabled": true})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPatch, "/api/v1/tenants/not-a-uuid/feature-flags", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Params = gin.Params{{Key: "id", Value: "not-a-uuid"}}

		h.UpdateFeatureFlags(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var resp map[string]interface{}
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "TENANT_FEATURE_FLAGS_INVALID_ID", resp["code"])
		repo.AssertNotCalled(t, "UpdateTemporalEnabled", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("validation — empty patch rejected with 400", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		targetTenantID := domain.NewID()

		body, _ := json.Marshal(map[string]interface{}{})
		c, w := newFeatureFlagsRequest(t, targetTenantID, body)

		h.UpdateFeatureFlags(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		var resp map[string]interface{}
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "TENANT_FEATURE_FLAGS_EMPTY_PATCH", resp["code"])
		repo.AssertNotCalled(t, "UpdateTemporalEnabled", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("repo error surfaces as 500", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		targetTenantID := domain.NewID()

		repo.On("UpdateTemporalEnabled", mock.Anything, targetTenantID, true).Return(errors.New("db down"))

		body, _ := json.Marshal(map[string]interface{}{"temporal_enabled": true})
		c, w := newFeatureFlagsRequest(t, targetTenantID, body)

		h.UpdateFeatureFlags(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		repo.AssertExpectations(t)
	})

	// ─── F2b-A: disbursement_clearance_gate_enabled ───────────────────────

	t.Run("success — disbursement_clearance_gate_enabled only (temporal untouched)", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		targetTenantID := domain.NewID()

		repo.On("UpdateDisbursementClearanceGateEnabled", mock.Anything, targetTenantID, true).Return(nil)

		body, _ := json.Marshal(map[string]interface{}{"disbursement_clearance_gate_enabled": true})
		c, w := newFeatureFlagsRequest(t, targetTenantID, body)

		h.UpdateFeatureFlags(c)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp map[string]interface{}
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		data := resp["data"].(map[string]interface{})
		assert.Equal(t, true, data["disbursement_clearance_gate_enabled"])
		_, temporalPresent := data["temporal_enabled"]
		assert.False(t, temporalPresent, "temporal_enabled must be omitted when the patch didn't touch it")
		repo.AssertExpectations(t)
		repo.AssertNotCalled(t, "UpdateTemporalEnabled", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("success — both flags in one patch", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		targetTenantID := domain.NewID()

		repo.On("UpdateTemporalEnabled", mock.Anything, targetTenantID, false).Return(nil)
		repo.On("UpdateDisbursementClearanceGateEnabled", mock.Anything, targetTenantID, false).Return(nil)

		body, _ := json.Marshal(map[string]interface{}{
			"temporal_enabled":                    false,
			"disbursement_clearance_gate_enabled": false,
		})
		c, w := newFeatureFlagsRequest(t, targetTenantID, body)

		h.UpdateFeatureFlags(c)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp map[string]interface{}
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		data := resp["data"].(map[string]interface{})
		assert.Equal(t, false, data["temporal_enabled"])
		assert.Equal(t, false, data["disbursement_clearance_gate_enabled"])
		repo.AssertExpectations(t)
	})

	t.Run("disbursement_clearance_gate_enabled repo error surfaces as 500 without touching temporal", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		targetTenantID := domain.NewID()

		repo.On("UpdateDisbursementClearanceGateEnabled", mock.Anything, targetTenantID, true).Return(errors.New("db down"))

		body, _ := json.Marshal(map[string]interface{}{"disbursement_clearance_gate_enabled": true})
		c, w := newFeatureFlagsRequest(t, targetTenantID, body)

		h.UpdateFeatureFlags(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		repo.AssertExpectations(t)
		repo.AssertNotCalled(t, "UpdateTemporalEnabled", mock.Anything, mock.Anything, mock.Anything)
	})

	// NOTE: SystemAdmin-only gating is enforced at the route level by
	// middleware.SystemAdminOnlyMiddleware() in tenant_routes.go — not in
	// the handler itself. That middleware is covered by its own test
	// suite; here we trust the route registration is correct.
}

// ─── Fix 3: control_center_close (month-end close checklist override) ────

// newControlCenterCloseRequest builds a Gin test context for PATCH
// /api/v1/tenants/current/control-center-close — tenant resolved from
// context (extractTenantID), mirroring UpdateRenterPaymentPolicy's "current"
// (agency self-service) shape rather than UpdateFeatureFlags' admin-targeted
// :id shape.
func newControlCenterCloseRequest(t *testing.T, tenantID domain.ID, body []byte) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPatch, "/api/v1/tenants/current/control-center-close", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	setupSettingsTestContext(c, tenantID)
	return c, w
}

func newTestTenantForSettings(tenantID domain.ID, settings tenantDomain.TenantSettings) *tenantDomain.Tenant {
	return &tenantDomain.Tenant{
		AggregateRoot: domain.NewAggregateRoot(tenantID, tenantID, domain.NewID()),
		Settings:      settings,
	}
}

func TestUpdateControlCenterClose(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("disable the checklist entirely", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		tenantID := domain.NewID()

		repo.On("FindByID", mock.Anything, tenantID).
			Return(newTestTenantForSettings(tenantID, tenantDomain.TenantSettings{}), nil)
		repo.On("UpdateControlCenterClose", mock.Anything, tenantID, mock.MatchedBy(func(cfg tenantDomain.ControlCenterCloseConfig) bool {
			return cfg.Enabled != nil && !*cfg.Enabled
		})).Return(nil)

		body, _ := json.Marshal(map[string]interface{}{"enabled": false})
		c, w := newControlCenterCloseRequest(t, tenantID, body)

		h.UpdateControlCenterClose(c)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp struct {
			Data UpdateControlCenterCloseResponse `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.False(t, resp.Data.Enabled)
		repo.AssertExpectations(t)
	})

	t.Run("restrict to a task-key subset, merging onto the current override", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		tenantID := domain.NewID()

		enabled := true
		existing := tenantDomain.TenantSettings{
			ControlCenterClose: tenantDomain.ControlCenterCloseConfig{Enabled: &enabled},
		}
		repo.On("FindByID", mock.Anything, tenantID).
			Return(newTestTenantForSettings(tenantID, existing), nil)
		repo.On("UpdateControlCenterClose", mock.Anything, tenantID, mock.MatchedBy(func(cfg tenantDomain.ControlCenterCloseConfig) bool {
			return cfg.Enabled != nil && *cfg.Enabled &&
				len(cfg.TaskKeys) == 2 && cfg.TaskKeys[0] == "receipts_reconciled" && cfg.TaskKeys[1] == "exceptions_cleared"
		})).Return(nil)

		body, _ := json.Marshal(map[string]interface{}{"task_keys": []string{"receipts_reconciled", "exceptions_cleared"}})
		c, w := newControlCenterCloseRequest(t, tenantID, body)

		h.UpdateControlCenterClose(c)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp struct {
			Data UpdateControlCenterCloseResponse `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.True(t, resp.Data.Enabled)
		assert.Equal(t, []string{"receipts_reconciled", "exceptions_cleared"}, resp.Data.TaskKeys)
		repo.AssertExpectations(t)
	})

	t.Run("repo error surfaces as 500", func(t *testing.T) {
		repo := new(mockTenantSettingsRepo)
		h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
		tenantID := domain.NewID()

		repo.On("FindByID", mock.Anything, tenantID).
			Return(newTestTenantForSettings(tenantID, tenantDomain.TenantSettings{}), nil)
		repo.On("UpdateControlCenterClose", mock.Anything, tenantID, mock.Anything).Return(errors.New("db down"))

		body, _ := json.Marshal(map[string]interface{}{"enabled": false})
		c, w := newControlCenterCloseRequest(t, tenantID, body)

		h.UpdateControlCenterClose(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		repo.AssertExpectations(t)
	})
}
