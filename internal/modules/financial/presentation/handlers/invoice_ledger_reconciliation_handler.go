package handlers

// IF-1 — read-only reconciliation harness endpoint.
// docs/proposals/agency/financial/invoice/09-invoice-ledger-reconciliation.md
// docs/BACKLOG.md §A IF-1

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// InvoiceLedgerReconciliationServiceInterface is the narrow slice of
// InvoiceLedgerReconciliationService this handler depends on.
type InvoiceLedgerReconciliationServiceInterface interface {
	Reconcile(ctx context.Context, tenantID sharedDomain.ID, filter services.ReconciliationFilter) (services.ReconciliationResult, error)
}

// InvoiceLedgerReconciliationHandler exposes the read-only IF-1 harness.
type InvoiceLedgerReconciliationHandler struct {
	service InvoiceLedgerReconciliationServiceInterface
}

// NewInvoiceLedgerReconciliationHandler constructs the handler.
func NewInvoiceLedgerReconciliationHandler(service InvoiceLedgerReconciliationServiceInterface) *InvoiceLedgerReconciliationHandler {
	return &InvoiceLedgerReconciliationHandler{service: service}
}

// GetReconciliation reconciles the renter-AR ledger balance against the
// invoice-derived outstanding balance, per lease, for the caller's tenant.
//
// @Summary IF-1 invoice/ledger reconciliation (renter AR slice, read-only)
// @Description Classifies each lease match/mismatch/no_invoice, comparing renter_accounts.balance against invoice outstanding + allocations. Read-only — no data is written.
// @Tags Financial Reconciliation
// @Produce json
// @Param lease_id query string false "Scope to a single lease (UUID). Omit to sweep the whole tenant."
// @Success 200 {object} presentation.SuccessResponse{data=dto.ReconciliationResultResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /financial/reconciliation/invoice-ledger [get]
func (h *InvoiceLedgerReconciliationHandler) GetReconciliation(c *gin.Context) {
	tenantIDRaw, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantID, err := parseContextID(tenantIDRaw, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	var filter services.ReconciliationFilter
	if leaseIDStr := c.Query("lease_id"); leaseIDStr != "" {
		leaseID, err := sharedDomain.ParseID(leaseIDStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease_id", err)
			return
		}
		filter.LeaseID = &leaseID
	}
	if c.Query("summary_only") == "true" {
		filter.SummaryOnly = true
	}

	result, err := h.service.Reconcile(c.Request.Context(), tenantID, filter)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to run invoice/ledger reconciliation", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invoice/ledger reconciliation complete", dto.ReconciliationResultToResponse(result))
}
