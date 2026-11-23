package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// fakeFinancialReports records which delegating method was invoked and writes 200.
type fakeFinancialReports struct{ called string }

func (f *fakeFinancialReports) GetFinancialSummary(c *gin.Context) {
	f.called = "summary"
	c.Status(http.StatusOK)
}
func (f *fakeFinancialReports) GenerateFinancialReport(c *gin.Context) {
	f.called = "report"
	c.Status(http.StatusOK)
}
func (f *fakeFinancialReports) GetAgentPerformanceRanking(c *gin.Context) {
	f.called = "agent"
	c.Status(http.StatusOK)
}
func (f *fakeFinancialReports) DetectAnomalies(c *gin.Context) {
	f.called = "anomalies"
	c.Status(http.StatusOK)
}
func (f *fakeFinancialReports) GetTransactionStats(c *gin.Context) {
	f.called = "tx"
	c.Status(http.StatusOK)
}
func (f *fakeFinancialReports) GetCommissionStats(c *gin.Context) {
	f.called = "commission"
	c.Status(http.StatusOK)
}

func TestKPIHandler_FinancialReports_503WhenUnwired(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewKPIHandler(nil) // no provider set

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/reporting/financial-summary", nil)

	h.FinancialSummary(c)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("unwired provider: got %d, want 503", w.Code)
	}
}

func TestKPIHandler_FinancialReports_DelegatesWhenWired(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fake := &fakeFinancialReports{}
	h := NewKPIHandler(nil)
	h.SetFinancialReports(fake)

	cases := []struct {
		name string
		call func(*gin.Context)
		want string
	}{
		{"summary", h.FinancialSummary, "summary"},
		{"report", h.FinancialReport, "report"},
		{"agent", h.AgentPerformance, "agent"},
		{"anomalies", h.Anomalies, "anomalies"},
		{"tx", h.TransactionStats, "tx"},
		{"commission", h.CommissionStats, "commission"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake.called = ""
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
			tc.call(c)
			if w.Code != http.StatusOK {
				t.Errorf("got %d, want 200", w.Code)
			}
			if fake.called != tc.want {
				t.Errorf("delegated to %q, want %q", fake.called, tc.want)
			}
		})
	}
}
