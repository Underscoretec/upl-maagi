package handlers

// P10 — Shared LedgerFilterBar + unified filter API contract
// Handler-level unit tests for parseLedgerFiltersP10 and the three new P10 endpoints.
//
// These tests run without a database. They validate:
//   - allow-list validation (category, entry_type, source_type, status per tab)
//   - legacy entry_type (category-meaning) → accepted, deprecation headers set
//   - tab-specific status semantics
//   - status_not_applicable / renter_code_not_applicable on agency tab
//   - pagination, date-range, amount-range, UUID validation
//   - standard response envelope shape on all three endpoints

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// p10AgencyMock implements AgencyAccountServiceInterface for P10 tests.
// It satisfies every method of the interface (including the new P10 one).
type p10AgencyMock struct {
	entries []*domain.LedgerEntry
	total   int64
	err     error
}

func (m *p10AgencyMock) GetOrCreateAccount(ctx context.Context, tenantID, userID sharedDomain.ID) (*services.AgencyAccountResponse, error) {
	return nil, nil
}
func (m *p10AgencyMock) GetAccount(ctx context.Context, id, tenantID sharedDomain.ID) (*services.AgencyAccountResponse, error) {
	return nil, nil
}
func (m *p10AgencyMock) PostIncome(ctx context.Context, req services.PostIncomeRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	return nil, nil
}
func (m *p10AgencyMock) PostExpense(ctx context.Context, req services.PostExpenseRequest, tenantID, postedBy sharedDomain.ID) (*domain.LedgerEntry, error) {
	return nil, nil
}
func (m *p10AgencyMock) GetLedgerEntries(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return m.entries, m.total, m.err
}
func (m *p10AgencyMock) GetLedgerEntriesFiltered(ctx context.Context, tenantID sharedDomain.ID, filters domain.LedgerEntryFilters, limit, offset int) ([]*domain.LedgerEntry, int64, error) {
	return m.entries, m.total, m.err
}
func (m *p10AgencyMock) GetStats(ctx context.Context, tenantID sharedDomain.ID) (*services.AgencyStatsResponse, error) {
	return nil, nil
}

// setupP10Router returns a gin.Engine wired with the three P10 ledger endpoints and
// minimal context middleware so the handler can extract tenant_id/user_id.
func setupP10Router(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	ledgerSvc := &MockLedgerService{entries: []*domain.LedgerEntry{}, total: 0}
	agencySvc := &p10AgencyMock{}
	h := NewAccountHandler(
		&MockRenterAccountService{},
		&MockOwnerAccountService{},
		agencySvc,
		ledgerSvc,
	)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", sharedDomain.NewID())
		c.Set("user_id", sharedDomain.NewID())
		c.Next()
	})
	r.GET("/accounts/renters/:id/ledger", h.GetRenterLedgerFiltered)
	r.GET("/accounts/owners/:id/ledger", h.GetOwnerLedgerFiltered)
	r.GET("/accounts/agency/ledger", h.GetAgencyLedgerFiltered)
	return r
}

// getP10 fires a GET request, optionally setting extra headers.
func getP10(r *gin.Engine, path string, headers ...map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for _, hdrs := range headers {
		for k, v := range hdrs {
			req.Header.Set(k, v)
		}
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func parseCode(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	code, _ := body["code"].(string)
	return code
}

// =============================================================================
// Category param tests
// =============================================================================

func TestP10_InvalidCategory(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	w := getP10(r, "/accounts/renters/"+id+"/ledger?category=not_a_category")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_category", parseCode(t, w))
}

func TestP10_ValidCategory(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	for _, cat := range []string{
		"rent_collection", "owner_period_payout", "vendor_payment",
		"agency_commission_earned", "renter_refund", "manual_adjustment",
	} {
		w := getP10(r, "/accounts/renters/"+id+"/ledger?category="+cat)
		assert.Equal(t, http.StatusOK, w.Code, "valid category %q", cat)
	}
}

// =============================================================================
// entry_type param tests
// =============================================================================

func TestP10_InvalidEntryType(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	w := getP10(r, "/accounts/renters/"+id+"/ledger?entry_type=bogus_type")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_entry_type", parseCode(t, w))
}

func TestP10_ValidEntryType(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	for _, et := range []string{"charge", "payment", "credit", "debit", "refund", "write_off"} {
		w := getP10(r, "/accounts/renters/"+id+"/ledger?entry_type="+et)
		assert.Equal(t, http.StatusOK, w.Code, "true entry_type %q", et)
	}
}

func TestP10_LegacyEntryType_DeprecationHeaders(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	for _, lv := range []string{"rent_payment", "commission", "payout", "opening_balance", "adjustment"} {
		w := getP10(r, "/accounts/renters/"+id+"/ledger?entry_type="+lv)
		assert.Equal(t, http.StatusOK, w.Code, "legacy entry_type=%q should be accepted", lv)
		assert.Equal(t, "true", w.Header().Get("Deprecation"), "Deprecation header for legacy entry_type=%q", lv)
		assert.NotEmpty(t, w.Header().Get("Sunset"), "Sunset header for legacy entry_type=%q", lv)
	}
}

// =============================================================================
// source_type param tests
// =============================================================================

func TestP10_InvalidSourceType(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	w := getP10(r, "/accounts/renters/"+id+"/ledger?source_type=invalid_src")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_source_type", parseCode(t, w))
}

func TestP10_ValidSourceType(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	for _, st := range []string{"import_job", "expense", "rent_payment", "manual", "system"} {
		w := getP10(r, "/accounts/renters/"+id+"/ledger?source_type="+st)
		assert.Equal(t, http.StatusOK, w.Code, "source_type=%q", st)
	}
}

// =============================================================================
// Status param tests — tab-specific allow-lists
// =============================================================================

func TestP10_StatusNotApplicable_AgencyTab(t *testing.T) {
	r := setupP10Router(t)
	w := getP10(r, "/accounts/agency/ledger?status=active")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "status_not_applicable", parseCode(t, w))
}

func TestP10_StatusRenter_ValidValues(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	for _, s := range []string{"current", "in_arrears", "settling", "awaiting_payment",
		"awaiting_refund", "in_collections", "settled", "written_off"} {
		w := getP10(r, "/accounts/renters/"+id+"/ledger?status="+s)
		assert.Equal(t, http.StatusOK, w.Code, "renter status=%q", s)
	}
}

func TestP10_StatusRenter_InvalidValue(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	// owner-only status on renter endpoint
	w := getP10(r, "/accounts/renters/"+id+"/ledger?status=pending_payout")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_status", parseCode(t, w))
}

func TestP10_StatusOwner_ValidValues(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	for _, s := range []string{"active", "pending_payout", "payout_processing", "overpaid", "suspended", "closed"} {
		w := getP10(r, "/accounts/owners/"+id+"/ledger?status="+s)
		assert.Equal(t, http.StatusOK, w.Code, "owner status=%q", s)
	}
}

func TestP10_StatusOwner_InvalidValue(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	// renter-only status on owner endpoint
	w := getP10(r, "/accounts/owners/"+id+"/ledger?status=in_arrears")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_status", parseCode(t, w))
}

// =============================================================================
// renter_code on agency tab
// =============================================================================

func TestP10_RenterCodeIgnoredOnAgencyTab(t *testing.T) {
	r := setupP10Router(t)
	// Without strict mode: silently ignored → 200
	w := getP10(r, "/accounts/agency/ledger?renter_code=R-1234")
	assert.Equal(t, http.StatusOK, w.Code, "renter_code without strict mode should be silently ignored")
}

func TestP10_RenterCodeStrictModeOnAgencyTab(t *testing.T) {
	r := setupP10Router(t)
	w := getP10(r, "/accounts/agency/ledger?renter_code=R-1234", map[string]string{"X-Strict-Filters": "true"})
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "renter_code_not_applicable", parseCode(t, w))
}

// =============================================================================
// Code format validation
// =============================================================================

func TestP10_PropertyCodeTooLong(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	longCode := "P-XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX" // > 32 chars
	w := getP10(r, "/accounts/renters/"+id+"/ledger?property_code="+longCode)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_code_format", parseCode(t, w))
}

// =============================================================================
// Amount and date range validation
// =============================================================================

func TestP10_InvalidAmountRange(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	w := getP10(r, "/accounts/renters/"+id+"/ledger?amount_min=1000&amount_max=500")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_amount_range", parseCode(t, w))
}

func TestP10_InvalidDateRange(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	w := getP10(r, "/accounts/renters/"+id+"/ledger?date_from=2026-06-01&date_to=2026-01-01")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_date_range", parseCode(t, w))
}

// =============================================================================
// UUID validation
// =============================================================================

func TestP10_InvalidPropertyIDUUID(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	w := getP10(r, "/accounts/renters/"+id+"/ledger?property_id=not-a-uuid")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_property_id", parseCode(t, w))
}

func TestP10_InvalidCounterpartyUUID(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	w := getP10(r, "/accounts/renters/"+id+"/ledger?counterparty_account_id=not-a-uuid")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_counterparty", parseCode(t, w))
}

func TestP10_InvalidSourceIDUUID(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	w := getP10(r, "/accounts/renters/"+id+"/ledger?source_id=not-a-uuid")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "invalid_source_id", parseCode(t, w))
}

// =============================================================================
// Response envelope shape
// =============================================================================

func TestP10_ResponseEnvelope_Renter(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	w := getP10(r, "/accounts/renters/"+id+"/ledger")
	require.Equal(t, http.StatusOK, w.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, true, body["success"])

	data, ok := body["data"].(map[string]interface{})
	require.True(t, ok)
	for _, key := range []string{"entries", "total_count", "page", "page_size", "total_pages"} {
		assert.Contains(t, data, key)
	}
}

func TestP10_ResponseEnvelope_Agency(t *testing.T) {
	r := setupP10Router(t)
	w := getP10(r, "/accounts/agency/ledger")
	require.Equal(t, http.StatusOK, w.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, true, body["success"])
	data, ok := body["data"].(map[string]interface{})
	require.True(t, ok)
	assert.Contains(t, data, "total_count")
	assert.Contains(t, data, "total_pages")
}

// =============================================================================
// Combined filters — no error on all valid params
// =============================================================================

func TestP10_AllFiltersValid_Renter(t *testing.T) {
	r := setupP10Router(t)
	id := sharedDomain.NewID().String()
	url := "/accounts/renters/" + id + "/ledger?" +
		"date_from=2026-01-01&date_to=2026-12-31" +
		"&property_code=P-M9&renter_code=R-AB12" +
		"&status=in_arrears&category=rent_collection" +
		"&source_type=import_job&q=loyer" +
		"&amount_min=1000&amount_max=500000" +
		"&page=1&page_size=10"
	w := getP10(r, url)
	assert.Equal(t, http.StatusOK, w.Code, "combined valid filters should succeed")
}
