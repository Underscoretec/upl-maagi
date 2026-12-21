package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// OwnerFinancialHandler handles HTTP requests for owner financial operations
type OwnerFinancialHandler struct {
	statementService   *ownerServices.OwnerStatementService
	payoutService      *ownerServices.OwnerPayoutService
	integrationService *ownerServices.FinancialIntegrationService
}

// NewOwnerFinancialHandler creates a new owner financial handler
func NewOwnerFinancialHandler(
	statementService *ownerServices.OwnerStatementService,
	payoutService *ownerServices.OwnerPayoutService,
	integrationService *ownerServices.FinancialIntegrationService,
) *OwnerFinancialHandler {
	return &OwnerFinancialHandler{
		statementService:   statementService,
		payoutService:      payoutService,
		integrationService: integrationService,
	}
}

// ========== Statement Operations ==========

// generateStatementHTTPRequest is the HTTP-layer request struct that accepts
// flat period_start/period_end fields from the frontend and converts them
// to the service-layer GenerateStatementRequest with a nested Period object.
type generateStatementHTTPRequest struct {
	PeriodStart  string `json:"period_start"`
	PeriodEnd    string `json:"period_end"`
	StatementType string `json:"statement_type"`
	Currency     string `json:"currency"`
	// P9: include_empty=true (default) keeps active-lease properties with no rent recovered.
	// include_empty=false drops them. Can be set via JSON body or ?include_empty=false query param.
	IncludeEmpty *bool `json:"include_empty"`
}

// GenerateStatement generates a new owner statement
func (h *OwnerFinancialHandler) GenerateStatement(c *gin.Context) {
	ownerIDStr := c.Param("id")
	ownerID, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	var httpReq generateStatementHTTPRequest
	if err := c.ShouldBindJSON(&httpReq); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Parse period dates
	startDate, err := time.Parse(time.RFC3339, httpReq.PeriodStart)
	if err != nil {
		// Try date-only format as fallback
		startDate, err = time.Parse("2006-01-02", httpReq.PeriodStart)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid period_start date format", err)
			return
		}
	}

	endDate, err := time.Parse(time.RFC3339, httpReq.PeriodEnd)
	if err != nil {
		endDate, err = time.Parse("2006-01-02", httpReq.PeriodEnd)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid period_end date format", err)
			return
		}
	}

	// P9: resolve include_empty — body field takes precedence; query param is a fallback.
	// Default is true (include active-lease properties even with no recovered rent).
	includeEmpty := true
	if httpReq.IncludeEmpty != nil {
		includeEmpty = *httpReq.IncludeEmpty
	} else if qp := c.Query("include_empty"); qp == "false" {
		includeEmpty = false
	}

	// Build the service-layer request with structured Period
	req := ownerServices.GenerateStatementRequest{
		OwnerID:       ownerID,
		StatementType: ownerDomain.OwnerStatementType(httpReq.StatementType),
		Period: ownerDomain.StatementPeriod{
			StartDate: startDate,
			EndDate:   endDate,
			Month:     int(startDate.Month()),
			Year:      startDate.Year(),
		},
		Currency:     httpReq.Currency,
		IncludeEmpty: includeEmpty,
	}

	// Get tenant and user from context
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	req.TenantID = tenantID

	currentUserID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	req.GeneratedBy = currentUserID

	// GenerateStatement settles the statement (review by exception): ready to
	// send, or held for review with its reasons.
	statement, err := h.statementService.GenerateStatement(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, ownerServices.ErrStatementNotSettled) {
			// The statement exists as a draft; the agency reviews it by hand.
			presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, ownerServices.ErrStatementNotSettled.Error(),
				"The statement was saved as a draft but could not be checked for review", nil)
			return
		}
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate statement", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Statement generated successfully", statement.Statement)
}

// GetStatement retrieves a specific statement by ID
func (h *OwnerFinancialHandler) GetStatement(c *gin.Context) {
	ownerIDStr := c.Param("id")
	ownerID, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	statementIDStr := c.Param("statement_id")
	statementID, err := sharedDomain.ParseID(statementIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid statement ID", nil)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	statement, err := h.statementService.GetStatement(c.Request.Context(), statementID, tenantID)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get statement", err)
		return
	}

	// Verify ownership
	if statement.OwnerID != ownerID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Statement does not belong to the specified owner", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statement retrieved successfully", statement)
}

// ListStatements lists all statements for an owner
func (h *OwnerFinancialHandler) ListStatements(c *gin.Context) {
	ownerIDStr := c.Param("id")
	ownerID, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Parse query parameters for filtering
	filters := ownerDomain.StatementFilters{
		Page:          parseIntQuery(c, "page", 1),
		Limit:         parseIntQuery(c, "limit", 20),
		StatementType: c.Query("statement_type"),
		PaymentStatus: c.Query("payment_status"),
		SortBy:        c.Query("sort_by"),
		SortOrder:     c.Query("sort_order"),
	}

	// Parse date filters
	if startDateStr := c.Query("period_start"); startDateStr != "" {
		if startDate, err := time.Parse(time.RFC3339, startDateStr); err == nil {
			filters.PeriodStart = &startDate
		}
	}
	if endDateStr := c.Query("period_end"); endDateStr != "" {
		if endDate, err := time.Parse(time.RFC3339, endDateStr); err == nil {
			filters.PeriodEnd = &endDate
		}
	}

	// Parse amount filters
	if minAmountStr := c.Query("min_amount"); minAmountStr != "" {
		if minAmount, err := strconv.ParseFloat(minAmountStr, 64); err == nil {
			filters.MinAmount = &minAmount
		}
	}
	if maxAmountStr := c.Query("max_amount"); maxAmountStr != "" {
		if maxAmount, err := strconv.ParseFloat(maxAmountStr, 64); err == nil {
			filters.MaxAmount = &maxAmount
		}
	}

	result, err := h.statementService.GetOwnerStatements(c.Request.Context(), ownerID, tenantID, filters)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list statements", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statements retrieved successfully", gin.H{
		"statements":   result.Statements,
		"total":        result.Total,
		"page":         result.Page,
		"limit":        result.Limit,
		"total_pages":  result.TotalPages,
		"has_next":     result.HasNext,
		"has_previous": result.HasPrevious,
	})
}

// DeleteStatement deletes a specific statement by ID
func (h *OwnerFinancialHandler) DeleteStatement(c *gin.Context) {
	ownerIDStr := c.Param("id")
	ownerID, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	statementIDStr := c.Param("statement_id")
	statementID, err := sharedDomain.ParseID(statementIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid statement ID", nil)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	if err := h.statementService.DeleteStatement(c.Request.Context(), statementID, tenantID, ownerID); err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to delete statement", err)
		return
	}

	c.Status(http.StatusNoContent)
}

// DownloadStatementPDF serves the statement PDF.
// It tries to get a presigned URL for the existing document; if that fails,
// it regenerates the PDF synchronously before redirecting.
// Query parameter ?inline=true causes an inline Content-Disposition header to be
// set (suitable for iframe preview). The default is attachment (download).
//
// Route: GET /owners/:id/statements/:statement_id/pdf
func (h *OwnerFinancialHandler) DownloadStatementPDF(c *gin.Context) {
	ownerIDStr := c.Param("id")
	ownerID, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	statementIDStr := c.Param("statement_id")
	statementID, err := sharedDomain.ParseID(statementIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid statement ID", nil)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Verify the statement belongs to this owner before serving the PDF
	statement, err := h.statementService.GetStatement(c.Request.Context(), statementID, tenantID)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get statement", err)
		return
	}
	if statement.OwnerID != ownerID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Statement does not belong to the specified owner", nil)
		return
	}

	// Get a presigned URL (generates PDF on demand if the existing document is missing)
	presignedURL, err := h.statementService.GetStatementPDFURL(c.Request.Context(), statementID, tenantID)
	if presentation.SendDocumentRenderUnavailable(c, err) {
		return
	}
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get statement PDF", err)
		return
	}

	// Proxy the PDF from S3 through the API server to avoid CORS issues.
	// This works with any S3-compatible storage (AWS, Garage) regardless
	// of their CORS configuration.
	resp, err := http.Get(presignedURL)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadGateway, "Failed to fetch PDF from storage", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		presentation.SendErrorResponse(c, http.StatusBadGateway,
			fmt.Sprintf("Storage returned status %d", resp.StatusCode), nil)
		return
	}

	// Set Content-Disposition based on ?inline query param
	filename := fmt.Sprintf("statement-%s.pdf", statement.StatementNumber)
	if c.Query("inline") == "true" {
		c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	} else {
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	}
	c.Header("Content-Type", "application/pdf")
	if resp.ContentLength > 0 {
		c.Header("Content-Length", fmt.Sprintf("%d", resp.ContentLength))
	}

	c.Status(http.StatusOK)
	io.Copy(c.Writer, resp.Body)
}

// SendStatement sends a statement to the owner
func (h *OwnerFinancialHandler) SendStatement(c *gin.Context) {
	ownerIDStr := c.Param("id")
	ownerID, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	statementIDStr := c.Param("statement_id")
	statementID, err := sharedDomain.ParseID(statementIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid statement ID", nil)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	currentUserID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	req := ownerServices.StatementDeliveryRequest{
		TenantID:       tenantID,
		StatementID:    statementID,
		DeliveredBy:    currentUserID,
		DeliveryMethod: "email",
		Format:         "pdf",
	}

	// Verify ownership by getting the statement first
	statement, err := h.statementService.GetStatement(c.Request.Context(), statementID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Statement not found", nil)
		return
	}
	if statement.OwnerID != ownerID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Statement does not belong to the specified owner", nil)
		return
	}

	deliveryStatus, err := h.statementService.DeliverStatement(c.Request.Context(), req)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to send statement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statement sent successfully", gin.H{"delivery_status": deliveryStatus})
}

// ========== Financial Operations ==========

// RecordRentalIncome adds rental income to a statement
func (h *OwnerFinancialHandler) RecordRentalIncome(c *gin.Context) {
	ownerIDStr := c.Param("id")
	_, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	statementIDStr := c.Param("statement_id")
	statementID, err := sharedDomain.ParseID(statementIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid statement ID", nil)
		return
	}

	var req ownerServices.RecordRentalIncomeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	req.TenantContextID = tenantID

	currentUserID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	req.RecordedBy = currentUserID
	req.StatementID = statementID

	income, err := h.integrationService.RecordRentalIncome(c.Request.Context(), req)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to record rental income", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Rental income recorded successfully", income)
}

// RecordExpense adds an expense to a statement
func (h *OwnerFinancialHandler) RecordExpense(c *gin.Context) {
	ownerIDStr := c.Param("id")
	_, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	statementIDStr := c.Param("statement_id")
	statementID, err := sharedDomain.ParseID(statementIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid statement ID", nil)
		return
	}

	var req ownerServices.RecordExpenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	req.TenantID = tenantID

	currentUserID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	req.RecordedBy = currentUserID
	req.StatementID = statementID

	expense, err := h.integrationService.RecordExpense(c.Request.Context(), req)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to record expense", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Expense recorded successfully", expense)
}

// RecordAdjustment adds an adjustment to a statement
func (h *OwnerFinancialHandler) RecordAdjustment(c *gin.Context) {
	ownerIDStr := c.Param("id")
	_, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	statementIDStr := c.Param("statement_id")
	statementID, err := sharedDomain.ParseID(statementIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid statement ID", nil)
		return
	}

	var req ownerServices.RecordAdjustmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	req.TenantID = tenantID

	currentUserID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	req.RecordedBy = currentUserID
	req.StatementID = statementID

	adjustment, err := h.integrationService.RecordAdjustment(c.Request.Context(), req)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to record adjustment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Adjustment recorded successfully", adjustment)
}

// ApproveExpense approves an expense
func (h *OwnerFinancialHandler) ApproveExpense(c *gin.Context) {
	expenseIDStr := c.Param("expense_id")
	expenseID, err := sharedDomain.ParseID(expenseIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid expense ID", nil)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	currentUserID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	err = h.integrationService.ApproveExpense(c.Request.Context(), expenseID, tenantID, currentUserID)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to approve expense", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Expense approved successfully", nil)
}

// ApproveAdjustment approves an adjustment
func (h *OwnerFinancialHandler) ApproveAdjustment(c *gin.Context) {
	adjustmentIDStr := c.Param("adjustment_id")
	adjustmentID, err := sharedDomain.ParseID(adjustmentIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid adjustment ID", nil)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	currentUserID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	err = h.integrationService.ApproveAdjustment(c.Request.Context(), adjustmentID, tenantID, currentUserID)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to approve adjustment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Adjustment approved successfully", nil)
}

// ========== Payment Operations ==========

// ProcessPaymentWave processes a payment wave
// ProcessPaymentWave — DEPRECATED (F2b-A mechanism-B deprecation). This
// ledger-less statement-wave write only marked owner_statements paid and
// advanced the payment schedule; it never posted an owner_period_payout
// ledger leg or created a financial.disbursement row, unlike the live
// disbursement-based owner-payout flow (POST /api/v1/disbursements → ... →
// mark_deposited). Kept registered (not deleted) so clients get a
// discoverable 410 rather than a 404 — see
// internal/shared/presentation/deprecation.go's RFC 8594 header convention,
// reused here via SetDeprecationHeaders. The underlying service method
// (OwnerPayoutService.ProcessPaymentWave) also refuses unconditionally as a
// second layer of defense. GET /api/v1/owners/payment-waves/schedule is
// unaffected by this deprecation.
func (h *OwnerFinancialHandler) ProcessPaymentWave(c *gin.Context) {
	info := presentation.DeprecationInfo{
		Successor: "/api/v1/disbursements",
		Message:   "POST /api/v1/owners/payment-waves/process has been removed. Create and transition per-owner disbursements via POST /api/v1/disbursements instead (see the mark_deposited action).",
	}
	presentation.SetDeprecationHeaders(c, info)
	presentation.SendErrorResponseWithCode(c, http.StatusGone, "PAYMENT_WAVE_PROCESS_DEPRECATED", info.Message, nil)
}

// GetPaymentWaveSchedule retrieves the payment wave schedule
func (h *OwnerFinancialHandler) GetPaymentWaveSchedule(c *gin.Context) {
	monthStr := c.Query("month")
	yearStr := c.Query("year")

	if monthStr == "" || yearStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Month and year are required", nil)
		return
	}

	month, err := strconv.Atoi(monthStr)
	if err != nil || month < 1 || month > 12 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid month", nil)
		return
	}

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid year", nil)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	schedule, err := h.payoutService.GetPaymentWaveSchedule(c.Request.Context(), month, year, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get payment wave schedule", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment wave schedule retrieved successfully", schedule)
}

// CreateTransferOrders creates transfer orders for a payment batch
func (h *OwnerFinancialHandler) CreateTransferOrders(c *gin.Context) {
	var req ownerServices.CreateTransferOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	req.TenantID = tenantID

	currentUserID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	req.CreatedBy = currentUserID

	response, err := h.payoutService.CreateTransferOrders(c.Request.Context(), req)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create transfer orders", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Transfer orders created successfully", response)
}

// GetOwnerPaymentSchedule retrieves payment schedule for an owner
func (h *OwnerFinancialHandler) GetOwnerPaymentSchedule(c *gin.Context) {
	ownerIDStr := c.Param("id")
	ownerID, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	schedule, err := h.payoutService.GetOwnerPaymentSchedule(c.Request.Context(), tenantID, ownerID)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get payment schedule", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment schedule retrieved successfully", schedule)
}

// UpdateOwnerPaymentSchedule updates payment schedule for an owner
func (h *OwnerFinancialHandler) UpdateOwnerPaymentSchedule(c *gin.Context) {
	ownerIDStr := c.Param("id")
	ownerID, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	schedule, err := h.payoutService.UpdateOwnerPaymentSchedule(c.Request.Context(), ownerID, tenantID, updates)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update payment schedule", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment schedule updated successfully", schedule)
}

// ========== Reporting Operations ==========

// GetOwnerBalance retrieves the current balance for an owner
func (h *OwnerFinancialHandler) GetOwnerBalance(c *gin.Context) {
	ownerIDStr := c.Param("id")
	ownerID, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}

	balance, err := h.integrationService.GetOwnerBalance(c.Request.Context(), tenantID, ownerID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get owner balance", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner balance retrieved successfully", balance)
}

// GetOwnerFinancialSummary retrieves comprehensive financial summary
func (h *OwnerFinancialHandler) GetOwnerFinancialSummary(c *gin.Context) {
	ownerIDStr := c.Param("id")
	ownerID, err := sharedDomain.ParseID(ownerIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}

	// Parse period parameters - default to current month if not provided
	now := time.Now()
	periodStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	periodEnd := periodStart.AddDate(0, 1, -1)

	if startStr := c.Query("period_start"); startStr != "" {
		if parsed, err := time.Parse(time.RFC3339, startStr); err == nil {
			periodStart = parsed
		}
	}
	if endStr := c.Query("period_end"); endStr != "" {
		if parsed, err := time.Parse(time.RFC3339, endStr); err == nil {
			periodEnd = parsed
		}
	}

	summary, err := h.integrationService.GetOwnerFinancialSummary(c.Request.Context(), ownerID, tenantID, periodStart, periodEnd)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get financial summary", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Financial summary retrieved successfully", summary)
}

// GetFinancialDashboard returns aggregate financial metrics across all owners
// for the tenant. Used by the Payment Center dashboard.
//
// Route: GET /owners/financial-dashboard?month=3&year=2026
func (h *OwnerFinancialHandler) GetFinancialDashboard(c *gin.Context) {
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	now := time.Now()
	month := int(now.Month())
	year := now.Year()

	if m := c.Query("month"); m != "" {
		if parsed, err := strconv.Atoi(m); err == nil && parsed >= 1 && parsed <= 12 {
			month = parsed
		}
	}
	if y := c.Query("year"); y != "" {
		if parsed, err := strconv.Atoi(y); err == nil && parsed >= 2000 {
			year = parsed
		}
	}

	period := ownerDomain.StatementPeriod{
		Month: month,
		Year:  year,
	}

	statements, err := h.statementService.GetStatementsByPeriod(c.Request.Context(), tenantID, period)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get statements", err)
		return
	}

	type moneyDTO struct {
		Amount   int64  `json:"amount"`
		Currency string `json:"currency"`
	}
	type trendDTO struct {
		Value      float64 `json:"value"`
		Direction  string  `json:"direction"`
		Percentage float64 `json:"percentage"`
	}
	type ownerBreakdown struct {
		OwnerID    string   `json:"owner_id"`
		OwnerName  string   `json:"owner_name"`
		OwnerSalutation string `json:"owner_salutation,omitempty"`
		Rent       moneyDTO `json:"rent_collected"`
		Commission moneyDTO `json:"commission"`
		Expenses   moneyDTO `json:"expenses"`
		Net        moneyDTO `json:"net_amount"`
		Status     string   `json:"status"`
	}
	type statementSummary struct {
		ID              string   `json:"id"`
		OwnerName       string   `json:"owner_name"`
		OwnerSalutation string   `json:"owner_salutation,omitempty"`
		StatementNumber string   `json:"statement_number"`
		Status          string   `json:"status"`
		AmountDue       moneyDTO `json:"amount_due"`
		IssuedDate      string   `json:"issued_date"`
		DueDate         string   `json:"due_date"`
		PaidDate        *string  `json:"paid_date"`
	}

	// Aggregate across all statements
	var totalRent, totalExpenses, totalCommissions, totalNet int64
	var scheduledCount, completedCount, pendingCount int
	var overdueTotal int64
	var totalDaysToCollect int64
	var paidWithDatesCount int
	currency := "XOF"

	breakdowns := make([]ownerBreakdown, 0, len(statements))
	recentStatements := make([]statementSummary, 0)
	recentPayments := make([]statementSummary, 0)
	upcomingSchedule := make([]statementSummary, 0)

	for _, stmt := range statements {
		totalRent += stmt.GrossRentalIncome.Amount
		totalExpenses += stmt.TotalExpenses.Amount
		totalCommissions += stmt.AgencyCommission.Amount
		totalNet += stmt.NetAmount.Amount
		if stmt.GrossRentalIncome.Currency != "" {
			currency = stmt.GrossRentalIncome.Currency
		}

		switch stmt.Status {
		case ownerDomain.StatementStatusPaid:
			completedCount++
		case ownerDomain.StatementStatusDraft, ownerDomain.StatementStatusIssued,
			ownerDomain.OwnerStatementStatusPendingReview, ownerDomain.OwnerStatementStatusReopened,
			ownerDomain.OwnerStatementStatusFinalized,
			ownerDomain.StatementStatusSent, ownerDomain.StatementStatusViewed:
			pendingCount++
		}
		scheduledCount++

		// Build per-owner breakdown
		breakdowns = append(breakdowns, ownerBreakdown{
			OwnerID:    stmt.OwnerID.String(),
			OwnerName:  stmt.OwnerName,
			OwnerSalutation: stmt.OwnerSalutation,
			Rent:       moneyDTO{Amount: stmt.GrossRentalIncome.Amount, Currency: currency},
			Commission: moneyDTO{Amount: stmt.AgencyCommission.Amount, Currency: currency},
			Expenses:   moneyDTO{Amount: stmt.TotalExpenses.Amount, Currency: currency},
			Net:        moneyDTO{Amount: stmt.NetAmount.Amount, Currency: currency},
			Status:     string(stmt.Status),
		})

		// Build statement summary for the various lists
		summary := statementSummary{
			ID:              stmt.ID.String(),
			OwnerName:       stmt.OwnerName,
			OwnerSalutation: stmt.OwnerSalutation,
			StatementNumber: stmt.StatementNumber,
			Status:          string(stmt.Status),
			AmountDue:       moneyDTO{Amount: stmt.AmountDue.Amount, Currency: currency},
			IssuedDate:      stmt.IssuedDate.Format("2006-01-02"),
			DueDate:         stmt.DueDate.Format("2006-01-02"),
		}

		// Recent statements: all non-draft statements (most recent first, limit 5)
		if stmt.Status != ownerDomain.StatementStatusDraft {
			if len(recentStatements) < 5 {
				recentStatements = append(recentStatements, summary)
			}
		}

		// Recent payments: paid statements
		if stmt.Status == ownerDomain.StatementStatusPaid && stmt.PaidDate != nil {
			paidStr := stmt.PaidDate.Format("2006-01-02")
			summary.PaidDate = &paidStr
			if len(recentPayments) < 5 {
				recentPayments = append(recentPayments, summary)
			}
			// Calculate days to collect (issued → paid)
			days := int64(stmt.PaidDate.Sub(stmt.IssuedDate).Hours() / 24)
			if days >= 0 {
				totalDaysToCollect += days
				paidWithDatesCount++
			}
		}

		// Overdue: issued/sent but past due date and not yet paid
		if stmt.Status != ownerDomain.StatementStatusPaid &&
			stmt.Status != ownerDomain.StatementStatusDraft &&
			stmt.DueDate.Before(now) {
			overdueTotal += stmt.AmountDue.Amount
		}

		// Upcoming schedule: pending statements with future due dates
		if stmt.Status != ownerDomain.StatementStatusPaid &&
			stmt.Status != ownerDomain.StatementStatusDraft &&
			!stmt.DueDate.Before(now) {
			if len(upcomingSchedule) < 5 {
				upcomingSchedule = append(upcomingSchedule, summary)
			}
		}
	}

	// Calculate collection rate and average days
	var collectionRate float64
	if scheduledCount > 0 {
		collectionRate = float64(completedCount) / float64(scheduledCount) * 100
	}
	var avgDaysToCollect int64
	if paidWithDatesCount > 0 {
		avgDaysToCollect = totalDaysToCollect / int64(paidWithDatesCount)
	}

	zeroTrend := trendDTO{Value: 0, Direction: "flat", Percentage: 0}

	dashboard := map[string]interface{}{
		"period":              map[string]int{"month": month, "year": year},
		"totalRentCollected":  moneyDTO{Amount: totalRent, Currency: currency},
		"totalCommissions":    moneyDTO{Amount: totalCommissions, Currency: currency},
		"totalExpenses":       moneyDTO{Amount: totalExpenses, Currency: currency},
		"netRevenue":          moneyDTO{Amount: totalNet, Currency: currency},
		"collectionRate":      collectionRate,
		"averageDaysToCollect": avgDaysToCollect,
		"overdueAmount":       moneyDTO{Amount: overdueTotal, Currency: currency},
		"scheduledPayments":   scheduledCount,
		"completedPayments":   completedCount,
		"pendingPayments":     pendingCount,
		"totalPayoutAmount":   moneyDTO{Amount: totalNet, Currency: currency},
		"trends": map[string]trendDTO{
			"rentCollectionTrend": zeroTrend,
			"commissionTrend":     zeroTrend,
			"expenseTrend":        zeroTrend,
			"netRevenueTrend":     zeroTrend,
		},
		"recentPayments":      recentPayments,
		"recentStatements":    recentStatements,
		"upcomingSchedule":    upcomingSchedule,
		"ownersCount":         len(uniqueOwners(statements)),
		"statementBreakdown":  breakdowns,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Financial dashboard data retrieved", dashboard)
}

// uniqueOwners counts distinct owner IDs from a list of statements.
func uniqueOwners(statements []ownerDomain.OwnerStatement) []sharedDomain.ID {
	seen := make(map[string]bool)
	var owners []sharedDomain.ID
	for _, s := range statements {
		key := s.OwnerID.String()
		if !seen[key] {
			seen[key] = true
			owners = append(owners, s.OwnerID)
		}
	}
	return owners
}

// GetPendingStatements retrieves all pending statements for the tenant
func (h *OwnerFinancialHandler) GetPendingStatements(c *gin.Context) {
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	statements, err := h.statementService.GetPendingStatements(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get pending statements", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Pending statements retrieved successfully", gin.H{
		"statements": statements,
		"count":      len(statements),
	})
}

// ========== Helper Functions ==========

// parseIntQuery safely parses an integer query parameter with a default value
func parseIntQuery(c *gin.Context, key string, defaultValue int) int {
	if value := c.Query(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// parsePageSize reads the page size from query params, preferring "page_size" over legacy "limit"
func parsePageSize(c *gin.Context, defaultValue int) int {
	if v := c.Query("page_size"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			if n > 100 {
				return 100
			}
			return n
		}
	}
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			if n > 100 {
				return 100
			}
			return n
		}
	}
	return defaultValue
}

// getIDFromContext safely extracts and parses an ID from Gin context
// JWT middleware stores IDs as strings, so we need to parse them
func getIDFromContext(c *gin.Context, key string) (sharedDomain.ID, error) {
	value, exists := c.Get(key)
	if !exists {
		return sharedDomain.ID{}, fmt.Errorf("%s not found in context", key)
	}

	// Try to parse as string first (from JWT claims)
	if strValue, ok := value.(string); ok {
		return sharedDomain.ParseID(strValue)
	}

	// If it's already an ID, return it
	if idValue, ok := value.(sharedDomain.ID); ok {
		return idValue, nil
	}

	return sharedDomain.ID{}, fmt.Errorf("invalid %s format in context", key)
}

// getTenantAndUserIDs is a convenience function to get both tenant and user IDs
func getTenantAndUserIDs(c *gin.Context) (tenantID, userID sharedDomain.ID, err error) {
	tenantID, err = getIDFromContext(c, "tenant_id")
	if err != nil {
		return sharedDomain.ID{}, sharedDomain.ID{}, err
	}

	userID, err = getIDFromContext(c, "user_id")
	if err != nil {
		return sharedDomain.ID{}, sharedDomain.ID{}, err
	}

	return tenantID, userID, nil
}
