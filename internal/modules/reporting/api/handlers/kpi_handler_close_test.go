package handlers

import (
	"bytes"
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
// PATCH /reporting/control-center/close — ToggleMonthEndCloseTask. Mirrors
// kpi_handler_control_center_test.go's harness (a real *services.
// KPITrackerService over fakes), adding a fake PeriodCloseStore so the
// MANUAL-task success path is exercisable.
// ---------------------------------------------------------------------------

type closeFakePeriodCloseStore struct {
	records map[string]services.PeriodCloseRecord
}

func newCloseFakePeriodCloseStore() *closeFakePeriodCloseStore {
	return &closeFakePeriodCloseStore{records: map[string]services.PeriodCloseRecord{}}
}

func (f *closeFakePeriodCloseStore) key(tenantID domain.ID, periodMonth time.Time) string {
	return tenantID.String() + "|" + periodMonth.Format("2006-01")
}

func (f *closeFakePeriodCloseStore) GetOrCreate(_ context.Context, tenantID domain.ID, periodMonth time.Time) (services.PeriodCloseRecord, error) {
	k := f.key(tenantID, periodMonth)
	if rec, ok := f.records[k]; ok {
		return rec, nil
	}
	rec := services.PeriodCloseRecord{TenantID: tenantID, PeriodMonth: periodMonth, TaskStates: map[string]services.PeriodCloseTaskState{}, Version: 1}
	f.records[k] = rec
	return rec, nil
}

func (f *closeFakePeriodCloseStore) ToggleTask(_ context.Context, tenantID domain.ID, periodMonth time.Time, taskKey string, done bool, doneBy domain.ID) (services.PeriodCloseRecord, error) {
	k := f.key(tenantID, periodMonth)
	rec, ok := f.records[k]
	if !ok {
		rec = services.PeriodCloseRecord{TenantID: tenantID, PeriodMonth: periodMonth, TaskStates: map[string]services.PeriodCloseTaskState{}, Version: 1}
	}
	state := services.PeriodCloseTaskState{Done: done}
	if done {
		now := time.Now().UTC()
		by := doneBy
		state.DoneBy = &by
		state.DoneAt = &now
	}
	rec.TaskStates[taskKey] = state
	rec.Version++
	f.records[k] = rec
	return rec, nil
}

func newTestRouterForClose(handler *KPIHandler, tenantID, userID domain.ID) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.PATCH("/control-center/close", func(c *gin.Context) {
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		handler.ToggleMonthEndCloseTask(c)
	})
	return router
}

func doPatchClose(router *gin.Engine, body map[string]interface{}) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPatch, "/control-center/close", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestToggleMonthEndCloseTask_Forbidden(t *testing.T) {
	handler, tenantID, userID := newTestKPIHandlerForControlCenter(false)
	router := newTestRouterForClose(handler, tenantID, userID)

	rec := doPatchClose(router, map[string]interface{}{"task_key": "statements_sent", "done": true})
	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func TestToggleMonthEndCloseTask_RejectsAutoTask(t *testing.T) {
	handler, tenantID, userID := newTestKPIHandlerForControlCenter(true)
	router := newTestRouterForClose(handler, tenantID, userID)

	rec := doPatchClose(router, map[string]interface{}{"task_key": "exceptions_cleared", "done": true})
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestToggleMonthEndCloseTask_UnknownTask(t *testing.T) {
	handler, tenantID, userID := newTestKPIHandlerForControlCenter(true)
	router := newTestRouterForClose(handler, tenantID, userID)

	rec := doPatchClose(router, map[string]interface{}{"task_key": "not_a_real_task", "done": true})
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestToggleMonthEndCloseTask_StoreUnavailable(t *testing.T) {
	// newTestKPIHandlerForControlCenter wires no PeriodCloseStore.
	handler, tenantID, userID := newTestKPIHandlerForControlCenter(true)
	router := newTestRouterForClose(handler, tenantID, userID)

	rec := doPatchClose(router, map[string]interface{}{"task_key": "statements_sent", "done": true})
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
}

func TestToggleMonthEndCloseTask_MissingTaskKey(t *testing.T) {
	handler, tenantID, userID := newTestKPIHandlerForControlCenter(true)
	router := newTestRouterForClose(handler, tenantID, userID)

	rec := doPatchClose(router, map[string]interface{}{"done": true})
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestToggleMonthEndCloseTask_Success(t *testing.T) {
	svc := services.NewKPITrackerService(&ccFakeKPIReader{}, nil, nil, nil)
	svc.SetFinancialViewChecker(&ccFakeFinancialViewChecker{allowed: true})
	svc.SetPeriodCloseStore(newCloseFakePeriodCloseStore())
	handler := NewKPIHandler(svc)
	tenantID, userID := domain.NewID(), domain.NewID()
	router := newTestRouterForClose(handler, tenantID, userID)

	rec := doPatchClose(router, map[string]interface{}{"task_key": "statements_sent", "done": true})
	require.Equal(t, http.StatusOK, rec.Code)

	var body struct {
		Data services.ControlCenterMonthEndClose `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	found := false
	for _, task := range body.Data.Tasks {
		if task.Key == "statements_sent" {
			found = true
			assert.True(t, task.Done)
		}
	}
	assert.True(t, found, "statements_sent task should be present in the response")
}
