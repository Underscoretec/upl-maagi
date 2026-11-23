package handlers

// P10b — Extend filter parity on renter/owner account-list endpoints.
// Handler-level unit tests for parseRenterAccountListFilters and parseOwnerAccountListFilters,
// and for the extended ListRenterAccounts / ListOwnerAccounts handlers.
//
// Tests validate:
//   - status allow-list per tab (renter vs owner)
//   - property_code / renter_code length limit (max 32)
//   - date_from / date_to parsing + cross-field range check
//   - amount_min / amount_max validation + cross-field check
//   - q accepted without restriction
//   - category, entry_type, source_type silently ignored (no 400)
//   - happy path: 200 + standard envelope

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// --- helpers ---

// setupP10bRouter wires the two account-list endpoints with the mock services.
func setupP10bRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	renterSvc := &MockRenterAccountService{accounts: []*domain.RenterAccount{}, total: 0}
	ownerSvc := &MockOwnerAccountService{}
	h := NewAccountHandler(renterSvc, ownerSvc, nil, nil)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", sharedDomain.NewID())
		c.Set("user_id", sharedDomain.NewID())
		c.Next()
	})
	r.GET("/accounts/renters", h.ListRenterAccounts)
	r.GET("/accounts/owners", h.ListOwnerAccounts)
	return r
}

func getP10b(r *gin.Engine, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func parseP10bCode(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	code, _ := body["code"].(string)
	return code
}

// =============================================================================
// Renter tab — status allow-list
// =============================================================================

func TestP10b_Renter_InvalidStatus(t *testing.T) {
	r := setupP10bRouter(t)
	w := getP10b(r, "/accounts/renters?status=bogus")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_status", parseP10bCode(t, w))
}

func TestP10b_Renter_ValidStatuses(t *testing.T) {
	r := setupP10bRouter(t)
	for _, s := range []string{
		"current", "in_arrears", "settling", "awaiting_payment",
		"awaiting_refund", "in_collections", "settled", "written_off",
	} {
		w := getP10b(r, "/accounts/renters?status="+s)
		assert.Equal(t, http.StatusOK, w.Code, "valid renter status %q", s)
	}
}

// =============================================================================
// Owner tab — status allow-list
// =============================================================================

func TestP10b_Owner_InvalidStatus(t *testing.T) {
	r := setupP10bRouter(t)
	w := getP10b(r, "/accounts/owners?status=bogus")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_status", parseP10bCode(t, w))
}

func TestP10b_Owner_ValidStatuses(t *testing.T) {
	r := setupP10bRouter(t)
	for _, s := range []string{"active", "pending_payout", "payout_processing", "overpaid", "suspended", "closed"} {
		w := getP10b(r, "/accounts/owners?status="+s)
		assert.Equal(t, http.StatusOK, w.Code, "valid owner status %q", s)
	}
}

// =============================================================================
// property_code length limit
// =============================================================================

func TestP10b_PropertyCode_TooLong(t *testing.T) {
	r := setupP10bRouter(t)
	long := "ABCDEFGHIJKLMNOPQRSTUVWXYZ1234567" // 33 chars
	for _, path := range []string{
		"/accounts/renters?property_code=" + long,
		"/accounts/owners?property_code=" + long,
	} {
		w := getP10b(r, path)
		assert.Equal(t, http.StatusBadRequest, w.Code, path)
		assert.Equal(t, "invalid_code_format", parseP10bCode(t, w), path)
	}
}

func TestP10b_PropertyCode_AcceptedShort(t *testing.T) {
	r := setupP10bRouter(t)
	for _, path := range []string{
		"/accounts/renters?property_code=PROP-",
		"/accounts/owners?property_code=PROP-",
	} {
		w := getP10b(r, path)
		assert.Equal(t, http.StatusOK, w.Code, path)
	}
}

// =============================================================================
// renter_code — only on renter endpoint; silently ignored on owner
// =============================================================================

func TestP10b_RenterCode_TooLong(t *testing.T) {
	r := setupP10bRouter(t)
	long := "ABCDEFGHIJKLMNOPQRSTUVWXYZ1234567" // 33 chars
	w := getP10b(r, "/accounts/renters?renter_code="+long)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_code_format", parseP10bCode(t, w))
}

func TestP10b_RenterCode_AcceptedOnRenterTab(t *testing.T) {
	r := setupP10bRouter(t)
	w := getP10b(r, "/accounts/renters?renter_code=RC-001")
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestP10b_RenterCode_SilentlyIgnoredOnOwnerTab(t *testing.T) {
	r := setupP10bRouter(t)
	// renter_code is not a param parsed by parseOwnerAccountListFilters — no error
	w := getP10b(r, "/accounts/owners?renter_code=RC-001")
	assert.Equal(t, http.StatusOK, w.Code)
}

// =============================================================================
// date_from / date_to
// =============================================================================

func TestP10b_Renter_InvalidDateFrom(t *testing.T) {
	r := setupP10bRouter(t)
	w := getP10b(r, "/accounts/renters?date_from=not-a-date")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_date_range", parseP10bCode(t, w))
}

func TestP10b_Owner_InvalidDateTo(t *testing.T) {
	r := setupP10bRouter(t)
	w := getP10b(r, "/accounts/owners?date_to=not-a-date")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_date_range", parseP10bCode(t, w))
}

func TestP10b_Renter_DateFromAfterDateTo(t *testing.T) {
	r := setupP10bRouter(t)
	w := getP10b(r, "/accounts/renters?date_from=2026-05-01&date_to=2026-04-01")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_date_range", parseP10bCode(t, w))
}

func TestP10b_Renter_ValidDateRange(t *testing.T) {
	r := setupP10bRouter(t)
	w := getP10b(r, "/accounts/renters?date_from=2025-01-01&date_to=2026-01-01")
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestP10b_Owner_ValidDateRange(t *testing.T) {
	r := setupP10bRouter(t)
	w := getP10b(r, "/accounts/owners?date_from=2025-01-01&date_to=2026-01-01")
	assert.Equal(t, http.StatusOK, w.Code)
}

// =============================================================================
// amount_min / amount_max
// =============================================================================

func TestP10b_Renter_NegativeAmountMin(t *testing.T) {
	r := setupP10bRouter(t)
	w := getP10b(r, "/accounts/renters?amount_min=-1")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_amount_range", parseP10bCode(t, w))
}

func TestP10b_Owner_AmountMaxLessThanMin(t *testing.T) {
	r := setupP10bRouter(t)
	w := getP10b(r, "/accounts/owners?amount_min=1000&amount_max=500")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_amount_range", parseP10bCode(t, w))
}

func TestP10b_Renter_ValidAmountRange(t *testing.T) {
	r := setupP10bRouter(t)
	w := getP10b(r, "/accounts/renters?amount_min=0&amount_max=100000")
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestP10b_Owner_ValidAmountRange(t *testing.T) {
	r := setupP10bRouter(t)
	w := getP10b(r, "/accounts/owners?amount_min=500&amount_max=100000")
	assert.Equal(t, http.StatusOK, w.Code)
}

// =============================================================================
// Silently ignored params (category, entry_type, source_type)
// =============================================================================

func TestP10b_Renter_CategoryIgnored(t *testing.T) {
	r := setupP10bRouter(t)
	// These would return 400 on the ledger endpoint but are silently ignored on account-list
	for _, q := range []string{
		"category=rent_collection",
		"category=bogus_category",
		"entry_type=charge",
		"entry_type=bogus_type",
		"source_type=manual",
		"source_type=bogus_src",
	} {
		w := getP10b(r, "/accounts/renters?"+q)
		assert.Equal(t, http.StatusOK, w.Code, "renter tab: %q should be silently ignored", q)
	}
}

func TestP10b_Owner_CategoryIgnored(t *testing.T) {
	r := setupP10bRouter(t)
	for _, q := range []string{
		"category=rent_collection",
		"entry_type=charge",
		"source_type=manual",
		"renter_code=RC-001", // owner endpoint does not parse renter_code
	} {
		w := getP10b(r, "/accounts/owners?"+q)
		assert.Equal(t, http.StatusOK, w.Code, "owner tab: %q should be silently ignored", q)
	}
}

// =============================================================================
// q free-text search
// =============================================================================

func TestP10b_Q_Accepted(t *testing.T) {
	r := setupP10bRouter(t)
	for _, path := range []string{
		"/accounts/renters?q=Dupont",
		"/accounts/owners?q=Smith",
	} {
		w := getP10b(r, path)
		assert.Equal(t, http.StatusOK, w.Code, path)
	}
}

// =============================================================================
// Happy path — standard response envelope
// =============================================================================

func TestP10b_Renter_HappyPath_ResponseEnvelope(t *testing.T) {
	r := setupP10bRouter(t)
	w := getP10b(r, "/accounts/renters?status=in_arrears&property_code=PROP-&renter_code=RC-&q=test&date_from=2025-01-01&date_to=2026-01-01&amount_min=0&amount_max=500000")
	require.Equal(t, http.StatusOK, w.Code)
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, true, body["success"])
	data, ok := body["data"].(map[string]interface{})
	require.True(t, ok, "data should be an object")
	assert.Contains(t, data, "accounts")
	assert.Contains(t, data, "total_count")
	assert.Contains(t, data, "page")
	assert.Contains(t, data, "page_size")
	assert.Contains(t, data, "total_pages")
}

func TestP10b_Owner_HappyPath_ResponseEnvelope(t *testing.T) {
	r := setupP10bRouter(t)
	w := getP10b(r, "/accounts/owners?status=active&property_code=PROP-&q=test&date_from=2025-01-01&date_to=2026-01-01&amount_min=0&amount_max=500000")
	require.Equal(t, http.StatusOK, w.Code)
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, true, body["success"])
	data, ok := body["data"].(map[string]interface{})
	require.True(t, ok, "data should be an object")
	assert.Contains(t, data, "accounts")
	assert.Contains(t, data, "total_count")
}
