package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

// TestBuildAccountStatementPreviewData_ValidParams_ReturnsRawStrings verifies
// the preview helper re-emits ?lease_id=/?from=/?to= as the raw string keys
// the RenterAccountStatementAssembler's options map expects, after validating
// them through the shared parseStatementQuery parser.
func TestBuildAccountStatementPreviewData_ValidParams_ReturnsRawStrings(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	leaseID := domain.NewID()
	c.Request = httptest.NewRequest(http.MethodGet,
		"/?lease_id="+leaseID.String()+"&from=2026-01-01&to=2026-01-31", nil)

	data, err := buildAccountStatementPreviewData(c)
	require.NoError(t, err)
	assert.Equal(t, leaseID.String(), data["lease_id"])
	assert.Equal(t, "2026-01-01", data["from"])
	assert.Equal(t, "2026-01-31", data["to"])
}

// TestBuildAccountStatementPreviewData_NoParams_ReturnsEmptyMap verifies the
// optional query params are genuinely optional.
func TestBuildAccountStatementPreviewData_NoParams_ReturnsEmptyMap(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	data, err := buildAccountStatementPreviewData(c)
	require.NoError(t, err)
	assert.Empty(t, data)
}

// TestBuildAccountStatementPreviewData_InvalidDate_PropagatesParseError
// verifies invalid query params are rejected before reaching the assembler
// (same validation the computed-statement endpoint applies).
func TestBuildAccountStatementPreviewData_InvalidDate_PropagatesParseError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/?from=not-a-date", nil)

	_, err := buildAccountStatementPreviewData(c)
	assert.Error(t, err)
}

// TestPreviewRenterAccountStatement_NoDocumentService_Returns503 is the #4
// wiring regression test: without a DocumentGenerationService wired, the
// agency preview endpoint fails loud (503) instead of panicking or silently
// degrading — matching the "fail loud on missing module deps" convention
// also used by GetRenterAccountStatement.
func TestPreviewRenterAccountStatement_NoDocumentService_Returns503(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	tenantID := domain.NewID()
	renterID := domain.NewID()
	c.Set("tenant_id", tenantID)
	c.Set("user_id", domain.NewID())
	c.Params = gin.Params{{Key: "id", Value: renterID.String()}}
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	handler := &RenterProfileHandler{} // documentService intentionally nil
	handler.PreviewRenterAccountStatement(c)

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}

// TestPreviewMyAccountStatement_NoDocumentService_Returns503 mirrors the
// above for the renter-portal self-service preview endpoint.
func TestPreviewMyAccountStatement_NoDocumentService_Returns503(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	handler := &RenterPortalHandler{} // documentService (and renterRepo) intentionally nil
	handler.PreviewMyAccountStatement(c)

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
