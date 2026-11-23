package handlers

// FinancialDashboardHandler exposes the Aperçu Financier KPI endpoint.
//
//	GET  /api/v1/financial/dashboard-kpi   — GetFinancialDashboardKPI
//
// P0b implementation: re-points the Financial Overview KPIs at the canonical
// financial.transactions table (post-Alt-B), mirroring the Payment Center
// GetPaymentCenterKPI pattern (P0a).

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// FinancialDashboardHandler handles requests for the Aperçu Financier KPI page.
type FinancialDashboardHandler struct {
	svc    *services.FinancialDashboardService
	logger sharedDomain.Logger
}

// NewFinancialDashboardHandler creates a new FinancialDashboardHandler.
func NewFinancialDashboardHandler(svc *services.FinancialDashboardService, logger sharedDomain.Logger) *FinancialDashboardHandler {
	return &FinancialDashboardHandler{svc: svc, logger: logger}
}

// GetFinancialDashboardKPI returns the KPI values for the Aperçu Financier page.
//
// Query parameters (all optional):
//   - date_from (YYYY-MM-DD): start of the period (inclusive)
//   - date_to   (YYYY-MM-DD): end of the period   (inclusive)
//   - year  (int): shorthand — if set with month, resolves to that calendar month
//   - month (int): 1–12; used together with year
//   - all_time (bool): ignore date params and return aggregates across all history
//
// Period resolution order:
//  1. If all_time=true → unbounded query.
//  2. If date_from + date_to are both provided → use them directly.
//  3. If year + month are provided → calendar month [year-month-01, year-month-last].
//  4. Otherwise → default: last completed calendar month.
//
// When the selected period returns no data, the response embeds an all_time_fallback
// block so the frontend can display all-time figures without a second round-trip.
//
// Error code for invalid date range: invalid_date_range.
//
// @Summary      Get Financial Dashboard KPI
// @Description  Returns rent collected, commissions, expenses, and net revenue for the Aperçu Financier page, directly from financial.transactions.
// @Tags         FinancialDashboard
// @Produce      json
// @Param        date_from query string false "Period start (YYYY-MM-DD)"
// @Param        date_to   query string false "Period end   (YYYY-MM-DD)"
// @Param        year      query int    false "Calendar year  (paired with month)"
// @Param        month     query int    false "Calendar month 1–12 (paired with year)"
// @Param        all_time  query bool   false "Return all-time aggregates (ignores other date params)"
// @Success      200 {object} presentation.SuccessResponse{data=services.FinancialDashboardKPIResponse}
// @Failure      400 {object} presentation.APIErrorResponse
// @Failure      401 {object} presentation.APIErrorResponse
// @Failure      500 {object} presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /financial/dashboard-kpi [get]
func (h *FinancialDashboardHandler) GetFinancialDashboardKPI(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return
	}

	tid, ok := tenantID.(sharedDomain.ID)
	if !ok {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Invalid tenant context", nil)
		return
	}

	// ── Parse all_time ───────────────────────────────────────────────────────
	allTime := false
	if v := c.Query("all_time"); v == "true" || v == "1" {
		allTime = true
	}

	var req services.FinancialDashboardKPIRequest
	req.AllTime = allTime

	if !allTime {
		// ── Parse explicit date_from / date_to ───────────────────────────────
		dateFrom := c.Query("date_from")
		dateTo := c.Query("date_to")

		if dateFrom != "" && dateTo != "" {
			var err error
			req.DateFrom, err = time.Parse("2006-01-02", dateFrom)
			if err != nil {
				presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_date_range", "date_from must be YYYY-MM-DD", nil)
				return
			}
			req.DateTo, err = time.Parse("2006-01-02", dateTo)
			if err != nil {
				presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_date_range", "date_to must be YYYY-MM-DD", nil)
				return
			}
			// end of day for date_to
			req.DateTo = req.DateTo.Add(24*time.Hour - time.Second)

			if req.DateFrom.After(req.DateTo) {
				presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_date_range", "date_from must not be after date_to", nil)
				return
			}
		} else {
			// ── Parse year + month shorthand ─────────────────────────────────
			yearStr := c.Query("year")
			monthStr := c.Query("month")

			if yearStr != "" && monthStr != "" {
				year, err := strconv.Atoi(yearStr)
				if err != nil || year < 2000 || year > 2100 {
					presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_date_range", "year must be an integer between 2000 and 2100", nil)
					return
				}
				month, err := strconv.Atoi(monthStr)
				if err != nil || month < 1 || month > 12 {
					presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_date_range", "month must be between 1 and 12", nil)
					return
				}
				req.DateFrom = time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
				// last instant of the last day of the month
				req.DateTo = req.DateFrom.AddDate(0, 1, 0).Add(-time.Second)
			} else {
				// ── Default: last completed calendar month ────────────────────
				now := time.Now().UTC()
				firstOfThisMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
				req.DateTo = firstOfThisMonth.Add(-time.Second)   // last second of previous month
				req.DateFrom = firstOfThisMonth.AddDate(0, -1, 0) // first day of previous month
			}
		}
	}

	result, err := h.svc.GetFinancialDashboardKPI(c.Request.Context(), tid, req)
	if err != nil {
		h.logger.Error("GetFinancialDashboardKPI failed",
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "tenant_id", Value: tid},
		)
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "kpi_query_failed", "Failed to compute Financial Dashboard KPIs", err)
		return
	}

	// When the primary period has no data, automatically re-run for all-time
	// and embed the fallback in the response (mirrors P0a pattern).
	if !result.HasData && !req.AllTime {
		atReq := services.FinancialDashboardKPIRequest{AllTime: true}
		atResult, atErr := h.svc.GetFinancialDashboardKPI(c.Request.Context(), tid, atReq)
		if atErr == nil {
			type responseWithFallback struct {
				*services.FinancialDashboardKPIResponse
				AllTimeFallback *services.FinancialDashboardKPIResponse `json:"all_time_fallback,omitempty"`
			}
			presentation.SendSuccessResponse(c, http.StatusOK, "Financial Dashboard KPIs retrieved (no data for period — all-time fallback included)", &responseWithFallback{
				FinancialDashboardKPIResponse: result,
				AllTimeFallback:               atResult,
			})
			return
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Financial Dashboard KPIs retrieved successfully", result)
}
