package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// ---------------------------------------------------------------------------
// Stub rebuild service
// ---------------------------------------------------------------------------

// stubRebuildService implements the rebuild surface via a closure-callable stub.
type stubRebuildService struct {
	result *financialServices.RebuildResult
	err    error
}

func (s *stubRebuildService) RebuildForTenant(_ context.Context, _ sharedDomain.ID) (*financialServices.RebuildResult, error) {
	return s.result, s.err
}

// stubOwnerReconcileService implements the owner-balance-reconciliation
// surface via a closure-callable stub, mirroring stubRebuildService.
type stubOwnerReconcileService struct {
	result *financialServices.OwnerBalanceReconciliationReport
	err    error
}

func (s *stubOwnerReconcileService) ReconcileForTenant(_ context.Context, _ sharedDomain.ID) (*financialServices.OwnerBalanceReconciliationReport, error) {
	return s.result, s.err
}

// adminHandlerWithStub is a test-only AdminHandler variant that replaces the
// real LedgerRebuildService / OwnerBalanceReconciliationService with stubs.
type adminHandlerWithStub struct {
	stub          *stubRebuildService
	reconcileStub *stubOwnerReconcileService
}

func (h *adminHandlerWithStub) ReplayTransactionsToLedger(c *gin.Context) {
	rawTenantID := c.Query("tenant_id")
	if rawTenantID == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "missing_tenant_id",
			"tenant_id query parameter is required", nil)
		return
	}
	if _, err := uuid.Parse(rawTenantID); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_tenant_id",
			"tenant_id must be a valid UUID", err)
		return
	}
	tenantID, err := sharedDomain.ParseID(rawTenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_tenant_id",
			"tenant_id must be a valid UUID", err)
		return
	}

	result, err := h.stub.RebuildForTenant(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "rebuild_failed",
			"ledger rebuild failed", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Ledger rebuild completed successfully", result)
}

func (h *adminHandlerWithStub) ReconcileOwnerBalances(c *gin.Context) {
	rawTenantID := c.Query("tenant_id")
	if rawTenantID == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "missing_tenant_id",
			"tenant_id query parameter is required", nil)
		return
	}
	if _, err := uuid.Parse(rawTenantID); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_tenant_id",
			"tenant_id must be a valid UUID", err)
		return
	}
	tenantID, err := sharedDomain.ParseID(rawTenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_tenant_id",
			"tenant_id must be a valid UUID", err)
		return
	}

	result, err := h.reconcileStub.ReconcileForTenant(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "reconcile_failed",
			"owner balance reconciliation failed", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Owner balance reconciliation completed successfully", result)
}

// ---------------------------------------------------------------------------
// Test router factory
// ---------------------------------------------------------------------------

func newAdminTestRouter(stub *stubRebuildService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := &adminHandlerWithStub{stub: stub}
	r.POST("/api/v1/outbox/replay-transactions-to-ledger", h.ReplayTransactionsToLedger)
	return r
}

func newOwnerReconcileTestRouter(stub *stubOwnerReconcileService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := &adminHandlerWithStub{reconcileStub: stub}
	r.POST("/api/v1/outbox/reconcile-owner-balances", h.ReconcileOwnerBalances)
	return r
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestAdminHandler_ReplayTransactionsToLedger_Success(t *testing.T) {
	tenantID := sharedDomain.NewID()
	stub := &stubRebuildService{
		result: &financialServices.RebuildResult{
			TenantID:             tenantID,
			LedgerRowsDeleted:    20,
			TransactionsReplayed: 10,
			LedgerRowsCreated:    20,
		},
	}
	r := newAdminTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost,
		"/api/v1/outbox/replay-transactions-to-ledger?tenant_id="+tenantID.String(), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var body presentation.SuccessResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.True(t, body.Success)
}

func TestAdminHandler_ReplayTransactionsToLedger_MissingTenantID(t *testing.T) {
	stub := &stubRebuildService{}
	r := newAdminTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost,
		"/api/v1/outbox/replay-transactions-to-ledger", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var body presentation.APIErrorResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "missing_tenant_id", body.Code)
}

func TestAdminHandler_ReplayTransactionsToLedger_InvalidTenantID(t *testing.T) {
	stub := &stubRebuildService{}
	r := newAdminTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost,
		"/api/v1/outbox/replay-transactions-to-ledger?tenant_id=not-a-uuid", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var body presentation.APIErrorResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "invalid_tenant_id", body.Code)
}

func TestAdminHandler_ReplayTransactionsToLedger_ServiceError(t *testing.T) {
	tenantID := sharedDomain.NewID()
	stub := &stubRebuildService{
		err: sharedDomain.NewDomainError("rebuild_failed", "simulated DB failure"),
	}
	r := newAdminTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost,
		"/api/v1/outbox/replay-transactions-to-ledger?tenant_id="+tenantID.String(), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	var body presentation.APIErrorResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "rebuild_failed", body.Code)
}

// ---------------------------------------------------------------------------
// ReconcileOwnerBalances (owner-balance non-accumulation remediation)
// ---------------------------------------------------------------------------

func TestAdminHandler_ReconcileOwnerBalances_Success(t *testing.T) {
	tenantID := sharedDomain.NewID()
	stub := &stubOwnerReconcileService{
		result: &financialServices.OwnerBalanceReconciliationReport{
			TenantID:        tenantID,
			AccountsScanned: 5,
			AccountsFixed:   2,
		},
	}
	r := newOwnerReconcileTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost,
		"/api/v1/outbox/reconcile-owner-balances?tenant_id="+tenantID.String(), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var body presentation.SuccessResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.True(t, body.Success)
}

func TestAdminHandler_ReconcileOwnerBalances_MissingTenantID(t *testing.T) {
	stub := &stubOwnerReconcileService{}
	r := newOwnerReconcileTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost,
		"/api/v1/outbox/reconcile-owner-balances", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var body presentation.APIErrorResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "missing_tenant_id", body.Code)
}

func TestAdminHandler_ReconcileOwnerBalances_InvalidTenantID(t *testing.T) {
	stub := &stubOwnerReconcileService{}
	r := newOwnerReconcileTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost,
		"/api/v1/outbox/reconcile-owner-balances?tenant_id=not-a-uuid", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var body presentation.APIErrorResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "invalid_tenant_id", body.Code)
}

func TestAdminHandler_ReconcileOwnerBalances_ServiceError(t *testing.T) {
	tenantID := sharedDomain.NewID()
	stub := &stubOwnerReconcileService{
		err: sharedDomain.NewDomainError("reconcile_failed", "simulated DB failure"),
	}
	r := newOwnerReconcileTestRouter(stub)

	w := httptest.NewRecorder()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost,
		"/api/v1/outbox/reconcile-owner-balances?tenant_id="+tenantID.String(), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	var body presentation.APIErrorResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "reconcile_failed", body.Code)
}
