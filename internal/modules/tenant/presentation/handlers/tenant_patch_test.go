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

// PatchTenant tests focus on the dispatcher's discriminator + validation
// surface (the surface that can't be reached by a stubbed-service test).
// Success-path tests live in the integration suite where the tenant
// service has real wiring.

func newPatchRequest(t *testing.T, tenantID string, body map[string]any) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	c.Request = httptest.NewRequest(http.MethodPatch, "/api/v1/tenants/"+tenantID, bytes.NewReader(raw))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: tenantID}}
	return c, w
}

func TestPatchTenant_InvalidTenantIDReturns400(t *testing.T) {
	h := NewTenantHandler(nil, nil, config.DefaultFeatureFlags())
	c, w := newPatchRequest(t, "not-a-uuid", map[string]any{"action": "suspend", "reason": "test"})

	h.PatchTenant(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid tenant ID format")
}

func TestPatchTenant_MissingActionReturns400WithCode(t *testing.T) {
	h := NewTenantHandler(nil, nil, config.DefaultFeatureFlags())
	c, w := newPatchRequest(t, domain.NewID().String(), map[string]any{
		"reason": "I forgot to set action",
	})

	h.PatchTenant(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "TENANT_ACTION_MISSING")
	assert.Contains(t, w.Body.String(), "Use PUT /tenants/:id for full-resource updates")
}

func TestPatchTenant_UnknownActionReturns400WithCode(t *testing.T) {
	h := NewTenantHandler(nil, nil, config.DefaultFeatureFlags())
	c, w := newPatchRequest(t, domain.NewID().String(), map[string]any{
		"action": "nuke_from_orbit",
		"reason": "scorched-earth time",
	})

	h.PatchTenant(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "TENANT_ACTION_UNKNOWN")
	assert.Contains(t, w.Body.String(), "suspend, activate, reset")
}

func TestPatchTenant_MixesActionAndFieldEditReturns400(t *testing.T) {
	h := NewTenantHandler(nil, nil, config.DefaultFeatureFlags())
	c, w := newPatchRequest(t, domain.NewID().String(), map[string]any{
		"action": "suspend",
		"reason": "audit",
		"name":   "Renamed Tenant", // field-edit alongside transition — illegal
	})

	h.PatchTenant(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "TENANT_BODY_MIXES_TRANSITION_AND_EDIT")
}

func TestPatchTenant_SuspendWithoutReasonReturns400(t *testing.T) {
	h := NewTenantHandler(nil, nil, config.DefaultFeatureFlags())
	c, w := newPatchRequest(t, domain.NewID().String(), map[string]any{
		"action": "suspend",
		// reason missing
	})

	h.PatchTenant(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "TENANT_ACTION_FIELD_MISSING")
	assert.Contains(t, w.Body.String(), "suspend")
	assert.Contains(t, w.Body.String(), "reason")
}

func TestPatchTenant_ResetWithoutReasonReturns400(t *testing.T) {
	h := NewTenantHandler(nil, nil, config.DefaultFeatureFlags())
	c, w := newPatchRequest(t, domain.NewID().String(), map[string]any{
		"action":       "reset",
		"confirmation": "Some Name",
		// reason missing
	})

	h.PatchTenant(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "TENANT_ACTION_FIELD_MISSING")
	assert.Contains(t, w.Body.String(), "reset")
}

func TestPatchTenant_ResetWithoutConfirmationReturns400(t *testing.T) {
	h := NewTenantHandler(nil, nil, config.DefaultFeatureFlags())
	c, w := newPatchRequest(t, domain.NewID().String(), map[string]any{
		"action": "reset",
		"reason": "QA wipe",
		// confirmation missing
	})

	h.PatchTenant(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "TENANT_ACTION_FIELD_MISSING")
	assert.Contains(t, w.Body.String(), "confirmation")
}

// PatchTenantRequest_HasFieldEdits — direct unit test for the
// mutual-exclusion helper, independent of the HTTP layer.
func TestPatchTenantRequest_HasFieldEdits(t *testing.T) {
	assert.False(t, PatchTenantRequest{}.HasFieldEdits(), "empty request has no field edits")
	assert.False(t, PatchTenantRequest{Action: "suspend"}.HasFieldEdits(),
		"action-only is not a field edit")

	name := "Renamed"
	assert.True(t, PatchTenantRequest{Name: &name}.HasFieldEdits(),
		"name set means a field edit is present")
}

