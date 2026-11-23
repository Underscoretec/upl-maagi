package handlers

// CollectionsHandler exposes the F2a Collections workspace read endpoint:
//
//	GET /api/v1/collections — ListCollections (list + header KPIs)
//
// Read-only. No writes, no new state machine, no clearance gate — the
// clearance gate (actually blocking disbursement on an unmatched/flagged
// payment) is a later increment; this endpoint only SURFACES the derived
// clearance_state label for the FE to render.

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// CollectionsHandler handles the Collections workspace read endpoint.
type CollectionsHandler struct {
	svc    *services.CollectionsService
	logger sharedDomain.Logger
}

// NewCollectionsHandler creates a new CollectionsHandler.
func NewCollectionsHandler(svc *services.CollectionsService, logger sharedDomain.Logger) *CollectionsHandler {
	return &CollectionsHandler{svc: svc, logger: logger}
}

// ListCollections returns the Collections workspace page: header KPIs plus a
// paged list of incoming payments with a derived clearance_state.
//
// Query parameters (all optional):
//   - tab / status: "all" (default), "reconciliation", "partial",
//     "exceptions", "follow_up", "import_history" (stubbed — returns no rows;
//     see collections.sql for why). `tab` and `status` are synonyms — `tab`
//     takes precedence when both are given.
//   - search: matches payer name or payment reference (ILIKE).
//   - channel: exact match on payment method (e.g. "wave", "cash", "cheque").
//   - date_from / date_to (YYYY-MM-DD): bounds both the list and the
//     received_this_month/reconciled KPIs. Defaults to no bound for the list,
//     and to the current calendar month-to-date for those two KPIs.
//   - page / page_size: standard pagination (see presentation.PaginationParams).
//
// @Summary      List Collections workspace payments
// @Description  Read-only incoming-payments view with header KPIs and a derived clearance_state per row.
// @Tags         Collections
// @Produce      json
// @Param        tab       query string false "all|reconciliation|partial|exceptions|follow_up|import_history"
// @Param        status    query string false "Synonym for tab"
// @Param        search    query string false "Match payer name or reference"
// @Param        channel   query string false "Exact payment method match"
// @Param        date_from query string false "Period start (YYYY-MM-DD)"
// @Param        date_to   query string false "Period end (YYYY-MM-DD)"
// @Param        page      query int    false "Page number (default 1)"
// @Param        page_size query int    false "Page size (default 20, max 100)"
// @Success      200 {object} presentation.SuccessResponse{data=services.ListCollectionsResponse}
// @Failure      400 {object} presentation.APIErrorResponse
// @Failure      401 {object} presentation.APIErrorResponse
// @Failure      500 {object} presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /collections [get]
func (h *CollectionsHandler) ListCollections(c *gin.Context) {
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

	tab := c.Query("tab")
	if tab == "" {
		tab = c.Query("status")
	}

	var dateFrom, dateTo *time.Time
	if v := c.Query("date_from"); v != "" {
		parsed, err := time.Parse("2006-01-02", v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_date_range", "date_from must be YYYY-MM-DD", nil)
			return
		}
		dateFrom = &parsed
	}
	if v := c.Query("date_to"); v != "" {
		parsed, err := time.Parse("2006-01-02", v)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_date_range", "date_to must be YYYY-MM-DD", nil)
			return
		}
		// Inclusive end-of-day, matching GetPaymentCenterKPI's convention.
		endOfDay := parsed.Add(24*time.Hour - time.Second)
		dateTo = &endOfDay
	}
	if dateFrom != nil && dateTo != nil && dateFrom.After(*dateTo) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_date_range", "date_from must not be after date_to", nil)
		return
	}

	var channel, search *string
	if v := c.Query("channel"); v != "" {
		channel = &v
	}
	if v := c.Query("search"); v != "" {
		search = &v
	}

	req := services.ListCollectionsRequest{
		DateFrom: dateFrom, DateTo: dateTo,
		Channel: channel, Search: search, Tab: tab,
		Page: pp.Page, PageSize: pp.PageSize,
	}

	result, err := h.svc.ListCollections(c.Request.Context(), tenantID, req)
	if err != nil {
		h.logger.Error("ListCollections failed",
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		)
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "collections_query_failed", "Failed to list collections", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Collections retrieved successfully", result)
}
