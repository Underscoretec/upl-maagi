package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
)

// Version-port methods on the existing mock so it also satisfies settingsVersionPort.
func (m *mockTenantSettingsRepo) ListSettingsVersions(ctx context.Context, tenantID domain.ID) ([]tenantDomain.TenantSettingsVersion, error) {
	args := m.Called(ctx, tenantID)
	if v, ok := args.Get(0).([]tenantDomain.TenantSettingsVersion); ok {
		return v, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockTenantSettingsRepo) RollbackSettings(ctx context.Context, tenantID domain.ID, toVersion int, changedBy *domain.ID, reason string) error {
	args := m.Called(ctx, tenantID, toVersion, changedBy, reason)
	return args.Error(0)
}

func settingsVersionsTestContext(method, target, body string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	var rdr *bytes.Reader
	if body != "" {
		rdr = bytes.NewReader([]byte(body))
	} else {
		rdr = bytes.NewReader(nil)
	}
	c.Request = httptest.NewRequest(method, target, rdr)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set("tenant_id", domain.NewID())
	return c, w
}

func TestGetSettingsHistory_Success(t *testing.T) {
	repo := &mockTenantSettingsRepo{}
	repo.On("ListSettingsVersions", mock.Anything, mock.Anything).Return([]tenantDomain.TenantSettingsVersion{
		{Version: 2, ChangeKind: "set", Reason: "owner_statement_attribution_mode"},
		{Version: 1, ChangeKind: "backfill", Reason: "initial snapshot"},
	}, nil)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())

	c, w := settingsVersionsTestContext(http.MethodGet, "/api/v1/tenants/current/settings/history", "")
	h.GetSettingsHistory(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200; body=%s", w.Code, w.Body.String())
	}
	var env map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &env)
	if got := len(env["data"].([]any)); got != 2 {
		t.Fatalf("history len=%d, want 2", got)
	}
	repo.AssertExpectations(t)
}

func TestRollbackSettings_RejectsBadVersion(t *testing.T) {
	repo := &mockTenantSettingsRepo{}
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())

	c, w := settingsVersionsTestContext(http.MethodPost, "/api/v1/tenants/current/settings/rollback", `{"to_version":0}`)
	h.RollbackSettings(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400; body=%s", w.Code, w.Body.String())
	}
	// Rollback must not be attempted for an invalid version.
	repo.AssertNotCalled(t, "RollbackSettings", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestRollbackSettings_Success(t *testing.T) {
	repo := &mockTenantSettingsRepo{}
	repo.On("RollbackSettings", mock.Anything, mock.Anything, 1, mock.Anything, "restore").Return(nil)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())

	c, w := settingsVersionsTestContext(http.MethodPost, "/api/v1/tenants/current/settings/rollback", `{"to_version":1,"reason":"restore"}`)
	h.RollbackSettings(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200; body=%s", w.Code, w.Body.String())
	}
	repo.AssertExpectations(t)
}
