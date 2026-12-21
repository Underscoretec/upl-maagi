package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func parseQuery(t *testing.T, rawQuery string, now time.Time) (declarationListQuery, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/tax/declarations?"+rawQuery, nil)
	return parseDeclarationListQuery(c, now)
}

func TestParseDeclarationListQuery_Defaults(t *testing.T) {
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	q, code := parseQuery(t, "", now)
	require.Empty(t, code)
	assert.Equal(t, 1, q.Page)
	assert.Equal(t, 20, q.PageSize)
	assert.Equal(t, 2026, q.Filters.Year)
	assert.Equal(t, 20, q.Filters.Limit)
	assert.Equal(t, 0, q.Filters.Offset)
	assert.Equal(t, now, q.Filters.AsOf)
	assert.Empty(t, q.Filters.Search)
	assert.Empty(t, q.Filters.Status)
	assert.Zero(t, q.Filters.Quarter)
}

func TestParseDeclarationListQuery_AllFilters(t *testing.T) {
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	q, code := parseQuery(t,
		"year=2025&page=3&page_size=50&search=+Kouam%C3%A9+&status=overdue&quarter=2"+
			"&tax_center=Plateau&legal_status=none&owner_code=OWN-001", now)
	require.Empty(t, code)
	assert.Equal(t, 3, q.Page)
	assert.Equal(t, 50, q.PageSize)
	f := q.Filters
	assert.Equal(t, 2025, f.Year)
	assert.Equal(t, 50, f.Limit)
	assert.Equal(t, 100, f.Offset)
	assert.Equal(t, "Kouamé", f.Search)
	assert.Equal(t, "overdue", f.Status)
	assert.Equal(t, 2, f.Quarter)
	assert.Equal(t, "Plateau", f.TaxCenter)
	assert.Equal(t, "none", f.LegalStatus)
	assert.Equal(t, "OWN-001", f.OwnerCode)
}

func TestParseDeclarationListQuery_LegacyLimitOffset(t *testing.T) {
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	q, code := parseQuery(t, "limit=10&offset=30", now)
	require.Empty(t, code)
	assert.Equal(t, 10, q.PageSize)
	assert.Equal(t, 4, q.Page)
	assert.Equal(t, 30, q.Filters.Offset)

	// limit above the cap is capped like page_size.
	q, code = parseQuery(t, "limit=1000&offset=0", now)
	require.Empty(t, code)
	assert.Equal(t, 100, q.PageSize)
	assert.Equal(t, 1, q.Page)

	// page/page_size win over limit/offset.
	q, code = parseQuery(t, "page=2&page_size=25&limit=10&offset=500", now)
	require.Empty(t, code)
	assert.Equal(t, 2, q.Page)
	assert.Equal(t, 25, q.PageSize)
	assert.Equal(t, 25, q.Filters.Offset)
}

func TestParseDeclarationListQuery_YearFallsBack(t *testing.T) {
	now := time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	for _, raw := range []string{"year=abc", "year=1800", "year="} {
		q, code := parseQuery(t, raw, now)
		require.Empty(t, code, raw)
		assert.Equal(t, 2027, q.Filters.Year, raw)
	}
}

func TestParseDeclarationListQuery_SearchTruncated(t *testing.T) {
	long := make([]rune, 250)
	for i := range long {
		long[i] = 'é'
	}
	q, code := parseQuery(t, "search="+string(long), time.Now())
	require.Empty(t, code)
	assert.Len(t, []rune(q.Filters.Search), declarationListMaxSearchRunes)
}

func TestParseDeclarationListQuery_InvalidParams(t *testing.T) {
	cases := map[string]string{
		"page=abc":             errCodeDeclarationListInvalidPagination,
		"limit=ten":            errCodeDeclarationListInvalidPagination,
		"offset=-5":            errCodeDeclarationListInvalidPagination,
		"status=future":        errCodeDeclarationListInvalidStatus,
		"status=PAID":          errCodeDeclarationListInvalidStatus,
		"quarter=5":            errCodeDeclarationListInvalidQuarter,
		"quarter=0":            errCodeDeclarationListInvalidQuarter,
		"quarter=q1":           errCodeDeclarationListInvalidQuarter,
		"legal_status=DROP%3B": errCodeDeclarationListInvalidLegalStatus,
		"legal_status=Summons": errCodeDeclarationListInvalidLegalStatus,
	}
	for raw, want := range cases {
		_, code := parseQuery(t, raw, time.Now())
		assert.Equal(t, want, code, raw)
	}
}

func TestListTaxDeclarations_BadParamReturnsCode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/tax/declarations?status=bogus", nil)
	c.Set("user_id", "8d6c1f8e-1b7a-4f55-9d1e-0a6f2b1c3d4e")
	c.Set("tenant_id", "2f7d9a10-5c3b-4e8f-a1b2-c3d4e5f60718")

	h := NewConsolidatedTaxHandler(nil)
	h.ListTaxDeclarations(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), errCodeDeclarationListInvalidStatus)
}
