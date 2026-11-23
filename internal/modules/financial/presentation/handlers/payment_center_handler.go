package handlers

// PaymentCenterHandler exposes the Payment Center endpoints:
//
//   POST /api/v1/payments/vendor          RecordVendorPayment
//   POST /api/v1/payments/renter-refund   RecordRenterRefund
//   GET  /api/v1/payments/center-kpi      GetPaymentCenterKPI

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// PaymentCenterHandler handles ad-hoc payment recording requests.
type PaymentCenterHandler struct {
	svc    *services.PaymentCenterService
	logger sharedDomain.Logger
}

// NewPaymentCenterHandler creates a new PaymentCenterHandler.
func NewPaymentCenterHandler(svc *services.PaymentCenterService, logger sharedDomain.Logger) *PaymentCenterHandler {
	return &PaymentCenterHandler{svc: svc, logger: logger}
}

// RecordVendorPayment records a one-off vendor payment.
// @Summary Record vendor payment
// @Description Records an ad-hoc payment to a vendor and materialises paired ledger entries synchronously.
// @Tags PaymentCenter
// @Accept json
// @Produce json
// @Param request body services.RecordVendorPaymentRequest true "Vendor payment request"
// @Success 201 {object} presentation.SuccessResponse{data=services.RecordVendorPaymentResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /payments/vendor [post]
func (h *PaymentCenterHandler) RecordVendorPayment(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return
	}
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "User ID not found in context", nil)
		return
	}

	var req services.RecordVendorPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_request", "Invalid request body", err)
		return
	}

	result, err := h.svc.RecordVendorPayment(
		c.Request.Context(),
		req,
		tenantID.(sharedDomain.ID),
		userID.(sharedDomain.ID),
	)
	if err != nil {
		var domErr *sharedDomain.DomainError
		if errors.As(err, &domErr) {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, domErr.Type, domErr.Message, nil)
			return
		}
		h.logger.Error("RecordVendorPayment failed",
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		)
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "recording_failed", "Failed to record vendor payment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Vendor payment recorded successfully", result)
}

// RecordRenterRefund records a one-off renter refund.
// @Summary Record renter refund
// @Description Records an ad-hoc refund to a renter (security deposit, overpayment, or other) and materialises paired ledger entries synchronously.
// @Tags PaymentCenter
// @Accept json
// @Produce json
// @Param request body services.RecordRenterRefundRequest true "Renter refund request"
// @Success 201 {object} presentation.SuccessResponse{data=services.RecordRenterRefundResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /payments/renter-refund [post]
func (h *PaymentCenterHandler) RecordRenterRefund(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return
	}
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "User ID not found in context", nil)
		return
	}

	var req services.RecordRenterRefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_request", "Invalid request body", err)
		return
	}

	result, err := h.svc.RecordRenterRefund(
		c.Request.Context(),
		req,
		tenantID.(sharedDomain.ID),
		userID.(sharedDomain.ID),
	)
	if err != nil {
		var domErr *sharedDomain.DomainError
		if errors.As(err, &domErr) {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, domErr.Type, domErr.Message, nil)
			return
		}
		h.logger.Error("RecordRenterRefund failed",
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		)
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "recording_failed", "Failed to record renter refund", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Renter refund recorded successfully", result)
}

// GetPaymentCenterKPI returns the four KPI values for the Payment Center page.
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
// Response shape: PaymentCenterKPIResponse (snake_case JSON tags throughout).
// Error code for invalid date range: invalid_date_range.
//
// @Summary      Get Payment Center KPI
// @Description  Returns rent collected, commissions, expenses, and net revenue for the given period, directly from financial.transactions.
// @Tags         PaymentCenter
// @Produce      json
// @Param        date_from query string false "Period start (YYYY-MM-DD)"
// @Param        date_to   query string false "Period end   (YYYY-MM-DD)"
// @Param        year      query int    false "Calendar year  (paired with month)"
// @Param        month     query int    false "Calendar month 1–12 (paired with year)"
// @Param        all_time  query bool   false "Return all-time aggregates (ignores other date params)"
// @Success      200 {object} presentation.SuccessResponse{data=services.PaymentCenterKPIResponse}
// @Failure      400 {object} presentation.APIErrorResponse
// @Failure      401 {object} presentation.APIErrorResponse
// @Failure      500 {object} presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /payments/center-kpi [get]
func (h *PaymentCenterHandler) GetPaymentCenterKPI(c *gin.Context) {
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

	var req services.PaymentCenterKPIRequest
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

	result, err := h.svc.GetPaymentCenterKPI(c.Request.Context(), tid, req)
	if err != nil {
		h.logger.Error("GetPaymentCenterKPI failed",
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "tenant_id", Value: tid},
		)
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "kpi_query_failed", "Failed to compute Payment Center KPIs", err)
		return
	}

	// When the primary period has no data, automatically re-run for all-time
	// and mark has_data=false on the primary result so the frontend shows the
	// "no data for this period" banner. The all-time fallback is embedded in
	// the same response under all_time_fallback to avoid a second round-trip.
	if !result.HasData && !req.AllTime {
		atReq := services.PaymentCenterKPIRequest{AllTime: true}
		atResult, atErr := h.svc.GetPaymentCenterKPI(c.Request.Context(), tid, atReq)
		if atErr == nil {
			// Embed the all-time data inside the primary response so the
			// frontend can display it without an extra request.
			type responseWithFallback struct {
				*services.PaymentCenterKPIResponse
				AllTimeFallback *services.PaymentCenterKPIResponse `json:"all_time_fallback,omitempty"`
			}
			presentation.SendSuccessResponse(c, http.StatusOK, "Payment Center KPIs retrieved (no data for period — all-time fallback included)", &responseWithFallback{
				PaymentCenterKPIResponse: result,
				AllTimeFallback:          atResult,
			})
			return
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment Center KPIs retrieved successfully", result)
}
