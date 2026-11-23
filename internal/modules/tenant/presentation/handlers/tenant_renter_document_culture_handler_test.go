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

	"maagi/internal/modules/tenant/application/resolvers"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
)

// fakeRDCTenantReader / fakeRDCPackReader are minimal structural test doubles
// for the resolver's narrow, unexported L2/L1 ports (interface satisfaction
// in Go is structural — the handler test package never needs to name those
// unexported interface types to pass a value through
// resolvers.NewRenterDocumentCultureResolver).
type fakeRDCTenantReader struct {
	value customizations.RenterDocumentCulture
	err   error
}

func (f fakeRDCTenantReader) GetRenterDocumentCulture(_ context.Context, _ domain.ID) (customizations.RenterDocumentCulture, error) {
	return f.value, f.err
}

type fakeRDCPackReader struct {
	value customizations.RenterDocumentCulture
	err   error
}

func (f fakeRDCPackReader) GetRenterDocumentCultureForTenant(_ context.Context, _ domain.ID) (customizations.RenterDocumentCulture, error) {
	return f.value, f.err
}

// dispatchGetRenterDocumentCulture wires GetRenterDocumentCulture. When
// withTenantContext is false, tenant_id is deliberately omitted to exercise
// the same "no tenant context" guard the sibling reads rely on.
func dispatchGetRenterDocumentCulture(
	t *testing.T, h *TenantSettingsHandler, tenantID domain.ID, withTenantContext bool,
) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/api/v1/tenants/current/renter-document-culture", nil)
	if withTenantContext {
		setupSettingsTestContext(c, tenantID)
	}
	h.GetRenterDocumentCulture(c)
	return w
}

func TestGetRenterDocumentCulture_Happy_TenantOverride(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	h.SetRenterDocumentCultureResolver(resolvers.NewRenterDocumentCultureResolver(
		fakeRDCTenantReader{value: customizations.RenterDocumentCultureInvoiceFirst},
		fakeRDCPackReader{value: customizations.RenterDocumentCultureNoticeFirst},
	))
	tenantID := domain.NewID()

	w := dispatchGetRenterDocumentCulture(t, h, tenantID, true)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data := resp["data"].(map[string]any)
	assert.Equal(t, "invoice_first", data["renter_document_culture"])
	assert.Equal(t, "tenant", data["source"])
}

func TestGetRenterDocumentCulture_Happy_CountryPackDefault(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	h.SetRenterDocumentCultureResolver(resolvers.NewRenterDocumentCultureResolver(
		fakeRDCTenantReader{value: ""},
		fakeRDCPackReader{value: customizations.RenterDocumentCultureNoticeFirst},
	))
	tenantID := domain.NewID()

	w := dispatchGetRenterDocumentCulture(t, h, tenantID, true)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data := resp["data"].(map[string]any)
	assert.Equal(t, "notice_first", data["renter_document_culture"])
	assert.Equal(t, "country", data["source"])
}

func TestGetRenterDocumentCulture_Happy_PlatformDefault(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	h.SetRenterDocumentCultureResolver(resolvers.NewRenterDocumentCultureResolver(
		fakeRDCTenantReader{value: ""},
		fakeRDCPackReader{value: ""},
	))
	tenantID := domain.NewID()

	w := dispatchGetRenterDocumentCulture(t, h, tenantID, true)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data := resp["data"].(map[string]any)
	assert.Equal(t, "notice_first", data["renter_document_culture"])
	assert.Equal(t, "default", data["source"])
}

func TestGetRenterDocumentCulture_NotWired_ServiceUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	// Deliberately no SetRenterDocumentCultureResolver call.
	tenantID := domain.NewID()

	w := dispatchGetRenterDocumentCulture(t, h, tenantID, true)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.Equal(t, "TENANT_RENTER_DOCUMENT_CULTURE_UNAVAILABLE", decodeErrorCode(t, w.Body.Bytes()))
}

func TestGetRenterDocumentCulture_NoTenantContext_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	h.SetRenterDocumentCultureResolver(resolvers.NewRenterDocumentCultureResolver(
		fakeRDCTenantReader{value: ""},
		fakeRDCPackReader{value: ""},
	))

	w := dispatchGetRenterDocumentCulture(t, h, domain.ID{}, false)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestGetRenterDocumentCulture_ResolverError_InternalServerError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	h.SetRenterDocumentCultureResolver(resolvers.NewRenterDocumentCultureResolver(
		fakeRDCTenantReader{err: assert.AnError},
		fakeRDCPackReader{value: ""},
	))
	tenantID := domain.NewID()

	w := dispatchGetRenterDocumentCulture(t, h, tenantID, true)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
