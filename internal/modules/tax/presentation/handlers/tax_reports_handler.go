package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tax/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// TaxReportsHandler provides HTTP handlers for tax reports and statements
type TaxReportsHandler struct {
	reportsService   *services.TaxReportsService
	statementService *services.TaxStatementService
}

// NewTaxReportsHandler creates a new TaxReportsHandler
func NewTaxReportsHandler(
	reportsService *services.TaxReportsService,
	statementService *services.TaxStatementService,
) *TaxReportsHandler {
	return &TaxReportsHandler{
		reportsService:   reportsService,
		statementService: statementService,
	}
}

// ============================================================================
// Report Handlers
// ============================================================================

// @Summary Get Collection Summary Report
// @Description Get collection statistics for a given tax year
// @Tags Tax Reports
// @Accept json
// @Produce json
// @Param year query int true "Tax year"
// @Success 200 {object} services.CollectionSummaryReport
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/reports/collection-summary [get]
func (h *TaxReportsHandler) GetCollectionSummary(c *gin.Context) {
	year, err := h.parseYearParam(c)
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid year parameter", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	report, err := h.reportsService.GetCollectionSummary(c.Request.Context(), year, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to generate collection summary", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Collection summary generated successfully", report)
}

// @Summary Get Delinquency Report
// @Description Get list of overdue accounts with amounts
// @Tags Tax Reports
// @Accept json
// @Produce json
// @Param year query int true "Tax year"
// @Success 200 {object} services.DelinquencyReport
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/reports/delinquency [get]
func (h *TaxReportsHandler) GetDelinquencyReport(c *gin.Context) {
	year, err := h.parseYearParam(c)
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid year parameter", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	report, err := h.reportsService.GetDelinquencyReport(c.Request.Context(), year, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to generate delinquency report", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Delinquency report generated successfully", report)
}

// @Summary Get Payment Trends Report
// @Description Get monthly and quarterly payment totals
// @Tags Tax Reports
// @Accept json
// @Produce json
// @Param year query int true "Tax year"
// @Success 200 {object} services.PaymentTrendsReport
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/reports/payment-trends [get]
func (h *TaxReportsHandler) GetPaymentTrends(c *gin.Context) {
	year, err := h.parseYearParam(c)
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid year parameter", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	report, err := h.reportsService.GetPaymentTrends(c.Request.Context(), year, tenantID)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to generate payment trends", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Payment trends generated successfully", report)
}

// @Summary Get Owner Status Report
// @Description Get aggregated owner-level payment status
// @Tags Tax Reports
// @Accept json
// @Produce json
// @Param year query int true "Tax year"
// @Param limit query int false "Limit" default(50)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} services.OwnerStatusReport
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/reports/owner-status [get]
func (h *TaxReportsHandler) GetOwnerStatusReport(c *gin.Context) {
	year, err := h.parseYearParam(c)
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid year parameter", err)
		return
	}

	_, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	limit, offset := h.getPaginationParams(c)

	report, err := h.reportsService.GetOwnerStatusReport(c.Request.Context(), year, tenantID, limit, offset)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to generate owner status report", err)
		return
	}

	presentation.HandleSuccess(c, http.StatusOK, "Owner status report generated successfully", report)
}

// ============================================================================
// Statement Handlers
// ============================================================================

// GenerateOwnerStatementRequest represents the request body for generating owner statement
type GenerateOwnerStatementRequest struct {
	OwnerID   string `json:"owner_id" binding:"required"`
	OwnerCode string `json:"owner_code" binding:"required"`
	Year      int    `json:"year" binding:"required"`
	Language  string `json:"language"` // 'en' or 'fr', defaults to 'en'
}

// @Summary Generate Owner Tax Statement
// @Description Generate a tax statement PDF for a specific owner
// @Tags Tax Statements
// @Accept json
// @Produce json
// @Param request body GenerateOwnerStatementRequest true "Statement Request"
// @Success 201 {object} services.GenerateOwnerStatementResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/statements/owner [post]
func (h *TaxReportsHandler) GenerateOwnerStatement(c *gin.Context) {
	// Check if statement service is configured
	if h.statementService == nil {
		presentation.HandleError(c, http.StatusServiceUnavailable,
			"PDF statement generation is not configured. Contact your administrator to enable the Documents module.",
			fmt.Errorf("statement service not initialized"))
		return
	}

	var req GenerateOwnerStatementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.HandleValidationError(c, err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	ownerID, err := sharedDomain.ParseID(req.OwnerID)
	if err != nil {
		presentation.HandleError(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	// Default language to English
	language := req.Language
	if language == "" {
		language = "en"
	}

	statementReq := services.GenerateOwnerStatementRequest{
		TenantID:    tenantID,
		OwnerID:     ownerID,
		OwnerCode:   req.OwnerCode,
		Year:        req.Year,
		Language:    language,
		GeneratedBy: userID,
	}

	result, err := h.statementService.GenerateOwnerStatement(c.Request.Context(), statementReq)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to generate owner statement", err)
		return
	}

	if result.Status == "rendering" {
		presentation.HandleSuccess(c, http.StatusAccepted, "The PDF is being prepared", result)
		return
	}
	presentation.HandleSuccess(c, http.StatusCreated, "Owner statement generated successfully", result)
}

// GenerateYearlySummaryRequest represents the request body for generating yearly summary
type GenerateYearlySummaryRequest struct {
	Year     int    `json:"year" binding:"required"`
	Language string `json:"language"` // 'en' or 'fr', defaults to 'en'
}

// @Summary Generate Yearly Tax Summary
// @Description Generate a yearly tax summary report PDF
// @Tags Tax Statements
// @Accept json
// @Produce json
// @Param request body GenerateYearlySummaryRequest true "Summary Request"
// @Success 201 {object} services.GenerateYearlySummaryResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/tax/statements/yearly-summary [post]
func (h *TaxReportsHandler) GenerateYearlySummary(c *gin.Context) {
	// Check if statement service is configured
	if h.statementService == nil {
		presentation.HandleError(c, http.StatusServiceUnavailable,
			"PDF statement generation is not configured. Contact your administrator to enable the Documents module.",
			fmt.Errorf("statement service not initialized"))
		return
	}

	var req GenerateYearlySummaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.HandleValidationError(c, err)
		return
	}

	userID, tenantID, err := h.extractUserAndTenant(c)
	if err != nil {
		presentation.HandleError(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	// Default language to English
	language := req.Language
	if language == "" {
		language = "en"
	}

	summaryReq := services.GenerateYearlySummaryRequest{
		TenantID:    tenantID,
		Year:        req.Year,
		Language:    language,
		GeneratedBy: userID,
	}

	result, err := h.statementService.GenerateYearlySummary(c.Request.Context(), summaryReq)
	if err != nil {
		presentation.HandleError(c, http.StatusInternalServerError, "Failed to generate yearly summary", err)
		return
	}

	if result.Status == "rendering" {
		presentation.HandleSuccess(c, http.StatusAccepted, "The PDF is being prepared", result)
		return
	}
	presentation.HandleSuccess(c, http.StatusCreated, "Yearly summary generated successfully", result)
}

// ============================================================================
// Helper Methods
// ============================================================================

// extractUserAndTenant extracts user and tenant IDs from the request context
func (h *TaxReportsHandler) extractUserAndTenant(c *gin.Context) (sharedDomain.ID, sharedDomain.ID, error) {
	userID, exists := c.Get("user_id")
	if !exists {
		return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("user not authenticated")
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("tenant ID required for multi-tenant operation")
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("invalid user ID")
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		return sharedDomain.ID{}, sharedDomain.ID{}, fmt.Errorf("invalid tenant ID")
	}

	return userIDParsed, tenantIDParsed, nil
}


// parseYearParam parses the year query parameter
func (h *TaxReportsHandler) parseYearParam(c *gin.Context) (int, error) {
	yearStr := c.Query("year")
	if yearStr == "" {
		// Default to current year
		return time.Now().Year(), nil
	}

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		return 0, fmt.Errorf("invalid year format")
	}

	if year < 2000 || year > 2100 {
		return 0, fmt.Errorf("year must be between 2000 and 2100")
	}

	return year, nil
}

// getPaginationParams extracts pagination parameters from query string
func (h *TaxReportsHandler) getPaginationParams(c *gin.Context) (int, int) {
	limit := 50
	offset := 0

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 500 {
			limit = l
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	return limit, offset
}
