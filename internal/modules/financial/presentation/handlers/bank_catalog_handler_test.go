package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Mock
// ---------------------------------------------------------------------------

type mockBankCatalogRepo struct {
	entries []*domain.BankCatalogEntry
	err     error
	created *domain.BankCatalogEntry
	country string // the country the handler asked for
	calls   int
}

func (m *mockBankCatalogRepo) ListByCountry(_ context.Context, country string) ([]*domain.BankCatalogEntry, error) {
	m.country, m.calls = country, m.calls+1
	return m.entries, m.err
}

func (m *mockBankCatalogRepo) Search(_ context.Context, _ string, country string) ([]*domain.BankCatalogEntry, error) {
	m.country, m.calls = country, m.calls+1
	return m.entries, m.err
}

// agencyCountry is the caller's agency country in these tests.
type agencyCountry string

func (a agencyCountry) GetCountry(context.Context, sharedDomain.ID) (string, error) {
	return string(a), nil
}

func (m *mockBankCatalogRepo) Create(_ context.Context, entry *domain.BankCatalogEntry) error {
	if m.err != nil {
		return m.err
	}
	m.created = entry
	// Simulate DB-assigned ID
	entry.ID = sharedDomain.NewID()
	return nil
}

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func ciBank(short, full string) *domain.BankCatalogEntry {
	swift := "TESTCIAB"
	return &domain.BankCatalogEntry{
		ID:        sharedDomain.NewID(),
		Country:   "CI",
		ShortName: short,
		FullName:  full,
		SwiftCode: &swift,
		Active:    true,
	}
}

// setupBankRouter builds a test Gin engine with auth context injected and
// bank catalog routes wired.
func setupBankRouter(
	repo domain.BankCatalogRepository,
	tenantID, userID sharedDomain.ID,
	withAuth bool,
) *gin.Engine {
	return setupBankRouterForCountry(repo, tenantID, userID, withAuth, "ci")
}

func setupBankRouterForCountry(
	repo domain.BankCatalogRepository,
	tenantID, userID sharedDomain.ID,
	withAuth bool,
	country string,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewBankCatalogHandler(repo, agencyCountry(country))

	api := r.Group("/api/v1")
	if withAuth {
		api.Use(func(c *gin.Context) {
			c.Set("tenant_id", tenantID)
			c.Set("user_id", userID)
			c.Next()
		})
	}

	// Read-only routes (any authenticated user)
	banks := api.Group("/banks")
	banks.GET("", h.ListBanks)
	banks.GET("/search", h.SearchBanks)

	// Admin-only write route
	admin := api.Group("/admin/banks")
	admin.POST("", h.CreateBank)

	return r
}

// ---------------------------------------------------------------------------
// ListBanks tests
// ---------------------------------------------------------------------------

func TestBankCatalogHandler_ListBanks_Success(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	entries := []*domain.BankCatalogEntry{
		ciBank("BNI", "Banque Nationale d'Investissement"),
		ciBank("SIB", "Société Ivoirienne de Banque"),
	}
	repo := &mockBankCatalogRepo{entries: entries}
	r := setupBankRouter(repo, tenantID, userID, true)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/banks?country=CI", nil)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.True(t, body["success"].(bool))
	assert.Equal(t, "Banks retrieved successfully", body["message"])

	data := body["data"].(map[string]interface{})
	banksArr := data["items"].([]interface{})
	assert.Len(t, banksArr, 2)
	assert.Equal(t, float64(2), data["total"])
}

// An agency is offered its own country's banks, whatever the request asks for.
func TestBankCatalogHandler_UsesTheAgencyCountry(t *testing.T) {
	repo := &mockBankCatalogRepo{entries: []*domain.BankCatalogEntry{}}
	r := setupBankRouterForCountry(repo, sharedDomain.NewID(), sharedDomain.NewID(), true, "sn")

	for _, url := range []string{"/api/v1/banks?country=CI", "/api/v1/banks/search?q=B&country=CI"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
		require.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "SN", repo.country, url)
	}
}

// An agency without a country gets no banks (the form offers "Other bank").
func TestBankCatalogHandler_NoAgencyCountry_NoBanks(t *testing.T) {
	repo := &mockBankCatalogRepo{entries: []*domain.BankCatalogEntry{ciBank("BNI", "Banque Nationale d'Investissement")}}
	r := setupBankRouterForCountry(repo, sharedDomain.NewID(), sharedDomain.NewID(), true, "")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/banks", nil))

	require.Equal(t, http.StatusOK, w.Code)
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	data := body["data"].(map[string]interface{})
	assert.Len(t, data["items"], 0)
	assert.Equal(t, 0, repo.calls, "no catalog lookup without a country")
}

func TestBankCatalogHandler_ListBanks_NoAuth(t *testing.T) {
	repo := &mockBankCatalogRepo{entries: []*domain.BankCatalogEntry{}}
	r := setupBankRouter(repo, sharedDomain.NewID(), sharedDomain.NewID(), false /* no auth context */)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/banks?country=CI", nil)
	r.ServeHTTP(w, req)

	// Missing tenant_id in context → 401
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBankCatalogHandler_ListBanks_RepoError(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	repo := &mockBankCatalogRepo{err: fmt.Errorf("db unavailable")}
	r := setupBankRouter(repo, tenantID, userID, true)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/banks?country=CI", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ---------------------------------------------------------------------------
// SearchBanks tests
// ---------------------------------------------------------------------------

func TestBankCatalogHandler_SearchBanks_Success(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	entries := []*domain.BankCatalogEntry{
		ciBank("BNI", "Banque Nationale d'Investissement"),
	}
	repo := &mockBankCatalogRepo{entries: entries}
	r := setupBankRouter(repo, tenantID, userID, true)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/banks/search?q=BNI&country=CI", nil)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.True(t, body["success"].(bool))
	data := body["data"].(map[string]interface{})
	assert.Equal(t, float64(1), data["total"])
}

func TestBankCatalogHandler_SearchBanks_PartialMatch(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	entries := []*domain.BankCatalogEntry{
		ciBank("BNI", "Banque Nationale d'Investissement"),
		ciBank("BICICI", "Banque Internationale pour le Commerce et l'Industrie de Côte d'Ivoire"),
	}
	repo := &mockBankCatalogRepo{entries: entries}
	r := setupBankRouter(repo, tenantID, userID, true)

	w := httptest.NewRecorder()
	// "Banque" appears in both full_names
	req := httptest.NewRequest(http.MethodGet, "/api/v1/banks/search?q=Banque&country=CI", nil)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	data := body["data"].(map[string]interface{})
	assert.Equal(t, float64(2), data["total"])
}

func TestBankCatalogHandler_SearchBanks_MissingQuery(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	repo := &mockBankCatalogRepo{entries: nil}
	r := setupBankRouter(repo, tenantID, userID, true)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/banks/search", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestBankCatalogHandler_SearchBanks_NoCountryFilter(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	entries := []*domain.BankCatalogEntry{
		ciBank("BNI", "Banque Nationale d'Investissement"),
	}
	repo := &mockBankCatalogRepo{entries: entries}
	r := setupBankRouter(repo, tenantID, userID, true)

	w := httptest.NewRecorder()
	// No country param → search across all countries
	req := httptest.NewRequest(http.MethodGet, "/api/v1/banks/search?q=BNI", nil)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	data := body["data"].(map[string]interface{})
	assert.NotNil(t, data["items"])
}

func TestBankCatalogHandler_SearchBanks_NoAuth(t *testing.T) {
	repo := &mockBankCatalogRepo{entries: nil}
	r := setupBankRouter(repo, sharedDomain.NewID(), sharedDomain.NewID(), false)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/banks/search?q=BNI", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// ---------------------------------------------------------------------------
// CreateBank tests
// ---------------------------------------------------------------------------

func TestBankCatalogHandler_CreateBank_Success(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	repo := &mockBankCatalogRepo{}
	r := setupBankRouter(repo, tenantID, userID, true)

	body := `{"country":"CI","short_name":"TestBank","full_name":"Test Bank International CI"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/banks", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["success"].(bool))
	assert.Equal(t, "Bank created successfully", resp["message"])

	data := resp["data"].(map[string]interface{})
	assert.Equal(t, "TestBank", data["short_name"])
}

func TestBankCatalogHandler_CreateBank_InvalidPayload(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	repo := &mockBankCatalogRepo{}
	r := setupBankRouter(repo, tenantID, userID, true)

	// Missing required field country
	body := `{"short_name":"X","full_name":"Y"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/banks", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestBankCatalogHandler_CreateBank_NoAuth(t *testing.T) {
	repo := &mockBankCatalogRepo{}
	r := setupBankRouter(repo, sharedDomain.NewID(), sharedDomain.NewID(), false)

	body := `{"country":"CI","short_name":"TestBank","full_name":"Test Bank International CI"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/banks", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBankCatalogHandler_CreateBank_RepoError(t *testing.T) {
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	repo := &mockBankCatalogRepo{err: fmt.Errorf("unique constraint violation")}
	r := setupBankRouter(repo, tenantID, userID, true)

	body := `{"country":"CI","short_name":"BNI","full_name":"Banque Nationale d'Investissement"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/banks", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
