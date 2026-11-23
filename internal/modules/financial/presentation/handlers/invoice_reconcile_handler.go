package handlers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// invoice_reconcile_handler.go — the agency-admin import↔schedule reconciliation
// endpoint (P0.3). POST enqueues a background River job + creates a run row; GET
// reports the run's status + report. Tenant-scoped (tenant from JWT); gated
// AgencyAdminOnly at the route.

// ReconcileEnqueuer enqueues the background reconciliation job. Implemented in
// bootstrap over the River client; nil until the rolling generator is wired
// (invoice-generation flag ON), in which case the endpoint returns 503.
type ReconcileEnqueuer interface {
	EnqueueReconcile(ctx context.Context, runID, tenantID, by sharedDomain.ID, rng ReconcileRangeRequest) error
}

// InvoiceReconcileHandler serves POST/GET /api/v1/invoices/reconciliations[/:id].
// Dependencies are resolved lazily so the route can register before the River
// runtime is wired; a nil enqueuer yields HTTP 503.
type InvoiceReconcileHandler struct {
	runs        financialDomain.ReconciliationRunRepository
	getEnqueuer func() ReconcileEnqueuer
	logger      sharedDomain.Logger
}

func NewInvoiceReconcileHandler(
	runs financialDomain.ReconciliationRunRepository,
	getEnqueuer func() ReconcileEnqueuer,
	logger sharedDomain.Logger,
) *InvoiceReconcileHandler {
	return &InvoiceReconcileHandler{runs: runs, getEnqueuer: getEnqueuer, logger: logger}
}

// ReconcileRangeRequest is the optional POST body for an imported agency
// (months as YYYY-MM, all optional):
//   - from: first month to fill gaps between invoices (default: the earliest invoice);
//   - to: last month of the imported data (default: the current month);
//   - billing_starts: first month MAAGI bills (default: the month after to; at
//     most next month). The months between to and it are never billed: this run
//     skips them and the daily run only continues after the latest invoice.
//
// No body = fill every missing period up to now, as before.
type ReconcileRangeRequest struct {
	From          string `json:"from,omitempty"`
	To            string `json:"to,omitempty"`
	BillingStarts string `json:"billing_starts,omitempty"`
}

// parse validates the months and their order.
func (r ReconcileRangeRequest) parse(now time.Time) (financialServices.ReconcileRange, string, error) {
	var rng financialServices.ReconcileRange
	for _, f := range []struct {
		name, raw string
		dst       *time.Time
	}{{"from", r.From, &rng.From}, {"to", r.To, &rng.To}, {"billing_starts", r.BillingStarts, &rng.BillingStarts}} {
		if f.raw == "" {
			continue
		}
		t, err := time.Parse("2006-01", f.raw)
		if err != nil {
			return rng, "RECONCILE_INVALID_MONTH", fmt.Errorf("%s must be a month (YYYY-MM)", f.name)
		}
		*f.dst = t
	}
	if err := rng.Resolve(now).Validate(now); err != nil {
		return rng, "RECONCILE_INVALID_RANGE", err
	}
	return rng, "", nil
}

// ReconcileRunResponse is the POST/GET payload.
type ReconcileRunResponse struct {
	ID          string      `json:"id"`
	Status      string      `json:"status"` // running | completed | failed
	Report      interface{} `json:"report,omitempty"`
	Error       string      `json:"error,omitempty"`
	StartedAt   interface{} `json:"started_at,omitempty"`
	CompletedAt interface{} `json:"completed_at,omitempty"`
}

// CreateReconcile handles POST /api/v1/invoices/reconciliations — enqueue a run.
func (h *InvoiceReconcileHandler) CreateReconcile(c *gin.Context) {
	tenantID, ok := agencyTenantID(c)
	if !ok {
		return
	}
	by := agencyUserID(c) // may be empty; ledger attribution falls back to lease.CreatedBy downstream

	var rangeReq ReconcileRangeRequest
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&rangeReq); err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "RECONCILE_INVALID_BODY", "Invalid request body", nil)
			return
		}
	}
	if _, code, err := rangeReq.parse(time.Now().UTC()); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, code, err.Error(), nil)
		return
	}

	enqueuer := h.getEnqueuer()
	if enqueuer == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusServiceUnavailable,
			"FINANCIAL_RECONCILE_UNAVAILABLE",
			"Invoice reconciliation is not enabled for this deployment (invoice generation is off).", nil)
		return
	}

	run := &financialDomain.ReconciliationRun{
		ID:       sharedDomain.NewID(),
		TenantID: tenantID,
		Status:   financialDomain.ReconciliationRunRunning,
	}
	if !by.IsEmpty() {
		b := by
		run.CreatedBy = &b
	}
	if err := h.runs.Create(c.Request.Context(), run); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create reconciliation run", err)
		return
	}
	if err := enqueuer.EnqueueReconcile(c.Request.Context(), run.ID, tenantID, by, rangeReq); err != nil {
		// Best-effort: mark the run failed so the status reflects the enqueue failure.
		_ = h.runs.MarkFailed(c.Request.Context(), tenantID, run.ID, "failed to enqueue reconciliation job: "+err.Error())
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to enqueue reconciliation job", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusAccepted, "Reconciliation started",
		ReconcileRunResponse{ID: run.ID.String(), Status: string(financialDomain.ReconciliationRunRunning)})
}

// GetReconcile handles GET /api/v1/invoices/reconciliations/:id — run status + report.
func (h *InvoiceReconcileHandler) GetReconcile(c *gin.Context) {
	tenantID, ok := agencyTenantID(c)
	if !ok {
		return
	}
	id, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "FINANCIAL_INVALID_RUN_ID", "id must be a valid id", nil)
		return
	}
	run, err := h.runs.GetByID(c.Request.Context(), tenantID, id)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to read reconciliation run", err)
		return
	}
	if run == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Reconciliation run not found", nil)
		return
	}

	resp := ReconcileRunResponse{
		ID:        run.ID.String(),
		Status:    string(run.Status),
		Error:     run.Error,
		StartedAt: run.StartedAt,
	}
	if len(run.Report) > 0 {
		resp.Report = run.Report // raw JSON passthrough
	}
	if run.CompletedAt != nil {
		resp.CompletedAt = *run.CompletedAt
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Reconciliation run", resp)
}

// ─── context helpers ───────────────────────────────────────────────────────────

func agencyTenantID(c *gin.Context) (sharedDomain.ID, bool) {
	v, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return sharedDomain.ID{}, false
	}
	id, ok := v.(sharedDomain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return sharedDomain.ID{}, false
	}
	return id, true
}

func agencyUserID(c *gin.Context) sharedDomain.ID {
	if v, ok := c.Get("user_id"); ok {
		if id, ok := v.(sharedDomain.ID); ok {
			return id
		}
	}
	return sharedDomain.ID{}
}
