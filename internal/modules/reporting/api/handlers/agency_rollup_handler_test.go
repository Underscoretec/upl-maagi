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

	"maagi/internal/modules/reporting/api/middleware"
	"maagi/internal/modules/reporting/application/commands"
	"maagi/internal/modules/reporting/application/services"
	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Mock service
// ---------------------------------------------------------------------------

type mockAgencyRollupService struct {
	submitFn              func(ctx context.Context, cmd commands.SubmitAgencyRollupCommand) (*reportingDomain.ReportExecution, bool, error)
	getByIDFn             func(ctx context.Context, jobID domain.ID, tenantID domain.ID) (*reportingDomain.ReportExecution, error)
	listForTenantFn       func(ctx context.Context, tenantID domain.ID, submittedByUserID *domain.ID, page, pageSize int) ([]*reportingDomain.ReportExecution, int64, error)
	recordResultDownloadFn func(ctx context.Context, jobID domain.ID, tenantID domain.ID) (*reportingDomain.ReportExecution, error)
	resetDownloadMarkFn   func(ctx context.Context, jobID domain.ID, tenantID domain.ID) error
	deleteFn              func(ctx context.Context, jobID domain.ID, tenantID domain.ID) error
	incrementDownloadFn   func(ctx context.Context, jobID domain.ID, tenantID domain.ID) error
}

func (m *mockAgencyRollupService) Submit(ctx context.Context, cmd commands.SubmitAgencyRollupCommand) (*reportingDomain.ReportExecution, bool, error) {
	if m.submitFn != nil {
		return m.submitFn(ctx, cmd)
	}
	return nil, false, errors.New("submit not configured")
}

func (m *mockAgencyRollupService) GetByID(ctx context.Context, jobID domain.ID, tenantID domain.ID) (*reportingDomain.ReportExecution, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, jobID, tenantID)
	}
	return nil, services.ErrJobNotFound
}

func (m *mockAgencyRollupService) ListForTenant(ctx context.Context, tenantID domain.ID, submittedByUserID *domain.ID, page, pageSize int) ([]*reportingDomain.ReportExecution, int64, error) {
	if m.listForTenantFn != nil {
		return m.listForTenantFn(ctx, tenantID, submittedByUserID, page, pageSize)
	}
	return nil, 0, nil
}

func (m *mockAgencyRollupService) RecordResultDownload(ctx context.Context, jobID domain.ID, tenantID domain.ID) (*reportingDomain.ReportExecution, error) {
	if m.recordResultDownloadFn != nil {
		return m.recordResultDownloadFn(ctx, jobID, tenantID)
	}
	return nil, services.ErrJobNotFound
}

func (m *mockAgencyRollupService) ResetDownloadMark(ctx context.Context, jobID domain.ID, tenantID domain.ID) error {
	if m.resetDownloadMarkFn != nil {
		return m.resetDownloadMarkFn(ctx, jobID, tenantID)
	}
	return nil
}

func (m *mockAgencyRollupService) Delete(ctx context.Context, jobID domain.ID, tenantID domain.ID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, jobID, tenantID)
	}
	return nil
}

func (m *mockAgencyRollupService) IncrementDownloadCount(ctx context.Context, jobID domain.ID, tenantID domain.ID) error {
	if m.incrementDownloadFn != nil {
		return m.incrementDownloadFn(ctx, jobID, tenantID)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

var (
	testTenantID = domain.NewID()
	testUserID   = domain.NewID()
	testJobID    = domain.NewID()
)

// newTestRouter sets up a Gin test router with the handler and injects auth context.
func newTestRouter(svc AgencyRollupServiceIface, withAuth bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := &AgencyRollupHandler{service: svc}

	// Middleware that injects auth context when withAuth=true
	authInject := func(c *gin.Context) {
		if withAuth {
			c.Set(string(middleware.TenantIDKey), testTenantID)
			c.Set(string(middleware.UserIDKey), testUserID)
		}
		c.Next()
	}

	r.Use(authInject)
	r.POST("/reports", h.SubmitJob)
	r.GET("/reports", h.ListJobs)
	r.GET("/reports/catalogue", h.GetCatalogue)
	r.GET("/reports/:job_id", h.GetJob)
	r.GET("/reports/:job_id/result", h.GetResult)
	return r
}

// makeExec creates a minimal ReportExecution for testing.
func makeExec(status reportingDomain.ExecutionStatus) *reportingDomain.ReportExecution {
	now := time.Now()
	exec := &reportingDomain.ReportExecution{
		Status:      status,
		StartedAt:   now,
		ReportType:  "renter_balances",
		Granularity: "rollup",
		Format:      "json",
	}
	exec.ID = testJobID
	exec.TenantID = testTenantID
	exec.ExecutedBy = testUserID
	uid := testUserID
	exec.SubmittedByUserID = &uid
	if status == reportingDomain.StatusCompleted {
		exec.CompletedAt = &now
		d := int64(1_000_000)
		exec.Duration = d
	}
	return exec
}

func doRequest(r *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ---------------------------------------------------------------------------
// SubmitJob tests
// ---------------------------------------------------------------------------

func TestSubmitJob_202_Async(t *testing.T) {
	svc := &mockAgencyRollupService{
		submitFn: func(_ context.Context, _ commands.SubmitAgencyRollupCommand) (*reportingDomain.ReportExecution, bool, error) {
			return makeExec(reportingDomain.StatusPending), false, nil
		},
	}
	r := newTestRouter(svc, true)

	body := map[string]interface{}{
		"report_type": "renter_balances",
		"granularity": "rollup",
		"format":      "json",
		"params": map[string]interface{}{
			"start_date": "2024-01-01",
			"end_date":   "2025-12-31",
		},
	}
	w := doRequest(r, http.MethodPost, "/reports", body)

	assert.Equal(t, http.StatusAccepted, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["success"])
	data := resp["data"].(map[string]interface{})
	assert.Equal(t, "renter_balances", data["report_type"])
	assert.NotEmpty(t, data["job_id"])
}

func TestSubmitJob_202_Inline(t *testing.T) {
	exec := makeExec(reportingDomain.StatusCompleted)
	svc := &mockAgencyRollupService{
		submitFn: func(_ context.Context, _ commands.SubmitAgencyRollupCommand) (*reportingDomain.ReportExecution, bool, error) {
			return exec, true, nil // inlined=true
		},
	}
	r := newTestRouter(svc, true)

	body := map[string]interface{}{
		"report_type": "renter_balances",
		"format":      "json",
	}
	w := doRequest(r, http.MethodPost, "/reports", body)

	// Always 202 now — even the inline fast path. The body signals the fast
	// path via inlined:true + status=completed (result_data embedded), so
	// callers no longer branch on the HTTP status code.
	assert.Equal(t, http.StatusAccepted, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["success"])
	data := resp["data"].(map[string]interface{})
	assert.Equal(t, true, data["inlined"])
}

func TestSubmitJob_400_InvalidBody(t *testing.T) {
	svc := &mockAgencyRollupService{}
	r := newTestRouter(svc, true)

	// Send malformed JSON.
	req := httptest.NewRequest(http.MethodPost, "/reports", bytes.NewBufferString("{bad json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSubmitJob_400_ValidationError(t *testing.T) {
	svc := &mockAgencyRollupService{
		submitFn: func(_ context.Context, _ commands.SubmitAgencyRollupCommand) (*reportingDomain.ReportExecution, bool, error) {
			return nil, false, domain.NewDomainError("INVALID_AGENCY_ROLLUP_COMMAND", "report_type is invalid")
		},
	}
	r := newTestRouter(svc, true)

	body := map[string]interface{}{"report_type": "bad_type", "format": "json"}
	w := doRequest(r, http.MethodPost, "/reports", body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "INVALID_AGENCY_ROLLUP_COMMAND", resp["code"])
}

func TestSubmitJob_401_NoAuth(t *testing.T) {
	svc := &mockAgencyRollupService{}
	r := newTestRouter(svc, false) // no auth context injected

	body := map[string]interface{}{"report_type": "renter_balances", "format": "json"}
	w := doRequest(r, http.MethodPost, "/reports", body)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestSubmitJob_429_TooManyJobs(t *testing.T) {
	svc := &mockAgencyRollupService{
		submitFn: func(_ context.Context, _ commands.SubmitAgencyRollupCommand) (*reportingDomain.ReportExecution, bool, error) {
			return nil, false, services.ErrTooManyConcurrentJobs
		},
	}
	r := newTestRouter(svc, true)

	body := map[string]interface{}{"report_type": "renter_balances", "format": "json"}
	w := doRequest(r, http.MethodPost, "/reports", body)

	assert.Equal(t, http.StatusTooManyRequests, w.Code)
	// Retry-After header must be set.
	assert.Equal(t, "30", w.Header().Get("Retry-After"))
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "TOO_MANY_CONCURRENT_JOBS", resp["code"])
}

func TestSubmitJob_500_ServiceError(t *testing.T) {
	svc := &mockAgencyRollupService{
		submitFn: func(_ context.Context, _ commands.SubmitAgencyRollupCommand) (*reportingDomain.ReportExecution, bool, error) {
			return nil, false, errors.New("db connection lost")
		},
	}
	r := newTestRouter(svc, true)

	body := map[string]interface{}{"report_type": "renter_balances", "format": "json"}
	w := doRequest(r, http.MethodPost, "/reports", body)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ---------------------------------------------------------------------------
// GetJob tests
// ---------------------------------------------------------------------------

func TestGetJob_200(t *testing.T) {
	exec := makeExec(reportingDomain.StatusCompleted)
	svc := &mockAgencyRollupService{
		getByIDFn: func(_ context.Context, jobID, tenantID domain.ID) (*reportingDomain.ReportExecution, error) {
			assert.Equal(t, testJobID, jobID)
			assert.Equal(t, testTenantID, tenantID)
			return exec, nil
		},
	}
	r := newTestRouter(svc, true)

	w := doRequest(r, http.MethodGet, "/reports/"+testJobID.String(), nil)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["success"])
	data := resp["data"].(map[string]interface{})
	assert.Equal(t, testJobID.String(), data["job_id"])
}

func TestGetJob_404_NotFound(t *testing.T) {
	svc := &mockAgencyRollupService{
		getByIDFn: func(_ context.Context, _, _ domain.ID) (*reportingDomain.ReportExecution, error) {
			return nil, services.ErrJobNotFound
		},
	}
	r := newTestRouter(svc, true)

	w := doRequest(r, http.MethodGet, "/reports/"+testJobID.String(), nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGetJob_404_CrossTenant(t *testing.T) {
	// Cross-tenant scenario: the service returns ErrJobNotFound because it scopes
	// the query by tenant — the caller cannot distinguish "doesn't exist" from
	// "belongs to another tenant". Both surface as 404 to avoid leaking existence.
	svc := &mockAgencyRollupService{
		getByIDFn: func(_ context.Context, _, _ domain.ID) (*reportingDomain.ReportExecution, error) {
			return nil, services.ErrJobNotFound // tenant mismatch treated as not found
		},
	}
	r := newTestRouter(svc, true)

	w := doRequest(r, http.MethodGet, "/reports/"+testJobID.String(), nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGetJob_401_NoAuth(t *testing.T) {
	svc := &mockAgencyRollupService{}
	r := newTestRouter(svc, false)

	w := doRequest(r, http.MethodGet, "/reports/"+testJobID.String(), nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// ---------------------------------------------------------------------------
// GetResult tests
// ---------------------------------------------------------------------------

// TestGetResult_200_Inline — JSON inline result. The handler short-circuits to
// the inline-serve path (no RecordResultDownload call) because once-only
// applies only to CSV / oversized-JSON results stored in file storage.
func TestGetResult_200_Inline(t *testing.T) {
	exec := makeExec(reportingDomain.StatusCompleted)
	exec.OutputURL = "" // inline result — no storage URL
	svc := &mockAgencyRollupService{
		getByIDFn: func(_ context.Context, _, _ domain.ID) (*reportingDomain.ReportExecution, error) {
			return exec, nil
		},
	}
	r := newTestRouter(svc, true)

	w := doRequest(r, http.MethodGet, "/reports/"+testJobID.String()+"/result", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["success"])
}

// TestGetResult_200_InlineRepeatable — verifies the format-aware once-only
// policy: an inline JSON result can be fetched multiple times without 410.
func TestGetResult_200_InlineRepeatable(t *testing.T) {
	exec := makeExec(reportingDomain.StatusCompleted)
	exec.OutputURL = ""
	svc := &mockAgencyRollupService{
		getByIDFn: func(_ context.Context, _, _ domain.ID) (*reportingDomain.ReportExecution, error) {
			return exec, nil
		},
	}
	r := newTestRouter(svc, true)

	for i := 0; i < 3; i++ {
		w := doRequest(r, http.MethodGet, "/reports/"+testJobID.String()+"/result", nil)
		assert.Equal(t, http.StatusOK, w.Code, "inline JSON result must be repeatable (attempt %d)", i+1)
	}
}

// TestGetResult_404_NotFound asserts a missing job returns 404 cleanly.
func TestGetResult_404_NotFound(t *testing.T) {
	svc := &mockAgencyRollupService{
		getByIDFn: func(_ context.Context, _, _ domain.ID) (*reportingDomain.ReportExecution, error) {
			return nil, services.ErrJobNotFound
		},
	}
	r := newTestRouter(svc, true)

	w := doRequest(r, http.MethodGet, "/reports/"+testJobID.String()+"/result", nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// TestGetResult_200_StorageURL — for CSV / large JSON results the handler
// returns the presigned URL in the standard envelope (no 302 redirect, no
// once-only enforcement). The browser navigates to the URL directly via
// window.location.href, sidestepping the CORS preflight that an axios XHR
// to Garage / S3 would trigger.
func TestGetResult_200_StorageURL(t *testing.T) {
	exec := makeExec(reportingDomain.StatusCompleted)
	exec.OutputURL = "https://storage.example.com/presigned/report.csv?sig=abc"
	exec.OutputFormat = "csv"

	incrementCalls := 0
	svc := &mockAgencyRollupService{
		getByIDFn: func(_ context.Context, _, _ domain.ID) (*reportingDomain.ReportExecution, error) {
			return exec, nil
		},
		incrementDownloadFn: func(_ context.Context, _, _ domain.ID) error {
			incrementCalls++
			return nil
		},
	}
	r := newTestRouter(svc, true)

	w := doRequest(r, http.MethodGet, "/reports/"+testJobID.String()+"/result", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 1, incrementCalls, "download counter should fire on every fetch")

	var resp struct {
		Success bool `json:"success"`
		Data    struct {
			DownloadURL string `json:"download_url"`
			Format      string `json:"format"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp.Success)
	assert.Equal(t, exec.OutputURL, resp.Data.DownloadURL)
	assert.Equal(t, "csv", resp.Data.Format)

	// A second call must also succeed — there is NO one-shot policy anymore.
	w2 := doRequest(r, http.MethodGet, "/reports/"+testJobID.String()+"/result", nil)
	assert.Equal(t, http.StatusOK, w2.Code)
	assert.Equal(t, 2, incrementCalls)
}

// ---------------------------------------------------------------------------
// ListJobs tests
// ---------------------------------------------------------------------------

func TestListJobs_200(t *testing.T) {
	exec := makeExec(reportingDomain.StatusCompleted)
	svc := &mockAgencyRollupService{
		listForTenantFn: func(_ context.Context, tenantID domain.ID, _ *domain.ID, page, pageSize int) ([]*reportingDomain.ReportExecution, int64, error) {
			return []*reportingDomain.ReportExecution{exec}, 1, nil
		},
	}
	r := newTestRouter(svc, true)

	w := doRequest(r, http.MethodGet, "/reports?page=1&page_size=20", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["success"])
	data := resp["data"].(map[string]interface{})
	assert.Equal(t, float64(1), data["total"])
}

func TestListJobs_401_NoAuth(t *testing.T) {
	svc := &mockAgencyRollupService{}
	r := newTestRouter(svc, false)

	w := doRequest(r, http.MethodGet, "/reports", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// ---------------------------------------------------------------------------
// GetCatalogue tests
// ---------------------------------------------------------------------------

func TestGetCatalogue_200(t *testing.T) {
	svc := &mockAgencyRollupService{}
	r := newTestRouter(svc, true)

	w := doRequest(r, http.MethodGet, "/reports/catalogue", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["success"])
	data := resp["data"].(map[string]interface{})
	reportTypes := data["report_types"].([]interface{})
	assert.Equal(t, 3, len(reportTypes))

	// Verify the three expected ids.
	ids := make([]string, 3)
	for i, rt := range reportTypes {
		m := rt.(map[string]interface{})
		ids[i] = m["id"].(string)
	}
	assert.ElementsMatch(t, []string{"renter_balances", "owner_disbursements", "expenses_by_bearer"}, ids)
}
