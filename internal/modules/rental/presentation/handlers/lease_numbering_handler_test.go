package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// In-memory mock repository
// ---------------------------------------------------------------------------

// lnTestRepo is a minimal in-memory LeaseNumberingRepository for handler tests.
// It supports optional forced errors to exercise error paths.
type lnTestRepo struct {
	active        *rentalDomain.LeaseNumberingScheme
	history       []*rentalDomain.LeaseNumberingScheme
	counter       int64
	conflicts     []string
	errGetActive  error
	errSave       error
	errArchive    error
	errListHist   error
	errNextSeq    error
	errSetSeq     error
	errConflicts  error
}

func newLnTestRepo() *lnTestRepo { return &lnTestRepo{counter: 1} }

func (r *lnTestRepo) GetActiveScheme(_ context.Context, _ domain.ID) (*rentalDomain.LeaseNumberingScheme, error) {
	return r.active, r.errGetActive
}
func (r *lnTestRepo) SaveScheme(_ context.Context, scheme *rentalDomain.LeaseNumberingScheme) error {
	if r.errSave != nil {
		return r.errSave
	}
	r.active = scheme
	r.history = append([]*rentalDomain.LeaseNumberingScheme{scheme}, r.history...)
	return nil
}
func (r *lnTestRepo) ArchiveScheme(_ context.Context, _ domain.ID) error {
	if r.errArchive != nil {
		return r.errArchive
	}
	if r.active != nil {
		now := time.Now()
		r.active.ReplacedAt = &now
	}
	return nil
}
func (r *lnTestRepo) ListSchemeHistory(_ context.Context, _ domain.ID) ([]*rentalDomain.LeaseNumberingScheme, error) {
	return r.history, r.errListHist
}
func (r *lnTestRepo) NextSequenceValue(_ context.Context, _ domain.ID, _ string) (int64, error) {
	if r.errNextSeq != nil {
		return 0, r.errNextSeq
	}
	v := r.counter
	r.counter++
	return v, nil
}
func (r *lnTestRepo) SetSequenceValue(_ context.Context, _ domain.ID, _ string, val int64) error {
	if r.errSetSeq != nil {
		return r.errSetSeq
	}
	r.counter = val
	return nil
}
func (r *lnTestRepo) FindLeaseNumberConflicts(_ context.Context, _ domain.ID, _ []string) ([]string, error) {
	return r.conflicts, r.errConflicts
}

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

// buildTestScheme returns a valid non-archived scheme for the given tenant.
func buildTestScheme(tenantID domain.ID) *rentalDomain.LeaseNumberingScheme {
	return &rentalDomain.LeaseNumberingScheme{
		ID:            domain.NewID(),
		TenantID:      tenantID,
		Template:      "{PREFIX}-{YYYY}-{SEQ:4}",
		Prefix:        "LSE",
		SeqResetMode:  rentalDomain.SeqResetYearly,
		SeqPadding:    4,
		EffectiveFrom: time.Now(),
		CreatedBy:     domain.NewID(),
	}
}

// setupLnRouter creates a test gin router wired to LeaseNumberingHandler.
// tenantID and userID are injected into the gin context by a fake auth middleware.
// gormDB is passed through to the service (may be nil for tests that don't need it).
func setupLnRouter(repo *lnTestRepo, tenantID, userID domain.ID) *gin.Engine {
	gin.SetMode(gin.TestMode)

	generator := rentalDomain.NewTemplateLeaseNumberGenerator(repo)
	svc := rentalServices.NewLeaseNumberingService(repo, generator, nil) // nil DB → IsSchemeConfirmed returns error (safe default)
	handler := NewLeaseNumberingHandler(svc)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Next()
	})

	grp := r.Group("/tenants/current/lease-numbering")
	{
		grp.GET("", handler.GetActiveScheme)
		grp.PUT("", handler.UpdateScheme)
		grp.GET("/history", handler.GetSchemeHistory)
		grp.POST("/preview", handler.PreviewScheme)
		grp.POST("/confirm", handler.ConfirmScheme)
	}

	return r
}

// parseBody is a convenience helper that unmarshals a JSON response body into a
// map so individual fields can be asserted without defining a concrete struct.
func parseBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	return body
}

// ---------------------------------------------------------------------------
// GET /tenants/current/lease-numbering
// ---------------------------------------------------------------------------

func TestLeaseNumberingHandler_GetActiveScheme_ReturnsDefaultWhenNoneInDB(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	repo := newLnTestRepo() // active is nil → service returns default scheme

	r := setupLnRouter(repo, tenantID, userID)
	req := httptest.NewRequest(http.MethodGet, "/tenants/current/lease-numbering", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	body := parseBody(t, rec)
	assert.True(t, body["success"].(bool))
	data := body["data"].(map[string]interface{})
	// Default template
	assert.Equal(t, "LSE-{YYYY}{MM}{DD}-{RAND}", data["template"])
}

func TestLeaseNumberingHandler_GetActiveScheme_ReturnsStoredSchemeWithSamples(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	repo := newLnTestRepo()
	repo.active = buildTestScheme(tenantID)

	r := setupLnRouter(repo, tenantID, userID)
	req := httptest.NewRequest(http.MethodGet, "/tenants/current/lease-numbering", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	body := parseBody(t, rec)
	data := body["data"].(map[string]interface{})
	assert.Equal(t, repo.active.Template, data["template"])
	assert.Equal(t, "LSE", data["prefix"])
	// Samples should be present (3 generated from active scheme)
	samples, ok := data["samples"]
	require.True(t, ok, "expected samples in response")
	sampleSlice := samples.([]interface{})
	assert.Len(t, sampleSlice, 3)
}

func TestLeaseNumberingHandler_GetActiveScheme_ReturnsInternalErrorOnRepoFailure(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	repo := newLnTestRepo()
	repo.errGetActive = errors.New("db exploded")

	r := setupLnRouter(repo, tenantID, userID)
	req := httptest.NewRequest(http.MethodGet, "/tenants/current/lease-numbering", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

// ---------------------------------------------------------------------------
// GET active scheme — tenant isolation
// ---------------------------------------------------------------------------

func TestLeaseNumberingHandler_GetActiveScheme_MissingTenantIDReturns401(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newLnTestRepo()
	generator := rentalDomain.NewTemplateLeaseNumberGenerator(repo)
	svc := rentalServices.NewLeaseNumberingService(repo, generator, nil)
	handler := NewLeaseNumberingHandler(svc)

	r := gin.New()
	// No tenant_id set in context — simulates missing JWT claim.
	r.GET("/tenants/current/lease-numbering", handler.GetActiveScheme)

	req := httptest.NewRequest(http.MethodGet, "/tenants/current/lease-numbering", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

// ---------------------------------------------------------------------------
// PUT /tenants/current/lease-numbering
// ---------------------------------------------------------------------------

func TestLeaseNumberingHandler_UpdateScheme_ValidPayloadReturns200(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	repo := newLnTestRepo()

	r := setupLnRouter(repo, tenantID, userID)

	payload := map[string]interface{}{
		"template":        "{PREFIX}-{YYYY}-{SEQ:4}",
		"prefix":          "LOC",
		"seq_reset_mode":  "yearly",
		"seq_padding":     4,
		"starting_number": 100,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPut, "/tenants/current/lease-numbering", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	resp := parseBody(t, rec)
	assert.True(t, resp["success"].(bool))
	data := resp["data"].(map[string]interface{})
	assert.Equal(t, "LOC", data["prefix"])
	assert.Equal(t, "{PREFIX}-{YYYY}-{SEQ:4}", data["template"])
}

func TestLeaseNumberingHandler_UpdateScheme_MissingTemplateReturns400(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	repo := newLnTestRepo()

	r := setupLnRouter(repo, tenantID, userID)

	// template is required
	payload := map[string]interface{}{
		"seq_reset_mode": "yearly",
		"seq_padding":    4,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPut, "/tenants/current/lease-numbering", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestLeaseNumberingHandler_UpdateScheme_InvalidSeqResetModeReturns400(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	repo := newLnTestRepo()

	r := setupLnRouter(repo, tenantID, userID)

	payload := map[string]interface{}{
		"template":       "{SEQ}",
		"seq_reset_mode": "quarterly", // invalid value
		"seq_padding":    4,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPut, "/tenants/current/lease-numbering", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	// Domain validation rejects "quarterly" and the service wraps it as a 400
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestLeaseNumberingHandler_UpdateScheme_MissingTenantIDReturns401(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newLnTestRepo()
	generator := rentalDomain.NewTemplateLeaseNumberGenerator(repo)
	svc := rentalServices.NewLeaseNumberingService(repo, generator, nil)
	handler := NewLeaseNumberingHandler(svc)

	r := gin.New()
	r.PUT("/tenants/current/lease-numbering", handler.UpdateScheme)

	payload := map[string]interface{}{
		"template":       "{SEQ}",
		"seq_reset_mode": "yearly",
		"seq_padding":    4,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPut, "/tenants/current/lease-numbering", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

// ---------------------------------------------------------------------------
// GET /tenants/current/lease-numbering/history
// ---------------------------------------------------------------------------

func TestLeaseNumberingHandler_GetSchemeHistory_ReturnsEmptySlice(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	repo := newLnTestRepo()

	r := setupLnRouter(repo, tenantID, userID)
	req := httptest.NewRequest(http.MethodGet, "/tenants/current/lease-numbering/history", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	body := parseBody(t, rec)
	assert.True(t, body["success"].(bool))
	data := body["data"].([]interface{})
	assert.Empty(t, data)
}

func TestLeaseNumberingHandler_GetSchemeHistory_ReturnsSchemesNewestFirst(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	repo := newLnTestRepo()

	older := buildTestScheme(tenantID)
	older.Template = "{PREFIX}-{YY}-{SEQ:3}"
	older.EffectiveFrom = time.Now().Add(-24 * time.Hour)
	now := time.Now()
	older.ReplacedAt = &now

	newer := buildTestScheme(tenantID)
	newer.Template = "{PREFIX}-{YYYY}-{SEQ:4}"
	newer.EffectiveFrom = time.Now()

	repo.history = []*rentalDomain.LeaseNumberingScheme{newer, older}
	repo.active = newer

	r := setupLnRouter(repo, tenantID, userID)
	req := httptest.NewRequest(http.MethodGet, "/tenants/current/lease-numbering/history", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	body := parseBody(t, rec)
	data := body["data"].([]interface{})
	require.Len(t, data, 2)
	first := data[0].(map[string]interface{})
	assert.Equal(t, newer.Template, first["template"])
}

func TestLeaseNumberingHandler_GetSchemeHistory_ReturnsInternalErrorOnRepoFailure(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	repo := newLnTestRepo()
	repo.errListHist = errors.New("db down")

	r := setupLnRouter(repo, tenantID, userID)
	req := httptest.NewRequest(http.MethodGet, "/tenants/current/lease-numbering/history", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

// ---------------------------------------------------------------------------
// POST /tenants/current/lease-numbering/preview
// ---------------------------------------------------------------------------

func TestLeaseNumberingHandler_PreviewScheme_GeneratesThreeSamples(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	repo := newLnTestRepo()

	r := setupLnRouter(repo, tenantID, userID)

	payload := map[string]interface{}{
		"template":        "{PREFIX}-{YYYY}-{SEQ:4}",
		"prefix":          "LSE",
		"seq_reset_mode":  "yearly",
		"seq_padding":     4,
		"starting_number": 1,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/tenants/current/lease-numbering/preview", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	resp := parseBody(t, rec)
	assert.True(t, resp["success"].(bool))
	data := resp["data"].(map[string]interface{})
	samples := data["samples"].([]interface{})
	assert.Len(t, samples, 3)
	// Samples should differ (sequence increments)
	assert.NotEqual(t, samples[0], samples[1])
}

func TestLeaseNumberingHandler_PreviewScheme_NoConflictsReturnsEmptyConflicts(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	repo := newLnTestRepo()
	repo.conflicts = nil // no conflicts

	r := setupLnRouter(repo, tenantID, userID)

	payload := map[string]interface{}{
		"template":       "{PREFIX}-{YYYY}-{SEQ:4}",
		"prefix":         "LSE",
		"seq_reset_mode": "yearly",
		"seq_padding":    4,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/tenants/current/lease-numbering/preview", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	resp := parseBody(t, rec)
	data := resp["data"].(map[string]interface{})
	conflicts := data["conflicts"].([]interface{})
	assert.Empty(t, conflicts)
}

func TestLeaseNumberingHandler_PreviewScheme_InvalidTemplateReturns400(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	repo := newLnTestRepo()

	r := setupLnRouter(repo, tenantID, userID)

	// template has no uniqueness token
	payload := map[string]interface{}{
		"template":       "STATIC",
		"seq_reset_mode": "yearly",
		"seq_padding":    4,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/tenants/current/lease-numbering/preview", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestLeaseNumberingHandler_PreviewScheme_MissingTenantIDReturns401(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newLnTestRepo()
	generator := rentalDomain.NewTemplateLeaseNumberGenerator(repo)
	svc := rentalServices.NewLeaseNumberingService(repo, generator, nil)
	handler := NewLeaseNumberingHandler(svc)

	r := gin.New()
	r.POST("/tenants/current/lease-numbering/preview", handler.PreviewScheme)

	payload := map[string]interface{}{
		"template":       "{SEQ}",
		"seq_reset_mode": "yearly",
		"seq_padding":    4,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/tenants/current/lease-numbering/preview", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

// ---------------------------------------------------------------------------
// POST /tenants/current/lease-numbering/confirm
// ---------------------------------------------------------------------------

// TestLeaseNumberingHandler_ConfirmScheme_Returns500WhenDBIsNil validates that
// ConfirmScheme propagates the service error (nil db → "db is not configured")
// as a 500 rather than panicking.
func TestLeaseNumberingHandler_ConfirmScheme_Returns500WhenDBIsNil(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	repo := newLnTestRepo()

	// Service created with nil DB → ConfirmScheme will return error
	r := setupLnRouter(repo, tenantID, userID)

	req := httptest.NewRequest(http.MethodPost, "/tenants/current/lease-numbering/confirm", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestLeaseNumberingHandler_ConfirmScheme_MissingTenantIDReturns401(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newLnTestRepo()
	generator := rentalDomain.NewTemplateLeaseNumberGenerator(repo)
	svc := rentalServices.NewLeaseNumberingService(repo, generator, nil)
	handler := NewLeaseNumberingHandler(svc)

	r := gin.New()
	r.POST("/tenants/current/lease-numbering/confirm", handler.ConfirmScheme)

	req := httptest.NewRequest(http.MethodPost, "/tenants/current/lease-numbering/confirm", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}
