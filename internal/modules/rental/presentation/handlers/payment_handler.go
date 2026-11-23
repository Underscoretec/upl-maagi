package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	authServices "maagi/internal/modules/auth/application/services"
	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// parsePaymentIDFromInterface converts interface{} to domain.ID, handling both string and domain.ID types
func parsePaymentIDFromInterface(val interface{}) (domain.ID, error) {
	if val == nil {
		return domain.ID{}, fmt.Errorf("nil id value")
	}
	switch v := val.(type) {
	case string:
		return domain.ParseID(v)
	case domain.ID:
		return v, nil
	case *domain.ID:
		if v == nil {
			return domain.ID{}, fmt.Errorf("nil id pointer")
		}
		return *v, nil
	default:
		return domain.ID{}, fmt.Errorf("unsupported id type: %T", val)
	}
}

type PaymentHandler struct {
	paymentService *services.PaymentService
	// authzService is wired via SetAuthzService (in payment_patch_handler.go).
	// When nil, PatchPayment runs in permissive mode (tests + unwired envs).
	authzService *authServices.AuthorizationService
}

func NewPaymentHandler(paymentService *services.PaymentService) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
	}
}

func parsePaymentPagination(c *gin.Context) (int, int) {
	page := 1
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	pageSize := 10
	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	return page, pageSize
}

// CreatePayment creates a new rent payment
// @Summary Create a new rent payment
// @Description Create a new rent payment record in the system
// @Tags Payments
// @Accept json
// @Produce json
// @Param payment body services.CreatePaymentRequest true "Payment data"
// @Success 201 {object} services.PaymentResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /rent-payments [post]
func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	var req services.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := parsePaymentIDFromInterface(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	tenantIDParsed, err := parsePaymentIDFromInterface(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.paymentService.CreatePayment(c.Request.Context(), req, tenantIDParsed, userIDParsed)
	if err != nil {
		if err == services.ErrRentPaymentsDeprecatedForInvoiceMode {
			presentation.SendErrorResponseWithCode(c, http.StatusConflict,
				"RENT_PAYMENTS_DEPRECATED_FOR_INVOICE_MODE",
				"This lease is invoice-mode; rent_payments writes are deprecated. Use POST /api/v1/payments/invoice-settlement instead.", err)
			return
		}

		statusCode := http.StatusInternalServerError
		message := "Failed to create payment"

		if err == services.ErrInvalidPaymentData {
			statusCode = http.StatusBadRequest
			message = "Invalid payment data"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Payment created successfully", response)
}

// GetPayment retrieves a payment by ID
// @Summary Get payment by ID
// @Description Get a specific payment by its ID
// @Tags Payments
// @Produce json
// @Param id path string true "Payment ID"
// @Success 200 {object} services.PaymentResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /rent-payments/{id} [get]
func (h *PaymentHandler) GetPayment(c *gin.Context) {
	paymentID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := parsePaymentIDFromInterface(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.paymentService.GetPayment(c.Request.Context(), paymentID, tenantIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to retrieve payment"

		if err == services.ErrPaymentNotFound {
			statusCode = http.StatusNotFound
			message = "Payment not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ProcessPayment processes a payment (records payment received)
// @Summary Process payment
// @Description Record a payment as received
// @Tags Payments
// @Accept json
// @Produce json
// @Param id path string true "Payment ID"
// @Param processRequest body services.ProcessPaymentRequest true "Process payment data"
// @Success 200 {object} services.PaymentResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /rent-payments/{id}/process [post]
// @Deprecated true
// @Description This endpoint is deprecated and will be removed on 2026-07-31.
// @Description Use PATCH /api/v1/rental/payments/{id} with `{"action":"process"}` instead.
func (h *PaymentHandler) ProcessPayment(c *gin.Context) {
	markDeprecated(c, "process")
	paymentID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err)
		return
	}

	var req services.ProcessPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Set the payment ID from the URL parameter
	req.PaymentID = paymentID

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := parsePaymentIDFromInterface(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	tenantIDParsed, err := parsePaymentIDFromInterface(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.paymentService.ProcessPayment(c.Request.Context(), req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to process payment"

		switch err {
		case services.ErrPaymentNotFound:
			statusCode = http.StatusNotFound
			message = "Payment not found"
		case services.ErrPaymentAlreadyPaid:
			statusCode = http.StatusConflict
			message = "Payment is already paid"
		case services.ErrInvalidPaymentAmount:
			statusCode = http.StatusBadRequest
			message = "Invalid payment amount"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ApplyLateFee applies a late fee to a payment
// @Summary Apply late fee
// @Description Apply a late fee to an overdue payment
// @Tags Payments
// @Accept json
// @Produce json
// @Param id path string true "Payment ID"
// @Param lateFeeRequest body services.ApplyLateFeeRequest true "Late fee data"
// @Success 200 {object} services.PaymentResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /rent-payments/{id}/late-fee [post]
// @Deprecated true
// @Description This endpoint is deprecated and will be removed on 2026-07-31.
// @Description Use PATCH /api/v1/rental/payments/{id} with `{"action":"apply_late_fee"}` instead.
func (h *PaymentHandler) ApplyLateFee(c *gin.Context) {
	markDeprecated(c, "apply_late_fee")
	paymentID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err)
		return
	}

	var req services.ApplyLateFeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Set the payment ID from the URL parameter
	req.PaymentID = paymentID

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := parsePaymentIDFromInterface(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	tenantIDParsed, err := parsePaymentIDFromInterface(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.paymentService.ApplyLateFee(c.Request.Context(), req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to apply late fee"

		if err == services.ErrPaymentNotFound {
			statusCode = http.StatusNotFound
			message = "Payment not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// RefundPayment processes a refund for a payment
// @Summary Refund payment
// @Description Process a refund for a payment
// @Tags Payments
// @Accept json
// @Produce json
// @Param id path string true "Payment ID"
// @Param refundRequest body services.RefundPaymentRequest true "Refund data"
// @Success 200 {object} services.PaymentResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /rent-payments/{id}/refund [post]
// @Deprecated true
// @Description This endpoint is deprecated and will be removed on 2026-07-31.
// @Description Use PATCH /api/v1/rental/payments/{id} with `{"action":"refund"}` instead.
func (h *PaymentHandler) RefundPayment(c *gin.Context) {
	markDeprecated(c, "refund")
	paymentID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err)
		return
	}

	var req services.RefundPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Set the payment ID from the URL parameter
	req.PaymentID = paymentID

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := parsePaymentIDFromInterface(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	tenantIDParsed, err := parsePaymentIDFromInterface(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.paymentService.RefundPayment(c.Request.Context(), req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to process refund"

		if err == services.ErrPaymentNotFound {
			statusCode = http.StatusNotFound
			message = "Payment not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetPaymentsByLease retrieves all payments for a lease
// @Summary Get payments by lease
// @Description Get all payments for a specific lease
// @Tags Payments
// @Produce json
// @Param lease_id path string true "Lease ID"
// GetPaymentEvents returns the per-transition audit log for a rent payment.
// @Summary Get payment timeline events
// @Description Returns the chronological list of state-change events for a payment (recorded, pending, cleared, reversed, refunded, late_fee_applied). Drives the timeline drawer UI.
// @Tags rental-payments
// @Produce json
// @Param id path string true "Payment ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /rent-payments/{id}/events [get]
func (h *PaymentHandler) GetPaymentEvents(c *gin.Context) {
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}
	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	paymentID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PAYMENT_ID", "Invalid payment ID", err)
		return
	}

	events, err := h.paymentService.GetPaymentEvents(c.Request.Context(), paymentID, tenantID)
	if err != nil {
		if err == services.ErrPaymentNotFound {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "PAYMENT_NOT_FOUND", "Payment not found", err)
			return
		}
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "EVENTS_FETCH_FAILED", "Failed to fetch payment events", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment events retrieved successfully", gin.H{
		"events": events,
		"total":  len(events),
	})
}

// @Success 200 {object} services.PaymentsResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{lease_id}/payments [get]
func (h *PaymentHandler) GetPaymentsByLease(c *gin.Context) {
	leaseID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := parsePaymentIDFromInterface(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Phase 3 — plumb Accept-Language into the enrichment so period labels
	// render in the requested locale.
	ctx := services.WithLocale(c.Request.Context(), c.GetHeader("Accept-Language"))
	response, err := h.paymentService.GetPaymentsByLease(ctx, leaseID, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get payments", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetOverduePayments retrieves all overdue payments
// @Summary Get overdue payments
// @Description Get all overdue payments for the tenant
// @Tags Payments
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} services.PaymentsResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /rent-payments/overdue [get]
func (h *PaymentHandler) GetOverduePayments(c *gin.Context) {
	page, pageSize := parsePaymentPagination(c)

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := parsePaymentIDFromInterface(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.paymentService.GetOverduePayments(c.Request.Context(), tenantIDParsed, page, pageSize)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get overdue payments", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetPendingPayments retrieves all pending payments
// @Summary Get pending payments
// @Description Get all pending payments for the tenant
// @Tags Payments
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} services.PaymentsResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /rent-payments/pending [get]
func (h *PaymentHandler) GetPendingPayments(c *gin.Context) {
	page, pageSize := parsePaymentPagination(c)

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := parsePaymentIDFromInterface(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.paymentService.GetPendingPayments(c.Request.Context(), tenantIDParsed, page, pageSize)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get pending payments", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ListPayments lists payments with pagination
// @Summary List payments
// @Description Get a paginated list of payments
// @Tags Payments
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param clearance_status query string false "Filter by clearance status (pending|cleared|reversed). Omit for no filter."
// @Success 200 {object} services.PaymentsResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /rent-payments [get]
func (h *PaymentHandler) ListPayments(c *gin.Context) {
	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantID, err := parsePaymentIDFromInterface(tenantIDVal)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// If lease_id is provided, filter payments by lease (non-paginated response)
	if leaseIDStr := c.Query("lease_id"); leaseIDStr != "" {
		leaseID, err := domain.ParseID(leaseIDStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
			return
		}

		// Phase 3 — plumb Accept-Language so PaymentService.enrichPeriodAndLateAfter
		// renders period labels in the operator's locale. This branch is the
		// lease-detail Payments tab in the FE (it calls /rental/payments?lease_id=...
		// rather than /rental/leases/:id/payments).
		ctx := services.WithLocale(c.Request.Context(), c.GetHeader("Accept-Language"))
		response, err := h.paymentService.GetPaymentsByLease(ctx, leaseID, tenantID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get payments for lease", err)
			return
		}

		presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
		return
	}

	// Optional clearance_status filter (Wave 3 — async clearance). Backwards-
	// compatible: omitting the parameter returns all payments regardless of status.
	var clearanceFilter *rentalDomain.ClearanceStatus
	if csStr := c.Query("clearance_status"); csStr != "" {
		cs := rentalDomain.ClearanceStatus(csStr)
		switch cs {
		case rentalDomain.ClearanceStatusPending, rentalDomain.ClearanceStatusCleared, rentalDomain.ClearanceStatusReversed:
			clearanceFilter = &cs
		default:
			presentation.SendErrorResponse(c, http.StatusBadRequest,
				"Invalid clearance_status; allowed values: pending, cleared, reversed", nil)
			return
		}
	}

	response, err := h.paymentService.ListPaymentsFiltered(c.Request.Context(), tenantID, pp.Page, pp.PageSize, clearanceFilter)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list payments", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Payments retrieved successfully", response.Payments, response.Total, pp.Page, pp.PageSize)
}

// GetPaymentsDueInRange retrieves payments due within a date range
// @Summary Get payments due in range
// @Description Get payments due within a specific date range
// @Tags Payments
// @Produce json
// @Param start_date query string true "Start date (YYYY-MM-DD)"
// @Param end_date query string true "End date (YYYY-MM-DD)"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} services.PaymentsResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /rent-payments/due-in-range [get]
func (h *PaymentHandler) GetPaymentsDueInRange(c *gin.Context) {
	page, pageSize := parsePaymentPagination(c)

	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "start_date and end_date parameters are required", nil)
		return
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid start_date format (use YYYY-MM-DD)", err)
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid end_date format (use YYYY-MM-DD)", err)
		return
	}

	if endDate.Before(startDate) {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "end_date must be after start_date", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := parsePaymentIDFromInterface(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.paymentService.GetPaymentsDueInRange(c.Request.Context(), startDate, endDate, tenantIDParsed, page, pageSize)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get payments due in range", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// SearchPayments searches payments based on criteria
// @Summary Search payments
// @Description Search payments using various criteria
// @Tags Payments
// @Accept json
// @Produce json
// @Param criteria body rentalDomain.PaymentSearchCriteria true "Search criteria"
// @Success 200 {object} services.PaymentsResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /rent-payments/search [post]
func (h *PaymentHandler) SearchPayments(c *gin.Context) {
	var criteria rentalDomain.PaymentSearchCriteria
	if err := c.ShouldBindJSON(&criteria); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid search criteria", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := parsePaymentIDFromInterface(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Set tenant ID in criteria
	criteria.TenantID = tenantIDParsed

	response, err := h.paymentService.SearchPayments(c.Request.Context(), criteria)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to search payments", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetFinancialSummary provides financial summary for payments
// @Summary Get financial summary
// @Description Get financial summary for payments within a date range
// @Tags Payments
// @Produce json
// @Param start_date query string true "Start date (YYYY-MM-DD)"
// @Param end_date query string true "End date (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /rent-payments/financial-summary [get]
func (h *PaymentHandler) GetFinancialSummary(c *gin.Context) {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "start_date and end_date parameters are required", nil)
		return
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid start_date format (use YYYY-MM-DD)", err)
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid end_date format (use YYYY-MM-DD)", err)
		return
	}

	if endDate.Before(startDate) {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "end_date must be after start_date", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := parsePaymentIDFromInterface(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.paymentService.GetFinancialSummary(c.Request.Context(), tenantIDParsed, startDate, endDate)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get financial summary", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ProcessOverduePayments processes all overdue payments (batch operation)
// @Summary Process overdue payments
// @Description Process all overdue payments with late fees (batch operation)
// @Tags Payments
// @Accept json
// @Produce json
// @Param request body map[string]int true "Late fee percentage (basis points)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /rent-payments/process-overdue [post]
func (h *PaymentHandler) ProcessOverduePayments(c *gin.Context) {
	var req struct {
		LateFeePercentage int `json:"late_fee_percentage" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if req.LateFeePercentage < 0 || req.LateFeePercentage > 10000 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Late fee percentage must be between 0 and 10000 basis points", nil)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := parsePaymentIDFromInterface(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	tenantIDParsed, err := parsePaymentIDFromInterface(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	processedCount, err := h.paymentService.ProcessOverduePayments(c.Request.Context(), tenantIDParsed, userIDParsed, req.LateFeePercentage)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to process overdue payments", err)
		return
	}

	response := map[string]interface{}{
		"processed_count": processedCount,
		"message":         "Overdue payments processed successfully",
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}
