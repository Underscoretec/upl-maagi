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

	financialServices "maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
)

type fakeForceRunner struct {
	called    bool
	gotAsOf   time.Time
	gotRenter *sharedDomain.ID
	result    financialServices.SweepResult
	err       error
}

func (f *fakeForceRunner) RunForTenant(_ context.Context, _ sharedDomain.ID, asOf time.Time, renterID *sharedDomain.ID) (financialServices.SweepResult, error) {
	f.called = true
	f.gotAsOf = asOf
	f.gotRenter = renterID
	return f.result, f.err
}

func dispatchRun(t *testing.T, h *InvoiceRunHandler, tenantID sharedDomain.ID, body map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	b, _ := json.Marshal(body)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/invoices/runs", bytes.NewReader(b))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set("tenant_id", tenantID)
	h.CreateRun(c)
	return w
}

func runHandler(runner InvoiceForceRunner) *InvoiceRunHandler {
	return NewInvoiceRunHandler(func() InvoiceForceRunner { return runner }, logger.NewTestDomainLogger())
}

func TestInvoiceRun_Happy_AllRenters(t *testing.T) {
	gin.SetMode(gin.TestMode)
	runner := &fakeForceRunner{result: financialServices.SweepResult{Issued: 3, Skipped: 1}}
	h := runHandler(runner)

	w := dispatchRun(t, h, sharedDomain.NewID(), map[string]any{"period": "2026-10"})
	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.True(t, runner.called)
	assert.Nil(t, runner.gotRenter)
	// asOf = last instant of October 2026.
	assert.Equal(t, time.October, runner.gotAsOf.Month())
	assert.Equal(t, 31, runner.gotAsOf.Day())
	assert.Contains(t, w.Body.String(), "\"generated\":3")
	assert.Contains(t, w.Body.String(), "\"skipped\":1")
}

func TestInvoiceRun_Happy_SingleRenter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	runner := &fakeForceRunner{result: financialServices.SweepResult{Issued: 1}}
	h := runHandler(runner)
	renter := sharedDomain.NewID()

	w := dispatchRun(t, h, sharedDomain.NewID(), map[string]any{"period": "2026-10", "renter_id": renter.String()})
	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
	if assert.NotNil(t, runner.gotRenter) {
		assert.Equal(t, renter.String(), runner.gotRenter.String())
	}
}

func TestInvoiceRun_InvalidPeriod(t *testing.T) {
	gin.SetMode(gin.TestMode)
	runner := &fakeForceRunner{}
	h := runHandler(runner)

	w := dispatchRun(t, h, sharedDomain.NewID(), map[string]any{"period": "October"})
	assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	assert.False(t, runner.called)
}

func TestInvoiceRun_InvalidRenterID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	runner := &fakeForceRunner{}
	h := runHandler(runner)

	w := dispatchRun(t, h, sharedDomain.NewID(), map[string]any{"period": "2026-10", "renter_id": "not-an-id"})
	assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	assert.False(t, runner.called)
}

func TestInvoiceRun_UnavailableWhenRunnerNil(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewInvoiceRunHandler(func() InvoiceForceRunner { return nil }, logger.NewTestDomainLogger())

	w := dispatchRun(t, h, sharedDomain.NewID(), map[string]any{"period": "2026-10"})
	assert.Equal(t, http.StatusServiceUnavailable, w.Code, w.Body.String())
}
