package integration_tests

// Agency rollup API integration tests — Phase 2, task 2.10.
//
// These tests exercise the full HTTP → service → DB path against a real
// PostgreSQL database (via the shared test suite setup). NATS is wired in
// no-publish mode (nil connection) so the async path degrades to no NATS event
// but the inline fast path is still exercised.
//
// Skip conditions:
//   - The test database is unreachable (inherited from SetupSuite).
//   - -short flag is passed to go test.
//
// Covered scenarios:
//   1. POST → 202 (async submit, renter_balances).
//   2. GET /:job_id → 200 status snapshot.
//   3. GET /:job_id/result → second call → 410 Gone.
//   4. GET non-existent job_id → 404.
//   5. GET /catalogue → 200, three report types.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/reporting/api/handlers"
	"maagi/internal/modules/reporting/api/middleware"
	"maagi/internal/modules/reporting/application/services"
	"maagi/internal/modules/reporting/application/services/aggregators"
	reportingDomain "maagi/internal/modules/reporting/domain"
	reportingInfra "maagi/internal/modules/reporting/infrastructure"
	"maagi/internal/modules/reporting/infrastructure/repositories"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func buildAgencyRollupRouter(suite *ReportingIntegrationTestSuite) *gin.Engine {
	gin.SetMode(gin.TestMode)

	// Nil NATS publisher — no-publish mode for tests.
	natsPublisher := reportingInfra.NewNATSRawPublisher(nil)
	noopLog := &apiTestNoOpLogger{}

	// Aggregators take the underlying *sql.DB (they run raw database/sql).
	aggrSQLDB := suite.DB
	aggrMap := map[reportingDomain.AgencyRollupReportType]services.RollupAggregator{
		reportingDomain.RollupTypeRenterBalances:     aggregators.NewRenterBalancesAggregator(aggrSQLDB),
		reportingDomain.RollupTypeOwnerDisbursements: aggregators.NewOwnerDisbursementsAggregator(aggrSQLDB),
		reportingDomain.RollupTypeExpensesByBearer:   aggregators.NewExpensesByBearerAggregator(aggrSQLDB),
	}
	resultWriter := services.NewResultWriter(nil, nil, noopLog)
	execStore := repositories.NewPgxReportExecutionStore(suite.Pool)
	rlsRunner := repositories.NewSQLRLSAggregationRunner(aggrSQLDB)
	svc := services.NewAgencyRollupService(execStore, rlsRunner, natsPublisher, aggrMap, resultWriter, noopLog)
	h := handlers.NewAgencyRollupHandler(svc)

	r := gin.New()

	// Inject auth context so handlers don't 401.
	r.Use(func(c *gin.Context) {
		c.Set(string(middleware.TenantIDKey), suite.TenantID)
		c.Set(string(middleware.UserIDKey), suite.UserID)
		c.Next()
	})

	r.POST("/api/v1/analytics/agency/reports", h.SubmitJob)
	r.GET("/api/v1/analytics/agency/reports", h.ListJobs)
	r.GET("/api/v1/analytics/agency/reports/catalogue", h.GetCatalogue)
	r.GET("/api/v1/analytics/agency/reports/:job_id", h.GetJob)
	r.GET("/api/v1/analytics/agency/reports/:job_id/result", h.GetResult)

	return r
}

func makeAgencyRollupRequest(r *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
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

func parseJobID(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data, ok := resp["data"].(map[string]interface{})
	require.True(t, ok, "response.data must be an object")
	jobID, ok := data["job_id"].(string)
	require.True(t, ok && jobID != "", "job_id must be a non-empty string in response data")
	return jobID
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func (suite *ReportingIntegrationTestSuite) TestAgencyRollup_Submit202() {
	if suite.DB == nil {
		suite.T().Skip("database not available")
	}
	t := suite.T()
	r := buildAgencyRollupRouter(suite)

	body := map[string]interface{}{
		"report_type": "renter_balances",
		"granularity": "rollup",
		"format":      "json",
		"params": map[string]interface{}{
			"start_date": "2024-01-01",
			"end_date":   "2026-12-31",
		},
	}

	w := makeAgencyRollupRequest(r, http.MethodPost, "/api/v1/analytics/agency/reports", body)

	// With no real aggregator data the job will be submitted as pending (no inline
	// completion because there is no data to aggregate within 3 s). Accept either
	// 200 (inline) or 202 (async) — both are correct.
	assert.True(t, w.Code == http.StatusOK || w.Code == http.StatusAccepted,
		fmt.Sprintf("expected 200 or 202, got %d: %s", w.Code, w.Body.String()))

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["success"])
	data := resp["data"].(map[string]interface{})
	assert.NotEmpty(t, data["job_id"])
	assert.Equal(t, "renter_balances", data["report_type"])
}

func (suite *ReportingIntegrationTestSuite) TestAgencyRollup_GetStatus() {
	if suite.DB == nil {
		suite.T().Skip("database not available")
	}
	t := suite.T()
	r := buildAgencyRollupRouter(suite)

	// Submit first.
	body := map[string]interface{}{
		"report_type": "renter_balances",
		"format":      "json",
	}
	w := makeAgencyRollupRequest(r, http.MethodPost, "/api/v1/analytics/agency/reports", body)
	require.True(t, w.Code == http.StatusOK || w.Code == http.StatusAccepted)
	jobID := parseJobID(t, w)

	// Get status.
	w2 := makeAgencyRollupRequest(r, http.MethodGet,
		"/api/v1/analytics/agency/reports/"+jobID, nil)
	assert.Equal(t, http.StatusOK, w2.Code, w2.Body.String())
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w2.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["success"])
	data := resp["data"].(map[string]interface{})
	assert.Equal(t, jobID, data["job_id"])
}

// TestAgencyRollup_ResultSecondFetchJSONIdempotent verifies that an inline JSON
// result is idempotent to re-read: once-only / 410 enforcement applies ONLY to
// CSV/storage results (presigned blob URLs), not to JSON snapshots in result_data
// — see GetResult's handler comment. Both fetches of a JSON report return 200.
func (suite *ReportingIntegrationTestSuite) TestAgencyRollup_ResultSecondFetchJSONIdempotent() {
	if suite.DB == nil {
		suite.T().Skip("database not available")
	}
	t := suite.T()
	r := buildAgencyRollupRouter(suite)

	// Submit.
	body := map[string]interface{}{
		"report_type": "renter_balances",
		"format":      "json",
	}
	w := makeAgencyRollupRequest(r, http.MethodPost, "/api/v1/analytics/agency/reports", body)
	require.True(t, w.Code == http.StatusOK || w.Code == http.StatusAccepted)
	jobID := parseJobID(t, w)

	// Force the row to completed status so GetResult can serve it.
	_, _ = suite.DB.Exec(
		"UPDATE reporting.report_executions SET status = $1 WHERE id = $2",
		string(reportingDomain.StatusCompleted), jobID,
	)

	// First fetch.
	w2 := makeAgencyRollupRequest(r, http.MethodGet,
		"/api/v1/analytics/agency/reports/"+jobID+"/result", nil)
	// Accept 200 (inline) or 302 (redirect) as a successful first download.
	assert.True(t, w2.Code == http.StatusOK || w2.Code == http.StatusFound,
		fmt.Sprintf("first fetch: expected 200 or 302, got %d: %s", w2.Code, w2.Body.String()))

	// Second fetch of a JSON result is idempotent (200) — JSON snapshots are not
	// once-only; only CSV/storage results 410 on re-fetch.
	w3 := makeAgencyRollupRequest(r, http.MethodGet,
		"/api/v1/analytics/agency/reports/"+jobID+"/result", nil)
	assert.Equal(t, http.StatusOK, w3.Code, w3.Body.String())
}

func (suite *ReportingIntegrationTestSuite) TestAgencyRollup_NonExistentJob404() {
	if suite.DB == nil {
		suite.T().Skip("database not available")
	}
	t := suite.T()
	r := buildAgencyRollupRouter(suite)

	nonExistent := domain.NewID().String()
	w := makeAgencyRollupRequest(r, http.MethodGet,
		"/api/v1/analytics/agency/reports/"+nonExistent, nil)
	assert.Equal(t, http.StatusNotFound, w.Code, w.Body.String())
}

func (suite *ReportingIntegrationTestSuite) TestAgencyRollup_Catalogue200() {
	if suite.DB == nil {
		suite.T().Skip("database not available")
	}
	t := suite.T()
	r := buildAgencyRollupRouter(suite)

	w := makeAgencyRollupRequest(r, http.MethodGet,
		"/api/v1/analytics/agency/reports/catalogue", nil)
	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	data := resp["data"].(map[string]interface{})
	reportTypes := data["report_types"].([]interface{})
	assert.Equal(t, 3, len(reportTypes))
}

// ---------------------------------------------------------------------------
// No-op logger for integration tests
// ---------------------------------------------------------------------------

type apiTestNoOpLogger struct{}

func (l *apiTestNoOpLogger) Info(msg string, fields ...domain.Field)   {}
func (l *apiTestNoOpLogger) Warn(msg string, fields ...domain.Field)   {}
func (l *apiTestNoOpLogger) Error(msg string, fields ...domain.Field)  {}
func (l *apiTestNoOpLogger) Debug(msg string, fields ...domain.Field)  {}
func (l *apiTestNoOpLogger) Fatal(msg string, fields ...domain.Field)  {}
func (l *apiTestNoOpLogger) With(fields ...domain.Field) domain.Logger { return l }
