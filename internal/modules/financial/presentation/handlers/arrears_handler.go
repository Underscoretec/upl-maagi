package handlers

// ArrearsHandler exposes the Arrears (Impayés) case-queue read endpoint:
//
//	GET /api/v1/arrears — ListArrears (paged list of renters behind on payments)
//
// Read-only. Aggregates overdue, still-outstanding invoices per lease into a
// follow-up workqueue. No writes.

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// ArrearsHandler handles the arrears case-queue read endpoint.
type ArrearsHandler struct {
	svc    *services.ArrearsService
	logger sharedDomain.Logger
}

// NewArrearsHandler creates a new ArrearsHandler.
func NewArrearsHandler(svc *services.ArrearsService, logger sharedDomain.Logger) *ArrearsHandler {
	return &ArrearsHandler{svc: svc, logger: logger}
}

// ListArrears returns the arrears queue: a page of per-lease cases (renter,
// property/unit, outstanding, overdue invoice count, oldest due date, days
// overdue), ordered oldest-overdue first.
//
// Query parameters (all optional):
//   - search: matches renter name or property title (ILIKE).
//   - page / page_size: standard pagination.
//
// @Summary      List arrears (Impayés) cases
// @Description  Read-only per-lease arrears queue aggregated from overdue, still-outstanding invoices.
// @Tags         Arrears
// @Produce      json
// @Param        search    query string false "Match renter name or property title"
// @Param        page      query int    false "Page number (default 1)"
// @Param        page_size query int    false "Page size (default 20, max 100)"
// @Success      200 {object} presentation.SuccessResponse{data=services.ListArrearsResponse}
// @Failure      401 {object} presentation.APIErrorResponse
// @Failure      500 {object} presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /arrears [get]
func (h *ArrearsHandler) ListArrears(c *gin.Context) {
	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return
	}
	tenantID, ok := tenantIDVal.(sharedDomain.ID)
	if !ok {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Invalid tenant context", nil)
		return
	}

	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	var search *string
	if v := c.Query("search"); v != "" {
		search = &v
	}

	result, err := h.svc.ListArrears(c.Request.Context(), tenantID, services.ListArrearsRequest{
		Search:   search,
		Month:    c.Query("month"), // "YYYY-MM"; empty → current month
		Page:     pp.Page,
		PageSize: pp.PageSize,
	})
	if err != nil {
		h.logger.Error("ListArrears failed",
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		)
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "arrears_query_failed", "Failed to list arrears", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Arrears retrieved successfully", result)
}
