package handlers

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// GetMyPayments retrieves payment statuses for the authenticated owner
// GET /api/v1/owners/me/payments
func (h *OwnerPortalHandler) GetMyPayments(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	// Parse pagination and filter parameters
	filters := ownerDomain.PaymentStatusFilters{
		Page:      parseIntQuery(c, "page", 1),
		Limit:     parseIntQuery(c, "limit", 20),
		SortBy:    c.DefaultQuery("sort_by", "month_year"),
		SortOrder: c.DefaultQuery("sort_order", "desc"),
	}

	// Optional filters
	if propertyIDStr := c.Query("property_id"); propertyIDStr != "" {
		propertyID, err := sharedDomain.ParseID(propertyIDStr)
		if err == nil {
			filters.PropertyID = &propertyID
		}
	}

	if paymentStatus := c.Query("payment_status"); paymentStatus != "" {
		filters.PaymentStatus = ownerDomain.PaymentStatus(paymentStatus)
	}

	// Get payment statuses
	request := ownerServices.GetPaymentStatusesRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters:  filters,
	}

	result, err := h.portalService.GetPaymentStatuses(c.Request.Context(), request)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get payment statuses", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment statuses retrieved successfully", gin.H{
		"data": result.PaymentStatuses,
		"pagination": gin.H{
			"page":       result.Page,
			"limit":      result.Limit,
			"total":      result.Total,
			"totalPages": result.TotalPages,
			"hasNext":    result.HasNext,
			"hasPrev":    result.HasPrevious,
		},
	})
}

// GetMyOverduePayments retrieves overdue payment statuses for the authenticated owner
// GET /api/v1/owners/me/payments/overdue
func (h *OwnerPortalHandler) GetMyOverduePayments(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	payments, err := h.portalService.GetOverduePayments(c.Request.Context(), ownerID, tenantID)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get overdue payments", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Overdue payments retrieved successfully", gin.H{
		"payments": payments,
		"count":    len(payments),
	})
}

// GetMyFinancialBalance retrieves the current financial balance for the authenticated owner
// @Summary Get financial balance
// @Description Get current financial position including balance, pending credits/debits
// @Tags Owner Portal - Financial
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Financial balance retrieved successfully"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/owners/me/financial/balance [get]
func (h *OwnerPortalHandler) GetMyFinancialBalance(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	result, err := h.portalService.GetOwnerFinancialBalance(c.Request.Context(), ownerID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve financial balance", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Financial balance retrieved successfully", result)
}

// GetMyFinancialSummary retrieves financial summary for a specified period
// @Summary Get financial summary
// @Description Get income and expense summary for a time period
// @Tags Owner Portal - Financial
// @Accept json
// @Produce json
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param period query string false "Period type: month, quarter, year"
// @Success 200 {object} map[string]interface{} "Financial summary retrieved successfully"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/owners/me/financial/summary [get]
func (h *OwnerPortalHandler) GetMyFinancialSummary(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	// Parse date filters
	var filters ownerDomain.FinancialSummaryFilters

	if startDateStr := c.Query("start_date"); startDateStr != "" {
		startDate, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid start_date format - use YYYY-MM-DD format", nil)
			return
		}
		filters.StartDate = startDate
	} else {
		// Default to current month start
		now := time.Now()
		filters.StartDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	}

	if endDateStr := c.Query("end_date"); endDateStr != "" {
		endDate, err := time.Parse("2006-01-02", endDateStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid end_date format - use YYYY-MM-DD format", nil)
			return
		}
		filters.EndDate = endDate
	} else {
		// Default to today
		filters.EndDate = time.Now()
	}

	filters.Period = c.DefaultQuery("period", "month")

	request := ownerServices.GetOwnerFinancialSummaryRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters:  filters,
	}

	result, err := h.portalService.GetOwnerFinancialSummary(c.Request.Context(), request)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve financial summary", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Financial summary retrieved successfully", result)
}

// GetMyStatements retrieves paginated statements for the authenticated owner
// @Summary Get owner statements
// @Description Get paginated list of statements with optional filters
// @Tags Owner Portal - Financial
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Param year query int false "Filter by year"
// @Param month query int false "Filter by month (1-12)"
// @Param status query string false "Filter by status: draft, finalized, sent, paid"
// @Success 200 {object} map[string]interface{} "Statements retrieved successfully"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/owners/me/financial/statements [get]
func (h *OwnerPortalHandler) GetMyStatements(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	filters := ownerDomain.PortalStatementFilters{
		Page:   parseIntQuery(c, "page", 1),
		Limit:  parseIntQuery(c, "limit", 20),
		Year:   parseIntQuery(c, "year", 0),
		Month:  parseIntQuery(c, "month", 0),
		Status: c.DefaultQuery("status", ""),
	}

	request := ownerServices.GetOwnerStatementsRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters:  filters,
	}

	result, err := h.portalService.GetOwnerStatements(c.Request.Context(), request)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve statements", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Statements retrieved successfully",
		result.Statements, result.Total, result.Page, result.Limit)
}

// GetMyAnnualStatement returns the Annual Owner Account Statement for the authenticated owner.
// The `year` query parameter selects the reporting year; it defaults to the current year.
//
// @Summary     Get annual owner account statement
// @Description Returns a full month-by-month report of rent collections, expenses, and net
//
//	balance for all properties owned by the authenticated owner in the given year.
//
// @Tags        Owner Portal - Reports
// @Accept      json
// @Produce     json
// @Param       year query int false "Reporting year (defaults to current year)"
// @Success     200 {object} map[string]interface{} "Annual statement retrieved successfully"
// @Failure     400 {object} map[string]interface{} "Invalid year parameter"
// @Failure     401 {object} map[string]interface{} "Unauthorized"
// @Failure     500 {object} map[string]interface{} "Internal server error"
// @Router      /api/v1/owners/me/reports/annual-statement [get]
func (h *OwnerPortalHandler) GetMyAnnualStatement(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	// Parse year query param, defaulting to the current calendar year.
	year := parseIntQuery(c, "year", time.Now().Year())
	if year < 2000 || year > 2100 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid year: must be between 2000 and 2100", nil)
		return
	}

	statement, err := h.portalService.GetAnnualStatement(c.Request.Context(), ownerID, tenantID, year)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get annual statement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Annual statement retrieved successfully", statement)
}

// GetMyStatementList returns the authenticated owner's persisted statements with rich
// filtering (period range, payment_status, sort). Drafts are hidden by default — owners
// only see statements that have advanced past the internal draft stage.
//
// GET /api/v1/owners/me/statements
func (h *OwnerPortalHandler) GetMyStatementList(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "OWNER_NOT_FOUND", "Owner not found in context", nil)
		return
	}

	if h.statementService == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "Statement service not wired", nil)
		return
	}

	limit := parseIntQuery(c, "limit", 20)
	if limit > 100 {
		limit = 100
	}

	filters := ownerDomain.StatementFilters{
		Page:          parseIntQuery(c, "page", 1),
		Limit:         limit,
		PaymentStatus: c.Query("payment_status"),
		SortBy:        c.DefaultQuery("sort_by", "period_start_date"),
		SortOrder:     c.DefaultQuery("sort_order", "desc"),
	}

	// Parse ISO date range filters. Silently ignore malformed values (matching
	// the ListStatements agency endpoint behaviour).
	if s := c.Query("period_start"); s != "" {
		if t, parseErr := time.Parse("2006-01-02", s); parseErr == nil {
			filters.PeriodStart = &t
		}
	}
	if s := c.Query("period_end"); s != "" {
		if t, parseErr := time.Parse("2006-01-02", s); parseErr == nil {
			filters.PeriodEnd = &t
		}
	}

	// Hide draft (and superseded) statements unless the caller explicitly requests them.
	// Drafts are internal containers; owner-facing UI should only show issued+.
	if filters.PaymentStatus == "" {
		filters.ExcludePaymentStatuses = []string{"draft", "superseded"}
	}

	result, err := h.statementService.GetOwnerStatements(c.Request.Context(), ownerID, tenantID, filters)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list statements", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statements retrieved successfully", gin.H{
		"statements": result.Statements,
		"total":      result.Total,
		"page":       result.Page,
		"limit":      result.Limit,
	})
}

// GetMyStatementPreview runs the canonical aggregator on demand for the requested
// calendar month and returns a read-only snapshot. No DB write is performed.
// When no data exists for the period the response still has shape (zero totals, empty arrays).
//
// GET /api/v1/owners/me/statements/preview?period=YYYY-MM
func (h *OwnerPortalHandler) GetMyStatementPreview(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "OWNER_NOT_FOUND", "Owner not found in context", nil)
		return
	}

	periodStr := c.Query("period")
	if periodStr == "" {
		// Default to current calendar month.
		now := time.Now().UTC()
		periodStr = now.Format("2006-01")
	}

	preview, err := h.portalService.GetMyStatementPreview(c.Request.Context(), tenantID, ownerID, periodStr)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate statement preview", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statement preview generated successfully", preview)
}

// GetMyStatementPDF proxies the canonical statement PDF for the authenticated owner.
// Self-attributing analogue of OwnerFinancialHandler.DownloadStatementPDF — the owner
// portal has no owner_id URL segment, so identity comes from the JWT.
//
// GET /api/v1/owners/me/statements/:statement_id/pdf?inline=true|false
func (h *OwnerPortalHandler) GetMyStatementPDF(c *gin.Context) {
	if h.statementService == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Statement service not configured", nil)
		return
	}

	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "OWNER_NOT_FOUND", "Owner not found in context", nil)
		return
	}

	statementID, err := sharedDomain.ParseID(c.Param("statement_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid statement ID", nil)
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
	if statement.OwnerID != ownerID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Statement does not belong to the authenticated owner", nil)
		return
	}

	presignedURL, err := h.statementService.GetStatementPDFURL(c.Request.Context(), statementID, tenantID)
	if presentation.SendDocumentRenderUnavailable(c, err) {
		return
	}
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get statement PDF", err)
		return
	}

	resp, err := http.Get(presignedURL)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadGateway, "Failed to fetch PDF from storage", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		presentation.SendErrorResponse(c, http.StatusBadGateway, fmt.Sprintf("Storage returned status %d", resp.StatusCode), nil)
		return
	}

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
