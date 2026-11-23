package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	financialServices "maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// invoice_run_handler.go — the admin force-run endpoint: generate the renter
// invoices due as of a chosen period (idempotent), for the whole tenant or a
// single renter. Thin HTTP wrapper over RecurringSweeper.RunForTenant.

// InvoiceForceRunner is the slice of *RecurringSweeper this handler needs.
// *financialServices.RecurringSweeper satisfies it.
type InvoiceForceRunner interface {
	RunForTenant(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time, renterID *sharedDomain.ID) (financialServices.SweepResult, error)
}

// InvoiceRunHandler serves POST /api/v1/invoices/runs. The runner is resolved
// lazily (via getRunner) so the route can register before the rolling generator
// is wired; a nil runner yields HTTP 503.
type InvoiceRunHandler struct {
	getRunner func() InvoiceForceRunner
	logger    sharedDomain.Logger
}

func NewInvoiceRunHandler(getRunner func() InvoiceForceRunner, logger sharedDomain.Logger) *InvoiceRunHandler {
	return &InvoiceRunHandler{getRunner: getRunner, logger: logger}
}

// CreateInvoiceRunRequest is the POST body.
type CreateInvoiceRunRequest struct {
	Period   string `json:"period" binding:"required"` // "YYYY-MM" — the period to catch up through
	RenterID string `json:"renter_id,omitempty"`       // optional single-renter filter (renter profile id)
}

// InvoiceRunResponse reports the run outcome.
type InvoiceRunResponse struct {
	Period    string `json:"period"`
	Generated int    `json:"generated"`
	Skipped   int    `json:"skipped"` // already-issued periods (idempotent)
	Errored   int    `json:"errored"`
}

// CreateRun handles POST /api/v1/invoices/runs.
func (h *InvoiceRunHandler) CreateRun(c *gin.Context) {
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}
	tenantID, ok := tenantIDValue.(sharedDomain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	var req CreateInvoiceRunRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	periodStart, perr := time.Parse("2006-01", req.Period)
	if perr != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"FINANCIAL_INVALID_PERIOD", "period must be in YYYY-MM format", nil)
		return
	}
	// Catch up through the END of the target month: everything due on/before then
	// (including arrears) is generated; idempotent on re-run.
	asOf := time.Date(periodStart.Year(), periodStart.Month(), 1, 0, 0, 0, 0, time.UTC).
		AddDate(0, 1, 0).Add(-time.Second)

	var renterID *sharedDomain.ID
	if req.RenterID != "" {
		rid, rerr := sharedDomain.ParseID(req.RenterID)
		if rerr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"FINANCIAL_INVALID_RENTER_ID", "renter_id must be a valid id", nil)
			return
		}
		renterID = &rid
	}

	runner := h.getRunner()
	if runner == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusServiceUnavailable,
			"FINANCIAL_INVOICE_GENERATION_UNAVAILABLE",
			"Invoice generation is not enabled for this deployment.", nil)
		return
	}

	res, err := runner.RunForTenant(c.Request.Context(), tenantID, asOf, renterID)
	if err != nil {
		h.logger.Error("force-run invoice generation failed",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "period", Value: req.Period},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to run invoice generation", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invoice generation run completed",
		InvoiceRunResponse{
			Period:    req.Period,
			Generated: res.Issued,
			Skipped:   res.Skipped,
			Errored:   res.Errored,
		})
}
