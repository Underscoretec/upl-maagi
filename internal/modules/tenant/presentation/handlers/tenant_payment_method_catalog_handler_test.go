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
)

// fakePaymentMethodCatalogPort is a lightweight test double for
// PaymentMethodCatalogPort — a plain struct (not a testify mock) is enough
// here because the handler's only interactions are "resolve once" and
// "invalidate once", both easy to assert by inspecting recorded calls.
type fakePaymentMethodCatalogPort struct {
	resolveResult   []customizations.PaymentMethodWithProvenance
	resolveErr      error
	invalidateCalls []domain.ID
	lastResolveCtx  context.Context
	lastResolveTID  domain.ID
	lastResolveRegP string
}

func (f *fakePaymentMethodCatalogPort) ResolveWithProvenance(ctx context.Context, tenantID domain.ID, regulatoryProfile string) ([]customizations.PaymentMethodWithProvenance, error) {
	f.lastResolveCtx = ctx
	f.lastResolveTID = tenantID
	f.lastResolveRegP = regulatoryProfile
	return f.resolveResult, f.resolveErr
}

func (f *fakePaymentMethodCatalogPort) InvalidateCacheForTenant(tenantID domain.ID) {
	f.invalidateCalls = append(f.invalidateCalls, tenantID)
}

// dispatchPutPaymentMethodCatalog wires ReplacePaymentMethodCatalog to a
// request body and tenant context, mirroring dispatchPutFeeCatalog.
func dispatchPutPaymentMethodCatalog(
	t *testing.T, h *TenantSettingsHandler, tenantID domain.ID, body any,
) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPut, "/api/v1/tenants/current/payment-method-catalog", bytes.NewReader(raw))
	c.Request.Header.Set("Content-Type", "application/json")
	setupSettingsTestContext(c, tenantID)
	h.ReplacePaymentMethodCatalog(c)
	return w
}

// dispatchGetPaymentMethodCatalog wires GetPaymentMethodCatalog. When
// withTenantContext is false, tenant_id is deliberately omitted from the Gin
// context to exercise the same "no tenant context" guard every other Stage C
// endpoint relies on (extractTenantID).
func dispatchGetPaymentMethodCatalog(
	t *testing.T, h *TenantSettingsHandler, tenantID domain.ID, withTenantContext bool,
) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/api/v1/tenants/current/payment-method-catalog", nil)
	if withTenantContext {
		setupSettingsTestContext(c, tenantID)
	}
	h.GetPaymentMethodCatalog(c)
	return w
}

// ─── C1 — PUT /current/payment-method-catalog ────────────────────────────────

func TestReplacePaymentMethodCatalog_Happy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	catalogPort := &fakePaymentMethodCatalogPort{}
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	h.SetPaymentMethodCatalog(catalogPort)
	tenantID := domain.NewID()

	entries := []customizations.PaymentMethodDef{
		{Code: "cash", LabelEN: "Cash", LabelFR: "Espèces", SortOrder: 1},
		{Code: "my_custom_wallet", LabelEN: "My Wallet", LabelFR: "Mon Portefeuille", SortOrder: 2, SettlesAsync: true},
	}
	repo.On("UpdatePaymentMethodCatalog", mock.Anything, tenantID, mock.MatchedBy(func(c []customizations.PaymentMethodDef) bool {
		return len(c) == 2 && c[0].Code == "cash" && c[1].Code == "my_custom_wallet"
	})).Return(nil)

	w := dispatchPutPaymentMethodCatalog(t, h, tenantID, map[string]any{"payment_method_catalog": entries})
	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
	repo.AssertCalled(t, "UpdatePaymentMethodCatalog", mock.Anything, tenantID, mock.Anything)

	// C2 — cache invalidation happens on every successful write.
	require.Len(t, catalogPort.invalidateCalls, 1)
	assert.Equal(t, tenantID, catalogPort.invalidateCalls[0])

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, ok := resp["data"].(map[string]any)
	require.True(t, ok, "data must be an object")
	saved, ok := data["payment_method_catalog"].([]any)
	require.True(t, ok, "payment_method_catalog must be an array")
	assert.Len(t, saved, 2)
}

func TestReplacePaymentMethodCatalog_EmptyArrayAllowed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	catalogPort := &fakePaymentMethodCatalogPort{}
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	h.SetPaymentMethodCatalog(catalogPort)
	tenantID := domain.NewID()

	repo.On("UpdatePaymentMethodCatalog", mock.Anything, tenantID, mock.MatchedBy(func(c []customizations.PaymentMethodDef) bool {
		return len(c) == 0
	})).Return(nil)

	w := dispatchPutPaymentMethodCatalog(t, h, tenantID, map[string]any{"payment_method_catalog": []customizations.PaymentMethodDef{}})
	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Len(t, catalogPort.invalidateCalls, 1)
}

func TestReplacePaymentMethodCatalog_EmptyCodeRejected(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	catalogPort := &fakePaymentMethodCatalogPort{}
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	h.SetPaymentMethodCatalog(catalogPort)
	tenantID := domain.NewID()

	entries := []customizations.PaymentMethodDef{
		{Code: "cash", LabelEN: "Cash", LabelFR: "Espèces"},
		{Code: "   ", LabelEN: "Blank", LabelFR: "Vide"},
	}

	w := dispatchPutPaymentMethodCatalog(t, h, tenantID, map[string]any{"payment_method_catalog": entries})
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "TENANT_PAYMENT_METHOD_CATALOG_EMPTY_CODE", decodeErrorCode(t, w.Body.Bytes()))
	repo.AssertNotCalled(t, "UpdatePaymentMethodCatalog", mock.Anything, mock.Anything, mock.Anything)
	assert.Empty(t, catalogPort.invalidateCalls, "cache must not be invalidated when the write is rejected")
}

func TestReplacePaymentMethodCatalog_DuplicateCodeRejected(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	catalogPort := &fakePaymentMethodCatalogPort{}
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	h.SetPaymentMethodCatalog(catalogPort)
	tenantID := domain.NewID()

	entries := []customizations.PaymentMethodDef{
		{Code: "cash", LabelEN: "Cash", LabelFR: "Espèces"},
		{Code: "cash", LabelEN: "Cash Again", LabelFR: "Encore"},
	}

	w := dispatchPutPaymentMethodCatalog(t, h, tenantID, map[string]any{"payment_method_catalog": entries})
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "TENANT_PAYMENT_METHOD_CATALOG_DUPLICATE_CODE", decodeErrorCode(t, w.Body.Bytes()))
	repo.AssertNotCalled(t, "UpdatePaymentMethodCatalog", mock.Anything, mock.Anything, mock.Anything)
}

// TestReplacePaymentMethodCatalog_CustomCodeAllowed proves Stage C decision
// #2: a code absent from any known platform/pack vocabulary is NOT rejected
// by the handler's own validation (catalog-membership checks happen
// downstream, at C7's write-time validators, not here).
func TestReplacePaymentMethodCatalog_CustomCodeAllowed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	h.SetPaymentMethodCatalog(&fakePaymentMethodCatalogPort{})
	tenantID := domain.NewID()

	entries := []customizations.PaymentMethodDef{
		{Code: "brand_new_agency_wallet", LabelEN: "Wallet", LabelFR: "Portefeuille"},
	}
	repo.On("UpdatePaymentMethodCatalog", mock.Anything, tenantID, mock.Anything).Return(nil)

	w := dispatchPutPaymentMethodCatalog(t, h, tenantID, map[string]any{"payment_method_catalog": entries})
	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
}

// TestReplacePaymentMethodCatalog_NoTenantContext_Unauthorized exercises the
// same guard every other Stage C / fee-catalog endpoint relies on
// (extractTenantID) — no tenant_id in the Gin context (i.e. auth/tenant-
// context middleware didn't run) yields 401, never a partial write.
func TestReplacePaymentMethodCatalog_NoTenantContext_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	h.SetPaymentMethodCatalog(&fakePaymentMethodCatalogPort{})

	raw, err := json.Marshal(map[string]any{"payment_method_catalog": []customizations.PaymentMethodDef{{Code: "cash"}}})
	require.NoError(t, err)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPut, "/api/v1/tenants/current/payment-method-catalog", bytes.NewReader(raw))
	c.Request.Header.Set("Content-Type", "application/json")
	// Deliberately no setupSettingsTestContext call.
	h.ReplacePaymentMethodCatalog(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	repo.AssertNotCalled(t, "UpdatePaymentMethodCatalog", mock.Anything, mock.Anything, mock.Anything)
}

func TestReplacePaymentMethodCatalog_RepoErrorSkipsInvalidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	catalogPort := &fakePaymentMethodCatalogPort{}
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	h.SetPaymentMethodCatalog(catalogPort)
	tenantID := domain.NewID()

	entries := []customizations.PaymentMethodDef{{Code: "cash"}}
	repo.On("UpdatePaymentMethodCatalog", mock.Anything, tenantID, mock.Anything).
		Return(errors.New("boom"))

	w := dispatchPutPaymentMethodCatalog(t, h, tenantID, map[string]any{"payment_method_catalog": entries})
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Empty(t, catalogPort.invalidateCalls, "cache must not be invalidated when the persist fails")
}

// ─── C1b — GET /current/payment-method-catalog (provenance read) ────────────

func TestGetPaymentMethodCatalog_Happy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	tenantID := domain.NewID()
	repo.On("FindByID", mock.Anything, tenantID).Return(&tenantDomain.Tenant{
		Settings: tenantDomain.TenantSettings{RegulatoryProfile: "west_africa"},
	}, nil)

	catalogPort := &fakePaymentMethodCatalogPort{
		resolveResult: []customizations.PaymentMethodWithProvenance{
			{Code: "cash", LabelEN: "Cash", LabelFR: "Espèces", SortOrder: 1, Enabled: true, Source: customizations.PaymentMethodSourceDefault},
			{Code: "moov_money", LabelEN: "Moov Money", LabelFR: "Moov Money", SortOrder: 2, Enabled: false, Source: customizations.PaymentMethodSourceOverride},
			{Code: "my_custom_wallet", LabelEN: "My Wallet", LabelFR: "Mon Portefeuille", SortOrder: 3, Enabled: true, Source: customizations.PaymentMethodSourceCustom},
		},
	}
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	h.SetPaymentMethodCatalog(catalogPort)

	w := dispatchGetPaymentMethodCatalog(t, h, tenantID, true)
	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, "west_africa", catalogPort.lastResolveRegP, "handler must resolve the tenant's regulatory profile before calling the port")

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data := resp["data"].(map[string]any)
	methods := data["methods"].([]any)
	require.Len(t, methods, 3)

	bySource := map[string]string{}
	for _, raw := range methods {
		m := raw.(map[string]any)
		bySource[m["code"].(string)] = m["source"].(string)
	}
	assert.Equal(t, "default", bySource["cash"])
	assert.Equal(t, "override", bySource["moov_money"])
	assert.Equal(t, "custom", bySource["my_custom_wallet"])

	// The disabled override must still be present in the payload (not
	// filtered out) — that's the whole point of C1b vs GET /payments/methods.
	for _, raw := range methods {
		m := raw.(map[string]any)
		if m["code"].(string) == "moov_money" {
			assert.Equal(t, false, m["enabled"])
		}
	}
}

func TestGetPaymentMethodCatalog_NotWired_ServiceUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	// Deliberately no SetPaymentMethodCatalog call.
	tenantID := domain.NewID()

	w := dispatchGetPaymentMethodCatalog(t, h, tenantID, true)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.Equal(t, "TENANT_PAYMENT_METHOD_CATALOG_UNAVAILABLE", decodeErrorCode(t, w.Body.Bytes()))
}

func TestGetPaymentMethodCatalog_NoTenantContext_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	h.SetPaymentMethodCatalog(&fakePaymentMethodCatalogPort{})

	w := dispatchGetPaymentMethodCatalog(t, h, domain.ID{}, false)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
