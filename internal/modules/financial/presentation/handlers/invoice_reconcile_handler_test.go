package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeRunRepo struct{ created int }

func (f *fakeRunRepo) Create(context.Context, *financialDomain.ReconciliationRun) error {
	f.created++
	return nil
}
func (f *fakeRunRepo) GetByID(context.Context, sharedDomain.ID, sharedDomain.ID) (*financialDomain.ReconciliationRun, error) {
	return nil, nil
}
func (f *fakeRunRepo) MarkCompleted(context.Context, sharedDomain.ID, sharedDomain.ID, json.RawMessage) error {
	return nil
}
func (f *fakeRunRepo) MarkFailed(context.Context, sharedDomain.ID, sharedDomain.ID, string) error {
	return nil
}

type fakeReconcileEnqueuer struct {
	calls int
	rng   ReconcileRangeRequest
}

func (f *fakeReconcileEnqueuer) EnqueueReconcile(_ context.Context, _, _, _ sharedDomain.ID, rng ReconcileRangeRequest) error {
	f.calls++
	f.rng = rng
	return nil
}

func postReconcile(t *testing.T, body string) (*httptest.ResponseRecorder, *fakeRunRepo, *fakeReconcileEnqueuer) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	runs, enq := &fakeRunRepo{}, &fakeReconcileEnqueuer{}
	h := NewInvoiceReconcileHandler(runs, func() ReconcileEnqueuer { return enq }, nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/invoices/reconciliations", strings.NewReader(body))
	if body == "" {
		c.Request.ContentLength = 0
	}
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set("tenant_id", sharedDomain.NewID())
	h.CreateReconcile(c)
	return w, runs, enq
}

func TestCreateReconcile_WithoutBodyKeepsTheOriginalBehaviour(t *testing.T) {
	w, runs, enq := postReconcile(t, "")

	assert.Equal(t, http.StatusAccepted, w.Code)
	assert.Equal(t, 1, runs.created)
	assert.Equal(t, ReconcileRangeRequest{}, enq.rng)
}

func TestCreateReconcile_PassesTheRangeToTheJob(t *testing.T) {
	w, _, enq := postReconcile(t, `{"from":"2026-01","to":"2026-08","billing_starts":"2026-12"}`)

	require.Equal(t, http.StatusAccepted, w.Code, w.Body.String())
	assert.Equal(t, ReconcileRangeRequest{From: "2026-01", To: "2026-08", BillingStarts: "2026-12"}, enq.rng)
}

func TestCreateReconcile_RejectsABadRangeBeforeCreatingARun(t *testing.T) {
	for body, code := range map[string]string{
		`{"to":"2026-8-31"}`:                          "RECONCILE_INVALID_MONTH",
		`{"from":"2026-09","to":"2026-08"}`:           "RECONCILE_INVALID_RANGE",
		`{"to":"2026-08","billing_starts":"2026-08"}`: "RECONCILE_INVALID_RANGE",
		`{"to":"2026-08","billing_starts":"2099-01"}`: "RECONCILE_INVALID_RANGE",
		`{"to":`: "RECONCILE_INVALID_BODY",
	} {
		w, runs, enq := postReconcile(t, body)

		assert.Equal(t, http.StatusBadRequest, w.Code, body)
		assert.Contains(t, w.Body.String(), code, body)
		assert.Zero(t, runs.created, body)
		assert.Zero(t, enq.calls, body)
	}
}
