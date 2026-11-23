package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

type RevenueHandler struct {
	revenueService *services.RevenueService
	validator      *validator.Validate
}

func NewRevenueHandler(revenueService *services.RevenueService) *RevenueHandler {
	return &RevenueHandler{
		revenueService: revenueService,
		validator:      validator.New(),
	}
}

// CreateRevenue creates a new revenue record
// @Summary Create a new revenue record
// @Description Create a new revenue record in the system
// @Tags Revenue
// @Accept json
// @Produce json
// @Param revenue body dto.CreateRevenueRequest true "Revenue data"
// @Success 201 {object} presentation.SuccessResponse{data=dto.RevenueResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /revenue [post]
func (h *RevenueHandler) CreateRevenue(c *gin.Context) {
	var req dto.CreateRevenueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	// Validate request
	if err := h.validator.Struct(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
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

	// Convert request to service request
	serviceReq := services.CreateRevenueRequest{
		RevenueType: req.RevenueType,
		Source:      req.Source,
		Amount:      sharedDomain.Money{Amount: req.Amount, Currency: req.Currency},
		Period:      req.Period,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		Description: req.Description,
		Category:    req.Category,
		Tags:        req.Tags,
		Metadata:    req.Metadata,
	}

	// Convert property and transaction IDs
	if req.PropertyID != nil {
		propertyID, err := sharedDomain.ParseID(*req.PropertyID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
			return
		}
		serviceReq.PropertyID = &propertyID
	}
	if req.TransactionID != nil {
		transactionID, err := sharedDomain.ParseID(*req.TransactionID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid transaction ID", err)
			return
		}
		serviceReq.TransactionID = &transactionID
	}

	// Parse tenant and user IDs
	tenantIDParsed, tenantParseErr := parseContextID(tenantID, "tenant_id")
	if tenantParseErr != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", tenantParseErr)
		return
	}
	userIDParsed, userParseErr := parseContextID(userID, "user_id")
	if userParseErr != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", userParseErr)
		return
	}

	// Create revenue
	revenue, err := h.revenueService.CreateRevenue(
		c.Request.Context(),
		serviceReq,
		tenantIDParsed,
		userIDParsed,
	)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create revenue record", err)
		return
	}

	response := dto.ToRevenueResponse(revenue)
	presentation.SendSuccessResponse(c, http.StatusCreated, "Revenue record created successfully", response)
}

// GetRevenueStats retrieves comprehensive revenue statistics
// @Summary Get revenue statistics
// @Description Get comprehensive revenue statistics for a period
// @Tags Revenue
// @Produce json
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.RevenueStatsResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /revenue/stats [get]
func (h *RevenueHandler) GetRevenueStats(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")

	// Default to last 30 days if not specified
	to := time.Now().UTC()
	from := to.AddDate(0, 0, -30)

	// Parse dates if provided
	if fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			from = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", err)
			return
		}
	}
	if toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			to = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", err)
			return
		}
	}

	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Get stats
	stats, err := h.revenueService.GetRevenueStats(
		c.Request.Context(),
		tenantIDParsed,
		from,
		to,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get revenue statistics", err)
		return
	}

	response := dto.ToRevenueStatsResponse(stats)
	presentation.SendSuccessResponse(c, http.StatusOK, "Revenue statistics retrieved successfully", response)
}

// GetRevenueGrowthAnalysis provides detailed growth analysis
// @Summary Get revenue growth analysis
// @Description Get detailed revenue growth analysis for a period
// @Tags Revenue
// @Produce json
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Param period query string false "Analysis period (month, quarter, year)" default("month")
// @Success 200 {object} presentation.SuccessResponse{data=dto.RevenueGrowthAnalysisResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /revenue/growth-analysis [get]
func (h *RevenueHandler) GetRevenueGrowthAnalysis(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")
	period := c.DefaultQuery("period", "month")

	// Default to last 90 days if not specified
	to := time.Now().UTC()
	from := to.AddDate(0, 0, -90)

	// Parse dates if provided
	if fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			from = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", err)
			return
		}
	}
	if toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			to = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", err)
			return
		}
	}

	// Validate period
	validPeriods := map[string]bool{"month": true, "quarter": true, "year": true}
	if !validPeriods[period] {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid period. Use month, quarter, or year", nil)
		return
	}

	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Get growth analysis
	analysis, err := h.revenueService.GetRevenueGrowthAnalysis(
		c.Request.Context(),
		tenantIDParsed,
		from,
		to,
		period,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get revenue growth analysis", err)
		return
	}

	response := dto.ToRevenueGrowthAnalysisResponse(analysis)
	presentation.SendSuccessResponse(c, http.StatusOK, "Revenue growth analysis retrieved successfully", response)
}

// GetRevenueByCategoryReport generates revenue breakdown by category
// @Summary Get revenue by category report
// @Description Get revenue breakdown by category for a period
// @Tags Revenue
// @Produce json
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.RevenueCategoryReportResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /revenue/category-report [get]
func (h *RevenueHandler) GetRevenueByCategoryReport(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")

	// Default to last 30 days if not specified
	to := time.Now().UTC()
	from := to.AddDate(0, 0, -30)

	// Parse dates if provided
	if fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			from = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", err)
			return
		}
	}
	if toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			to = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", err)
			return
		}
	}

	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Get category report
	report, err := h.revenueService.GetRevenueByCategoryReport(
		c.Request.Context(),
		tenantIDParsed,
		from,
		to,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get revenue category report", err)
		return
	}

	response := dto.ToRevenueCategoryReportResponse(report)
	presentation.SendSuccessResponse(c, http.StatusOK, "Revenue category report retrieved successfully", response)
}

// GetRevenueProjections generates future revenue projections
// @Summary Get revenue projections
// @Description Get future revenue projections for a specified number of months
// @Tags Revenue
// @Produce json
// @Param months query int false "Number of months to project (default: 6, max: 24)" default(6)
// @Success 200 {object} presentation.SuccessResponse{data=dto.RevenueProjectionReportResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /revenue/projections [get]
func (h *RevenueHandler) GetRevenueProjections(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	monthsStr := c.DefaultQuery("months", "6")
	months, err := strconv.Atoi(monthsStr)
	if err != nil || months < 1 || months > 24 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid months parameter. Must be between 1 and 24", nil)
		return
	}

	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Get projections
	report, err := h.revenueService.GetRevenueProjections(
		c.Request.Context(),
		tenantIDParsed,
		months,
	)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			if domainErr.Type == "projections_disabled" {
				presentation.SendErrorResponse(c, http.StatusForbidden, domainErr.Message, err)
				return
			}
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get revenue projections", err)
		return
	}

	response := dto.ToRevenueProjectionReportResponse(report)
	presentation.SendSuccessResponse(c, http.StatusOK, "Revenue projections retrieved successfully", response)
}

// GenerateRevenueReport creates a comprehensive revenue report
// @Summary Generate comprehensive revenue report
// @Description Generate a comprehensive revenue report with all analytics
// @Tags Revenue
// @Produce json
// @Param report_type query string false "Report type (monthly, quarterly, annual)" default("monthly")
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.RevenueReportResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /revenue/report [get]
func (h *RevenueHandler) GenerateRevenueReport(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	reportType := c.DefaultQuery("report_type", "monthly")
	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")

	// Validate report type
	validReportTypes := map[string]bool{"monthly": true, "quarterly": true, "annual": true}
	if !validReportTypes[reportType] {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid report_type. Use monthly, quarterly, or annual", nil)
		return
	}

	// Default date range based on report type
	to := time.Now().UTC()
	var from time.Time
	switch reportType {
	case "monthly":
		from = to.AddDate(0, -1, 0) // Last month
	case "quarterly":
		from = to.AddDate(0, -3, 0) // Last quarter
	case "annual":
		from = to.AddDate(-1, 0, 0) // Last year
	}

	// Parse dates if provided
	if fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			from = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", err)
			return
		}
	}
	if toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			to = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", err)
			return
		}
	}

	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Generate report
	report, err := h.revenueService.GenerateRevenueReport(
		c.Request.Context(),
		tenantIDParsed,
		reportType,
		from,
		to,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate revenue report", err)
		return
	}

	response := dto.ToRevenueReportResponse(report)
	presentation.SendSuccessResponse(c, http.StatusOK, "Revenue report generated successfully", response)
}

// GetRevenueTimeSeries provides time-series revenue data for charts
// @Summary Get revenue time series
// @Description Get time-series revenue data for charts and analytics
// @Tags Revenue
// @Produce json
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Param interval query string false "Time interval (day, week, month, quarter)" default("month")
// @Success 200 {object} presentation.SuccessResponse{data=[]dto.RevenueTimeSeriesResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /revenue/time-series [get]
func (h *RevenueHandler) GetRevenueTimeSeries(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")
	interval := c.DefaultQuery("interval", "month")

	// Validate interval
	validIntervals := map[string]bool{"day": true, "week": true, "month": true, "quarter": true}
	if !validIntervals[interval] {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid interval. Use day, week, month, or quarter", nil)
		return
	}

	// Default to last 90 days if not specified
	to := time.Now().UTC()
	from := to.AddDate(0, 0, -90)

	// Parse dates if provided
	if fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			from = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", err)
			return
		}
	}
	if toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			to = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", err)
			return
		}
	}

	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Get time series
	timeSeries, err := h.revenueService.GetRevenueTimeSeries(
		c.Request.Context(),
		tenantIDParsed,
		from,
		to,
		interval,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get revenue time series", err)
		return
	}

	response := dto.ToRevenueTimeSeriesResponse(timeSeries)
	presentation.SendSuccessResponse(c, http.StatusOK, "Revenue time series retrieved successfully", response)
}