package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/reporting/application/services"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// GetControlCenter — KPIHandler.kpiTrackerService is a concrete
// *services.KPITrackerService (not an interface), so this test wires a real
// one over a minimal fake KPIReader + a fake FinancialViewChecker, mirroring
// application/services/control_center_service_test.go's fakes rather than
// mocking the handler's dependency directly (there is nothing to mock it
// with — no interface exists at the handler boundary).
// ---------------------------------------------------------------------------

type ccFakeKPIReader struct{}

func (f *ccFakeKPIReader) CountOwnersExcludingDeleted(_ context.Context, _ domain.ID) (int64, error) {
	return 0, nil
}
func (f *ccFakeKPIReader) CountProperties(_ context.Context, _ domain.ID, _ *domain.ID) (int64, error) {
	return 0, nil
}
func (f *ccFakeKPIReader) CountActiveRenters(_ context.Context, _ domain.ID, _ *domain.ID) (int64, error) {
	return 0, nil
}
func (f *ccFakeKPIReader) CountMaintenanceByStatus(_ context.Context, _ domain.ID, _ string) (int64, error) {
	return 0, nil
}
func (f *ccFakeKPIReader) SumPaidRevenueForMonth(_ context.Context, _ domain.ID, _ string) (int64, string, error) {
	return 0, "XOF", nil
}
func (f *ccFakeKPIReader) SumActiveLeaseRentForPeriod(_ context.Context, _ domain.ID, _, _ time.Time) (int64, string, error) {
	return 0, "XOF", nil
}
func (f *ccFakeKPIReader) DashboardCounts(_ context.Context, _ domain.ID) (*services.KPIDashboardCounts, error) {
	return &services.KPIDashboardCounts{RevenueCurrency: "XOF"}, nil
}
func (f *ccFakeKPIReader) OverviewCounts(_ context.Context, _ domain.ID) (*services.OverviewCounts, error) {
	return &services.OverviewCounts{}, nil
}

type ccFakeFinancialViewChecker struct{ allowed bool }

func (f *ccFakeFinancialViewChecker) CanViewFinancials(_ context.Context, _ domain.ID) bool {
	return f.allowed
}

func newTestKPIHandlerForControlCenter(allowed bool) (*KPIHandler, domain.ID, domain.ID) {
	svc := services.NewKPITrackerService(&ccFakeKPIReader{}, nil, nil, nil)
	svc.SetFinancialViewChecker(&ccFakeFinancialViewChecker{allowed: allowed})
	return NewKPIHandler(svc), domain.NewID(), domain.NewID()
}

func TestGetControlCenter_Forbidden(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler, tenantID, userID := newTestKPIHandlerForControlCenter(false)

	router := gin.New()
	router.GET("/control-center", func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		handler.GetControlCenter(c)
	})

	req := httptest.NewRequest(http.MethodGet, "/control-center", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func TestGetControlCenter_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler, tenantID, userID := newTestKPIHandlerForControlCenter(true)

	router := gin.New()
	router.GET("/control-center", func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		handler.GetControlCenter(c)
	})

	req := httptest.NewRequest(http.MethodGet, "/control-center", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var body struct {
		Data services.ControlCenterResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Empty(t, body.Data.Exceptions)
	assert.True(t, body.Data.IsCurrentMonth) // no ?month= -> defaults to current month
}

func TestGetControlCenter_MonthQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("explicit past month -> is_current_month false", func(t *testing.T) {
		handler, tenantID, userID := newTestKPIHandlerForControlCenter(true)
		router := gin.New()
		router.GET("/control-center", func(c *gin.Context) {
			c.Set("tenant_id", tenantID)
			c.Set("user_id", userID)
			handler.GetControlCenter(c)
		})

		req := httptest.NewRequest(http.MethodGet, "/control-center?month=2024-03", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)

		var body struct {
			Data services.ControlCenterResponse `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.False(t, body.Data.IsCurrentMonth)
		assert.Equal(t, "2024-03", body.Data.MonthEndClose.PeriodMonth.Format("2006-01"))
	})

	t.Run("invalid month -> falls back to current month, no error", func(t *testing.T) {
		handler, tenantID, userID := newTestKPIHandlerForControlCenter(true)
		router := gin.New()
		router.GET("/control-center", func(c *gin.Context) {
			c.Set("tenant_id", tenantID)
			c.Set("user_id", userID)
			handler.GetControlCenter(c)
		})

		req := httptest.NewRequest(http.MethodGet, "/control-center?month=not-a-month", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)

		var body struct {
			Data services.ControlCenterResponse `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.True(t, body.Data.IsCurrentMonth)
	})
}

func TestGetControlCenter_MissingTenant(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler, _, userID := newTestKPIHandlerForControlCenter(true)

	router := gin.New()
	router.GET("/control-center", func(c *gin.Context) {
		c.Set("user_id", userID) // tenant_id deliberately omitted
		handler.GetControlCenter(c)
	})

	req := httptest.NewRequest(http.MethodGet, "/control-center", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}
